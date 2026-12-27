package p104

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p98"
	"unsafe"
)

func Fn111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g int32
	m.StepsLeft = b - 1
	Fn109(m, l0)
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
func Fn130(m *base.Module, l0 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[0]))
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
func Fn132(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn129(m, l0+16)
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
	i = Fn130(m, c)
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
	Fn671(m)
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
func Fn133(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn129(m, l0+16)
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
	i = Fn130(m, c)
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
	Fn671(m)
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
func Fn163(m *base.Module, l0 int32, l1 int32) {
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
func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	m.StepsLeft = a - 1
	Fn174(m, l0, l1, l2, l3, l4, 1, 0)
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
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		h = *(*int32)(unsafe.Add(a, uint32(g+c)))
		e = h
	} else {
		e = c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = i + l1
	m.StepsLeft = b - 1
	Fn4682(m, d)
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
func Fn205(m *base.Module, l0 int32) int32 {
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
func Fn229(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, e, n, d, f, g, h, i, o, p, q, r, j int32
	_ = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn212(m, c)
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
	p = Fn206(m, c)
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
func Fn230(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, g, n, d, h, i, j, e, o, p, q, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn212(m, c)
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
	p = Fn206(m, c)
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
func Fn258(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4501(m, 1, 8794556, c)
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
func Fn283(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = a - 1
		Fn671(m)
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
	c = *(*int32)(unsafe.Add(b, _consts[2]))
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
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, e, f int32
	m.StepsLeft = a - 1
	d = Fn309(m, l2)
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
func Fn317(m *base.Module, l0 int32, l1 int32) {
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
		d = 13689888
	} else {
		d = 13595024
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)))
	*(*int32)(unsafe.Add(c, _consts[3])) = e
	m.StepsLeft = a - 1
	Fn4604(m, e, 154, b+12)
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
func Fn326(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	f = Fn4536(m, k, l0, l1)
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
	q = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn4803(m, l2, a+28, a+24, 0)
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
	Fn4501(m, 64, 8660774, a)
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
func Fn362(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	B = Fn18572(m, e+16, l3+16, s)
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
	w = Fn4520(m, l3)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	g = x
	goto j
b:
	v = 0
	goto l
}
func Fn381(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4597(m, d, l0)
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
	Fn529(m, 8498840, c)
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
func Fn384(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn367(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5004(m)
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
	i = Fn4586(m, f, c)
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
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4499(m, 128, 8493652, 0)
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
	j = 8453646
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[7]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[7]))))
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
func Fn402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = *(*int32)(unsafe.Add(c, _consts[8]))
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
	j = Fn404(m, b)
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
func Fn406(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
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
	f = *(*int32)(unsafe.Add(c, _consts[8]))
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
	i = Fn404(m, b)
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
func Fn410(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, i, l, j, n, d, e, o, p, q, r, s, t, u, v, f int32
	var w, x, y, z, A, b, g, h int32
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	i = Fn4536(m, k, l0, l1)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	j = Fn411(m, l0, l1)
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
	A = *(*int32)(unsafe.Add(a, _consts[10]))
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
	r = *(*int32)(unsafe.Add(a, _consts[11]))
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
	v = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn459(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8788380, a)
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
	Fn460(m, l1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn495(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn710(m, f, 8799523, b)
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
	j = Fn4537(m, 13596072, i)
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
func Fn576(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e int32
	var f, g, h int64
	m.StepsLeft = b - 1
	c = Fn577(m, 32)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 67
	e = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn579(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f int32
	var g int64
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	c = Fn577(m, 24)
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
func Fn580(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	c = Fn577(m, 24)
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
func Fn659(m *base.Module, l0 int32) {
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
	g = *(*int32)(unsafe.Add(c, _consts[13]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = g
	m.StepsLeft = b - 1
	h = Fn416(m, 13596004, a+8)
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
func Fn669(m *base.Module, l0 int32) int32 {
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
		return 8599186
	}
	if b == 8 {
		g = *(*int32)(unsafe.Add(a, uint32(e)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+16))
		i = *(*int32)(unsafe.Add(a, uint32(h)+4))
		return i + 16
	}
	j = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[14])))
	return j
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, e, l, h, n, o, p, q, f, i, r int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[15]))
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
				o = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn681(m, l0, i, l1, l2, l3)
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
func Fn692(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4721(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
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
	g = Fn693(m, 8597752, l1)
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
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn742(m, l0, l1, l2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, b)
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
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4499(m, l2, 8761937, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn757(m *base.Module, l0 int32, l1 int32) {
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
	Fn4499(m, 2, 8392761, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4499(m, l2, 8761904, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn808(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn18407(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if f&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, a, c int32
	b = m.G0
	a = b + -64
	m.G0 = a
	c = 48
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = c
	base.MemoryFill(m, b+-48, int32(0), c)
	*(*int32)(unsafe.Add(d, _consts[17])) = 52
	m.G0 = a - -64
	return -1
}
func Fn839(m *base.Module, l0 int32) int32 {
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
		f = Fn4536(m, g, 8675205, 27)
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
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn884(m, l0, l1, l2, l3)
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
func Fn890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var g, b, h, c, d, e, f int32
	m.StepsLeft = a - 1
	g = Fn18585(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b = Fn18573(m, l1, 92, g+1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn18585(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn18573(m, l1, 47, h+1)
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
func Fn895(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn18479(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn18479(m, l)
	b = m.M
	a = m.StepsLeft
	if z == A {
		goto c
	}
	f = c
	g = d
b:
	m.StepsLeft = a - 1
	B = Fn18479(m, g)
	b = m.M
	a = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	D = Fn18479(m, C)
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
func Fn898(m *base.Module, l0 int32) int32 {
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
	E = Fn18585(m, q)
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
	L = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 1
	m.StepsLeft = a - 1
	O = Fn4578(m, 13712708, l0, L, i)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	m.G0 = i + 16
	Q = *(*int32)(unsafe.Add(b, _consts[18]))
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
	t = Fn18576(m, l0, 91)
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
	y = Fn18576(m, c, 93)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	G = Fn18585(m, c)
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
	H = Fn18585(m, c)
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
func Fn929(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4682(m, c+16)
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
	Fn4966(m, c)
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
	h = Fn3154(m, d, e)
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
	Fn4966(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn3164(m, e, l1, l2, l3)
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
	Fn4606(m, h, i, 303)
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
func Fn938(m *base.Module, l0 int32) {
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
	Fn4966(m, l0)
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
	Fn4966(m, c)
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
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn4966(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn979(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn988(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn998(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5015(m, e, f)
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
func Fn999(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1001(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1004(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1041(m *base.Module, l0 int32) int32 {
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
	i = Fn1051(m, l0)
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
func Fn1055(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1074(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (B-int32(uint32(C^-1)>>30)&1)<<4+72)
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
	Fn4391(m, h, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn1080(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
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
	Fn4391(m, h, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn1087(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn4469(m, l0, l1)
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
	Fn4499(m, 2, 8468883, 0)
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
func Fn1092(m *base.Module, l0 int32) {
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
	Fn982(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4395(m, l0)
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
	Fn978(m, c)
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
	Fn978(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn978(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1105(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h int32
	c = *(*int32)(unsafe.Add(b, _consts[19]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[20]))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4598(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	Fn5011(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, _consts[19])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn987(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[20])) = 0
	goto e
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, k, l, n, o, d, e, f, p, q, r, s, t, u int32
	var g, h, i, j int64
	m.StepsLeft = a - 1
	b = Fn977(m)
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
	Fn956(m, l2, b, b+8, b+16)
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
	s = Fn1109(m, l0, l1, b, l3)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn978(m, b)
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
	l = Fn1106(m)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(c, uint32(b)+64)) = l
	m.StepsLeft = a - 1
	Fn959(m, b, l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1157(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[20]))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn671(m)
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
	f = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	h = *(*int32)(unsafe.Add(b, _consts[20]))
	m.StepsLeft = a - 1
	Fn1158(m, l1, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn975(m, j, 0)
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
	Fn1138(m, f)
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
func Fn1190(m *base.Module, l0 int32, l1 int32) {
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
	Fn959(m, e, base.I64_extend_i32_s(l1))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn975(m, i, 0)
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
	Fn1138(m, f)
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
func Fn1195(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn1138(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn1204(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4579(m, l1, 8660432, 13, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1205(m, l0, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn4579(m, l1, 8667785, 8, b)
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
func Fn1230(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn671(m)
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
func Fn1243(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1244(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1149(m, d, c)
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
	Fn671(m)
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
	Fn1138(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1246(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	e = Fn719(m, l1, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn983(m, l0)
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
func Fn1250(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn1242(m, c-32, e)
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
	Fn1248(m, d, e)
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
	Fn671(m)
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
	Fn4505(m, f, 8456130, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn18325(m, 8567951, 8192, 8731419, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	n = Fn1299(m, l1, 1)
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
	d = 8851972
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
func Fn1315(m *base.Module, l0 int32) {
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
	Fn4966(m, c)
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
	Fn4966(m, d)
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
func Fn1322(m *base.Module) int32 {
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
	e = Fn1324(m, 9613056, 22, 503, d, 112)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	m.StepsLeft = a - 1
	i = Fn1325(m, e)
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
	Fn1309(m, b+12)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn1327(m *base.Module, l0 int32) {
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
func Fn1339(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[22]))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1317(m)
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
	Fn671(m)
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
	Fn18325(m, 8597473, 8, 8615814, 0)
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
func Fn1340(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[22]))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1320(m)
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
	Fn671(m)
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
	Fn18325(m, 8597473, 8, 8647172, 0)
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
func Fn1357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	var h int64
	_ = f
	d = *(*int32)(unsafe.Add(b, _consts[23]))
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
		f = 13597360
		h = *(*int64)(unsafe.Add(b, _consts[24]))
		*(*int64)(unsafe.Add(b, _consts[24])) = h + base.I64_extend_i32_u(c)
	} else {
	}
	if uint32(c) < uint32(l1) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[25])) = uint8(g)
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn1365(m, l3^1, b+4)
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
	Fn4966(m, l0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1374(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, e, f, j, g int32
	c = *(*int32)(unsafe.Add(b, _consts[26]))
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
	d = *(*int32)(unsafe.Add(b, _consts[27]))
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	e = 13597376
	f = 0
	m.StepsLeft = a - 1
	j = Fn18774(m, d, e, f)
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
func Fn1385(m *base.Module, l0 int32, l1 int32) {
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
func Fn1387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn4994(m)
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
	e = Fn4964(m, 64)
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
func Fn1392(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, d, j int32
	m.StepsLeft = b - 1
	e = Fn1391(m, l0, l1)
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
func Fn1397(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn4479(m, b+12, 0, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	h = Fn1311(m, g, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn4966(m, j)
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
func Fn1404(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_, _, _ = e, g, i
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[28]))
	if l0 != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn1311(m, 8992977, 1)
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
	e = Fn1311(m, 8976942, 19)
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
	g = Fn1311(m, 8976922, 19)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1410(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, e, j int32
	_ = h
	d = 0
	m.StepsLeft = a - 1
	c = Fn1280(m, l0, l1, d, 3, 8858270, 1, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn1311(m, c+16, g)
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
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1443(m *base.Module, l0 int32) {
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn1450(m *base.Module, l0 int32, l1 int32) {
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
	Fn1443(m, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = Fn18562(m, l1+16)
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
	l = Fn4731(m, l1+16, f, 8641412, f)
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
	o = Fn4731(m, l1+16, g, 8489871, g)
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
	q = Fn4731(m, l1+16, i, 8577097, i)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto a
	}
	goto i
j:
	k = 0
	m.StepsLeft = a - 1
	Fn18325(m, k, 8192, 8731638, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto k
	}
	m.StepsLeft = a
	return 0
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn1517(m, l0, l1, b, d)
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
	h = *(*int32)(unsafe.Add(c, _consts[29]))
	m.StepsLeft = a - 1
	i = Fn507(m, h, b, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1526(m *base.Module) {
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
	k = 13602076
	m.StepsLeft = a - 1
	l = Fn1518(m, c+12, 4, f)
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
	q = Fn1707(m, 13602046)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = base.I32_wrap_i64(q)
c:
	*(*int32)(unsafe.Add(b, _consts[30])) = g
	d = 1
	e = 13602088
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 624 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[31])) = 624
	m.StepsLeft = a - 1
	Fn1521(m, k)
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
func Fn1544(m *base.Module, l0 int32) int64 {
	d := m.M
	var e, a, b, c int64
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = e - 7046029254386353131
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	b = (int64(uint64(a)>>30) ^ a) * -4658895280553007687
	c = (int64(uint64(b)>>27) ^ b) * -7723592293110705685
	return int64(uint64(c)>>31) ^ c
}
func Fn1559(m *base.Module, l0 float64, l1 float64, l2 float64) int64 {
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
func Fn1586(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1584(m, t, u, l0)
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
	e = *(*int32)(unsafe.Add(a, _consts[15]))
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
	f = Fn3224(m, e)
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
	Fn4507(m, 8582476, c)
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
	j = 8578421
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
func Fn1699(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5014(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn4391(m, k, l0)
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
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
	L = Fn1698(m, l1)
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
func Fn1923(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	_ = e
	d = *(*int32)(unsafe.Add(b, _consts[32]))
	if d == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn4598(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, l0)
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
	e = 13685356
	f = *(*int32)(unsafe.Add(b, _consts[33]))
	c = f - 1
	*(*int32)(unsafe.Add(b, _consts[33])) = c
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[34])) = 0
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	e = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	g = Fn1424(m, l1+16, 13605172)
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
	Fn1931(m, 13605156, 0)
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
func Fn1950(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a - 1
	c = Fn4536(m, l0, 8613016, 11)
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
	i = Fn4695(m, c, 0)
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
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, i, n, j, c, d, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	h = l2
	l = 8739362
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
	s = Fn18479(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn18479(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto b
	}
	e = c
	f = d
a:
	m.StepsLeft = a - 1
	u = Fn18479(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn18479(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	z = Fn5022(m, 1, 12)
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
	B = Fn1387(m, 9618904, g, h, 1, 3)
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
	x = Fn5044(m, 1, 12)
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
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, i, n, j, c, d, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	h = l2
	l = 8606008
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
	s = Fn18479(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn18479(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto b
	}
	e = c
	f = d
a:
	m.StepsLeft = a - 1
	u = Fn18479(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn18479(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	z = Fn5022(m, 1, 12)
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
	B = Fn1387(m, 9618924, g, h, 1, 3)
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
	x = Fn5044(m, 1, 12)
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
func Fn1971(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8599423, a)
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
func Fn1989(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4966(m, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
k:
	m.StepsLeft = a - 1
	t = Fn4597(m, l0, l1)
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
	Fn18598(m, i)
	b = m.M
	a = m.StepsLeft
	goto k
c:
	m.StepsLeft = a
	return 0
}
func Fn1993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn4610(m, f, l1)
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
func Fn1998(m *base.Module, l0 int32) int32 {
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
	e = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if e == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[37]))
	if f == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[38]))
	if g != l0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[39]))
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
func Fn2000(m *base.Module, l0 int32) {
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
	Fn4966(m, l0)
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
	Fn18598(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2019(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = a - 1
		Fn671(m)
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
func Fn2039(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h = e + 8
	m.StepsLeft = b - 1
	Fn4391(m, h, l0)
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 12462132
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
func Fn2046(m *base.Module, l0 int32) int32 {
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
	d = Fn2035(m, l0)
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
	i = Fn908(m, d, 536870917, b+12, 1)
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
func Fn2088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	j = Fn4571(m, 13683708, h, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = c + 16
	if j != 0 {
		goto b
	}
	d = -1
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn2136(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, k, l, e, n, f, o, g, h, c, p, q, d, r, s int32
	var t int32
	_ = i
	if int32(base.Ui32(int32(2091007))>>(uint(l0)%32))&1&base.B2i32(uint32(l0) <= 20) != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[40])))
		m.StepsLeft = b
		return t
	}
	i = 13683752
	j = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if j&4 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	o = *(*int32)(unsafe.Add(a, _consts[43]))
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
	k = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(k) <= uint32(l0) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[42]))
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
	return 8595297
}
func Fn2147(m *base.Module, l0 int32) int32 {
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
	h = Fn3161(m, l0, b+12, 4)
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
func Fn2150(m *base.Module, l0 int32) int32 {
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
	h = Fn3161(m, l0, b+14, 2)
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
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2186(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2230(m *base.Module) int32 {
	c := m.M
	var a, d, e, f, g, h, b int32
	a = 0
	d = *(*int32)(unsafe.Add(c, _consts[45]))
	if d == a {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(c, _consts[46]))
		if e == 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, _consts[47]))
			if f == 0 {
				b = a
			} else {
				g = *(*int32)(unsafe.Add(c, _consts[48]))
				if g == 0 {
					b = a
				} else {
					h = *(*int32)(unsafe.Add(c, _consts[49]))
					b = base.B2i32(h != 0)
				}
			}
		}
	}
	return b
}
func Fn2237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2238(m *base.Module, l0 int32, l1 int32) int32 {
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
		d = 8782704
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	f = Fn2237(m, l0, l1, 9638752)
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
func Fn2248(m *base.Module, l0 int32) int32 {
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
	q = Fn2247(m, l0)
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
func Fn2249(m *base.Module, l0 int32, l1 int32) {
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
func Fn2255(m *base.Module, l0 int32, l1 int32) {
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
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn2237(m, l2, l2, l3)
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
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn2276(m, l0, e, l2)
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
	h = Fn2277(m, l0, e, d)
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
	Fn2281(m, l0)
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
func Fn2362(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn2363(m, l0, d)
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
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn2357(m, e)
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
func Fn2372(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn2358(m, h, g<<2)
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
func Fn2373(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn2372(m, l0, 128)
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
func Fn2392(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn2366(m, f)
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
	j = Fn2379(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	l = Fn2360(m, c)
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
	o = Fn2360(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto f
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn2357(m, l1*l2<<2)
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
func Fn2398(m *base.Module, l0 int32) int32 {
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
	c = Fn2358(m, h, g*i<<2)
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
func Fn2407(m *base.Module, l0 int32) int32 {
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
	b = 13182704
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
	b = 13130784
	c = -16416
	goto b
e:
	b = 13128896
	c = -334
	goto b
d:
	b = 13140896
	c = -39936
	goto b
}
func Fn2409(m *base.Module, l0 int32) int32 {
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
	b = 13040832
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
	b = 12960208
	c = -16426
	goto b
e:
	b = 12958304
	c = -322
	goto b
d:
	b = 12970352
	c = -39936
	goto b
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn2393(m, l1, l3+1)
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
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn2602(m, l0, l2, h)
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
	o = Fn2607(m, l0, l2, f, n)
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
func Fn2615(m *base.Module, l0 int32, l1 int32) int32 {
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
		f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[50]))))
		g = 0
		j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
		h = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[50]))))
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
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn2606(m, l0, l1, d)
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
	e = Fn2602(m, l0, l1, l2)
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
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2650(m *base.Module, l0 int32) int32 {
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
func Fn2659(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[51]))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l0))) = 10629580
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn4543(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a - 1
	g = Fn2660(m, e)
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
func Fn2669(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	d = Fn507(m, f, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(c))) = 10629580
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn790(m, h, d, 8473968, 6, c)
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
func Fn2746(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[18]))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	i = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	j = Fn528(m, i, 0, 8626589, c)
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
	Fn5043(m)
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
func Fn2785(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5014(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn4391(m, k, l0)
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn2801(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, q, n, o, r, c, e, f, g, h, i, s, t, u, v int32
	var w, x, j, k, p, y int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn5014(m, l&-8+24)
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
	u = Fn18478(m, t)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	w = Fn18478(m, v)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn851(m, c+1)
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
func Fn2805(m *base.Module, l0 int32) int32 {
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
	d = Fn2801(m, l0)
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
	Fn4966(m, d)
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
func Fn2806(m *base.Module, l0 int32) int32 {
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
func Fn2811(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, q, i, j, r, c, e, f, g, k, l, s, t, u, v int32
	var w, n, o, p, x int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn5014(m, h&-8+24)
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
	t = Fn18478(m, s)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	v = Fn18478(m, u)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn851(m, c+1)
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
func Fn2821(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3155(m, h, 3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	Fn4966(m, c)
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
	f = Fn3155(m, d, 3)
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
func Fn2857(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, d, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn673(m, 1, c, c, c, c)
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
func Fn2928(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[54]))
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, _consts[54])) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn671(m)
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
	Fn3083(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
	goto c
}
func Fn2999(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	m.StepsLeft = a - 1
	c = Fn326(m, 8439998, 17)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		d = c + 16
	} else {
		d = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	m.StepsLeft = a - 1
	e = Fn326(m, 8444259, 17)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		f = e + 16
	} else {
		f = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	m.StepsLeft = a - 1
	g = Fn326(m, 8598358, 14)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		h = g + 16
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	m.StepsLeft = a - 1
	i = Fn326(m, 8708148, 17)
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
	l = Fn326(m, 8625405, k)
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
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn5000(m)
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
	h = Fn3153(m, 13187388, b, l2, l1)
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
	d = Fn4964(m, 176)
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
func Fn3082(m *base.Module) int32 {
	b := m.M
	var a, d, e, c int32
	a = *(*int32)(unsafe.Add(b, _consts[55]))
	d = *(*int32)(unsafe.Add(b, _consts[56]))
	if uint32(d) < uint32(a) {
		goto a
	}
	c = 0
b:
	return c
a:
	if !(uint32(a) <= 8) {
		e = *(*int32)(unsafe.Add(b, _consts[57]))
		c = e + a*12 - 108
		goto b
	}
	return a*12 + 13685732
}
func Fn3108(m *base.Module, l0 int32, l1 int32) {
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
	Fn3085(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn3057(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3088(m, c)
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
	Fn671(m)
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
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn4479(m, b+12, 0, l1, l2)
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
	h = Fn3165(m, l0, d, f)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn4966(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3185(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3202(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = 8471731
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	p = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4536(m, o, l0, p)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	r = Fn18585(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn4536(m, q, f, r)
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
	j = Fn4538(m, 13684248, d)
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
	i = Fn4536(m, 13684248, 8596717, 9)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		k = i
		goto g
	}
	goto b
	goto b
}
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, y, c, l, z, P, n, A, B, e, Q, o, f, R, C, p int32
	var D, d, q, E, S, r, F, G, g, T, s, h, U, H, t, I int32
	var i, u, J, V, v, K, L, j, W, w, k, X, N, x int32
	_, _, _ = Q, T, W
	O = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if O != 0 {
		goto a
	}
	y = 13685900
	m.StepsLeft = b - 1
	c = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	z = (l + c) & 536870911
	*(*int32)(unsafe.Add(a, _consts[59])) = z
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = P + base.B2i32(uint32(z) < uint32(l)) + int32(uint32(c)>>29)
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
	R = Fn3210(m, y, o, f&-64)
	a = m.M
	b = m.StepsLeft
	C = R
	p = f & 63
g:
	if p == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(13685924), C, p)
b:
	D = 13685900
	m.StepsLeft = b - 1
	d = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	E = (q + d) & 536870911
	*(*int32)(unsafe.Add(a, _consts[59])) = E
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = S + base.B2i32(uint32(E) < uint32(q)) + int32(uint32(d)>>29)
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
	U = Fn3210(m, D, s, h&-64)
	a = m.M
	b = m.StepsLeft
	H = U
	t = h & 63
k:
	if t == 0 {
		goto c
	}
	base.MemoryCopy(m, int32(13685924), H, t)
c:
	I = 13685900
	i = 4
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	J = (u + i) & 536870911
	*(*int32)(unsafe.Add(a, _consts[59])) = J
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = V + base.B2i32(uint32(J) < uint32(u)) + 0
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
	X = Fn3210(m, I, w, k&-64)
	a = m.M
	b = m.StepsLeft
	N = X
	x = k & 63
o:
	if x == 0 {
		goto a
	}
	base.MemoryCopy(m, int32(13685924), N, x)
a:
	m.StepsLeft = b
	return
d:
	A = 13685924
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
	Q = Fn3210(m, y, A, 64)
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
	F = 13685924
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
	T = Fn3210(m, D, F, 64)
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
	K = 13685924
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
	W = Fn3210(m, I, K, 64)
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
func Fn3224(m *base.Module, l0 int32) int32 {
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
			g = *(*int32)(unsafe.Add(a, _consts[16]))
			h = *(*int32)(unsafe.Add(a, uint32(d)+16))
			i = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
			c = i
		}
	}
	return c
}
func Fn3234(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, d, f, h, g int32
	e = 13689600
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
func Fn3239(m *base.Module) {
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
	*(*uint8)(unsafe.Add(b, _consts[61])) = uint8(f)
	d = *(*int32)(unsafe.Add(b, _consts[62]))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 1 {
		e = 8993003
	} else {
		e = 8515951
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	m.StepsLeft = a - 1
	Fn4501(m, 1, 8748457, c)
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
func Fn3243(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(c, uint32(int32(uint32(f)>>3)&28)+uint32(_consts[63])))
	if int32(uint32(g)>>(uint(f)%32))&e != 0 {
		a = a + e
		goto b
	}
	goto a
	goto a
}
func Fn3247(m *base.Module, l0 int32) int32 {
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
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	n = Fn4797(m, c+8, l)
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
	j = 8667882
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
		i = 8599186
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
	t = Fn668(m, e)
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
	i = 8641412
	goto b
h:
	d = 8654103
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = s + 16
	goto a
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn3265(m, l0, l1)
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
func Fn3293(m *base.Module, l0 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	Fn4505(m, h, 8399585, c)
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
func Fn3305(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[0]))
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
	Fn4499(m, d, 8790711, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn3314(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	d = 0
	*(*uint8)(unsafe.Add(b, _consts[65])) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if e != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3239(m)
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
	f = *(*int32)(unsafe.Add(b, _consts[18]))
	if f != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, _consts[66]))
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5043(m)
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
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4501(m, 1, 8902438, c)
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
func Fn3348(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4717(m, l0+i, f, e)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 13689280
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3352(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4717(m, l0+h, e, i)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 13689280
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3393(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4714(m, l0+i, f, e)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 13689280
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3397(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4714(m, l0+h, e, i)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 13689280
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3400(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3401(m, l0, l1, c)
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
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3401(m, l0, l1, c)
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
func Fn3409(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4720(m, l0+h, e, i)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 13689280
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3605(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3604(m, l0+16, d, c, l1, l0)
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
func Fn3612(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3596(m, l0+e, d, c, l1, l0)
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
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	f = Fn3311(m, l0, l2, int32(uint32(e)>>31))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	c = 13689280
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
	Fn3587(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn3306(m, l+24, l0)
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
	Fn3312(m, i+24, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3679(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4681(m, i)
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
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3721(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3722(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3723(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3724(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3725(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3727(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3729(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3731(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3733(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3735(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3737(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3738(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3739(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3741(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3743(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3745(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3746(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3747(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3748(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3749(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3750(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3751(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4543(m, int32(uint32(f)>>2))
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
	j = Fn3752(m, l0, l1)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4595(m, c, e)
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
	c = 13689448
	goto d
b:
	m.StepsLeft = a - 1
	h = Fn3256(m)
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
func Fn3803(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 13689280
c:
	m.StepsLeft = a - 1
	Fn666(m, f, e)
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
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3962(m *base.Module, l0 int32, l1 int32) int32 {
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
		j = 8599186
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
	r = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4507(m, 8580928, c)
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
	j = 8641412
	goto b
e:
	d = 8654103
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
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5010(m, d)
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
func Fn4158(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[15])) = g
	m.StepsLeft = b - 1
	Fn199(m, c, 1)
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
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if j == 1 {
		goto a
	}
	e = d
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b - 1
	k = Fn3328(m, l0, d)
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
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4737(m, l0+i, f, e)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 13689280
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn4179(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4737(m, l0+h, e, i)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 13689280
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[67]))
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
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
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4293(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4295(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4296(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_eq(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_ne(j, k) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4302(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4318(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4319(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4321(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4322(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4324(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4325(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4330(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4331(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4333(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4334(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4336(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4337(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4342(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4343(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	j = Fn3328(m, l0, c)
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
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4346(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4348(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4349(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4351(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	h = Fn3328(m, l0, c)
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
func Fn4355(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4359(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4392(m *base.Module, l0 int32) {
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
	Fn4600(m, e)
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
func Fn4416(m *base.Module, l0 int32) int32 {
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
	c = Fn4413(m, d)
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
	l = Fn4418(m, c)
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
	g = Fn4540(m)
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
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		e = 8647839
	} else {
		e = 8727657
	}
	if d&1 != 0 {
		f = 8762428
	} else {
		f = e
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	m.StepsLeft = a - 1
	Fn4505(m, 0, 8789670, b)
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
func Fn4430(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, f, g, l, u, n, c, v, w, x, h, o, p, d, q int32
	var r, e, s, i, t int32
	j = *(*int32)(unsafe.Add(b, _consts[68]))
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
	k = 13689600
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
func Fn4437(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3240(m, i, l0, e, l2, 1, c, f, f)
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
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3240(m, i, l0, e, l2, 1, c, f, f)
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
func Fn4442(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		d = 8590679
	} else {
		d = 8549152
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	Fn4505(m, 0, 8789811, b)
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
func Fn4455(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, c, f, n, u, o, g, p, d, e, v, q, w, x int32
	var r, h, s, i, j, y int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k + 44
	t = *(*int32)(unsafe.Add(a, _consts[69]))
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
	x = Fn18572(m, e+16, c+16, q)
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
func Fn4483(m *base.Module, l0 int32) int32 {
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
	Fn4484(m, b+8, l0, 0)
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
func Fn4486(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, d, l int32
	_ = h
	m.StepsLeft = a - 1
	c = Fn4483(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = *(*int32)(unsafe.Add(b, _consts[70]))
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
	Fn4966(m, c)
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
func Fn4496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn4498(m, l0, h, l2, l3, l4)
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn3225(m)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn3232(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	p = Fn3233(m)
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
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	e = l
	goto b
g:
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto h
e:
	m.StepsLeft = b
	return
}
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4498(m, 64, i, l1, l2, l3)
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if k != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn3225(m)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3232(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	m.StepsLeft = b - 1
	q = Fn3233(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	e = n
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	goto h
e:
	m.StepsLeft = b
	return
}
func Fn4508(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn4479(m, c+8, d, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[73]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn507(m, i, e, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, e)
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
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(b, _consts[74])) = 1048576
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn331(m, l1, d)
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
	Fn4499(m, 2, 8539380, 0)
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
	*(*int32)(unsafe.Add(b, _consts[74])) = c
	m.StepsLeft = a
	return 0
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[75]))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
			f = 1
			i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[75]))))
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
func Fn4532(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, _consts[76]))
	if l0 != 0 {
		b = e
	} else {
		b = 2773
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	f = *(*int32)(unsafe.Add(a, _consts[78]))
	if l0 != 0 {
		c = f
	} else {
		c = 2772
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	if l0 != 0 {
		d = g
	} else {
		d = 2774
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = d
	return
}
func Fn4540(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d int32
	m.StepsLeft = c - 1
	a = Fn4992(m)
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
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10629580
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	m.StepsLeft = c
	return a
}
func Fn4561(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, p, q, r, c, e, g, s, t, u, h, l, v, w, x, y int32
	var z, d, f, i, A, B, C, j, n, D, o int32
	_ = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&32 != 0 {
		goto c
	}
	if l0 == 13689448 {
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
	w = 13689448
	x = *(*int32)(unsafe.Add(a, _consts[81]))
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	z = *(*int32)(unsafe.Add(a, _consts[83]))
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
func Fn4599(m *base.Module, l0 int32) {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, h, e int32
	f = *(*int32)(unsafe.Add(c, _consts[84]))
	g = *(*int32)(unsafe.Add(c, _consts[85]))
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
func Fn4622(m *base.Module, l0 int32, l1 int32) {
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
func Fn4644(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn710(m, f, 8389736, c)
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
	k = Fn4645(m, i, j, 0)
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
func Fn4646(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8389736, b)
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
	Fn4647(m, h, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4650(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[86]))
	f = *(*int32)(unsafe.Add(b, uint32(c)+24))
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	d = Fn5014(m, (f-int32(uint32(g^-1)>>30)&1)<<4+56)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d))) = 0
	e = d + 8
	i = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	Fn4391(m, e, i)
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
func Fn4654(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, e, j, f, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn5014(m, (g-int32(uint32(h^-1)>>30)&1)<<4+96)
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
	Fn4391(m, e, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4539(m, c, f, 131, f)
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
func Fn4678(m *base.Module, l0 int32) {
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
	d = Fn5015(m, c, h)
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
func Fn4711(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	u = Fn668(m, d)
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
	z = Fn668(m, e)
	a = m.M
	b = m.StepsLeft
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4507(m, 8507565, c)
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
	f = 8599186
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
	g = 8599186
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
func Fn4736(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4706(m, l0)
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
	o = Fn4706(m, l1)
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
func Fn4752(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			f = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[7]))))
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
func Fn4773(m *base.Module, l0 float64) int32 {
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
func Fn4779(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f int32
	var d int64
	e = 13688996
	base.MemoryCopy(m, l0, e, int32(68))
	c = 0
	*(*int32)(unsafe.Add(b, _consts[87])) = c
	d = 0
	*(*int64)(unsafe.Add(b, _consts[88])) = d
	*(*int64)(unsafe.Add(b, _consts[89])) = d
	*(*uint16)(unsafe.Add(b, _consts[90])) = uint16(c)
	m.StepsLeft = a - 1
	Fn4539(m, 13689020, 8, c, c)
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
func Fn4791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f int32
	_ = e
	if l1&64 != 0 {
		b = 8472242
		goto a
	}
	if l1&32 != 0 {
		b = 8472297
		goto a
	}
	if l0&l1&65536 == 0 {
		goto b
	}
	b = 8721296
a:
	d = *(*int32)(unsafe.Add(c, _consts[91]))
	m.StepsLeft = a - 1
	e = Fn507(m, d, b, 0)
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
func Fn4794(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g, h int32
	e = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	if e == 1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	if f&4 != 0 {
		goto a
	}
	d = 13594088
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
func Fn4805(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, t, u, g, h, v, o, i, p, c, d, w, q, x, y int32
	var r, j, s, k, e, f, z, A, B, C, D int32
	_ = t
	l = *(*int32)(unsafe.Add(a, _consts[94]))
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
	y = Fn18572(m, d+16, l0+16, q)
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
	t = Fn4520(m, l0)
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
func Fn4841(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[95]))
	if c != 0 {
		d = 16
		e = *(*int32)(unsafe.Add(b, uint32(c)+12))
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		m.StepsLeft = a - 1
		g = Fn4892(m, c+d, e, l0+d, f)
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
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4804(m, h)
	b = m.M
	a = m.StepsLeft
	e = i
c:
	if e != 0 {
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	m.StepsLeft = a - 1
	l = Fn4899(m, d, k)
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
	Fn4501(m, 64, 8722464, c)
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
func Fn4847(m *base.Module, l0 int32) int32 {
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
	h = Fn4814(m, c)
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
func Fn4871(m *base.Module, l0 int32) int32 {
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
func Fn4877(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	_, _ = d, i
	c = *(*int32)(unsafe.Add(a, _consts[96]))
	d = 13688968
	e = *(*int32)(unsafe.Add(a, _consts[97]))
	b = c + e*20
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[97])) = h
	i = 13688840
	j = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = j - 1
	return
}
func Fn4893(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn4843(m, d, 8673031)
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
func Fn4912(m *base.Module) int32 {
	a := m.M
	var b, c, f, e, g, h, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[98]))
	if c == b {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if f&64 != 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[100]))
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
func Fn4934(m *base.Module) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, f, g, h, i, c int32
	e = 0
	b = 13688940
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
func Fn4946(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, f, e, g, b int32
	d = 1
	a = *(*int32)(unsafe.Add(c, _consts[101]))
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
func Fn4959(m *base.Module, l0 int32) {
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
	Fn4681(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn4966(m, c)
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
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn18558(m, b, 1024, l1, g)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4963(m, b)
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
	Fn4962(m, l1, e)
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
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[102]))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+164)))
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+164)) = uint8(e)
	m.StepsLeft = a - 1
	f = Fn5019(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, _consts[102]))
	*(*uint8)(unsafe.Add(b, uint32(h)+164)) = uint8(d)
	m.StepsLeft = a
	return f
}
func Fn5037(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Fn4593(m, w, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn18598(m, l0)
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
func Fn5057(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(e, _consts[103]))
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
func Fn5060(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5061(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5092(m, l0)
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
	Fn5098(m, l0, l1, 0, l2, g, g)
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
	Fn5098(m, l0, l1, 0, c, e, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5168(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5189(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[103]))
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
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5373(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = *(*int32)(unsafe.Add(b, _consts[103]))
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
	d = Fn5058(m, l0)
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
	h = *(*int32)(unsafe.Add(b, _consts[104]))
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
func Fn5392(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[104]))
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
	g = *(*int32)(unsafe.Add(b, _consts[104]))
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
	i = *(*int32)(unsafe.Add(b, _consts[104]))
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
func Fn5426(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[104]))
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
	e = *(*int32)(unsafe.Add(b, _consts[104]))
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
	g = *(*int32)(unsafe.Add(b, _consts[104]))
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
func Fn5506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, f, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn5504(m, l0, l1)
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
	i = Fn5477(m, c)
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
	l = Fn5058(m, k)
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
func Fn5507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, f, i, j, k, l, n, e int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn5465(m, l0, l1, d, 1)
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
	i = Fn5477(m, c)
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
	l = Fn5058(m, k)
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
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, f, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn5465(m, l0, l1, l2, 1)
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
	i = Fn5477(m, c)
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
	l = Fn5058(m, k)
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
func Fn5516(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[105]))
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, _consts[106]))
		*(*int32)(unsafe.Add(b, _consts[105])) = f
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	g = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	h = Fn5079(m, g, l1, l2)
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
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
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
	f = Fn5523(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, c, l9, l10, l11, l12, c, l13, l14)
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
func Fn5606(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5678(m *base.Module, l0 int32, l1 int32) {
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
	Fn5668(m, l0, g)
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
	Fn5668(m, c, c)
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
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn6024(m, l1, 8775412)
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
	c = Fn6027(m, f, l2, l3, l4)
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
func Fn5719(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[103]))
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
	h = Fn5058(m, l0)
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
	Fn5520(m, d, d, d, 18, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5793(m *base.Module, l0 int32) {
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
	Fn5520(m, d, d, d, 1, d)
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
	Fn5520(m, c, c, c, 1, c)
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
	Fn6049(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5815(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn5058(m, l1)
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
	Fn5520(m, c, c, c, 1, c)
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
	Fn6049(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5818(m *base.Module, l0 int32) int32 {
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
func Fn5831(m *base.Module, l0 int32) int32 {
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
func Fn5832(m *base.Module, l0 int32) int32 {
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
func Fn5854(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[104]))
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
	g = *(*int32)(unsafe.Add(b, _consts[104]))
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
	e = *(*int32)(unsafe.Add(b, _consts[104]))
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
func Fn5918(m *base.Module, l0 int32) {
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
	Fn5520(m, f, d, e, 17, 0)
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
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn5928(m, c, l1, c, l3)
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
func Fn5958(m *base.Module, l0 int32) {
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
	Fn5520(m, f, d, e, 16, 0)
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
func Fn5959(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6022(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[103]))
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
func Fn6037(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn6038(m, b, l0, 0, h, c, l1, 0, k)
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
func Fn6177(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	_ = f
	d = int32(*(*uint8)(unsafe.Add(b, _consts[107])))
	if d == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6046(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	f = 13188272
	g = *(*int32)(unsafe.Add(b, _consts[108]))
	*(*int32)(unsafe.Add(b, _consts[109])) = g
	*(*int32)(unsafe.Add(b, _consts[108])) = 3034
	c = 0
	m.StepsLeft = a - 1
	Fn4539(m, 13691840, c, c, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 1
		*(*uint8)(unsafe.Add(b, _consts[107])) = uint8(i)
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn6191(m *base.Module, l0 int32) {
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
	e = Fn6193(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn6194(m, d)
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
func Fn6196(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, e int32
	f = int32(*(*uint8)(unsafe.Add(b, _consts[110])))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[112]))
	if c == 0 {
		goto b
	}
	e = c
c:
	m.StepsLeft = a
	return e
a:
	g = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	h = Fn85(m, 13691776, 8419656, g)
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
	d = Fn3198(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[112])) = d
	e = d
	goto c
}
func Fn6217(m *base.Module, l0 int32, l1 int32) {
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
	Fn6177(m)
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
	g = Fn4571(m, 13691840, f, b)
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
func Fn6218(m *base.Module, l0 int32) int32 {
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
	z = 13691840
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto f
	}
	g = q
g:
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	C = *(*int32)(unsafe.Add(a, _consts[114]))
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
	F = Fn18572(m, e+16, c+16, t)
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
	A = Fn4520(m, c)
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
func Fn6220(m *base.Module, l0 int32) int32 {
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
	Fn4966(m, l0)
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
func Fn6254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e, f, g int32
	if l0 == 0 {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn6252(m, l0, l1, 1)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8638002)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, b, b)
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn6268(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g int32
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 2 <= d {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
a:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn18566(m, f, d, 4, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn6278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		d = e
		goto a
	}
	if b == 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == g {
		d = e
		goto a
	}
	if g < f {
		goto d
	}
	h = 1
e:
	d = h
a:
	return d
b:
	return 1
c:
	return -1
d:
	h = -1
	goto e
}
func Fn6306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, d, e, c, f, g, i, k, j int32
	b = l0
	d = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*int8)(unsafe.Add(h, uint32(b))))
	if uint32(e-65) < 26 {
		goto b
	}
	c = e
c:
	f = int32(*(*int8)(unsafe.Add(h, uint32(d))))
	if uint32(f-65) < 26 {
		goto d
	}
	g = f
e:
	if c != g {
		j = g
		goto f
	}
	i = 1
	k = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	if k != 0 {
		b = b + i
		d = d + i
		goto a
	}
	j = c
f:
	m.StepsLeft = a
	return c - j
b:
	c = e ^ 32
	goto c
d:
	g = f ^ 32
	goto e
}
func Fn6307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var h, b, i, c, j, d, k, l, e, o, n, f int32
	h = 0
	if l2 == h {
		goto b
	}
	b = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = l0 + b
	c = int32(*(*int8)(unsafe.Add(g, uint32(i))))
	if uint32(c-65) < 26 {
		goto d
	}
	j = c
e:
	d = int32(*(*int8)(unsafe.Add(g, uint32(l1+b))))
	if uint32(d-65) < 26 {
		goto f
	}
	k = d
g:
	l = j - k
	if l != 0 {
		f = l
		goto a
	}
	e = 0
	o = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if o == e {
		f = e
		goto a
	}
	n = b + 1
	if uint32(n) < uint32(l2) {
		b = n
		goto c
	}
	f = e
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	j = c ^ 32
	goto e
f:
	k = d ^ 32
	goto g
}
func Fn6310(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, i, f, j, g, h, k, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn11720(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		d = e
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(c)+576))
		j = *(*int32)(unsafe.Add(b, uint32(c)+580))
		if f == j {
			d = e
		} else {
			g = 1
			h = c + f<<2 - -64
			k = *(*int32)(unsafe.Add(b, uint32(h)))
			*(*int32)(unsafe.Add(b, uint32(h))) = k + g
			d = g
		}
	}
	m.StepsLeft = a
	return d
}
func Fn6333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d, e, f, h, i, g int32
	c = 0
	if c < l1 {
		goto a
	}
	b = c
b:
	if b < l2 {
		goto c
	}
	d = l2
d:
	e = d + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e - 1
	if f == 0 {
		g = 1
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn6330(m, l0, 8952340)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto g
	}
	if h == 1 {
		e = f
		goto e
	}
	g = 0
f:
	m.StepsLeft = a
	return g
a:
	b = l1
	goto b
c:
	d = b
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn6336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f int32
	_ = e
	if l0 == 0 {
		m.StepsLeft = a
		return l1
	}
	b = l0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = *(*int32)(unsafe.Add(c, uint32(b)+44))
		if d != 0 {
			b = d
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(c, uint32(b)+44)) = l1
	if l1 != 0 {
		*(*int32)(unsafe.Add(c, uint32(l1)+48)) = b
	} else {
	}
	m.StepsLeft = a - 1
	e = Fn6329(m, l0, 6, 0, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l0
}
func Fn6337(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d int32
	_ = f
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	f = Fn6329(m, l0, 7, 0, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+44)) = c
	} else {
	}
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	} else {
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+44)) = 0
	m.StepsLeft = a
	return e
}
func Fn6373(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_ = k
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn6264(m, c, 3083)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn6240(m, e, 3084)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn6235(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l1, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	k = Fn6365(m, j, l0, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6374(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l int32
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
	d = 0
e:
	m.StepsLeft = a - 1
	Fn6361(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11750(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11750(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn6362(m, c, 3082, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		d = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn6379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, p, e, q, r, f, g, h, c, s, i, j, t, k, l, n int32
	var u, v, d int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(e == 0)|base.B2i32(e != q) != 0 {
		i = e
		j = q
		goto b
	}
	r = 1
	f = o + r
	g = p + r
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto b
	}
	s = 1
	if c == h {
		f = f + s
		g = g + s
		goto c
	}
	i = c
	j = h
b:
	t = i - j
	if t != 0 {
		d = t
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == k {
		d = k
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		d = k
		goto a
	}
	if uint32(n) < uint32(l) {
		goto d
	}
	u = 0
e:
	if uint32(l) < uint32(n) {
		goto f
	}
	v = u
g:
	d = v
a:
	m.StepsLeft = b
	return d
d:
	u = -1
	goto e
f:
	v = 1
	goto g
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	e = *(*int32)(unsafe.Add(c, _consts[115]))
	m.StepsLeft = a - 1
	Fn6241(m, e, 3110, 3111, b+4)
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
func Fn6422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, p, j, q, r, e, f, g, k, l, n, h, o, d, s, t int32
	var i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c - p
	if j != 0 {
		i = j
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = s - t
a:
	m.StepsLeft = b
	return i
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = 0
	if c == e {
		d = e
		goto b
	}
	f = q
	g = r
	k = c
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == n {
		goto f
	}
	d = l - n
b:
	if d != 0 {
		i = d
		goto a
	}
	goto d
f:
	h = 1
	o = k - h
	if o != 0 {
		f = f + h
		g = g + h
		k = o
		goto e
	}
	d = e
	goto b
}
func Fn6429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, e int32
	var d int64
	m.StepsLeft = b - 1
	a = Fn11737(m, 52, 8993003, 0)
	c = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return 0
	}
	if a != 0 {
		d = 0
		*(*int64)(unsafe.Add(c, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(c, uint32(a)+16)) = d
		*(*int64)(unsafe.Add(c, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(c, uint32(a))) = d
		*(*int32)(unsafe.Add(c, uint32(a)+48)) = l0
		*(*int32)(unsafe.Add(c, uint32(a)+44)) = 8
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn6489(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, g, d, e, f int32
	var h, i, j int64
	m.StepsLeft = c - 1
	b = Fn11736(m, 76, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		d = b + 4
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		h = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(d))) = h
		e = b + 24
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(e))) = i
		f = b + 44
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
		j = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(f))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn6572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, c, r, j, s, k, t, u, d, e, f, l, n, o, g, p int32
	var h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r * 24
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	k = c - s
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	d = 0
	if c == d {
		h = d
		goto a
	}
	e = t
	f = u
	l = c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == o {
		goto e
	}
	h = n - o
a:
	q = h
f:
	m.StepsLeft = b
	return q
b:
	q = k
	goto f
c:
	m.StepsLeft = b
	return 0
e:
	g = 1
	p = l - g
	if p != 0 {
		e = e + g
		f = f + g
		l = p
		goto d
	}
	h = d
	goto a
}
func Fn6578(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, f, e, g, b int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 < a) != 0 {
		b = a
	} else {
		d = int32(uint32(l1) >> 3)
		f = *(*int32)(unsafe.Add(c, uint32(l0)))
		if f <= d {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			if e == 0 {
				b = a
			} else {
				g = int32(*(*uint8)(unsafe.Add(c, uint32(e+d))))
				b = int32(uint32(g)>>(uint((l1^-1)&7)%32)) & 1
			}
		}
	}
	return b
}
func Fn6625(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var d, h, b, i, j, e, c int32
	var f int64
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6622(m, b+8, l0, 2)
	g = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		c = -1
		goto a
	}
	f = *(*int64)(unsafe.Add(g, uint32(b)+8))
	if uint64(f-2147483648) < 18446744069414584320 {
		goto c
	}
	e = base.I32_wrap_i64(f)
d:
	c = e
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	e = -1
	goto d
}
func Fn6678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ap, h, w, x, y, z, aq, e, n, A, i, B, c, C, o, D int32
	var E, F, G, f, H, p, ar, as, at, au, q, I, J, K, L, N int32
	var r, O, av, P, Q, R, S, s, d, g, t, T, U, V, aw, W int32
	var X, ax, Y, Z, aa, ab, ac, ad, ae, j, af, k, ag, ay, ah, ai int32
	var az, aj, ak, u, al, l, am, an int32
	var v, ao int64
	ap = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(ap)))
	w = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if w&1 != 0 {
		goto d
	}
e:
	x = 0
	y = int32(uint32(w)>>1) & base.B2i32(h < x)
	if y != 0 {
		goto f
	}
	z = h
g:
	aq = m.G0
	e = aq - 16
	v = base.I64_extend_i32_u(z)
	n = 7
	A = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = base.I32_wrap_i64(v)
	*(*uint8)(unsafe.Add(b, uint32(e+8+n))) = uint8(i)
	B = 1
	c = A + B
	ao = int64(uint64(v) >> 8)
	if ao != 0 {
		v = ao
		n = n - B
		A = c
		goto h
	}
	if c != 0 {
		goto i
	}
	if l1 == 0 {
		l = 1
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(aw)
	am = 1
j:
	an = am
k:
	m.StepsLeft = a
	return an
d:
	if h == 0 {
		an = -1
		goto k
	}
	goto e
f:
	z = x - h
	goto g
a:
	am = l
	goto j
c:
	if c == 1 {
		l = t
		goto a
	}
	ad = 2
	ae = Z
	j = ac - ad
	af = aa
	k = ab - ad
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 1
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(j+ag))))
	ah = 255
	ai = af + (ay^d)&ah
	*(*uint8)(unsafe.Add(b, uint32(k+ag))) = uint8(ai)
	az = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aj = 8
	ak = (az^d)&ah + int32(uint32(ai)>>(uint(aj)%32))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(ak)
	u = 2
	al = ae - u
	if al != 0 {
		ae = al
		j = j - u
		af = int32(uint32(ak) >> (uint(aj) % 32))
		k = k - u
		goto l
	}
	l = t
	goto a
m:
	W = c - 1
	X = V + W
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	Y = U + (ax ^ d&255)
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(Y)
	Z = W
	aa = int32(uint32(Y) >> 8)
	ab = X
	ac = e + 15
	goto c
i:
	if y == 0 {
		goto n
	}
	o = 255
	if 128 < uint32(i&o) {
		goto o
	}
	if i&255 != 128 {
		goto p
	}
	if 2 <= uint32(c) {
		goto q
	}
	s = 0
r:
	d = 0 - s
	g = s
b:
	t = g + c
	if l1 == 0 {
		l = t
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(d)
	T = 1
	U = d & T
	V = l1 + g
	if c&T != 0 {
		goto m
	}
	Z = c
	aa = U
	ab = V + c
	ac = e + 16
	goto c
n:
	C = 0
	d = C
	g = base.B2i32(base.I32_extend8_s(i) < C)
	goto b
o:
	d = o
	g = 1
	goto b
p:
	d = o
	g = 0
	goto b
q:
	D = c - 1
	E = 3
	F = D & E
	G = 0
	if uint32(E) <= uint32(c-2) {
		goto s
	}
	K = G
	L = 1
t:
	N = F
	r = L + e - c + 16
	O = K
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	P = O | av
	Q = 1
	R = N - Q
	if R != 0 {
		N = R
		r = r + Q
		O = P
		goto u
	}
	S = P
v:
	s = base.B2i32(S != 0)
	goto r
s:
	f = e - c + 20
	H = G
	p = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(f-3))))
	q = ar | (as | (at | (H | au)))
	I = 4
	J = p + I
	if D&-4 != J {
		f = f + I
		H = q
		p = J
		goto w
	}
	if F == 0 {
		S = q
		goto v
	}
	K = q
	L = p + 5
	goto t
}
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ap, w, x, aq, e, n, y, h, z, c, A, o, B, C, D, E int32
	var f, F, p, ar, as, at, au, q, G, H, I, J, K, r, L, av int32
	var N, O, P, Q, s, d, g, t, R, S, T, aw, U, V, ax, W int32
	var X, Y, Z, aa, ab, ac, i, ad, j, ae, ay, af, ag, az, ah, ai int32
	var u, aj, k, ak, al int32
	var l, am, an, v, ao int64
	ap = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int64)(unsafe.Add(b, uint32(ap)))
	w = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if w&1 != 0 {
		goto d
	}
e:
	am = 0
	x = int32(uint32(w)>>1) & base.B2i32(l < am)
	if x != 0 {
		goto f
	}
	an = l
g:
	aq = m.G0
	e = aq - 16
	v = an
	n = 7
	y = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_wrap_i64(v)
	*(*uint8)(unsafe.Add(b, uint32(e+8+n))) = uint8(h)
	z = 1
	c = y + z
	ao = int64(uint64(v) >> 8)
	if ao != 0 {
		v = ao
		n = n - z
		y = c
		goto h
	}
	if c != 0 {
		goto i
	}
	if l1 == 0 {
		k = 1
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(aw)
	ak = 1
j:
	al = ak
k:
	m.StepsLeft = a
	return al
d:
	if l == 0 {
		al = -1
		goto k
	}
	goto e
f:
	an = am - l
	goto g
a:
	ak = k
	goto j
c:
	if c == 1 {
		k = t
		goto a
	}
	ab = 2
	ac = X
	i = aa - ab
	ad = Y
	j = Z - ab
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 1
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(i+ae))))
	af = 255
	ag = ad + (ay^d)&af
	*(*uint8)(unsafe.Add(b, uint32(j+ae))) = uint8(ag)
	az = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ah = 8
	ai = (az^d)&af + int32(uint32(ag)>>(uint(ah)%32))
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ai)
	u = 2
	aj = ac - u
	if aj != 0 {
		ac = aj
		i = i - u
		ad = int32(uint32(ai) >> (uint(ah) % 32))
		j = j - u
		goto l
	}
	k = t
	goto a
m:
	U = c - 1
	V = T + U
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	W = S + (ax ^ d&255)
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(W)
	X = U
	Y = int32(uint32(W) >> 8)
	Z = V
	aa = e + 15
	goto c
i:
	if x == 0 {
		goto n
	}
	o = 255
	if 128 < uint32(h&o) {
		goto o
	}
	if h&255 != 128 {
		goto p
	}
	if 2 <= uint32(c) {
		goto q
	}
	s = 0
r:
	d = 0 - s
	g = s
b:
	t = g + c
	if l1 == 0 {
		k = t
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(d)
	R = 1
	S = d & R
	T = l1 + g
	if c&R != 0 {
		goto m
	}
	X = c
	Y = S
	Z = T + c
	aa = e + 16
	goto c
n:
	A = 0
	d = A
	g = base.B2i32(base.I32_extend8_s(h) < A)
	goto b
o:
	d = o
	g = 1
	goto b
p:
	d = o
	g = 0
	goto b
q:
	B = c - 1
	C = 3
	D = B & C
	E = 0
	if uint32(C) <= uint32(c-2) {
		goto s
	}
	I = E
	J = 1
t:
	K = D
	r = J + e - c + 16
	L = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	N = L | av
	O = 1
	P = K - O
	if P != 0 {
		K = P
		r = r + O
		L = N
		goto u
	}
	Q = N
v:
	s = base.B2i32(Q != 0)
	goto r
s:
	f = e - c + 20
	F = E
	p = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(f-3))))
	q = ar | (as | (at | (F | au)))
	G = 4
	H = p + G
	if B&-4 != H {
		f = f + G
		F = q
		p = H
		goto w
	}
	if D == 0 {
		Q = q
		goto v
	}
	I = q
	J = p + 5
	goto t
}
func Fn6691(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, j, k, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == b {
		goto b
	}
	c = e
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h&1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = c + k
a:
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		d = b
		goto a
	}
	c = g
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return c + i - j
}
func Fn6694(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, d, g int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = e & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	m.StepsLeft = b - 1
	d = Fn11737(m, 20, 8993003, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	m.StepsLeft = b
	return base.B2i32(d != 0)
}
func Fn6695(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = -4294967296
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	f = e | 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+24)) = uint8(f)
	m.StepsLeft = a - 1
	d = Fn11737(m, 20, 8993003, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	m.StepsLeft = a
	return base.B2i32(d != 0)
}
func Fn6696(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, d int32
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6689(m, l0, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11740(m, i, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	d = 1
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn6697(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	c = Fn11737(m, 20, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
		g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		*(*int32)(unsafe.Add(b, uint32(c))) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
		h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
		d = 1
	} else {
		d = 0
	}
	m.StepsLeft = a
	return d
}
func Fn6725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	m.StepsLeft = a - 1
	h = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn6726(m, l0, l1, h, 4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	c = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8625266)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	m.StepsLeft = a - 1
	h = Fn6726(m, l0, l1, l2, 5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	c = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8624878)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, l2)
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
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8516889)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 197, d, d)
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
}
func Fn6742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, l2)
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
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8516882)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 198, d, d)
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
}
func Fn6756(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11491(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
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
func Fn6768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, b, e, g, i, j, f int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	e = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = e
	g = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if g == e {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6239(m, g, b+4)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = i
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn6786(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	_ = g
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn18532(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = d
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn6805(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i int32
	e = *(*int32)(unsafe.Add(b, _consts[118]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 13225160)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	m.StepsLeft = a
	return c
a:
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
	Fn11733(m, 8993003, 0, 8410691)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 14, 524302, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn6862(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6645(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6264(m, f, 3207)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11740(m, h, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6900(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var c, g, h, e, d, f, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c < g {
		h = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = c
		d = h + c<<2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(b, uint32(d))) = 0
			f = e + 1
			i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			if f < i {
				e = f
				d = d + 4
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	d = Fn6501(m, l1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	g = Fn6501(m, l2, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	j = Fn6501(m, l3, i)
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
d:
	m.StepsLeft = a
	return 1
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, h, i, j, k, l, g, d int32
	e = 1
	if l1 == 0 {
		d = e
		goto a
	}
	f = l1
	c = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+108))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		goto d
	}
	d = 0
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 0
d:
	g = f - 1
	if g != 0 {
		f = g
		c = c + 4
		goto b
	}
	d = e
	goto a
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, y, e, z, A, B, C, D, f, r, E, s, g, F, c int32
	var h, d, i, t, j, u, G, H, k, l, v, n, I, J, o, K int32
	var L, w, x int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn6432(m, l4)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn6925(m, e, l3, q, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn6924(m, l1, l2, e, q, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = base.B2i32(C != 0)
b:
	if l4 != 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if r != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	F = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	c = *(*int32)(unsafe.Add(a, uint32(F+s<<2)))
	if uint32(g) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	d = g - c
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = h - d
	i = 1
	t = (h - i) & 15
	if d&i == 0 {
		k = d
		l = t
		goto e
	}
	j = 1
	u = d - j
	if h&15 != j {
		k = u
		l = t - j
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	k = u
	l = 15
e:
	if g == c+i {
		goto d
	}
	v = k
	n = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto i
	}
	o = n - 1
j:
	if o != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = L
	w = 15
l:
	x = v - 2
	if x != 0 {
		v = x
		n = w
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = r - 1
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = J
	o = 15
	goto j
k:
	w = o - 1
	goto l
}
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l4)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411201)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 152, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	f = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l5)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+52))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400739)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 152, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a - 1
	f = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+192))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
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
	Fn11733(m, 8993003, 0, 8543827)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 170, d, d)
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
}
func Fn7024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+196))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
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
	Fn11733(m, 8993003, 0, 8631915)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 170, d, d)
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
}
func Fn7025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+200))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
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
	Fn11733(m, 8993003, 0, 8631866)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 170, d, d)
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
}
func Fn7034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, c int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	g = Fn6501(m, e, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	k = Fn6501(m, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	m.StepsLeft = a - 1
	p = Fn6501(m, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = r
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn7055(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, d, h, c, e, i, j, n, o, f, p, k, q, r, s int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	d = l
f:
	if 0 < d {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6249(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	d = -1
	goto f
g:
	h = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = 0
	if c == e {
		f = e
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i == 0 {
		f = e
		goto b
	}
	j = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n+j<<2)))
	f = o
b:
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	k = h - 1
	if k != 0 {
		h = k
		goto i
	}
	goto h
a:
	m.StepsLeft = a
	return
}
func Fn7097(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, c, i, j, k, l, n, o, p int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	if c == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, j, k)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn7112(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, e int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = d - c
	if d <= c {
		goto b
	}
	e = c
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 1
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	g = Fn6315(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		e = g
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn7114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h, i, j int32
	_ = i
	m.StepsLeft = a - 1
	d = Fn6779(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11736(m, 8, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6315(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h, i, j int32
	_ = i
	m.StepsLeft = a - 1
	d = Fn7101(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11736(m, 8, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6315(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var H, g, t, I, ah, c, d, h, J, ai, u, i, K, aj, f, j int32
	var v, n, w, L, o, N, ak, x, O, al, y, P, Q, am, z, R int32
	var an, A, B, S, ao, T, ap, aq, U, C, e, k, V, W, X, ar int32
	var D, Y, as, E, Z, aa, at, p, ab, au, q, r, ac, ad, ae, F int32
	var af, ag, av, aw, ax, l, s, G int32
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == H {
		G = 1
		goto c
	}
	t = l0 + 8
	I = 0
	if l0 == I {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if ah&2 == 0 {
		goto d
	}
	c = 10745184
i:
	if g <= 0 {
		goto j
	}
	d = g
	h = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if J < 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J+c))))
	if ai != 224 {
		goto e
	}
	u = 1
	if u < d {
		d = d - u
		h = h + u
		goto k
	}
	s = 0
f:
	if s < 0 {
		G = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	G = 1
c:
	m.StepsLeft = b
	return G
d:
	c = 10745312
	goto i
a:
	s = l
	goto f
b:
	v = -1
	if f&3 != 0 {
		l = v
		goto a
	}
	if f == 0 {
		goto l
	}
	if 5 <= f {
		goto m
	}
	e = l1
	k = j
	V = 3
n:
	W = 255
	X = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= X {
		goto o
	}
	D = W
p:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 0 <= Y {
		goto q
	}
	E = W
r:
	Z = 255
	aa = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= aa {
		goto s
	}
	p = Z
t:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	if 0 <= ab {
		goto u
	}
	q = Z
v:
	if base.I32_extend8_s(D|E|p|q) < 0 {
		l = v
		goto a
	}
	r = 255
	ac = E&r<<12 | D&r<<18
	ad = p << 6 & 16320
	ae = ac | ad
	F = int32(uint32(ac) >> 16)
	af = 61
	ag = base.B2i32(q&r == af) + base.B2i32(p&r == af)
	switch ag - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	aw = q | ad
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aw)
	ax = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ax)
g:
	l = V - ag
	goto a
j:
	f = g
	j = t
	goto b
e:
	if uint32(d) < 4 {
		goto y
	}
	i = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(t+g-1+i))))
	if K < 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K+c))))
	if aj&236 != 224 {
		goto h
	}
	if 4 < d+i {
		i = i - 1
		goto z
	}
	l = -1
	goto a
y:
	f = d
	j = h
	goto b
A:
	f = d + i
	j = h
	goto b
h:
	goto A
l:
	s = 0
	goto f
m:
	n = 0
	w = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 255
	o = j + w
	N = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= N {
		goto C
	}
	x = L
D:
	O = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	if 0 <= O {
		goto E
	}
	y = L
F:
	P = 255
	Q = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	if 0 <= Q {
		goto G
	}
	z = P
H:
	R = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	if 0 <= R {
		goto I
	}
	A = P
J:
	if base.I32_extend8_s(x|y|z|A) < 0 {
		l = v
		goto a
	}
	B = n + l1
	S = z << 6
	ao = A | S
	*(*uint8)(unsafe.Add(a, uint32(B+2))) = uint8(ao)
	T = y << 12
	ap = int32(uint32(T|S&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(ap)
	aq = int32(uint32(T&983040|x<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aq)
	U = n + 3
	C = w + 4
	if C < f-4 {
		n = U
		w = C
		goto B
	}
	e = U + l1
	k = j + C
	V = n + 6
	goto n
C:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(N+c))))
	x = ak
	goto D
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(O+c))))
	y = al
	goto F
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+Q))))
	z = am
	goto H
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+R))))
	A = an
	goto J
o:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(X+c))))
	D = ar
	goto p
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Y+c))))
	E = as
	goto r
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+aa))))
	p = at
	goto t
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ab+c))))
	q = au
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	av = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(av)
	goto g
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	goto g
}
func Fn7183(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 3
	c = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	return
}
func Fn7195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, c, d, D, E, x, i, ac, j, F, k, G, H, ad, I, ae int32
	var J, K, l, y, e, f, L, N, z, n, af, o, O, p, P, Q int32
	var ag, R, ah, S, T, q, A, g, h, U, V, B, r, ai, s, W int32
	var t, X, Y, aj, Z, ak, aa, ab, u, C, v int32
	w = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto h
	}
	D = w
i:
	if D == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto k
	}
	i = 1
l:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != ac {
		l = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F < j {
		l = i
		goto a
	}
	if F <= j {
		goto m
	}
n:
	if x != 0 {
		goto o
	}
	K = -1
p:
	l = K
a:
	y = l
e:
	if y != 0 {
		v = w
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto q
	}
	L = 0
r:
	if L == 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 0 {
		goto t
	}
	n = 1
u:
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != af {
		q = n
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if O < o {
		q = n
		goto c
	}
	if O <= o {
		goto v
	}
w:
	if z != 0 {
		goto x
	}
	T = -1
y:
	q = T
c:
	A = q
f:
	if A != 0 {
		v = w
		goto b
	}
	if l2 != 0 {
		v = 1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != 0 {
		goto z
	}
	U = 0
A:
	if U == 0 {
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != 0 {
		goto C
	}
	r = 1
D:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B != ai {
		u = r
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W < s {
		u = r
		goto d
	}
	if W <= s {
		goto E
	}
F:
	if B != 0 {
		goto G
	}
	ab = -1
H:
	u = ab
d:
	C = u
g:
	v = base.B2i32(C == 0)
b:
	m.StepsLeft = b
	return v
h:
	D = c
	goto i
j:
	if c != 0 {
		goto I
	}
	E = base.B2i32(d != 0)
J:
	y = E
	goto e
I:
	E = -1
	goto J
k:
	i = -1
	goto l
m:
	k = j<<2 - 4
	G = j + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G - 1
	if H <= 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(ad+k)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(ae+k)))
	if uint32(J) < uint32(I) {
		l = i
		goto a
	}
	if uint32(J) <= uint32(I) {
		k = k - 4
		G = H
		goto K
	}
	goto n
L:
	y = 0
	goto e
o:
	K = 1
	goto p
q:
	L = e
	goto r
s:
	if e != 0 {
		goto M
	}
	N = base.B2i32(f != 0)
N:
	A = N
	goto f
M:
	N = -1
	goto N
t:
	n = -1
	goto u
v:
	p = o<<2 - 4
	P = o + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P - 1
	if Q <= 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(ag+p)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(ah+p)))
	if uint32(S) < uint32(R) {
		q = n
		goto c
	}
	if uint32(S) <= uint32(R) {
		p = p - 4
		P = Q
		goto O
	}
	goto w
P:
	A = 0
	goto f
x:
	T = 1
	goto y
z:
	U = g
	goto A
B:
	if g != 0 {
		goto Q
	}
	V = base.B2i32(h != 0)
R:
	C = V
	goto g
Q:
	V = -1
	goto R
C:
	r = -1
	goto D
E:
	t = s<<2 - 4
	X = s + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X - 1
	if Y <= 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(aj+t)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(ak+t)))
	if uint32(aa) < uint32(Z) {
		u = r
		goto d
	}
	if uint32(aa) <= uint32(Z) {
		t = t - 4
		X = Y
		goto S
	}
	goto F
T:
	C = 0
	goto g
G:
	ab = 1
	goto H
}
func Fn7205(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, j, e, k int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	Fn7211(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		d = i
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn7211(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6271(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11491(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7223(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6271(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11491(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7231(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if e == f {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	d = g
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	goto b
e:
	d = 0
	goto f
g:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
}
func Fn7234(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if base.B2i32(c == 6)|base.B2i32(c == 912) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn8230(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435384)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 127, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, H, q, l, c, I, d, r, e, s, t, J, u, K, v, w int32
	var f, n, x, y, o, g, L, h, z, i, A, B, N, C, O, D int32
	var E, j, p, F, P, G int32
	_ = H
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	if base.B2i32(l0 == k)|base.B2i32(l1 == k) != 0 {
		goto e
	}
	H = 13188376
	if l1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto g
	}
	c = 1
h:
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	if l != I {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	if r < d {
		f = c
		goto a
	}
	if r <= d {
		goto i
	}
j:
	if l != 0 {
		goto k
	}
	w = -1
l:
	f = w
a:
	n = f
c:
	if n < 0 {
		goto m
	}
	if l0 != 0 {
		goto n
	}
	x = 0
o:
	if x == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != 0 {
		goto q
	}
	g = 1
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != L {
		j = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z < h {
		j = g
		goto b
	}
	if z <= h {
		goto s
	}
t:
	if o != 0 {
		goto u
	}
	E = -1
v:
	j = E
b:
	p = j
d:
	if p < 0 {
		goto w
	}
	F = 32
x:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = F | P
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	m.StepsLeft = b
	return 0
e:
	G = 64
	goto y
f:
	if l1 != 0 {
		goto z
	}
	q = 1
A:
	n = q
	goto c
z:
	q = -1
	goto A
g:
	c = -1
	goto h
i:
	e = d<<2 - 4
	s = d + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s - 1
	if t <= 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(J+e)))
	K = *(*int32)(unsafe.Add(a, _consts[121]))
	v = *(*int32)(unsafe.Add(a, uint32(K+e)))
	if uint32(v) < uint32(u) {
		f = c
		goto a
	}
	if uint32(v) <= uint32(u) {
		e = e - 4
		s = t
		goto B
	}
	goto j
C:
	n = 0
	goto c
k:
	w = 1
	goto l
m:
	F = 16
	goto x
n:
	x = l1
	goto o
p:
	if l1 != 0 {
		goto D
	}
	y = base.B2i32(l0 != 0)
E:
	p = y
	goto d
D:
	y = -1
	goto E
q:
	g = -1
	goto r
s:
	i = h<<2 - 4
	A = h + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B <= 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(N+i)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(O+i)))
	if uint32(D) < uint32(C) {
		j = g
		goto b
	}
	if uint32(D) <= uint32(C) {
		i = i - 4
		A = B
		goto F
	}
	goto t
G:
	p = 0
	goto d
u:
	E = 1
	goto v
w:
	m.StepsLeft = b
	return 1
}
func Fn7280(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, j, k, l, a6, ad, a7, n, g, ae, af, ag, o, ah, ai, p int32
	var q, aj, ak, r, s, al, t, u, am, v, w, an, ao, ap, aq, ar int32
	var as, at, au, a8, x, av, aw, y, ax, z, A, ay, B, C, az, D int32
	var E, aA, aB, F, aC, aD, h, f, G, H, I, a9, aE, ba, J, i int32
	var aF, aG, aH, K, aI, aJ, L, N, aK, aL, O, P, aM, Q, R, aN int32
	var S, T, aO, aP, aQ, aR, aS, aT, aU, aV, bb, U, aW, aX, V, aY int32
	var W, X, aZ, Y, Z, a0, aa, ab, a1, a2, c, d, a3, a4, a5, ac int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aC != 0 {
		goto f
	}
	aD = -1
g:
	h = aD
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto i
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = H - 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a9&4 != 0 {
		goto j
	}
	if H == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(bb+I<<2)))
	aW = 0
	aX = 16
	V = int32(uint32(U) >> (uint(aX) % 32))
	if V != 0 {
		goto l
	}
	aY = aW
m:
	if V != 0 {
		goto n
	}
	W = U
o:
	X = int32(uint32(W) >> 8)
	if X != 0 {
		goto p
	}
	aZ = 0
q:
	if X != 0 {
		goto r
	}
	Y = W
s:
	Z = int32(uint32(Y) >> 4)
	if Z != 0 {
		goto t
	}
	a0 = 0
u:
	if Z != 0 {
		goto v
	}
	aa = Y
w:
	ab = int32(uint32(aa) >> 2)
	if ab != 0 {
		goto x
	}
	a1 = 0
y:
	if ab != 0 {
		goto z
	}
	a2 = aa
A:
	c = I<<5 | base.B2i32(U != aW) | aY | aZ | a0 | a1 + base.B2i32(1 < uint32(a2))
b:
	if 15359 < c {
		d = 256
		goto a
	}
	if 7679 < c {
		d = 192
		goto a
	}
	if 3071 < c {
		d = 128
		goto a
	}
	if 2047 < c {
		d = 112
		goto a
	}
	if c < 1024 {
		goto B
	}
	d = 80
a:
	if h != -1 {
		goto C
	}
	a5 = d
D:
	ac = a5
c:
	m.StepsLeft = b
	return ac
e:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = k - 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a6&4 != 0 {
		goto E
	}
	if k == 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(a8+l<<2)))
	av = 0
	aw = 16
	y = int32(uint32(x) >> (uint(aw) % 32))
	if y != 0 {
		goto G
	}
	ax = av
H:
	if y != 0 {
		goto I
	}
	z = x
J:
	A = int32(uint32(z) >> 8)
	if A != 0 {
		goto K
	}
	ay = 0
L:
	if A != 0 {
		goto M
	}
	B = z
N:
	C = int32(uint32(B) >> 4)
	if C != 0 {
		goto O
	}
	az = 0
P:
	if C != 0 {
		goto Q
	}
	D = B
R:
	E = int32(uint32(D) >> 2)
	if E != 0 {
		goto S
	}
	aA = 0
T:
	if E != 0 {
		goto U
	}
	aB = D
V:
	F = l<<5 | base.B2i32(x != av) | ax | ay | az | aA + base.B2i32(1 < uint32(aB))
d:
	h = F
	goto h
E:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < ad {
		goto W
	}
	at = j
X:
	if k != 0 {
		goto Y
	}
	au = 0
Z:
	F = au
	goto d
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	n = a7
	g = l
	ae = j
	af = ad
	ag = j
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto ab
	}
	o = -1
ac:
	ah = 0
	ai = 16
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	q = int32(uint32(p) >> (uint(ai) % 32))
	if q != 0 {
		goto ad
	}
	aj = ah
ae:
	ak = 0
	if q != 0 {
		goto af
	}
	r = p
ag:
	s = int32(uint32(r) >> 8)
	if s != 0 {
		goto ah
	}
	al = ak
ai:
	if s != 0 {
		goto aj
	}
	t = r
ak:
	u = int32(uint32(t) >> 4)
	if u != 0 {
		goto al
	}
	am = 0
am:
	if u != 0 {
		goto an
	}
	v = t
ao:
	w = int32(uint32(v) >> 2)
	if w != 0 {
		goto ap
	}
	an = 0
aq:
	if w != 0 {
		goto ar
	}
	ao = v
as:
	if g != 0 {
		goto at
	}
	ap = aj | base.B2i32(p != ak) | al | am | an + base.B2i32(1 < uint32(ao))
au:
	aq = (o^-1)&32 + ae + ap
	ar = 1
	as = af - ar
	if as != 0 {
		n = n + 4
		g = g - ar
		ae = aq
		af = as
		ag = o
		goto aa
	}
	at = aq
	goto X
ab:
	o = ag
	goto ac
ad:
	aj = ai
	goto ae
af:
	r = q
	goto ag
ah:
	al = 8
	goto ai
aj:
	t = s
	goto ak
al:
	am = 4
	goto am
an:
	v = u
	goto ao
ap:
	an = 2
	goto aq
ar:
	ao = w
	goto as
at:
	ap = ah
	goto au
Y:
	au = at
	goto Z
F:
	F = 0
	goto d
G:
	ax = aw
	goto H
I:
	z = y
	goto J
K:
	ay = 8
	goto L
M:
	B = A
	goto N
O:
	az = 4
	goto P
Q:
	D = C
	goto R
S:
	aA = 2
	goto T
U:
	aB = E
	goto V
f:
	aD = aC
	goto g
i:
	m.StepsLeft = b
	return -1
j:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < aE {
		goto av
	}
	aU = G
aw:
	if H != 0 {
		goto ax
	}
	aV = 0
ay:
	c = aV
	goto b
av:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	J = ba
	i = I
	aF = G
	aG = aE
	aH = G
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto aA
	}
	K = -1
aB:
	aI = 0
	aJ = 16
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	N = int32(uint32(L) >> (uint(aJ) % 32))
	if N != 0 {
		goto aC
	}
	aK = aI
aD:
	aL = 0
	if N != 0 {
		goto aE
	}
	O = L
aF:
	P = int32(uint32(O) >> 8)
	if P != 0 {
		goto aG
	}
	aM = aL
aH:
	if P != 0 {
		goto aI
	}
	Q = O
aJ:
	R = int32(uint32(Q) >> 4)
	if R != 0 {
		goto aK
	}
	aN = 0
aL:
	if R != 0 {
		goto aM
	}
	S = Q
aN:
	T = int32(uint32(S) >> 2)
	if T != 0 {
		goto aO
	}
	aO = 0
aP:
	if T != 0 {
		goto aQ
	}
	aP = S
aR:
	if i != 0 {
		goto aS
	}
	aQ = aK | base.B2i32(L != aL) | aM | aN | aO + base.B2i32(1 < uint32(aP))
aT:
	aR = (K^-1)&32 + aF + aQ
	aS = 1
	aT = aG - aS
	if aT != 0 {
		J = J + 4
		i = i - aS
		aF = aR
		aG = aT
		aH = K
		goto az
	}
	aU = aR
	goto aw
aA:
	K = aH
	goto aB
aC:
	aK = aJ
	goto aD
aE:
	O = N
	goto aF
aG:
	aM = 8
	goto aH
aI:
	Q = P
	goto aJ
aK:
	aN = 4
	goto aL
aM:
	S = R
	goto aN
aO:
	aO = 2
	goto aP
aQ:
	aP = T
	goto aR
aS:
	aQ = aI
	goto aT
ax:
	aV = aU
	goto ay
k:
	c = 0
	goto b
l:
	aY = aX
	goto m
n:
	W = V
	goto o
p:
	aZ = 8
	goto q
r:
	Y = X
	goto s
t:
	a0 = 4
	goto u
v:
	aa = Z
	goto w
x:
	a1 = 2
	goto y
z:
	a2 = ab
	goto A
B:
	ac = 0
	goto c
C:
	if h < 160 {
		goto aU
	}
	a3 = int32(uint32(h) >> 1)
	if uint32(a3) < uint32(d) {
		goto aV
	}
	a4 = d
aW:
	a5 = a4
	goto D
aU:
	ac = 0
	goto c
aV:
	a4 = a3
	goto aW
}
func Fn7289(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, b, d, e, j, f, g, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if d != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return h
a:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	m.StepsLeft = a - 1
	e = Fn7006(m, b+8, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = 0
	if f < e {
		goto d
	}
	g = f
e:
	h = g
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	g = e
	goto e
}
func Fn7365(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn11740(m, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn7374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, i, e, j, f, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	if c != 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8422064)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 60, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	k = Fn6261(m, f, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return base.B2i32(0 < k)
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7406(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn8024(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6418(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8226(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn11740(m, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7409(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, f, k, g int32
	m.StepsLeft = a - 1
	c = Fn7408(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = d + 1
	if base.B2i32(0 < d) == 0 {
		goto c
	}
	g = c
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, e, 8452186)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 786691, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = e
	goto d
}
func Fn7413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l4)))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
	} else {
	}
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
	} else {
	}
	if l3 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l4)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = g
	} else {
	}
	return 1
}
func Fn7433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, g, h, c, d, o, p, q, e, i, f, r, j, s, t, u int32
	var k, l int32
	if l0 == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = n
d:
	h = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = h + 1
	if g <= c {
		goto f
	}
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(c < d) != 0 {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o <= c {
		e = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p+c<<2)))
	e = q
a:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(i)+12))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = f - r
	if j != 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+16))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn18572(m, s, t, f)
	b = m.M
	a = m.StepsLeft
	k = u
i:
	l = k
j:
	if l != 0 {
		h = c
		goto e
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return -1
c:
	g = -1
	goto d
f:
	m.StepsLeft = a
	return -1
g:
	k = j
	goto i
h:
	l = 0
	goto j
}
func Fn7528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, k, t, u, l, v, d, e, f, g, h, i, n, o, p, j int32
	var q, c, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if d < e {
		goto b
	}
	f = e
c:
	g = 0
	if f == g {
		c = g
		goto a
	}
	h = t
	i = v
	n = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == p {
		goto e
	}
	c = o - p
a:
	if c != 0 {
		goto f
	}
	r = d - e
g:
	m.StepsLeft = b
	return r
b:
	f = d
	goto c
e:
	j = 1
	q = n - j
	if q != 0 {
		h = h + j
		i = i + j
		n = q
		goto d
	}
	c = g
	goto a
f:
	r = c
	goto g
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8993003
	m.StepsLeft = a - 1
	f = Fn6342(m, l2, 8503683, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7086(m, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = base.B2i32(h != 0)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn7555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8993003
	m.StepsLeft = a - 1
	f = Fn6342(m, l2, 8503683, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7547(m, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = base.B2i32(0 < h)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn7560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = c + 12
	m.StepsLeft = a - 1
	Fn8482(m, 8406510, f, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn8482(m, 8627481, h, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(c)+12))
		m.G0 = c + 16
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7580(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11491(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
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
func Fn7614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, g, h, f, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return -1
b:
	d = 0
	m.StepsLeft = a - 1
	g = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, d, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return g
	}
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn7643(m, c, l2, l3, 8723054)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6330(m, l2, 8992977)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn7643(m, i, l2, l3, 8747286)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7649(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k int32
	m.StepsLeft = a - 1
	d = Fn8464(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn7917(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+133)))
	if k&32 == 0 {
		goto d
	}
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
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8739148)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 108, c, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return 0
}
func Fn7655(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn7651(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8429435)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 786690, c, c)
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
c:
	m.StepsLeft = a - 1
	h = Fn7650(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, e, h, i, j, f, k, l, n int32
	if l1 < 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		c = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l1
		c = l1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = 0
	if base.B2i32(d == e)|base.B2i32(c < e) != 0 {
		f = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if h <= c {
			f = 0
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			j = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
			f = j
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return l
}
func Fn7663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, f, g int32
	m.StepsLeft = a - 1
	b = Fn11737(m, 152, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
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
	*(*int32)(unsafe.Add(c, uint32(b)+144)) = l0
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6295(m, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+148)) = d
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11740(m, b, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return b
e:
	m.StepsLeft = a
	return b
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8993003
	m.StepsLeft = a - 1
	f = Fn6342(m, l2, 8503683, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn6545(m, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = base.B2i32(0 < h)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn7804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, i, f int32
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = l1
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	m.StepsLeft = a - 1
	Fn11740(m, g, 8993003, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = d
	if l2 == d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6295(m, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = e
	if e == 0 {
		f = c
		goto c
	}
a:
	f = 1
c:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn7832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, bg, af, bh, j, e, ag, ah, ai, k, aj, ak, l int32
	var n, al, am, o, p, an, q, r, ao, s, t, ap, aq, ar, as, at int32
	var au, av, aw, bi, u, ax, ay, v, az, w, x, aA, y, z, aB, A int32
	var B, aC, aD, C, aE, bj, D, aF, E, F, aG, aH, aI, bk, aJ, G int32
	var aK, H, d, aL, bl, bm, aM, aN, aO, aP, aQ, I, J, K, bn, aR int32
	var bo, L, f, aS, aT, aU, N, aV, aW, O, P, aX, aY, Q, R, aZ int32
	var S, T, a0, U, V, a1, a2, a3, a4, a5, a6, a7, a8, bp, W, a9 int32
	var ba, X, bb, Y, Z, bc, aa, ab, bd, ac, ad, be, bf, ae, bq int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = h - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bg&4 != 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(bi+i<<2)))
	ax = 0
	ay = 16
	v = int32(uint32(u) >> (uint(ay) % 32))
	if v != 0 {
		goto g
	}
	az = ax
h:
	if v != 0 {
		goto i
	}
	w = u
j:
	x = int32(uint32(w) >> 8)
	if x != 0 {
		goto k
	}
	aA = 0
l:
	if x != 0 {
		goto m
	}
	y = w
n:
	z = int32(uint32(y) >> 4)
	if z != 0 {
		goto o
	}
	aB = 0
p:
	if z != 0 {
		goto q
	}
	A = y
r:
	B = int32(uint32(A) >> 2)
	if B != 0 {
		goto s
	}
	aC = 0
t:
	if B != 0 {
		goto u
	}
	aD = A
v:
	C = i<<5 | base.B2i32(u != ax) | az | aA | aB | aC + base.B2i32(1 < uint32(aD))
b:
	aE = C & 7
	if l1 != 0 {
		goto w
	}
x:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = J - 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bn&4 != 0 {
		goto y
	}
	if J == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(bp+K<<2)))
	a9 = 0
	ba = 16
	X = int32(uint32(W) >> (uint(ba) % 32))
	if X != 0 {
		goto A
	}
	bb = a9
B:
	if X != 0 {
		goto C
	}
	Y = W
D:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto E
	}
	bc = 0
F:
	if Z != 0 {
		goto G
	}
	aa = Y
H:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto I
	}
	bd = 0
J:
	if ab != 0 {
		goto K
	}
	ac = aa
L:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto M
	}
	be = 0
N:
	if ad != 0 {
		goto O
	}
	bf = ac
P:
	ae = K<<5 | base.B2i32(W != a9) | bb | bc | bd | be + base.B2i32(1 < uint32(bf))
c:
	bq = base.I32_div_s(ae+7, int32(8))
	m.StepsLeft = b
	return bq + base.B2i32(aE == 0)
d:
	m.StepsLeft = b
	return -1
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < af {
		goto Q
	}
	av = g
R:
	if h != 0 {
		goto S
	}
	aw = 0
T:
	C = aw
	goto b
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bh
	e = i
	ag = g
	ah = af
	ai = g
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto V
	}
	k = -1
W:
	aj = 0
	ak = 16
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	n = int32(uint32(l) >> (uint(ak) % 32))
	if n != 0 {
		goto X
	}
	al = aj
Y:
	am = 0
	if n != 0 {
		goto Z
	}
	o = l
aa:
	p = int32(uint32(o) >> 8)
	if p != 0 {
		goto ab
	}
	an = am
ac:
	if p != 0 {
		goto ad
	}
	q = o
ae:
	r = int32(uint32(q) >> 4)
	if r != 0 {
		goto af
	}
	ao = 0
ag:
	if r != 0 {
		goto ah
	}
	s = q
ai:
	t = int32(uint32(s) >> 2)
	if t != 0 {
		goto aj
	}
	ap = 0
ak:
	if t != 0 {
		goto al
	}
	aq = s
am:
	if e != 0 {
		goto an
	}
	ar = al | base.B2i32(l != am) | an | ao | ap + base.B2i32(1 < uint32(aq))
ao:
	as = (k^-1)&32 + ag + ar
	at = 1
	au = ah - at
	if au != 0 {
		j = j + 4
		e = e - at
		ag = as
		ah = au
		ai = k
		goto U
	}
	av = as
	goto R
V:
	k = ai
	goto W
X:
	al = ak
	goto Y
Z:
	o = n
	goto aa
ab:
	an = 8
	goto ac
ad:
	q = p
	goto ae
af:
	ao = 4
	goto ag
ah:
	s = r
	goto ai
aj:
	ap = 2
	goto ak
al:
	aq = t
	goto am
an:
	ar = aj
	goto ao
S:
	aw = av
	goto T
f:
	C = 0
	goto b
g:
	az = ay
	goto h
i:
	w = v
	goto j
k:
	aA = 8
	goto l
m:
	y = x
	goto n
o:
	aB = 4
	goto p
q:
	A = z
	goto r
s:
	aC = 2
	goto t
u:
	aD = B
	goto v
w:
	if aE != 0 {
		goto ap
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bj)
	D = l1 + 1
aq:
	aF = 0
	m.StepsLeft = b - 1
	E = Fn6495(m, c)
	a = m.M
	b = m.StepsLeft
	F = base.I32_div_s(E+7, int32(8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG == aF {
		goto ar
	}
	if uint32(E+14) < 15 {
		goto a
	}
	aH = 1
	aI = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = 2
	G = aI - bk<<(uint(aJ)%32)
	aK = aI
	H = F
	d = aF
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 31
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+d&-4)))
	aM = 255
	aN = G >> (uint(aL) % 32) & int32(uint32(bm)>>(uint(d<<3)%32)) & aM
	aO = aN + aK
	*(*uint8)(unsafe.Add(a, uint32(H+(D-aH)))) = uint8(aO)
	aP = 1
	aQ = H - aP
	if aQ != 0 {
		G = G + aP
		aK = base.B2i32(uint32(aO&aM) < uint32(aN))
		H = aQ
		d = int32(uint32(d+(aH-aG<<(uint(aJ)%32)))>>(uint(aL)%32)) + d
		goto as
	}
a:
	goto x
ap:
	D = l1
	goto aq
ar:
	if uint32(E+14) < 15 {
		goto a
	}
	if F == 0 {
		goto a
	}
	base.MemoryFill(m, D, int32(0), F)
	goto a
y:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < aR {
		goto at
	}
	a7 = I
au:
	if J != 0 {
		goto av
	}
	a8 = 0
aw:
	ae = a8
	goto c
at:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bo
	f = K
	aS = I
	aT = aR
	aU = I
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto ay
	}
	N = -1
az:
	aV = 0
	aW = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(aW) % 32))
	if P != 0 {
		goto aA
	}
	aX = aV
aB:
	aY = 0
	if P != 0 {
		goto aC
	}
	Q = O
aD:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto aE
	}
	aZ = aY
aF:
	if R != 0 {
		goto aG
	}
	S = Q
aH:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto aI
	}
	a0 = 0
aJ:
	if T != 0 {
		goto aK
	}
	U = S
aL:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto aM
	}
	a1 = 0
aN:
	if V != 0 {
		goto aO
	}
	a2 = U
aP:
	if f != 0 {
		goto aQ
	}
	a3 = aX | base.B2i32(O != aY) | aZ | a0 | a1 + base.B2i32(1 < uint32(a2))
aR:
	a4 = (N^-1)&32 + aS + a3
	a5 = 1
	a6 = aT - a5
	if a6 != 0 {
		L = L + 4
		f = f - a5
		aS = a4
		aT = a6
		aU = N
		goto ax
	}
	a7 = a4
	goto au
ay:
	N = aU
	goto az
aA:
	aX = aW
	goto aB
aC:
	Q = P
	goto aD
aE:
	aZ = 8
	goto aF
aG:
	S = R
	goto aH
aI:
	a0 = 4
	goto aJ
aK:
	U = T
	goto aL
aM:
	a1 = 2
	goto aN
aO:
	a2 = V
	goto aP
aQ:
	a3 = aV
	goto aR
av:
	a8 = a7
	goto aw
z:
	ae = 0
	goto c
A:
	bb = ba
	goto B
C:
	Y = X
	goto D
E:
	bc = 8
	goto F
G:
	aa = Z
	goto H
I:
	bd = 4
	goto J
K:
	ac = ab
	goto L
M:
	be = 2
	goto N
O:
	bf = ad
	goto P
}
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e int32
	switch l0 {
	case 0:
		goto b
	default:
		e = 1
	case 2:
		goto c
	}
d:
	m.StepsLeft = a
	return e
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn7301(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	e = 2
	goto d
b:
	m.StepsLeft = a - 1
	c = Fn7300(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c != 0 {
		goto e
	}
	d = 0
f:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	d = 2
	goto f
}
func Fn7859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, ac, ad, ae, af, e, f, g, ag, B, ah, h, c, C, D, E int32
	var i, F, G, j, k, H, I, l, n, J, o, p, K, q, r, L int32
	var N, O, P, Q, R, S, T, ai, s, U, V, t, W, u, v, X int32
	var w, x, Y, y, z, Z, aa, A, d int32
	m.StepsLeft = a - 1
	ab = Fn6464(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ad == 0 {
		d = 0
		goto a
	}
	m.StepsLeft = a - 1
	ae = Fn6478(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		d = -1
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = f - 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if ag&4 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(ai+g<<2)))
	U = 0
	V = 16
	t = int32(uint32(s) >> (uint(V) % 32))
	if t != 0 {
		goto f
	}
	W = U
g:
	if t != 0 {
		goto h
	}
	u = s
i:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto j
	}
	X = 0
k:
	if v != 0 {
		goto l
	}
	w = u
m:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto n
	}
	Y = 0
o:
	if x != 0 {
		goto p
	}
	y = w
q:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto r
	}
	Z = 0
s:
	if z != 0 {
		goto t
	}
	aa = y
u:
	A = g<<5 | base.B2i32(s != U) | W | X | Y | Z + base.B2i32(1 < uint32(aa))
c:
	d = base.B2i32(l3>>1-100 < A)
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < B {
		goto v
	}
	S = e
w:
	if f != 0 {
		goto x
	}
	T = 0
y:
	A = T
	goto c
v:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = ah
	c = g
	C = e
	D = B
	E = e
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto A
	}
	i = -1
B:
	F = 0
	G = 16
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	k = int32(uint32(j) >> (uint(G) % 32))
	if k != 0 {
		goto C
	}
	H = F
D:
	I = 0
	if k != 0 {
		goto E
	}
	l = j
F:
	n = int32(uint32(l) >> 8)
	if n != 0 {
		goto G
	}
	J = I
H:
	if n != 0 {
		goto I
	}
	o = l
J:
	p = int32(uint32(o) >> 4)
	if p != 0 {
		goto K
	}
	K = 0
L:
	if p != 0 {
		goto M
	}
	q = o
N:
	r = int32(uint32(q) >> 2)
	if r != 0 {
		goto O
	}
	L = 0
P:
	if r != 0 {
		goto Q
	}
	N = q
R:
	if c != 0 {
		goto S
	}
	O = H | base.B2i32(j != I) | J | K | L + base.B2i32(1 < uint32(N))
T:
	P = (i^-1)&32 + C + O
	Q = 1
	R = D - Q
	if R != 0 {
		h = h + 4
		c = c - Q
		C = P
		D = R
		E = i
		goto z
	}
	S = P
	goto w
A:
	i = E
	goto B
C:
	H = G
	goto D
E:
	l = k
	goto F
G:
	J = 8
	goto H
I:
	o = n
	goto J
K:
	K = 4
	goto L
M:
	q = p
	goto N
O:
	L = 2
	goto P
Q:
	N = r
	goto R
S:
	O = F
	goto T
x:
	T = S
	goto y
e:
	A = 0
	goto c
f:
	W = V
	goto g
h:
	u = t
	goto i
j:
	X = 8
	goto k
l:
	w = v
	goto m
n:
	Y = 4
	goto o
p:
	y = x
	goto q
r:
	Z = 2
	goto s
t:
	aa = z
	goto u
}
func Fn7870(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	var d, e, f, g int64
	if l0 == 0 {
		return 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, _consts[122]))
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = *(*int64)(unsafe.Add(a, _consts[123]))
	f = *(*int64)(unsafe.Add(a, _consts[124]))
	g = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	return base.B2i32(base.I64_extend_i32_u(b^c)|(d^e|(f^g)) == 0)
}
func Fn7887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
	} else {
	}
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		e = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
	} else {
	}
	if l3 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = h
	} else {
	}
	return 1
}
func Fn7895(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	m.StepsLeft = a - 1
	b = Fn6656(m, 13263028, f)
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
	d = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn8032(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = e
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn8703(m, b)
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
e:
	m.StepsLeft = a
	return b
}
func Fn7913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, g, h, i, n, d, o, p, q, r, s, j int32
	c = l0 + 72
	e = l0 + 20
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	f = Fn6542(m, k, l)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		d = f
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if h|i == g {
		d = g
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6654(m, h, i)
	b = m.M
	a = m.StepsLeft
	d = n
a:
	if d != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	m.StepsLeft = a - 1
	r = Fn7601(m, 13246408, c, l0+80, l0, o, l1, p, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = r
d:
	m.StepsLeft = a
	return j
b:
	j = 0
	goto d
c:
	m.StepsLeft = a
	return 0
}
func Fn7922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, d, j, k, l, n, o, e, p, q, r, s, t int32
	var c int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	m.StepsLeft = a - 1
	h = Fn8453(m, f, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = 29
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	j = Fn7917(m, l0)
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
	l = Fn7917(m, l1)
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
	o = *(*int32)(unsafe.Add(b, uint32(l1)+152))
	m.StepsLeft = a - 1
	e = Fn7918(m, l0, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8464(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn7919(m, q, l1)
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
a:
	m.StepsLeft = a
	return 0
}
func Fn7943(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e int32
	c = 0
	if l0 == c {
		e = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if d == 0 {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	Fn8531(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11742(m, d, 4416, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	e = 1
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn7957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, h, i, j, k, l, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	m.StepsLeft = a - 1
	h = Fn8579(m, d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h <= l2 {
		goto b
	}
	f = 0
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	j = Fn8439(m, d, l1, b+12)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if j <= 0 {
		goto d
	}
	e = l
e:
	f = e
	goto c
d:
	e = -1
	goto e
}
func Fn7973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn6568(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	switch e - 22 {
	case 0, 2:
		goto b
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8650272)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 113, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	k = Fn8459(m, j+8, l1, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, e, f, g, k, l int32
	c = 0
	if l0 == c {
		e = c
		f = c
		goto a
	}
	h = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == h {
		e = c
		f = h
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	j = *(*int32)(unsafe.Add(b, uint32(d)+28))
	e = i
	f = j
a:
	m.StepsLeft = a - 1
	g = Fn6659(m, l0, l1, l2, 13248528, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn7975(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e int32
	if l0 != 0 {
		goto b
	}
c:
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if l2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return
}
func Fn8031(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, c, l, n, d, o, e, p, f int32
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn6568(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6560(m, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8018(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = c
d:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 13260788
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, d, 8713953)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 229, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = d
	goto d
}
func Fn8058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8637719)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, d, d)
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
}
func Fn8059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8637738)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, d, d)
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
}
func Fn8074(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, k, d, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 407 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k != 0 {
		goto c
	}
	d = 683
d:
	b = d
a:
	return b
b:
	return 682
c:
	d = 0
	goto d
}
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+188))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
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
	Fn11733(m, 8993003, 0, 8402307)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 160, d, d)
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
}
func Fn8104(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11742(m, d, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn8112(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8112(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, c)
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
func Fn8118(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, e, n, o, p, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	c = Fn6427(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 0
	m.StepsLeft = a - 1
	e = Fn8071(m, j, k, l, d, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6431(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 1 {
		goto c
	}
	g = e
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = p + f
	g = f
	goto d
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, i, c int32
	m.StepsLeft = a - 1
	d = Fn8152(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if d <= 0 {
		c = d
	} else {
		e = 0
		switch l0 - 2 {
		case 0, 3:
			g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
			if g != 1 {
				c = e
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(l2)+24))
				i = *(*int32)(unsafe.Add(b, uint32(l2)+28))
				*(*int32)(unsafe.Add(b, uint32(h))) = i
				c = 1
			}
		default:
			c = e
		}
	}
	m.StepsLeft = a
	return c
}
func Fn8234(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if base.B2i32(c == 28)|base.B2i32(c == 920) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn8230(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435363)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 128, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8254(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11491(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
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
func Fn8285(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6498(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	Fn11740(m, h, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn8306(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 60, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
		*(*int64)(unsafe.Add(b, uint32(c))) = 8589936640
		d = 1
		*(*uint8)(unsafe.Add(b, uint32(c)+36)) = uint8(d)
		*(*int32)(unsafe.Add(b, uint32(l0)+80)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+56)) = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c + 28
		e = d
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn8317(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	m.StepsLeft = a - 1
	c = Fn11736(m, 24, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(c))) = 962072676352
		*(*int32)(unsafe.Add(b, uint32(l0)+80)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+56)) = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c + 12
		e = 1
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn8323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	h = Fn8231(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	k = Fn7291(m, l3, l4, l1, l2, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
d:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn8576(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if base.B2i32(d <= 0)|base.B2i32(l4 != d) != 0 {
		e = 0
		goto d
	}
	goto b
	goto b
}
func Fn8337(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn8046(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8112(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn11740(m, h, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn8341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	c = Fn7235(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	k = Fn7022(m, j, l3, l4, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	h = Fn7022(m, 64, l3, l4, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn8375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, f, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8353(m, d, 135)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn8228(m, l0, i, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	Fn7355(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = 0
e:
	m.StepsLeft = a
	return g
b:
	c = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, g, h, i, j, k, l, d int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	m.StepsLeft = a - 1
	g = Fn8394(m, l0, b+12, b+8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 32
	d = 1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	k = Fn7324(m, l1, i, j)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, g, h, i, j, k, l, d int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	m.StepsLeft = a - 1
	g = Fn8394(m, l0, b+12, b+8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 56
	d = 1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	k = Fn7352(m, l1, i, j)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, e, f, c, g, h, i int32
	if l3 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8714109)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 152, c, c)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	h = Fn8419(m, l0, -1, l1, l2, 0, b)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	b = Fn8018(m, l3)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, i, e, j, f, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414366)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	k = Fn8460(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8478(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11740(m, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn8506(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, e int32
	m.StepsLeft = a - 1
	c = Fn11743(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[125])) = c
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8607298)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 14, 524303, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
c:
	*(*int32)(unsafe.Add(b, _consts[126])) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	e = 1
	goto c
}
func Fn8512(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e int32
	m.StepsLeft = a - 1
	c = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[127])) = c
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[127])) = 0
	e = 0
c:
	*(*int32)(unsafe.Add(b, _consts[129])) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	d = 1
	*(*uint8)(unsafe.Add(b, _consts[128])) = uint8(d)
	e = d
	goto c
	goto b
}
func Fn8529(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j int32
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c - d
	if d < c {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn11491(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn8552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, e, f, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if g&2 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+40))
	e = j
d:
	m.StepsLeft = a - 1
	f = Fn8571(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f <= 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn8517(m, e, l1, f, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < l)
b:
	m.StepsLeft = a - 1
	h = Fn8536(m, l0, 6, 0, l1)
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
c:
	e = 0
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn8558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, e, j, k, l, f, n, o int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c != 0 {
		goto c
	}
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if e != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn6560(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
e:
	m.StepsLeft = a - 1
	n = Fn8849(m, d, d, f, l1)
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
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	h = Fn8849(m, c, g, 0, l1)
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
d:
	f = e
	goto e
}
func Fn8573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, e, j, k, l, f, n, o int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c != 0 {
		goto c
	}
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if e != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn6560(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
e:
	m.StepsLeft = a - 1
	n = Fn8849(m, d, d, f, l1)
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
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	h = Fn8849(m, c, g, 0, l1)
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
d:
	f = e
	goto e
}
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, b, d int32
	e = l1
	c = 1600 - l2<<1
	if uint32(c) <= 1351 {
		b = 0
		base.MemoryFill(m, l0, b, int32(200))
		*(*int32)(unsafe.Add(a, uint32(l0)+396)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+376)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+380)) = uint8(e)
		d = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = int32(uint32(c) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(a, uint32(l0)+372)) = int32(uint32(l3) >> (uint(d) % 32))
	} else {
	}
	return
}
func Fn8651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446219)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 524294, 524556, d, d)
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
}
func Fn8661(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8426(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8426(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8426(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8430(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8430(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8430(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn8677(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var f, g, F, G, bR, ak, bS, H, i, al, am, an, I, ao, ap, J int32
	var K, aq, ar, L, N, as, O, P, at, Q, R, au, av, aw, ax, ay int32
	var az, aA, aB, bT, S, aC, aD, T, aE, U, V, aF, W, X, aG, Y int32
	var Z, aH, aI, a, bU, aJ, bV, aa, aK, ab, aL, aM, bW, aN, bX, aO int32
	var bY, aP, bZ, aQ, b0, aR, b1, aS, b2, aT, b3, aU, b4, aV, b5, aW int32
	var b6, aX, b7, aY, b8, aZ, b9, a0, ca, a1, cb, a2, cc, a3, cd, ce int32
	var a4, a5, ac, a6, d, ad int32
	var a7, ae, af, j, a8, a9, k, ba, bb, l, bc, bd, n, be, bf, o int64
	var bg, bh, p, bi, bj, q, bk, bl, r, bm, bn, s, bo, bp, t, bq int64
	var br, u, bs, bt, v, bu, bv, w, bw, bx, x, by, bz, y, bA, bB int64
	var z, bC, bD, A, bE, bF, ag, bG, e, ah, h, bH, bI, bJ, B, ai int64
	var bK, bL, bM, C, bN, D, bO, bP, E, bQ, aj, cf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb
	_, _, _ = cc, cd, ce
	f = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(c, uint32(g)+4))
	G = F - 1
	bR = int32(*(*uint8)(unsafe.Add(c, uint32(g)+16)))
	if bR&4 != 0 {
		goto f
	}
	if F == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(c, uint32(g)))
	S = *(*int32)(unsafe.Add(c, uint32(bT+G<<2)))
	aC = 0
	aD = 16
	T = int32(uint32(S) >> (uint(aD) % 32))
	if T != 0 {
		goto h
	}
	aE = aC
i:
	if T != 0 {
		goto j
	}
	U = S
k:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto l
	}
	aF = 0
m:
	if V != 0 {
		goto n
	}
	W = U
o:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto p
	}
	aG = 0
q:
	if X != 0 {
		goto r
	}
	Y = W
s:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto t
	}
	aH = 0
u:
	if Z != 0 {
		goto v
	}
	aI = Y
w:
	a = G<<5 | base.B2i32(S != aC) | aE | aF | aG | aH + base.B2i32(1 < uint32(aI))
c:
	bU = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if bU == 1 {
		goto x
	}
y:
	if a <= 6143 {
		goto z
	}
	if a <= 8191 {
		goto A
	}
	if a == 8192 {
		goto B
	}
	if a != 15360 {
		goto b
	}
	d = 256
a:
	ad = d
d:
	m.StepsLeft = b
	return ad
f:
	ak = *(*int32)(unsafe.Add(c, uint32(g)+8))
	if 0 < ak {
		goto C
	}
	aA = f
D:
	if F != 0 {
		goto E
	}
	aB = 0
F:
	a = aB
	goto c
C:
	bS = *(*int32)(unsafe.Add(c, uint32(g)))
	H = bS
	i = G
	al = f
	am = ak
	an = f
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto H
	}
	I = -1
I:
	ao = 0
	ap = 16
	J = *(*int32)(unsafe.Add(c, uint32(H)))
	K = int32(uint32(J) >> (uint(ap) % 32))
	if K != 0 {
		goto J
	}
	aq = ao
K:
	ar = 0
	if K != 0 {
		goto L
	}
	L = J
M:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto N
	}
	as = ar
O:
	if N != 0 {
		goto P
	}
	O = L
Q:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto R
	}
	at = 0
S:
	if P != 0 {
		goto T
	}
	Q = O
U:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto V
	}
	au = 0
W:
	if R != 0 {
		goto X
	}
	av = Q
Y:
	if i != 0 {
		goto Z
	}
	aw = aq | base.B2i32(J != ar) | as | at | au + base.B2i32(1 < uint32(av))
aa:
	ax = (I^-1)&32 + al + aw
	ay = 1
	az = am - ay
	if az != 0 {
		H = H + 4
		i = i - ay
		al = ax
		am = az
		an = I
		goto G
	}
	aA = ax
	goto D
H:
	I = an
	goto I
J:
	aq = ap
	goto K
L:
	L = K
	goto M
N:
	as = 8
	goto O
P:
	O = N
	goto Q
R:
	at = 4
	goto S
T:
	Q = P
	goto U
V:
	au = 2
	goto W
X:
	av = R
	goto Y
Z:
	aw = ao
	goto aa
E:
	aB = aA
	goto F
g:
	a = 0
	goto c
h:
	aE = aD
	goto i
j:
	U = T
	goto k
l:
	aF = 8
	goto m
n:
	W = V
	goto o
p:
	aG = 4
	goto q
r:
	Y = X
	goto s
t:
	aH = 2
	goto u
v:
	aI = Z
	goto w
x:
	aJ = *(*int32)(unsafe.Add(c, uint32(l0)+76))
	if aJ == 0 {
		goto ab
	}
	bV = *(*int32)(unsafe.Add(c, uint32(aJ)))
	aa = bV
ac:
	if aa <= 0 {
		ad = f
		goto d
	}
	if a < 1024 {
		goto ad
	}
	if uint32(a) < 4096 {
		goto ae
	}
	if uint32(a) < 8192 {
		goto af
	}
	aK = 5
ag:
	ab = aK
e:
	if ab < aa+2 {
		ad = f
		goto d
	}
	goto y
ab:
	aa = -1
	goto ac
ad:
	ab = 2
	goto e
ae:
	ab = 3
	goto e
af:
	aK = 4
	goto ag
b:
	if 687736 < a {
		goto ah
	}
	if a < 8 {
		goto ai
	}
	a7 = base.I64_extend_i32_u(a) * 181704
	ae = a7
	aL = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aL + 262144
	af = int64(uint64(ae) >> 1)
	if 1048575 < uint64(ae) {
		ae = af
		aL = aM
		goto aj
	}
	j = af * af
	bW = base.B2i32(137438953471 < uint64(j))
	if 137438953471 < uint64(j) {
		goto ak
	}
	aN = 0
al:
	if 137438953471 < uint64(j) {
		goto am
	}
	a8 = 18
an:
	a9 = int64(uint64(j) >> (uint(a8) % 64))
	k = a9 * a9
	bX = base.B2i32(137438953471 < uint64(k))
	if 137438953471 < uint64(k) {
		goto ao
	}
	aO = 0
ap:
	if 137438953471 < uint64(k) {
		goto aq
	}
	ba = 18
ar:
	bb = int64(uint64(k) >> (uint(ba) % 64))
	l = bb * bb
	bY = base.B2i32(137438953471 < uint64(l))
	if 137438953471 < uint64(l) {
		goto as
	}
	aP = 0
at:
	if 137438953471 < uint64(l) {
		goto au
	}
	bc = 18
av:
	bd = int64(uint64(l) >> (uint(bc) % 64))
	n = bd * bd
	bZ = base.B2i32(137438953471 < uint64(n))
	if 137438953471 < uint64(n) {
		goto aw
	}
	aQ = 0
ax:
	if 137438953471 < uint64(n) {
		goto ay
	}
	be = 18
az:
	bf = int64(uint64(n) >> (uint(be) % 64))
	o = bf * bf
	b0 = base.B2i32(137438953471 < uint64(o))
	if 137438953471 < uint64(o) {
		goto aA
	}
	aR = 0
aB:
	if 137438953471 < uint64(o) {
		goto aC
	}
	bg = 18
aD:
	bh = int64(uint64(o) >> (uint(bg) % 64))
	p = bh * bh
	b1 = base.B2i32(137438953471 < uint64(p))
	if 137438953471 < uint64(p) {
		goto aE
	}
	aS = 0
aF:
	if 137438953471 < uint64(p) {
		goto aG
	}
	bi = 18
aH:
	bj = int64(uint64(p) >> (uint(bi) % 64))
	q = bj * bj
	b2 = base.B2i32(137438953471 < uint64(q))
	if 137438953471 < uint64(q) {
		goto aI
	}
	aT = 0
aJ:
	if 137438953471 < uint64(q) {
		goto aK
	}
	bk = 18
aL:
	bl = int64(uint64(q) >> (uint(bk) % 64))
	r = bl * bl
	b3 = base.B2i32(137438953471 < uint64(r))
	if 137438953471 < uint64(r) {
		goto aM
	}
	aU = 0
aN:
	if 137438953471 < uint64(r) {
		goto aO
	}
	bm = 18
aP:
	bn = int64(uint64(r) >> (uint(bm) % 64))
	s = bn * bn
	b4 = base.B2i32(137438953471 < uint64(s))
	if 137438953471 < uint64(s) {
		goto aQ
	}
	aV = 0
aR:
	if 137438953471 < uint64(s) {
		goto aS
	}
	bo = 18
aT:
	bp = int64(uint64(s) >> (uint(bo) % 64))
	t = bp * bp
	b5 = base.B2i32(137438953471 < uint64(t))
	if 137438953471 < uint64(t) {
		goto aU
	}
	aW = 0
aV:
	if 137438953471 < uint64(t) {
		goto aW
	}
	bq = 18
aX:
	br = int64(uint64(t) >> (uint(bq) % 64))
	u = br * br
	b6 = base.B2i32(137438953471 < uint64(u))
	if 137438953471 < uint64(u) {
		goto aY
	}
	aX = 0
aZ:
	if 137438953471 < uint64(u) {
		goto a0
	}
	bs = 18
a1:
	bt = int64(uint64(u) >> (uint(bs) % 64))
	v = bt * bt
	b7 = base.B2i32(137438953471 < uint64(v))
	if 137438953471 < uint64(v) {
		goto a2
	}
	aY = 0
a3:
	if 137438953471 < uint64(v) {
		goto a4
	}
	bu = 18
a5:
	bv = int64(uint64(v) >> (uint(bu) % 64))
	w = bv * bv
	b8 = base.B2i32(137438953471 < uint64(w))
	if 137438953471 < uint64(w) {
		goto a6
	}
	aZ = 0
a7:
	if 137438953471 < uint64(w) {
		goto a8
	}
	bw = 18
a9:
	bx = int64(uint64(w) >> (uint(bw) % 64))
	x = bx * bx
	b9 = base.B2i32(137438953471 < uint64(x))
	if 137438953471 < uint64(x) {
		goto ba
	}
	a0 = 0
bb:
	if 137438953471 < uint64(x) {
		goto bc
	}
	by = 18
bd:
	bz = int64(uint64(x) >> (uint(by) % 64))
	y = bz * bz
	ca = base.B2i32(137438953471 < uint64(y))
	if 137438953471 < uint64(y) {
		goto be
	}
	a1 = 0
bf:
	if 137438953471 < uint64(y) {
		goto bg
	}
	bA = 18
bh:
	bB = int64(uint64(y) >> (uint(bA) % 64))
	z = bB * bB
	cb = base.B2i32(137438953471 < uint64(z))
	if 137438953471 < uint64(z) {
		goto bi
	}
	a2 = 0
bj:
	if 137438953471 < uint64(z) {
		goto bk
	}
	bC = 18
bl:
	bD = int64(uint64(z) >> (uint(bC) % 64))
	A = bD * bD
	cc = base.B2i32(137438953471 < uint64(A))
	if 137438953471 < uint64(A) {
		goto bm
	}
	a3 = 0
bn:
	if 137438953471 < uint64(A) {
		goto bo
	}
	bE = 18
bp:
	bF = int64(uint64(A) >> (uint(bE) % 64))
	ag = 18
	bG = base.I64_div_u_s(base.I64_extend_i32_u(aM|(aN|aO|aP|aQ|aR|aS)+aT+aU+aV+aW+aX+aY+aZ+a0+a1+a2+a3+base.B2i32(137438953471 < uint64(bF*bF)))<<(uint(ag)%64), int64(378193))
	e = 63
	ah = 0
	h = int64(uint64(int64(uint64(bG*a7)>>(uint(ag)%64))*bG) >> (uint(ag) % 64))
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 1
	bI = ah << (uint(bH) % 64)
	bJ = bI | bH
	B = ah * bJ * 6
	cd = base.B2i32(uint64(B) < uint64(int64(uint64(h)>>(uint(e)%64))))
	if uint64(B) < uint64(int64(uint64(h)>>(uint(e)%64))) {
		goto br
	}
	ai = bI
bs:
	bK = 1
	bL = ai << (uint(bK) % 64)
	bM = bL | bK
	C = ai * bM * 6
	bN = -1
	D = e - 3
	bO = 0
	if uint64(B) < uint64(int64(uint64(h)>>(uint(e)%64))) {
		goto bt
	}
	bP = bO
bu:
	E = bP + h
	ce = base.B2i32(uint64(C) < uint64(int64(uint64(E)>>(uint(D)%64))))
	if uint64(C) < uint64(int64(uint64(E)>>(uint(D)%64))) {
		goto bv
	}
	bQ = bO
bw:
	if uint64(C) < uint64(int64(uint64(E)>>(uint(D)%64))) {
		goto bx
	}
	aj = bL
by:
	if 5 < e {
		e = e - 6
		ah = aj
		h = bQ + E
		goto bq
	}
	cf = base.I64_div_u_s(int64(uint64(aj*2064801792)>>18)-1229455, int64(181704))
	a4 = (base.I32_wrap_i64(cf) + 4) & 65528
	if uint32(a) < 15361 {
		goto bz
	}
	a5 = 1200
bA:
	if uint32(a) < 7681 {
		goto bB
	}
	ac = a5
bC:
	if uint32(a4) < uint32(ac) {
		goto bD
	}
	a6 = ac
bE:
	d = a6
	goto a
B:
	d = 200
	goto a
bF:
	d = 176
	goto a
bG:
	d = 128
	goto a
z:
	if a == 2048 {
		goto bH
	}
	if a == 3072 {
		goto bG
	}
	if a != 4096 {
		goto b
	}
	d = 152
	goto a
bH:
	d = 112
	goto a
A:
	if a == 6144 {
		goto bF
	}
	if a != 7680 {
		goto b
	}
	d = 192
	goto a
ah:
	d = 1200
	goto a
ai:
	d = 0
	goto a
ak:
	aN = 131072
	goto al
am:
	a8 = 19
	goto an
ao:
	aO = 65536
	goto ap
aq:
	ba = 19
	goto ar
as:
	aP = 32768
	goto at
au:
	bc = 19
	goto av
aw:
	aQ = 16384
	goto ax
ay:
	be = 19
	goto az
aA:
	aR = 8192
	goto aB
aC:
	bg = 19
	goto aD
aE:
	aS = 4096
	goto aF
aG:
	bi = 19
	goto aH
aI:
	aT = 2048
	goto aJ
aK:
	bk = 19
	goto aL
aM:
	aU = 1024
	goto aN
aO:
	bm = 19
	goto aP
aQ:
	aV = 512
	goto aR
aS:
	bo = 19
	goto aT
aU:
	aW = 256
	goto aV
aW:
	bq = 19
	goto aX
aY:
	aX = 128
	goto aZ
a0:
	bs = 19
	goto a1
a2:
	aY = 64
	goto a3
a4:
	bu = 19
	goto a5
a6:
	aZ = 32
	goto a7
a8:
	bw = 19
	goto a9
ba:
	a0 = 16
	goto bb
bc:
	by = 19
	goto bd
be:
	a1 = 8
	goto bf
bg:
	bA = 19
	goto bh
bi:
	a2 = 4
	goto bj
bk:
	bC = 19
	goto bl
bm:
	a3 = 2
	goto bn
bo:
	bE = 19
	goto bp
br:
	ai = bJ
	goto bs
bt:
	bP = (B ^ bN) << (uint(e) % 64)
	goto bu
bv:
	bQ = (C ^ bN) << (uint(D) % 64)
	goto bw
bx:
	aj = bM
	goto by
bz:
	a5 = 256
	goto bA
bB:
	ac = 192
	goto bC
bD:
	a6 = a4
	goto bE
}
func Fn8684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, l, d, e, c, f, g, n, o, p, h, q, k int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == i {
		d = -1
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(j)))
		d = l
	}
	if d <= 0 {
		m.StepsLeft = b
		return 0
	}
	e = l1
	c = i
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		g = 0
		if base.B2i32(f == g)|base.B2i32(c < g) != 0 {
			h = g
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(f)))
			if n <= c {
				h = 0
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(f)+4))
				p = *(*int32)(unsafe.Add(a, uint32(o+c<<2)))
				h = p
			}
		}
		q = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(e))) = q
		k = c + 1
		if d != k {
			e = e + 4
			c = k
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 1
}
func Fn8733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	f = Fn6568(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 912 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8715(m, l0, 0, l3, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < k {
		goto c
	}
	d = -1
d:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400558)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 155, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	d = 2
	goto d
}
func Fn8741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, f, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn7894(m, d, 135)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn8228(m, l0, i, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	Fn8674(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = 0
e:
	m.StepsLeft = a
	return g
b:
	c = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, f, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8149(m, d, 135)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn8228(m, l0, i, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	Fn7276(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = 0
e:
	m.StepsLeft = a
	return g
b:
	c = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, e, f, j, k, l, g, n, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn7300(m, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	if c != 0 {
		e = c
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	f = 8
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	k = Fn7194(m, e+f, j+f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(b, uint32(g)+108))
	h = 1
	*(*int32)(unsafe.Add(b, uint32(g)+108)) = n + h
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn7836(m, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+108))
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = i + 1
	m.StepsLeft = a - 1
	j = Fn8228(m, l0, 116, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8699660)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524298, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, n, g, h, i, o, j, k, l int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(n)+16))
	if base.B2i32(e == c)|(base.B2i32(f == c)|base.B2i32(g == c)) != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn8062(m, f, g, e, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if i != 1 {
		goto c
	}
	j = h
d:
	if i != 0 {
		goto e
	}
	k = 1
f:
	l = k
g:
	m.StepsLeft = a
	return l
a:
	l = -2
	goto g
b:
	m.StepsLeft = a
	return 0
c:
	j = -2
	goto d
e:
	k = j
	goto f
}
func Fn8826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f, h, i, d, j, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn8223(m, l0, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	c = Fn8113(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8228(m, l0, 408, c)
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
	m.StepsLeft = a - 1
	Fn8112(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn8830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	if l4 == 0 {
		return
	}
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	} else {
	}
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
	} else {
	}
	if l2 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
	} else {
	}
	if l3 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l4)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = e
	} else {
	}
	return
}
func Fn8839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, d, e, f, n, o, p, b, g, q, r, s, h, j int32
	var i int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 <= c) != 0 {
		i = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		if base.B2i32(l == 1) == 0 {
			i = c
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			e = l1 - 1
			f = 0
			if base.B2i32(d == f)|base.B2i32(e < f) != 0 {
				b = f
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(d)))
				if n <= e {
					b = 0
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(d)+4))
					p = *(*int32)(unsafe.Add(a, uint32(o+e<<2)))
					b = p
				}
			}
			if b != 0 {
				g = 0
				if base.B2i32(b == g)|0 != 0 {
					h = g
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(b)))
					if q <= g {
						h = 0
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(b)+4))
						s = *(*int32)(unsafe.Add(a, uint32(r+0)))
						h = s
					}
				}
				j = h
			} else {
				j = 0
			}
			i = j
		}
	}
	return i
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, h, e, i int32
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l0
	m.StepsLeft = a - 1
	g = Fn8843(m, b+8, d, l1, l2, l3, l4, l5, l6)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+28))
	if e != 0 {
		goto c
	}
b:
	m.G0 = b + 48
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6374(m, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, h, i, e, j int32
	f = m.G0
	b = f - 48
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	d = g
d:
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	h = Fn8843(m, b+8, l0, l1, l2, l3, l4, l5, l6)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+28))
	if e != 0 {
		goto e
	}
b:
	m.G0 = b + 48
	m.StepsLeft = a
	return h
c:
	d = 0
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6374(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, k, f, l, n, g, o, p, q, c int32
	d = 0
	if l1 == d {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	e = h
d:
	m.StepsLeft = a - 1
	i = Fn8834(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn8841(m, i, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+28))
	m.StepsLeft = a - 1
	g = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, f, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	q = p | 1
	*(*uint8)(unsafe.Add(b, uint32(l2)+24)) = uint8(q)
	c = 0
b:
	m.StepsLeft = a
	return c
c:
	e = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, k, l, n, o, p, d int32
	e = 0
	m.StepsLeft = a - 1
	f = Fn11546(m, l1, 18)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11493(m, l1, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn11491(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+104)))
	if n&1 != 0 {
		goto d
	}
c:
	d = 1
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn11500(m, c, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn8872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, i, g, j, k, l, n, f int32
	_ = l
	d = 0
	if l0 == d {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = h
e:
	if e == 0 {
		f = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6314(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c == 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[130]))
	if g != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	l = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return f
d:
	e = 0
	goto e
b:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = l1
	f = c
	goto a
f:
	m.StepsLeft = a - 1
	j = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn8919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, n, i, j, d, o, p, q, k, r, l, s, e int32
	f = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	c = l1
	h = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn18578(m, 8636577, h)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto e
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto d
	}
b:
	d = 0
f:
	if d == 0 {
		e = f
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6709(m, d, l0+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		e = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8483751)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 103, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = k
c:
	m.StepsLeft = a
	return e
e:
	d = c
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn8936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn8928(m, l2, l1, l3, f, l0+32, c+12, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = i
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
}
func Fn8938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, d, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	d = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8931(m, l2, l1, l3, g, l0+32, int32(uint32(h)>>(uint(d)%32))&d, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = k
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
}
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, h, c, i, d, j, e int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn9004(m, l0, l1, l2, l5, l4, l5)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto c
	}
	b = 102
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, c, 8649419)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, b, d, d)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	b = 106
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, i, c, j, k, l, n, o, g, p, h, d int32
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	f = 1
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == e {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn8530(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = a - 1
	Fn8531(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	d = h
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn8553(m, c, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = o
	goto d
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = l0 + 208
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if d&1 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn9073(m, c, l1, l3, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	e = Fn9072(m, c, l1, l3, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn9106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d int32
	c = l0 + 208
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if e&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	h = Fn9076(m, c, l1, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		d = 0
		goto c
	}
d:
	d = 1
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	Fn9077(m, c, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 16
		goto d
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn9111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b int32
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 6
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -4294967284
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32(l2) >> 3)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	d = c | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(d)
	if l0 == 0 {
		b = 0
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b = e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = b
	return
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn9118(m, l0, l1, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8535184)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 106, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	d = 1
	goto d
}
func Fn9129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b int64
	var c, d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	c = 56
	d = (l2-1)&7 | (l1<<2+c)&c
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	return
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, b, R, S, f, o, p, q, T, v, U, w, V, x, y, z int32
	var W, g, az, n, A, aA, aB, X, aC, aD, B, aE, Y, aF, Z, aa int32
	var ab, r, ac, ad, ae, af, s, i, ag, ah, ai, aj, C, h, aG, D int32
	var aH, aI, aJ, aK, E, F, G, H, aL, ak, al, am, t, an, ao, ap int32
	var aq, u, j, ar, as, at, au, I, d, aM, J, aN, aO, aP, aQ, K int32
	var L, N, k, aR, aS, O, aT, aU, aV, av, aW, aw, aX, ax, ay, P int32
	var l, aY, aZ, a0, a1, a2 int32
	var Q int64
	e = l2 << 3
	b = l0 + 128
	R = 0
	if base.B2i32(l1 == R)|base.B2i32(b == R) != 0 {
		goto a
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto b
	}
	if e == 128 {
		goto e
	}
	if e == 192 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 14
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	o = 8
	p = 24
	q = base.I32_rotr(S&f, o) | base.I32_rotr(S, p)&f
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(T&f, o) | base.I32_rotr(T, p)&f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(U&f, o) | base.I32_rotr(U, p)&f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(V&f, o) | base.I32_rotr(V, p)&f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if e == 128 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 16711935
	ac = 8
	ad = 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_rotr(ab&r, ac) | base.I32_rotr(ab, ad)&r
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = base.I32_rotr(ae&r, ac) | base.I32_rotr(ae, ad)&r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if e == 192 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 16711935
	an = 8
	ao = 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = base.I32_rotr(am&t, an) | base.I32_rotr(am, ao)&t
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = base.I32_rotr(ap&t, an) | base.I32_rotr(ap, ao)&t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	if e != 256 {
		goto a
	}
	u = -192
	j = aq
	ar = v
	as = w
	at = q
	au = x
	I = 10826144
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = u + b
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[134]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[131]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[132]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[133]))))
	K = aM ^ (aN ^ (aO<<24 ^ at ^ aP<<16 ^ aQ<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = ar ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ au
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if u == 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[134]))))
	aS = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[131]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[132]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[133]))))
	av = aR ^ (aS ^ aT<<24 ^ aU<<16 ^ aV<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = av
	aW = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aw = aW ^ av
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aw
	aX = *(*int32)(unsafe.Add(a, uint32(d+216)))
	ax = aX ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+248))) = ax
	ay = j ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+252))) = ay
	u = u + 32
	j = ay
	ar = L
	as = N
	at = K
	au = k
	I = I + 4
	goto i
b:
	P = 56
	l = l0 + P
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = Q
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 4198
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = Q
	a0 = (aZ-1)&7 | (aY<<2+P)&P
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a2 = a1 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a2)
	m.StepsLeft = c
	return 1
a:
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 10
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 12
	goto c
d:
	goto a
g:
	y = 10826144
	z = -160
	W = q
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = b + z
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	n = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>14)&A)+uint32(_consts[131]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&A)+uint32(_consts[132]))))
	X = 16
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[133]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>22)&A)+uint32(_consts[134]))))
	B = az ^ (aA<<24 ^ W ^ aB<<(uint(X)%32) ^ aC<<8 ^ aD)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aE = *(*int32)(unsafe.Add(a, uint32(g+164)))
	Y = aE ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(g+168)))
	Z = aF ^ Y
	*(*int32)(unsafe.Add(a, uint32(g+184))) = Z
	*(*int32)(unsafe.Add(a, uint32(g+188))) = n ^ Z
	aa = z + X
	if aa != 0 {
		y = y + 4
		z = aa
		W = B
		goto j
	}
	goto d
h:
	s = -168
	i = af
	ag = v
	ah = w
	ai = q
	aj = x
	C = 10826144
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = s + b
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[134]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[131]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[132]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[133]))))
	E = aG ^ (aH ^ (aI<<24 ^ ai ^ aJ<<16 ^ aK<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = ag ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ ah
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if s == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ak = aL ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = ak
	al = i ^ ak
	*(*int32)(unsafe.Add(a, uint32(h+212))) = al
	s = s + 24
	i = al
	ag = F
	ah = G
	ai = E
	aj = H
	C = C + 4
	goto k
}
func Fn9149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, h, c, i, d, j, e int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn9150(m, l0, l1, l2, l4, l5)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto c
	}
	b = 102
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, c, 8649486)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, b, d, d)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	b = 106
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, aC, bB, bC, P, aD, Q, aE, ap, bD, K, y, R, s, bE int32
	var S, T, t, bF, U, bG, V, bH, W, bI, aF, bJ, aG, aH, aq, bK int32
	var z, bL, X, bM, bN, bO, bP, aI, aJ, bQ, aK, aL, ar, bR, A, bS int32
	var Y, bT, bU, bV, bW, aM, aN, as, bX, aO, aP, at, bY, B, bZ, Z int32
	var b0, b1, b2, b3, aQ, au, aR, aS, aT, aU, aV, aW, av, aw, b4, aX int32
	var aY, aa, aZ, a0, a1, a2, a3, a4, ab, a5, a6, a7, ax, e, f, ay int32
	var g, d, h, i, j, k, l, n, b5, ac, D, c, b6, E, b7, F int32
	var b8, G, H, b9, a8, ca, ad, cb, cc, cd, ce, a9, ba, cf, ae, cg int32
	var ch, ci, cj, bb, bc, L, N, bd, ck, af, cl, cm, cn, co, be, bf int32
	var bg, bh, bi, bj, bk, o, bl, bm, bn, bo, p, q, r, cp, ag, cq int32
	var cr, cs, ct, bp, cu, ah, cv, cw, cx, cy, bq, cz, ai, cA, cB, cC int32
	var cD, br, bs, bt, bu, cE, aj, cF, cG, cH, cI, bv, bw, az, bx, by int32
	var u, bz, v, ak, bA, w, x, I, J, al, am, an, ao, aA, O, cJ int32
	var cK, cL, cM, cN int32
	var aB int64
	_ = b4
	C = l2 << 3
	b = l0 + 112
	aC = 0
	bB = base.I32_div_s(C+256, int32(32))
	if base.B2i32(l1 == aC)|base.B2i32(b == aC) != 0 {
		goto a
	}
	if base.B2i32(C == 128)|base.B2i32(C == 256) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	P = 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	Q = 24
	aE = bC<<(uint(P)%32) | aD<<(uint(Q)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	K = 8
	y = aE | (ap | bD<<(uint(K)%32))
	R = 2
	s = int32(uint32(C-128) >> (uint(R) % 32))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	S = y ^ bE
	T = 14
	t = 1020
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(T)%32))&t)+uint32(_consts[136])))
	U = 22
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(U)%32))&t)+uint32(_consts[137])))
	V = 6
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(V)%32))&t)+uint32(_consts[138])))
	W = 255
	bI = *(*int32)(unsafe.Add(a, uint32(S&W<<(uint(R)%32))+uint32(_consts[139])))
	aF = bF ^ bG ^ bH ^ bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aH = bJ<<(uint(P)%32) | aG<<(uint(Q)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	z = aH | (aq | bK<<(uint(K)%32))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	X = z ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&t)+uint32(_consts[136])))
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&t)+uint32(_consts[137])))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(V)%32))&t)+uint32(_consts[138])))
	bP = *(*int32)(unsafe.Add(a, uint32(X&W<<(uint(R)%32))+uint32(_consts[139])))
	aI = bM ^ bN ^ bO ^ bP
	aJ = aF ^ aI
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aL = bQ<<(uint(P)%32) | aK<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = aL | (ar | bR<<(uint(K)%32))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	Y = A ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(T)%32))&t)+uint32(_consts[136])))
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&t)+uint32(_consts[137])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&t)+uint32(_consts[138])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y&W<<(uint(R)%32))+uint32(_consts[139])))
	aM = bT ^ bU ^ bV ^ bW
	aN = aJ ^ aM
	as = 16711935
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = bX<<(uint(P)%32) | aO<<(uint(Q)%32)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	B = aP | (at | bY<<(uint(K)%32))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	Z = B ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(T)%32))&t)+uint32(_consts[136])))
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(U)%32))&t)+uint32(_consts[137])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&t)+uint32(_consts[138])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z&W<<(uint(R)%32))+uint32(_consts[139])))
	aQ = b0 ^ b1 ^ b2 ^ b3 ^ aI
	au = aQ ^ aM
	aR = base.I32_rotl(aJ^au, P)
	aS = aN<<(uint(K)%32)&-16711936 | int32(uint32(aN)>>(uint(K)%32))&as ^ aR
	aT = aS ^ au
	aU = aF ^ aQ
	aV = base.I32_rotr(aU&as, K) | base.I32_rotr(aU, Q)&as
	aW = aR ^ aV
	av = aT ^ aW
	aw = aV ^ aS
	b4 = base.B2i32(uint32(C) < 129)
	if uint32(C) < 129 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aa = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&aa, aZ) | base.I32_rotr(aY, a0)&aa
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = base.I32_rotr(a2&aa, aZ) | base.I32_rotr(a2, a0)&aa
	if uint32(C) < 193 {
		ax = a3
		e = aw
		f = av
		ay = a1
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = 16711935
	a5 = 8
	a6 = 24
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ax = a3
	e = aw ^ (base.I32_rotr(a4&ab, a5) | base.I32_rotr(a4, a6)&ab)
	f = base.I32_rotr(a7&ab, a5) | base.I32_rotr(a7, a6)&ab ^ av
	ay = a1
b:
	g = 31
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f<<(uint(g)%32) | int32(uint32(e)>>(uint(d)%32)) ^ z
	h = 29
	i = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f<<(uint(h)%32) | int32(uint32(e)>>(uint(i)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f<<(uint(d)%32) | int32(uint32(e)>>(uint(g)%32)) ^ y
	j = 13
	k = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f<<(uint(j)%32) | int32(uint32(e)>>(uint(k)%32)) ^ y
	l = ax ^ aT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b))) = e<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ A
	n = ay ^ au ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(f)>>(uint(d)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(f)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(f)>>(uint(g)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(f)>>(uint(k)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ B
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	ac = b5 ^ e
	D = 14
	c = 1020
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(D)%32))&c)+uint32(_consts[139])))
	E = 22
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(E)%32))&c)+uint32(_consts[138])))
	F = 6
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(F)%32))&c)+uint32(_consts[137])))
	G = 255
	H = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(ac&G<<(uint(H)%32))+uint32(_consts[136])))
	a8 = b6 ^ b7 ^ b8 ^ b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	ad = ca ^ f
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(D)%32))&c)+uint32(_consts[139])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[138])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[137])))
	ce = *(*int32)(unsafe.Add(a, uint32(ad&G<<(uint(H)%32))+uint32(_consts[136])))
	a9 = cb ^ cc ^ cd ^ ce
	ba = a8 ^ a9
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	ae = cf ^ l
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(D)%32))&c)+uint32(_consts[139])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[138])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[137])))
	cj = *(*int32)(unsafe.Add(a, uint32(ae&G<<(uint(H)%32))+uint32(_consts[136])))
	bb = cg ^ ch ^ ci ^ cj
	bc = ba ^ bb
	L = 16711935
	N = 8
	bd = 24
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	af = ck ^ n
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(D)%32))&c)+uint32(_consts[139])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[138])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[137])))
	co = *(*int32)(unsafe.Add(a, uint32(af&G<<(uint(H)%32))+uint32(_consts[136])))
	be = cl ^ cm ^ cn ^ co ^ a9
	bf = bb ^ be
	bg = ba ^ bf
	bh = base.I32_rotr(bc&L, N) | base.I32_rotr(bc, bd)&L ^ bg
	bi = 16
	bj = base.I32_rotl(bf, bi)
	bk = bh ^ bj
	o = bk ^ A
	bl = a8 ^ be
	bm = -16711936
	bn = bl<<(uint(N)%32)&bm | int32(uint32(bl)>>(uint(N)%32))&L
	bo = bn ^ bg
	p = bo ^ (bj ^ B)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ e
	q = bh ^ y ^ bn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q<<(uint(h)%32) | int32(uint32(o)>>(uint(i)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q<<(uint(d)%32) | int32(uint32(o)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q<<(uint(j)%32) | int32(uint32(o)>>(uint(k)%32)) ^ l
	r = z ^ bk ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ f
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	ag = q ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(D)%32))&c)+uint32(_consts[136])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[137])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[138])))
	ct = *(*int32)(unsafe.Add(a, uint32(ag&G<<(uint(H)%32))+uint32(_consts[139])))
	bp = cq ^ cr ^ cs ^ ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	ah = r ^ cu
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(D)%32))&c)+uint32(_consts[136])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[137])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[138])))
	cy = *(*int32)(unsafe.Add(a, uint32(ah&G<<(uint(H)%32))+uint32(_consts[139])))
	bq = cv ^ cw ^ cx ^ cy
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	ai = p ^ cz
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(D)%32))&c)+uint32(_consts[136])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[137])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[138])))
	cD = *(*int32)(unsafe.Add(a, uint32(ai&G<<(uint(H)%32))+uint32(_consts[139])))
	br = bq ^ (cA ^ cB ^ cC ^ cD)
	bs = bp ^ br
	bt = base.I32_rotr(bs&L, N) | base.I32_rotr(bs, bd)&L
	bu = bp ^ bq
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	aj = o ^ cE
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(D)%32))&c)+uint32(_consts[136])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[137])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[138])))
	cI = *(*int32)(unsafe.Add(a, uint32(aj&G<<(uint(H)%32))+uint32(_consts[139])))
	bv = cF ^ cG ^ cH ^ cI
	bw = bu ^ bv
	az = br ^ bv
	bx = base.I32_rotl(bu^az, bi)
	by = bw<<(uint(N)%32)&bm | int32(uint32(bw)>>(uint(N)%32))&L ^ bx
	u = bt ^ e ^ by
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u ^ (ar<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	bz = bx ^ bt
	v = bz ^ (n ^ az)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v ^ (aq<<(uint(h)%32) | int32(uint32(y)>>(uint(i)%32)))
	ak = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u ^ (z<<(uint(d)%32) | int32(uint32(aD)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v ^ (A<<(uint(d)%32) | int32(uint32(aO)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u ^ (z<<(uint(j)%32) | int32(uint32(aE)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v ^ (A<<(uint(j)%32) | int32(uint32(aP)>>(uint(k)%32)))
	bA = az ^ by
	w = bA ^ (f ^ bz)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w ^ (ap<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	x = l ^ bA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x ^ (at<<(uint(h)%32) | int32(uint32(z)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w ^ (B<<(uint(d)%32) | int32(uint32(aG)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x ^ (y<<(uint(d)%32) | int32(uint32(aK)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w ^ (B<<(uint(j)%32) | int32(uint32(aH)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x ^ (y<<(uint(j)%32) | int32(uint32(aL)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x<<(uint(h)%32) | int32(uint32(v)>>(uint(i)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u<<(uint(h)%32) | int32(uint32(x)>>(uint(i)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w<<(uint(h)%32) | int32(uint32(u)>>(uint(i)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v<<(uint(h)%32) | int32(uint32(w)>>(uint(i)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w<<(uint(d)%32) | int32(uint32(u)>>(uint(g)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v<<(uint(d)%32) | int32(uint32(w)>>(uint(g)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x<<(uint(d)%32) | int32(uint32(v)>>(uint(g)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u<<(uint(d)%32) | int32(uint32(x)>>(uint(g)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w<<(uint(j)%32) | int32(uint32(u)>>(uint(k)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v<<(uint(j)%32) | int32(uint32(w)>>(uint(k)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x<<(uint(j)%32) | int32(uint32(v)>>(uint(k)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u<<(uint(j)%32) | int32(uint32(x)>>(uint(k)%32)) ^ o
	if uint32(C) < 129 {
		goto a
	}
	I = 31
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u<<(uint(I)%32) | int32(uint32(x)>>(uint(J)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w<<(uint(I)%32) | int32(uint32(u)>>(uint(J)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = v<<(uint(I)%32) | int32(uint32(w)>>(uint(J)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x<<(uint(I)%32) | int32(uint32(v)>>(uint(J)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q<<(uint(I)%32) | int32(uint32(o)>>(uint(J)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = r<<(uint(I)%32) | int32(uint32(q)>>(uint(J)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p<<(uint(I)%32) | int32(uint32(r)>>(uint(J)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o<<(uint(I)%32) | int32(uint32(p)>>(uint(J)%32)) ^ l
	if uint32(C) < 193 {
		goto a
	}
	al = 19
	am = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e<<(uint(al)%32) | int32(uint32(l)>>(uint(am)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f<<(uint(al)%32) | int32(uint32(e)>>(uint(am)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(al)%32) | int32(uint32(f)>>(uint(am)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(al)%32) | int32(uint32(n)>>(uint(am)%32)) ^ A
	an = 31
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u ^ (ap<<(uint(an)%32) | int32(uint32(A)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w ^ (aq<<(uint(an)%32) | int32(uint32(y)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v ^ (at<<(uint(an)%32) | int32(uint32(z)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = x ^ (ar<<(uint(an)%32) | int32(uint32(B)>>(uint(ao)%32)))
a:
	aA = 56
	O = l0 + aA
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = aB
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 4441
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = aB
	cL = (cK-1)&7 | (cJ<<2+aA)&aA
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cN = cM | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cN)
	return 1
c:
	if C != 192 {
		goto a
	}
	goto d
e:
	aX = 0
	ax = aX
	e = aw
	f = av
	ay = aX
	goto b
}
func Fn9276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, e, g, c, q, r, j, s, t, u, v, w, k, x, y, l int32
	var z, A, B, C, D, E, F, G, f, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, h, d, aa, ab, ac int32
	var n, ad, ae, af, ag, ah, o, ai, aj, p, ak, al, am, an, ao, ap int32
	var aq, ar, i, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ int32
	var aL, aM int64
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	if l5 != 0 {
		g = 8
		c = e + g
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		r = *(*int32)(unsafe.Add(a, uint32(c)+4))
		j = 4
		s = 252645135
		t = (q ^ int32(uint32(r)>>(uint(j)%32))) & s
		u = t<<(uint(j)%32) ^ r
		v = 65535
		w = q ^ t
		k = 16
		x = u&v ^ int32(uint32(w)>>(uint(k)%32))
		y = x ^ u
		l = 2
		z = x<<(uint(k)%32) ^ w
		A = 858993459
		B = (int32(uint32(y)>>(uint(l)%32)) ^ z) & A
		C = B ^ z
		D = B<<(uint(l)%32) ^ y
		E = 16711935
		F = (int32(uint32(C)>>(uint(g)%32)) ^ D) & E
		G = F ^ D
		f = 1
		H = F<<(uint(g)%32) ^ C
		I = 1431655765
		J = (int32(uint32(G)>>(uint(f)%32)) ^ H) & I
		*(*int32)(unsafe.Add(a, uint32(c))) = J ^ H
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = J<<(uint(f)%32) ^ G
		m.StepsLeft = b - 1
		Fn9271(m, c, l2, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9271(m, c, l3, 0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9271(m, c, l4, f)
		a = m.M
		b = m.StepsLeft
		K = *(*int32)(unsafe.Add(a, uint32(c)))
		L = *(*int32)(unsafe.Add(a, uint32(c)+4))
		N = (K ^ int32(uint32(L)>>(uint(f)%32))) & I
		O = N ^ K
		P = N<<(uint(f)%32) ^ L
		Q = (int32(uint32(O)>>(uint(g)%32)) ^ P) & E
		R = Q ^ P
		S = Q<<(uint(g)%32) ^ O
		T = (int32(uint32(R)>>(uint(l)%32)) ^ S) & A
		U = T<<(uint(l)%32) ^ R
		V = S ^ T
		W = U&v ^ int32(uint32(V)>>(uint(k)%32))
		X = W ^ U
		Y = W<<(uint(k)%32) ^ V
		Z = (int32(uint32(X)>>(uint(j)%32)) ^ Y) & s
		*(*int32)(unsafe.Add(a, uint32(c))) = Z ^ Y
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z<<(uint(j)%32) ^ X
	} else {
		h = 8
		d = e + h
		aa = 0
		ab = *(*int32)(unsafe.Add(a, uint32(d)))
		ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
		n = 4
		ad = 252645135
		ae = (ab ^ int32(uint32(ac)>>(uint(n)%32))) & ad
		af = ae<<(uint(n)%32) ^ ac
		ag = 65535
		ah = ab ^ ae
		o = 16
		ai = af&ag ^ int32(uint32(ah)>>(uint(o)%32))
		aj = ai ^ af
		p = 2
		ak = ai<<(uint(o)%32) ^ ah
		al = 858993459
		am = (int32(uint32(aj)>>(uint(p)%32)) ^ ak) & al
		an = am ^ ak
		ao = am<<(uint(p)%32) ^ aj
		ap = 16711935
		aq = (int32(uint32(an)>>(uint(h)%32)) ^ ao) & ap
		ar = aq ^ ao
		i = 1
		as = aq<<(uint(h)%32) ^ an
		at = 1431655765
		au = (int32(uint32(ar)>>(uint(i)%32)) ^ as) & at
		*(*int32)(unsafe.Add(a, uint32(d))) = au ^ as
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = au<<(uint(i)%32) ^ ar
		m.StepsLeft = b - 1
		Fn9271(m, d, l4, aa)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9271(m, d, l3, i)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9271(m, d, l2, aa)
		a = m.M
		b = m.StepsLeft
		av = *(*int32)(unsafe.Add(a, uint32(d)))
		aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
		ax = (av ^ int32(uint32(aw)>>(uint(i)%32))) & at
		ay = ax ^ av
		az = ax<<(uint(i)%32) ^ aw
		aA = (int32(uint32(ay)>>(uint(h)%32)) ^ az) & ap
		aB = aA ^ az
		aC = aA<<(uint(h)%32) ^ ay
		aD = (int32(uint32(aB)>>(uint(p)%32)) ^ aC) & al
		aE = aD<<(uint(p)%32) ^ aB
		aF = aC ^ aD
		aG = aE&ag ^ int32(uint32(aF)>>(uint(o)%32))
		aH = aG ^ aE
		aI = aG<<(uint(o)%32) ^ aF
		aJ = (int32(uint32(aH)>>(uint(n)%32)) ^ aI) & ad
		*(*int32)(unsafe.Add(a, uint32(d))) = aJ ^ aI
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ<<(uint(n)%32) ^ aH
	}
	aM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var q, a, k, l, r, f, i, n, g, h, d, o, s, p, e, j int32
	var t, u, v int32
	_ = t
	q = m.G0
	a = q - 96
	m.G0 = a
	base.MemoryFill(m, a+20, int32(0), int32(76))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = -1009589776
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(a))) = -1167088121787636991
	if l1 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+20))
	l = k + l1<<3
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l
	r = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = r + base.B2i32(uint32(l) < uint32(k)) + int32(uint32(l1)>>29)
	f = *(*int32)(unsafe.Add(b, uint32(a)+92))
	if f != 0 {
		goto c
	}
	h = l0
	d = l1
d:
	o = int32(uint32(d) >> 6)
	if o != 0 {
		goto e
	}
	p = h
	e = d
f:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = e
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a+28, p, e)
a:
	if l2 != 0 {
		goto g
	}
	j = 13692256
h:
	m.StepsLeft = c - 1
	t = Fn8597(m, j, a)
	b = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn6408(m, a, 96)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.G0 = a + 96
	m.StepsLeft = c
	return j
e:
	m.StepsLeft = c - 1
	Fn8595(m, a, h, o)
	b = m.M
	c = m.StepsLeft
	p = h + d&-64
	e = d & 63
	goto f
i:
	if l1 != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(b, uint32(a)+92))
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = s + l1
	goto a
c:
	i = a + 28
	n = i + f
	if uint32(l1+f|l1) < 64 {
		goto i
	}
	g = 64 - f
	if g != 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	Fn8595(m, a, i, 1)
	b = m.M
	c = m.StepsLeft
	base.MemoryFill(m, i, int32(0), int32(68))
	h = l0 + g
	d = l1 - g
	goto d
l:
	base.MemoryCopy(m, n, l0, g)
	goto m
j:
	base.MemoryCopy(m, n, l0, l1)
	goto k
g:
	j = l2
	goto h
b:
	m.StepsLeft = c
	return 0
}
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var C, P, Q, D, E, F, e, k, l, G, H, I, J, h, n, w int32
	var g, K, o, R, p, c, b, S, f, T, d, U, V, x, q, r int32
	var i, L, W, s, X, Y, Z, aa, y, t, ab, u, ac, ad, ae, af int32
	var z, A, ag, v, ah, ai, aj, ak, B, N, O int32
	C = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = C
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if P&2 == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if uint32(Q-1) < 2 {
			D = 4626
		} else {
			D = 4614
		}
		E = D
	} else {
		E = 4614
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 16711935
	k = 8
	l = 24
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = base.I32_rotr(I&e, k) | base.I32_rotr(I, l)&e ^ -1548633402
	h = base.I32_rotr(F&e, k) | base.I32_rotr(F, l)&e ^ -1301273892
	n = base.I32_rotr(G&e, k) | base.I32_rotr(G, l)&e ^ 1736282519
	w = base.I32_rotr(H&e, k) | base.I32_rotr(H, l)&e ^ 1453994832
	g = 0
	K = -4
	for {
		j--
		if j < 0 {
			j = base.StepsOut(m, j)
		}
		o = C + g
		R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
		p = h ^ R ^ n ^ w
		c = 16
		b = 255
		S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[152]))))
		f = 24
		T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32)))+uint32(_consts[152]))))
		d = 8
		U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[152]))))
		V = int32(*(*uint8)(unsafe.Add(a, uint32(p&b)+uint32(_consts[152]))))
		x = S<<(uint(c)%32) | T<<(uint(f)%32) | U<<(uint(d)%32) | V
		q = 13
		r = 23
		i = J ^ base.I32_rotl(x, q) ^ base.I32_rotl(x, r) ^ x
		*(*int32)(unsafe.Add(a, uint32(o))) = i
		L = 4
		W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
		s = h ^ W ^ n ^ i
		X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[152]))))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32)))+uint32(_consts[152]))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[152]))))
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(s&b)+uint32(_consts[152]))))
		y = X<<(uint(c)%32) | Y<<(uint(f)%32) | Z<<(uint(d)%32) | aa
		t = w ^ (base.I32_rotl(y, q) ^ base.I32_rotl(y, r)) ^ y
		*(*int32)(unsafe.Add(a, uint32(o+L))) = t
		ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
		u = h ^ ab ^ i ^ t
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[152]))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[152]))))
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[152]))))
		af = int32(*(*uint8)(unsafe.Add(a, uint32(u&b)+uint32(_consts[152]))))
		z = ac<<(uint(c)%32) | ad<<(uint(f)%32) | ae<<(uint(d)%32) | af
		A = n ^ (base.I32_rotl(z, q) ^ base.I32_rotl(z, r)) ^ z
		*(*int32)(unsafe.Add(a, uint32(o+d))) = A
		ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
		v = i ^ ag ^ t ^ A
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[152]))))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32)))+uint32(_consts[152]))))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[152]))))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(v&b)+uint32(_consts[152]))))
		B = ah<<(uint(c)%32) | ai<<(uint(f)%32) | aj<<(uint(d)%32) | ak
		N = h ^ (base.I32_rotl(B, q) ^ base.I32_rotl(B, r)) ^ B
		*(*int32)(unsafe.Add(a, uint32(o+12))) = N
		O = K + L
		if uint32(O) < 28 {
			J = i
			h = N
			n = A
			w = t
			g = g + c
			K = O
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	m.StepsLeft = j
	return 1
}
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, h, c, i, d, j, e int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn9350(m, l0, l1, l2, l5, l4, l5)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto c
	}
	b = 102
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, c, 8649441)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, b, d, d)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	b = 106
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	d = 0
	m.StepsLeft = a - 1
	c = Fn8898(m, l0, l1, l2, l3, l4, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == d)|base.B2i32(c == e) == e {
		goto b
	}
	if c == 0 {
		g = d
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9360(m, c, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = c
	goto f
}
func Fn9361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	d = 0
	m.StepsLeft = a - 1
	c = Fn8900(m, l0, l1, l2, l3, l4, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == d)|base.B2i32(c == e) == e {
		goto b
	}
	if c == 0 {
		g = d
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9360(m, c, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = c
	goto f
}
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l2 == 12 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+616)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+292)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+620)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+296)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+624)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+300)) = d
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	c = 0
	m.StepsLeft = a - 1
	d = Fn8898(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == c)|base.B2i32(d == e) == e {
		goto b
	}
	if d == 0 {
		g = c
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9382(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = d
	goto f
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	c = 0
	m.StepsLeft = a - 1
	d = Fn8900(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == c)|base.B2i32(d == e) == e {
		goto b
	}
	if d == 0 {
		g = c
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9382(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = d
	goto f
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if uint32(l3) < uint32(l5) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(i != 0)
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8535258)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 106, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9473(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 16842816
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	return
}
func Fn9482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	if l3 == 0 {
		goto b
	}
	if uint32(l3) < uint32(c) {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn9472(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603973)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 218, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+228))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	if l3 == 0 {
		goto b
	}
	if uint32(l3) < uint32(c) {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn9477(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603999)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 218, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, p, i, j, d, q, r, s, k, e, l, t, n, o int32
	var f, u, v int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto a
	}
	c = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn18578(m, 8637126, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
a:
	d = 0
g:
	if d == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+232)))
	m.StepsLeft = a - 1
	r = Fn6712(m, d, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn18578(m, 8636566, l)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn6712(m, f, 128)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
f:
	d = c
	goto g
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
j:
	f = e
	goto k
}
func Fn9557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, p, i, j, d, q, r, s, k, e, l, t, n, o int32
	var f, u, v int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto a
	}
	c = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn18578(m, 8637126, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
a:
	d = 0
g:
	if d == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	m.StepsLeft = a - 1
	r = Fn6712(m, d, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn18578(m, 8636566, l)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn6712(m, f, 64)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
f:
	d = c
	goto g
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
j:
	f = e
	goto k
}
func Fn9559(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, g, h, e int32
	m.StepsLeft = a - 1
	b = Fn11736(m, 136, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn8530(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	if d != 0 {
		*(*int32)(unsafe.Add(c, uint32(b)+132)) = -1
		e = b
		goto c
	}
	m.StepsLeft = a - 1
	Fn11740(m, b, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9562(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, f, g int32
	m.StepsLeft = a - 1
	b = Fn11737(m, 20, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11740(m, b, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn9559(m)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = d
	if d != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, d, i, j, k, l, n, c, o, p, f int32
	m.StepsLeft = a - 1
	g = Fn9566(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	o = Fn9561(m, e, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto c
d:
	d = l0 + 8
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	k = Fn9561(m, e, l1, l2, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8873(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
}
func Fn9572(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, e int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 20, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn8530(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(c))) = l0
		e = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn8531(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8873(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9586(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, f, g int32
	m.StepsLeft = a - 1
	b = Fn11737(m, 120, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11740(m, b, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn8660(m)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = d
	if d != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9601(m *base.Module, l0 int32) {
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
	m.StepsLeft = a - 1
	Fn8430(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8876(m, l0+8)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn6408(m, l0+36, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn6408(m, l0+708, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, p, i, j, d, q, r, s, k, e, l, t, n, o int32
	var f, u, v, w, x, y int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	c = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn18578(m, 8637126, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
b:
	d = 0
g:
	if d == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	r = Fn6712(m, d, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn18578(m, 8636566, l)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	m.StepsLeft = a - 1
	v = Fn8575(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6706(m, f, v)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
f:
	d = c
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
j:
	f = e
	goto k
}
func Fn9625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, i, r, c, e, j, k, d, f, g, h, l, n int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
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
	Fn11733(m, 8993003, 0, 8649647)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 114, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	c = l0 + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+224))
	if e != 0 {
		goto f
	}
	f = l1
	g = l2
g:
	h = g & 15
	if 16 <= uint32(g) {
		goto h
	}
	n = f
i:
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = 0
b:
	goto e
j:
	if h != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = h
	goto b
m:
	if l2 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = l2 + e
	goto b
f:
	j = l0 + 224
	k = j + e
	d = 16 - e
	if uint32(l2) < uint32(d) {
		goto m
	}
	if d != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn9371(m, c, j, 16, 1)
	b = m.M
	a = m.StepsLeft
	f = l1 + d
	g = l2 - d
	goto g
p:
	base.MemoryCopy(m, k, l1, d)
	goto q
h:
	l = g & -16
	m.StepsLeft = a - 1
	Fn9371(m, c, f, l, 1)
	b = m.M
	a = m.StepsLeft
	n = f + l
	goto i
n:
	base.MemoryCopy(m, k, l1, l2)
	goto o
k:
	base.MemoryCopy(m, l0+224, n, h)
	goto l
}
func Fn9626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	m.StepsLeft = a - 1
	Fn9372(m, l0+16, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 16
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8604227)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 114, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, i, b int32
	d = 1
	if l1 == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l1)))
	if e == 0 {
		b = d
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn9635(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn6736(m, l1, l0+60, l0 - -64, 32768)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	b = base.B2i32(h != 0)
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn9710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, c, f, g, h, k, l int32
	var n int64
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == d {
		goto a
	}
	c = e
	f = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f + 1
	h = int32(uint32(c) >> 8)
	if h != 0 {
		c = h
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	n = int64(*(*uint32)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a - 1
	k = Fn6698(m, l0, n, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a - 1
	i = Fn6698(m, l0, 0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return i
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn9723(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, d, a, g, e int32
	if l0 == 0 {
		d = 0
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		d = f
	}
	m.StepsLeft = b - 1
	a = Fn11737(m, 64, 8993003, 0)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a)+48)) = 1074790400
		*(*int64)(unsafe.Add(c, uint32(a)+40)) = 1
		*(*int64)(unsafe.Add(c, uint32(a)+32)) = 8
		*(*int64)(unsafe.Add(c, uint32(a)+24)) = 1048576
		*(*int32)(unsafe.Add(c, uint32(a))) = d
		e = a
	} else {
		e = 0
	}
	m.StepsLeft = b
	return e
}
func Fn9767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, g, h, e, i, j, f int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+140))
	b = 0
	m.StepsLeft = a - 1
	g = Fn9760(m, d, b, l1, l2, l3, l4, b, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	if l2|l4 == 0 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	i = Fn9760(m, d, 1, l1, l2, l3, l4, e, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = i
	goto c
d:
	m.StepsLeft = a
	return 1
}
func Fn9769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a - 1
	f = Fn9770(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	d = 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
	}
e:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	h = Fn9743(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
	goto e
}
func Fn9771(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	Fn6408(m, d+20, 64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, d+84, 64)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
	}
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
	goto c
}
func Fn9773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 1 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	f = Fn9745(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
	}
d:
	d = f
	goto b
c:
	m.StepsLeft = a
	return 0
	goto d
}
func Fn9779(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 172, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+148)) = l0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414488)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786688, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9804(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	Fn6408(m, c+28, 32)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+60, 16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+76, 16)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+96, 48)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(c)+92)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+136)) = d
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a - 1
	f = Fn9808(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	d = 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
	}
e:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	h = Fn9743(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
	goto e
}
func Fn9824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a - 1
	f = Fn9825(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	d = 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
	}
e:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	h = Fn9743(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
	goto e
}
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, c, i, e int32
	if l1 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11737(m, 8, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414629)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 229, d, d)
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	e = c
	goto d
}
func Fn9838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, e, f, l, g int32
	c = 1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != c {
		goto b
	}
	g = c
c:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, d, 8746846)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k == 2 {
		goto d
	}
	e = 193
e:
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, e, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	e = 192
	goto e
}
func Fn9849(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, f, k, g, l, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = e
	if e != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, f, 8628824)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 180, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = f
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn9865(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11742(m, g, h, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, f, g, c, h, i, d int32
	b = 0
	if base.B2i32(l1&7 == b)|base.B2i32(l0 == b) != 0 {
		d = b
		goto a
	}
	e = l1 & 3
	m.StepsLeft = a - 1
	f = Fn8145(m, l0, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = 0
	if base.B2i32(e == c)|base.B2i32(f == c) != 0 {
		d = base.B2i32(e == 0) & base.B2i32(f != c)
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn8146(m, l0, l2, l1&1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = base.B2i32(h != 0)
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn9893(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11742(m, g, h, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, f, g, c, h, i, d int32
	b = 0
	if base.B2i32(l1&7 == b)|base.B2i32(l0 == b) != 0 {
		d = b
		goto a
	}
	e = l1 & 3
	m.StepsLeft = a - 1
	f = Fn7306(m, l0, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = 0
	if base.B2i32(e == c)|base.B2i32(f == c) != 0 {
		d = base.B2i32(e == 0) & base.B2i32(f != c)
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn8136(m, l0, l2, l1&1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = base.B2i32(h != 0)
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn9972(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11742(m, d, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7355(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn7355(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, c)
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
func Fn9984(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var b, h, c, d, e, f, i, a int32
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if l1&2 != 0 {
		goto c
	}
	f = 1
	if l1&f == 0 {
		a = f
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(g, uint32(l0)+68))
	a = base.B2i32(i != 0)
a:
	return a
c:
	h = int32(*(*uint8)(unsafe.Add(g, uint32(l0)+8)))
	c = 1
	d = h & c
	if l1&c == 0 {
		a = d
		goto a
	}
	e = 0
	if d == e {
		a = e
		goto a
	}
	goto b
	goto b
}
func Fn10092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	m.StepsLeft = a - 1
	d = Fn10084(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn8875(m, l0+16, l1, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8485051)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, c, c)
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
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn10114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, l, n, o, e int32
	d = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	if l3 == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+52))
	m.StepsLeft = a - 1
	j = Fn8522(m, g, c, 32, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn10111(m, l0, l1, l2, c, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = l
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10260(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn7276(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7276(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn8425(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11742(m, k, l, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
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
}
func Fn10266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, h, i, j, d int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = e + 1
	if base.B2i32(0 < e) == 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8112(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	m.StepsLeft = a - 1
	i = Fn10267(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn10317(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	m.StepsLeft = a - 1
	Fn8430(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	Fn8425(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	m.StepsLeft = a - 1
	Fn11740(m, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11740(m, i, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7301(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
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
}
func Fn10488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, n, g, h, d, i, j, k, o, p, l int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto a
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn18578(m, 8719398, f)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
g:
	l = 1
h:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a
	return 0
d:
	d = c
	goto e
f:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	if j != 0 {
		goto i
	}
	k = i
j:
	m.StepsLeft = a - 1
	o = Fn6727(m, d, k, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	if o == 0 {
		l = i
		goto h
	}
	goto g
i:
	k = l0 + 8
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn10605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, n, g, h, d, i, j, k, o, p, l int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto a
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn18578(m, 8719398, f)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
g:
	l = 1
h:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a
	return 0
d:
	d = c
	goto e
f:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+572))
	if j != 0 {
		goto i
	}
	k = i
j:
	m.StepsLeft = a - 1
	o = Fn6727(m, d, k, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	if o == 0 {
		l = i
		goto h
	}
	goto g
i:
	k = l0 + 316
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn10641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, n, g, h, d, i, j, k, o, p, l int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto a
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn18578(m, 8719398, f)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
g:
	l = 1
h:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a
	return 0
d:
	d = c
	goto e
f:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+580))
	if j != 0 {
		goto i
	}
	k = i
j:
	m.StepsLeft = a - 1
	o = Fn6727(m, d, k, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	if o == 0 {
		l = i
		goto h
	}
	goto g
i:
	k = l0 + 324
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn10667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, f, i, j, k, l, c int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = e + 1
	if base.B2i32(0 < e) == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8112(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	f = 1
	if l2 == 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn8879(m, l0+8, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = base.B2i32(k != 0)
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn10672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, n, i, j, e, k, o, p, l, q, r, f int32
	c = 0
	if l0 == c {
		f = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	d = l1
	h = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn18578(m, 8426843, h)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	i = d + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		d = i
		h = j
		goto c
	}
b:
	e = 0
e:
	if e != 0 {
		goto f
	}
g:
	f = 1
a:
	m.StepsLeft = a
	return f
d:
	e = d
	goto e
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if k != 0 {
		goto h
	}
	l = 8993003
i:
	m.StepsLeft = a - 1
	q = Fn6725(m, e, l)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	if q == 0 {
		f = c
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	o = Fn8574(m, k)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		l = o
		goto i
	}
j:
	m.StepsLeft = a
	return 0
}
func Fn10688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = 4096
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	h = Fn10689(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445804)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 128, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = 8192
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	h = Fn10689(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445853)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 128, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if !(uint32(d) <= 1) {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 8192
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445828)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 128, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10703(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, f int32
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)))
	switch e {
	case 0:
		goto a
	default:
	case 10:
		goto c
	}
	b = b + 8
	goto b
a:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(c, uint32(b+4)))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn10805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, g, i, e, j, f, k, l, n, o, p int32
	m.StepsLeft = a - 1
	c = Fn7227(m, l1, 134, 8809415, 8553720)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	if c == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6265(m, g)
	b = m.M
	a = m.StepsLeft
	e = i
b:
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn7201(m, c, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7217(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return n
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn7217(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn7160(m, 5995, 8781503, l0, l1, f, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
}
func Fn10912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, k, e int32
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	d = Fn6298(m, l0+9, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538916)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786690, c, c)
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
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	k = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	e = k
	goto d
}
func Fn10997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, d, l, e, n, f int32
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	d = k << 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	e = Fn6298(m, l, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a
	return f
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
	Fn11733(m, 8993003, 0, 8538974)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786690, c, c)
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
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = d
	goto d
}
func Fn11094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = int32(uint32(l0+7) >> 3)
	if l1 != 0 {
		if l2 != 0 {
			return a*3 + 44
		}
		return a<<1 - -64
	}
	if l2 != 0 {
		return a + 4
	}
	b = 4
	return int32(uint32(l0+15)>>(uint(b)%32))*5 + a<<1 + b
}
func Fn11118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, f, d, g, l, h, i, e, n, o, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 4
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		goto a
	}
	d = l1
	g = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn18578(m, 8498048, g)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto d
	}
	h = d + 20
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		d = h
		g = i
		goto c
	}
a:
	e = 0
e:
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6722(m, e, c+12, 256)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		goto b
	}
	j = 0
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
b:
	j = 1
	goto g
d:
	e = d
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn11210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, i, j, k, l, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	e = f & 61440
	if e != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+260))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 6 {
		c = d
		goto a
	}
c:
	m.StepsLeft = a - 1
	k = Fn8693(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	c = base.B2i32(k != 0)
a:
	m.StepsLeft = a
	return c
b:
	if e != 4096 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+260))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 912 {
		goto c
	}
	c = d
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn11242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, f, d, g, l, h, i, e, n, o, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		goto a
	}
	d = l1
	g = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn18578(m, 8656010, g)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto d
	}
	h = d + 20
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		d = h
		g = i
		goto c
	}
a:
	e = 0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 4
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6722(m, e, c+12, 32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		goto b
	}
	j = 0
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
d:
	e = d
	goto e
b:
	j = 1
	goto g
f:
	m.StepsLeft = a
	return 0
}
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, i, d, e, f, j, g int32
	m.StepsLeft = a - 1
	b = Fn11255(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	d = 16
	e = i - d
	if int32(1)<<(uint(e)%32)&65793 != 0 {
		goto d
	}
	f = 0
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 2
	g = b
	goto c
d:
	f = base.B2i32(uint32(e) <= uint32(d))
	goto e
f:
	m.StepsLeft = a - 1
	Fn11254(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11275(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d int32
	var f, g, h, i int64
	m.StepsLeft = b - 1
	c = Fn11736(m, 32, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		f = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
		g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		d = c
	} else {
		d = 0
	}
	m.StepsLeft = b
	return d
}
func Fn11344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, j, r, k, d, l, c, e, g, n, o, p, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(h) <= uint32(l3) {
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = f + l2
			j = f + l1
			r = m.G0
			k = 16
			d = r - k
			m.G0 = d
			l = *(*int32)(unsafe.Add(b, uint32(i)))
			c = 16711935
			e = 8
			g = 24
			*(*int32)(unsafe.Add(b, uint32(d)+8)) = base.I32_rotr(l&c, e) | base.I32_rotr(l, g)&c
			n = *(*int32)(unsafe.Add(b, uint32(i)+4))
			*(*int32)(unsafe.Add(b, uint32(d)+12)) = base.I32_rotr(n&c, e) | base.I32_rotr(n, g)&c
			m.StepsLeft = a - 1
			Fn11336(m, d+e, l0+128)
			b = m.M
			a = m.StepsLeft
			o = *(*int32)(unsafe.Add(b, uint32(d)+8))
			*(*int32)(unsafe.Add(b, uint32(j))) = base.I32_rotr(o&c, e) | base.I32_rotr(o, g)&c
			p = *(*int32)(unsafe.Add(b, uint32(d)+12))
			*(*int32)(unsafe.Add(b, uint32(j)+4)) = base.I32_rotr(p&c, e) | base.I32_rotr(p, g)&c
			m.G0 = d + k
			q = f + h
			if uint32(q) <= uint32(l3-h) {
				f = q
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var ay, g, p, K, L, N, d, k, C, q, e, O, D, az, aA, r int32
	var s, P, Q, f, aB, aC, R, h, S, l, T, t, U, V, E, W int32
	var u, v, aD, X, aE, Y, aF, Z, aG, aa, ab, w, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, c, x, i, j, F, an, ao, aH, aI int32
	var aJ, n, G, o, aK, y, z, H, I, ap, aq, ar, as, at, J, au int32
	var A, B, aL, aM, av, aN, aw, aO, ax int32
	var aP, aQ int64
	ay = m.G0
	g = ay - 16
	m.G0 = g
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aP
	if l3 != 0 {
		p = g + 8
		K = *(*int32)(unsafe.Add(a, uint32(p)+4))
		L = 16
		N = *(*int32)(unsafe.Add(a, uint32(p)))
		d = int32(uint32(K) >> (uint(L) % 32))
		k = K
		C = N
		q = int32(uint32(N) >> (uint(L) % 32))
		e = l2
		O = 3
		D = 5
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			az = *(*int32)(unsafe.Add(a, uint32(e+12)))
			aA = *(*int32)(unsafe.Add(a, uint32(e)))
			r = -1
			s = 65535
			P = (aA + (q&(d^r) + C + d&k)) & s
			Q = 1
			f = P<<(uint(Q)%32) | int32(uint32(P)>>15)
			aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
			aC = *(*int32)(unsafe.Add(a, uint32(e+4)))
			R = (aC + q + k&(f^r) + d&f) & s
			h = R<<2 | int32(uint32(R)>>14)
			S = (aB + k + d&(h^r) + f&h) & s
			l = S<<3 | int32(uint32(S)>>13)
			T = (az + d + f&(l^r) + l&h) & s
			t = T<<5 | int32(uint32(T)>>11)
			U = e + 16
			V = D - Q
			if V != 0 {
				d = t
				k = l
				C = f
				q = h
				e = U
				D = V
				continue
			}
			E = O - 1
			if E != 0 {
				if E == 2 {
					W = 6
				} else {
					W = 5
				}
				u = 63
				v = 2
				aD = *(*int32)(unsafe.Add(a, uint32(l2+t&u<<(uint(v)%32))))
				X = aD + f
				aE = *(*int32)(unsafe.Add(a, uint32(l2+X&u<<(uint(v)%32))))
				Y = aE + h
				aF = *(*int32)(unsafe.Add(a, uint32(l2+Y&u<<(uint(v)%32))))
				Z = aF + l
				aG = *(*int32)(unsafe.Add(a, uint32(l2+Z&u<<(uint(v)%32))))
				d = aG + t
				k = Z
				C = X
				q = Y
				e = U
				O = E
				D = W
				continue
			}
			break
			break
		}
		aa = 65535
		ab = 16
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = l&aa | t<<(uint(ab)%32)
		*(*int32)(unsafe.Add(a, uint32(p))) = f&aa | h<<(uint(ab)%32)
	} else {
		w = g + 8
		ac = *(*int32)(unsafe.Add(a, uint32(w)+4))
		ad = 16
		ae = *(*int32)(unsafe.Add(a, uint32(w)))
		af = ae
		ag = ac
		ah = int32(uint32(ae) >> (uint(ad) % 32))
		ai = l2 + 252
		aj = int32(uint32(ac) >> (uint(ad) % 32))
		ak = 3
		al = 5
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			am = 65535
			c = af & am
			x = ag & am
			i = ah
			j = ai
			F = aj
			an = al
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ao = 1
				aH = *(*int32)(unsafe.Add(a, uint32(j-12)))
				aI = *(*int32)(unsafe.Add(a, uint32(j-4)))
				aJ = *(*int32)(unsafe.Add(a, uint32(j)))
				n = F<<11 | int32(uint32(F)>>5) - (aJ + ((c^i)&x ^ c))
				G = -1
				o = x<<13 | int32(uint32(x)>>3) - (aI + c&i + n&(i^G))
				aK = *(*int32)(unsafe.Add(a, uint32(j-8)))
				y = i<<14 | int32(uint32(i)>>2) - (aK + c&n + o&(c^G))
				z = 65535
				H = n & z
				I = c<<15 | int32(uint32(c)>>(uint(ao)%32)) - (aH + o&n + y&(H^G))
				ap = I & z
				aq = o & z
				ar = y & z
				as = j - 16
				at = an - ao
				if at != 0 {
					c = ap
					x = aq
					i = ar
					j = as
					F = H
					an = at
					continue
				}
				break
				break
			}
			J = ak - 1
			if J != 0 {
				if J == 2 {
					au = 6
				} else {
					au = 5
				}
				A = 63
				B = 2
				aL = *(*int32)(unsafe.Add(a, uint32(l2+y&A<<(uint(B)%32))))
				aM = *(*int32)(unsafe.Add(a, uint32(l2+I&A<<(uint(B)%32))))
				av = 65535
				aN = *(*int32)(unsafe.Add(a, uint32(l2+o&A<<(uint(B)%32))))
				aw = n - aN
				aO = *(*int32)(unsafe.Add(a, uint32(l2+aw&A<<(uint(B)%32))))
				af = I - aO
				ag = o - aL
				ah = (y - aM) & av
				ai = as
				aj = aw & av
				ak = J
				al = au
				continue
			}
			break
			break
		}
		ax = 16
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq | H<<(uint(ax)%32)
		*(*int32)(unsafe.Add(a, uint32(w))) = ap | ar<<(uint(ax)%32)
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aQ
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn11409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, T, f, c, d, n, s, t, g, U, h, V, i, W, X, Y int32
	var u, o, j, v, e, w, Z, x, y, z, aa, A, B, p, ab, C int32
	var D, E, ac, F, G, H, q, ad, I, J, K, ae, L, r, af, N int32
	var O, P, ag, Q, R, k, S int32
	l = l0 + 128
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(T)
	f = l0 + 130
	c = 4
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l + c
		n = 3
		s = c + n
		*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(s)
		t = 4
		g = 2
		U = c + g
		*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(U)
		h = 1
		V = c + h
		*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(V)
		*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(c)
		i = c - t
		W = i + n
		*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(W)
		X = i + g
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(X)
		Y = i + h
		*(*uint8)(unsafe.Add(a, uint32(d-h))) = uint8(Y)
		*(*uint8)(unsafe.Add(a, uint32(d-g))) = uint8(i)
		if s != 255 {
			c = c + 8
			continue
		}
		break
		break
	}
	u = 0
	o = u
	j = 5
	v = u
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		e = l + j
		w = e - 3
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		y = Z + (v + x)
		z = f + y&255
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aa)
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
		A = e - 2
		B = o + 1
		if l2 != B {
			p = B
		} else {
			p = 0
		}
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		D = ab + (y + C)
		E = f + D&255
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
		*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ac)
		*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(C)
		F = 1
		G = e - F
		H = p + F
		if l2 != H {
			q = H
		} else {
			q = 0
		}
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
		I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
		J = ad + (D + I)
		K = f + J&255
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ae)
		*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(I)
		L = q + 1
		if l2 != L {
			r = L
		} else {
			r = 0
		}
		af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
		N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		O = (af + (N + J)) & 255
		P = f + O
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ag)
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
		Q = r + 1
		if l2 != Q {
			R = Q
		} else {
			R = 0
		}
		if uint32(j-5) < 252 {
			o = R
			j = j + 4
			v = O
			continue
		}
		break
		break
	}
	k = l0 + 392
	base.MemoryFill(m, l0+408, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(k))) = -1167088121787636991
	S = 92
	base.MemoryCopy(m, l0+484, k, S)
	base.MemoryCopy(m, l0+576, k, S)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = -1
	m.StepsLeft = b
	return 1
}
func Fn11465(m *base.Module, l0 int32) {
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
	m.StepsLeft = a - 1
	Fn8876(m, l0+20)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11742(m, f, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, l0, 32)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn11512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h int32
	_ = e
	e = base.B2i32(l1 < 0)
	if l1 < 0 {
		goto b
	}
	b = int32(uint32(l1) >> 23)
c:
	if b != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn11735(m, g, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	b = 2
	goto c
d:
	if l1 < 0 {
		goto e
	}
	d = 8388607
f:
	m.StepsLeft = a - 1
	Fn11735(m, b, d&l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	d = 2147483647
	goto f
a:
	m.StepsLeft = a
	return
}
func Fn11531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, e, c, i, j, k, l, d int32
	if l1 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = 1
	c = h + e
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if i&e == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn8861(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn11491(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	f = Fn11501(m, l0, 1, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn11532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, f, g, h, i, b int32
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11491(m, l0)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	b = 1
a:
	m.StepsLeft = a
	return b
c:
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	d = 1
	m.StepsLeft = a - 1
	e = Fn11489(m, l0, d, d)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e < 0 {
		b = c
		goto a
	}
	if e != 0 {
		b = 1
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn11490(m, l0)
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return g
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn11539(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, e, n, f, g, h, c int32
	_ = n
	d = 0
	m.StepsLeft = a - 1
	i = Fn11550(m, 13694552)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn11542(m, 13694388)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = 13694552
	f = *(*int32)(unsafe.Add(b, _consts[157]))
	if uint32(f) <= 255 {
		goto d
	}
e:
	c = d
b:
	*(*int32)(unsafe.Add(b, _consts[156])) = c
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[158])) = uint8(e)
	c = e
	goto b
d:
	*(*int32)(unsafe.Add(b, _consts[157])) = 257
	g = f << 3
	h = 0
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[159]))) = h
	*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[160]))) = uint8(h)
	goto e
}
func Fn11540(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, j, k, l, e, n, f, b, o, g, h, i int32
	if l0 != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	j = Fn11751(m, 13694556, 7405)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(c, _consts[156]))
	if l == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(c, _consts[157]))
	if uint32(e) <= 255 {
		goto d
	}
	f = 0
e:
	b = f
a:
	o = int32(*(*uint8)(unsafe.Add(c, _consts[158])))
	if o&1 != 0 {
		goto f
	}
	g = b
g:
	if b != 0 {
		goto h
	}
	h = g
i:
	i = h
j:
	m.StepsLeft = a
	return i
b:
	i = l0
	goto j
c:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(c, uint32(e<<3)+uint32(_consts[159])))
	f = n
	goto e
f:
	g = 13694388
	goto g
h:
	h = b
	goto i
}
func Fn11544(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, i, j, k, e, l, f, b, n, g, h int32
	d = 0
	if l0 == d {
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	i = Fn11751(m, 13694556, 7405)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	if i == 0 {
		b = d
	} else {
		k = *(*int32)(unsafe.Add(c, _consts[156]))
		if k == 0 {
			b = d
		} else {
			e = *(*int32)(unsafe.Add(c, _consts[157]))
			if uint32(e) <= 255 {
				l = *(*int32)(unsafe.Add(c, uint32(e<<3)+uint32(_consts[159])))
				f = l
			} else {
				f = 0
			}
			b = f
		}
	}
	n = int32(*(*uint8)(unsafe.Add(c, _consts[158])))
	if n&1 != 0 {
		g = 13694388
	} else {
		g = b
	}
	if b != 0 {
		h = b
	} else {
		h = g
	}
	m.StepsLeft = a
	return base.B2i32(l0 == h)
}
func Fn11564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, e, d, j, k, l, g, c, h int32
	var n, o int64
	if l0 == 0 {
		f = 0
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = i
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(e) <= uint32(l3) {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			l = m.G0
			g = 16
			c = l - g
			m.G0 = c
			n = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = n
			m.StepsLeft = a - 1
			Fn9270(m, c+8, j, k)
			b = m.M
			a = m.StepsLeft
			o = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = o
			m.G0 = c + g
			h = d + e
			if uint32(h) <= uint32(l3-e) {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, i, h, f, j, k, t, u, l, d, n, c, e, g, o, p int32
	var q, r int32
	if l0 == 0 {
		i = 0
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = s
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(h) <= uint32(l3) {
		f = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = l2 + f
			k = l1 + f
			t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			u = m.G0
			l = 16
			d = u - l
			m.G0 = d
			n = *(*int32)(unsafe.Add(a, uint32(j)))
			c = 16711935
			e = 8
			g = 24
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(n&c, e) | base.I32_rotr(n, g)&c
			o = *(*int32)(unsafe.Add(a, uint32(j)+4))
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(o&c, e) | base.I32_rotr(o, g)&c
			m.StepsLeft = b - 1
			Fn11336(m, d+e, t)
			a = m.M
			b = m.StepsLeft
			p = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_rotr(p&c, e) | base.I32_rotr(p, g)&c
			q = *(*int32)(unsafe.Add(a, uint32(d)+12))
			*(*int32)(unsafe.Add(a, uint32(k)+4)) = base.I32_rotr(q&c, e) | base.I32_rotr(q, g)&c
			m.G0 = d + l
			r = f + h
			if uint32(r) <= uint32(l3-h) {
				f = r
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn11593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, c, f, g, h, k, i int32
	if l0 == 0 {
		e = 0
	} else {
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = j
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if uint32(d) <= uint32(l3) {
		c = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = l2 + c
			g = l1 + c
			h = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			if k != 0 {
				m.StepsLeft = a - 1
				Fn11356(m, f, g, h)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11357(m, f, g, h)
				b = m.M
				a = m.StepsLeft
			}
			i = c + d
			if uint32(i) <= uint32(l3-d) {
				c = i
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8569(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(d)+128))
	m.StepsLeft = a - 1
	Fn8928(m, l2, l1, l3, d, l0+32, c+12, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8570(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, e, d, j, g, k, l, c, h int32
	var n, o int64
	if l0 == 0 {
		f = 0
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = i
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(e) <= uint32(l3) {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			g = j + 4
			k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			l = m.G0
			c = l - 16
			m.G0 = c
			n = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = n
			if k != 0 {
				m.StepsLeft = a - 1
				Fn11373(m, c+8, g)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11374(m, c+8, g)
				b = m.M
				a = m.StepsLeft
			}
			o = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = o
			m.G0 = c + 16
			h = d + e
			if uint32(h) <= uint32(l3-e) {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, h, g, d, i, j, k, w, x, c, l, e, n, o, p, q int32
	var f, r, s, t, u int32
	if l0 == 0 {
		h = 0
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = v
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(g) <= uint32(l3) {
		d = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = l2 + d
			j = l1 + d
			k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			x = m.G0
			c = x - 16
			m.G0 = c
			l = *(*int32)(unsafe.Add(a, uint32(i)))
			e = 16711935
			n = 8
			o = 24
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(l&e, n) | base.I32_rotr(l, o)&e
			p = *(*int32)(unsafe.Add(a, uint32(i)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(p&e, n) | base.I32_rotr(p, o)&e
			if w != 0 {
				m.StepsLeft = b - 1
				Fn11315(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			} else {
				m.StepsLeft = b - 1
				Fn11316(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+8))
			f = 16711935
			r = 8
			s = 24
			*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_rotr(q&f, r) | base.I32_rotr(q, s)&f
			t = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = base.I32_rotr(t&f, r) | base.I32_rotr(t, s)&f
			m.G0 = c + 16
			u = d + g
			if uint32(u) <= uint32(l3-g) {
				d = u
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn11617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, h, g, d, i, j, k, w, x, c, l, e, n, o, p, q int32
	var f, r, s, t, u int32
	if l0 == 0 {
		h = 0
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = v
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(g) <= uint32(l3) {
		d = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = l2 + d
			j = l1 + d
			k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			x = m.G0
			c = x - 16
			m.G0 = c
			l = *(*int32)(unsafe.Add(a, uint32(i)))
			e = 16711935
			n = 8
			o = 24
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(l&e, n) | base.I32_rotr(l, o)&e
			p = *(*int32)(unsafe.Add(a, uint32(i)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(p&e, n) | base.I32_rotr(p, o)&e
			if w != 0 {
				m.StepsLeft = b - 1
				Fn11294(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			} else {
				m.StepsLeft = b - 1
				Fn11295(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+8))
			f = 16711935
			r = 8
			s = 24
			*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_rotr(q&f, r) | base.I32_rotr(q, s)&f
			t = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = base.I32_rotr(t&f, r) | base.I32_rotr(t, s)&f
			m.G0 = c + 16
			u = d + g
			if uint32(u) <= uint32(l3-g) {
				d = u
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, i, b, g, d, j, k, h int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f == 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(f)+4))
	b = i
a:
	g = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	if uint32(b) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(c, uint32(g)+248))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, d+l2, d+l1, g)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	h = d + b
	if uint32(h) <= uint32(l3-b) {
		d = h
		goto d
	}
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8569(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8928(m, l2, l1, l3, d, l0+32, c+12, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8570(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8569(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8931(m, l2, l1, l3, d, l0+32, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8570(m, l0, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var bb, ao, ag, G, u, c, g, ah, ai, bc, ap, h, s, v, H, I int32
	var e, bd, J, be, K, bf, L, w, bg, aq, bh, ar, N, bi, bj, bk int32
	var bl, as, at, bm, au, O, bn, bo, bp, bq, av, br, aw, P, bs, bt int32
	var bu, bv, ax, aj, ay, az, aA, aB, bw, aC, aD, aE, bx, by, bz, x int32
	var k, y, z, A, aF, l, i, bA, n, b, bB, o, bC, p, bD, aG int32
	var bE, bF, bG, bH, aH, aI, bI, bJ, bK, bL, aJ, aK, t, q, aL, bM int32
	var bN, bO, bP, aM, aN, aO, aP, bQ, aQ, aR, aS, Q, bR, bS, bT, bU int32
	var aT, aU, ak, aV, aW, aX, al, bV, R, bW, bX, bY, bZ, aY, aZ, am int32
	var b0, S, b1, b2, b3, b4, a0, b5, T, b6, b7, b8, b9, a1, an, a2 int32
	var a3, a4, a5, ca, a6, a7, a8, B, cb, C, cc, D, cd, E, F, a9 int32
	var ce, d, cf, cg, ch, U, V, ci, W, f, cj, X, Y, ck, Z, aa int32
	var cl, r, ab, cm, cn, co, cp, ac, cq, cr, cs, ct, ad, cu, cv, cw int32
	var cx, ae, cy, af, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, ba int32
	if l0 == 0 {
		ao = 0
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(l0)))
		ao = bb
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uint32(ag) <= uint32(l3) {
		G = 0
		for {
			j--
			if j < 0 {
				j = base.StepsOut(m, j)
			}
			u = l2 + G
			c = l1 + G
			g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			ah = 0
			if base.B2i32(g == ah)|(base.B2i32(u == ah)|base.B2i32(c == ah)) != 0 {
			} else {
				ai = *(*int32)(unsafe.Add(a, uint32(g)+272))
				if base.B2i32(16 < uint32(ai))|base.B2i32(int32(1)<<(uint(ai)%32)&86016 == 0) != 0 {
				} else {
					bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
					ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
					h = 16711935
					s = 8
					v = 24
					H = bc ^ (base.I32_rotr(ap&h, s) | base.I32_rotr(ap, v)&h)
					I = 14
					e = 1020
					bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&e)+uint32(_consts[136])))
					J = 22
					be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(J)%32))&e)+uint32(_consts[137])))
					K = 6
					bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&e)+uint32(_consts[138])))
					L = 255
					w = 2
					bg = *(*int32)(unsafe.Add(a, uint32(H&L<<(uint(w)%32))+uint32(_consts[139])))
					aq = bd ^ be ^ bf ^ bg
					bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
					ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
					N = bh ^ (base.I32_rotr(ar, v)&h | base.I32_rotr(ar&h, s))
					bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(I)%32))&e)+uint32(_consts[136])))
					bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(J)%32))&e)+uint32(_consts[137])))
					bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(K)%32))&e)+uint32(_consts[138])))
					bl = *(*int32)(unsafe.Add(a, uint32(N&L<<(uint(w)%32))+uint32(_consts[139])))
					as = bi ^ bj ^ bk ^ bl
					at = aq ^ as
					bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
					au = *(*int32)(unsafe.Add(a, uint32(u)+4))
					O = bm ^ (base.I32_rotr(au&h, s) | base.I32_rotr(au, v)&h)
					bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(I)%32))&e)+uint32(_consts[136])))
					bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(J)%32))&e)+uint32(_consts[137])))
					bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&e)+uint32(_consts[138])))
					bq = *(*int32)(unsafe.Add(a, uint32(O&L<<(uint(w)%32))+uint32(_consts[139])))
					av = as ^ (bn ^ bo ^ bp ^ bq)
					br = *(*int32)(unsafe.Add(a, uint32(g)))
					aw = *(*int32)(unsafe.Add(a, uint32(u)))
					P = br ^ (base.I32_rotr(aw&h, s) | base.I32_rotr(aw, v)&h)
					bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(I)%32))&e)+uint32(_consts[136])))
					bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(J)%32))&e)+uint32(_consts[137])))
					bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(K)%32))&e)+uint32(_consts[138])))
					bv = *(*int32)(unsafe.Add(a, uint32(P&L<<(uint(w)%32))+uint32(_consts[139])))
					ax = bs ^ bt ^ bu ^ bv
					aj = av ^ ax
					ay = base.I32_rotl(at^aj, int32(16))
					az = aq ^ av
					aA = base.I32_rotr(az&h, s) | base.I32_rotr(az, v)&h
					aB = ay ^ aA
					bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
					aC = ax ^ at
					aD = aC<<(uint(s)%32)&-16711936 | int32(uint32(aC)>>(uint(s)%32))&h ^ ay
					aE = aD ^ aj
					bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
					by = *(*int32)(unsafe.Add(a, uint32(g)+20))
					bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
					x = aB ^ bw ^ aE
					k = g + 44
					y = bx ^ aA ^ aD
					z = by ^ aj ^ aB
					A = aE ^ bz
					aF = ai + w
					for {
						j--
						if j < 0 {
							j = base.StepsOut(m, j)
						}
						l = 255
						i = 2
						bA = *(*int32)(unsafe.Add(a, uint32(y&l<<(uint(i)%32))+uint32(_consts[136])))
						n = 6
						b = 1020
						bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(n)%32))&b)+uint32(_consts[137])))
						o = 14
						bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(o)%32))&b)+uint32(_consts[139])))
						p = 22
						bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(p)%32))&b)+uint32(_consts[138])))
						aG = bA ^ (bB ^ (bC ^ bD))
						bE = *(*int32)(unsafe.Add(a, uint32(x&l<<(uint(i)%32))+uint32(_consts[136])))
						bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(n)%32))&b)+uint32(_consts[137])))
						bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(o)%32))&b)+uint32(_consts[139])))
						bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(p)%32))&b)+uint32(_consts[138])))
						aH = bE ^ (bF ^ (bG ^ bH))
						aI = aG ^ aH
						bI = *(*int32)(unsafe.Add(a, uint32(A&l<<(uint(i)%32))+uint32(_consts[136])))
						bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(n)%32))&b)+uint32(_consts[137])))
						bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(o)%32))&b)+uint32(_consts[139])))
						bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(p)%32))&b)+uint32(_consts[138])))
						aJ = bI ^ (bJ ^ (bK ^ bL))
						aK = aI ^ aJ
						t = 16711935
						q = 8
						aL = 24
						bM = *(*int32)(unsafe.Add(a, uint32(z&l<<(uint(i)%32))+uint32(_consts[136])))
						bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(n)%32))&b)+uint32(_consts[137])))
						bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(o)%32))&b)+uint32(_consts[139])))
						bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(p)%32))&b)+uint32(_consts[138])))
						aM = bM ^ (bN ^ (bO ^ bP)) ^ aH
						aN = aM ^ aJ
						aO = aI ^ aN
						aP = base.I32_rotr(aK&t, q) | base.I32_rotr(aK, aL)&t ^ aO
						bQ = *(*int32)(unsafe.Add(a, uint32(k)))
						aQ = aM ^ aG
						aR = -16711936
						aS = aQ<<(uint(q)%32)&aR | int32(uint32(aQ)>>(uint(q)%32))&t
						Q = aP ^ bQ ^ aS
						bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(o)%32))&b)+uint32(_consts[136])))
						bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(p)%32))&b)+uint32(_consts[137])))
						bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(n)%32))&b)+uint32(_consts[138])))
						bU = *(*int32)(unsafe.Add(a, uint32(Q&l<<(uint(i)%32))+uint32(_consts[139])))
						aT = bR ^ bS ^ bT ^ bU
						aU = aS ^ aO
						ak = 16
						aV = base.I32_rotl(aN, ak)
						aW = aP ^ aV
						aX = 12
						al = k - aX
						bV = *(*int32)(unsafe.Add(a, uint32(al+q)))
						R = aU ^ (aW ^ bV)
						bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(o)%32))&b)+uint32(_consts[136])))
						bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&b)+uint32(_consts[137])))
						bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(n)%32))&b)+uint32(_consts[138])))
						bZ = *(*int32)(unsafe.Add(a, uint32(R&l<<(uint(i)%32))+uint32(_consts[139])))
						aY = bW ^ bX ^ bY ^ bZ
						aZ = aT ^ aY
						am = 4
						b0 = *(*int32)(unsafe.Add(a, uint32(al+am)))
						S = b0 ^ aV ^ aU
						b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(o)%32))&b)+uint32(_consts[136])))
						b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(p)%32))&b)+uint32(_consts[137])))
						b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(n)%32))&b)+uint32(_consts[138])))
						b4 = *(*int32)(unsafe.Add(a, uint32(S&l<<(uint(i)%32))+uint32(_consts[139])))
						a0 = aY ^ (b1 ^ b2 ^ b3 ^ b4)
						b5 = *(*int32)(unsafe.Add(a, uint32(al)))
						T = aW ^ b5
						b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(o)%32))&b)+uint32(_consts[136])))
						b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(p)%32))&b)+uint32(_consts[137])))
						b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(n)%32))&b)+uint32(_consts[138])))
						b9 = *(*int32)(unsafe.Add(a, uint32(T&l<<(uint(i)%32))+uint32(_consts[139])))
						a1 = b6 ^ b7 ^ b8 ^ b9
						an = a0 ^ a1
						a2 = base.I32_rotl(aZ^an, ak)
						a3 = a0 ^ aT
						a4 = base.I32_rotr(a3&t, q) | base.I32_rotr(a3, aL)&t
						a5 = a2 ^ a4
						ca = *(*int32)(unsafe.Add(a, uint32(k+aX)))
						a6 = a1 ^ aZ
						a7 = a6<<(uint(q)%32)&aR | int32(uint32(a6)>>(uint(q)%32))&t ^ a2
						a8 = a7 ^ an
						B = a5 ^ ca ^ a8
						cb = *(*int32)(unsafe.Add(a, uint32(k+ak)))
						C = cb ^ a4 ^ a7
						cc = *(*int32)(unsafe.Add(a, uint32(k+q)))
						D = cc ^ an ^ a5
						cd = *(*int32)(unsafe.Add(a, uint32(k+am)))
						E = a8 ^ cd
						F = k + 32
						a9 = aF - i
						if uint32(am) < uint32(a9) {
							x = B
							k = F
							y = C
							z = D
							A = E
							aF = a9
							continue
						}
						break
						break
					}
					ce = *(*int32)(unsafe.Add(a, uint32(F-12)))
					d = 8
					cf = *(*int32)(unsafe.Add(a, uint32(F-d)))
					cg = *(*int32)(unsafe.Add(a, uint32(F-4)))
					ch = *(*int32)(unsafe.Add(a, uint32(F)))
					U = 255
					V = 2
					ci = int32(*(*uint8)(unsafe.Add(a, uint32(C&U<<(uint(V)%32))+uint32(_consts[136]))))
					W = 6
					f = 1020
					cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(W)%32))&f)+uint32(_consts[137])))
					X = 65280
					Y = 14
					ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(Y)%32))&f)+uint32(_consts[139])))
					Z = 16711680
					aa = 22
					cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(aa)%32))&f)+uint32(_consts[138])))
					r = 24
					ab = ch ^ (ci | (cj<<(uint(d)%32)&X | (ck<<(uint(d)%32)&Z | cl<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ab)
					cm = int32(*(*uint8)(unsafe.Add(a, uint32(B&U<<(uint(V)%32))+uint32(_consts[136]))))
					cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(W)%32))&f)+uint32(_consts[137])))
					co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(Y)%32))&f)+uint32(_consts[139])))
					cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(aa)%32))&f)+uint32(_consts[138])))
					ac = cg ^ (cm | (cn<<(uint(d)%32)&X | (co<<(uint(d)%32)&Z | cp<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ac)
					cq = int32(*(*uint8)(unsafe.Add(a, uint32(D&U<<(uint(V)%32))+uint32(_consts[136]))))
					cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(W)%32))&f)+uint32(_consts[137])))
					cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(Y)%32))&f)+uint32(_consts[139])))
					ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(aa)%32))&f)+uint32(_consts[138])))
					ad = cf ^ (cq | (cr<<(uint(d)%32)&X | (cs<<(uint(d)%32)&Z | ct<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ad)
					cu = int32(*(*uint8)(unsafe.Add(a, uint32(E&U<<(uint(V)%32))+uint32(_consts[136]))))
					cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(W)%32))&f)+uint32(_consts[137])))
					cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(Y)%32))&f)+uint32(_consts[139])))
					cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(aa)%32))&f)+uint32(_consts[138])))
					ae = ce ^ (cu | (cv<<(uint(d)%32)&X | (cw<<(uint(d)%32)&Z | cx<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ae)
					cy = int32(uint32(ab) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(cy)
					af = 16
					cz = int32(uint32(ab) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(cz)
					cA = int32(uint32(ab) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(cA)
					cB = int32(uint32(ac) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(cB)
					cC = int32(uint32(ac) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(cC)
					cD = int32(uint32(ac) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cD)
					cE = int32(uint32(ad) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cE)
					cF = int32(uint32(ad) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cF)
					cG = int32(uint32(ad) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(cG)
					cH = int32(uint32(ae) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cH)
					cI = int32(uint32(ae) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cI)
					cJ = int32(uint32(ae) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cJ)
				}
			}
			ba = G + ag
			if uint32(ba) <= uint32(l3-ag) {
				G = ba
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = j
	return 1
}
func Fn11659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, i, b, g, d, j, k, h int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f == 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(f)+4))
	b = i
a:
	g = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	if uint32(b) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(c, uint32(g)+280))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, d+l2, d+l1, g)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	h = d + b
	if uint32(h) <= uint32(l3-b) {
		d = h
		goto d
	}
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn11660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8569(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8928(m, l2, l1, l3, d, l0+32, c+12, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8570(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8569(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8931(m, l2, l1, l3, d, l0+32, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8570(m, l0, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11712(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, d, e, f, c, g, h int32
	_ = n
	m.StepsLeft = a - 1
	i = Fn11550(m, 13694584)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		c = 0
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn11550(m, 13694588)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = 1
		goto b
	}
	n = 13694584
	d = *(*int32)(unsafe.Add(b, _consts[163]))
	if uint32(d) <= 255 {
		goto c
	}
d:
	c = 0
b:
	if c != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(b, _consts[162])) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, _consts[163])) = 257
	e = d << 3
	f = 0
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[159]))) = f
	*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[160]))) = uint8(f)
	goto d
e:
	g = 1
	*(*uint8)(unsafe.Add(b, _consts[161])) = uint8(g)
	h = g
	goto f
}
func Fn11718(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, d, n int32
	_ = k
	m.StepsLeft = a - 1
	e = Fn11714(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[164]))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 1 {
		goto d
	}
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i != 0 {
		goto f
	}
b:
	goto e
f:
	c = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	k = Fn6237(m, j, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = c + 8
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if n != 0 {
		c = d
		goto g
	}
	goto b
	goto b
}
func Fn11835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = 0
	if l3 == c {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	if d == 0 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	Fn11740(m, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = 1
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn11843(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e int32
	c = 0
	if l0 == c {
		e = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if d == 0 {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	Fn6271(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	e = 1
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn11849(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6264(m, c, 7637)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8489044)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 124, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	goto d
}
func Fn11930(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	Fn8226(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(k)+20)) = l1
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8401627)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 124, c, c)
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
func Fn11944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, g, e, f, h, i, d int32
	m.StepsLeft = a - 1
	b = Fn6589(m, 13449068, l0, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
	d = 0
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	e = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l0
	if l1 == e {
		d = b
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn6295(m, l1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = f
	if f != 0 {
		d = b
		goto c
	}
	m.StepsLeft = a - 1
	Fn6639(m, b, 13449068)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11974(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, f, g, e, h, j, k, l, n int32
	m.StepsLeft = a - 1
	d = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5014(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	g = c + 16
	e = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l0 + e
	if uint32(h) < uint32(l0+d) {
		goto c
	}
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(g+d))) = uint8(l)
	m.StepsLeft = a - 1
	Fn737(m, l1, c)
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
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(b, uint32(g+e))) = uint8(k)
	e = e + 1
	goto b
}
func Fn12003(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, k, d int32
	_ = i
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-8)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+744))
	if k != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	i = Fn507(m, h, 8718682, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	d = 3
	goto d
}
func Fn12074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, e, f, g, h, i, j, k, d, l, b int32
	c = 0
	if base.B2i32(l3 == -2)|base.B2i32(l2 != 6) != 0 {
		b = c
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8235(m, l1)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 6 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	i = Fn8700(m, l0, l3)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 < i {
		b = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn12019(m)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn18325(m, d, 2, 8613488, d)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = -1
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	g = Fn8235(m, l1)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 912 {
		b = c
		goto b
	}
	goto c
	goto c
}
func Fn12094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12139(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn12088(m, e<<3+56, l1)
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
func Fn12141(m *base.Module, l0 int32) {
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
func Fn12150(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(c, _consts[167])) = a
	return
}
func Fn12158(m *base.Module, l0 int32) {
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
	e = Fn4545(m, a+16, a)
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
func Fn12160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = Fn4571(m, l0, l1, l2)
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
	d = Fn4572(m, l0, l1, l2)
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
func Fn12165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if f != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn12148(m, l0)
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
	i = Fn12166(m, c, l1, l2, l3, l4, l5, l6)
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
func Fn12218(m *base.Module, l0 int32, l1 int32) {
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
func Fn12273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[168]))
	if e == 0 {
		goto c
	}
d:
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[169])) = uint8(f)
	m.StepsLeft = a - 1
	c = Fn1324(m, l0, l1, 7838, l2, l3)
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
	*(*int32)(unsafe.Add(b, _consts[168])) = d
	goto d
f:
	d = l2
	goto g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn12245(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1330(m, c, h, 7839)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12296(m *base.Module, l0 int32) {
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
func Fn12306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = 100
	c = base.I32_div_u_s(l0, b)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0-c*b)+uint32(_consts[170]))))
	e = 4
	f = 3855
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = (d<<(uint(e)%32)|d)&f<<16 | (g<<(uint(e)%32)|g)&f
	return
}
func Fn12310(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12313(m *base.Module, l0 int32, l1 int32) {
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
func Fn12332(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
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
	Fn4391(m, h, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn12379(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn12329(m, g, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[171]))
	m.StepsLeft = a - 1
	c = Fn12332(m, j)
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
	Fn671(m)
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
func Fn12415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn12408(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	d = 8482406
c:
	k = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	l = Fn5488(m, l1, c, d, k)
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
	f = Fn12413(m, l0, 8482406, 5, 8896995, 29)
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
func Fn12416(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12464(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n, o int32
	_ = j
	m.StepsLeft = a - 1
	Fn4395(m, l0)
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
	g = Fn6220(m, c)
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
	j = Fn6194(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4598(m, l0-72)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	m.StepsLeft = a - 1
	Fn4966(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6222(m, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12478(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(b, _consts[172]))
	m.StepsLeft = a - 1
	i = Fn18580(m, c, h)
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
	Fn12437(m, 5, 8705829, 1)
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
	Fn12437(m, 12, 8586404, 1)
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
func Fn12488(m *base.Module, l0 int32) {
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
	Fn12468(m, c)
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
func Fn12494(m *base.Module, l0 int32) int32 {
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
func Fn12495(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12496(m, l0, l, l2)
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
func Fn12503(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn13520(m, c, e, g, h, i, l1, j)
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
func Fn12516(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn12453(m, h, l1)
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
	q = Fn12452(m, f, n, o, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
a:
	m.StepsLeft = a - 1
	Fn12496(m, l0, g, l2)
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
func Fn12520(m *base.Module, l0 int32, l1 int32) {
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
func Fn12526(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = *(*int32)(unsafe.Add(b, _consts[173]))
	m.StepsLeft = a - 1
	r = Fn12417(m, l1, q)
	b = m.M
	a = m.StepsLeft
	if r == k {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	h = Fn18585(m, c)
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
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 8897234, 2)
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
	O = Fn12525(m, l0, l1)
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
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, Q, 8851839, 1)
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
	I = Fn18572(m, c, 8586647, h+n)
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
	H = Fn18572(m, c, 8433357, 9)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto e
	}
	goto b
j:
	m.StepsLeft = a - 1
	G = Fn18572(m, c, 8702145, 7)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		goto n
	}
	goto e
i:
	e = 1
	m.StepsLeft = a - 1
	B = Fn18572(m, c, 8749111, 6)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn18572(m, c, 8420853, 6)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		d = e
		goto a
	}
	j = h + 1
	m.StepsLeft = a - 1
	D = Fn18572(m, c, 8608422, j)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn18572(m, c, 8671036, j)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn18572(m, c, 8594861, j)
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
	w = Fn18572(m, c, 8541024, 3)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		d = l
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn18572(m, c, 8527411, 3)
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
	s = Fn18572(m, c, 8776640, 5)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn18572(m, c, 8655530, 5)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn18572(m, c, 8606624, 5)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn18572(m, c, 8769285, 5)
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
func Fn12531(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12532(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn5327(m, l0, j)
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
	f = Fn5327(m, l0, d)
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
	h = Fn5296(m, l0, 1, 8853619)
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
func Fn12538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, c, d, e, h, i int32
	m.StepsLeft = a - 1
	f = Fn5296(m, l0, 1, 8992977)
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
	h = Fn5296(m, l0, 2, 8952333)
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
func Fn12539(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn2393(m, f, l3+1)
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
func Fn12541(m *base.Module, l0 int32, l1 int32) int32 {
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
			j = int32(*(*uint8)(unsafe.Add(h, uint32(i)+uint32(_consts[50]))))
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
func Fn12546(m *base.Module, l0 int32) int32 {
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
	f = Fn2379(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = Fn2392(m, h, 1)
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
	n = Fn2360(m, l0)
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
	k = Fn2360(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto d
}
func Fn12553(m *base.Module, l0 int32) int32 {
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
	Fn12590(m, l0)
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
	k = Fn2396(m, j, c)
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
	h = Fn2396(m, g, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = 11037104
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l2-1))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[50]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[50]))))
	q = *(*int32)(unsafe.Add(b, _consts[174]))
	r = base.I32_rem_u_s(o*(i*i)+l2, q)
	c = r<<4 + 11037120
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
	v = *(*int32)(unsafe.Add(b, _consts[175]))
	m.StepsLeft = a - 1
	e = Fn12547(m, l0, v, l1, l2)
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
	s = Fn2614(m, j, l1, l2)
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
func Fn12577(m *base.Module, l0 int32) int32 {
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
	Fn12590(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2605(m, c+8, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2605(m, c, d)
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
func Fn12588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	c = Fn2394(m, e, 52)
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
	h = Fn12589(m, c, l1, 0)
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
func Fn12593(m *base.Module, l0 int32, l1 int32) {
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
func Fn12622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f int32
	m.StepsLeft = a - 1
	c = Fn2380(m, l1)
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
func Fn12633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn12638(m, l0, l2)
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
func Fn12667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8178
	return l1
}
func Fn12679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8194
	c = l1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	e = Fn12633(m, l0, l1, 1)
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8193
	m.StepsLeft = a
	return l1 + 1
c:
	m.StepsLeft = a
	return 0
}
func Fn12684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn12633(m, l0, 8903239, 1)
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
	Fn12620(m, g, l1, 18)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8177
	c = l1
d:
	m.StepsLeft = a
	return c
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8196
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
c:
	c = l2
	goto d
}
func Fn12712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b != 33 {
		if b != 47 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 8214
			return l1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8216
		return l1 + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8217
	return l1 + 1
}
func Fn12716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn12633(m, l0, 8903238, 2)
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8214
	c = l1
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	e = Fn12633(m, l0, 8903234, 3)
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8220
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
}
func Fn12728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	f = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[176])))
	if f != 255 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		*(*int32)(unsafe.Add(b, uint32(l0)+100)) = g - h + 1
		c = 8232
	} else {
		c = 8227
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	i = Fn12633(m, l0, 8899711, 1)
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
func Fn12736(m *base.Module, l0 int32) {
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
	Fn12620(m, f, g, 8)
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
	Fn12620(m, k, l, 10)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn12744(m *base.Module, l0 int32) {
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
	if j != 13702812 {
		e = f
		d = g
		goto b
	}
	goto a
	goto a
}
func Fn12787(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn12788(m, l0, l1)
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
	l = Fn2374(m, k)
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
func Fn12794(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn2399(m, d)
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
func Fn12806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h int32
	m.StepsLeft = b - 1
	c = Fn12753(m, l0, l1)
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
		*(*int32)(unsafe.Add(a, uint32(g))) = 8236
		h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8251
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn12823(m *base.Module, l0 int32) int32 {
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
	g = Fn2359(m, 1, 152)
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
	e = Fn2394(m, d, 152)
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
	i = Fn12584(m, b, l0, 8264, 8265, 8266, 1, 2)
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
	Fn12586(m, b)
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
func Fn12825(m *base.Module, l0 int32) int32 {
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
	Fn12586(m, l0)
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
	g = Fn12818(m, c)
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
func Fn12832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g, h, i int32
	m.StepsLeft = a - 1
	b = Fn13544(m)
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
	d = Fn12833(m, f, b, b, l2, l3, 0, l4)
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
	Fn12433(m, l4, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5438(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
}
func Fn12836(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12837(m, l0, c)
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
	Fn12438(m, 11, 1)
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
func Fn12842(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn18585(m, c)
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
	o = Fn6152(m, l1, c, i, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6152(m, l1, 8853619, 1, 0)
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
	j = Fn18585(m, d)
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
	s = Fn6152(m, l1, d, n, 0)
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
func Fn12847(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn2380(m, g)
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
func Fn12875(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn12942(m, l0)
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
	Fn12943(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn12925(m, l0, l1)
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
func Fn12935(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn2396(m, f, c)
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
	j = Fn2396(m, i, d)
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
	n = Fn2396(m, l, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12951(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(b, uint32(c-48))) = 8333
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
func Fn12953(m *base.Module, l0 int32) int32 {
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
	c = Fn2358(m, d, g)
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
func Fn12978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	m.StepsLeft = a - 1
	b = Fn12966(m, l0, l1, l2, l3)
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
func Fn12993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn12957(m, d+12, l3)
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
	q = Fn12957(m, c+12, l3)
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
	l = Fn12967(m, e)
	b = m.M
	a = m.StepsLeft
	f = l
	goto b
c:
	m.StepsLeft = a - 1
	n = Fn12978(m, l0, l1, l2, l3)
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
func Fn12994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn13537(m, c, 0, l2, k+16)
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
	Fn12438(m, 11, 1)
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
func Fn13047(m *base.Module, l0 int32, l1 int32) {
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
func Fn13110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13111(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = 11210920
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, c, v)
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
func Fn13125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn5505(m, c, l2, 8705941)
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
func Fn13133(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn12438(m, 11, 1)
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
func Fn13135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12438(m, 11, 1)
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
	Fn13476(m, d, l1, l0)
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
		k = Fn13469(m, g)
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
func Fn13161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, g, c, l, h, d, n, i, f, o int32
	_, _ = n, o
	m.StepsLeft = a - 1
	e = Fn13470(m, l0)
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
				n = Fn13159(m, d, l1)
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
					o = Fn13159(m, f, l1)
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
func Fn13221(m *base.Module, l0 int32, l1 int32) {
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
	Fn5389(m, i, l1)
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
func Fn13226(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn6224(m, l0, d+15)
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
	o = *(*int32)(unsafe.Add(b, _consts[104]))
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
func Fn13292(m *base.Module, l0 int32) {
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
	Fn6222(m, b)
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
	Fn6222(m, d)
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
func Fn13327(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn13328(m, b+8, l1, l2)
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
	Fn13476(m, d, l0, g)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13339(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn18585(m, f)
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
	h = Fn18814(m, f, 0, 1)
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
func Fn13366(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, e, i, j, k, f int32
	g = *(*int32)(unsafe.Add(b, _consts[15]))
	if g != 0 {
		goto a
	}
	d = 8975351
b:
	e = 0
	i = *(*int32)(unsafe.Add(b, _consts[105]))
	j = *(*int32)(unsafe.Add(b, _consts[177]))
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
	d = 8958737
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn13371(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8799523, c)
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
	Fn12493(m, i, j, 0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13378(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13422(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12438(m, 11, 1)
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
func Fn13460(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn5453(m, 0)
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
	Fn6219(m, c, f, c)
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
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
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
	Fn6223(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13466(m *base.Module, l0 int32) int32 {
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
	c = Fn4988(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	h = *(*int64)(unsafe.Add(b, _consts[179]))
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
func Fn13481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	y = Fn4452(m, l0, l1, l2, l3)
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
	x = Fn18572(m, d+16, l1+16, o)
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
	s = Fn4520(m, l1)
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
func Fn13486(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, f, c, h, i, d, j, k int32
	m.StepsLeft = a - 1
	e = Fn13485(m, l0)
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
	d = Fn13018(m, f, 0)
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
	Fn4682(m, c)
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
	Fn4682(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	goto e
}
func Fn13496(m *base.Module, l0 int32) {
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
	Fn4665(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn13482(m, l0)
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
	Fn4404(m, e)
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
func Fn13499(m *base.Module, l0 int32) int32 {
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
	c = Fn5014(m, (e-int32(uint32(f^-1)>>30)&1)<<4+72)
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
	Fn13513(m, l0, c+8)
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
func Fn13503(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (B-int32(uint32(C^-1)>>30)&1)<<4+120)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 72
	base.MemoryFill(m, e, int32(0), l)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 13705676
	h = e + l
	m.StepsLeft = b - 1
	Fn4391(m, h, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn13509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn6221(m, l2, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6219(m, l2, l3, l2)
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
	Fn13478(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13510(m *base.Module, l0 int32) {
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn13516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, c, e, i, j, f, k, l int32
	_ = g
	m.StepsLeft = a - 1
	g = Fn719(m, l0, l1)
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
	Fn6219(m, c, l2, c)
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
	Fn6221(m, c, f)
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
func Fn13518(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13522(m *base.Module, l0 int32) {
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
	Fn5470(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn13523(m, b)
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
	Fn5498(m, l0, d)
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
func Fn13528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn13526(m, l0, b, l3)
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
	Fn13528(m, l0, d, g, l3)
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
func Fn13550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn1280(m, d+16, h, 1, e, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, l0)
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
func Fn13589(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4540(m)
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
	h = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[180])))
	m.StepsLeft = a - 1
	Fn738(m, l1, h)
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
	Fn671(m)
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
func Fn13598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	_ = f
	if l3 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(uint32(l1) <= uint32(d)) {
		m.StepsLeft = a
		return 1
	}
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 != e {
		goto b
	}
c:
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn18547(m, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	f = Fn18548(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn13602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	if l1 <= 0 {
		if l1 != 0 {
			d = 6
		} else {
			d = 0
		}
		*(*int32)(unsafe.Add(b, uint32(l2))) = d
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 64
		m.StepsLeft = a
		return 0
	}
	if l1 != 0 {
		base.MemoryFill(m, c, int32(0), l1)
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	m.StepsLeft = a
	return c
}
func Fn13603(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	var d, e, f, g int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	d = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = g
	return
}
func Fn13613(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, e, f, g, b, h, i, j int32
	d = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if f == d {
		m.StepsLeft = a
		return 0
	}
	g = f
	b = e + 1
	h = d
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		i = base.I32_extend8_s(g) + h*31
		j = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
		if j != 0 {
			g = j
			b = b + 1
			h = i
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return i
}
func Fn13620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, c, e, f, o, p, g, h, i, d, q, j, k, s, r int32
	l = 0
	if base.B2i32(l0 == l)|base.B2i32(l1 == l) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		goto a
	}
	c = l0 + 4
	e = n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto b
	}
	p = 1
	g = e + p
	h = l1 + p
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
		goto b
	}
	q = 1
	if d == i {
		g = g + q
		h = h + q
		goto d
	}
	j = d
	k = i
b:
	if j-k == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if r != 0 {
		c = c + 8
		e = r
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return s
}
func Fn13691(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	a = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if uint32(a+3) < uint32(g) {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		d = 16711935
		e = base.I32_rotr(c&d, int32(8)) | base.I32_rotr(c, int32(24))&d
		f = a + 4
	} else {
		e = 0
		f = a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = f
	return e
}
func Fn13703(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	var c, b, d, e int32
	var f int64
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	c = 1
	b = c << (uint(int32(uint32(48-base.I32_clz(l0))>>(uint(c)%32))) % 32)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = base.I64_div_u_s(base.I64_extend_i32_u(l0)<<16-1, base.I64_extend_i32_u(b))
		d = 1
		e = int32(uint32(b+base.I32_wrap_i64(f)+d) >> (uint(d) % 32))
		if b != e {
			b = e
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return b
}
func Fn13707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	f := m.M
	var b, d, g, h, c, i, j, e, k int32
	if uint32(l2) < 2 {
		e = l0
		goto a
	}
	b = l0
	d = l1
	g = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if h == 0 {
		e = b
		goto a
	}
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(h)
	c = 1
	i = b + c
	j = g - c
	if uint32(c) < uint32(j) {
		b = i
		d = d + c
		g = j
		goto b
	}
	e = i
a:
	k = 0
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(k)
	m.StepsLeft = a
	return
}
func Fn13738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	*(*int32)(unsafe.Add(a, uint32(l0)+2756)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	return 0
}
func Fn13759(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2333
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1181116008067
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1181116007400
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1717986918900
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 128849018966
	return 0
}
func Fn13807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var e, i, c, f, d, j, g, b int32
	m.StepsLeft = a - 1
	e = Fn13808(m, l0, l1, l2, 1)
	h = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e != 0 {
		b = e
		goto a
	}
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	f = l1
	d = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(h, uint32(d)))
	if j == 0 {
		goto d
	}
	b = -2
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
d:
	g = f - 1
	if g != 0 {
		f = g
		d = d + 4
		goto c
	}
	b = c
	goto a
}
func Fn13876(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, d, g, h, e, i, l, n, o, j, c, p, q, r, s int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(k)+552))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g == 0 {
		goto d
	}
	h = d + 20
	e = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	o = Fn18578(m, n, 8529446)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	j = e + 4
	if uint32(j) < uint32(h+g<<2) {
		e = j
		goto e
	}
	c = 0
a:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	*(*int32)(unsafe.Add(b, uint32(s)+36)) = q
b:
	m.StepsLeft = a
	return 0
c:
	c = 0
	goto a
d:
	c = 0
	goto a
f:
	c = i
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn13886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, u, d, e, o, f, p, q, g, h, i, c, r, j, k int32
	var s, t int32
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+420))
	if l < n {
		goto c
	}
a:
	t = 0
d:
	m.StepsLeft = a
	return t
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+424))
	d = u
	e = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto b
	}
	q = 1
	g = l1 + q
	h = o + q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if c == 0 {
		j = c
		k = i
		goto b
	}
	r = 1
	if c == i {
		g = g + r
		h = h + r
		goto f
	}
	j = c
	k = i
b:
	if j-k == 0 {
		t = e
		goto d
	}
	s = e + 1
	if n != s {
		d = d + 4
		e = s
		goto e
	}
	goto a
	goto a
}
func Fn13919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+760))
	f = *(*int32)(unsafe.Add(b, uint32(d)+1188))
	if f == 0 {
		m.StepsLeft = a
		return 163
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+3080))
	e = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if e == 0 {
		m.StepsLeft = a
		return 7
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+100))
	i = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, l0, i, 8939, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return j
}
func Fn13924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, r, s, l, h, f, g, n, o, i, p, t, u, v int32
	var q, c, w, x, y, z, d int32
	if 0|base.B2i32(l1 == 0) != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[181]))
	if j == 0 {
		goto c
	}
	e = 11261396
	k = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn18578(m, k, l1)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if l != 0 {
		e = e + 8
		k = l
		goto d
	}
c:
	h = 0
f:
	if h != 0 {
		d = h
		goto a
	}
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		d = f
		goto a
	}
	if g == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if n == 0 {
		goto h
	}
	o = g + 20
	i = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	t = *(*int32)(unsafe.Add(b, uint32(p)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	m.StepsLeft = a - 1
	v = Fn18578(m, u, 8435765)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto j
	}
	q = i + 4
	if uint32(q) < uint32(o+n<<2) {
		i = q
		goto i
	}
	c = 0
b:
	if c == 0 {
		d = f
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+32))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	d = y
a:
	m.StepsLeft = a
	return d
e:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	h = s
	goto f
g:
	c = 0
	goto b
h:
	c = 0
	goto b
j:
	c = p
	goto b
k:
	m.StepsLeft = a
	return 0
}
func Fn13934(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, f, d, g, h, e, i, n, o, p, j, c, q, r, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(k)+760))
	f = *(*int32)(unsafe.Add(b, uint32(l)+3076))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g == 0 {
		goto d
	}
	h = d + 20
	e = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	p = Fn18578(m, o, 8529446)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	j = e + 4
	if uint32(j) < uint32(h+g<<2) {
		e = j
		goto e
	}
	c = 0
a:
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	*(*int32)(unsafe.Add(b, uint32(t)+36)) = r
b:
	m.StepsLeft = a
	return 0
c:
	c = 0
	goto a
d:
	c = 0
	goto a
f:
	c = i
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn13980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, q, r, s, j, e, f, g, k, l, n, h, o, i, b int32
	d = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		b = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != l1 {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != l2 {
		b = d
		goto a
	}
	if l2 != 0 {
		goto c
	}
d:
	b = 0
a:
	m.StepsLeft = c
	return b
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = l2 << 2
	e = 0
	if j == e {
		i = e
		goto b
	}
	f = l3
	g = s
	k = j
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == n {
		goto f
	}
	i = l - n
b:
	if i != 0 {
		b = d
		goto a
	}
	goto d
f:
	h = 1
	o = k - h
	if o != 0 {
		f = f + h
		g = g + h
		k = o
		goto e
	}
	i = e
	goto b
}
func Fn13991(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var j, i, k, u, v, b, d, w, l, x, y, z, n, A, o, g int32
	var e, p, q, r, s, t, B, C, c, h int32
	j = 3
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		h = j
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(i)+364))
		if k == 0 {
			h = j
		} else {
			u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+553)))
			if u != 0 {
				h = 160
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				b = *(*int32)(unsafe.Add(a, uint32(v)))
				d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				if d != 255 {
					if d != 30 {
						g = b + 1
						e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						switch d - 28 {
						case 0:
							if base.B2i32(uint32(e) < uint32(g))|base.B2i32(uint32(b+3) <= uint32(e)) == 0 {
								c = 0
							} else {
								p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
								q = 8
								c = base.I32_extend16_s(p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32)))
							}
						case 1:
							if base.B2i32(uint32(e) < uint32(g))|base.B2i32(uint32(b+5) <= uint32(e)) == 0 {
								c = 0
							} else {
								r = *(*int32)(unsafe.Add(a, uint32(b)+1))
								s = 16711935
								c = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
							}
						default:
							if uint32(d) <= 246 {
								c = d - 139
							} else {
								t = base.B2i32(uint32(e) < uint32(g)) | base.B2i32(uint32(b+2) <= uint32(e))
								if uint32(d) <= 250 {
									if t == 0 {
										c = 0
									} else {
										B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
										c = B | d<<8 - 63124
									}
								} else {
									if t == 0 {
										c = 0
									} else {
										C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
										c = 64148 - (C | d<<8)
									}
								}
							}
						}
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						l = 0
						m.StepsLeft = f - 1
						x = Fn13984(m, b, w, l, l)
						a = m.M
						f = m.StepsLeft
						c = x >> 16
					}
				} else {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
					z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
					n = 8
					A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
					o = 16
					c = ((y|(z<<(uint(n)%32)|A<<(uint(o)%32)))<<(uint(n)%32) + 32768) >> (uint(o) % 32)
				}
				*(*int32)(unsafe.Add(a, uint32(i)+360)) = c
				h = 0
			}
		}
	}
	m.StepsLeft = f
	return h
}
func Fn14001(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, d, g, h, e, i, l, n, o, j, c, p, q, r, s int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(k)+320))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g == 0 {
		goto d
	}
	h = d + 20
	e = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	o = Fn18578(m, n, 8529446)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	j = e + 4
	if uint32(j) < uint32(h+g<<2) {
		e = j
		goto e
	}
	c = 0
a:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	*(*int32)(unsafe.Add(b, uint32(s)+36)) = q
b:
	m.StepsLeft = a
	return 0
c:
	c = 0
	goto a
d:
	c = 0
	goto a
f:
	c = i
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn14014(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+96))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+300))
	if uint32(c) < uint32(f) {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	d = g + c*252
	h = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+180)) = e
		*(*int32)(unsafe.Add(b, uint32(d)+208)) = e
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn14025(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f int32
	var d, g, h, i, j int64
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	h = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	return 0
}
func Fn14026(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j int32
	var d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	m.StepsLeft = b - 1
	Fn13604(m, c, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	Fn13604(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(j)
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+184)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn14032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	d = 6
	if base.B2i32(l1 == b)|base.B2i32(l0 == b) != 0 {
		c = d
	} else {
		e = l1 - 1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+408))
		if uint32(f) <= uint32(e) {
			c = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+416))
			h = *(*int32)(unsafe.Add(a, uint32(g+e<<4)+4))
			*(*int32)(unsafe.Add(a, uint32(l2))) = h
			c = 0
		}
	}
	return c
}
func Fn14041(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, f, j, d, e, k int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+504))
	m.StepsLeft = b - 1
	f = Fn13645(m, i, c+12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	if f == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
		if d == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if e == 0 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e)+96))
				if k == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e)+88)) = d
				}
			}
		}
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn14059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, L, n, d, t, u, N, e, O, P, v, w, f, Q int32
	var x, y, o, p, z, q, g, A, R, B, r, S, T int32
	var h, C, D, E, U, F, G, V, s, W, H, i, j, k, X, I int64
	var Y, J, Z, K int64
	_ = Q
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = L + 0
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	t = 32
	u = 6
	N = int32(uint32(d+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(N)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(uint32(e+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P&1 != 0 {
		h = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
		if h == 0 {
			v = 2147483647
			if d < 0 {
				w = -2147483647
			} else {
				w = v
			}
			o = w
			p = v
			z = int32(uint32(e) >> 31)
		} else {
			f = 0
			C = int64(uint64(h) >> 1)
			D = base.I64_extend_i32_s(d)
			Q = base.B2i32(d < f)
			if d < f {
				E = 0 - D
			} else {
				E = D
			}
			U = base.I64_div_u_s(C|E<<16, h)
			x = base.I32_wrap_i64(U)
			if d < f {
				y = f - x
			} else {
				y = x
			}
			F = base.I64_extend_i32_s(e)
			if e < 0 {
				G = 0 - F
			} else {
				G = F
			}
			V = base.I64_div_u_s(C|G<<16, h)
			o = y
			p = base.I32_wrap_i64(V)
			z = int32(uint32(e) >> 31)
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
		if z != 0 {
			q = 0 - p
		} else {
			q = p
		}
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
		s = base.I64_extend_i32_s(q)
		W = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
		H = s * W
		i = 63
		j = 32768
		k = 16
		g = -64
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64))) & g
		X = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
		I = X * s
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64))) + 63) & g
		Y = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
		J = Y * s
		A = 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
		Z = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
		K = Z * base.I64_extend_i32_s(o)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(K+K>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
		R = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R << 6
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l)+80)))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B << (uint(r) % 32)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l)+102)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S << (uint(r) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l)+96)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (B - T) << (uint(r) % 32)
	return 0
}
func Fn14063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, k, c, d, a, e, l, g, h, i, j int32
	_ = l
	f = 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = k + f
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(d) < uint32(c) {
		a = c - d
		e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		l = base.B2i32(uint32(a) < uint32(e))
		if uint32(a) < uint32(e) {
			g = a + 1
		} else {
			g = 0
		}
		if uint32(a) < uint32(e) {
			h = c
		} else {
			h = 0
		}
		i = g
		j = h
	} else {
		i = f
		j = d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	return i
}
func Fn14082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, K, l, d, s, t, L, e, N, O, u, v, f, P, w int32
	var x, n, o, y, p, g, z, Q, R, q, S, A, T int32
	var h, B, C, D, U, E, F, V, r, W, G, i, j, k, X, H int64
	var Y, I, Z, J int64
	_ = P
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = K + l1<<4
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	s = 32
	t = 6
	L = int32(uint32(d+s) >> (uint(t) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(L)
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	N = int32(uint32(e+s) >> (uint(t) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O&1 != 0 {
		h = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
		if h == 0 {
			u = 2147483647
			if d < 0 {
				v = -2147483647
			} else {
				v = u
			}
			n = v
			o = u
			y = int32(uint32(e) >> 31)
		} else {
			f = 0
			B = int64(uint64(h) >> 1)
			C = base.I64_extend_i32_s(d)
			P = base.B2i32(d < f)
			if d < f {
				D = 0 - C
			} else {
				D = C
			}
			U = base.I64_div_u_s(B|D<<16, h)
			w = base.I32_wrap_i64(U)
			if d < f {
				x = f - w
			} else {
				x = w
			}
			E = base.I64_extend_i32_s(e)
			if e < 0 {
				F = 0 - E
			} else {
				F = E
			}
			V = base.I64_div_u_s(B|F<<16, h)
			n = x
			o = base.I32_wrap_i64(V)
			y = int32(uint32(e) >> 31)
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
		if y != 0 {
			p = 0 - o
		} else {
			p = o
		}
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
		r = base.I64_extend_i32_s(p)
		W = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
		G = r * W
		i = 63
		j = 32768
		k = 16
		g = -64
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(G+G>>(uint(i)%64)+j)>>(uint(k)%64))) & g
		X = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
		H = X * r
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64))) + 63) & g
		Y = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
		I = Y * r
		z = 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64))) + z) & g
		Z = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
		J = Z * base.I64_extend_i32_s(n)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64))) + z) & g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
		Q = int32(*(*int16)(unsafe.Add(a, uint32(l))))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q << 6
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+204))
	q = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R << (uint(q) % 32)
	S = int32(*(*int16)(unsafe.Add(a, uint32(c)+236)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S << (uint(q) % 32)
	A = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A - T<<(uint(q)%32)
	return A
}
func Fn14098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, h, e, i, j, k, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	if f == 0 {
		d = b
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if g == 0 {
		d = b
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+88))
	m.StepsLeft = a - 1
	e = Fn13619(m, l1, h)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e == 0 {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(l0)+76))
	k = *(*int32)(unsafe.Add(c, uint32(e)))
	d = j + k<<4
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn14101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, L, n, d, t, u, N, e, O, P, v, w, f, Q int32
	var x, y, o, p, z, q, g, A, R, S, r, T, B, U int32
	var h, C, D, E, V, F, G, W, s, X, H, i, j, k, Y, I int64
	var Z, J, aa, K int64
	_ = Q
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = L + l1<<4
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	t = 32
	u = 6
	N = int32(uint32(d+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(N)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(uint32(e+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P&1 != 0 {
		h = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
		if h == 0 {
			v = 2147483647
			if d < 0 {
				w = -2147483647
			} else {
				w = v
			}
			o = w
			p = v
			z = int32(uint32(e) >> 31)
		} else {
			f = 0
			C = int64(uint64(h) >> 1)
			D = base.I64_extend_i32_s(d)
			Q = base.B2i32(d < f)
			if d < f {
				E = 0 - D
			} else {
				E = D
			}
			V = base.I64_div_u_s(C|E<<16, h)
			x = base.I32_wrap_i64(V)
			if d < f {
				y = f - x
			} else {
				y = x
			}
			F = base.I64_extend_i32_s(e)
			if e < 0 {
				G = 0 - F
			} else {
				G = F
			}
			W = base.I64_div_u_s(C|G<<16, h)
			o = y
			p = base.I32_wrap_i64(W)
			z = int32(uint32(e) >> 31)
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
		if z != 0 {
			q = 0 - p
		} else {
			q = p
		}
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
		s = base.I64_extend_i32_s(q)
		X = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
		H = s * X
		i = 63
		j = 32768
		k = 16
		g = -64
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64))) & g
		Y = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
		I = Y * s
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64))) + 63) & g
		Z = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
		J = Z * s
		A = 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
		aa = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
		K = aa * base.I64_extend_i32_s(o)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(K+K>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
		R = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R << 6
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+36))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S << (uint(r) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T << (uint(r) % 32)
	B = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B - U<<(uint(r)%32)
	return B
}
func Fn14228(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1960)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1444)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+928)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn13604(m, d, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn14249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, h, c, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = c + 1
	if 255 < uint32(d) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c+(g+7)))))
	if f == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return f
b:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return e
}
func Fn14264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, d, i, j, e, k, l, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	c = 8
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	d = l1 - (g<<(uint(c)%32) | h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if uint32(d) < uint32(i|j<<(uint(c)%32)) {
		e = b + d<<1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
		f = k<<8 | l
	} else {
		f = 0
	}
	return f
}
func Fn14311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, j, f, k, l, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if d != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = k
e:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != -1 {
		g = e
		goto e
	}
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return -1
}
func Fn14312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, f, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(i)+28))
	if d != 0 {
		goto b
	}
	e = 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(h)+28))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	o = Fn14313(m, l0, e, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32) int32)(m, c, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn14314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, f, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(i)+32))
	if d != 0 {
		goto b
	}
	e = 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	o = Fn14313(m, l0, e, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn14315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, f, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if d != 0 {
		goto b
	}
	e = 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	o = Fn14313(m, l0, e, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn14352(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+928))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+588))
	g = *(*int32)(unsafe.Add(b, uint32(d)+64))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, c+68)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+60))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, c+40)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13686(m, f, c+80)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13604(m, e, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn14393(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = 21
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 4294967275
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)+56))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, e, d, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return 0
}
func Fn14395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, U, l, r, n, s, d, t, u, o, p, e, f, h, v, w int32
	var c, x, V, y, z, W, A, X, B, Y, C, Z, D, aa, E, ab int32
	var F, ac, G, H, I, g, J, ad, K, ae, L, q int32
	var af, ag, ah, ai, N, O, i, j, k, P, Q, R, S int64
	T = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T != U {
		q = 6
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	o = 0
	if l3 == o {
		q = o
		goto c
	}
	p = l1 + 108
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if h == 0 {
		goto a
	}
	v = h & 3
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 4 <= uint32(h) {
		goto f
	}
	I = w
g:
	g = I
	J = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + e
	K = g + 4
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + f
	L = J + 1
	if L&65535 != v {
		g = g + 8
		J = L
		goto h
	}
a:
	q = o
c:
	m.StepsLeft = b
	return q
d:
	l = l1 + 108
	r = 0
	if base.B2i32(l == r)|base.B2i32(l2 == r) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if s == 0 {
		goto b
	}
	af = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	ag = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ah = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	ai = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	d = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = d + 4
	N = int64(*(*int32)(unsafe.Add(a, uint32(t))))
	O = af * N
	i = 63
	j = 32768
	k = 16
	P = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	Q = ag * P
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(int64(uint64(O+O>>(uint(i)%64)+j)>>(uint(k)%64))) + base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(i)%64)+j)>>(uint(k)%64)))
	R = N * ah
	S = P * ai
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_wrap_i64(int64(uint64(R+R>>(uint(i)%64)+j)>>(uint(k)%64))) + base.I32_wrap_i64(int64(uint64(S+S>>(uint(i)%64)+j)>>(uint(k)%64)))
	u = d + 8
	if uint32(u) < uint32(n+s<<3) {
		d = u
		goto i
	}
b:
	goto e
f:
	c = w
	x = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + e
	y = 4
	z = c + y
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W + f
	A = c + 8
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = X + e
	B = c + 12
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + f
	C = c + 16
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + e
	D = c + 20
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + f
	E = c + 24
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + e
	F = c + 28
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + f
	G = c + 32
	H = x + y
	if H&65535 != h&65532 {
		c = G
		x = H
		goto j
	}
	if v == 0 {
		goto a
	}
	I = G
	goto g
}
func Fn14444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = g
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+65)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if e == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l0+84)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 158
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0+84)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 1
		*(*uint8)(unsafe.Add(b, uint32(l0)+64)) = uint8(i)
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn14447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, c, f, d int32
	b = 0
	if base.B2i32(l0 <= b)|base.B2i32(l1 <= b) == b {
		goto a
	}
	c = 8955372
b:
	m.StepsLeft = a - 1
	Fn14453(m, 4, c, 0)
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
	c = 8955475
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn14448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		Fn14475(m, l0, g, h, i, j, l3)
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
				Fn14475(m, l0, k, l, n, o, l3)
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
func Fn14506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c << (uint(b) % 32)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d << (uint(b) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = (c + e) << (uint(b) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = (d - f) << (uint(b) % 32)
	return
}
func Fn14507(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, p, q, r, b, h, s, c, i, e, t, j, u, k, v, w int32
	var l, x, y, z, f, n, A, B, C, D, g int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if o != 1869968492 {
		g = 18
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	b = l0 + 20
	m.StepsLeft = d - 1
	h = Fn13669(m, p, q, r, b)
	a = m.M
	d = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if h != 0 {
		g = h
		goto b
	}
	c = l1 + 108
	i = 0
	if base.B2i32(c == i)|base.B2i32(b == i) != 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if e != t {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if base.B2i32(c == b)|base.B2i32(j != u) != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	f = j
f:
	if f == 0 {
		goto c
	}
	n = f << 1
	if n == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, A, B, n)
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C&-2 | D&1
a:
	g = 0
b:
	m.StepsLeft = d
	return g
d:
	m.StepsLeft = d
	return 0
e:
	k = e << 3
	if k != 0 {
		goto g
	}
h:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if l != 0 {
		goto i
	}
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	f = z
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, v, w, k)
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, x, y, l)
	goto j
}
func Fn14534(m *base.Module, l0 int32, l1 int32) {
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
func Fn14537(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14538(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14547(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn18597(m, l1)
	c = m.M
	a = m.StepsLeft
	b = g
c:
	if b != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn14552(m, l0, 8395133)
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
func Fn14548(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn18597(m, l1)
	b = m.M
	a = m.StepsLeft
	c = h
d:
	if c != 0 {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn14552(m, l0, 8395133)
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
func Fn14551(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn18597(m, l1)
	b = m.M
	a = m.StepsLeft
	c = i
c:
	if c != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn14554(m, l0, 8395133)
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
func Fn14559(m *base.Module, l0 int32, l1 int32) {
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p&x)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&x)+uint32(_consts[182]))))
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q&z)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&z)+uint32(_consts[182]))))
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d&B)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(X)
	C = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(C)%32))&B)+uint32(_consts[182]))))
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
	Fn14555(m, b)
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
	Fn14555(m, l1)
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[182]))))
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
func Fn14567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = 9444
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+480)) = c
	if l2 != 0 {
		goto d
	}
	d = 9445
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+188)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = 0
	m.StepsLeft = a - 1
	Fn14554(m, l0, 8656046)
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
func Fn14602(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = 9446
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
	Fn14554(m, l0, 8656046)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto f
	}
	m.StepsLeft = a
	return
}
func Fn14649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = l1 + 11343328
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
func Fn14653(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			h = Fn2122(m, g, l1, l2)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+416)) = h
		}
	}
	m.StepsLeft = a
	return
}
func Fn14656(m *base.Module, l0 int32, l1 int32) {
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
	Fn14657(m, l0, b, 65535, -1)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), int32(276))
	m.StepsLeft = a - 1
	Fn14546(m, l0, b)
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
func Fn14662(m *base.Module, l0 int32) int32 {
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
func Fn14669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d float64
	var c int32
	if uint32(l0-1) <= 253 {
		b = float64(255)
		m.StepsLeft = a - 1
		d = Fn18512(m, base.F64_div(base.F64_convert_i32_u(l0), b), base.F64_mul(base.F64_convert_i32_s(l1), float64(1e-05)))
		a = m.StepsLeft
		c = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(d, b), float64(0.5))))
	} else {
		c = l0
	}
	m.StepsLeft = a
	return c & 255
}
func Fn14691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, o, f, g, p, q, r, h, s, t, i, j, k, u, v int32
	var w, l, x, n, y, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn18585(m, l2)
	b = m.M
	a = m.StepsLeft
	o = e + 17
	if uint32(l1) <= uint32(o) {
		c = d
		goto a
	}
	f = l0
	g = 11343408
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
func Fn14701(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[183]))) = c
	d = c
	e = c
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[184])))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g <= d {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f+e)))
	m.StepsLeft = a - 1
	Fn4966(m, h)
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
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[184]))) = 0
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
}
func Fn14702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14705(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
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
func Fn14719(m *base.Module, l0 float64, l1 float64) float64 {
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
			p = Fn18494(m, e, float64(0))
			b = m.M
			a = m.StepsLeft
			c = p
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			m.StepsLeft = a - 1
			A = Fn18495(m, e, g)
			b = m.M
			a = m.StepsLeft
			i = *(*float64)(unsafe.Add(b, uint32(g)+8))
			j = *(*float64)(unsafe.Add(b, uint32(g)))
			switch A&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				r = Fn18496(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(r)
			case 1:
				m.StepsLeft = a - 1
				s = Fn18494(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(s)
			case 2:
				m.StepsLeft = a - 1
				t = Fn18496(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = t
			default:
				m.StepsLeft = a - 1
				q = Fn18494(m, j, i)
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
			u = Fn18494(m, f, float64(0))
			b = m.M
			a = m.StepsLeft
			d = u
		}
	} else {
		if 2146435072 <= uint32(o) {
			d = base.F64_sub(f, f)
		} else {
			m.StepsLeft = a - 1
			C = Fn18495(m, f, h)
			b = m.M
			a = m.StepsLeft
			k = *(*float64)(unsafe.Add(b, uint32(h)+8))
			l = *(*float64)(unsafe.Add(b, uint32(h)))
			switch C&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				w = Fn18496(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(w)
			case 1:
				m.StepsLeft = a - 1
				x = Fn18494(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(x)
			case 2:
				m.StepsLeft = a - 1
				y = Fn18496(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = y
			default:
				m.StepsLeft = a - 1
				v = Fn18494(m, l, k)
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
func Fn14725(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn14735(m *base.Module, l0 float64, l1 float64) float64 {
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
			q = Fn18494(m, e, float64(0))
			b = m.M
			a = m.StepsLeft
			c = q
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			m.StepsLeft = a - 1
			C = Fn18495(m, e, g)
			b = m.M
			a = m.StepsLeft
			i = *(*float64)(unsafe.Add(b, uint32(g)+8))
			j = *(*float64)(unsafe.Add(b, uint32(g)))
			switch C&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				s = Fn18496(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(s)
			case 1:
				m.StepsLeft = a - 1
				t = Fn18494(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(t)
			case 2:
				m.StepsLeft = a - 1
				u = Fn18496(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = u
			default:
				m.StepsLeft = a - 1
				r = Fn18494(m, j, i)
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
			v = Fn18494(m, f, float64(0))
			b = m.M
			a = m.StepsLeft
			d = v
		}
	} else {
		if 2146435072 <= uint32(o) {
			d = base.F64_sub(f, f)
		} else {
			m.StepsLeft = a - 1
			E = Fn18495(m, f, h)
			b = m.M
			a = m.StepsLeft
			k = *(*float64)(unsafe.Add(b, uint32(h)+8))
			l = *(*float64)(unsafe.Add(b, uint32(h)))
			switch E&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				x = Fn18496(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(x)
			case 1:
				m.StepsLeft = a - 1
				y = Fn18494(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(y)
			case 2:
				m.StepsLeft = a - 1
				z = Fn18496(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = z
			default:
				m.StepsLeft = a - 1
				w = Fn18494(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = w
			}
		}
	}
	m.G0 = h + 16
	m.StepsLeft = a - 1
	A = Fn14718(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.07999999821186066)), base.F64_add(base.F64_mul(d, float64(0.5)), float64(0.41999998688697815))), A)
}
func Fn14738(m *base.Module, l0 float64, l1 float64) float64 {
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
				j = Fn18494(m, d, float64(0))
				b = m.M
				a = m.StepsLeft
				c = j
			}
		} else {
			if 2146435072 <= uint32(h) {
				c = base.F64_sub(d, d)
			} else {
				m.StepsLeft = a - 1
				q = Fn18495(m, d, e)
				b = m.M
				a = m.StepsLeft
				f = *(*float64)(unsafe.Add(b, uint32(e)+8))
				g = *(*float64)(unsafe.Add(b, uint32(e)))
				switch q&3 - 1 {
				case 0:
					m.StepsLeft = a - 1
					l = Fn18496(m, g, f, 1)
					b = m.M
					a = m.StepsLeft
					c = base.F64_neg(l)
				case 1:
					m.StepsLeft = a - 1
					n = Fn18494(m, g, f)
					b = m.M
					a = m.StepsLeft
					c = base.F64_neg(n)
				case 2:
					m.StepsLeft = a - 1
					o = Fn18496(m, g, f, 1)
					b = m.M
					a = m.StepsLeft
					c = o
				default:
					m.StepsLeft = a - 1
					k = Fn18494(m, g, f)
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
func Fn14740(m *base.Module, l0 int32) {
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
	Fn4966(m, h)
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
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, l0)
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
func Fn14741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, j, k, l, n, o, p, f, q, g, r, h, s, i, b int32
	var c int32
	if l4 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185])))
	if l2 < l {
		b = l3
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186])))
	if n < l2 {
		b = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[187])))
	if l1 < o {
		b = l3
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[188])))
	if p < l1 {
		b = l3
		goto a
	}
	if l3 == -1 {
		goto e
	}
	f = l3
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184])))
	g = 2
	r = *(*int32)(unsafe.Add(a, uint32(q+l2<<(uint(g)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(r+l1<<(uint(g)%32))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189])))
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
func Fn14742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, j, k, l, n, o, p, q, r, g, s, h, d, t, u int32
	var v, w, b, i, c int32
	if l4 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185])))
	if l2 < l {
		b = l3
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186])))
	if n < l2 {
		b = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[187])))
	if l1 < o {
		b = l3
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[188])))
	if p < l1 {
		b = l3
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q+l2<<2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r+l1))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189])))
	if g == s {
		goto e
	}
	d = l0 + g<<2
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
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
func Fn14772(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn14782(m, l1)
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
func Fn14777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var d, f, g, b, h, i, c int32
	d = 1
	m.StepsLeft = a - 1
	f = Fn14447(m, l0, l1)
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
func Fn14784(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn4479(m, c+12, 0, l1, l2)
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
	Fn4966(m, k)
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
func Fn14798(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = h
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[191])))
	if 0 < c {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[192])))
	m.StepsLeft = a - 1
	Fn14532(m, c&255, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[191])))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[192])))
	m.StepsLeft = a - 1
	h = Fn14541(m, l0+30104, f, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[191]))) = 0
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn14799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn18408(m, v, z, j+8)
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
			*(*int64)(unsafe.Add(b, _consts[193])) = base.I64_extend_i32_u(D - 1)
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
							H = Fn18522(m)
							b = m.M
							a = m.StepsLeft
							I = base.I32_rem_s(H, k)
							m.StepsLeft = a - 1
							J = Fn18522(m)
							b = m.M
							a = m.StepsLeft
							K = base.I32_rem_s(J, k)
							l = f + d + K
							L = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[185])))
							if l < L {
							} else {
								N = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[186])))
								if N < l {
								} else {
									n = g + d + I
									O = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[187])))
									if n < O {
									} else {
										P = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[188])))
										if P < n {
										} else {
											m.StepsLeft = a - 1
											Q = Fn14471(m, l0, g, f)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											R = Fn14471(m, l0, n, l)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											Fn14469(m, l0, n, l, Q)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											Fn14469(m, l0, g, f, R)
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
							U = Fn18522(m)
							b = m.M
							a = m.StepsLeft
							V = base.I32_rem_s(U, k)
							m.StepsLeft = a - 1
							W = Fn18522(m)
							b = m.M
							a = m.StepsLeft
							X = base.I32_rem_s(W, k)
							o = h + d + X
							Y = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[185])))
							if o < Y {
							} else {
								Z = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[186])))
								if Z < o {
								} else {
									p = i + d + V
									aa = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[187])))
									if p < aa {
									} else {
										ab = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[188])))
										if ab < p {
										} else {
											w = 0
											m.StepsLeft = a - 1
											x = Fn14471(m, l0, i, h)
											b = m.M
											a = m.StepsLeft
											m.StepsLeft = a - 1
											ac = Fn14471(m, l0, p, o)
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
													Fn14469(m, l0, p, o, x)
													b = m.M
													a = m.StepsLeft
													m.StepsLeft = a - 1
													Fn14469(m, l0, i, h, ac)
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
func Fn14802(m *base.Module, l0 float32) int32 {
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
func Fn14810(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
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
	Fn4391(m, h, l0)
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 13707992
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
func Fn14952(m *base.Module, l0 int32, l1 int32) {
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
					O = int32(*(*uint8)(unsafe.Add(b, uint32(p&255)+uint32(_consts[194]))))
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
			T = int32(*(*uint8)(unsafe.Add(b, uint32(S^A&255)+uint32(_consts[194]))))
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
					W = int32(*(*uint8)(unsafe.Add(b, uint32(t&255)+uint32(_consts[194]))))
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
			ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa^J&255)+uint32(_consts[194]))))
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
func Fn14954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return
}
func Fn14958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	return
}
func Fn14968(m *base.Module, l0 int32, l1 int32) {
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
	Fn18726(m, b, l1, 64)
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
func Fn14969(m *base.Module, l0 int32, l1 int32) {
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
	Fn18726(m, b, l1, 64)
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
func Fn14983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		e = Fn15126(m, l0, l2, 8830865)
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
func Fn14994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 81985529216486895
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn15009(m *base.Module, l0 int32, l1 int32) {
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
func Fn15034(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			h = *(*int32)(unsafe.Add(b, uint32((g^int32(uint32(e)>>24))<<2)+uint32(_consts[195])))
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
func Fn15035(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			h = *(*int32)(unsafe.Add(b, uint32((e^g)&255<<2)+uint32(_consts[196])))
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
func Fn15036(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			h = *(*int32)(unsafe.Add(b, uint32((e^g)&255<<2)+uint32(_consts[197])))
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
func Fn15037(m *base.Module, l0 int32, l1 int32) {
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
func Fn15038(m *base.Module, l0 int32, l1 int32) {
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
func Fn15050(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn15094(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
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
func Fn15131(m *base.Module, l0 int32) int32 {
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
	j = Fn5022(m, 1, d)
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
	e = Fn5022(m, 1, c+d)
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
func Fn15156(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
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
	Fn4391(m, h, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 13708144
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
func Fn15216(m *base.Module, l0 int32) int32 {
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
func Fn15285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15317(m *base.Module, l0 int32) int32 {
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
func Fn15326(m *base.Module, l0 int32) int32 {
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
func Fn15332(m *base.Module, l0 int32) int32 {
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
	r = Fn15319(m, l0)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 9947
	m.StepsLeft = c - 1
	p = Fn15331(m, d, l0)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 9948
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))))
	d = o | 12288
	goto a
f:
	d = 12288
	goto a
j:
	d = a
	goto a
g:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a-65376)+uint32(_consts[198]))))
	d = k | 12288
	goto a
h:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a-65376)+uint32(_consts[199]))))
	d = l | 12288
	goto a
i:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))))
	d = n | 12288
	goto a
b:
	m.StepsLeft = c
	return 0
}
func Fn15342(m *base.Module, l0 int32) int32 {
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
func Fn15344(m *base.Module, l0 int32) int32 {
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
func Fn15366(m *base.Module, l0 int32) int32 {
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
func Fn15452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, d, g, e int32
	c = l0&16777215<<2 + 12144324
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
func Fn15453(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = int32(*(*uint16)(unsafe.Add(b, _consts[202])))
	o = int32(*(*uint16)(unsafe.Add(b, _consts[203])))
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
	p = *(*int32)(unsafe.Add(b, uint32(k<<2|4)+uint32(_consts[204])))
	if uint32(p) < uint32(d) {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[204])))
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
	r = int32(*(*uint16)(unsafe.Add(b, _consts[205])))
	s = int32(*(*uint16)(unsafe.Add(b, _consts[202])))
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
	t = *(*int32)(unsafe.Add(b, uint32(l<<2|4)+uint32(_consts[204])))
	if uint32(t) < uint32(d) {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[204])))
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
func Fn15476(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15499(m *base.Module, l0 int32) {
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
	Fn4509(m, 8523120, 0)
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
	Fn680(m, 3, 8909336, 0)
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
	Fn18325(m, b, 2, 8523571, b)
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
func Fn15521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k int32
	if l4 == 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[206])))
	m.StepsLeft = a - 1
	c = Fn15522(m, l0, l1, l3, l4, g, 1)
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
	Fn18325(m, d, 2, 8630065, d)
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
	j = Fn15520(m, l0, l1, l2, e)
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
func Fn15579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, k, f int32
	g = *(*int32)(unsafe.Add(b, _consts[207]))
	if l2 != 0 {
		goto a
	}
	c = g
b:
	h = *(*int32)(unsafe.Add(b, _consts[208]))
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
	j = Fn15522(m, l0, l1, c, d, e, e)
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
	if i == 12099968 {
		f = 0
		goto h
	}
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn15584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	c = Fn4802(m, d+16, f, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4572(m, l3, c, l4)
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
	Fn4966(m, c)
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
func Fn15585(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8389736, c)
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
	l = Fn15586(m, 0, j, k, d)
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
func Fn15596(m *base.Module, l0 int32, l1 int32) {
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
	Fn15598(m, e, 0, l1)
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
	Fn4505(m, 0, 8754152, c)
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
func Fn15599(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8389736, b)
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
	Fn15596(m, l0+16, h)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15600(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8389736, b)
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
	Fn15601(m, 0, h, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15611(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn710(m, f, 8605104, a)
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
func Fn15631(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, j, o, p, k, l, d, q, h, e, r, s, i, f, t int32
	var u, g, v, w int32
	_ = v
	m.StepsLeft = a - 1
	c = Fn15588(m, l0)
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
	p = *(*int32)(unsafe.Add(b, _consts[85]))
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
	Fn15602(m, c, l0)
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
	v = Fn15603(m, l0, c)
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
func Fn15635(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn15588(m, p)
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
	B = *(*int32)(unsafe.Add(a, _consts[85]))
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
	Fn15602(m, c, p)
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
func Fn15655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	m.StepsLeft = a - 1
	c = Fn4995(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn99(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = g + 1
		*(*uint8)(unsafe.Add(b, uint32(c)+72)) = uint8(base.B2i32(l2 != 0))
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 12205664
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn15658(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn15588(m, p)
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
	B = *(*int32)(unsafe.Add(a, _consts[85]))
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
	Fn15602(m, c, p)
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
func Fn15684(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn15685(m, c)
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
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
func Fn15689(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, e, 8739926, e)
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
func Fn15698(m *base.Module, l0 int32, l1 int32) {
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
	Fn15699(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn15700(m, e, 1)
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15705(m *base.Module, l0 int32, l1 int32) {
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
	Fn15706(m, e, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn15700(m, e, 1)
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15706(m *base.Module, l0 int32, l1 int32) {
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
	Fn4505(m, e, 8704412, e)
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
	Fn15701(m, l0)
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
func Fn15707(m *base.Module, l0 int32, l1 int32) {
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
	Fn15699(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15708(m, c, f)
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
	Fn671(m)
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
	Fn4505(m, e, 8739926, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15709(m *base.Module, l0 int32, l1 int32) {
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
	Fn15706(m, f, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15708(m, c, f)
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
	Fn671(m)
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
	Fn4505(m, e, 8739926, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15730(m *base.Module, l0 int32, l1 int32) {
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
	Fn15699(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c-40)))
	m.StepsLeft = a - 1
	Fn15731(m, e, k)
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15737(m *base.Module, l0 int32, l1 int32) {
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
	Fn15699(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c-16)))
	m.StepsLeft = a - 1
	Fn4601(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15738(m, e)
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15739(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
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
func Fn15755(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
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
func Fn15758(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15767(m *base.Module, l0 int32) {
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
	l = Fn15766(m, l0)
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
	o = Fn15700(m, l0, 0)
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
func Fn15776(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	n = Fn4586(m, l, c)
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
func Fn15789(m *base.Module, l0 int32) int32 {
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
	e = Fn5014(m, (B-int32(uint32(C^-1)>>30)&1)<<4+168)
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
	Fn4391(m, h, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn15795(m *base.Module, l0 int32, l1 int32) {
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
func Fn15802(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn3174(m, e, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15803(m, c-4168)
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
	Fn671(m)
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
	Fn4505(m, f, 8720000, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15804(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8720000, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn15805(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8720000, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn15809(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8720000, d)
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
func Fn15825(m *base.Module, l0 int32, l1 int32) {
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
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8720000, f)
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
func Fn15826(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8805808, b)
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
	Fn15827(m, h-4168, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, f, n, c, d, h, o, i, p, q, r, e, g, j, s int32
	var t, u int32
	m.StepsLeft = a - 1
	k = Fn15875(m, l0, l1)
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
	Fn15867(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn15875(m, l0, l1)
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
func Fn15884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn3137(m, l0, l2)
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
	Fn18325(m, c, 8192, 8921118, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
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
func Fn15895(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn3179(m, c)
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
	Fn671(m)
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
	Fn4505(m, d, 8720000, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn15949(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8596240, a)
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
func Fn15975(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8389736, c)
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
	Fn15976(m, i, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15985(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn15986(m, h, c+12)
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
	Fn671(m)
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
func Fn15990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16022(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn5028(m, l1, 16, 0)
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
func Fn16038(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8389736, b)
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
	Fn16039(m, h-16, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4995(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn99(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 12220592
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8703483, e)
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
func Fn16042(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, f, h, d, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[209]))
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
	Fn3240(m, f, l0, c, d, 1, l1, d, d)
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
	Fn16039(m, l0-16, l1)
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
func Fn16053(m *base.Module, l0 int32) int32 {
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
	e = Fn16035(m, i-d, b)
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
		f = 13689280
	}
	m.StepsLeft = a
	return f
}
func Fn16060(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 8902135
c:
	h = *(*int32)(unsafe.Add(b, _consts[210]))
	m.StepsLeft = a - 1
	i = Fn507(m, h, e, 0)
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
	e = 8902042
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn16062(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn16060(m, e, 1)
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
	l = Fn16063(m, k, l1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[210]))
	m.StepsLeft = a - 1
	p = Fn507(m, o, 8548042, 0)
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
	Fn671(m)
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
func Fn16085(m *base.Module, l0 int32, l1 int32) {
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
	Fn16070(m, l1, h, i)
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
	Fn671(m)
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
func Fn16104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn4990(m)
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
	e = Fn5022(m, 64, l3)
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
func Fn16111(m *base.Module, l0 int32) int32 {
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
	i = Fn16060(m, g, d)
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
	Fn16070(m, e, n, o)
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
func Fn16114(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4571(m, l0, l1, c)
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
func Fn16132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = *(*int32)(unsafe.Add(b, _consts[211]))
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
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(b, _consts[211])) = 0
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn16135(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn16175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, f, g, h, e, i, j, n, k, o, p, q int32
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l != 11 {
		goto a
	}
	c = l1 + 16
	d = 8626853
	f = 11
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g == h {
		goto d
	}
	j = g - h
e:
	if j != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if n == 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn4505(m, k, 8399265, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a - 1
	p = Fn4443(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a
	return p
d:
	e = 1
	i = f - e
	if i != 0 {
		c = c + e
		d = d + e
		f = i
		goto c
	}
	j = 0
	goto e
b:
	m.StepsLeft = a
	return 0
}
func Fn16257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c + l2
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(e) <= uint32(d) {
		m.StepsLeft = a - 1
		Fn16248(m, l0, l1, l2)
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
	if l2 == 0 {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
		if l2 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			base.MemoryCopy(m, g+c, l1, l2)
		}
	}
	m.StepsLeft = a
	return
}
func Fn16279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 1000000
	e = base.I32_div_s(l1, d)
	*(*int64)(unsafe.Add(c, uint32(b))) = base.I64_extend_i32_s(e)
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = (l1 - e*d) * 1000
	m.StepsLeft = a - 1
	f = Fn18399(m, b)
	c = m.M
	a = m.StepsLeft
	if f != 0 {
		*(*int32)(unsafe.Add(c, _consts[17])) = f
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return l1
}
func Fn16300(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j, k, l int32
	_ = f
	c = int32(*(*int16)(unsafe.Add(b, uint32(l0)+16)))
	if c < 0 {
		goto b
	}
	d = c
c:
	if d&4096 != 0 {
		goto d
	}
a:
	l = 1
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(l)
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn16557(m, l0, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
		d = h
		goto c
	}
e:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn16356(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	f = 514
	if e&f != f {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	if g != 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return d
b:
	if e&1 != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn16251(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn16371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, g, d, h, i, j, k, b, e int32
	var f int64
	c = 0
	if l1 == c {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn18585(m, l1)
	a = m.StepsLeft
	d = g + 1
	f = base.I64_extend_i32_u(d)
	if l0 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn16244(m, f)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	b = j
d:
	if b == 0 {
		e = c
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	e = b
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	h = Fn16258(m, l0, f)
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
c:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, b, l1, d)
	goto f
}
func Fn16417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, d, j, k, e, c int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if f == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 1 {
		c = 4
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn16421(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if d != 0 {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if k != 0 {
		goto d
	}
	e = 29
e:
	c = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	g = Fn16419(m, l0, l1, l2, l3, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return g
	}
c:
	m.StepsLeft = a
	return 0
d:
	e = 4
	goto e
}
func Fn16456(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, i, g, h int32
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+10)))
	if d&512 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		e = Fn18585(m, c)
		b = m.M
		a = m.StepsLeft
		if d&4 != 0 {
			f = c + e + 1
			m.StepsLeft = a - 1
			i = Fn18585(m, f)
			b = m.M
			a = m.StepsLeft
			g = i + f
		} else {
			g = c + e
		}
		h = g + 1
	} else {
		h = 0
	}
	m.StepsLeft = a
	return h
}
func Fn16500(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if g < l1+base.I64_extend_i32_s(l2) {
		c = 0
	} else {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
		if d&2 != 0 {
			c = 0
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)+32))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 1
			f = *(*int32)(unsafe.Add(a, uint32(b)+24))
			c = f + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return 0
}
func Fn16505(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, j, g, k, l, h, i int32
	d = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)+456))
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+464))
	if 0 <= f {
		goto b
	}
	i = d
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+460))
	m.StepsLeft = a - 1
	g = m.T0[e].(func(*base.Module, int32, int32) int32)(m, j, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
	h = -1
f:
	*(*int32)(unsafe.Add(b, uint32(c)+464)) = h
	i = g
	goto c
d:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+464))
	h = l + 1
	goto f
}
func Fn16506(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if e == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if i == 5 {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(j)
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(k)
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, 1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
	m.StepsLeft = b
	return
}
func Fn16514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, h, f, i, g int32
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+32))
	if 1 < uint32(d&255-5) {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+20))
	if uint32(h) <= uint32(l1) {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn16317(m, b, l1, l2, 1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = f
a:
	g = *(*int32)(unsafe.Add(c, uint32(b)+48))
	if g != 0 {
		b = g
		goto b
	}
	m.StepsLeft = a
	return
c:
	e = d
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn16527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, d, i, c, j, k int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h = base.I32_rem_u_s(e-b, g-4)
	d = b + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if i < d {
		c = b
	} else {
		c = d
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = j + c - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(k)
	return
}
func Fn16531(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if e&32 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16289(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	g = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = g - 1
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
}
func Fn16637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f&2 != 0 {
		goto b
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(base.B2i32(l1 == 2))
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(l1 != c))
	d = c
c:
	return d
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g != base.B2i32(l1 != 0) {
		d = 8
		goto c
	}
	goto a
	goto a
}
func Fn16681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var d, g, h, c, e, f, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		if h != 0 {
		} else {
			c = l1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				e = *(*int32)(unsafe.Add(a, uint32(c)+48))
				if e != 0 {
					c = e
					continue
				}
				break
				break
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)+56))
			if f == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)+8))
				*(*int32)(unsafe.Add(a, uint32(d)+296)) = i
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn16734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int64
	var g, h int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	c = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	d = base.I64_extend_i32_u(l2)
	if uint64(e) <= uint64(c+d) {
		m.StepsLeft = a - 1
		Fn16704(m, l0, l1, l2)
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
	if l2 != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		base.MemoryCopy(m, h+base.I32_wrap_i64(c), l1, l2)
	} else {
	}
	f = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = f + d
	m.StepsLeft = a
	return
}
func Fn16770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	m.StepsLeft = a - 1
	b = Fn16258(m, l0, 72)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(c, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 17179869185
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
c:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
b:
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16239(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return b
}
func Fn16787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j int32
	_ = e
	if l3 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if d != 122 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn16850(m, l0, 10780, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if l1 == 45 {
		goto c
	}
	c = 52
d:
	m.StepsLeft = a - 1
	g = Fn16786(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a - 1
	i = Fn16748(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return i
	}
b:
	m.StepsLeft = a
	return 0
c:
	c = 51
	goto d
}
func Fn16835(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, b int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if d&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if f != 0 {
		goto a
	}
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if g <= 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if h != 0 {
		b = c
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn16848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if e&1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		c = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		}
	}
	return 0
}
func Fn16860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, h, i, e int32
	_ = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l1 == d {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + 1
	m.StepsLeft = b - 1
	g = Fn16679(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i - e
	m.StepsLeft = b
	return e
}
func Fn16877(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = l1 ^ -1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)+64))
	f = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if e+f < 0 {
		m.StepsLeft = a - 1
		Fn16954(m, c, l0, d)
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
	h = *(*int32)(unsafe.Add(b, uint32(c)+72))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	*(*int32)(unsafe.Add(b, uint32(h+d<<2))) = i
	m.StepsLeft = a
	return
}
func Fn16924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 168 {
		goto a
	}
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if b < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(e+b<<2)))
	if f < 0 {
		goto a
	}
	c = 1
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	h = c | g
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(h)
a:
	return 0
b:
	c = 2
	goto c
}
func Fn16925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, i, e int32
	c = l2
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+83)))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn16414(m, d, c, l1)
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
	h = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	e = h + i*20
	*(*int32)(unsafe.Add(b, uint32(e-4))) = l1
	*(*uint8)(unsafe.Add(b, uint32(e-19))) = uint8(c)
	m.StepsLeft = a
	return
}
func Fn16969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn16825(m, l0, 8931529, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l2 == 0 {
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
	Fn16825(m, l0, 8931676, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+27)))
	if d&4 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 10754
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 10788
	m.StepsLeft = a - 1
	g = Fn16679(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 10787
	m.StepsLeft = a - 1
	e = Fn16679(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn17138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i int32
	var j, d int64
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+17)))
	if f&8 != 0 {
		j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+19)))
		d = j
	} else {
		d = 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if g&144 != 0 {
		m.StepsLeft = a - 1
		Fn16298(m, c, d)
		b = m.M
		a = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	i = 4
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(i)
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a
	return
}
func Fn17178(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= e {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = h
c:
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if i <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16370(m, l0, c, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	f = Fn16379(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		c = f
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn17209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, i, c int32
	var j, e, k int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = i
c:
	if c == 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = j + 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = e
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	g = Fn16379(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
	m.StepsLeft = b
	return
}
func Fn17219(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, e, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
d:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16368(m, l0, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn16351(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn16379(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
}
func Fn17220(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, e, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
c:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16368(m, l0, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn16379(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn17221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, j, e, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
c:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = j - 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn16351(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn16379(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn17224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, j, k, e, l, n int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
d:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	e = Fn16359(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16364(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn16379(m, l0, 16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
}
func Fn17271(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, g, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn18597(m, l0+8)
	c = m.M
	a = m.StepsLeft
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn16233(m, 7, 8395147, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 0
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	*(*int64)(unsafe.Add(c, uint32(d))) = base.I64_extend_i32_s(l0)
	e = d + 8
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn17276(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = 0
	base.MemoryFill(m, int32(13710528), b, int32(100))
	*(*int32)(unsafe.Add(a, _consts[212])) = 1
	*(*int32)(unsafe.Add(a, _consts[213])) = 10
	c = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[215])) = base.B2i32(c == b)
	e = *(*int32)(unsafe.Add(a, _consts[216]))
	if c != 0 {
		d = b
	} else {
		d = e
	}
	*(*int32)(unsafe.Add(a, _consts[217])) = d
	return 0
}
func Fn17332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_, _ = f, j
	m.StepsLeft = a - 1
	c = Fn4536(m, 13596072, 8554804, 3)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	d = *(*int32)(unsafe.Add(b, _consts[218]))
	e = *(*int32)(unsafe.Add(b, _consts[219]))
	m.StepsLeft = a - 1
	f = Fn4596(m, 13710200, d, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[218]))
	i = *(*int32)(unsafe.Add(b, _consts[219]))
	m.StepsLeft = a - 1
	j = Fn4596(m, 13710156, h, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn17356(m *base.Module, l0 int32) int32 {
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
	i = Fn4594(m, 13710932, h)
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
	*(*int64)(unsafe.Add(b, _consts[220])) = 0
	e = 0
	*(*int32)(unsafe.Add(b, _consts[221])) = e
	c = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn17424(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4596(m, 13710888, c, 4)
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
	Fn671(m)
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
func Fn17440(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	j = *(*int32)(unsafe.Add(b, _consts[222]))
	e = 0
	m.StepsLeft = a - 1
	k = Fn528(m, j, e, 8455263, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn17598(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	h = *(*int32)(unsafe.Add(b, _consts[223]))
	m.StepsLeft = a - 1
	i = Fn507(m, h, 8521327, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn17607(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var q, r, j, b, s, k, l, n, d, e, f, g, t, u, o, p int32
	var h, i int32
	q = *(*int32)(unsafe.Add(a, _consts[224]))
	if l0 != q {
		i = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[69]))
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[7]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[7]))))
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
func Fn17609(m *base.Module, l0 int32) {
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
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn4457(m, l0)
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
func Fn17903(m *base.Module, l0 int32, l1 int32) int32 {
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
		w = Fn17921(m, l1)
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
				F = int32(*(*uint8)(unsafe.Add(a, _consts[225])))
				*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(F)
				G = *(*int32)(unsafe.Add(a, _consts[226]))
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
		J = Fn18774(m, f, d, q)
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
func Fn17931(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[227])))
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
	s = Fn18479(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn18479(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto c
	}
	f = c
	g = d
a:
	m.StepsLeft = a - 1
	u = Fn18479(m, g)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	w = Fn18479(m, v)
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
func Fn17945(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	d = int32(*(*uint8)(unsafe.Add(b, _consts[228])))
	if d != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[229]))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if f != 7 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[230]))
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
	Fn18325(m, c, 2, 8571923, c)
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
func Fn17952(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	e = *(*int32)(unsafe.Add(b, _consts[231]))
	if e == 2 {
		goto a
	}
	c = 1
	g = int32(*(*uint8)(unsafe.Add(b, _consts[232])))
	if g != c {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437648)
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
	Fn17936(m, 2, 8638639)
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
func Fn17975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int32
	m.StepsLeft = a - 1
	Fn317(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[233])) = 0
	e = *(*int32)(unsafe.Add(b, _consts[234]))
	if e == 11557 {
		*(*int32)(unsafe.Add(b, _consts[234])) = 0
	} else {
	}
	c = 0
	*(*int32)(unsafe.Add(b, _consts[235])) = c
	base.MemoryFill(m, int32(13592408), c, int32(120))
	m.StepsLeft = a
	return c
}
func Fn17989(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn18014(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn5014(m, (B-int32(uint32(C^-1)>>30)&1)<<4+120)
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
	Fn4391(m, l, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn18064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn18074(m, l0, b, l2, e, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if f == 13689296 {
		g = 13689280
	} else {
		g = f
	}
	m.StepsLeft = a
	return g
}
func Fn18067(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	m.StepsLeft = a - 1
	Fn4395(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18050(m, l0-72)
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
	Fn4600(m, c)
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
func Fn18075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn5061(m, u, o)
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
func Fn18096(m *base.Module, l0 int32) int32 {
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
	Fn4505(m, g, 8565477, g)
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
func Fn18097(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn18095(m, l0+16)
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
	Fn671(m)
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
	j = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[236])))
	e = j
	goto f
}
func Fn18099(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn18096(m, l0+16)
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
	Fn671(m)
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
func Fn18180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, g, h, d int32
	m.StepsLeft = a - 1
	b = Fn4463(m, l0, l1, l2)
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
		d = 13712336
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
	return 13712244
}
func Fn18187(m *base.Module, l0 int32) {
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
	Fn5301(m, c)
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
	Fn5814(m, d)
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
	Fn5704(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto g
}
func Fn18203(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn5790(m, c)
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
	Fn671(m)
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
	Fn4505(m, d, 8631420, d)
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
func Fn18229(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[104]))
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
	g = *(*int32)(unsafe.Add(b, _consts[104]))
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
	i = *(*int32)(unsafe.Add(b, _consts[104]))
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
func Fn18230(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn18231(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn5530(m, a, a, a, e, a, 25, l1, 3, a, a, a, a, a, 8515931, c)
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
func Fn18247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, g, e, h, f, i, b int32
	c = -1
	m.StepsLeft = a - 1
	d = Fn18244(m, l0)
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
	e = Fn18246(m, l0, l1)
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
	f = Fn18238(m, l0)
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
func Fn18311(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e, i, j, k int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn4987(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	d = Fn5313(m, 11835, 11836, c, 0)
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
	e = Fn18226(m, d)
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
	Fn4966(m, c)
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
	j = Fn5303(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18312(m *base.Module, l0 int32) int32 {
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
	Fn4966(m, l0)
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
	Fn4966(m, c)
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
func Fn18319(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, c, f, g, d int32
	b = 12298416
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 12298528 <= uint32(b) {
		d = 0
		goto c
	}
	c = *(*int32)(unsafe.Add(e, uint32(b)))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn748(m, c)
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
func Fn18351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Y = Fn18580(m, f, 8992899)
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
func Fn18354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, f, o, p, q, Q, r, s, t, u, v, g, w, x, y int32
	var z, R, A, h, B, S, i, d, j, C, D, E, T, F, G, H int32
	var I, J, k, K, L, N, O, U, P, l, n, V int32
	if l5 == 1 {
		goto c
	}
	S = 0
	*(*uint8)(unsafe.Add(b, _consts[61])) = uint8(S)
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
	*(*int32)(unsafe.Add(b, _consts[62])) = n
	if l5 != 8 {
		V = 0
		*(*uint8)(unsafe.Add(b, _consts[61])) = uint8(V)
		*(*int32)(unsafe.Add(b, _consts[62])) = n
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
	*(*int32)(unsafe.Add(b, _consts[62])) = B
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
func Fn18368(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, l, g, h, i, d, n, j, k, o int32
	e = 13713000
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return
}
func Fn18372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, c, b, f, g, d, i, j int32
	h = *(*int32)(unsafe.Add(e, _consts[237]))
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
	d = Fn18551(m, c, 1, g, h)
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
	Fn18344(m)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18401(m *base.Module, l0 int32) int64 {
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
	g = Fn18408(m, 0, d, b+8)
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
func Fn18416(m *base.Module, l0 int32) int64 {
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
		*(*int32)(unsafe.Add(d, _consts[17])) = e
		f = -1
	} else {
		i = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = i
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn18447(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[238]))
	if c == 0 {
		d = 30490640
		*(*int32)(unsafe.Add(b, _consts[238])) = d
		e = d
	} else {
		e = c
	}
	if uint32(l0) <= 76 {
		f = l0
	} else {
		f = 0
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[239]))))
	h = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	i = Fn18481(m, g+12303128, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn18451(m *base.Module, l0 int32, l1 int64) {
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
func Fn18531(m *base.Module, l0 int32) int32 {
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
	g = Fn18530(m, l0)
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
func Fn18567(m *base.Module, l0 int32) int64 {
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
	g = Fn18560(m, a, 10, 1, int64(-9223372036854775807-1))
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
func Fn18596(m *base.Module, l0 int32) int32 {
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
			*(*int32)(unsafe.Add(e, _consts[17])) = 48
			return -1
		}
		return d << 16
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, j, e, f, g, k, l, h, n, o, p, q, r, i int32
	_ = q
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if c != 0 {
		goto b
	}
	f = 0
c:
	g = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	h = Fn8354(m, g, l1, l2, l, l3, f, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a
	return i
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+40))
	e = j
g:
	f = e
	goto c
f:
	e = 0
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	q = Fn8228(m, l0, p, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 1
	goto e
}
func Fn18621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 912 {
		goto a
	}
	if d != 6 {
		e = -1
		goto b
	}
a:
	m.StepsLeft = a - 1
	f = Fn8419(m, l0, -1, l3, l2, l1, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	e = f
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
}
func Fn18622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 912 {
		goto a
	}
	if d != 6 {
		e = -1
		goto b
	}
a:
	m.StepsLeft = a - 1
	f = Fn8419(m, l0, -1, l3, l2, 0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	e = f
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
}
func Fn18627(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, d, e int32
	m.StepsLeft = a - 1
	b = Fn11737(m, 88, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(c, uint32(b))) = 65540
		*(*int64)(unsafe.Add(c, uint32(b)+8)) = l1
		*(*int32)(unsafe.Add(c, uint32(b)+80)) = 13284544
		if l0 == 0 {
			d = 0
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)+4))
			d = g
		}
		*(*int32)(unsafe.Add(c, uint32(b)+84)) = d
		e = b
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn18628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, d, e int32
	m.StepsLeft = a - 1
	b = Fn11737(m, 416, 8993003, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(c, uint32(b)+24)) = l1
		*(*int32)(unsafe.Add(c, uint32(b)+4)) = 13285120
		if l0 == 0 {
			d = 0
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)+4))
			d = g
		}
		*(*int32)(unsafe.Add(c, uint32(b)+16)) = l0
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
		e = b
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn18629(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, g, e, h, i, d, j, k, l, n, o, f int32
	m.StepsLeft = c - 1
	a = Fn11737(m, 384, 8993003, 0)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		e = 0
		if base.B2i32(l0&512 == 0) == e {
			h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
			i = h | 64
			*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(i)
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = e
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		d = 3
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = int32(uint32(l1) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = int32(uint32(l2) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		k = j | int32(uint32(base.I32_wrap_i64(l0))>>(uint(d)%32))&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(k)
		l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		n = *(*int32)(unsafe.Add(b, uint32(a)+64))
		o = l&254 | base.B2i32(n == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(o)
		f = a
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn18635(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, i, e, d, f, j, g int32
	var k int64
	h = l1
	m.StepsLeft = c - 1
	a = Fn11737(m, 400, 8993003, 0)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		e = 1600 - l0<<1
		if uint32(e) <= 1351 {
			d = 0
			base.MemoryFill(m, a, d, int32(200))
			*(*int32)(unsafe.Add(b, uint32(a)+396)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+376)) = d
			*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(h)
			f = 3
			*(*int32)(unsafe.Add(b, uint32(a)+372)) = int32(uint32(l0) >> (uint(f) % 32))
			*(*int32)(unsafe.Add(b, uint32(a)+368)) = int32(uint32(e) >> (uint(f) % 32))
		} else {
		}
		j = *(*int32)(unsafe.Add(b, _consts[240]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = j
		k = *(*int64)(unsafe.Add(b, _consts[241]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = k
		g = a
	} else {
		g = 0
	}
	m.StepsLeft = c
	return g
}
func Fn18636(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, g, h, e, d, i, f int32
	var j int64
	m.StepsLeft = c - 1
	a = Fn11737(m, 400, 8993003, 0)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		h = 31
		e = 1600 - l0<<1
		if uint32(e) <= 1351 {
			d = 0
			base.MemoryFill(m, a, d, int32(200))
			*(*int32)(unsafe.Add(b, uint32(a)+396)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+376)) = d
			*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(h)
			*(*int32)(unsafe.Add(b, uint32(a)+368)) = int32(uint32(e) >> 3)
			*(*int32)(unsafe.Add(b, uint32(a)+372)) = d
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = -1
		j = *(*int64)(unsafe.Add(b, _consts[242]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = j
		i = *(*int32)(unsafe.Add(b, _consts[243]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = i
		f = a
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn18637(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, h, i, e, d, f, j, g int32
	var k int64
	m.StepsLeft = c - 1
	a = Fn11737(m, 400, 8993003, 0)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		i = 4
		e = 1600 - l1<<1
		if uint32(e) <= 1351 {
			d = 0
			base.MemoryFill(m, a, d, int32(200))
			*(*int32)(unsafe.Add(b, uint32(a)+396)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+376)) = d
			*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(i)
			f = 3
			*(*int32)(unsafe.Add(b, uint32(a)+368)) = int32(uint32(e) >> (uint(f) % 32))
			*(*int32)(unsafe.Add(b, uint32(a)+372)) = int32(uint32(l0) >> (uint(f) % 32))
		} else {
		}
		j = *(*int32)(unsafe.Add(b, _consts[240]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = j
		k = *(*int64)(unsafe.Add(b, _consts[241]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = k
		g = a
	} else {
		g = 0
	}
	m.StepsLeft = c
	return g
}
func Fn18650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn10477(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+76))
	if h != l6 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+268)) = l5
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	j = i&l4 | l3
	*(*uint8)(unsafe.Add(b, uint32(l0)+272)) = uint8(j)
	m.StepsLeft = a - 1
	k = Fn10478(m, l0, l2)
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
a:
	m.StepsLeft = a
	return 0
}
func Fn18700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn18701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[176])))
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
	i = Fn12633(m, l0, 8899711, 1)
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
func Fn18706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12438(m, 11, 1)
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
	Fn13515(m, d, l1, l0)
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
func Fn18708(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn528(m, d, d, l1, c)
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
	Fn671(m)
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
func Fn18725(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) {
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
func Fn18729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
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
func Fn18746(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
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
func Fn18747(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn18759(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, e, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
d:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16368(m, l0, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn16351(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn16379(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
}
func Fn18778(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(d, _consts[245]))
	m.StepsLeft = a - 1
	s = Fn528(m, r, 0, 8739504, f)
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
func Fn18781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn18786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1398(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l2
	m.StepsLeft = a - 1
	Fn1401(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn1401(m, 2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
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
func Fn18795(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4803(m, g, b+12, b+8, 0)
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
	Fn4505(m, 0, l1, b)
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
func Fn18820(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[15]))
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
	i = *(*int32)(unsafe.Add(a, _consts[15]))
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
	j = Fn3224(m, i)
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
	Fn4508(m, l0, c)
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
	g = 8993003
	goto b
e:
	r = 8993003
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
	n = Fn3224(m, e)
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
	q = 8993003
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto j
o:
	q = 8853499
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
	u = 8578421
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
func Fn18823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, e, l, h, n, o, p, q, f, i, r, s int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[15]))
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
				o = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn681(m, r, i, l0, l1, l2)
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
