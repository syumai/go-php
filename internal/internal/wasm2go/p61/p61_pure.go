package p61

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p55"
	"unsafe"
)

func Fn43(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, g, p, h, i, j, k, q, r, l, s, t, d, u, n int32
	var v, c, w, x, y int32
	var e int64
	_ = u
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if f < 0 {
		g = o
	} else {
		g = f
	}
	if g != 0 {
		m.StepsLeft = b - 1
		Fn48(m, l0, base.I64_extend_i32_u(int32(2))|base.I64_extend_i32_u(int32(1))<<3)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		if h < 0 {
			i = p
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		Fn56(m, l0, 10)
		a = m.M
		b = m.StepsLeft
		e = base.I64_extend_i32_u(i)
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = base.I32_wrap_i64(e)
			if 128 <= uint64(e) {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
				q = *(*int32)(unsafe.Add(a, uint32(l0)))
				r = j | 128
				*(*uint8)(unsafe.Add(a, uint32(k+q))) = uint8(r)
				e = int64(uint64(e) >> 7)
				continue
			}
			break
			break
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(j)
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		u = base.B2i32(d < 0)
		if d < 0 {
			n = t
		} else {
			n = l1
		}
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if d < 0 {
			c = v
		} else {
			c = d
		}
		m.StepsLeft = b - 1
		Fn56(m, l0, c)
		a = m.M
		b = m.StepsLeft
		if c != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(l0)))
			x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			base.MemoryCopy(m, w+x, n, c)
		} else {
		}
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn48(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, g, h, i, o, j, k, p, q, l, r int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		e = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if n+10 <= f {
				break
			}
			g = f << 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
			m.StepsLeft = b - 1
			h = Fn10610(m, e, g)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = h
			e = h
			continue
			break
		}
	} else {
		i = 128
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		m.StepsLeft = b - 1
		o = Fn10607(m, i)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0))) = o
	}
	c = l1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		j = base.I32_wrap_i64(c)
		if 128 <= uint64(c) {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			q = j | 128
			*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(q)
			c = int64(uint64(c) >> 7)
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l+r))) = uint8(j)
	m.StepsLeft = b
	return
}
func Fn56(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, h, i, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		e = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if j+l1 <= f {
				break
			}
			g = f << 1
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
			m.StepsLeft = a - 1
			h = Fn10610(m, e, g)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0))) = h
			e = h
			continue
			break
		}
	} else {
		i = 128
		if l1 <= i {
			c = i
		} else {
			c = l1
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
		m.StepsLeft = a - 1
		k = Fn10607(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
	}
	m.StepsLeft = a
	return
}
func Fn65(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k int32
	m.StepsLeft = a - 1
	Fn67(m, l0, l1, l2, l4, l5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l2, l3)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l0, l1)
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
func Fn66(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	m.StepsLeft = a - 1
	Fn65(m, l0, l1, l2, l3, l5, l6)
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
	if c <= 0 {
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
	if f <= 0 {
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
	if i <= 0 {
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
	if l <= 0 {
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
func Fn70(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, l, n, c, d, f, g, o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = h + 11
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn4978(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d != 0 {
		goto d
	}
	f = l0
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	j = Fn4928(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	f = d
	goto e
f:
	base.MemoryCopy(m, c+8, l1, g)
	goto g
}
func Fn72(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e != 0 {
		goto b
	}
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if h != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	c = d
	goto a
b:
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c+8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	c = d
	goto a
}
func Fn81(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, g, s, h, t, i, j, e, u int32
	var v, f, w, k, x int32
	var y, z int64
	_ = o
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	o = 12620148
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if p&4 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	i = h + (t|d)<<2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == -1 {
		goto a
	}
	e = j + h
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == u {
		goto e
	}
f:
	i = e + 12
	goto d
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	if k != 0 {
		goto h
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	goto g
a:
	f = 0
	goto b
c:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q) <= uint32(d) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	g = r + d<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 0 {
		f = g
		goto b
	}
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v == 0 {
		f = e
		goto b
	}
	goto f
h:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto i
	}
	m.StepsLeft = b
	return
}
func Fn130(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, e, l, n int32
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
	e = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if e != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+68))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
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
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn133(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, e, l, f, n, o, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn128(m, l0+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+52)) = uint8(j)
	d = *(*int32)(unsafe.Add(b, uint32(c)+48))
	k = *(*int32)(unsafe.Add(b, uint32(d)+64))
	e = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+48))
	*(*int32)(unsafe.Add(b, uint32(p)+68)) = 0
b:
	m.StepsLeft = a
	return
c:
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
d:
	l = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if l == 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8529272, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, d, i, j, k int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn98(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8762464
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	m.StepsLeft = b
	return c
b:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8566982, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn159(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, f, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c == 0 {
		goto a
	}
	if c&1 != 0 {
		goto b
	}
	e = c
c:
	m.StepsLeft = a - 1
	Fn4565(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 0
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, _consts[4]))
	d = *(*int32)(unsafe.Add(b, uint32(g+c)))
	if d == 0 {
		goto a
	}
	e = d
	goto c
d:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, _consts[4]))
	*(*int32)(unsafe.Add(b, uint32(i+f))) = 0
	m.StepsLeft = a
	return
}
func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, e, j, k, l, f, c, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	e = Fn4979(m, i, d*12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = 12
	c = e + l*f
	g = 4
	*(*int32)(unsafe.Add(a, uint32(c-g))) = l4
	*(*int32)(unsafe.Add(a, uint32(c-8))) = l3
	*(*int32)(unsafe.Add(a, uint32(c-f))) = (l1+k)<<(uint(g)%32) + l2 + 48
	m.StepsLeft = b
	return
}
func Fn181(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, f, j, d, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&12582912 == 4194304 {
		goto c
	}
a:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8543937, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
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
d:
	m.StepsLeft = a
	return
c:
	d = c - 48
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = k + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
}
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if c&2 != 0 {
		d = 8621647
		goto a
	}
	if c&1 != 0 {
		d = 8625536
		goto a
	}
	if c&268435456 != 0 {
		d = 8623653
		goto a
	}
	f = 0
	if c&64 == f {
		g = f
		goto b
	}
	d = 8621852
a:
	i = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	*(*int32)(unsafe.Add(e, uint32(b))) = i
	m.StepsLeft = a - 1
	j = Fn4447(m, 0, d, b)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = j
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 0
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, h, e, d, j, k, l, f int32
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 != 1 {
		f = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if h&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+16)) = h | 2048
	f = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if e&2 != 0 {
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	if e&268435456 != 0 {
		goto f
	}
	d = 8437280
a:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	k = Fn4447(m, 0, 8622637, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	f = k
	goto b
d:
	d = 8420911
	goto a
e:
	d = 8569652
	goto a
f:
	d = 8503436
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = *(*int32)(unsafe.Add(b, _consts[5]))
	if e != 0 {
		m.StepsLeft = a - 1
		c = Fn4959(m)
		b = m.M
		a = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = a
			return 0
		}
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = 210453397504
		*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
		base.MemoryCopy(m, c+16, int32(8444316), int32(49))
		g = 0
		*(*uint8)(unsafe.Add(b, uint32(c)+65)) = uint8(g)
		m.StepsLeft = a
		return c
	}
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = h | 536870912
	m.StepsLeft = a
	return 0
}
func Fn269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, e, f, k, l, c, n, g, o, h, p, q int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+19)))
	if i&1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[4]))
	e = *(*int32)(unsafe.Add(b, uint32(j+d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	k = Fn711(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
c:
	m.StepsLeft = a - 1
	n = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4501(m, c, l1, n)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = a - 1
	p = Fn268(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a
	return p
a:
	c = l0 + 132
	goto c
d:
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if f != 0 {
		c = f
		goto c
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	h = o
	goto g
}
func Fn270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, e, f, j, k, c, l, g, n, o, p int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+19)))
	if h&1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[4]))
	e = *(*int32)(unsafe.Add(b, uint32(i+d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	j = Fn711(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	g = 24
	n = *(*int32)(unsafe.Add(b, uint32(l+l1*g-g)))
	m.StepsLeft = a - 1
	o = Fn268(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a
	return o
a:
	c = l0 + 132
	goto c
d:
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if f != 0 {
		c = f
		goto c
	}
	goto e
b:
	m.StepsLeft = a
	return 0
}
func Fn289(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, c, e, h int32
	if 7 < l0 {
		goto a
	}
	f = l0 << 2
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[7])))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[7]))) = g
	e = d
b:
	*(*int64)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8393342, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a - 1
	c = Fn10607(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = int32(1) << (uint(l0) % 32)
	e = c
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var k, d, e, b, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	e = k - d
	if e != 0 {
		goto a
	}
	b = d<<2 + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0+b)))
	g = *(*int32)(unsafe.Add(c, uint32(l1+b)))
	if f != g {
		goto c
	}
	i = 4
	if 24 < b+i {
		b = b - i
		goto b
	}
	j = 0
d:
	m.StepsLeft = a
	return j
a:
	j = e
	goto d
c:
	if uint32(f) < uint32(g) {
		goto e
	}
	h = 1
f:
	m.StepsLeft = a
	return h
e:
	h = -1
	goto f
}
func Fn308(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, c, b, g, h, j, i int32
	e = 536870927
	if uint32(e) <= uint32(l0) {
		f = e
	} else {
		f = l0
	}
	c = 4
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(c+16) <= uint32(f) {
			g = 1
			c = c << (uint(g) % 32)
			b = b + g
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	h = Fn289(m, b)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(d, uint32(h))) = b
	i = h + 4
	*(*int32)(unsafe.Add(d, _consts[8])) = i
	m.StepsLeft = a
	return i
}
func Fn309(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	h := m.M
	var i, b, c, j float64
	var k, d, e, f, g, l, o, n int32
	i = float64(0)
	k = int32(*(*uint8)(unsafe.Add(h, uint32(l0))))
	if k != 0 {
		e = l0
		g = k
		c = i
		d = e
		f = g
		b = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if 248 <= uint32((f-56)&255) {
				l = d + 1
				o = int32(*(*uint8)(unsafe.Add(h, uint32(l))))
				e = l
				g = o
				c = base.F64_add(base.F64_add(base.F64_mul(b, float64(8)), base.F64_convert_i32_u(f)), float64(-48))
				d = e
				f = g
				b = c
				continue
			}
			break
			break
		}
		n = d
		j = b
	} else {
		n = l0
		j = i
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(h, uint32(l1))) = n
	} else {
	}
	m.StepsLeft = a
	return j
}
func Fn314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, n, o, p, q, r, d, s, e, w, t, g, h, i, j int32
	var x, y, u, v, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	q = 16
	r = f + q
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = c + q
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == s {
		goto e
	}
	w = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto f
	}
	t = e
g:
	g = r
	h = s
	i = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto i
	}
	j = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))))
	if u == v {
		g = g + j
		h = h + j
		i = i - j
		goto h
	}
	k = u - v
a:
	l = k
b:
	m.StepsLeft = b
	return l
c:
	n = -1
	if c != 0 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(p) < uint32(o) {
		l = n
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(uint32(o) < uint32(p))
d:
	m.StepsLeft = b
	return 1
e:
	k = 0
	goto a
f:
	t = d
	goto g
i:
	k = base.B2i32(uint32(e) < uint32(d)) - w
	goto a
}
func Fn332(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, d, i, j, u, v, e, k, w, x, l, n, y, z, f, c int32
	var o, p, A, B, g, q, C, D, r, s, E, F, h, G, H, I int32
	var J, K, L int32
	_, _ = H, K
	if l1 != 1 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if t != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if i == 4 {
		goto j
	}
	e = i
k:
	if e == 3 {
		goto l
	}
	l = e
m:
	if l == 2 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	z = Fn10572(m, d+16)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(z != 0)
d:
	if f != 0 {
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 8531845, 3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	m.StepsLeft = a
	return
e:
	G = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 8503291, 2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o == 4 {
		goto q
	}
	g = o
r:
	if g == 3 {
		goto s
	}
	r = g
t:
	if r == 2 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	F = Fn10572(m, c+16)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(F != 0)
h:
	if h == 0 {
		goto f
	}
	goto e
i:
	f = 0
	goto d
a:
	f = 1
	goto d
j:
	j = 4
	m.StepsLeft = a - 1
	u = Fn4695(m, d+16, j, 8535465, j)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = v
	goto k
l:
	k = 3
	m.StepsLeft = a - 1
	w = Fn4695(m, d+16, k, 8446402, k)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = x
	goto m
n:
	n = 2
	m.StepsLeft = a - 1
	y = Fn4695(m, d+16, n, 8495766, n)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto a
	}
	goto o
p:
	h = 0
	goto h
b:
	h = 1
	goto h
q:
	p = 4
	m.StepsLeft = a - 1
	A = Fn4695(m, c+16, p, 8535465, p)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = B
	goto r
s:
	q = 3
	m.StepsLeft = a - 1
	C = Fn4695(m, c+16, q, 8446402, q)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = D
	goto t
u:
	s = 2
	m.StepsLeft = a - 1
	E = Fn4695(m, c+16, s, 8495766, s)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto b
	}
	goto v
g:
	m.StepsLeft = a
	return
}
func Fn347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, f, j, g, k, l, d int32
	var n, o int64
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i&33554431 == 0 {
		d = 2
		goto a
	}
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&33554431 == f {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	k = Fn348(m, g, c+8, g, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
}
func Fn367(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, f, i, j, e, d, k, l, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i != -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	if e&268435456 != 0 {
		goto f
	}
	d = 8437543
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4466(m, 16, 8625438, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	d = 8420919
	goto b
e:
	d = 8569804
	goto b
f:
	d = 8505365
	goto b
}
func Fn410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, G, h, i, s, t, u, j, v, w, x, k, H, c, I, y int32
	var z, J, K, l, n, L, A, o, B, e, f, N, C, O, P, D int32
	var p, E, q, r, Q, F, R, g int32
	_ = J
	d = 0
	if l1 != 24 {
		g = d
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[11]))
	if G == 0 {
		g = d
		goto a
	}
	h = l0
	i = 8766528
	s = 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t == u {
		goto g
	}
	w = t - u
h:
	if w != 0 {
		g = d
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn3197(m)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto i
	}
	k = 8614188
j:
	m.StepsLeft = a - 1
	H = Fn10596(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn4766(m, 8766528, 24, k, H, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, _consts[12]))
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if z == 0 {
		goto k
	}
	l = z
l:
	n = *(*int32)(unsafe.Add(b, uint32(y)+16))
	L = *(*int32)(unsafe.Add(b, uint32(y)+12))
	A = *(*int32)(unsafe.Add(b, uint32(n+(L|l)<<2)))
	if A == -1 {
		goto c
	}
	o = A + n
	B = *(*int32)(unsafe.Add(b, uint32(o)+20))
	if B == c {
		q = o
		goto d
	}
	e = o
	f = B
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(N != l) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(f)+12))
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C != O {
		goto e
	}
	m.StepsLeft = a - 1
	P = Fn10583(m, f+16, c+16, C)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		q = e
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if D == -1 {
		goto c
	}
	p = D + n
	E = *(*int32)(unsafe.Add(b, uint32(p)+20))
	if E != c {
		e = p
		f = E
		goto m
	}
	q = p
d:
	r = q
n:
	if r != 0 {
		goto o
	}
	F = d
p:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	g = F
a:
	m.StepsLeft = a
	return g
g:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto f
	}
	w = 0
	goto h
i:
	k = x + 16
	goto j
b:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	J = Fn4485(m, c)
	b = m.M
	a = m.StepsLeft
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	l = K
	goto l
c:
	r = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(b, uint32(r)))
	F = Q
	goto p
}
func Fn447(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, n, f, o, p, q, g, h, i, r, d, s int32
	var t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	c = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l == 8 {
		goto f
	}
	if e != 0 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c = q
	goto e
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
i:
	m.StepsLeft = b
	return
c:
	if h == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
b:
	h = 0
	goto c
l:
	h = g
	goto c
a:
	goto l
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = n
	goto a
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p != 0 {
		g = 0
		goto a
	}
	goto h
j:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8437232, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn485(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, g, o, h, i, j, k, p, q, r int32
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != c {
		goto a
	}
	f = l0 + 48
	g = 9
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == g {
		goto b
	}
	h = 14
	i = g
	j = f
	k = 1
c:
	m.StepsLeft = a - 1
	Fn672(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return
a:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = 0
		h = e
		i = c
		j = 0
		k = e
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn493(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8509529, a)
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
	Fn491(m, l1, 1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn504(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, h, i, j, f, k int32
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	if c == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = d
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	e = g - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == d {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if f == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
}
func Fn514(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, d, o, g, p, h, q, r, s, e, t int32
	var u, v, w, x, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	if f != d {
		goto c
	}
	h = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	e = Fn793(m, h, q, s, 0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn4660(m, e, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	o = Fn4717(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto h
	}
	g = 12621812
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
	goto d
h:
	g = 12621688
	goto i
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	i = v
	goto f
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, e, k, f, l int32
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	m.StepsLeft = a - 1
	c = Fn4446(m, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn507(m, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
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
	m.G0 = d + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn528(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l int32
	e = m.G0
	c = e - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	m.StepsLeft = a - 1
	f = Fn4446(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = h + 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn504(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4671(m, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8621741, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
}
func Fn529(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, i, c, d, u, j, k, g, h, l, n, v, w, o, e, p int32
	var f, q, x, r, y, z, s, A, B int32
	if l0 == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if t != 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[17]))
	if d != c {
		goto e
	}
	r = i
f:
	m.StepsLeft = a - 1
	Fn500(m, r)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	s = 0
	m.StepsLeft = a - 1
	Fn4470(m, s, 8557060, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4466(m, 16, 8485471, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if u&1 != 0 {
		goto g
	}
	o = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(o)+8))
	p = base.B2i32(e == d)
	if e == d {
		f = p
		goto b
	}
	if e != 0 {
		o = e
		goto h
	}
	f = p
b:
	q = f
i:
	if q == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = x
	goto f
g:
	j = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if j == 0 {
		goto j
	}
	k = j + 1
	g = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = k - 1
	l = 0
	n = base.B2i32(h != l)
	if h == l {
		f = n
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != d {
		k = h
		g = g + 4
		goto k
	}
	f = n
	goto b
j:
	q = 0
	goto i
a:
	m.StepsLeft = a
	return
}
func Fn547(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, h, f, i, g int32
	e = 0
	base.MemoryFill(m, l0, e, int32(40))
	if l1 != 0 {
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	c = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(i)
	g = d
	goto b
c:
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, f, l1, c)
	goto e
}
func Fn549(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, k, f, l, n, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[18]))
	if e != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	f = m.T0[k].(func(*base.Module, int32, int32) int32)(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f == 0 {
		d = -1
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(n)
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	h = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn553(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, j, f, a, g, h, i, k, l, n, d int32
	e = 0
	j = m.G0
	f = 144
	a = j - f
	m.G0 = a
	base.MemoryFill(m, a, e, f)
	g = -1
	if l0 == e {
		d = g
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(l0)+56))
		if h < 0 {
			*(*int32)(unsafe.Add(c, _consts[20])) = 8
			i = -1
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		k = Fn10416(m, i, a)
		c = m.M
		b = m.StepsLeft
		if k != 0 {
			d = g
		} else {
			l = *(*int32)(unsafe.Add(c, uint32(a)+24))
			if l&61440 != 32768 {
				d = 0
			} else {
				n = *(*int32)(unsafe.Add(c, uint32(a)+48))
				d = n
			}
		}
	}
	m.G0 = a + 144
	m.StepsLeft = b
	return d
}
func Fn562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, h, f, i, j, b int32
	if uint32(l1) <= 12 {
		goto c
	}
	d = l1 - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) <= uint32(d) {
		goto d
	}
	f = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+f*20)+11)))
	if j&2 != 0 {
		b = 1
		goto a
	}
b:
	b = 0
a:
	return b
c:
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if int32(uint32(g)>>(uint(l1<<(uint(c)%32))%32))&64 == 0 {
		goto b
	}
	b = c
	goto a
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if h&64 == 0 {
		goto b
	}
	f = e
	goto e
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, i, g, j, h, k, l int32
	e = l1 - l0
	if uint32(e) <= uint32(l1) {
		goto b
	}
	f = 0
c:
	c = l2 + l0<<4
	d = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	f = e
	goto c
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+9))))
	if i == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(g)))
	h = j - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	if h != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4646(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
a:
	c = c + 16
	d = d - 1
	goto d
f:
	m.StepsLeft = a
	return
}
func Fn582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, e, h, d, i int32
	f = l0
	m.StepsLeft = a - 1
	c = Fn576(m, 12)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(e)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(f)
	if l1 == e {
		d = 12715472
	} else {
		h = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
		switch h + -64 {
		case 0:
			d = l1 + 20
		case 1:
			d = l1 + 20
		default:
			d = l1 + 4
		}
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	m.StepsLeft = a
	return c
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g int32
	d = l0
	m.StepsLeft = c - 1
	b = Fn576(m, 44)
	a = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	g = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	m.StepsLeft = c
	return b
}
func Fn591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, g, n, h int32
	i = l0
	m.StepsLeft = b - 1
	c = Fn576(m, 28)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	if l1 != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		if l&65534 == 64 {
			d = 20
		} else {
			d = 4
		}
		e = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		f = *(*int32)(unsafe.Add(a, _consts[21]))
		if uint32(e) < uint32(f) {
			g = e
		} else {
			g = f
		}
		h = g
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[21]))
		h = n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b
	return c
}
func Fn595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, h, g, i, f, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if base.B2i32(uint32(b) < 4)|base.B2i32(1 < uint32(base.I32_popcnt(b))) == 0 {
		goto a
	}
	f = b
	d = l0
b:
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = f + 1
	*(*int32)(unsafe.Add(c, uint32(d+f<<2)+12)) = l1
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	e = Fn576(m, b<<3+12)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	g = b<<2 + 12
	if g != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(c, uint32(e)+8))
	f = i
	d = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, e, l0, g)
	goto e
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var a, f, j, g, h, k, i, c, d int32
	a = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(a) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch j - 10 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	}
	a = a + 1
	goto b
a:
	*(*int32)(unsafe.Add(e, uint32(l2))) = d
	m.StepsLeft = b
	return c
d:
	c = a
	d = 1
	goto a
c:
	f = 0
	c = f
	d = f
	goto a
e:
	g = 1
	h = a + g
	if uint32(l1) <= uint32(h) {
		c = a
		d = g
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
	if k == 10 {
		goto f
	}
	i = 1
g:
	c = a
	d = i
	goto a
f:
	i = 2
	goto g
}
func Fn666(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, b, h, i, j, k, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c == 10 {
		goto b
	}
	e = l0
	b = c
c:
	switch b {
	case 0:
		f = 8510066
		goto a
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	return k
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	e = d + 8
	b = g
	goto c
a:
	return f
e:
	f = 8535465
	goto a
d:
	return 8542427
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	return j + 16
}
func Fn686(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e int32
	a = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	if a&2 != 0 {
		if l1 != 0 {
			b = 8420919
		} else {
			b = 8420911
		}
		return b
	}
	if a&1 != 0 {
		if l1 != 0 {
			c = 8569804
		} else {
			c = 8569652
		}
		return c
	}
	if a&268435456 != 0 {
		if l1 != 0 {
			d = 8505365
		} else {
			d = 8503436
		}
		return d
	}
	if l1 != 0 {
		e = 8437543
	} else {
		e = 8437280
	}
	return e
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, k, l, f, n, g, h int32
	i = *(*int32)(unsafe.Add(b, _consts[11]))
	c = *(*int32)(unsafe.Add(b, uint32(i)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if j < e {
		h = e
		goto c
	}
a:
	m.StepsLeft = a - 1
	k = Fn695(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto d
	}
	g = 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	h = 1
c:
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	f = Fn690(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 0
		g = f
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, e int32
	var k, f int64
	c = 0
	m.StepsLeft = b - 1
	g = Fn769(m, l0, c, c, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 48
		i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
		k = *(*int64)(unsafe.Add(a, uint32(l0)))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = f
		e = d
	} else {
		e = -1
	}
	m.StepsLeft = b
	return e
}
func Fn708(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, h, e, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if f&4 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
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
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4422(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, g, h, i, j, k, l, e, f, n, q, r, o, s int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	d = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g + 4
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	i = *(*int32)(unsafe.Add(b, _consts[23]))
	if h == i {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn368(m, l0, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
e:
	d = d - 1
	goto a
b:
	j = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if k == j {
		goto f
	}
	l = k + 1
	e = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l - 1
	n = 0
	if f == n {
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	r = *(*int32)(unsafe.Add(b, uint32(q+e)))
	if r != i {
		l = f
		e = e + 4
		goto g
	}
h:
	o = base.B2i32(f != n)
i:
	if o != 0 {
		goto e
	}
	goto c
f:
	o = 0
	goto i
d:
	m.StepsLeft = a
	return
}
func Fn813(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, e int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	h = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	d = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 1718
	m.StepsLeft = a - 1
	j = Fn4537(m, 12622740, d, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, h, i, j, e int32
	var f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(c, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(c, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l1
	m.StepsLeft = a - 1
	d = Fn3129(m, l0, 8, 0, b+12)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3058(m, l0, 8481123, 2, 1, 56, 8481083, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = d
c:
	m.G0 = b + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	e = i
	goto c
}
func Fn816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, d, e, i, j, k, f int32
	var g int64
	h = m.G0
	b = h - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(c, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	d = 8
	m.StepsLeft = a - 1
	e = Fn3129(m, l0, d, 0, b+d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3058(m, l0, 8481123, 2, 1, 56, 8481083, 0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e
c:
	m.G0 = b + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(c, uint32(b)+20))
	f = j
	goto c
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ap, h, s, N, O, aq, P, Q, R, ar, as, t, S, u, at, T int32
	var U, V, v, W, X, w, j, x, au, Y, Z, y, k, z, av, aa int32
	var ab, A, l, B, aw, ac, ad, ae, c, f, d, i, ax, C, n, o int32
	var D, af, E, ag, ah, F, p, G, q, ai, aj, ak, H, I, r, al int32
	var J, am, an, K, e, g, ao, L int32
	ap = m.G0
	h = ap - 1024
	m.G0 = h
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn10464(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn10596(m, t)
	b = m.M
	a = m.StepsLeft
	if uint32(l2) <= uint32(S) {
		goto g
	}
	T = S + 1
	if T != 0 {
		goto h
	}
i:
	U = 0
j:
	V = U
k:
	if V == 0 {
		L = l1
		goto c
	}
	v = 8465799
	if (l1^v)&3 != 0 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(b, _consts[25])))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(W)
	if W == 0 {
		goto n
	}
	X = 1
	w = l1 + X
	j = l2 - X
	x = 0
	au = 8465800
	if 1|base.B2i32(j == x) == x {
		goto o
	}
	c = j
	f = au
	d = w
	i = base.B2i32(j != x)
b:
	if i == 0 {
		K = d
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ax == 0 {
		goto p
	}
	if uint32(c) < 4 {
		p = c
		G = f
		q = d
		goto e
	}
	C = c
	n = f
	o = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(n)))
	af = -2139062144
	if (16843008-D|D)&af != af {
		ai = C
		aj = n
		ak = o
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = D
	E = 4
	ag = o + E
	ah = n + E
	F = C - E
	if 3 < uint32(F) {
		C = F
		n = ah
		o = ag
		goto q
	}
	p = F
	G = ah
	q = ag
e:
	if p == 0 {
		K = q
		goto d
	}
	ai = p
	aj = G
	ak = q
r:
	H = ai
	I = aj
	r = ak
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(al)
	if al == 0 {
		goto t
	}
	J = 1
	am = r + J
	an = H - J
	if an != 0 {
		H = an
		I = I + J
		r = am
		goto s
	}
	K = am
d:
	e = 0
	g = K
a:
	if e != 0 {
		goto u
	}
v:
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+(l2-base.B2i32(l2 != ao))))) = uint8(ao)
	L = l1
c:
	m.G0 = h + 1024
	m.StepsLeft = a
	return L
f:
	m.StepsLeft = a - 1
	s = Fn10464(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	N = Fn10596(m, s)
	b = m.M
	a = m.StepsLeft
	if 1024 <= uint32(N) {
		goto w
	}
	P = N + 1
	if P != 0 {
		goto x
	}
y:
	Q = 0
z:
	if Q != 0 {
		goto A
	}
	R = h
B:
	m.StepsLeft = a - 1
	ar = Fn4987(m, R)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto C
	}
	L = ar
	goto c
w:
	O = 1023
	base.MemoryCopy(m, h, s, O)
	aq = 0
	*(*uint8)(unsafe.Add(b, uint32(h+O))) = uint8(aq)
	Q = 68
	goto z
x:
	base.MemoryCopy(m, h, s, P)
	goto y
A:
	R = 8465799
	goto B
C:
	m.StepsLeft = a
	return 0
g:
	if l2 == 0 {
		U = 68
		goto j
	}
	u = l2 - 1
	if u != 0 {
		goto D
	}
E:
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+u))) = uint8(at)
	V = 68
	goto k
D:
	base.MemoryCopy(m, l1, t, u)
	goto E
h:
	base.MemoryCopy(m, l1, t, T)
	goto i
l:
	p = l2
	G = v
	q = l1
	goto e
m:
	c = l2
	f = v
	d = l1
	i = base.B2i32(l2 != 0)
	goto b
n:
	e = l2
	g = l1
	goto a
o:
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(Y)
	if Y == 0 {
		e = j
		g = w
		goto a
	}
	Z = 2
	y = l1 + Z
	k = l2 - Z
	z = 0
	av = 8465801
	if 0|base.B2i32(k == z) != z {
		c = k
		f = av
		d = y
		i = base.B2i32(k != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(aa)
	if aa == 0 {
		e = k
		g = y
		goto a
	}
	ab = 3
	A = l1 + ab
	l = l2 - ab
	B = 0
	aw = 8465802
	if 0|base.B2i32(l == B) != B {
		c = l
		f = aw
		d = A
		i = base.B2i32(l != B)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(ac)
	if ac == 0 {
		e = l
		g = A
		goto a
	}
	ad = 4
	ae = l2 - ad
	c = ae
	f = 8465803
	d = l1 + ad
	i = base.B2i32(ae != 0)
	goto b
p:
	e = c
	g = d
	goto a
t:
	e = H
	g = r
	goto a
u:
	base.MemoryFill(m, g, int32(0), e)
	goto v
}
func Fn833(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, k, d, h, g, l, e, n, o, b, i, p, q, r, j, s int32
	f = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == f {
		b = f
		goto a
	}
	m.StepsLeft = c - 1
	g = Fn4501(m, h, 8554194, 27)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		b = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 6 {
		b = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&64 != 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b != 0 {
		goto d
	}
	i = 8483341
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8486960, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	i = b + 16
	goto e
c:
	m.StepsLeft = c
	return
}
func Fn835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, e, i, j, k, l, n, o int32
	_ = n
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)+56))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn4544(m, k, 8554194, 27, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = 6
	goto c
a:
	m.StepsLeft = b
	return
}
func Fn874(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, h int64
	var i, j, c, k, l int32
	if l1 != 0 {
		g = l0
		i = 0
	} else {
		e = 63
		f = l0 >> (uint(e) % 64)
		g = l0 ^ f - f
		i = base.I32_wrap_i64(int64(uint64(l0) >> (uint(e) % 64)))
	}
	*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(i)
	b = g
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = j - 1
		k = c + l3
		h = base.I64_div_u_s(b, int64(10))
		l = base.I32_wrap_i64(h*246+b) + 48
		*(*uint8)(unsafe.Add(d, uint32(k))) = uint8(l)
		if 9 < uint64(b) {
			b = h
			j = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(d, uint32(l4))) = 0 - c
	m.StepsLeft = a
	return k
}
func Fn877(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, h, j int32
	var c, i int64
	if l2 == 88 {
		e = 8829904
	} else {
		e = 8829872
	}
	f = -1
	c = l0
	g = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		b = g - 1
		h = b + l3
		j = int32(*(*uint8)(unsafe.Add(d, uint32(e+base.I32_wrap_i64(c)&int32(int64(f<<(uint(l1)%32))^int64(f))))))
		*(*uint8)(unsafe.Add(d, uint32(h))) = uint8(j)
		i = int64(uint64(c) >> (uint(base.I64_extend_i32_u(l1)) % 64))
		if i != 0 {
			c = i
			g = b
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(d, uint32(l4))) = 0 - b
	m.StepsLeft = a
	return h
}
func Fn881(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, d, i, j, k, f, l, n, o, p int32
	_ = k
	e = *(*int32)(unsafe.Add(b, _consts[29]))
	g = *(*int32)(unsafe.Add(b, uint32(e)+20))
	h = *(*int32)(unsafe.Add(b, uint32(e)+16))
	c = h
	d = g * 24
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	Fn4563(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	Fn4975(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = 0
	m.StepsLeft = a
	return
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if i != 0 {
		goto d
	}
e:
	f = 24
	c = c + f
	d = d - f
	goto b
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	k = Fn10452(m, j+16)
	b = m.M
	a = m.StepsLeft
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, d, l, ac, J, n, w, o, ad, K, p, x, q, ae, y int32
	var r, z, s, af, L, N, e, f, k, O, ag, t, A, ah, P, Q int32
	var R, S, B, T, C, h, i, u, U, ai, V, W, j, v, D, E int32
	var F, G, X, Y, Z, H, aa, I, ab int32
	g = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	c = l0
	d = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c&3 == l)|base.B2i32(d == l) == l {
		goto g
	}
	e = c
	f = d
	k = base.B2i32(d != l)
b:
	if k == 0 {
		goto c
	}
	O = g & 255
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(O == ag)|base.B2i32(uint32(f) < 4) == 0 {
		goto h
	}
	T = e
	C = f
i:
	if C == 0 {
		goto c
	}
	h = T
	i = C
a:
	u = h
	U = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if g&255 == ai {
		goto k
	}
	V = 1
	W = U - V
	if W != 0 {
		u = u + V
		U = W
		goto j
	}
c:
	j = 0
l:
	if j == 0 {
		goto d
	}
	v = l0 - j + l1
	if l3 < v {
		goto m
	}
	D = v
n:
	E = 0
	if D == E {
		I = E
		goto e
	}
	F = l2
	G = j
	X = D
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if Y == Z {
		goto p
	}
	I = Y - Z
e:
	if I|base.B2i32(l4 == 0)&base.B2i32(v < l3) == 0 {
		goto d
	}
	ab = 1
	c = j + ab
	d = v - ab
	goto f
q:
	m.StepsLeft = a
	return j
d:
	goto q
g:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ac == g&255 {
		goto r
	}
	J = 1
	n = d - J
	w = 0
	o = c + J
	if base.B2i32(o&3 == w)|base.B2i32(n == w) != 0 {
		e = o
		f = n
		k = base.B2i32(n != w)
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ad == g&255 {
		h = o
		i = n
		goto a
	}
	K = 2
	p = d - K
	x = 0
	q = c + K
	if base.B2i32(q&3 == x)|base.B2i32(p == x) != 0 {
		e = q
		f = p
		k = base.B2i32(p != x)
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ae == g&255 {
		h = q
		i = p
		goto a
	}
	y = 3
	r = d - y
	z = 0
	s = c + y
	if base.B2i32(s&y == z)|base.B2i32(r == z) != 0 {
		e = s
		f = r
		k = base.B2i32(r != z)
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if af == g&255 {
		h = s
		i = r
		goto a
	}
	L = 4
	N = d - L
	e = c + L
	f = N
	k = base.B2i32(N != 0)
	goto b
r:
	h = c
	i = d
	goto a
h:
	t = e
	A = f
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = *(*int32)(unsafe.Add(b, uint32(t)))
	P = ah ^ O*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		h = t
		i = A
		goto a
	}
	R = 4
	S = t + R
	B = A - R
	if 3 < uint32(B) {
		t = S
		A = B
		goto s
	}
	T = S
	C = B
	goto i
k:
	j = u
	goto l
m:
	D = l3
	goto n
p:
	H = 1
	aa = X - H
	if aa != 0 {
		F = F + H
		G = G + H
		X = aa
		goto o
	}
	I = E
	goto e
}
func Fn920(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, f, g, d, j, k int32
	m.StepsLeft = a - 1
	c = Fn4952(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	i = *(*int32)(unsafe.Add(b, _consts[30]))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if l0 == 4 {
		goto b
	}
	f = 8608572
c:
	if l0 == 1 {
		goto d
	}
	g = f
e:
	m.StepsLeft = a - 1
	d = Fn3118(m, 8830608, c, e, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(b, uint32(d)+84))
		*(*int32)(unsafe.Add(b, uint32(d)+84)) = k | 2
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
b:
	f = 8608580
	goto c
d:
	g = 8608286
	goto e
}
func Fn949(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, g, e, n, f, w, x, o, d, h, k, y, p, q, z int32
	var A, B, C, D, E, F, G, H, r, I, c, J, K, s, i int32
	var t, L, N, u, l, O, P int64
	_ = y
	j = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	if l1 == j {
		i = j
		goto b
	}
	e = g + 8
	n = 0
	t = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if base.B2i32(t == 0) == n {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if w != 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if L != 1 {
		r = 0
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(e))) = int64(-9223372036854775807 - 1)
	I = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = I
a:
	if c == 0 {
		i = j
		goto b
	}
	if l2 != 0 {
		goto h
	}
i:
	if l4 != 0 {
		goto j
	}
k:
	s = 1
	if l3 == 0 {
		i = s
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
	i = s
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return i
c:
	c = r
	goto a
l:
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	if l0 < N {
		goto g
	}
	o = base.I32_wrap_i64(t) - 1
	u = *(*int64)(unsafe.Add(a, uint32(f+o<<3)))
	if l0 < u {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if z != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	B = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C+D-1))))
	c = B + E*20
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if f != 0 {
		goto l
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(e))) = int64(-9223372036854775807 - 1)
	m.StepsLeft = b - 1
	x = Fn940(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	c = x
	goto a
o:
	O = *(*int64)(unsafe.Add(a, uint32(f+d<<3)))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	F = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+d))))
	r = F + H*20
	goto c
m:
	d = n
	h = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h-d) < 2 {
		goto o
	}
	k = int32(uint32(d+h) >> 1)
	l = *(*int64)(unsafe.Add(a, uint32(f+k<<3)))
	y = base.B2i32(l0 < l)
	if l0 < l {
		goto q
	}
	p = h
r:
	if l0 < l {
		goto s
	}
	q = k
t:
	d = q
	h = p
	goto p
q:
	p = k
	goto r
s:
	q = d
	goto t
n:
	m.StepsLeft = b - 1
	A = Fn940(m, l1, l0, e)
	a = m.M
	b = m.StepsLeft
	c = A
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = K
	goto k
}
func Fn956(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, g, h, d, i, j, k, l, n int32
	e = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	c = Fn948(m, e, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	k = Fn4987(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
	m.StepsLeft = b - 1
	Fn981(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 1
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn967(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var b, g, d, e, h, f, c, i, j, k, l int64
	b = *(*int64)(unsafe.Add(a, uint32(l3)))
	if b < l0 {
		g = *(*int64)(unsafe.Add(a, uint32(l4)))
		d = -1
		e = base.I64_div_s(l0+(b^d), l2)
		*(*int64)(unsafe.Add(a, uint32(l4))) = g + (e ^ d)
		h = *(*int64)(unsafe.Add(a, uint32(l3)))
		f = h + (e+1)*l2
		*(*int64)(unsafe.Add(a, uint32(l3))) = f
		c = f
	} else {
		c = b
	}
	if l1 <= c {
		i = *(*int64)(unsafe.Add(a, uint32(l4)))
		j = base.I64_div_u_s(c, l2)
		*(*int64)(unsafe.Add(a, uint32(l4))) = i + j
		k = *(*int64)(unsafe.Add(a, uint32(l3)))
		l = base.I64_rem_s(k, l2)
		*(*int64)(unsafe.Add(a, uint32(l3))) = l
	} else {
	}
	return
}
func Fn969(m *base.Module, l0 int32) int64 {
	d := m.M
	var h, b, e, i, j, a, f, g, c, k, l int64
	h = *(*int64)(unsafe.Add(d, uint32(l0)+16))
	b = *(*int64)(unsafe.Add(d, uint32(l0)+8))
	if 2 < b {
		e = -3
	} else {
		e = 9
	}
	i = base.I64_div_s((e+b)*153+2, int64(5))
	j = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = j - base.I64_extend_i32_u(base.B2i32(b < 3))
	if a < 0 {
		f = a - 399
	} else {
		f = a
	}
	g = base.I64_div_s(f, int64(400))
	c = g*-400 + a
	k = base.I64_div_s(c, int64(4))
	l = base.I64_div_s(c, int64(-100))
	return h + i + g*146097 + k + c*365 + l - 719469
}
func Fn979(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, c, k, d, f int32
	m.StepsLeft = a - 1
	g = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if e != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	i = Fn4987(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = i
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != g {
		goto e
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+60)) = 0
		goto b
	}
c:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	if uint32(d-97) < 26 {
		goto f
	}
	f = d
g:
	*(*uint8)(unsafe.Add(b, uint32(k+c))) = uint8(f)
	c = c + 1
	goto d
f:
	f = d & 95
	goto g
}
func Fn1041(m *base.Module, l0 int32) {
	c := m.StepsLeft
	b := m.M
	var g, a, d, h, i, j, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = g
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if base.B2i32(d == 9)|base.B2i32(d == 32) != 0 {
		e = 1
		goto b
	}
	if d != 194 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if j != 160 {
		goto a
	}
	e = 2
b:
	f = e + a
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	a = f
	goto c
e:
	m.StepsLeft = c
	return
a:
	goto e
d:
	if d != 226 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if h != 128 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if i != 175 {
		goto a
	}
	e = 3
	goto b
}
func Fn1058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, c, e, i, j, k, f, d, l, g, n, o, p int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		c = -1
		e = 1000000
		i = base.I64_div_u_s(b^c, e)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h + (i ^ c)
		j = *(*int64)(unsafe.Add(a, uint32(l0)))
		k = base.I64_rem_s(j^c, e)
		f = 999999 - k
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		d = f
	} else {
		d = b
	}
	if 1000000 <= uint64(d) {
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		g = 1000000
		n = base.I64_div_u_s(d, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = l + n
		o = *(*int64)(unsafe.Add(a, uint32(l0)))
		p = base.I64_rem_s(o, g)
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
	} else {
	}
	return
}
func Fn1074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o int32
	_, _ = j, n
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn4385(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn4533(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	i = *(*int32)(unsafe.Add(b, uint32(l0-20)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	j = Fn4544(m, d, 8545224, 13, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1200(m, l0-24, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4544(m, d, 8550065, 8, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1078(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, g, f, h, i, j, k int32
	d = l0 - 4
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		goto c
	}
d:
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
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	f = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j int32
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
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 9223952
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = j - 32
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
func Fn1096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, i, f, j, k, l, g int32
	d = *(*int32)(unsafe.Add(b, _consts[31]))
	if d != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[31])) = e
	c = *(*int32)(unsafe.Add(b, _consts[32]))
	if c == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4630(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[32])) = g
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn4369(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1150(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d - 8
	h = *(*int32)(unsafe.Add(b, uint32(d)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+56))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1140(m, c+12, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8424648, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, n, o, p, q, r, s, t, c, u, e, j, k, v int32
	var g, w, x, l int32
	var f, y, z int64
	_ = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = h - 8
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_s(l1)
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_s(l2)
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_s(l3)
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = base.I64_extend_i32_s(l4)
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn970(m, s, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	u = m.G0
	e = u - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(c)+176))
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch v - 1 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	m.StepsLeft = b - 1
	Fn952(m, c, f)
	a = m.M
	b = m.StepsLeft
a:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	Fn1133(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	x = Fn949(m, f, w, e+12, g, g)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(c)+176))
	z = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn952(m, c, y+z)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	m.StepsLeft = b - 1
	Fn952(m, c, base.I64_extend_i32_s(j*3600)+(f+base.I64_extend_i32_s(k)))
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn1196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, h, i, j, g, k, l, n, o, p, d int32
	c = 0
	m.StepsLeft = a - 1
	e = Fn4501(m, l1, 8545224, 13)
	b = m.M
	a = m.StepsLeft
	if e == c {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4501(m, l1, 8550065, 8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		d = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if h != 4 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(i-4) < 4294967293 {
		d = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if j != 6 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	l = Fn10596(m, g+16)
	b = m.M
	a = m.StepsLeft
	if k != l {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = Fn1193(m, n, g, 0)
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
b:
	m.StepsLeft = a
	return 0
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k int32
	_ = e
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	e = Fn718(m, l0, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn978(m, l1+72)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = g
	i = 257
	*(*uint16)(unsafe.Add(a, uint32(c-8))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c-12))) = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c-4))) = l2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
	goto c
}
func Fn1224(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, k, l, n, e, o, p, q, r int32
	_ = l
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c - 16
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a - 1
	l = Fn718(m, l1, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	p = Fn978(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(b, uint32(e-8))) = uint8(r)
	*(*int32)(unsafe.Add(b, uint32(e-16))) = p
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
func Fn1226(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, i, j, k, l, n, c, o, p, e, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+256))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, d, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	e = Fn125(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
}
func Fn1254(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, f, g, j, k, l, n, o, c, p, q, r, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e != 0 {
		goto c
	}
	f = d
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn975(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if p == 0 {
		goto f
	}
b:
	m.StepsLeft = b - 1
	Fn1248(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn973(m, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		f = i
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn1133(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1253(m, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var f, g, h, i, b, d, l, c, j, n, e int32
	f = 0
	if 65535 < uint32(l1) {
		e = f
		goto a
	}
	g = l0
	h = l0 + l2<<2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h - 4
	b = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < uint32(b) {
		e = f
		goto a
	}
	d = 2
	l = base.I32_div_s((i-b)>>(uint(d)%32), d)
	c = b + l<<(uint(d)%32)
	j = int32(*(*uint16)(unsafe.Add(k, uint32(c))))
	if l1 < j {
		g = b
		h = c
		goto b
	}
	if uint32(j) < uint32(l1) {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(k, uint32(c)+2)))
	e = n
a:
	m.StepsLeft = a
	return e
d:
	b = c + 4
	goto c
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, h, f, n, g, o, p, i, q, j, k, l, r int32
	_ = o
	d = l0 + 32
	c = l2 - l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto a
	}
	g = c
b:
	m.StepsLeft = b - 1
	o = Fn5011(m, d, g, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = g
	k = i
	l = q
d:
	if c != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	m.StepsLeft = b
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = h + c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(f) < uint32(n) {
		j = f
		k = e
		l = h
		goto d
	}
	g = f
	goto b
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, k+l+16, l1, c)
	goto f
}
func Fn1321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i int32
	m.StepsLeft = b - 1
	c = Fn4986(m, 1, 44)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f&64 == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	if l1 != 0 {
		goto d
	}
	d = 16384
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	m.StepsLeft = b - 1
	h = Fn4978(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	goto c
d:
	d = (l1 + 4095) & -4096
	goto e
}
func Fn1326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, w, x, c, n, o, y, d, e, p, q, z, r, A, f, g int32
	var h, s, t, u, i, v, j, k int32
	l = 0
	w = *(*int32)(unsafe.Add(b, _consts[36]))
	if w == l {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[37]))
	c = x
d:
	if c == 0 {
		k = l
		goto a
	}
	n = 0
	if n < c {
		goto e
	}
	o = n
f:
	y = *(*int32)(unsafe.Add(b, _consts[38]))
	d = o
	e = y
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = base.B2i32(d != p)
	if d == p {
		k = q
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	r = *(*int32)(unsafe.Add(b, uint32(z)))
	A = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if l1 == A {
		goto h
	}
i:
	d = d - 1
	e = e + 4
	goto g
a:
	m.StepsLeft = a
	return k
c:
	c = 0
	goto d
e:
	o = c
	goto f
h:
	f = 0
	if l1 == f {
		j = f
		goto b
	}
	g = r + 16
	h = l0
	s = l1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t == u {
		goto k
	}
	j = t - u
b:
	if j == 0 {
		k = q
		goto a
	}
	goto i
k:
	i = 1
	v = s - i
	if v != 0 {
		g = g + i
		h = h + i
		s = v
		goto j
	}
	j = f
	goto b
}
func Fn1377(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, b, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	b = c
a:
	if b == 0 {
		goto c
	}
	h = b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	b = e
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	h = g
	goto d
}
func Fn1378(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = e - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c
	if c == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if f != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+21)))
	if g == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+21)))
	if i == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn10608(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1426(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, i, c, d, j, g, k, l, h int32
	f = 0
	m.StepsLeft = a - 1
	e = Fn1419(m, l0, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	h = f
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto d
	}
e:
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(k)
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = d
	goto c
d:
	base.MemoryCopy(m, g, e, c)
	goto e
}
func Fn1439(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, e int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if f == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	d = i
	e = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
		h = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
		d = c
		e = 262
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn1447(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, z, c, e, d, f, j, k, l, A, n, o, p, q, r, g int32
	var s, t, u, v, B, w, h, i, x, C int32
	var D float64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch y - 5 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return z
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = c + 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = e + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	j = f & 255
	if base.B2i32(j == 32)|base.B2i32(4294967290 < uint32(f-14)) != 0 {
		e = d
		goto d
	}
	k = 1
	switch j - 43 {
	case 0:
		l = k
		goto a
	default:
	case 2:
		goto e
	}
	n = d - 1
	o = f
	p = k
f:
	q = 0
	r = o - 48
	if uint32(r) <= 9 {
		goto g
	}
	h = q
h:
	if p != 0 {
		goto i
	}
	i = h
j:
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x&64 == 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return i
b:
	D = *(*float64)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return base.I32_trunc_sat_f64_s(D)
a:
	A = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	n = d
	o = A
	p = l
	goto f
e:
	l = 0
	goto a
g:
	g = n + 1
	s = r
	t = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 10
	v = t*u - s
	B = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	w = B - 48
	if uint32(w) < uint32(u) {
		g = g + 1
		s = w
		t = v
		goto m
	}
	h = v
	goto h
i:
	i = 0 - h
	goto j
k:
	if x&128 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto o
	}
	goto l
n:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
o:
	m.StepsLeft = a
	return 0
}
func Fn1451(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, d, e int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch f - 6 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	e = c
	goto b
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4563(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = i
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn1515(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, t, u, k, J, g, h, c, l, n, K, v, w, x, o int32
	var y, z, A, L, B, N, C, i, j, D, O, E, F, P, d, p int32
	var q, r, G, H, s, Q, I, R int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	e = 1
	f = l0 + 12
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 624 {
			t = 4
			u = *(*int32)(unsafe.Add(a, uint32(f-t)))
			*(*int32)(unsafe.Add(a, uint32(f))) = e + (int32(uint32(u)>>30)^u)*1812433253
			e = e + 1
			f = f + t
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 624
	k = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == k {
		g = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = l0 + g
			if g == 908 {
				break
			}
			A = h + 8
			L = *(*int32)(unsafe.Add(a, uint32(h+1596)))
			B = *(*int32)(unsafe.Add(a, uint32(h+12)))
			N = *(*int32)(unsafe.Add(a, uint32(A)))
			C = 1
			*(*int32)(unsafe.Add(a, uint32(A))) = L ^ int32(uint32(B&2147483646|N&-2147483648)>>(uint(C)%32)) ^ (0-B&C)&-1727483681
			g = g + 4
			continue
			break
		}
		c = h + 12
		l = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			n = c - 4
			K = *(*int32)(unsafe.Add(a, uint32(n)))
			v = K & -2147483648
			w = *(*int32)(unsafe.Add(a, uint32(c-912)))
			if l != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				o = 1
				*(*int32)(unsafe.Add(a, uint32(n))) = int32(uint32(v|x&2147483646)>>(uint(o)%32)) ^ (0-x&o)&-1727483681 ^ w
				c = c + 4
				l = l + o
				continue
			}
			break
			break
		}
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		z = 1
		*(*int32)(unsafe.Add(a, uint32(n))) = int32(uint32(y&2147483646|v)>>(uint(z)%32)) ^ (0-y&z)&-1727483681 ^ w
	} else {
		i = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = l0 + i
			if i != 908 {
				D = j + 8
				O = *(*int32)(unsafe.Add(a, uint32(j+1596)))
				E = *(*int32)(unsafe.Add(a, uint32(D)))
				F = 1
				P = *(*int32)(unsafe.Add(a, uint32(j+12)))
				*(*int32)(unsafe.Add(a, uint32(D))) = O ^ (0-E&F)&-1727483681 ^ int32(uint32(P&2147483646|E&-2147483648)>>(uint(F)%32))
				i = i + 4
				continue
			}
			break
			break
		}
		d = j + 12
		p = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			q = d - 4
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			G = r & -2147483648
			H = *(*int32)(unsafe.Add(a, uint32(d-912)))
			if p != 0 {
				s = 1
				Q = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(q))) = (0-r&s)&-1727483681 ^ int32(uint32(Q&2147483646|G)>>(uint(s)%32)) ^ H
				d = d + 4
				p = p + s
				continue
			}
			break
			break
		}
		I = 1
		R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(q))) = (0-r&I)&-1727483681 ^ int32(uint32(R&2147483646|G)>>(uint(I)%32)) ^ H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
}
func Fn1517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var s, i, L, e, f, c, j, k, N, t, u, v, l, w, x, y int32
	var O, z, P, A, g, h, B, Q, C, D, R, d, n, o, p, E int32
	var F, q, S, G, T, U, r, H, I, J, K int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 624 <= uint32(s) {
		i = 0
		L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if L == i {
			e = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = l1 + e
				if e == 908 {
					break
				}
				y = f + 8
				O = *(*int32)(unsafe.Add(a, uint32(f+1596)))
				z = *(*int32)(unsafe.Add(a, uint32(f+12)))
				P = *(*int32)(unsafe.Add(a, uint32(y)))
				A = 1
				*(*int32)(unsafe.Add(a, uint32(y))) = O ^ int32(uint32(z&2147483646|P&-2147483648)>>(uint(A)%32)) ^ (0-z&A)&-1727483681
				e = e + 4
				continue
				break
			}
			c = f + 12
			j = -396
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				k = c - 4
				N = *(*int32)(unsafe.Add(a, uint32(k)))
				t = N & -2147483648
				u = *(*int32)(unsafe.Add(a, uint32(c-912)))
				if j != 0 {
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					l = 1
					*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(t|v&2147483646)>>(uint(l)%32)) ^ (0-v&l)&-1727483681 ^ u
					c = c + 4
					j = j + l
					continue
				}
				break
				break
			}
			w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			x = 1
			*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(w&2147483646|t)>>(uint(x)%32)) ^ (0-w&x)&-1727483681 ^ u
		} else {
			g = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = l1 + g
				if g != 908 {
					B = h + 8
					Q = *(*int32)(unsafe.Add(a, uint32(h+1596)))
					C = *(*int32)(unsafe.Add(a, uint32(B)))
					D = 1
					R = *(*int32)(unsafe.Add(a, uint32(h+12)))
					*(*int32)(unsafe.Add(a, uint32(B))) = Q ^ (0-C&D)&-1727483681 ^ int32(uint32(R&2147483646|C&-2147483648)>>(uint(D)%32))
					g = g + 4
					continue
				}
				break
				break
			}
			d = h + 12
			n = -396
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				o = d - 4
				p = *(*int32)(unsafe.Add(a, uint32(o)))
				E = p & -2147483648
				F = *(*int32)(unsafe.Add(a, uint32(d-912)))
				if n != 0 {
					q = 1
					S = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&q)&-1727483681 ^ int32(uint32(S&2147483646|E)>>(uint(q)%32)) ^ F
					d = d + 4
					n = n + q
					continue
				}
				break
				break
			}
			G = 1
			T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&G)&-1727483681 ^ int32(uint32(T&2147483646|E)>>(uint(G)%32)) ^ F
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = U
	} else {
		r = s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	H = *(*int32)(unsafe.Add(a, uint32(l1+r<<2)+8))
	I = int32(uint32(H)>>11) ^ H
	J = I<<7&-1658038656 ^ I
	K = J<<15&-272236544 ^ J
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(uint32(K)>>18) ^ K)
	m.StepsLeft = b
	return
}
func Fn1543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, e, h, i, f, j, k int32
	_ = j
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 32 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1699(m, l0+d, 8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	i = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if i&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = f
	m.StepsLeft = a - 1
	j = Fn4551(m, l1, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = d + 8
	goto b
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	f = 6
	goto e
}
func Fn1680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, d, j, e, k int32
	var l int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 1 {
		l = *(*int64)(unsafe.Add(a, uint32(l1-8)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	c = Fn1693(m, 9385348)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9385348
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	d = Fn4501(m, i+44, 8540473, 8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		e = j
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	m.StepsLeft = b
	return
}
func Fn1690(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q int32
	_ = p
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	h = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a - 1
	j = Fn4385(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn4533(m, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn4551(m, o, c)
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
	m.StepsLeft = a - 1
	Fn670(m)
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
func Fn1696(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, c, l, e, f, g, h, i, j, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn4364(m, c, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	h = c - 4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	goto c
d:
	base.MemoryCopy(m, i, g, j)
	goto e
}
func Fn1773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, p, c, q, Y, G, j, r, Z, aa, k, s, ab, ac, l, H int32
	var d, I, J, ad, K, L, e, f, t, ae, N, n, u, af, ag, o int32
	var v, ah, ai, g, w, x, O, aj, ak, y, z, P, al, am, A, Q int32
	var i, R, an, B, C, S, ao, ap, D, E, T, aq, ar, F, U, V int32
	var W, X int32
	h = l0 + 32
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(c) < uint32(p) {
		goto l
	}
	q = c
m:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	G = Y & 4
	if G != 0 {
		goto n
	}
	k = c
	s = c*24 + 8
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == q {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab+s))))
	if ac != 0 {
		l = k
		goto d
	}
	k = k + 1
	s = s + 24
	goto o
p:
	m.StepsLeft = a
	return X
b:
	if d == 0 {
		goto q
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if I == 12 {
		goto r
	}
	K = d
	L = I
s:
	if L&255 == 0 {
		goto t
	}
	X = K
u:
	goto p
l:
	q = p
	goto m
a:
	d = 0
	goto b
d:
	if uint32(p) <= uint32(l) {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if G != 0 {
		goto v
	}
	d = H + l*24
	goto b
n:
	j = c
	r = c<<4 | 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == q {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+r))))
	if aa != 0 {
		l = j
		goto d
	}
	j = j + 1
	r = r + 16
	goto w
v:
	d = H + l<<4
	goto b
q:
	m.StepsLeft = a
	return 0
r:
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(J)+8)))
	K = J
	L = ad
	goto s
t:
	if l1 != 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(i) < uint32(R) {
		goto y
	}
	U = -1
z:
	V = U
A:
	W = 0
	if V == W {
		goto k
	}
	X = W
	goto u
x:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(f) < uint32(e) {
		goto B
	}
	t = f
C:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	N = ae & 4
	if N != 0 {
		goto D
	}
	o = f
	v = f*24 + 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == t {
		goto c
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+v))))
	if ai != 0 {
		g = o
		goto e
	}
	o = o + 1
	v = v + 24
	goto E
f:
	V = Q
	goto A
B:
	t = e
	goto C
c:
	Q = -1
	goto f
e:
	if uint32(e) <= uint32(g) {
		goto c
	}
	if N != 0 {
		goto F
	}
	y = g
	z = g*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == e-1 {
		goto g
	}
	P = y + 1
	al = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al+z))))
	if am == 0 {
		y = P
		z = z + 24
		goto G
	}
	A = P
h:
	*(*int32)(unsafe.Add(b, uint32(h))) = A
	Q = 0
	goto f
D:
	n = f
	u = f<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == t {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af+u))))
	if ag != 0 {
		g = n
		goto e
	}
	n = n + 1
	u = u + 16
	goto H
g:
	A = e
	goto h
F:
	w = g
	x = g<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == e-1 {
		goto g
	}
	O = w + 1
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj+x))))
	if ak == 0 {
		w = O
		x = x + 16
		goto I
	}
	A = O
	goto h
y:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if an&4 != 0 {
		goto J
	}
	D = i
	E = i*24 - 16
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto i
	}
	T = D - 1
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aq+E))))
	if ar == 0 {
		D = T
		E = E - 24
		goto K
	}
	F = T
j:
	*(*int32)(unsafe.Add(b, uint32(h))) = F
	U = 0
	goto z
i:
	F = R
	goto j
J:
	B = i
	C = i<<4 - 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto i
	}
	S = B - 1
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao+C))))
	if ap == 0 {
		B = S
		C = C - 16
		goto L
	}
	F = S
	goto j
}
func Fn1777(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, g, u, h, i, v, j, k, l, n, w, x, y, c, o int32
	var p, q, z, e, r, A, d, B, s int32
	var C int64
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto c
	}
	i = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((v-7)&255) < 2 {
		goto d
	}
	j = 1
	k = 9
	l = i
	n = 6
e:
	m.StepsLeft = b - 1
	Fn672(m, k, j, 0, n, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	x = Fn1771(m, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1773(m, x, 1)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&65280 == 0 {
		d = c
		goto b
	}
	if o&255 == 10 {
		goto g
	}
	e = c
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	d = e
b:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	s = B
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
c:
	g = 1
	m.StepsLeft = b - 1
	Fn671(m, g, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		h = 0
		j = h
		k = f
		l = 0
		n = h
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	s = 2
	goto i
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if z == 0 {
		d = q
		goto b
	}
	e = q
	goto h
}
func Fn1830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l1))) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	return
}
func Fn1867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, d, c, e, p, q, f, r, g, h, i, j, s, k, l int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 0
	c = o
	e = n
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, _consts[40]))
	q = *(*int32)(unsafe.Add(b, uint32(p+d)))
	m.StepsLeft = a - 1
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	h = 24
	i = e + h
	j = c + h
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c+32))))
	if s != 0 {
		d = d + 4
		c = j
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	l = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a
	return base.B2i32(uint32(l) < uint32(k)) - base.B2i32(uint32(k) < uint32(l))
b:
	m.StepsLeft = a
	return 0
c:
	if f <= 0 {
		goto d
	}
	g = 1
e:
	m.StepsLeft = a
	return g
d:
	g = -1
	goto e
}
func Fn1892(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1893(m, l0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if e&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn1903(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, g, k, x, y, l, n, z, d, A, B, C, o, p, D int32
	var e, E, F, q, r, G, H, f, h, I, s, J, t, u, i, j int32
	var K, v int32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if w&64 != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+184))
	q = *(*int32)(unsafe.Add(a, uint32(F+(l1-l0-32)>>2)))
	if q != 0 {
		j = q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(r)+108))
	H = *(*int32)(unsafe.Add(a, uint32(r)+104))
	f = H
	h = G * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if I != 0 {
		goto m
	}
c:
	t = 24
	f = f + t
	h = h - t
	goto k
d:
	m.StepsLeft = b
	return v
e:
	v = 0
	goto d
b:
	K = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if K&33554431 != 0 {
		v = j
		goto d
	}
	goto e
f:
	if i == 0 {
		goto e
	}
	j = i
	goto b
j:
	c = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = (l1 - c - 32) >> 4
	if g < 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if x <= g {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+184))
	l = *(*int32)(unsafe.Add(a, uint32(y+g<<2)))
	if l == 0 {
		p = c
		goto h
	}
	e = l
a:
	i = e
	goto f
h:
	m.StepsLeft = b - 1
	D = Fn4370(m, p, l1)
	a = m.M
	b = m.StepsLeft
	e = D
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+184))
	o = *(*int32)(unsafe.Add(a, uint32(C+(l1-d-32)>>2)))
	if o != 0 {
		e = o
		goto a
	}
	p = d
	goto h
g:
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z < n {
		e = n
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4373(m, c)
	a = m.M
	b = m.StepsLeft
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if A&64 != 0 {
		c = d
		goto n
	}
	goto o
p:
	i = u
	goto f
i:
	goto p
l:
	u = 0
	goto i
m:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J == l1-l0 {
		u = s
		goto i
	}
	goto c
	goto c
}
func Fn1928(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, h, i, f, c, j, k, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if h&64 != 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		f = i - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = f
		if f != 0 {
		} else {
			m.StepsLeft = b - 1
			Fn10608(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if j&64 != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			g = k - 1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.StepsLeft = b - 1
				Fn10608(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn1929(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, h, i, f, j, c, k, l, g, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
}
func Fn1965(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, e, f, g int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 19
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	f = Fn709(m, e, 8607215, a)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return
	}
	if f != -1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	} else {
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn1986(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn1982(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if g&2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if i&2 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	goto c
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = 3
	*(*int32)(unsafe.Add(a, uint32(e+f<<(uint(b)%32)))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = c<<10&12288 | c&b
	*(*uint16)(unsafe.Add(a, uint32(g+h<<(uint(b)%32))+4)) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(j+k<<(uint(b)%32))+6)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n + d
	return d
}
func Fn1999(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, n, o, e, f, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn4500(m, i+44, 8462327, 17)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = 0
	m.StepsLeft = a - 1
	Fn3205(m, j, l0+8, l, c, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o == 4 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e < 0 {
		goto d
	}
	f = e
e:
	g = f
	goto c
d:
	f = -1
	goto e
}
func Fn2005(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, e, k, l int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+136))
	m.StepsLeft = a - 1
	g = Fn4562(m, f, base.I32_rotl(l0, int32(29)))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+136))
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+136))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	if k&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+136)) = 0
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn2011(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, d, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if c != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2018(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, uint32(c-40)))
	h = *(*int32)(unsafe.Add(a, uint32(c-36)))
	e = *(*int32)(unsafe.Add(a, uint32(c-32)))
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
func Fn2024(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k int32
	_ = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if d&65280 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	g = Fn506(m, f, 8472518, 0)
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
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	goto d
}
func Fn2027(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k, l int32
	_ = j
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c-24))))
	if g == 1 {
		goto e
	}
a:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c-23))))
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	j = Fn506(m, i, 8472549, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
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
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2004(m, d, c-56)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if d != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn2032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, k, f, g, l, c, n, o, h, d, p, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if f == 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	c = l
a:
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(c) <= 4 {
		goto c
	}
	h = 8481039
d:
	m.StepsLeft = b - 1
	d = Fn269(m, n, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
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
e:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[43])))
	h = o
	goto d
}
func Fn2035(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, c, F, l, h, G, n, o, p, q, H, r, I, J, s int32
	var i, K, d, e, t, L, j, u, v, N, w, O, x, y, f, g int32
	var z, k, A, B int32
	var P, Q, C int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (D-int32(uint32(E^-1)>>30)&1)<<4+104)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 56
	base.MemoryFill(m, c, int32(0), l)
	h = c + l
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = c + 88
	q = o << 4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if H&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I+r)))
	s = J
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 1 {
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
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	d = i
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	L = *(*int32)(unsafe.Add(a, uint32(d+t)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	O = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = O
	x = 16
	y = d + x
	if y != i+q {
		d = y
		e = e + x
		goto g
	}
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	goto i
}
func Fn2037(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, i, e, f, j, k, l, n int32
	d = l0 - 56
	m.StepsLeft = a - 1
	Fn2005(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l0-40)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = i - 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	f = c + 8
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4630(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4360(m, l0)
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
	m.StepsLeft = a - 1
	Fn4369(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2046(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	f := m.M
	var i, b, c, d, e, g, h int32
	i = *(*int32)(unsafe.Add(f, uint32(l1)+8))
	if i != l0 {
		*(*int32)(unsafe.Add(f, uint32(l1)+8)) = l0
		b = 8388608
		c = 24
		d = 1
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c != 0 {
				if l0&d != 0 {
					g = b
				} else {
					g = 0
				}
				h = 1
				b = int32(uint32(b) >> (uint(h) % 32))
				c = c - 1
				d = d << (uint(h) % 32)
				e = g | e
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(f, uint32(l1)+4)) = e
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, k, i, c, d, e, f, g, l, n, j int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h != k {
		j = -1
	} else {
		i = 16
		c = l0 + i
		d = l1 + i
		e = 0
		f = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if f == 0 {
				j = e
				break
			}
			g = 1
			l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			c = c + g
			d = d + g
			e = e | (l ^ n)
			f = f - g
			continue
			break
		}
	}
	m.StepsLeft = a
	return j
}
func Fn2065(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, e, o, p, q, r, s, h, t, i, u, j, b, k, f int32
	var v, w, x, y, g, z, l int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 60 {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p != 36 {
		b = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if q != 50 {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if r != 121 {
		b = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if s != 36 {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if 9 < uint32((h-48)&255) {
		b = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	i = t - 48
	if 9 < uint32(i&255) {
		b = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if u != 36 {
		b = d
		goto a
	}
	j = i&255 + (h*10+32)&254
	*(*int32)(unsafe.Add(a, uint32(e+12))) = j
	b = base.B2i32(uint32(j-4) < 28)
a:
	if b != 0 {
		goto c
	}
	l = 1
d:
	m.G0 = e + 16
	m.StepsLeft = c
	return l
c:
	k = 12
	if l1 == 0 {
		g = k
		goto b
	}
	m.StepsLeft = c - 1
	f = Fn4501(m, l1, 8405021, 4)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		g = k
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if v == 4 {
		goto e
	}
	m.StepsLeft = c - 1
	x = Fn4660(m, f, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	g = x
b:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.B2i32(z != g)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w
	goto b
f:
	m.StepsLeft = c
	return 0
}
func Fn2071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, g, l, n, d, h, o, i, p, j, q, r, f int32
	m.StepsLeft = a - 1
	c = Fn2070(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		f = l1
		goto b
	}
	e = 0
	if c == e {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn4503(m, 12710316, c)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		d = e
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if l != 13 {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	d = n
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	i = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto d
	}
	if h&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	if d == 0 {
		f = l1
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if j != 0 {
		goto g
	}
e:
	f = d
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
g:
	m.StepsLeft = a - 1
	q = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = l1
		goto b
	}
	goto e
	goto e
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	l := m.M
	var i, j, a, c, d, e, f, g, k, h int32
	i = l1 + l2
	if uint32(i) < uint32(l1) {
		j = l1
	} else {
		j = i
	}
	c = l1
	e = l2 - 1
	g = 0
	a = c
	d = e
	f = g
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a != j {
			k = int32(*(*uint8)(unsafe.Add(l, uint32(l0+int32(uint32(a)>>3)))))
			h = 1
			c = a + h
			e = d - h
			g = int32(int64(int32(uint32(k)>>(uint((a^-1)&7)%32))&h<<(uint(d)%32)) + int64(f))
			a = c
			d = e
			f = g
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return f
}
func Fn2132(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, c, k, f, l, g int32
	if l0 == 0 {
		goto b
	}
	c = l0
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+84)))
	if k&64 == 0 {
		goto d
	}
	g = c
e:
	m.StepsLeft = a
	return g
b:
	d = 0
	m.StepsLeft = a - 1
	Fn10345(m, d, 8192, 8596215, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[44]))
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	c = j
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn4472(m, 8594533, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565499, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f
	goto e
}
func Fn2145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	h := m.M
	var c, a, d, e, i, f, j, g int32
	c = l0 + l1
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = a + l1
		if d == 0 {
			break
		}
		e = 1
		i = int32(*(*uint8)(unsafe.Add(h, uint32(a+c-e))))
		f = i - 9
		if base.B2i32(23 < uint32(f))|base.B2i32(e<<(uint(f)%32)&8388639 == 0) != 0 {
			break
		}
		a = a - 1
		continue
		break
	}
	if a != 0 {
		j = 0
		*(*uint8)(unsafe.Add(h, uint32(a+c))) = uint8(j)
		g = d
	} else {
		g = l1
	}
	m.StepsLeft = b
	return g
}
func Fn2153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, g, f, c int32
	if uint32(l1) < 2 {
		c = l1
	} else {
		b = l0 + l1
		d = b - 1
		e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if 9 < uint32((e-48)&255) {
			c = l1
		} else {
			g = int32(*(*int8)(unsafe.Add(a, uint32(b-2))))
			if 0 <= g {
				c = l1
			} else {
				f = 39
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(e)
				c = l1 + 2
			}
		}
	}
	return c
}
func Fn2211(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, k, h, l, n, o, g, i, p, q, e, r, s, t int32
	var d int32
	c = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if j == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		d = c
		goto a
	}
	if l0 == 0 {
		goto c
	}
	h = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l != 0 {
		g = h
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if n != 0 {
		g = h
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = base.B2i32(o != 0)
b:
	i = g
d:
	if i != 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+4))
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	e = q
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(p) <= uint32(e) {
		d = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r != 58 {
		e = e + 1
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn2212(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	d = s
a:
	m.StepsLeft = a
	return d
c:
	i = 0
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn2233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, b, j int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch c - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b)
	goto e
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = g + (h*10 + i*100)
	goto a
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = e + f*10
	goto a
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = d
	goto a
}
func Fn2256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, e, c, h, d, i, j, f int32
	if uint32(l2) <= uint32(l1) {
		f = l2
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if g != 58 {
		goto b
	}
	e = l1 + 1
	c = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l2) {
		goto d
	}
	d = l2
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(i)+40)) = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(j)+44)) = d
	f = d
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return l1
f:
	c = c + 1
	goto c
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32((h-48)&255) <= 9 {
		goto f
	}
	d = c
	goto e
}
func Fn2341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) < uint32(b) {
		c = l1 + 1
		if uint32(c) < uint32(b) {
			d = (b - c) << 2
			if d != 0 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)))
				f = 2
				base.MemoryCopy(m, e+l1<<(uint(f)%32), e+c<<(uint(f)%32), d)
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			g = h - 1
		} else {
			g = l1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	} else {
	}
	return
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, g, k, l, n, c int32
	if l0 == 0 {
		goto c
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		c = 9
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	e = Fn2326(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	f = Fn2327(m, e, (i*l1+3)&-4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn2333(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	m.StepsLeft = a - 1
	l = Fn2334(m, g, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 3
a:
	m.StepsLeft = a
	return 0
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) {
	a := m.StepsLeft
	f := m.M
	var d, g, h int32
	var b, c, e int64
	d = l0 + l1 - 1
	b = l3
	c = 0 - l3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if base.B2i32(uint64(l2+c) < uint64(l4))|base.B2i32(uint64(l5) <= uint64(b)) != 0 {
			break
		}
		e = b + l4
		if base.B2i32(uint64(l5+c) <= uint64(b+(l4-l5)))&base.B2i32(uint64(l5) <= uint64(e)) != 0 {
			break
		}
		g = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
		h = g - 1
		*(*uint8)(unsafe.Add(f, uint32(d))) = uint8(h)
		b = e
		c = c - l4
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, q, h, i, j, b, k, l, r, n, o, p, d int32
	e = 254
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		d = e
		goto a
	}
	if uint32(l3) < 65536 {
		goto b
	}
	if uint32(l2) < uint32(f+4) {
		d = e
		goto a
	}
	c = int32(uint32(l3-65536)>>10) | 55296
	if l0 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	i = int32(uint32(c) >> 8)
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	b = l3&1023 | 56320
	k = 4
e:
	if l0 != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b)
	o = int32(uint32(b) >> 8)
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	d = k
a:
	return base.I32_extend8_s(d)
b:
	b = l3
	k = 2
	goto e
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	q = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(q)
	i = c
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	r = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(r)
	o = b
	goto g
}
func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, g, d, e, f int32
	b = l2
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		g = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
		e = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
		e = int32(uint32(b) >> 8)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	return
}
func Fn2544(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	b := m.M
	var a, d, f, g, e int32
	var h, i int64
	a = l0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(l1) < uint32(a) {
			d = a - 8
			f = int32(*(*uint8)(unsafe.Add(b, uint32(a-4))))
			g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
			if uint32(f) <= uint32(g) {
				a = d
				continue
			}
			h = *(*int64)(unsafe.Add(b, uint32(a)))
			i = *(*int64)(unsafe.Add(b, uint32(d)))
			*(*int64)(unsafe.Add(b, uint32(a))) = i
			*(*int64)(unsafe.Add(b, uint32(d))) = h
			if uint32(a) < uint32(l0) {
				e = a + 8
			} else {
				e = d
			}
			a = e
			continue
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, d, g, e, j, k, h, l, n, o, p, c int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = i - f
	g = d << 1
	if l2 == f {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn2323(m, f, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = Fn2325(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + g
	m.StepsLeft = a
	return c + d
c:
	m.StepsLeft = a - 1
	e = Fn2322(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if d == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, e, k, d)
	c = e
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn2576(m *base.Module, l0 int32) {
	b := m.StepsLeft
	c := m.M
	var e, f, a, d, k, g, h, i, j int32
	e = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	a = e
	d = e
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		if uint32(d) < uint32(k) {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(d+f))))
			h = g - 9
			i = 0
			if base.B2i32(23 < uint32(h))|base.B2i32(int32(1)<<(uint(h)%32)&8388635 == i) == i {
				*(*uint8)(unsafe.Add(c, uint32(a+f))) = uint8(g)
				j = a + 1
			} else {
				j = a
			}
			a = j
			d = d + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
	m.StepsLeft = b
	return
}
func Fn2577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, b, e, g, f, i, j, k, h int32
	d = l1
	b = l0
	e = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if g == 0 {
		h = b
		goto a
	}
	f = 1
	i = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(c, uint32(g)+uint32(_consts[45]))))
	k = int32(*(*uint8)(unsafe.Add(c, uint32(i)+uint32(_consts[45]))))
	if j == k {
		d = d + f
		b = b + f
		e = e - f
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return h
c:
	h = l0 + l2
	goto a
}
func Fn2587(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e, p, q int32
	_, _, _ = f, g, k
	f = 12710548
	c = *(*int32)(unsafe.Add(b, _consts[46]))
	if c != 0 {
		goto b
	}
	d = 0
c:
	*(*int32)(unsafe.Add(b, _consts[46])) = d
	k = 12710552
	l = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	n = Fn2557(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[47])) = n
	e = *(*int32)(unsafe.Add(b, _consts[48]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn2336(m, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2325(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	p = Fn2325(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[48])) = p
	goto e
}
func Fn2618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, n, d, o, e, p, q, r, c int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch f - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		c = 0
	}
b:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	d = Fn2649(m, 8614381, 1, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2620(m, l0+4, l1)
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
	q = Fn2649(m, 8614305, 1, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	l = Fn2619(m, k, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn2649(m, g, h, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, j, k, l, n, f, o, p, q, g int32
	c = l1 + 1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(h) < uint32(c) {
		goto a
	}
	f = e
b:
	if l1 != 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(g)
	m.StepsLeft = b
	return g
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	j = Fn2571(m, d, i, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = n
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 2
c:
	base.MemoryCopy(m, f, l0, l1)
	goto d
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, z, A, g, o, p, q, h, r, e, B, c, s, C, t int32
	var u, D, v, E, F, i int32
	var j, w, x, k, y, l, d, G int64
	n = l2 + l4<<3
	j = 0
	if uint32(l1) <= uint32(l0) {
		goto f
	}
	f = l0 + 1
	if uint32(l1) <= uint32(f) {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z != 48 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A|32 != 120 {
		goto g
	}
	g = l0 + 2
	w = 16
	o = 10324816
h:
	p = 20
	if uint32(l1) <= uint32(g) {
		c = p
		d = j
		goto a
	}
	q = g
	h = p
	r = o
	x = w
i:
	e = q
	k = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(e) {
		c = h
		d = k
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	y = int64(*(*uint8)(unsafe.Add(b, uint32(r+B))))
	if y == 255 {
		goto k
	}
	l = x*k + y
	if uint64(l) < 4294967296 {
		e = e + 1
		k = l
		goto j
	}
	c = h
	d = l
a:
	*(*int64)(unsafe.Add(b, uint32(n))) = d
	switch c {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	m.StepsLeft = a - 1
	u = Fn2596(m, l0, 7)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if u != 0 {
		i = u
		goto d
	}
l:
	G = *(*int64)(unsafe.Add(b, uint32(n)))
	if uint64(G) < 256 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn2596(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if v != 0 {
		i = v
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(l3)))
	if F == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l4
e:
	i = 0
d:
	m.StepsLeft = a
	return i
m:
	m.StepsLeft = a - 1
	s = Fn2596(m, l0, 6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if s != 0 {
		goto n
	}
	t = 12
o:
	m.StepsLeft = a
	return t
f:
	c = 1
	d = j
	goto a
c:
	q = l0
	h = 0
	r = 10324560
	x = 10
	goto i
g:
	g = f
	w = 8
	o = 10333632
	goto h
k:
	c = 1
	d = 0
	goto a
b:
	m.StepsLeft = a
	return 0
n:
	t = s
	goto o
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		base.MemoryCopy(m, e, g, c)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(f)
	m.StepsLeft = b
	return f
}
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) == c {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != 0 {
		goto c
	}
	f = l1
d:
	m.StepsLeft = b - 1
	n = Fn5011(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = f
	j = h
	k = p
f:
	if l1 != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = g + l1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(e) < uint32(l) {
		i = e
		j = d
		k = g
		goto f
	}
	f = e
	goto d
e:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, j+k+16, l0, l1)
	goto h
}
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, h, f, i, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e != 0 {
		goto a
	}
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	m.StepsLeft = b
	return 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(i)
	g = 262
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, f, e, c)
	goto e
}
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, h, f, i, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e != 0 {
		goto a
	}
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	m.StepsLeft = b
	return 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(i)
	g = 262
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, f, e, c)
	goto e
}
func Fn2661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, h, d, t, i, j, u, c, e, f, g, k, l, v, w int32
	var x, y, z, n, o, p, A, q int32
	if l1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	d = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l0 + j
	e = u
	f = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + j + f
	if e == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = e - 1
	if base.B2i32(k != 37)|base.B2i32(uint32(l) < 2) != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	w = Fn10496(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	y = Fn10496(m, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn846(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	n = c + 2
	o = e - 3
g:
	p = 1
	c = n + p
	e = o
	f = f + p
	goto e
b:
	m.StepsLeft = b
	return q
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&64 != 0 {
		q = l0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	m.StepsLeft = b
	return l0
d:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	q = d
	goto b
f:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(k)
	n = c
	o = l
	goto g
}
func Fn2674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, l, n, d, e int32
	var o int64
	_ = i
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
b:
	if l0 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4648(m, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = o
f:
	n = *(*int32)(unsafe.Add(b, _consts[13]))
	if n != 0 {
		goto g
	}
	d = 0
h:
	e = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn4647(m, l1)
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
e:
	m.StepsLeft = a - 1
	i = Fn773(m, c, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto f
g:
	d = -1
	goto h
}
func Fn2755(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, d int32
	var e int64
	_, _ = f, i
	m.StepsLeft = a - 1
	f = Fn2557(m, 12710816, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.MemoryFill(m, int32(12710816), int32(0), int32(40))
	m.StepsLeft = a - 1
	Fn2587(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, _consts[46])) = e
	*(*int64)(unsafe.Add(b, _consts[49])) = e
	c = 0
	*(*int32)(unsafe.Add(b, _consts[48])) = c
	m.StepsLeft = a - 1
	i = Fn2357(m, 12710528, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(b, _consts[50])) = 0
		d = 0
		*(*int32)(unsafe.Add(b, _consts[51])) = d
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, l, d int32
	c = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(c)
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn3135(m, l0, l1, 511, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		d = c
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 9 < uint32((g-48)&255) {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if 9 < uint32((h-48)&255) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if 9 < uint32((i-48)&255) {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if j != 32 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn10580(m, l1, 0, 10)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
c:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn2807(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, e, j, k int32
	var l, n, f float64
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 1 {
		goto b
	}
	e = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if j == 5 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn4670(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = n
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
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
c:
	l = *(*float64)(unsafe.Add(b, uint32(e)))
	f = l
	goto d
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, j, k, l, e, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if j == l2 {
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
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	if l2 != 9 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	e = Fn4575(m, 12620148, l)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	f = o
f:
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	f = 0
	goto f
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, p, c, d, j, k, l, f, q, n, r, e, g, h, s, t int32
	var o int32
	i = 0
	p = m.G0
	c = p - 1024
	m.G0 = c
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto b
	}
	n = i
c:
	m.G0 = c + 1024
	m.StepsLeft = a
	return n
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = r
	g = c
	h = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	d = f + d
	goto a
b:
	j = 1024
	k = l2 - d
	if uint32(j) <= uint32(k) {
		goto g
	}
	l = k
h:
	m.StepsLeft = a - 1
	f = Fn3126(m, l1, c, l)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	if f != 0 {
		goto d
	}
	n = -1
	goto c
g:
	l = j
	goto h
i:
	m.StepsLeft = a
	return 0
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = *(*int32)(unsafe.Add(b, uint32((s^e)&255<<2)+uint32(_consts[52])))
	o = 1
	e = t ^ int32(uint32(e)>>8)
	g = g + o
	h = h - o
	goto e
}
func Fn2837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, e, i, d, j, k, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn10580(m, h, c+12, 10)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l1)))
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = j + (k - d)
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
	} else {
	}
	m.G0 = c + 16
	if 2147483646 < uint32(e) {
		f = -1
	} else {
		f = e
	}
	m.StepsLeft = a
	return f
}
func Fn2857(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[54]))
	h = *(*int32)(unsafe.Add(a, _consts[55]))
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	m.StepsLeft = b
	return
}
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, g, d, i, j, k, e, f int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	g = -1
	m.StepsLeft = a - 1
	d = Fn10547(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == -1 {
		f = g
		goto b
	}
	if 0 < l1 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	f = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	m.StepsLeft = a - 1
	j = Fn1306(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(l3) <= uint32(e) {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = e + 1
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(d)
	goto f
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, d, e, f, g int32
	_ = j
	h = l1
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(h)
	if 0 < l0 {
		goto a
	}
b:
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(l3) <= uint32(d) {
		g = -1
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	f = e
e:
	g = f & 255
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a - 1
	j = Fn1306(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	f = l
	goto e
}
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, f, c, g, d, e, h, i int32
	m.StepsLeft = a - 1
	b = Fn2860(m, l0, l1, l2, l3)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2860(m, l0, l1, l2, l3)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == -1 {
		goto b
	}
	d = b<<8&65280 | c&255 - 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d - 1
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn2860(m, l0, l1, l2, l3)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		d = e
		goto c
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, h, i, j, k, c, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	if h == 4 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4660(m, l0, 0)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
c:
	e = 16711935
	if l2 != 0 {
		goto d
	}
	f = c
e:
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = f
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	i = *(*int32)(unsafe.Add(d, uint32(l0)))
	c = i
	goto c
b:
	m.StepsLeft = a
	return
d:
	f = int32(uint32(base.I32_rotr(c, int32(24))&e|base.I32_rotr(c&e, int32(8))) >> (uint(32-l1<<3) % 32))
	goto e
f:
	base.MemoryCopy(m, l3, b+12, l1)
	goto g
}
func Fn2898(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, f, l, n, d, o, g, h, i, p, q, c int32
	j = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	e = Fn85(m, l0, 0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	f = 0
	l = *(*int32)(unsafe.Add(b, _consts[57]))
	n = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	d = Fn86(m, l0, f, l, n)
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
	g = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if g != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	i = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(i)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = q
	c = i
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if h != 0 {
		c = h
		goto b
	}
	goto c
	goto c
}
func Fn2935(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, d, f, g, l, n, o int32
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8557878
	*(*int32)(unsafe.Add(b, uint32(c))) = 8408748
	m.StepsLeft = a - 1
	Fn1396(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 16
	m.G0 = c + e
	k = m.G0
	d = k - e
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn325(m, 8519024, 13)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto b
	}
	g = 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = 8511227
	m.StepsLeft = a - 1
	Fn1396(m, 2, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1449(m, l0)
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
b:
	g = f + e
	goto c
}
func Fn2949(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, h, i, c, j, k int32
	_ = g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[59]))
	if d == 0 {
		goto b
	}
	c = d
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = k + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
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
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn1369(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[30]))
	c = i
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn2974(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, d, k, f, l, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		m.StepsLeft = b - 1
		Fn670(m)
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
	j = m.G0
	e = 16
	d = j - e
	m.G0 = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(k)
	m.StepsLeft = b - 1
	f = Fn323(m, 8519174, 12, d+15)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	m.G0 = d + e
	if f != 0 {
		g = f
	} else {
		g = l
	}
	if n != 0 {
		c = g
	} else {
		c = 0
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn3025(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, n, i, j, o, k, l int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(l1 == c)|d&16 != 0 {
		e = d & 4
	} else {
		e = c
	}
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		if f != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(f)+56))
			if g < 0 {
				*(*int32)(unsafe.Add(a, _consts[20])) = 8
				h = -1
			} else {
				h = g
			}
			i = h
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			i = n
		}
		m.StepsLeft = b - 1
		j = Fn10416(m, i, l0+32)
		a = m.M
		b = m.StepsLeft
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if j != 0 {
			k = 0
		} else {
			k = 4
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o&-5 | k
		l = j
	} else {
		l = c
	}
	m.StepsLeft = b
	return l
}
func Fn3026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, f, g, h, d, j, k int32
	m.StepsLeft = b - 1
	c = Fn4964(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	base.MemoryFill(m, c+16, e, int32(160))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738371
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f < e {
		goto b
	}
	g = f
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	m.StepsLeft = b - 1
	d = Fn3118(m, 12485836, c, h, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(d)+84))
		*(*int32)(unsafe.Add(a, uint32(d)+84)) = k | 1
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[20])) = 8
	g = -1
	goto c
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, q, r, s, d, g, t, e, h, u, f, c int32
	var i, v, w, x, y, z, j int32
	_, _ = u, z
	if l3&4096 != 0 {
		goto d
	}
	if l3&1024 == 0 {
		goto e
	}
f:
	s = m.G0
	d = s - 16
	m.G0 = d
	m.StepsLeft = a - 1
	g = Fn10440(m, l1, d+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	if g == -1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	e = Fn10436(m, g, t, 67117060)
	b = m.M
	a = m.StepsLeft
	if e == -1 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn10437(m, e)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		f = h
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn10426(m, e)
	b = m.M
	a = m.StepsLeft
	f = 0
a:
	c = f
h:
	m.G0 = d + 16
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3118(m, 10372420, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if i != 0 {
		j = i
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn10608(m, x)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn10608(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn10426(m, w)
	b = m.M
	a = m.StepsLeft
b:
	j = 0
i:
	m.StepsLeft = a
	return j
d:
	k = 9406352
	l = *(*int32)(unsafe.Add(b, _consts[60]))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, k, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return o
	}
c:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	q = Fn1424(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[20])) = 44
	c = 0
	goto h
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, f, g, h, j, d int32
	e = -1
	if l2 != 4097 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn10410(m, i)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto b
	}
	f = c + 9
	m.StepsLeft = a - 1
	g = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	if 4095 < uint32(g) {
		d = e
		goto a
	}
	h = g + 1
	if h != 0 {
		goto c
	}
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[62]))) = uint8(j)
	d = 4097
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, l1, f, h)
	goto d
}
func Fn3048(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, f, i, j, k, l, n, o int32
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	f = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4930(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = g
	goto c
d:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, l, e, f, n, g, o int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l6
	m.StepsLeft = a - 1
	i = Fn4446(m, 0, l5, l6)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if d != 0 {
		goto b
	}
	e = 8508221
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	Fn3055(m, e, g, l1, l2, l3, l4, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	e = l
	goto c
d:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = n
	goto e
}
func Fn3061(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, g, f, h, i, j, k, l, n int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	f = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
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
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn3064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn794(m, h, i, 8438180, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if e&65280 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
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
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	goto d
}
func Fn3065(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[64]))
	if c == e {
		goto b
	}
c:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if f != 0 {
		goto d
	}
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if h != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[64])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4647(m, c+8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4647(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn3162(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto i
}
func Fn3110(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, c, d, j, f, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn10384(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(k)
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
	base.MemoryCopy(m, f, e, c)
	goto d
}
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, e, f, j, k, l, d, n, g, o, p int32
	_ = j
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h == 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i == 0 {
		d = c
		goto a
	}
	e = 0
	if l1 != 0 {
		goto c
	}
	f = 1
d:
	m.StepsLeft = a - 1
	j = Fn3123(m, l0, e, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = l
a:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = n & 2147483647
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	o = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a
	return o
c:
	f = 2
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, k, l, n, o, e, p, f int32
	c = 0
	if l2 == c {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn3131(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
e:
	if e == 0 {
		f = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p | -2147483648
	f = e
a:
	m.StepsLeft = a
	return f
c:
	d = 0
	m.StepsLeft = a - 1
	Fn3058(m, l0, d, 8, d, 13, 8557290, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	k = Fn3123(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
	goto e
}
func Fn3152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, c, q, d, e, g, r, h, i, j, k, s, t, l, u int32
	var v, n, o int32
	p = m.G0
	f = 16
	c = p - f
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = l0 + f
	e = q
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	r = Fn10485(m, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto d
	}
e:
	i = 1
	d = d + i
	e = e - i
	goto b
f:
	if j != -1 {
		goto g
	}
	o = -1
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return o
a:
	goto f
c:
	j = 0
	goto a
d:
	h = g - 43
	if base.B2i32(3 < uint32(h))|base.B2i32(h == 1) != 0 {
		j = -1
		goto a
	}
	goto e
g:
	k = *(*int32)(unsafe.Add(b, _consts[65]))
	if k == 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	u = Fn4536(m, l, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto k
	}
	if u != 0 {
		goto l
	}
	n = -1
m:
	o = n
	goto h
i:
	m.StepsLeft = a - 1
	Fn3153(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, _consts[65]))
		l = t
		goto j
	}
k:
	m.StepsLeft = a
	return 0
l:
	n = 0
	goto m
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, g, d, j, k, h, l, n, o, e int32
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	base.MemoryFill(m, l2, f, int32(144))
	g = -1
	m.StepsLeft = a - 1
	d = Fn3155(m, l0, c+12, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	h = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if h == 0 {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	n = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn3191(m *base.Module) int32 {
	a := m.M
	var d, c, g, l, e, n, h, o, p, q, r, b, s, i, j, k int32
	var t, f int32
	d = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	if c == d {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == 1 {
		k = g
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 1 {
		b = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if o&252 != 204 {
		b = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[66]))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	b = r
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 1 {
	case 0:
		k = b
		goto b
	case 1:
		goto d
	default:
		f = d
	}
a:
	return f
b:
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = t + 16
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto e
	}
	j = 8496529
f:
	return j
e:
	j = i + 16
	goto f
}
func Fn3202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, e, b, h, f, d, i, j, k int32
	var l int64
	g = m.G0
	e = 48
	b = g - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l0 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = h
	} else {
		f = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	m.StepsLeft = c - 1
	j = Fn3203(m, b, d)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return j
}
func Fn3211(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, g, h, e, i, j, k, f int32
	b = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if g == 8 {
		goto e
	}
	if d != 0 {
		f = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto f
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b = k
	goto d
b:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c
	return f
a:
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = h
	goto a
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		f = 0
		goto a
	}
	goto c
	goto c
}
func Fn3218(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, d, e, f, j int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1&256 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, _consts[13]))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	d = l1 & 15
	if d == 6 {
		goto d
	}
	e = 8572185
e:
	if d == 5 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a - 1
	Fn3217(m, l1, f, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return
c:
	if l1&512 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn528(m, 8520423, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return
d:
	e = 8572131
	goto e
f:
	f = 8572207
	goto g
}
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, e, k, l, n, o, d int32
	c = 0
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&64 == c {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn3254(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = j - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	switch e {
	case 0:
		goto f
	case 1:
		goto b
	default:
		d = c
	}
c:
	m.StepsLeft = a
	return d
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = g + 1
	goto e
a:
	m.StepsLeft = a
	return 0
b:
	l = *(*int32)(unsafe.Add(b, _consts[13]))
	if l != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn4550(m, l0, l1, 12715888)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto c
f:
	m.StepsLeft = a - 1
	Fn4565(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, c, i, e, j, k, l int32
	_ = g
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	g = Fn3273(m, l0, l1, l2, l3, d+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4630(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4646(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[11])) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if f == 1 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
			if g == 149 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[14])) = c
				*(*int32)(unsafe.Add(a, uint32(b))) = 12716576
			}
		}
	}
	return
}
func Fn3292(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, k, l, i, d, c, n, e, o, f, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if j == 1 {
		goto c
	}
	i = h
d:
	d = l0
	c = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e&1 == 0 {
		c = e
		goto a
	}
	f = e & -2
	if f != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	k = Fn3293(m, l0, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		i = k & -2
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, _consts[11]))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if p != 1 {
		d = g
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3293(m, g, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = g
	c = q & -2
	goto a
}
func Fn3312(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i = Fn4681(m, l0+f, g, l0+h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i = Fn4681(m, l0+f, l0+g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4681(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 12715888
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3270(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 12715888
	goto e
}
func Fn3328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j << (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3327(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, e, j, k, f, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j << (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3327(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, e, k, l, f, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + l
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = k << (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3327(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j >> (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3332(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, e, j, k, f, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j >> (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3332(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, e, k, l, f, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + l
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = k >> (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3332(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, j, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i | j
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3345(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + l
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j | k
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3345(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, j, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i & j
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3349(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + l
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j & k
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3349(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, j, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i ^ j
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3353(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + l
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j ^ k
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3353(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3357(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i = Fn4678(m, l0+f, g, l0+h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3359(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i = Fn4678(m, l0+f, l0+g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4678(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 12715888
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3270(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 12715888
	goto e
}
func Fn3372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i = Fn4684(m, l0+f, l0+g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4684(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 12715888
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3270(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 12715888
	goto e
}
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, k, d, e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if i == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l2)))
		j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		k = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		d = l4 + k
		e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		if e&65280 == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
		}
	}
	m.StepsLeft = b
	return
}
func Fn3575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, f, i, c, j, k, l int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = l0 + d
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if g == 0 {
		goto a
	}
	f = e
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if j == 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn3572(m, l0+16, f, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 56
a:
	m.StepsLeft = a - 1
	Fn3270(m, d, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		f = 12715888
		goto b
	}
e:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	goto d
}
func Fn3581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, h, i, f, j, c, k, l, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h == 0 {
		goto a
	}
	f = e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3564(m, l0+g, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n + 56
a:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 12715888
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
}
func Fn3585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, f, k, c, g, h, i, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e == 12 {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = k
	} else {
		c = d
		g = e
	}
	if g == 4 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = h + 1
		if i < h {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = i
		}
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	l = Fn3586(m, l0, l1)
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
func Fn3588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 4 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		e = d + 1
		if e < d {
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(b, uint32(c))) = 4746794007248502784
		} else {
			*(*int32)(unsafe.Add(b, uint32(c))) = e
		}
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	h = Fn3589(m, l0, l1)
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
func Fn3591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, f, k, c, g, h, i, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e == 12 {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = k
	} else {
		c = d
		g = e
	}
	if g == 4 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = h - 1
		if h <= i {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = i
		}
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	l = Fn3592(m, l0, l1)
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
func Fn3594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 4 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		e = d - 1
		if d <= e {
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(b, uint32(c))) = -4476578029604175872
		} else {
			*(*int32)(unsafe.Add(b, uint32(c))) = e
		}
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	h = Fn3595(m, l0, l1)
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
func Fn3658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, g, f, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		g = *(*int32)(unsafe.Add(a, uint32(d)+4))
		f = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		if f&65280 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
		}
	}
	m.StepsLeft = b - 1
	i = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return i
}
func Fn3661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, i, f, j, k, l, n, o int32
	var p int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = p
a:
	m.StepsLeft = b - 1
	n = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = b
	return n
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if h == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn3667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, e, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = g + h
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	} else {
	}
	return l1 + 28
}
func Fn3698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, i, j, k, l, d, n, e, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + h
	m.StepsLeft = b - 1
	i = Fn4551(m, g, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3756(m, f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, c, k, d, l, e, n, o, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn665(m, f, l0+g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+i)+8)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return p + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3782(m, l0+f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3803(m, l0+f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3824(m, f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3824(m, l0+f, g, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3824(m, l0+f, l0+g, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3824(m, l0+f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3884(m, l0+f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3901(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3900(m, f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3904(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3900(m, l0+f, l0+g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, d, i, j, k, e, l, n, o, f, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g+h)))
	if c == 0 {
		goto a
	}
	f = c
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p))) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	e = Fn3219(m, i, j, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(n+o))) = e
		f = e
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn3226(m, h, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b
	return 0
}
func Fn3983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, e, f, k, l, n, g, o int32
	var p int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = d + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 1
	if int32(uint32(j)>>(uint(e<<(uint(f)%32)+6)%32))&f != 0 {
		m.StepsLeft = b - 1
		k = Fn3978(m, l0, l1, e, c)
		a = m.M
		b = m.StepsLeft
		l = m.ExcPending
		if l != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + n
	p = *(*int64)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b
	return l1 + 28
}
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, u, v, d, j, w, O, x, k, y, e, f, P int32
	var z, Q, R, A, l, B, n, o, C, c, D, S, T, p, q, U int32
	var E, r, F, g, h, V, G, W, X, H, s, I, t, J, Y, Z int32
	var aa, ab, ac int32
	_, _ = S, aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if K == 1 {
		goto h
	}
	u = 0
i:
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	d = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(j+(w|O)<<2)))
	if x == -1 {
		goto a
	}
	k = x + j
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y == d {
		n = k
		goto b
	}
	e = k
	f = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(P != w) != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != Q {
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn10583(m, f+16, d+16, z)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		n = e
		goto b
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto a
	}
	l = A + j
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B != d {
		e = l
		f = B
		goto j
	}
	n = l
b:
	o = n
k:
	if o == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aa = Fn4760(m, o, i, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ac + 28
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	u = N
	goto i
a:
	o = 0
	goto k
l:
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto n
	}
	p = D
o:
	q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	U = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q+(U|p)<<2)))
	if E == -1 {
		goto e
	}
	r = E + q
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == c {
		t = r
		goto f
	}
	g = r
	h = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(V != p) != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != W {
		goto g
	}
	m.StepsLeft = b - 1
	X = Fn10583(m, h+16, c+16, G)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		t = g
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto e
	}
	s = H + q
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I != c {
		g = s
		h = I
		goto p
	}
	t = s
f:
	J = t
q:
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn687(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto m
n:
	m.StepsLeft = b - 1
	S = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = T
	goto o
e:
	J = 0
	goto q
d:
	m.StepsLeft = b
	return 0
}
func Fn4121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, c, f, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	if f&65280 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[11])) = i
	m.StepsLeft = b - 1
	Fn198(m, c, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return 1
}
func Fn4127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, e, l, n, o, p, q, r, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[13])) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+68))
	q = base.I32_div_s(l1-p, int32(28))
	m.StepsLeft = b - 1
	r = Fn4080(m, l0, l1, n, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return r
a:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if g != 1 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)+68))
		e = 28
		m.StepsLeft = b
		return k + d*e + e
	}
	m.StepsLeft = b - 1
	h = Fn3293(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn4133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + h
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	} else {
	}
	return l1 + 28
}
func Fn4136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, e, k, l, n, f int32
	var o int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 2 <= uint32(h) {
		goto a
	}
	f = l1 + 28
b:
	m.StepsLeft = b
	return f
a:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if k != 1 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn3293(m, l0, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn4139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i = Fn4701(m, l0+f, g, l0+h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	i = Fn4701(m, l0+f, l0+g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4701(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 12715888
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3270(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 12715888
	goto e
}
func Fn4166(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i, j, k, l int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if f == 8 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + g
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8402718, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j&6 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = 0
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return l
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, x, y, n, c, f, o, z, p, g, q, d, e, A, r, B int32
	var C, s, h, t, i, j, D, u, E, F, v, G, w, H, I, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 6 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f+(o|z)<<2)))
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
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(A != o) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != B {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn10583(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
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
		goto f
	}
	i = h
b:
	j = i
g:
	if j != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = l1 + F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if G != 1 {
		k = v
		goto d
	}
	w = v
i:
	m.StepsLeft = b - 1
	H = Fn3293(m, l0, w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	k = H
d:
	m.StepsLeft = b
	return k
e:
	m.StepsLeft = b
	return l1 + 28
a:
	j = 0
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	u = l1 + D
	E = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if E == 1 {
		w = u
		goto i
	}
	k = u
	goto d
j:
	m.StepsLeft = b
	return 0
}
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if 2 <= uint32(g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	switch i & 3 {
	case 0:
		c = 1
		goto a
	case 1:
		goto c
	default:
	}
	c = 3
a:
	*(*int32)(unsafe.Add(b, uint32(l0+h)+8)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if j == 1 {
		goto d
	}
	e = d
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return l1 + 28
c:
	c = 2
	goto a
d:
	m.StepsLeft = a - 1
	k = Fn3293(m, l0, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn4207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f)+8)))
	if 2 <= uint32(g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	switch i & 3 {
	case 0:
		c = 1
		goto a
	case 1:
		goto c
	default:
	}
	c = 3
a:
	*(*int32)(unsafe.Add(b, uint32(l0+h)+8)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if j == 1 {
		goto d
	}
	e = d
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return l1 + 28
c:
	c = 2
	goto a
d:
	m.StepsLeft = a - 1
	k = Fn3293(m, l0, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn4222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, k, l, x, c, f, n, y, o, g, p, d, e, z int32
	var q, A, B, r, h, s, i, t, C, D, j, E int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(u+v)))
	k = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch k - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	l = *(*int32)(unsafe.Add(a, _consts[69]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f+(n|y)<<2)))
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
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(z != n) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != A {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn10583(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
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
		goto g
	}
	i = h
b:
	t = i
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != 0 {
		goto i
	}
	j = 2
j:
	*(*int32)(unsafe.Add(a, uint32(C+D))) = j
	k = j
	goto d
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return E
e:
	m.StepsLeft = b
	return l1 + 28
a:
	t = 0
	goto h
i:
	j = 1
	goto j
}
func Fn4228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, d, k, l, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3289(m, l0+4, h, c+12, i+j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return 0
	}
	if d == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = l
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 20
		e = l1 + 28
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn4232(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if i&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d + c
	if base.B2i32(c < 0) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d + c
	if base.B2i32(c < 0) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	e = d - c
	if base.B2i32(0 < c) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d - c
	if base.B2i32(0 < c) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d - c
	if base.B2i32(0 < c) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, d, e, f int32
	var g int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	g = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(d)
	e = base.I32_wrap_i64(g)
	if base.I32_wrap_i64(int64(uint64(g)>>32)) != e>>31 {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, d, e, f int32
	var g int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	g = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(d)
	e = base.I32_wrap_i64(g)
	if base.I32_wrap_i64(int64(uint64(g)>>32)) != e>>31 {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = d + 1
	if e < d {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	}
	return l1 + 28
}
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = d - 1
	if d <= e {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	}
	return l1 + 28
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = h + i
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	} else {
	}
	return l1 + 28
}
func Fn4341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, d, l, e, n int32
	var o int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(g)>>(uint(h<<1+6)%32))&3 != 0 {
		m.StepsLeft = b - 1
		i = Fn3677(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	o = *(*int64)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = c + l
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b
	return l1 + 28
}
func Fn4344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, e, f, k, l, g, n int32
	var o int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = d + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 1
	if int32(uint32(j)>>(uint(e<<(uint(f)%32)+6)%32))&f != 0 {
		m.StepsLeft = b - 1
		k = Fn3978(m, l0, l1, e, c)
		a = m.M
		b = m.StepsLeft
		l = m.ExcPending
		if l != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int64)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b
	return l1 + 28
}
func Fn4356(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 34359738369
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	m.StepsLeft = b - 1
	Fn4368(m, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if f&64 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(g)+24))
		*(*int64)(unsafe.Add(a, uint32(l0+h<<4+40))) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn4367(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var e, f, g, c, h, d, k, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[70]))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[71]))
		if uint32(f) < 2 {
		} else {
			g = 4
			c = e + g
			h = f<<2 - g
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = *(*int32)(unsafe.Add(b, uint32(c)))
				if d&1 == 0 {
					k = *(*int32)(unsafe.Add(b, uint32(d)+4))
					*(*int32)(unsafe.Add(b, uint32(d)+4)) = k | 256
				} else {
				}
				i = 4
				j = h - i
				if j != 0 {
					c = c + i
					h = j
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn4370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, i, j, c, d, k, f, l, g, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(e)+108))
	j = *(*int32)(unsafe.Add(a, uint32(e)+104))
	c = j
	d = i * 24
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if k != 0 {
		goto e
	}
a:
	g = 24
	c = c + g
	d = d - g
	goto c
f:
	m.StepsLeft = b
	return h
b:
	goto f
d:
	h = 0
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == l1-l0 {
		h = f
		goto b
	}
	goto a
	goto a
}
func Fn4386(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, d, i, j, k, l, e, f, n, o, p, q, r, g int32
	_ = n
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+20))
	d = *(*int32)(unsafe.Add(c, uint32(h)+56))
	if d != 253 {
		goto d
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if i&-1073741824 == 1073741824 {
		goto e
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if f != 0 {
		g = f
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4383(m, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a - 1
	q = m.T0[d].(func(*base.Module, int32) int32)(m, b)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
	if j&64 != 0 {
		goto f
	}
	e = b
g:
	b = e
	goto c
f:
	m.StepsLeft = a - 1
	k = Fn4372(m, b)
	c = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(c, uint32(k)))
	e = l
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, c, q, r, s, y, z, h, i, A, t, j, u, d, e int32
	var B, v, C, D, w, k, x, l, n, o, E, F, f int32
	_ = y
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l0 == l1) != 0 {
		f = g
		goto a
	}
	p = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if l0 != c {
		goto g
	}
	q = 0
h:
	if q != 0 {
		p = c
		goto f
	}
	if c == 0 {
		f = g
		goto a
	}
	r = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto i
	}
	h = s
j:
	i = *(*int32)(unsafe.Add(a, uint32(r)+16))
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(i+(A|h)<<2)))
	if t == -1 {
		goto b
	}
	j = t + i
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u == l2 {
		l = j
		goto c
	}
	d = j
	e = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(B != h) != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if v != C {
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn10583(m, e+16, l2+16, v)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		l = d
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == -1 {
		goto b
	}
	k = w + i
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x != l2 {
		d = k
		e = x
		goto k
	}
	l = k
c:
	n = l
l:
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if E&4 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F == l0 {
		f = o
		goto a
	}
e:
	f = 0
a:
	m.StepsLeft = b
	return f
g:
	q = c
	goto h
i:
	m.StepsLeft = b - 1
	y = Fn4485(m, l2)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = z
	goto j
b:
	n = 0
	goto l
}
func Fn4455(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, c, g, h int32
	e = *(*int32)(unsafe.Add(a, _consts[72]))
	if e == 0 {
		goto b
	}
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(d)
	c = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = c
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	Fn10404(m, g, -1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn10466(m, -1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
}
func Fn4480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, p, q, f, j, r, s, k, l, t, u, e, v, w, x int32
	var n, y, z, A, c, B, g, C int32
	var d, o, D, E int64
	_, _, _ = v, z, C
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 4 {
		goto e
	}
	f = h
f:
	if f == 3 {
		goto g
	}
	k = f
h:
	if k == 2 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	u = Fn10572(m, l1+16)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(u != 0)
b:
	v = 12715356
	w = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(e)
	if base.B2i32(e == 0)|w&1 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[79]))
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4928(m, 65536)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	z = 12715352
	*(*int32)(unsafe.Add(a, _consts[79])) = n
	*(*int64)(unsafe.Add(a, _consts[80])) = 70368744187665
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[79]))
	if B != 0 {
		goto l
	}
m:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	C = Fn10418(m, c)
	a = m.M
	b = m.StepsLeft
	D = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[81])) = D + E*1000000000
	m.G0 = c + 16
c:
	m.StepsLeft = b
	return 0
d:
	e = 0
	goto b
a:
	e = 1
	goto b
e:
	i = 4
	m.StepsLeft = b - 1
	p = Fn4695(m, l1+16, i, 8535465, i)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = q
	goto f
g:
	j = 3
	m.StepsLeft = b - 1
	r = Fn4695(m, l1+16, j, 8446402, j)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = s
	goto h
i:
	l = 2
	m.StepsLeft = b - 1
	t = Fn4695(m, l1+16, l, 8495766, l)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return 0
l:
	d = 0
	*(*int64)(unsafe.Add(a, _consts[82])) = d
	*(*int64)(unsafe.Add(a, _consts[83])) = d
	*(*int64)(unsafe.Add(a, _consts[84])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[85])) = d
	*(*int64)(unsafe.Add(a, _consts[86])) = d
	*(*int64)(unsafe.Add(a, _consts[87])) = d
	*(*int32)(unsafe.Add(a, _consts[88])) = 1
	g = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = g
	*(*int32)(unsafe.Add(a, _consts[90])) = g
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(g)
	goto m
}
func Fn4498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, e, g int32
	m.StepsLeft = a - 1
	b = Fn4981(m, 1, l1, l3&-8+24)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1 + l3
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	d = b + 16
	if l1 != 0 {
		base.MemoryCopy(m, d, l0, l1)
	} else {
	}
	e = l1 + d
	if l3 != 0 {
		base.MemoryCopy(m, e, l2, l3)
	} else {
	}
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(e+l3))) = uint8(g)
	m.StepsLeft = a
	return b
}
func Fn4502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, w, o, x, y, f, g, z, p, h, q, d, e, A, r int32
	var B, C, s, i, t, j, k, D, l, u, E, v, F int32
	_ = x
	n = 0
	m.StepsLeft = a - 1
	c = Fn4729(m, l1, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o == 0 {
		goto f
	}
	f = o
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(b, uint32(g+(z|f)<<2)))
	if p == -1 {
		goto b
	}
	h = p + g
	q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if q == c {
		j = h
		goto c
	}
	d = h
	e = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(A != f) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != B {
		goto d
	}
	m.StepsLeft = a - 1
	C = Fn10583(m, e+16, c+16, r)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		j = d
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if s == -1 {
		goto b
	}
	i = s + g
	t = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if t != c {
		d = i
		e = t
		goto h
	}
	j = i
c:
	k = j
i:
	if k != 0 {
		goto j
	}
	l = n
k:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	v = E - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto e
	}
	if u&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	x = Fn4485(m, c)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = y
	goto g
b:
	k = 0
	goto i
j:
	D = *(*int32)(unsafe.Add(b, uint32(k)))
	l = D
	goto k
l:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn4514(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, k, l, d, n, o, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&128 != 0 {
		goto c
	}
	if c == 8 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn4978(m, c<<4|8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	n = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = d - o<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(e-8))) = -1
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn4928(m, c<<4|8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = g
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	i = Fn4963(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto b
}
func Fn4520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var k, l, n, a, d, e, o, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, _consts[92]))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(c, _consts[93]))
	a = l
	d = n
	e = k * 12
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			o = *(*int32)(unsafe.Add(c, uint32(d)))
			if l0 == o {
				f = *(*int32)(unsafe.Add(c, uint32(d+4)))
				if uint32(f) < uint32(a) {
					g = f
				} else {
					g = a
				}
				if uint32(f) < uint32(l1) {
					h = a
				} else {
					h = g
				}
				i = h
			} else {
				i = a
			}
			j = 12
			a = i
			d = d + j
			e = e - j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return a
}
func Fn4527(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var h, i, j, b, d, e, k, l, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = j
	d = i
	e = h * 24
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if e != 0 {
			k = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
			if k != 12 {
				f = b
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(d)))
				n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
				if n != 0 {
					f = b
				} else {
					f = b - 1
				}
			}
			g = 24
			b = f
			d = d + g
			e = e - g
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return b
}
func Fn4585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int64
	var g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn4612(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, r, i, j, s, c, k, d, t, u, v, l, w, n, x int32
	var o, p, e, y, z, f, q, A int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto d
	}
	i = l1
	j = g
e:
	if j != 8 {
		goto f
	}
	c = l0 - 48
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	d = int32(uint32(k) >> 3)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t&4 != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = n + (x|d)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto a
	}
	e = p + n
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == y {
		goto i
	}
j:
	o = e + 12
	goto h
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = r
	goto e
f:
	m.StepsLeft = b - 1
	Fn4472(m, 8425448, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
k:
	m.StepsLeft = b
	return
l:
	if f != 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return
b:
	goto l
a:
	f = 0
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(u) <= uint32(d) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = v + d<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if w != 0 {
		f = l
		goto b
	}
	goto a
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z == 0 {
		f = e
		goto b
	}
	goto j
m:
	q = 1
	m.StepsLeft = b - 1
	Fn4596(m, k, c|q, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn4616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, h, d, i, f, j, k, l, n int32
	_ = l
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	e = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if d != 0 {
		goto b
	}
	f = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	l = Fn4537(m, e, k, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	f = 776
	goto c
}
func Fn4618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn4959(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn98(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10398192
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	if e&65280 != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	k = Fn4529(m, f-48, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	goto c
}
func Fn4621(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, h, d, e, f, j, k, l, g, n, o, p int32
	c = l0 - 48
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = i * 24
	e = h
	f = h + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4566(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if j != 0 {
		goto d
	}
e:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto b
d:
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4596(m, k<<3, c|1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn4626(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var v, d, w, e, p, q, x, y, i, c, j, z, r, f, k, A int32
	var B, g, l, C, D, h, E, s, t, F, n, G, o, H, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = w - 48
	p = 12
	q = d + 8
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(x+y*p+4)))
	if uint32(c) < uint32(i) {
		goto d
	}
	j = c
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = z & 4
	if r != 0 {
		goto f
	}
	g = c
	l = c*24 + 8
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == j {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
	if D != 0 {
		h = g
		goto c
	}
	g = g + 1
	l = l + 24
	goto g
b:
	if n != 3 {
		goto h
	}
	u = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	j = i
	goto e
a:
	n = 3
	goto b
c:
	if uint32(i) <= uint32(h) {
		goto a
	}
	if r != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = E + h*24
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
l:
	n = 2
	goto b
f:
	f = c
	k = c<<4 | 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	if B != 0 {
		h = f
		goto c
	}
	f = f + 1
	k = k + 16
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(d+p))) = t
	n = 1
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = G << 3
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	u = 776
	goto i
}
func Fn4641(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	g = Fn718(m, c, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8475192, 0)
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
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(d)+160)) = 12486176
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 48
	*(*int32)(unsafe.Add(b, _consts[95])) = d
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8574787, 0)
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
func Fn4647(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, d, k, l, n, f, o, g, h, p int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto b
	}
	if d == 26 {
		goto c
	}
	g = c
	h = d
d:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[96])))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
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
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = o
	goto d
}
func Fn4686(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, l, n, o, e int32
	f = m.G0
	c = f - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	h = *(*int32)(unsafe.Add(b, uint32(g)+72))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, c+16, 18)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4464(m, 4096, 8509026, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	e = base.B2i32(k == 3)
	goto c
}
func Fn4709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, e, f, j, g, d, k, l, n int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if h == 10 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = i + 8
	} else {
		c = l0
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if e == 10 {
		f = *(*int32)(unsafe.Add(b, uint32(l1)))
		j = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
		g = f + 8
		d = j
	} else {
		g = l1
		d = e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if k != d {
		m.StepsLeft = a
		return 1
	}
	if uint32(d) < 4 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	l = Fn4708(m, c, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l ^ 1
}
func Fn4717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, g, h, e, f, i, j, o, p, k, c, l, d int32
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if n&1 != 0 {
		goto b
	}
	k = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(k)+8))
	l = base.B2i32(c == l1)
	if c == l1 {
		d = l
		goto a
	}
	if c != 0 {
		k = c
		goto c
	}
	d = l
a:
	m.StepsLeft = a
	return d
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if g == 0 {
		goto d
	}
	h = g + 1
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h - 1
	i = 0
	j = base.B2i32(f != i)
	if f == i {
		d = j
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	p = *(*int32)(unsafe.Add(b, uint32(o+e)))
	if p != l1 {
		h = f
		e = e + 4
		goto e
	}
	d = j
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn4757(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, b, g, h int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 2 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if c != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		} else {
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	} else {
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		if g&64 != 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
	}
	return
}
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, i, j, k, b, d, g, h, l, n int32
	_ = l
	e = 0
	switch l1 - 13 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l1 != 52 {
		b = e
		goto a
	}
c:
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+8)))
	b = base.B2i32(k == 5)
a:
	d = b
d:
	if d == 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return d ^ 1
b:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+8)))
	if f == 6 {
		b = e
		goto a
	}
	if uint32(f) < 4 {
		b = 1
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn4782(m, l2)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i ^ 1
		goto d
	}
g:
	m.StepsLeft = a
	return 0
e:
	if l1 == 14 {
		goto h
	}
	g = 0
i:
	if l1 == 13 {
		goto j
	}
	h = g
k:
	m.StepsLeft = a - 1
	l = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	goto f
h:
	g = 50
	goto i
j:
	h = 49
	goto k
}
func Fn4815(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, t, e, u, v, f, w, g, h, x, o, i, j, k, p, q int32
	var r, l, s, n, c int32
	d = 0
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if t != 256 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if u != 64 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if v != 6 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if f == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != x {
		c = d
		goto a
	}
	o = 16
	i = 0
	if h == i {
		n = i
		goto b
	}
	j = f + o
	k = g + o
	p = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == r {
		goto e
	}
	n = q - r
b:
	c = base.B2i32(n == 0)
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
e:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto d
	}
	n = i
	goto b
}
func Fn4844(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, g, l, n, h, f, i, o, j, k, p int32
	b = l0
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
	if 2 <= uint32(e-512) {
		goto d
	}
	p = *(*int32)(unsafe.Add(c, uint32(b)+8))
	b = p
	d = d | base.B2i32(e == 513)
	goto c
e:
	m.StepsLeft = a
	return k
d:
	if e != 257 {
		goto f
	}
	g = 1
	if d&g != 0 {
		k = g
		goto g
	}
h:
	m.StepsLeft = a - 1
	l = Fn4834(m, b)
	c = m.M
	a = m.StepsLeft
	if l != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	n = Fn4833(m, b)
	c = m.M
	a = m.StepsLeft
	h = n
j:
	if h == 0 {
		goto k
	}
	f = b
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(c, uint32(f))))
	switch i - 512 {
	case 0, 1, 3:
		goto a
	case 2:
		goto b
	default:
	}
	switch i - 768 {
	case 0, 2:
		goto a
	case 1:
		goto b
	default:
	}
	j = 0
m:
	k = j ^ 1
g:
	goto e
f:
	if base.B2i32(e == 517)&d == 0 {
		goto h
	}
	m.StepsLeft = a
	return 1
i:
	h = 1
	goto j
k:
	m.StepsLeft = a
	return 0
n:
	j = 1
	goto m
b:
	goto n
a:
	o = *(*int32)(unsafe.Add(c, uint32(f)+8))
	f = o
	goto l
}
func Fn4845(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, d, h, u, e, i, v, w, n, j, c, k, x, f, o int32
	var y, z, p, q, r, s, t int32
	l = 0
	g = l0 + 12
	d = l
	h = l
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if uint32(h) < uint32(u) {
			e = *(*int32)(unsafe.Add(b, uint32(g)))
			if e != 0 {
				i = *(*int32)(unsafe.Add(b, uint32(e)+8))
				v = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
				if v != 129 {
					w = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
					s = w
				} else {
					n = 0
					j = i + 12
					c = n
					k = n
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						x = *(*int32)(unsafe.Add(b, uint32(i)+8))
						if uint32(k) < uint32(x) {
							f = *(*int32)(unsafe.Add(b, uint32(j)))
							if f != 0 {
								o = *(*int32)(unsafe.Add(b, uint32(f)+8))
								y = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
								if y != 129 {
									z = int32(*(*uint16)(unsafe.Add(b, uint32(f)+2)))
									q = z
								} else {
									m.StepsLeft = a - 1
									p = Fn4845(m, o)
									b = m.M
									a = m.StepsLeft
									*(*uint16)(unsafe.Add(b, uint32(f)+2)) = uint16(p)
									q = p
								}
								r = base.B2i32((q|c)&65535 != 0)
							} else {
								r = c
							}
							j = j + 4
							c = r
							k = k + 1
							continue
						}
						break
						break
					}
					*(*uint16)(unsafe.Add(b, uint32(e)+2)) = uint16(c)
					s = c
				}
				t = base.B2i32((s|d)&65535 != 0)
			} else {
				t = d
			}
			g = g + 4
			d = t
			h = h + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return d
}
func Fn4852(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, d, i, j, k int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn4814(m, b+8, f)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	switch h - 1 {
	case 0:
		goto c
	case 1, 3:
		goto d
	default:
	}
b:
	m.G0 = b + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4843(m, b+8)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	d = 0
	m.StepsLeft = a - 1
	i = Fn4776(m, d, 70, b+8, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(i)+16)) = 4
	goto b
}
func Fn4853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, e, f, g, j, b int32
	h = *(*int32)(unsafe.Add(c, _consts[97]))
	i = *(*int32)(unsafe.Add(c, uint32(h)+8))
	d = -1
	e = i
	f = h + 12
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(f)))
	if l0 == g {
		goto d
	}
	if g == 0 {
		goto e
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
	if j != 538 {
		b = d
		goto a
	}
b:
	e = e - 1
	f = f + 4
	goto c
f:
	m.StepsLeft = a
	return b
a:
	goto f
d:
	b = 0
	goto a
e:
	if l1 == 0 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, q, j, k, l, e, f, g, h, r, s, n, o, i int32
	var t, u int32
	p = m.G0
	c = p - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != q {
		goto b
	}
	j = 16
	k = l1 + j
	l = l3 + j
	if k == l {
		goto c
	}
	e = k
	f = l
	g = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto e
	}
	h = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[9]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[9]))))
	if n == o {
		e = e + h
		f = f + h
		g = g - h
		goto d
	}
	i = n - o
a:
	if i == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	t = *(*int32)(unsafe.Add(b, uint32((l0-1)&65535<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8541585, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 0
	goto a
e:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto a
f:
	m.StepsLeft = a
	return
}
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, e, j, k, f, l, n, g, o, p, d int32
	_ = l
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if i != 1 {
		d = -1
		goto b
	}
	e = c + 8
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn4814(m, e, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l2 == 18 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	o = Fn4831(m, l0, 51, c+8, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = l2
	d = g
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	m.StepsLeft = a - 1
	l = Fn4831(m, l0, 52, e, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn4914(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, h, i, c, p, q, j, k, l, f, d, n, r, o, s, g int32
	e = 1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h&e != 0 {
		g = e
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, _consts[76]))
	if i == c {
		g = e
		goto a
	}
	if h&4 != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	if p&8 == 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j != 0 {
		goto e
	}
	k = l0
f:
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	f = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto h
	}
	if c != f {
		goto i
	}
	o = 1
j:
	if o != 0 {
		g = e
		goto a
	}
b:
	g = 0
a:
	m.StepsLeft = a
	return g
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if q&8 == 0 {
		goto b
	}
	goto d
e:
	k = j
	goto f
i:
	s = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = s
	goto g
h:
	d = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	if base.B2i32(d == n)|base.B2i32(l == d) != 0 {
		o = base.B2i32(d != n)
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	d = r
	goto k
}
func Fn4970(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, e, f, o, p, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[99]))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j != 0 {
		goto a
	}
	e = l0 + 4095
	m.StepsLeft = a - 1
	f = Fn4971(m, c, int32(uint32(e)>>12))
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = a
	return i
a:
	k = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
b:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = p + e&-4096
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) < uint32(g) {
		goto e
	}
	h = d
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	i = f
	goto d
e:
	h = g
	goto f
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l2) + base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4978(m, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[99]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4925(m, h, 8688021, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l2) + base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4928(m, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[99]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4925(m, h, 8688021, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4979(m, l0, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[99]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4925(m, h, 8688021, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4985(m, l0, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[99]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4925(m, h, 8688021, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4987(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, h, d, j, k, l, e, n, f int32
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	d = h + 1
	if d == g {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn4978(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if d == 0 {
		f = e
		goto a
	}
	base.MemoryCopy(m, e, l0, d)
	f = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	j = *(*int32)(unsafe.Add(b, _consts[99]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	Fn4925(m, k, 8696076, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		f = g
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn4988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, d, k, l, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = l1 + 1
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn4978(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(l)
	f = d
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	h = *(*int32)(unsafe.Add(b, _consts[99]))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4925(m, i, 8696076, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 0
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn5023(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, j, e, k, f, h, i, l, g int32
	d = 0
	if l0 == d {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	if c < 0 {
		g = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32) int32)(m, c+1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if e == 0 {
		g = d
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+e))) = uint8(l)
f:
	g = e
a:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	f = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	*(*uint8)(unsafe.Add(b, uint32(f+e))) = uint8(h)
	if h == 0 {
		goto f
	}
	i = f + 1
	if c != i {
		f = i
		goto g
	}
	goto b
	goto b
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, j, f, g, e, h int32
	if base.B2i32(l0 == l1)|base.B2i32(l2 <= 0) != 0 {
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
	d = l2 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	f = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	g = j - f
	if g != 0 {
		h = g
		goto e
	}
	if d == 0 {
		goto a
	}
	e = 1
	if f != 0 {
		b = b + e
		c = c + e
		d = d - e
		goto d
	}
a:
	h = 0
e:
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return 1
}
func Fn5028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, i, j, e, k, f, g, h int32
	if l0 != l1 {
		goto a
	}
b:
	h = 0
c:
	m.StepsLeft = a
	return h
a:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = l0
	d = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[101]))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[101]))))
	f = j - k
	if f != 0 {
		h = f
		goto c
	}
	g = 1
	if e != 0 {
		c = c + g
		d = d + g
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
func Fn5070(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, d, i, j, e, f int32
	g = *(*int32)(unsafe.Add(c, _consts[100]))
	m.StepsLeft = a - 1
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 88)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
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
	base.MemoryFill(m, b, int32(0), int32(88))
	*(*int32)(unsafe.Add(c, uint32(b)+72)) = -1
	m.StepsLeft = a - 1
	d = Fn5056(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = d
	if d != 0 {
		e = 0
		*(*int32)(unsafe.Add(c, uint32(b)+24)) = e
		*(*int32)(unsafe.Add(c, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(c, uint32(d))) = 1
		*(*int32)(unsafe.Add(c, uint32(b)+80)) = e
		f = b
		goto c
	}
	m.StepsLeft = a - 1
	Fn5060(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aw, f, ax, F, G, H, I, J, k, K, L, l, N, O, P int32
	var Q, g, n, R, S, o, T, U, p, V, W, X, Y, Z, aa, h int32
	var q, ab, ac, r, ad, ae, s, af, ag, ah, ai, aj, i, t, u, ak int32
	var al, am, an, ay, v, ao, w, ap, x, aq, c, az, ar, aA, aB, aC int32
	var y, z, aD, A, B, aE, as, at, e, C, au, D, E, av, aF, aG int32
	var j int32
	d = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		j = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ax == 0 {
		j = d
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	G = base.I32_rotl(F, int32(15))
	H = F ^ 15104
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if I == 0 {
		goto f
	}
	J = H
	k = 0
	K = G
	L = I
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = (J + L) * 9
	N = base.I32_rotl(l+K, int32(7)) * 5
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k+(l1+1)))))
	if O != 0 {
		J = l
		k = k + 1
		K = N
		L = O
		goto g
	}
	P = l
	Q = N
h:
	g = P * 9
	n = base.I32_rotl(Q+g, int32(7)) * 5
	if l2 == 0 {
		Z = g
		aa = n
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if R == 0 {
		goto j
	}
	S = g
	o = 0
	T = n
	U = R
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = (S + U) * 9
	V = base.I32_rotl(p+T, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o+(l2+1)))))
	if W != 0 {
		S = p
		o = o + 1
		T = V
		U = W
		goto k
	}
	X = p
	Y = V
l:
	Z = X
	aa = Y
i:
	h = Z * 9
	q = base.I32_rotl(aa+h, int32(7)) * 5
	if l3 == 0 {
		aj = h
		i = q
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if ab == 0 {
		goto n
	}
	ac = h
	r = 0
	ad = q
	ae = ab
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = (ac + ae) * 9
	af = base.I32_rotl(s+ad, int32(7)) * 5
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(r+(l3+1)))))
	if ag != 0 {
		ac = s
		r = r + 1
		ad = af
		ae = ag
		goto o
	}
	ah = s
	ai = af
p:
	aj = ah
	i = ai
m:
	t = aj ^ i + base.I32_rotl(i, int32(14))
	u = t ^ i + base.I32_rotl(t, int32(26))
	ak = u ^ t + base.I32_rotl(u, int32(5))
	al = ak ^ u + base.I32_rotl(ak, int32(24))
	am = f + 12
	an = *(*int32)(unsafe.Add(b, uint32(l0)))
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	v = ay - 1
	ao = v & al
	w = an + ao*20
	ap = *(*int32)(unsafe.Add(b, uint32(w)))
	if ap == 0 {
		goto q
	}
	x = 0
	aq = ap
	c = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq != al|-2147483648 {
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if base.B2i32(az == 0)|base.B2i32(ar != l1) != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if aA != l2 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aB == l3 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	aC = Fn10589(m, ar, l1)
	b = m.M
	a = m.StepsLeft
	if aC != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if base.B2i32(l2 == y)|base.B2i32(z == y) == y {
		goto s
	}
	if l2|z != 0 {
		goto a
	}
t:
	A = 0
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if base.B2i32(l3 == A)|base.B2i32(B == A) == A {
		goto u
	}
	if l3|B != 0 {
		goto a
	}
d:
	D = c
	E = 1
e:
	*(*int32)(unsafe.Add(b, uint32(am))) = E
	av = D
v:
	aF = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if aF == 0 {
		j = d
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, uint32(av)+16))
	j = aG
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
f:
	P = H
	Q = G
	goto h
j:
	X = g
	Y = n
	goto l
n:
	ah = h
	ai = q
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(am))) = 0
	av = w
	goto v
a:
	as = 0
	at = x + (ao + 1)
	if at&v != 0 {
		goto w
	}
	e = an
x:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	if C == 0 {
		D = e
		E = as
		goto e
	}
	au = x + 1
	if uint32(au) <= uint32((at-C)&v) {
		x = au
		aq = C
		c = e
		goto r
	}
	D = e
	E = as
	goto e
s:
	m.StepsLeft = a - 1
	aD = Fn10589(m, z, l2)
	b = m.M
	a = m.StepsLeft
	if aD == 0 {
		goto t
	}
	goto a
u:
	m.StepsLeft = a - 1
	aE = Fn10589(m, B, l3)
	b = m.M
	a = m.StepsLeft
	if aE != 0 {
		goto a
	}
	goto d
w:
	e = c + 20
	goto x
}
func Fn5163(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i int32
	var d int64
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(c, _consts[100]))
	m.StepsLeft = a - 1
	b = m.T0[e].(func(*base.Module, int32) int32)(m, 44)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(c, uint32(b)+40)) = 0
	d = 0
	*(*int64)(unsafe.Add(c, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	g = Fn5151(m, b, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5152(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a
	return b
}
func Fn5166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, h, i, j, d, l, k, n, e int32
	f = 0
	b = *(*int32)(unsafe.Add(c, uint32(l1)))
	if b <= f {
		goto b
	}
	if 1048575 < uint32(b) {
		e = f
		goto a
	}
	g = 1048576
	h = 1
	i = int32(uint32(b+h) >> (uint(h) % 32))
	if uint32(g-i) < uint32(b) {
		goto c
	}
	j = i + b
d:
	d = j
e:
	l = *(*int32)(unsafe.Add(c, _consts[102]))
	m.StepsLeft = a - 1
	k = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, d+1)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	if k == 0 {
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = d
	e = k
a:
	m.StepsLeft = a
	return e
b:
	d = 80
	goto e
c:
	j = g
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn5177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, k, e, N, O, P, Q, R, S, T, o, U, p, V, W, q int32
	var X, Y, Z, aa, r, s, t, u, ab, ac, v, ad, ae, af, c, w int32
	var ag, aI, ah, aJ, aK, aL, aM, aN, ai, x, y, aj, aO, f, aP, ak int32
	var l, g, al, am, an, ao, ap, aq, ar, z, as, A, at, au, B, av int32
	var aw, ax, ay, C, D, E, F, az, aA, G, aB, aC, aD, d, H, aE int32
	var aQ, aF, aR, aS, aT, aU, aV, aG, I, J, aH, aW, h, i, aX, aY int32
	var aZ, a0, a1, a2, j, n, K int32
	if l0 == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if L == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if k == 0 {
		goto h
	}
	e = 0
	if base.B2i32(k == e)|base.B2i32(l1 == e) != 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto n
	}
	q = Q
	X = P
o:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = q * 81
	aa = 7
	r = 5
	s = base.I32_rotl(Z+base.I32_rotl(X+q*9, aa)*r, aa) * r
	t = s ^ Z + base.I32_rotl(s, int32(14))
	u = t ^ s + base.I32_rotl(t, int32(26))
	ab = u ^ t + base.I32_rotl(u, r)
	ac = ab ^ u + base.I32_rotl(ab, int32(24))
	v = N - 1
	ad = ac & v
	ae = Y + ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		f = e
		goto b
	}
	c = ae
	w = 0
	ag = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != ac|-2147483648 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aI == 0)|base.B2i32(ah != l1) != 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK == 0 {
		goto j
	}
i:
	m.StepsLeft = b - 1
	aL = Fn10589(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN == 0 {
		goto j
	}
f:
	ai = w + (ad + 1)
	if ai&v != 0 {
		goto q
	}
	x = Y
r:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		f = e
		goto b
	}
	aj = w + 1
	if uint32(aj) <= uint32((ai-y)&v) {
		c = x
		w = aj
		ag = y
		goto p
	}
	f = e
b:
	if f != 0 {
		K = f
		goto k
	}
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aP == 1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ak == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if l == 0 {
		goto d
	}
	g = 0
	if base.B2i32(l == g)|base.B2i32(l1 == g) != 0 {
		h = g
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if al == 0 {
		h = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+16))
	an = base.I32_rotl(am, int32(15))
	ao = am ^ 15104
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ap != 0 {
		goto s
	}
	B = ao
	av = an
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = B * 81
	ay = 7
	C = 5
	D = base.I32_rotl(ax+base.I32_rotl(av+B*9, ay)*C, ay) * C
	E = D ^ ax + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	az = F ^ E + base.I32_rotl(F, C)
	aA = az ^ F + base.I32_rotl(az, int32(24))
	G = al - 1
	aB = aA & G
	aC = aw + aB*20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		h = g
		goto c
	}
	d = aC
	H = 0
	aE = aD
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE != aA|-2147483648 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aQ == 0)|base.B2i32(aF != l1) != 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	aT = Fn10589(m, aF, l1)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV == 0 {
		goto m
	}
g:
	aG = H + (aB + 1)
	if aG&G != 0 {
		goto v
	}
	I = aw
w:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		h = g
		goto c
	}
	aH = H + 1
	if uint32(aH) <= uint32((aG-J)&G) {
		d = I
		H = aH
		aE = J
		goto u
	}
	h = g
c:
	if h != 0 {
		K = h
		goto k
	}
d:
	i = 0
	if l1 == i {
		j = i
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aX - 97 {
	case 0:
		goto x
	default:
		j = i
	case 6:
		goto y
	case 11:
		goto z
	case 16:
		goto A
	}
a:
	n = j
e:
	K = n
k:
	m.StepsLeft = b
	return K
n:
	S = R
	T = Q
	o = l1 + 1
	U = P
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = (T + S&255) * 9
	V = base.I32_rotl(p+U, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W != 0 {
		S = W
		T = p
		o = o + 1
		U = V
		goto B
	}
	q = p
	X = V
	goto o
C:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aO
	goto b
j:
	goto C
q:
	x = c + 20
	goto r
s:
	aq = ap
	ar = ao
	z = l1 + 1
	as = an
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = (ar + aq&255) * 9
	at = base.I32_rotl(A+as, int32(7)) * 5
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if au != 0 {
		aq = au
		ar = A
		z = z + 1
		as = at
		goto D
	}
	B = A
	av = at
	goto t
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aW
	goto c
m:
	goto E
v:
	I = d + 20
	goto w
A:
	m.StepsLeft = b - 1
	a2 = Fn5025(m, l1, 8410684)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		j = i
		goto a
	}
	j = 12486592
	goto a
x:
	m.StepsLeft = b - 1
	a0 = Fn5025(m, l1, 8479246)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	a1 = Fn5025(m, l1, 8441307)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		j = i
		goto a
	}
	n = 12486512
	goto e
y:
	m.StepsLeft = b - 1
	aZ = Fn5025(m, l1, 8421492)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		j = i
		goto a
	}
	n = 12486352
	goto e
z:
	m.StepsLeft = b - 1
	aY = Fn5025(m, l1, 8419865)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		j = i
		goto a
	}
	n = 12486272
	goto e
F:
	n = 12486432
	goto e
}
func Fn5192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, k, L, h, e, N, O, P, Q, R, S, T, l, U, n, V int32
	var W, o, X, Y, Z, aa, p, q, r, s, ab, ac, t, ad, ae, af int32
	var c, u, ag, aK, ah, aL, aM, aN, aO, aP, ai, v, w, aj, aQ, f int32
	var ak, al, am, i, g, an, ao, ap, aq, ar, as, at, x, au, y, av int32
	var aw, z, ax, ay, az, aA, A, B, C, D, aB, aC, E, aD, aE, aF int32
	var d, F, aG, aR, aH, aS, aT, aU, aV, aW, aI, G, H, aJ, aX, j int32
	var I, J int32
	if l0 == 0 {
		goto l
	}
	K = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == K {
		J = K
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if L == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+60))
	if h == 0 {
		goto f
	}
	e = 0
	if base.B2i32(h == e)|base.B2i32(l1 == e) != 0 {
		f = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 0 {
		f = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto m
	}
	o = Q
	X = P
n:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = o * 81
	aa = 7
	p = 5
	q = base.I32_rotl(Z+base.I32_rotl(X+o*9, aa)*p, aa) * p
	r = q ^ Z + base.I32_rotl(q, int32(14))
	s = r ^ q + base.I32_rotl(r, int32(26))
	ab = s ^ r + base.I32_rotl(s, p)
	ac = ab ^ s + base.I32_rotl(ab, int32(24))
	t = N - 1
	ad = ac & t
	ae = Y + ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		f = e
		goto a
	}
	c = ae
	u = 0
	ag = af
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != ac|-2147483648 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aK == 0)|base.B2i32(ah != l1) != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	aN = Fn10589(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP == 0 {
		goto h
	}
c:
	ai = u + (ad + 1)
	if ai&t != 0 {
		goto p
	}
	v = Y
q:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		f = e
		goto a
	}
	aj = u + 1
	if uint32(aj) <= uint32((ai-w)&t) {
		c = v
		u = aj
		ag = w
		goto o
	}
	f = e
a:
	if f != 0 {
		I = f
		goto i
	}
f:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if al == ak {
		J = ak
		goto e
	}
	am = 0
	i = *(*int32)(unsafe.Add(a, uint32(al)+60))
	if i == am {
		I = am
		goto i
	}
	g = 0
	if base.B2i32(i == g)|base.B2i32(l1 == g) != 0 {
		j = g
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if an == 0 {
		j = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ap = base.I32_rotl(ao, int32(15))
	aq = ao ^ 15104
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ar != 0 {
		goto r
	}
	z = aq
	ax = ap
s:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = z * 81
	aA = 7
	A = 5
	B = base.I32_rotl(az+base.I32_rotl(ax+z*9, aA)*A, aA) * A
	C = B ^ az + base.I32_rotl(B, int32(14))
	D = C ^ B + base.I32_rotl(C, int32(26))
	aB = D ^ C + base.I32_rotl(D, A)
	aC = aB ^ D + base.I32_rotl(aB, int32(24))
	E = an - 1
	aD = aC & E
	aE = ay + aD*20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		j = g
		goto b
	}
	d = aE
	F = 0
	aG = aF
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != aC|-2147483648 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aR == 0)|base.B2i32(aH != l1) != 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aT == 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aU = Fn10589(m, aH, l1)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aW == 0 {
		goto k
	}
d:
	aI = F + (aD + 1)
	if aI&E != 0 {
		goto u
	}
	G = ay
v:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		j = g
		goto b
	}
	aJ = F + 1
	if uint32(aJ) <= uint32((aI-H)&E) {
		d = G
		F = aJ
		aG = H
		goto t
	}
	j = g
b:
	I = j
i:
	J = I
e:
	m.StepsLeft = b
	return J
l:
	m.StepsLeft = b
	return 0
m:
	S = R
	T = Q
	l = l1 + 1
	U = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = (T + S&255) * 9
	V = base.I32_rotl(n+U, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W != 0 {
		S = W
		T = n
		l = l + 1
		U = V
		goto w
	}
	o = n
	X = V
	goto n
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aQ
	goto a
h:
	goto x
p:
	v = c + 20
	goto q
r:
	as = ar
	at = aq
	x = l1 + 1
	au = ap
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = (at + as&255) * 9
	av = base.I32_rotl(y+au, int32(7)) * 5
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aw != 0 {
		as = aw
		at = y
		x = x + 1
		au = av
		goto y
	}
	z = y
	ax = av
	goto s
z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = aX
	goto b
k:
	goto z
u:
	G = d + 20
	goto v
}
func Fn5202(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, l, n, o, p, q, c, e, f, g, r, h int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	o = Fn5373(m, l0+108, d, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o & q
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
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
	r = *(*int32)(unsafe.Add(a, uint32(g+c<<2-8)))
	h = r
	goto g
}
func Fn5231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, d int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 74000869
	c = l1 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 2855
	} else {
	}
	if l1&524288 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+296))
		if b == 0 {
		} else {
			d = 0
			if b == d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
	return
}
func Fn5263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, f, g, q, c, h, j, r, d, s, k, t, l, n, o int32
	var i int32
	if l2 <= 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
	f = l1
	g = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	h = Fn10429(m, p, c+8, 1, c+4)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = r
e:
	m.G0 = c + 16
	if d < 0 {
		goto f
	}
	if d == 0 {
		i = e
		goto a
	}
	n = e + d
	o = g - d
	if 0 < o {
		e = n
		f = f + d
		g = o
		goto c
	}
	i = n
a:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
d:
	if h == 76 {
		goto g
	}
	j = h
h:
	*(*int32)(unsafe.Add(b, _consts[20])) = j
	d = -1
	goto e
g:
	j = 8
	goto h
f:
	if 0 < e {
		i = e
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[20]))
	k = s - 2
	if uint32(k) <= 73 {
		goto i
	}
	l = 1500
j:
	m.StepsLeft = a
	return 0 - l
i:
	t = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[103])))
	l = t
	goto j
}
func Fn5265(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, j, k, f, l, n, o int32
	_ = j
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn5126(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5245(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto g
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5126(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto k
}
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, e, f, p, c, g, i, q, d, r, j, s, k, l, n int32
	if l2 <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = 0
	e = l1
	f = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	g = Fn10431(m, o, c+8, 1, c+4)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = q
d:
	m.G0 = c + 16
	if d < 0 {
		goto e
	}
	l = h + d
	n = f - d
	if 0 < n {
		h = l
		e = e + d
		f = n
		goto b
	}
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
c:
	if g == 76 {
		goto f
	}
	i = g
g:
	*(*int32)(unsafe.Add(b, _consts[20])) = i
	d = -1
	goto d
f:
	i = 8
	goto g
e:
	r = *(*int32)(unsafe.Add(b, _consts[20]))
	j = r - 2
	if uint32(j) <= 73 {
		goto h
	}
	k = 1500
i:
	m.StepsLeft = a
	return 0 - k
h:
	s = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[103])))
	k = s
	goto i
}
func Fn5282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, f, j, k, l int32
	var d int64
	g = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 36)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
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
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	m.StepsLeft = a - 1
	i = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	e = 1
	m.StepsLeft = a - 1
	f = Fn5124(m, l0, i, int32(uint32(l1)>>(uint(e)%32))&e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if f != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return c
}
func Fn5316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, f, c, h, i, j, k, l, n, o, p, q, r, s, e int32
	d = 0
	if l0 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == h {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, i, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 0 {
		f = c
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == n {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, l1)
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
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = s
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn5334(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, d, l, n, e, o, p, q int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5434(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5332(m, g, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if e != 0 {
		goto i
	}
b:
	p = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn5075(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5335(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, d, l, n, e, o, p, q int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5434(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5332(m, g, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if e != 0 {
		goto i
	}
b:
	p = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn5075(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5343(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e, j, k, l, n int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto i
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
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
	h = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5344(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e, j, k, l, n int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto i
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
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
	h = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, d, e, i, p, k, f, q, j, r, s, l, t, u, v int32
	var w, g, n, x, y, h int32
	c = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if base.B2i32(l1 == c)|(base.B2i32(l0 == c)|base.B2i32(l2 == c)) != 0 {
		h = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if e == 0 {
		h = c
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5385(m, l2, d+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if i == 0 {
		h = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = 0
	q = m.G0
	j = q - 16
	m.G0 = j
	if base.B2i32(e == f)|base.B2i32(i == f) != 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = 0
	m.StepsLeft = a - 1
	t = Fn5106(m, s, i, k, l1, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn5107(m, e, i, k, l1, t, j+12)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if v == l {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(u)+16))
	g = w
b:
	m.G0 = j + 16
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n == 0 {
		h = g
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	h = g
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
c:
	m.StepsLeft = a
	return 0
}
func Fn5384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, f, b, e, h, g, i int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if f == 58 {
		goto a
	}
	b = d
	e = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	if e != 58 {
		goto d
	}
	g = l0 + b + 1
	i = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = b
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	goto a
d:
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b+(l0+1)))))
	b = b + 1
	e = h
	goto c
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, k, l, i, n, o, p, q, r, d, j, e int32
	f = 0
	g = 1
	if l3 == f {
		e = g
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	m.StepsLeft = a - 1
	c = Fn5429(m, l0, l1, l2, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = l - 2
	if i != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn5441(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	if d != 0 {
		goto e
	}
	j = -1
f:
	e = j
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	q = Fn5022(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto c
d:
	if i == 14 {
		goto g
	}
	d = f
	goto c
e:
	j = 0
	goto f
}
func Fn5476(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, g, e, b, h, f int32
	if l0 == 0 {
		goto a
	}
	d = 1
	g = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if uint32(d) < uint32(g-3) {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	if e == 0 {
		f = d
		goto b
	}
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch h {
	case 0:
		goto d
	default:
	case 9, 10, 13, 32:
		goto e
	}
a:
	f = 0
b:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a
	return 1
e:
	b = b + 1
	goto c
}
func Fn5502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var f, b, g, c, j, h, i, e int32
	f = -1
	if l1 == 0 {
		e = f
		goto a
	}
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(b)+16))
	if g != 0 {
		goto d
	}
b:
	i = *(*int32)(unsafe.Add(d, uint32(b)+20))
	if i != 0 {
		b = i
		goto c
	}
	e = 0
a:
	m.StepsLeft = a
	return e
d:
	c = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) < uint32(c+20) {
		goto f
	}
	j = *(*int32)(unsafe.Add(d, uint32(c)+4))
	if !(uint32(j) < uint32(l1)) {
		m.StepsLeft = a
		return 1
	}
f:
	h = *(*int32)(unsafe.Add(d, uint32(c)))
	if h != 0 {
		c = h
		goto e
	}
	goto b
	goto b
}
func Fn5524(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, j, h, i, k, d int32
	c = 0
	if l0 == c {
		d = c
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if b <= 0 {
			d = c
		} else {
			e = 1
			f = b - e
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
			g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			if b != e {
				j = *(*int32)(unsafe.Add(a, uint32(g+b<<2-8)))
				h = j
			} else {
				h = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
			i = g + f<<2
			k = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
			d = k
		}
	}
	return d
}
func Fn5535(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, e, h, i, j int32
	var d int64
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	e = Fn5530(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return c
}
func Fn5544(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d int32
	var e int64
	f = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = c - 1
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 216)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		d = 0
		base.MemoryFill(m, a+8, d, int32(208))
		*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(a))) = l0
		e = 0
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
		*(*int64)(unsafe.Add(b, uint32(a)+68)) = -1
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn5560(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, h, i, j, b int32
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
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	switch i - 9 {
	case 0, 4:
		b = a
		goto a
	default:
	}
	j = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	b = j
a:
	return b
b:
	d = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if d == 0 {
		b = a
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if 14 < uint32(f) {
		b = a
		goto a
	}
	g = int32(1) << (uint(f) % 32)
	if g&20986|g&11776 == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+12))
	return h
}
func Fn5592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, f, i, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+204))
	if uint32(l1) <= uint32(e) {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d)+208)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 8596405
	m.StepsLeft = a - 1
	Fn5521(m, l0, 25, 8736387, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	g = -1
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
e:
	*(*int32)(unsafe.Add(b, uint32(d)+208)) = l1 + f
	g = 0
	goto d
a:
	f = *(*int32)(unsafe.Add(b, uint32(d)+208))
	if uint32(f) <= uint32(e-l1) {
		goto e
	}
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn5724(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, h, d, i, j, e int32
	var f int64
	g = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = c - 1
	a = m.T0[g].(func(*base.Module, int32) int32)(m, 116)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, a, int32(0), int32(116))
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+44)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+52)) = f
	if l0 != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	m.StepsLeft = c
	return a
a:
	m.StepsLeft = c
	return 0
b:
	d = 0
	m.StepsLeft = c - 1
	Fn5484(m, d, d, d, 19, d)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = c
	return a
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = j
	goto d
}
func Fn5758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, d, n, o, e, f, g, h, p, i, j, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32, int32))(m, k, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = 1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == e {
		goto e
	}
	g = 2
f:
	if f == 1 {
		goto g
	}
	h = 4
h:
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = p - 4
	if base.B2i32(i == 0)|base.B2i32(i == 19) != 0 {
		goto i
	}
	j = h
j:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32))(m, n, o, j, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	goto c
e:
	g = e
	goto f
g:
	h = 3
	goto h
i:
	j = g
	goto j
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, f, g, d, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i != 47 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if j != 62 {
		goto a
	}
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+58)) = uint16(k)
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn5787(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, d, g, h, i, j, f, k, l, n, a int32
	e = -1
	if l0 == 0 {
		a = e
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		if c == 0 {
			a = e
		} else {
			d = 0
			g = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if g != 1 {
				a = d
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
				if h != 0 {
					a = d
				} else {
					i = *(*int32)(unsafe.Add(b, uint32(c)+12))
					if i != 0 {
						a = d
					} else {
						j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
						if j == 2 {
							a = d
						} else {
							f = 1
							k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
							if k != 0 {
								a = f
							} else {
								l = *(*int32)(unsafe.Add(b, uint32(l0)+164))
								if 0 < l {
									a = f
								} else {
									n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+58)))
									a = n & 1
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
func Fn5804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l, n int32
	_ = f
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5283(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5770(m, d, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j | 1
	m.StepsLeft = a - 1
	k = Fn5803(m, c, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 <= k {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5778(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = m.T0[l1].(func(*base.Module, int32) int32)(m, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn5265(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
}
func Fn5820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, d, j, k, e, c, l, n, o int32
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5022(m, 8723703)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5036(m, f, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5036(m, h, 8756649)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch k - 1 {
	case 0:
		goto d
	case 1:
		e = 1818
		goto c
	default:
	}
e:
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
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
c:
	c = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, e, c, c, d, l1, c, c, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
d:
	e = 3069
	goto c
}
func Fn5827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, f, e, h, i, j, k, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e&64 != 0 {
		goto b
	}
	if e&16777600 != 256 {
		c = d
		goto a
	}
	if e&33554432 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	h = Fn5990(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	j = Fn5989(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = j
	goto a
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	switch f - 1 {
	case 0:
		c = d
		goto a
	case 1:
		goto c
	default:
	}
	if f != 46 {
		goto b
	}
	c = d
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn5857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e, j, k, l, n, o, p, q, r int32
	m.StepsLeft = a - 1
	d = Fn5441(m, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = d
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	e = Fn5506(m, i, c, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, o, p, q, 16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	e = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, f, l1, l2, l3, l4, l5, l6, l7, l8)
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
	Fn5893(m, c, l1, c, l3, l4, l5, l6, c, l8)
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
func Fn5921(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != -599541215 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn5890(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	goto d
}
func Fn5947(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, j, k, l, n, e, f, g, o int32
	d = 0
	h = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	if l0 != 0 {
		goto c
	}
	e = d
	f = d
	g = 0
d:
	m.StepsLeft = a - 1
	Fn5484(m, g, e, f, 16, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = j + 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	e = k
	f = l
	g = n
	goto d
}
func Fn6022(m *base.Module, l0 int32) {
	a := m.M
	var b, h, r, s, g, c, d, f, t, k, u, v, e, l, n, o int32
	var p, i, q, j, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+16))
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = r - s
		if uint32(g) < 81 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(h)+16))
			d = g - 80
			f = 0
			if base.B2i32(c == f)|base.B2i32(d == f) != 0 {
				e = f
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)+20))
				if t&3 != 0 {
					e = f
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(c)+8))
					if uint32(k) < uint32(d) {
						e = f
					} else {
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - d
						u = *(*int32)(unsafe.Add(a, uint32(c)))
						*(*int32)(unsafe.Add(a, uint32(c))) = u + d
						v = *(*int32)(unsafe.Add(a, uint32(c)+12))
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = v - d
						e = d
					}
				}
			}
			if e != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(b)+36))
				n = l + e
				if uint32(n) < uint32(l) {
					o = -1
				} else {
					o = n
				}
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
				p = g - e
			} else {
				p = g
			}
			i = *(*int32)(unsafe.Add(a, uint32(h)+16))
			q = 0
			if base.B2i32(i == q)|base.B2i32(b == q) != 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + j
				w = *(*int32)(unsafe.Add(a, uint32(i)+8))
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + w
			}
		}
	}
	return
}
func Fn6056(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, j, h, i, k, d int32
	c = 0
	if l0 == c {
		d = c
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if b <= 0 {
			d = c
		} else {
			e = 1
			f = b - e
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
			g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			if b != e {
				j = *(*int32)(unsafe.Add(a, uint32(g+b<<2-8)))
				h = j
			} else {
				h = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
			i = g + f<<2
			k = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
			d = k
		}
	}
	return d
}
func Fn6058(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, g, f int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if b <= 0 {
		} else {
			c = 1
			d = b - c
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
			e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			if b != c {
				g = *(*int32)(unsafe.Add(a, uint32(e+b<<2-8)))
				f = g
			} else {
				f = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
			*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = 0
		}
	}
	return
}
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if f != 0 {
		g = f
	} else {
		g = l1
	}
	c = e + g
	m.StepsLeft = a - 1
	h = Fn10604(m, c, l2)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(d)+20))
		j = i - l3
		if uint32(i-c) < uint32(l3) {
			k = c
		} else {
			k = j + 1
		}
		l = k - e
		if 0 <= l {
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = l
			m.StepsLeft = a
			return 0
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
		m.StepsLeft = a
		return j
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
	m.StepsLeft = a
	return h
}
func Fn6154(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, K, L, N, O, P, Q, R, o, S, p, T, U int32
	var q, V, W, X, Y, r, s, t, u, Z, aa, v, ab, ac, ad, c int32
	var w, ae, aF, af, aG, aH, aI, aJ, aK, ag, x, y, ah, aL, g, aM int32
	var aN, aO, aP, l, n, f, ai, aj, ak, al, am, an, ao, z, ap, A int32
	var aq, ar, B, as, at, au, av, C, D, E, F, aw, ax, G, ay, az int32
	var aA, d, H, aB, aQ, aC, aR, aS, aT, aU, aV, aD, I, J, aE, aW int32
	var h, aX, aY, aZ, a0 int32
	_, _ = aO, aZ
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 0
	if base.B2i32(j == e)|base.B2i32(k == e) != 0 {
		g = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K == 0 {
		g = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	N = base.I32_rotl(L, int32(15))
	O = L ^ 15104
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if P != 0 {
		goto j
	}
	q = O
	V = N
k:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = q * 81
	Y = 7
	r = 5
	s = base.I32_rotl(X+base.I32_rotl(V+q*9, Y)*r, Y) * r
	t = s ^ X + base.I32_rotl(s, int32(14))
	u = t ^ s + base.I32_rotl(t, int32(26))
	Z = u ^ t + base.I32_rotl(u, r)
	aa = Z ^ u + base.I32_rotl(Z, int32(24))
	v = K - 1
	ab = aa & v
	ac = W + ab*20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		g = e
		goto a
	}
	c = ac
	w = 0
	ae = ad
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != aa|-2147483648 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aF == 0)|base.B2i32(af != k) != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH == 0 {
		goto g
	}
f:
	m.StepsLeft = b - 1
	aI = Fn10589(m, af, k)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK == 0 {
		goto g
	}
c:
	ag = w + (ab + 1)
	if ag&v != 0 {
		goto m
	}
	x = W
n:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		g = e
		goto a
	}
	ah = w + 1
	if uint32(ah) <= uint32((ag-y)&v) {
		c = x
		w = ah
		ae = y
		goto l
	}
	g = e
a:
	if g == l0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(i)+60))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	if base.B2i32(l == f)|base.B2i32(n == f) != 0 {
		h = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ai == 0 {
		h = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = base.I32_rotl(aj, int32(15))
	al = aj ^ 15104
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am != 0 {
		goto q
	}
	B = al
	as = ak
r:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = B * 81
	av = 7
	C = 5
	D = base.I32_rotl(au+base.I32_rotl(as+B*9, av)*C, av) * C
	E = D ^ au + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	aw = F ^ E + base.I32_rotl(F, C)
	ax = aw ^ F + base.I32_rotl(aw, int32(24))
	G = ai - 1
	ay = ax & G
	az = at + ay*20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		h = f
		goto b
	}
	d = az
	H = 0
	aB = aA
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != ax|-2147483648 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aQ == 0)|base.B2i32(aC != n) != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	aT = Fn10589(m, aC, n)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV == 0 {
		goto i
	}
d:
	aD = H + (ay + 1)
	if aD&G != 0 {
		goto t
	}
	I = at
u:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		h = f
		goto b
	}
	aE = H + 1
	if uint32(aE) <= uint32((aD-J)&G) {
		d = I
		H = aE
		aB = J
		goto s
	}
	h = f
b:
	if h != l0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aZ = Fn5120(m, aX, aY, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto v
	}
e:
	m.StepsLeft = b
	return
j:
	Q = P
	R = O
	o = k + 1
	S = N
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = (R + Q&255) * 9
	T = base.I32_rotl(p+S, int32(7)) * 5
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if U != 0 {
		Q = U
		R = p
		o = o + 1
		S = T
		goto w
	}
	q = p
	V = T
	goto k
x:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = aL
	goto a
g:
	goto x
m:
	x = c + 20
	goto n
o:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aO = Fn5120(m, aM, aN, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto p
	}
v:
	m.StepsLeft = b
	return
q:
	an = am
	ao = al
	z = n + 1
	ap = ak
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = (ao + an&255) * 9
	aq = base.I32_rotl(A+ap, int32(7)) * 5
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ar != 0 {
		an = ar
		ao = A
		z = z + 1
		ap = aq
		goto y
	}
	B = A
	as = aq
	goto r
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aW
	goto b
i:
	goto z
t:
	I = d + 20
	goto u
}
func Fn6185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = f + 1
		m.StepsLeft = b
		return
	}
	if l1 == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10467296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	m.StepsLeft = b
	return
}
func Fn6187(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = j
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn6158(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = Fn6157(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l0 != h {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto e
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6186(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, j, k, g, h, i, l, n, d int32
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(e)
	f = 8762000
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == e {
		d = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j != 3 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if k != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if g != 0 {
		goto c
	}
	h = 8762000
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	i = Fn5441(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if i == 0 {
		d = f
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(n)
	d = i
	goto a
c:
	h = g
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn6192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, k, e, l, n, g, o, h, i, j, p int32
	_ = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto a
	}
	e = l2
b:
	m.StepsLeft = b - 1
	l = Fn5011(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = e
	i = g
	j = o
d:
	if l2 != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	m.StepsLeft = b
	return l2
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = f + l2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(k) {
		h = d
		i = c
		j = f
		goto d
	}
	e = d
	goto b
c:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, i+j+16, l1, l2)
	goto f
}
func Fn6196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	var i int64
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
		*(*int32)(unsafe.Add(b, uint32(d)+8)) = h
		i = *(*int64)(unsafe.Add(b, uint32(l1)))
		*(*int64)(unsafe.Add(b, uint32(d))) = i
		m.StepsLeft = a
		return d
	}
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 3054
	*(*int32)(unsafe.Add(b, uint32(c))) = 3055
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	c = Fn10607(m, l0)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto d
	}
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn6221(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, e, g, h, i, j, k, l, n int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	if f&4 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+1088))
	if d == 0 {
		goto a
	}
	e = d - 1
	*(*int32)(unsafe.Add(a, uint32(c)+1088)) = e
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn6238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, j, i, k, l int32
	_ = l
	c = l5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		if e != -1 {
			f = e
			g = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = f + 1
				d = g + 4
				j = *(*int32)(unsafe.Add(b, uint32(d)))
				if h == j {
					f = h
					g = d
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(l4)+148)) = e
			i = *(*int32)(unsafe.Add(b, uint32(d-4)))
			*(*int32)(unsafe.Add(b, uint32(l4)+152)) = i
			k = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			l = Fn6245(m, l0, l1, l2, l3, l4, k, i)
			b = m.M
			a = m.StepsLeft
			c = d
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn6338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, h, i, d, g, j, k, e, l int32
	_ = j
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn6334(m, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	d = h
e:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn3120(m, g, 3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	e = d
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
	return e
c:
	e = -1
	goto b
d:
	d = -1
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn6339(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, i, j, f, k, l, n, o, p, q, d int32
	var r int64
	_ = o
	e = -2
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if h != 31153 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if i != 0 {
		goto d
	}
e:
	f = 0
	m.StepsLeft = a - 1
	Fn6326(m, c, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(b, uint32(c)+96))
	if base.B2i32(r == 0) == 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	o = Fn6330(m, c, 2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)+104))
	d = q
a:
	m.StepsLeft = a
	return d
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if j == 0 {
		d = e
		goto a
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	l = Fn6329(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto g
	}
	goto c
	goto c
}
func Fn6350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, h, f, i, g, j, k, d int32
	var l int64
	e = -1
	if l1 == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6318(m, c)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	j = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+77)) = uint8(j)
	k = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	l = *(*int64)(unsafe.Add(b, uint32(c)+64))
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = l
	d = g
a:
	m.StepsLeft = a
	return d
b:
	f = 0
	m.StepsLeft = a - 1
	Fn10345(m, f, 2, 8540342, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, e, d, h, i, j, k, l, n, o, p, c int32
	f = *(*int32)(unsafe.Add(b, _consts[36]))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[37]))
	e = g
d:
	if 0 < e {
		goto e
	}
f:
	c = 0
a:
	m.StepsLeft = a
	return c
c:
	e = 0
	goto d
e:
	d = -1
	m.StepsLeft = a - 1
	h = Fn1327(m, l0, l1, 8493629, 23)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn1327(m, l0, l1, 8471098, 12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1327(m, l0, l1, 8471111, 17)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn1327(m, l0, l1, 8469326, 12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		c = d
		goto a
	}
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn6408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, f, g, l, d, c, h, n, i, e int32
	j = *(*int32)(unsafe.Add(b, _consts[105]))
	if j == l0 {
		e = 1
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if uint32(l1) < uint32(f) {
			g = l1
		} else {
			g = f
		}
		l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		d = l
		c = k + g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = base.B2i32(c == 0)
			if c == 0 {
				e = h
				break
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if n != 0 {
				e = h
				break
			}
			i = 1
			d = d + i
			c = c - i
			continue
			break
		}
	}
	m.StepsLeft = a
	return e
}
func Fn6413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, f, d, g, h, i, j, k int32
	b = l0
	c = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = c + 4
		if uint32(l2) < uint32(f) {
			break
		}
		k = *(*int32)(unsafe.Add(e, uint32(c)))
		*(*int32)(unsafe.Add(e, uint32(b))) = k ^ 808464432
		b = b + 4
		c = f
		continue
		break
	}
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		g = b + d
		h = c + d
		if uint32(h) < uint32(l2) {
			i = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
			j = i ^ 48
			*(*uint8)(unsafe.Add(e, uint32(g))) = uint8(j)
			d = d + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return g
}
func Fn6429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, l, n, a, e, f, h, i, j, o, k, g int32
	d = 0
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	n = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	a = d
	e = l
	f = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if o != 0 {
		goto d
	}
	k = a
e:
	g = k
a:
	m.StepsLeft = b
	return g
c:
	if 214748364 < a {
		g = d
		goto a
	}
	h = a * 10
	i = int32(*(*int8)(unsafe.Add(c, uint32(f))))
	if i^2147483647 < h {
		g = d
		goto a
	}
	j = 1
	a = h + i
	e = e - j
	f = f + j
	goto b
d:
	k = 0 - a
	goto e
}
func Fn6445(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, c, f, j, g, k, l int32
	d = l0 - 8
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h != 0 {
		goto c
	}
d:
	e = l0 - 16
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6401(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = 0
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	g = j - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn6453(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, g, k, l, c, h, n, o, p int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = 1
	m.StepsLeft = b - 1
	i = Fn6398(m, e, d, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = i
	f = 1
	m.StepsLeft = b - 1
	g = Fn6398(m, f, 0, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = g
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c)
	m.StepsLeft = b - 1
	h = Fn6398(m, c, 0, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[107])) = h
		o = *(*int32)(unsafe.Add(a, uint32(h)+8))
		p = 2
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn6491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, e, f, j, k, g, l, c, n, o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	c = f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
a:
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
b:
	j = *(*int32)(unsafe.Add(a, uint32(d-8)))
	k = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	g = Fn6416(m, j, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	c = g
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, h, c, p, y, z, i, j, A, q, k, r, e, f, B int32
	var s, C, D, t, l, u, n, g, o, E, v, F, G, H, I, J int32
	var K, w int32
	_, _ = y, H
	x = m.G0
	d = x - 16
	m.G0 = d
	h = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto e
	}
	i = p
f:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(j+(A|i)<<2)))
	if q == -1 {
		goto a
	}
	k = q + j
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if r == c {
		n = k
		goto b
	}
	e = k
	f = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(B != i) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != C {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn10583(m, f+16, c+16, s)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		n = e
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == -1 {
		goto a
	}
	l = t + j
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u != c {
		e = l
		f = u
		goto g
	}
	n = l
b:
	g = n
h:
	if g == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	w = K
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
e:
	m.StepsLeft = b - 1
	y = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = z
	goto f
a:
	g = 0
	goto h
i:
	m.StepsLeft = b - 1
	o = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	v = 0
	m.StepsLeft = b - 1
	Fn4504(m, o, v, 3210, v)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	H = Fn4539(m, h, G, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		w = o
		goto j
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn6528(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, n, e, o, f, p, g, h, i, k, q, l, c, r, s int32
	var t, u int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if j == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	e = Fn5465(m, d, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if f == g {
		goto e
	}
	if f == 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	h = f
	i = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if k != q {
		goto i
	}
	l = 1
	if k != 0 {
		h = h + l
		i = i + l
		goto h
	}
	c = 1
a:
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = e
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	Fn5467(m, t, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
d:
	m.StepsLeft = a
	return
e:
	c = 1
	goto a
f:
	c = 0
	goto a
g:
	c = 0
	goto a
i:
	c = 0
	goto a
}
func Fn6532(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, j, b, k, l, g, d, h, e, f, n int32
	m.StepsLeft = a - 1
	Fn6533(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	b = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6533(m, l0, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if l == 1 {
		goto d
	}
e:
	d = b
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+24))
	if h != 0 {
		b = h
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+20))
	if l1 == e {
		goto g
	}
	if e != 0 {
		d = e
		goto f
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8686027, f)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = f
	goto a
d:
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if g != 0 {
		b = g
		goto a
	}
	goto e
g:
	b = 0
	goto a
}
func Fn6541(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, e, j, k, l, f, n, o, p, q, r int32
	m.StepsLeft = a - 1
	Fn4563(m, l0+16)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)+20))
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = i
	e = h * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn4563(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn4975(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if j != 0 {
		goto g
	}
b:
	f = 24
	c = c + f
	e = e - f
	goto e
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5395(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, f, i, d, j, k, l, n, g, o, p int32
	_ = o
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if e == 0 {
		goto b
	}
	g = e
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	o = Fn4550(m, g, base.I32_rotl(l1, int32(29)), c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	f = Fn4956(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = f
	d = 0
	m.StepsLeft = a - 1
	Fn4504(m, f, d, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn4516(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l0)+60))
		g = n
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn6546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p int32
	var d int64
	m.StepsLeft = b - 1
	c = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	h = Fn5022(m, g)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	l = Fn5022(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn6151(m, o, c)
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
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, d, j, k int32
	_ = f
	if l2 != 0 {
		goto c
	}
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[109]))
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8461360, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	f = Fn506(m, e, l1, l0)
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
	d = 0
	m.StepsLeft = a - 1
	Fn6161(m, d, l1, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, e, f, n, o, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn6559(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(i) <= 1 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f < e {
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
	d = base.B2i32(f < n)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	Fn4471(m, k, l1, 3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn6562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	c = m.T0[d].(func(*base.Module, int32) int32)(m, 80)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(80))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 12
	m.StepsLeft = a - 1
	f = Fn5022(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	h = Fn5022(m, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = h
	m.StepsLeft = a - 1
	j = Fn5022(m, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = j
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l
	goto c
}
func Fn6572(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e, p, q, r int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	i = Fn5469(m, h, 8437280, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn6573(m, i, c+15)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = e
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if p == 1 {
		goto e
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
	Fn6571(m, l1, d, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4987(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto d
e:
	q = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn6576(m, l1, c+15)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if j == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6577(m, l0-72, l3, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = l3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8407849, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	Fn4471(m, l, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn6582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, f, k, e, l, n, o, p int32
	_ = o
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn10596(m, c+16)
	b = m.M
	a = m.StepsLeft
	if g != h {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		e = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	f = j + 1
	if f == 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = k
a:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	o = Fn7647(m, n, 0, 8437280, e+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4474(m, 8447522, 0)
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
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, j, c, e, k, l, n, i, o, p, q, r, s, t int32
	var f int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == d {
		c = d
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		c = d
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	c = j
c:
	if c == 0 {
		f = d
		goto a
	}
	if l2 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if i == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+24)))
	if o != 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn7653(m, c, l1+16, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a - 1
	e = Fn5469(m, c, l1+16, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if l == 16 {
		f = d
		goto a
	}
	goto g
d:
	m.StepsLeft = a - 1
	s = Fn5468(m, c, l1+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = s
	goto a
}
func Fn6621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var d, l, n, o, g, p, h, q, i, j, e, r, s, b, f, t int32
	var k, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l&4 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = h + (q|l1)<<2
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == -1 {
		goto a
	}
	e = j + h
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l1 == r {
		goto f
	}
g:
	i = e + 12
	goto e
c:
	m.StepsLeft = c
	return
h:
	if b != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto c
b:
	goto h
a:
	b = 0
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(n) <= uint32(l1) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = o + l1<<4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p != 0 {
		b = g
		goto b
	}
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		b = e
		goto b
	}
	goto g
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	m.StepsLeft = c
	return
}
func Fn6681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, o, e, p, q int32
	_ = p
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	c = Fn2359(m, f, 68)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 7
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 0
	d = 60
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+88))
	m.StepsLeft = a - 1
	k = Fn2575(m, c+d, l1+d, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = 2
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn6676(m, c, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
f:
	if e == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	p = Fn6682(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = a
	return c
}
func Fn6696(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _, _, _, _, _, _, _ = e, h, k, o, r, u, x, z
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l0 != c {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	h = Fn2357(m, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	k = Fn2357(m, j, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	o = Fn6656(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	r = Fn6656(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	u = Fn6656(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	x = Fn6656(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)+84))
	m.StepsLeft = a - 1
	e = Fn2361(m, d, l0)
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
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, i, j, b int32
	if 198 <= uint32(l1) {
		goto d
	}
	if 7 < uint32(l2) {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l1<<5+l2<<2)+uint32(_consts[110])))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	i = Fn6670(m, l0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = i
	goto c
d:
	if l2-2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn6708(m, l0)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		b = d
		goto c
	}
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	goto f
}
func Fn6733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, b, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == d {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 == f {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	} else {
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	} else {
	}
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	return
}
func Fn6737(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = c + g
		if uint32(f) <= uint32(d) {
			break
		}
		h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		e = h - 9
		if base.B2i32(23 < uint32(e))|base.B2i32(int32(1)<<(uint(e)%32)&8388627 == 0) != 0 {
			break
		}
		c = c + 1
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + c
	m.StepsLeft = b
	return 0
}
func Fn6744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, f, c, i, j, k, l, d, g, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	c = l1 - f
	if uint32(h) < uint32(e+c) {
		goto a
	}
	d = e
	g = f
b:
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = c + d
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a - 1
	i = Fn6748(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	if i != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	d = l
	g = k
	goto b
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, g, c)
	goto d
}
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, e, f int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c != 60 {
		goto c
	}
	d = 1
	m.StepsLeft = a - 1
	i = Fn6743(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	e = l1 + d
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return f
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3421
	f = l1
	goto b
c:
	if c != 33 {
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn6743(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3427
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
d:
	e = l2
	goto e
}
func Fn6748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, c, i, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	e = h + (l1 - d) + 4096
	m.StepsLeft = a - 1
	c = Fn2323(m, d, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = c
	if c == 0 {
		f = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+124)) = f
		m.StepsLeft = a
		return f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c + e
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = c + (g - d)
	m.StepsLeft = a
	return 0
}
func Fn6754(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, h, c, i, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(e) < uint32(d+3) {
		goto a
	}
	c = d
b:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(i)
	j = int32(*(*uint16)(unsafe.Add(a, _consts[112])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 3
	m.StepsLeft = b
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b - 1
	f = Fn6748(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = h
	goto b
d:
	m.StepsLeft = b
	return 0
}
func Fn6784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		b = f
	} else {
		b = l1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3463
	return l1
}
func Fn6795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, f, d, g, j, h, l, n, o, k, c, p, q, r, s int32
	var t, u int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	e = l2 - l1
	f = l1
	d = i
	g = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j == 0 {
		k = d
		goto a
	}
	h = 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[45]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[45]))))
	if n == o {
		f = f + h
		d = d + h
		g = g - h
		goto b
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if r == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn6743(m, l0, l1, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	if t == 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return l2
a:
	c = k
	goto d
c:
	k = i + e
	goto a
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6730(m, p, l1, 18)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 3453
		m.StepsLeft = a
		return l1
	}
g:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3474
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a
	return l1 + (c - s)
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c
	goto i
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var c, d, b, f, g int32
	if l1&2097120 == 128 {
		goto b
	}
	if l1&2095104 == 55296 {
		goto c
	}
	c = 36
	if uint32(l1-64976) < 32 {
		b = c
		goto a
	}
	d = 65534
	if base.B2i32(l1&d != d)|base.B2i32(1114111 < uint32(l1)) != 0 {
		goto d
	}
	b = c
a:
	f = *(*int32)(unsafe.Add(e, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6730(m, f, l2, b)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
b:
	b = 6
	goto a
c:
	b = 40
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn6845(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, g, e, i, j, k, l, n, o, p, q, r, f, h, s int32
	var t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	g = d + 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i != j {
		g = e + 28
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6730(m, k, l, 9)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c == o {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c == q {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h != 0 {
		goto h
	}
i:
	if f != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn6731(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	goto k
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var e, f, i, a, d, j, g, h int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(c, uint32(e)+8))
	i = *(*int32)(unsafe.Add(c, uint32(e)))
	a = 0
	d = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a != f {
		goto c
	}
	g = 0
	if l2 == g {
		goto a
	}
	h = g
d:
	*(*int32)(unsafe.Add(c, uint32(l2))) = h
a:
	m.StepsLeft = b
	return base.B2i32(uint32(a) < uint32(f))
c:
	j = *(*int32)(unsafe.Add(c, uint32(d)))
	if l1 != j {
		a = a + 1
		d = d + 4
		goto b
	}
	if l2 != 0 {
		h = a
		goto d
	}
	goto a
	goto a
}
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, k, d, c, g, l, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	d = f<<2 + k - 4
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	g = c - 1
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 != l {
		d = d - 4
		c = g
		goto c
	}
	if l2 != 0 {
		i = g
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return j
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	j = base.B2i32(c != 0)
	goto b
d:
	h = 0
	if l2 == h {
		j = h
		goto b
	}
	i = 0
	goto a
}
func Fn6852(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, h, i, c, d, e, j, k, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	d = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != h {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j == 181 {
		goto e
	}
a:
	c = c + 1
	d = d + 4
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 2 {
		g = e
		goto d
	}
	goto a
	goto a
}
func Fn6856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, k, d, c, g, l, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	d = f<<2 + k - 4
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	g = c - 1
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 != l {
		d = d - 4
		c = g
		goto c
	}
	if l2 != 0 {
		i = g
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return j
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	j = base.B2i32(c != 0)
	goto b
d:
	h = 0
	if l2 == h {
		j = h
		goto b
	}
	i = 0
	goto a
}
func Fn6887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f == 2 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		if uint32(g) <= uint32(b) {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if h != 10 {
			} else {
				c = 1
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b + c
				i = *(*int32)(unsafe.Add(a, uint32(l1)))
				*(*int32)(unsafe.Add(a, uint32(l1))) = i + c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
		j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		d = base.B2i32(j == k)
	} else {
		d = 0
	}
	return d
}
func Fn6888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, l, d, e, f, n, o, p, g, q, h int32
	m.StepsLeft = a - 1
	c = Fn6857(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = c
	if c == 0 {
		goto c
	}
	h = c
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+41)))
	if j != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k
	e = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	f = 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[113]))))
	if o == 2 {
		d = d - f
		e = e + f
		goto e
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+41)) = uint8(p)
b:
	m.StepsLeft = a - 1
	g = Fn6914(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = g
	h = g
	goto d
}
func Fn6901(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	d = Fn2336(m, c, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	g = Fn2336(m, f, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn2336(m, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	n = Fn2336(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = n
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	q = Fn2336(m, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = q
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn6841(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	m.StepsLeft = a - 1
	v = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn6907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, x, n, i, o, y, c, p, q, r, z, A, f, B, C, D int32
	var s, t, j, E, F, G, u, H, I, J, K, L, v, w, N, O int32
	var P, g, d, Q, R, S, e, h, T, U, V, W, X, Y, Z, k int32
	l = 0
	x = m.G0
	n = 16
	i = x - n
	m.G0 = i
	o = i + 12
	y = m.G0
	c = y - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(o))) = l
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == p {
		f = p
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(z+r<<2-4)))
	f = A
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if B != 1 {
		g = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C != 2 {
		d = f
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = D - 178
	if base.B2i32(11 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&2371 == 0) != 0 {
		d = f
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn6853(m, l0, 181, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn6853(m, l0, 178, c+8)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto i
	}
	if j != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	g = J
a:
	if g != 0 {
		d = g
		goto c
	}
	e = 0
b:
	m.G0 = c + 16
	if e == 0 {
		k = l
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn6908(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if h == 0 {
		k = l
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6703(m, e, h)
	a = m.M
	b = m.StepsLeft
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	W = Fn2338(m, V, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	if W == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Y = Fn6713(m, h)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	k = Y
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return k
c:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != 181 {
		e = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != 2 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+92))
	e = S
	goto b
g:
	g = 0
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if K != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = L - 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(N) <= uint32(v) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	P = *(*int32)(unsafe.Add(a, uint32(O+v<<2)))
	g = P
	goto a
i:
	if j != 0 {
		goto n
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(t)+92))
	e = G
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(E) <= uint32(F) {
		goto f
	}
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	g = j
	goto a
e:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn6705(m, e, h)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	k = h
	goto d
}
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, p, c, j, k, l, d, e, f, n, q, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	c = p + i<<2 - 4
	j = i + 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	l = j - 1
	if l == k {
		g = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l1 == f)&base.B2i32(e == 2) != 0 {
		g = d
		goto a
	}
	n = 0
	if base.B2i32(197 < uint32(f))|base.B2i32(7 < uint32(e)) == n {
		goto c
	}
	o = l2 & 1
d:
	if base.B2i32(o != 0) == 0 {
		c = c - 4
		j = l
		goto b
	}
	g = n
a:
	m.StepsLeft = b
	return g
c:
	q = *(*int32)(unsafe.Add(a, uint32(f<<5+12487520+e<<2)))
	o = q & l2
	goto d
}
func Fn6920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, l, d, g, h, c, i, j, n, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	d = l + f<<2 - 4
	g = f + 1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g - 1
	if h != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
b:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == c {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(197 < uint32(i))|base.B2i32(7 < uint32(j)) == 0 {
		goto e
	}
	k = 0
f:
	if base.B2i32(k != 0) == 0 {
		d = d - 4
		g = h
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return c
e:
	n = *(*int32)(unsafe.Add(a, uint32(i<<5+12487520+j<<2)))
	k = n & 8
	goto f
}
func Fn6923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, s, l, c, n, o, t, p, q, u, v, e, w, x, y int32
	var f, z, A, g, d, h, i, r, B, C int32
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(s+k<<2-4)))
	c = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = c - 142
	if int32(1)<<(uint(n)%32)&61451 != 0 {
		goto e
	}
	o = 0
f:
	if base.B2i32(o|(base.B2i32(c == 44)|base.B2i32(c == 113)) == 0)&base.B2i32(c != 53) != 0 {
		goto a
	}
	if 145 == c {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q != 0 {
		goto j
	}
	e = 0
k:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w == 145 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	g = f
	d = z
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto p
	}
c:
	m.StepsLeft = b
	return
a:
	goto i
e:
	o = base.B2i32(uint32(n) <= 15)
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if t == 2 {
		goto a
	}
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u+q<<2-4)))
	e = v
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 2 {
		goto o
	}
	goto m
n:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = *(*int32)(unsafe.Add(a, uint32(A+i<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if B != 145 {
		g = h
		d = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if C != 2 {
		g = h
		d = i
		goto b
	}
	goto c
	goto c
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, c, h, d, r, e, f, g, i, j, k, l, s, t, n int32
	var u, v, o int32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(b, uint32(p)+96))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 37 {
		goto c
	}
	h = 0
d:
	if 36 < uint32(c) {
		goto e
	}
	d = c*40 + 10613120
f:
	r = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if r != 13 {
		goto a
	}
	e = d
	f = 8508688
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	i = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(g == i)|base.B2i32(g != j) == i {
		goto h
	}
	if base.B2i32(g == j) == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6662(m, q, 8635018, 13)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if l == 0 {
		n = 1
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(l)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = t
a:
	n = 0
i:
	if n != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	u = Fn6912(m, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	o = u
k:
	m.StepsLeft = a
	return o
c:
	h = c
	goto d
e:
	d = h
	goto f
h:
	k = 1
	e = e + k
	f = f + k
	goto g
b:
	m.StepsLeft = a
	return 0
j:
	o = 1
	goto k
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, e, g, h, i, j, d, k, l, b int32
	f = l5
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) <= uint32(e) {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = k + l*d
c:
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return base.B2i32(b != 0)
a:
	m.StepsLeft = c - 1
	h = Fn2363(m, l0)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	if h == 0 {
		b = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = j
	goto b
f:
	m.StepsLeft = c
	return 0
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	goto e
}
func Fn6948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, k, e, l, n, g, o, h, i, j, p int32
	_ = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto a
	}
	e = l2
b:
	m.StepsLeft = b - 1
	l = Fn5011(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = e
	i = g
	j = o
d:
	if l2 != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	m.StepsLeft = b
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = f + l2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(k) {
		h = d
		i = c
		j = f
		goto d
	}
	e = d
	goto b
c:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, i+j+16, l1, l2)
	goto f
}
func Fn6949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	m.StepsLeft = a - 1
	c = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto a
	}
	f = c
b:
	m.StepsLeft = a - 1
	n = Fn5011(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+12))
	i = f
	j = h
	k = p
d:
	if c != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = i
	m.StepsLeft = a
	return 0
a:
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g + c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(l) {
		i = e
		j = d
		k = g
		goto d
	}
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, j+k+16, l1, c)
	goto f
}
func Fn6963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, d, f, i, j, c, k, g int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	d = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if f == 0 {
		goto b
	}
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	switch k - 1 {
	case 0:
		goto d
	case 1, 2:
		d = c
		goto a
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3546
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	i = Fn6964(m, l0, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return i
	}
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if g != 0 {
		c = g
		goto c
	}
	d = c
	goto a
}
func Fn6970(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, w, g, h, i, j, r, x, s, e, k, l, t, n, o int32
	var p, q, u, y, v, f int32
	d = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if c == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if w != 1 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == h {
		goto e
	}
	if g == 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
	i = g
	j = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r != x {
		goto i
	}
	s = 1
	if r != 0 {
		i = i + s
		j = j + s
		goto h
	}
	e = 1
b:
	if e == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+36))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if k == l {
		goto d
	}
	t = 0
	if base.B2i32(k == t)|base.B2i32(l == t) != 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(k)+8))
	o = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if n == o {
		goto j
	}
	if n == 0 {
		goto k
	}
	if o == 0 {
		goto l
	}
	p = n
	q = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if u != y {
		goto n
	}
	v = 1
	if u != 0 {
		p = p + v
		q = q + v
		goto m
	}
	f = 1
c:
	if f == 0 {
		d = c
		goto a
	}
d:
	m.StepsLeft = a
	return base.B2i32(c == 0)
e:
	e = 1
	goto b
f:
	e = 0
	goto b
g:
	e = 0
	goto b
i:
	e = 0
	goto b
j:
	f = 1
	goto c
k:
	f = 0
	goto c
l:
	f = 0
	goto c
n:
	f = 0
	goto c
}
func Fn6980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e int32
	var a float64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	a = base.F64_div(base.F64_sub(base.F64_convert_i32_u(l1), base.F64_convert_i32_s(e)), base.F64_convert_i32_s(c))
	if base.F64_ge(a, float64(0)) == 0 {
		goto b
	}
	if base.F64_eq(base.F64_sub(a, base.F64_trunc(a)), float64(0)) != 0 {
		goto a
	}
b:
	return 0
a:
	return 1
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(d < 0)|base.B2i32(d != l1) != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, b, i, e, f, g, j, k, l int32
	d = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+24))
	if h == 0 {
		goto b
	}
	b = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)+8))
	switch i - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	j = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	*(*int32)(unsafe.Add(c, uint32(j))) = b
	*(*int32)(unsafe.Add(c, uint32(l0))) = 3551
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	k = Fn6984(m, l0, d)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return k
e:
	f = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if f != 0 {
		goto g
	}
	g = b
h:
	d = g
	goto a
d:
	e = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if e != 0 {
		b = e
		goto c
	}
	d = b
	goto a
g:
	g = f
	goto h
f:
	m.StepsLeft = a
	return 0
}
func Fn6993(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d, j, k, l, n, o int32
	_ = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == f {
		goto d
	}
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if g == 1 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2346(m, n, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if i == 11 {
		goto h
	}
	d = 0
i:
	j = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	m.StepsLeft = b - 1
	k = Fn2361(m, h, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	d = 32
	goto i
a:
	m.StepsLeft = b
	return
}
func Fn6997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, e, k, l, n, o, f int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
	f = l0
j:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn2344(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = g
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn2357(m, d, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	goto f
g:
	m.StepsLeft = a - 1
	k = Fn2357(m, e, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = k
	goto h
i:
	m.StepsLeft = a - 1
	n = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto j
}
func Fn7033(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, i, f, g, h, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = b & -261633
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		c = e | (b&261632 + 512)
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 262144 <= uint32(b) {
		goto b
	}
	g = 512
	if f != 1 {
		goto c
	}
	h = b&511 | g
d:
	c = h
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
e:
	return
b:
	if f != 1 {
		goto e
	}
	c = e | 512
	goto a
c:
	h = g
	goto d
}
func Fn7039(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, i, d, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = b
	} else {
	}
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == g {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(c))) = h
		i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		d = i
	} else {
		d = c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l0 == j {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	} else {
	}
	return
}
func Fn7046(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l, n, o, p int32
	_ = l
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	switch d - 3 {
	case 0, 1:
		goto c
	default:
	case 4:
		goto d
	case 5, 6, 7, 8, 9, 10:
		goto e
	case 11:
		goto f
	}
b:
	m.StepsLeft = a
	return
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn7042(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn7042(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	l = Fn2361(m, k, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn7042(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn7042(m, e)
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
}
func Fn7054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, c, k, l, n, o int32
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e != 3602 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	c = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, g, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(l)
	m.StepsLeft = b - 1
	n = Fn7061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return n
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f
	m.StepsLeft = b
	return l0 + 48
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c
	m.StepsLeft = b
	return 0
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, n, e, o, f, p, c, g, q, r, h, i, s, t int32
	var j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	if uint32(l2+3) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a - 1
	e = Fn7067(m, d+12, l3)
	b = m.M
	a = m.StepsLeft
	if e != 2097151 {
		goto d
	}
	f = 1
e:
	if f != 0 {
		goto a
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	g = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if 0 <= g {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn7067(m, c+12, l3)
	b = m.M
	a = m.StepsLeft
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = q
	i = r
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	m.G0 = c + 16
	j = i
h:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a - 1
	s = Fn7088(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	j = s
	goto h
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if 4294959296 <= uint32(l|n<<8-49088) {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	o = Fn7077(m, e)
	b = m.M
	a = m.StepsLeft
	f = o
	goto e
f:
	h = g
	i = l2 + 1
	goto g
i:
	m.StepsLeft = a
	return 0
}
func Fn7123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, o, c, p, i, j, q, e, k, r, s, t, f, g, l int32
	var u, v, n int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	c = o
a:
	if c == 0 {
		goto d
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == i {
		g = i
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if q != 2 {
		g = 0
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == e {
		f = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if r != 13 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	t = Fn6526(m, c, s)
	a = m.M
	b = m.StepsLeft
	f = t
c:
	g = f
b:
	m.StepsLeft = b - 1
	l = Fn7238(m, c, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v&64 != 0 {
		goto f
	}
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
e:
	m.StepsLeft = b
	return 0
f:
	n = 6
	goto g
}
func Fn7132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, k, f, g, h, l, c, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if l1 != 0 {
		goto b
	}
	if d != 2 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn5353(m, j, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = f
a:
	if l2 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	e = 2
	if d != e {
		f = e
		goto d
	}
	goto a
c:
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	h = 2
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	if l == h {
		goto g
	}
	c = 3
h:
	if uint32(c) < uint32(g) {
		goto i
	}
	i = c
j:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = i
	goto f
g:
	c = h
	goto h
i:
	i = g
	goto j
}
func Fn7138(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var h, i, o, d, j, p, q, r, s, e, k, f, g, l, t, n int32
	var c int32
	if l1 != 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p == 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r != 13 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 8576377
	if e == k {
		goto e
	}
	if e == 0 {
		goto f
	}
	f = e
	g = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l != t {
		goto h
	}
	n = 1
	if l != 0 {
		f = f + n
		g = g + n
		goto g
	}
	c = 1
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if o == i {
		goto i
	}
	d = 3
j:
	if uint32(d) < uint32(h) {
		goto k
	}
	j = d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto d
i:
	d = i
	goto j
k:
	j = h
	goto l
e:
	c = 1
	goto b
f:
	c = 0
	goto b
h:
	c = 0
	goto b
}
func Fn7154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, x, g, p, q, r, y, z, h, s, i, j, t, A, u, e int32
	var B, k, c, C, D, l, d, v, E, w, n, F, f int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o != 0 {
		goto g
	}
	g = 0
h:
	if g != 0 {
		goto i
	}
	p = l2
j:
	if l3 != 0 {
		goto k
	}
	q = p
l:
	m.StepsLeft = a - 1
	r = Fn5472(m, l1, l4, q)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto m
	}
	if r != 0 {
		goto n
	}
	h = 0
	if g != 0 {
		f = h
		goto a
	}
	s = 8680781
	if l2 == s {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	i = l2
	j = s
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if t != A {
		goto r
	}
	u = 1
	if t != 0 {
		i = i + u
		j = j + u
		goto q
	}
	e = 1
b:
	if e == 0 {
		f = h
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l4 != 0 {
		goto s
	}
d:
	k = l1 + 48
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	if c == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C != 0 {
		k = c
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if D == 0 {
		k = c
		goto e
	}
	w = c
t:
	n = w
u:
	if n == 0 {
		f = h
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(n)+8))
	f = F
a:
	m.StepsLeft = a
	return f
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(o)+24)))
	g = base.B2i32(x == 2)
	goto h
i:
	p = 0
	goto j
k:
	q = l2
	goto l
m:
	m.StepsLeft = a
	return 0
n:
	z = 1
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(z)
	m.StepsLeft = a
	return r
o:
	e = 1
	goto b
p:
	e = 0
	goto b
r:
	e = 0
	goto b
c:
	n = 0
	goto u
v:
	l = l1 + 48
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l)))
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if v == 0 {
		l = d
		goto f
	}
	m.StepsLeft = a - 1
	E = Fn5025(m, l4, v)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		l = d
		goto f
	}
	w = d
	goto t
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	if B != 0 {
		goto v
	}
	goto d
	goto d
}
func Fn7202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, l, n, o, e, p int32
	_ = h
	m.StepsLeft = b - 1
	c = Fn7128(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	h = Fn718(m, c, g)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
	m.StepsLeft = b - 1
	Fn6601(m, l0, j-16, d, d, d, 10610920)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 2 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn7205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, i, c, j, e, h, f, k int32
	d = 0
	if l0 == d {
		c = d
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)))
		if g == 0 {
			c = d
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(g)))
			c = i
		}
	}
	if c == 0 {
		m.StepsLeft = a - 1
		Fn6548(m, 11, 1)
		b = m.M
		a = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return -1
	}
	e = 0
	h = c + 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = *(*int32)(unsafe.Add(b, uint32(h)))
		if f != 0 {
			k = *(*int32)(unsafe.Add(b, uint32(f)+4))
			e = e + base.B2i32(k == 1)
			h = f + 24
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return 0
}
func Fn7206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, d, j, f, k, g, h, l int32
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(e)
	c = i
	d = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return base.B2i32(c == 0)
a:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = l
	d = h
	goto b
e:
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(g)
	h = g
	goto a
c:
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch j - 1 {
	case 0:
		goto f
	default:
		h = d
		goto a
	case 2, 3:
		f = 8415827
	}
g:
	m.StepsLeft = a - 1
	Fn6547(m, 3, f, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	goto d
f:
	if d == 0 {
		goto e
	}
	f = 8415667
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, e, a, g, h, d, i int32
	f = m.G0
	e = f - 16
	m.G0 = e
	if l0 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = l5
	a = 0
	m.StepsLeft = b - 1
	g = Fn5487(m, a, a, a, l0, l1, 21, l2, 2, a, a, l3, a, a, a, a, l4, l5)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 0 {
		goto d
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(c, uint32(l0)+40)) = l2
	goto c
a:
	m.StepsLeft = b
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	d = 0
	m.StepsLeft = b - 1
	Fn5484(m, d, d, d, 21, d)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(c, uint32(l0)+40)) = 2
	goto g
}
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, i, f, g, j, h int32
	d = 1
	e = l2 + d
	m.StepsLeft = a - 1
	b = Fn4981(m, d, l0, e&-8+24)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0 + e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	f = b + 16
	if l2 != 0 {
		base.MemoryCopy(m, f, l3, l2)
	} else {
	}
	g = l2 + f
	j = 58
	*(*uint8)(unsafe.Add(c, uint32(g))) = uint8(j)
	h = l0 + 1
	if h != 0 {
		base.MemoryCopy(m, g+1, l1, h)
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn7257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, r, c, s, t, u, i, v, w, d, f, x, j, k, l int32
	var n, g, y, o, p, q int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	c = r
a:
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 18 {
		goto d
	}
	g = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	switch y - 9 {
	case 0, 4:
		p = 1
		goto f
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if o != 0 {
		g = o
		goto e
	}
	p = 0
f:
	if p != 0 {
		goto g
	}
	q = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
i:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
d:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u == 18 {
		goto j
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = w
b:
	if d != 0 {
		goto k
	}
	n = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = n
	goto i
j:
	i = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if i != 0 {
		m.StepsLeft = a - 1
		v = Fn7579(m, i)
		b = m.M
		a = m.StepsLeft
		d = v
		goto b
	}
	d = 0
	goto b
k:
	f = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch x - 9 {
	case 0, 4:
		k = 1
		goto n
	default:
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if j != 0 {
		f = j
		goto m
	}
	k = 0
n:
	if k != 0 {
		goto o
	}
	l = 2
p:
	n = l
	goto l
o:
	l = 3
	goto p
g:
	q = 3
	goto h
}
func Fn7258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, c, h, i, f, j int32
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
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	c = g
a:
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch i - 9 {
	case 0, 4:
		goto d
	default:
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if f != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn7586(m, f, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	goto b
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto b
}
func Fn7266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, c, j, f, k, g, h, l int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	c = i
b:
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f)+24)))
	if k != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if int32(1)<<(uint(g)%32)&2462 != 0 {
		goto d
	}
	h = 0
e:
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return -1
	}
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn7648(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
d:
	h = base.B2i32(uint32(g) <= 11)
	goto e
}
func Fn7311(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, e, i, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	n = Fn5450(m, l, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn7335(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, k, l, n, f, o, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	f = 2
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if p == f {
		goto d
	}
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	goto a
d:
	g = 3
	goto e
}
func Fn7342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, c, j, k, l, f, g, n, o, h, p, q, r, s int32
	var t int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	c = i
b:
	if c == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + 16
	m.StepsLeft = a - 1
	g = Fn5241(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5245(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if h != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	r = Fn5022(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = r
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return -1
f:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4474(m, 8528543, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7384(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, f, d, j int32
	m.StepsLeft = a - 1
	Fn7422(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 1 {
		goto b
	}
	e = l0 + 44
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7422(m, c, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = c + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7422(m, d, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = d + 24
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	e = c + 24
	goto c
}
func Fn7388(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, e, i, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if e == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn7631(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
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
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7405(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, g, n, h, i, d, o, j, c, p, k, e, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f != 0 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(n)
	m.StepsLeft = a
	return
f:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+24)))
	i = 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(base.B2i32(h == i))
	if h != i {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn4504(m, l0, d, d, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if j == 0 {
		goto c
	}
	c = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p == 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if k != 0 {
		c = k
		goto g
	}
c:
	e = 0
i:
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6532(m, l0, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(f)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if g != 0 {
		goto f
	}
	goto e
b:
	m.StepsLeft = a
	return
h:
	e = c
	goto i
}
func Fn7436(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, o, f, p, c, q, r, g, h, s, i, j, k, l, t int32
	var n, u, v int32
	d = 0
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn689(m, c, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn7437(m, l1, n, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = e
		j = d
		k = d
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	n = r
	goto b
}
func Fn7451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, i, e, f, j, g, k, l, n int32
	_ = k
	if l1 == 0 {
		goto b
	}
	d = l2
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if uint32((i-7)&255) <= 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	d = d - 1
	c = c + 16
	goto c
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4930(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 0 {
		goto g
	}
	g = e
h:
	m.StepsLeft = a - 1
	k = Fn4552(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	f = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	g = f
	goto h
}
func Fn7506(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, h, c, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 8 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if uint32(g) < uint32(b+3) {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				c = h + b
				i = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(i)
				j = int32(*(*uint16)(unsafe.Add(a, _consts[117])))
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
				k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 3
			}
		}
	} else {
	}
	return
}
func Fn7518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, k, c, l, h, i, f, j, n, d, o, p, q, r, s int32
	var t, u int32
	e = 0
	if l0 == e {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	c = k
b:
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	f = 0
	if i == f {
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn2583(m, 10329312, h+16, i)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		d = f
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(j)+4))
	d = n
c:
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4474(m, 8528543, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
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
	o = *(*int32)(unsafe.Add(b, uint32(c)+60))
	p = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	s = Fn5022(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = s
	m.StepsLeft = a
	return 0
}
func Fn7550(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, f, g, q, r, s, d, h, t, i, e, u, j int32
	var k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f-16)))
	if g == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto a
	}
	h = 1
	t = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(h) < uint32(t-3) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if i == 0 {
		j = h
		goto e
	}
	e = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch u {
	case 0:
		goto g
	default:
	case 9, 10, 13, 32:
		goto h
	}
a:
	j = 0
e:
	k = j
i:
	if k != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
l:
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, uint32(f)+16))
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	goto b
g:
	k = 1
	goto i
h:
	e = e + 1
	goto f
j:
	l = 3
	goto k
}
func Fn7590(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, l, u, v, g, h, w, n, i, o, d, e, x, p int32
	var y, z, q, j, r, k, s, A, B, C, D int32
	_ = u
	t = m.G0
	c = t - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto f
	}
	g = l
g:
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = *(*int32)(unsafe.Add(a, uint32(h+(w|g)<<2)))
	if n == -1 {
		goto b
	}
	i = n + h
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if o == l1 {
		k = i
		goto c
	}
	d = i
	e = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(x != g) != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != y {
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn10583(m, e+16, l1+16, p)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		k = d
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == -1 {
		goto b
	}
	j = q + h
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r != l1 {
		d = j
		e = r
		goto h
	}
	k = j
c:
	s = k
i:
	if s == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8621174, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn4418(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto j
f:
	m.StepsLeft = b - 1
	u = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = v
	goto g
b:
	s = 0
	goto i
e:
	m.StepsLeft = b
	return
}
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, d, l, n, f, o, p, q, r, s, g, h, t int32
	var u, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 10 {
		goto c
	}
	d = l1
d:
	m.StepsLeft = a - 1
	l = Fn7621(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h < g {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn7479(m, l0-16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = base.B2i32(h < t)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + 8
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(f)+36))
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, f, o, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto b
}
func Fn7608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, l, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	i = Fn4539(m, l0, d, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	e = l - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7612(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, l, E, h, F, n, o, p, q, G, r, H, I int32
	var s, i, J, d, e, t, K, j, u, v, L, w, N, x, y, f int32
	var g, z, k, A int32
	var O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (B-int32(uint32(C^-1)>>30)&1)<<4+88)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	base.MemoryFill(m, c, l, int32(40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 12721856
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	h = c + 40
	m.StepsLeft = b - 1
	Fn4356(m, h, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = c + 72
	q = o << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+r)))
	s = I
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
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
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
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
	d = i
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(d+t)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	N = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = N
	x = 16
	y = d + x
	if y != i+q {
		d = y
		e = e + x
		goto g
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto i
}
func Fn7622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, f, k, g, l, n, o, h, p, c, q int32
	if l0 != 0 {
		goto b
	}
	d = l2
c:
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn5389(m, e, j, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto d
	}
	h = 8443007
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn5414(m, d, 0, h, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	m.StepsLeft = b
	return c
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = i
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	l = Fn5022(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = o
	goto e
}
func Fn7623(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, T, U, V, u, W, c, v, X, Y, k, l, Z, w, n int32
	var x, g, h, aa, y, ab, ac, z, o, A, p, q, ad, B, C, ae int32
	var D, E, F, G, af, H, ag, ah, I, r, ai, d, e, J, aj, s int32
	var K, L, ak, N, al, O, P, i, j, Q, t, R int32
	var am, an int64
	_, _ = W, X
	S = *(*int32)(unsafe.Add(a, _consts[118]))
	f = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if T == 1 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u != 0 {
		f = u
		goto f
	}
i:
	W = 12720284
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto j
	}
	k = v
k:
	l = *(*int32)(unsafe.Add(a, _consts[119]))
	Z = *(*int32)(unsafe.Add(a, _consts[120]))
	w = *(*int32)(unsafe.Add(a, uint32(l+(Z|k)<<2)))
	if w == -1 {
		goto a
	}
	n = w + l
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == c {
		p = n
		goto b
	}
	g = n
	h = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(aa != k) != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != ab {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn10583(m, h+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		p = g
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto a
	}
	o = z + l
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A != c {
		g = o
		h = A
		goto l
	}
	p = o
b:
	q = p
m:
	if q != 0 {
		goto n
	}
	B = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	C = l1 + 16
	m.StepsLeft = b - 1
	Fn4356(m, C, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto p
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == D {
		goto d
	}
	F = l1 + 48
	G = E << 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if af&2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if H == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+H)))
	I = ah
q:
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai != 1 {
		goto r
	}
	i = r
	j = F
	Q = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = an
	t = 16
	R = Q - t
	if R != 0 {
		i = i + t
		j = j + t
		Q = R
		goto s
	}
d:
	m.StepsLeft = b
	return
g:
	U = *(*int32)(unsafe.Add(a, uint32(f)+324))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if V == S {
		goto i
	}
	goto h
j:
	m.StepsLeft = b - 1
	X = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Y
	goto k
a:
	q = 0
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	B = ad
	goto o
p:
	m.StepsLeft = b
	return
e:
	I = l0 + 32
	goto q
r:
	d = r
	e = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	aj = *(*int32)(unsafe.Add(a, uint32(d+J)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	K = 8
	L = *(*int32)(unsafe.Add(a, uint32(d+K)))
	*(*int32)(unsafe.Add(a, uint32(e+K))) = L
	*(*int32)(unsafe.Add(a, uint32(e+J))) = aj
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if L&65280 != 0 {
		goto u
	}
v:
	N = 12
	al = *(*int32)(unsafe.Add(a, uint32(d+N)))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = al
	O = 16
	P = d + O
	if P != r+G {
		d = P
		e = e + O
		goto t
	}
	goto d
u:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto v
}
func Fn7624(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, h, i, j, k, l, f, g, n, o int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+24))
	e = *(*int32)(unsafe.Add(c, uint32(b)))
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(e)+8))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5434(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	b = d
	goto a
b:
	j = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if j == 5 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn7624(m, k)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if int32(1)<<(uint(f)%32)&214028 != 0 {
		goto d
	}
	g = 0
e:
	if g != 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+44))
	m.StepsLeft = a - 1
	Fn7624(m, n)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		b = d
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	g = base.B2i32(uint32(f) <= 17)
	goto e
}
func Fn7629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, f, h, i, v, w, j, g, k, l, x, y, n, z, A int32
	var B, C, D, E, L, F, G, N, o, p, q, H, O, I, d, r int32
	var s, J, P, K, e, t int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if u == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if f == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	if i == h {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if v == 0 {
		goto f
	}
	w = 1
	j = l0 + w
	g = f
	k = i - w
	l = v
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 0
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(k == x)|(base.B2i32(l != y)|base.B2i32(y == x)) != 0 {
		B = g
		C = l
		goto h
	}
	n = 1
	z = g + n
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		j = j + n
		g = z
		k = k - n
		l = A
		goto g
	}
	B = z
	C = 0
h:
	D = B
	E = C
i:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	F = E - L
j:
	if F != 0 {
		t = h
		goto c
	}
	G = l0 + i
	N = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if N != 58 {
		t = h
		goto c
	}
	o = G + 1
	if o == c {
		goto k
	}
	if o == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	p = o
	q = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if H != O {
		goto o
	}
	I = 1
	if H != 0 {
		p = p + I
		q = q + I
		goto n
	}
	d = 1
a:
	m.StepsLeft = a
	return base.B2i32(d != 0)
c:
	m.StepsLeft = a
	return t
d:
	if c == l0 {
		goto p
	}
	if c == 0 {
		goto q
	}
	if l0 == 0 {
		goto r
	}
	r = c
	s = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if J != P {
		goto t
	}
	K = 1
	if J != 0 {
		r = r + K
		s = s + K
		goto s
	}
	e = 1
b:
	t = base.B2i32(e != 0)
	goto c
e:
	F = 0
	goto j
f:
	D = f
	E = 0
	goto i
k:
	d = 1
	goto a
l:
	d = 0
	goto a
m:
	d = 0
	goto a
o:
	d = 0
	goto a
p:
	e = 1
	goto b
q:
	e = 0
	goto b
r:
	e = 0
	goto b
t:
	e = 0
	goto b
}
func Fn7634(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h, i, j, k, l, n int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	switch f - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
c:
	n = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = n
	goto b
e:
	m.StepsLeft = a - 1
	Fn7634(m, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
f:
	d = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if d == 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7632(m, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5434(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7633(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		b = i
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn7640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, s, t, i, u, e, c, v, j, k, f, l, w, g, n int32
	var o, x, p, q, d int32
	if l4 == 0 {
		d = 14
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5383(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn5022(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	if l3 != 0 {
		goto c
	}
	i = 0
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	if u == i {
		d = i
		goto a
	}
c:
	if l0 == 0 {
		goto e
	}
	e = 1
	m.StepsLeft = a - 1
	c = Fn6067(m, l0, -1, e)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(c == 0)|base.B2i32(l0 == c) != 0 {
		g = e
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v == 58 {
		goto f
	}
	l = c
g:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	g = base.B2i32(w&255 != 0)
d:
	n = g
h:
	if n != 0 {
		d = 14
		goto a
	}
	o = 0
	x = *(*int32)(unsafe.Add(b, uint32(l2)))
	if x != 0 {
		goto i
	}
	p = o
j:
	if l3 != 0 {
		goto k
	}
	q = p
l:
	d = q
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
e:
	n = -1
	goto h
f:
	j = 1
	k = c + j
	m.StepsLeft = a - 1
	f = Fn6067(m, k, -1, j)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(f == 0)|base.B2i32(k == f) != 0 {
		g = e
		goto d
	}
	l = f
	goto g
i:
	p = 14
	goto j
k:
	q = o
	goto l
}
func Fn7644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var o, g, c, p, q, h, d, f, i, j, k, r, l, e, n int32
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
f:
	g = l0 + 48
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		g = c
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q == 0 {
		g = c
		goto c
	}
	n = c
g:
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a
	return 0
h:
	h = l0 + 48
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f == 0 {
		h = d
		goto d
	}
	if l1 == f {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	if f == 0 {
		goto k
	}
	i = l1
	j = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if k != r {
		goto m
	}
	l = 1
	if k != 0 {
		i = i + l
		j = j + l
		goto l
	}
	e = 1
a:
	if e == 0 {
		h = d
		goto d
	}
	n = d
	goto g
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o != 0 {
		goto h
	}
	goto f
i:
	e = 1
	goto a
j:
	e = 0
	goto a
k:
	e = 0
	goto a
m:
	e = 0
	goto a
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, t, u, v, f, j, w, k, c, l, d, n, o, g, p int32
	var q, x, r, y, z, A, h, s, B int32
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if i == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if t != 13 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	v = Fn6526(m, l0, u)
	b = m.M
	a = m.StepsLeft
	f = v
b:
	if f != 0 {
		goto g
	}
	c = l1
h:
	l = l0 + 44
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	o = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if o == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if g == 0 {
		goto d
	}
	p = 0
	m.StepsLeft = a - 1
	q = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn10598(m, c, g, q)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		h = p
		goto a
	}
	r = c + q
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if y != 58 {
		h = p
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5025(m, r+1, n)
	b = m.M
	a = m.StepsLeft
	s = base.B2i32(z != 0)
j:
	if s != 0 {
		goto c
	}
	l = d + 24
	goto i
g:
	m.StepsLeft = a - 1
	j = Fn4728(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if j != 0 {
		goto k
	}
	k = l1
l:
	c = k
	goto h
e:
	m.StepsLeft = a
	return 0
k:
	k = j
	goto l
m:
	if l1 != c {
		goto n
	}
f:
	m.StepsLeft = a
	return d
c:
	goto m
a:
	s = h
	goto j
d:
	m.StepsLeft = a - 1
	A = Fn5025(m, n, c)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(A != 0)
	goto a
n:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, q, h, i, r, s, x, t, j, u, k, y, d, l, n int32
	var e, o, v, w, z, A, B, C, D, p, c, E, F, G int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = 0
	q = f + 16
	h = *(*int32)(unsafe.Add(b, uint32(f)+12))
	i = q + h
	if h != 0 {
		goto e
	}
	j = i
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if u == 46 {
		c = g
		goto a
	}
	k = l1 & 1048576
	if k != 0 {
		goto g
	}
h:
	d = f + 17
	l = 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = d - 1
	e = base.B2i32(uint32(j) <= uint32(n))
	if uint32(j) <= uint32(n) {
		c = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if o == 46 {
		goto j
	}
	if 63 < uint32(l&255) {
		c = e
		goto a
	}
	if k == 0 {
		goto c
	}
	if o == 45 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	D = Fn10485(m, o)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		c = e
		goto a
	}
c:
	p = l + 1
d:
	d = d + 1
	l = p
	goto i
b:
	m.StepsLeft = a
	return 0
m:
	if c != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[13]))
	if E != 0 {
		goto b
	}
	if l1&268435456 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4647(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto o
	}
	if l1&134217728 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
a:
	goto m
e:
	r = i - 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	x = base.B2i32(s == 46)
	if 253 < uint32(h-x) {
		c = g
		goto a
	}
	if s == 46 {
		goto q
	}
	t = i
r:
	j = t
	goto f
q:
	t = r
	goto r
g:
	m.StepsLeft = a - 1
	y = Fn10485(m, u)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		c = g
		goto a
	}
	goto h
j:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 46 {
		c = e
		goto a
	}
	w = 1
	if k == 0 {
		p = w
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d-2))))
	m.StepsLeft = a - 1
	A = Fn10485(m, z)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn10485(m, v)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		p = w
		goto d
	}
	c = e
	goto a
k:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if C != 0 {
		goto c
	}
	goto l
n:
	m.StepsLeft = a - 1
	Fn4647(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
		m.StepsLeft = a
		return -1
	}
o:
	m.StepsLeft = a
	return 0
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	m.StepsLeft = a
	return 0
}
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, h, l, i, d, e, j, q, r, n, o, p, f, g, s int32
	var t, u, v, w int32
	c = -252
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[121])) = 516
b:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[122])))
	h = 0
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1+16))))
	if l == h {
		f = k
		g = h
		goto a
	}
	i = l1 + 17
	d = k
	e = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j == 0 {
		goto g
	}
	if e == j {
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn10497(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	if q == r {
		goto c
	}
	f = d
	g = e
a:
	m.StepsLeft = a - 1
	s = Fn10497(m, g)
	b = m.M
	a = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	u = Fn10497(m, t)
	b = m.M
	a = m.StepsLeft
	if s-u != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(b, _consts[121])) = v
	if c == -84 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4464(m, 8192, 8585059, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	goto b
j:
	f = o
	g = h
	goto a
g:
	f = d
	g = e
	goto a
c:
	n = 1
	o = d + n
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if p != 0 {
		i = i + n
		d = o
		e = p
		goto f
	}
	goto j
h:
	c = c + 12
	goto d
i:
	m.StepsLeft = a
	return 0
}
func Fn7703(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, f, g int32
	var h, i int64
	c = -264
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = c + 12
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	if e != l1 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	i = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
}
func Fn7723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b int32
	if l1 == -1 {
		goto b
	}
	if l1 < -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if c != 0 {
		goto c
	}
	if 255 < uint32(l1) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	if b != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+uint32(_consts[131]))) = 127
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = l1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+b<<2)+uint32(_consts[131]))) = 0
	goto e
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, d, k, l, n, o, p, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if l2 < e {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if f < l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if l1 < g {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if h < l1 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if i != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n+l2<<2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+l1))))
	b = p
a:
	return b
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	d = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(d)%32))))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<(uint(d)%32))))
	return l
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, p, f, q, r, s, t, u, b, c, v int32
	var w, x, g, e, h, y, z, A, i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if l2 < j {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if k < l2 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if l1 < l {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if n < l1 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if o != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s+l2<<2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+l1))))
	b = u
a:
	c = b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	if c != w {
		goto e
	}
	g = 2130706432
f:
	e = l0 + c<<2
	h = 16
	y = *(*int32)(unsafe.Add(a, uint32(e+h)))
	z = *(*int32)(unsafe.Add(a, uint32(e+1040)))
	A = *(*int32)(unsafe.Add(a, uint32(e+2064)))
	i = g + y<<(uint(h)%32) + z<<8 + A
g:
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	f = 2
	q = *(*int32)(unsafe.Add(a, uint32(p+l2<<(uint(f)%32))))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1<<(uint(f)%32))))
	c = r
	goto c
d:
	i = c
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0+c<<2)+uint32(_consts[131])))
	g = x << 24
	goto f
}
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, n, b, d, i, y, o, p, j, q, r, k, z, s, t, l int32
	var u, v, e, f, w, x, g int32
	h = *(*int32)(unsafe.Add(c, uint32(l0)+uint32(_consts[137])))
	if 2 <= h {
		n = int32(uint32(h) >> 1)
		b = l1 - n
		d = l1 + h + (n ^ -1)
		if base.B2i32(b != d)|base.B2i32(l2 != l3) == 0 {
			m.StepsLeft = a - 1
			Fn7725(m, l0, b, l2, l4)
			c = m.M
			a = m.StepsLeft
		} else {
			if l3 < l2 {
				i = l2
			} else {
				i = l3
			}
			y = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			o = y - 1
			if i < o {
				p = i
			} else {
				p = o
			}
			if l2 < l3 {
				j = l2
			} else {
				j = l3
			}
			q = 0
			if q < j {
				r = j
			} else {
				r = q
			}
			if d < b {
				k = b
			} else {
				k = d
			}
			z = *(*int32)(unsafe.Add(c, uint32(l0)+4))
			s = z - 1
			if k < s {
				t = k
			} else {
				t = s
			}
			if b < d {
				l = b
			} else {
				l = d
			}
			u = 0
			if u < l {
				v = l
			} else {
				v = u
			}
			e = r
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if p < e {
					break
				}
				f = v
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f <= t {
						m.StepsLeft = a - 1
						Fn7725(m, l0, f, e, l4)
						c = m.M
						a = m.StepsLeft
						f = f + 1
						continue
					}
					break
					break
				}
				e = e + 1
				continue
				break
			}
		}
	} else {
		if l3 < l2 {
			w = l3
		} else {
			w = l2
		}
		if l2 < l3 {
			x = l3
		} else {
			x = l2
		}
		g = w
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if x < g {
				break
			}
			m.StepsLeft = a - 1
			Fn7725(m, l0, l1, g, l4)
			c = m.M
			a = m.StepsLeft
			g = g + 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn7745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, e, h, c, d, i int32
	m.StepsLeft = a - 1
	f = Fn7704(m, 4, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[138])))
	if e != 0 {
		goto c
	}
d:
	c = l2 << 2
	m.StepsLeft = a - 1
	d = Fn4990(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[138]))) = d
	if d == 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[139]))) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[140]))) = l2
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
e:
	base.MemoryCopy(m, d, l1, c)
	goto f
}
func Fn7758(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, f, e int32
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	a = Fn4990(m, 36)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 4047
	*(*int32)(unsafe.Add(b, uint32(a))) = 4048
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 4049
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 4050
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 4051
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 4052
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 4053
	e = a
a:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
}
func Fn7772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, k, f, l, n, g, o, p, h, q, c int32
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == -1 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == -1 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == -1 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == -1 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f<<16 | e<<24 | g<<8 | h
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn7773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, k, l, f, n, o, g, p, q, h, r, i, c int32
	d = 0
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == -1 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == -1 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g == -1 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == -1 {
		c = d
		goto a
	}
	i = 1
	if l0 == 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f<<8 | g<<16 | h<<24 | e
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var g, h, i, e, f, j, c, k, a, n, l int32
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(uint32(l1) <= uint32(l2)) == g {
		goto b
	}
	l = l2
c:
	m.StepsLeft = b
	return l
b:
	if l3 == 0 {
		a = l2
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l3))))
	if h == 0 {
		a = l2
		goto a
	}
	i = l1 - 1
	if uint32(i) <= uint32(l2) {
		a = l2
		goto a
	}
	e = l3 + 1
	f = l2
	j = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(d, uint32(l0+f))) = uint8(j)
	c = f + 1
	k = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if k == 0 {
		a = c
		goto a
	}
	if uint32(c) < uint32(i) {
		e = e + 1
		f = c
		j = k
		goto d
	}
	a = c
a:
	n = 0
	*(*uint8)(unsafe.Add(d, uint32(l0+a))) = uint8(n)
	l = a
	goto c
}
func Fn7899(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	f := m.M
	var j, t, h, n, o, p, k, a, c, u, b, q, d, r, e, g int32
	var s, v, w, l int32
	j = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	*(*int32)(unsafe.Add(f, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(f, uint32(h)+8)) = j
	n = h + 12
	o = h + 8
	p = *(*int32)(unsafe.Add(f, uint32(n)))
	k = *(*int32)(unsafe.Add(f, uint32(o)))
	if uint32(l1) <= uint32(k) {
		e = p
		g = k
		goto b
	}
	a = p
	c = k
f:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	u = int32(*(*uint8)(unsafe.Add(f, uint32(l0+c))))
	switch u - 43 {
	case 0:
		b = 4
		goto c
	default:
		e = a
		g = c
	case 2:
		goto g
	case 3:
		goto h
	case 5:
		goto i
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto j
	case 26, 58:
		goto k
	}
b:
	*(*int32)(unsafe.Add(f, uint32(o))) = g
	*(*int32)(unsafe.Add(f, uint32(n))) = e
	if int32(uint32(e)>>3)&1 == 0 {
		l = j
		goto d
	}
	s = *(*int32)(unsafe.Add(f, uint32(h)+8))
	if l1 != s {
		goto l
	}
e:
	w = *(*int32)(unsafe.Add(f, uint32(h)+12))
	l = w
d:
	m.G0 = h + 16
	m.StepsLeft = i
	return l
m:
	e = d
	g = l1
	goto b
c:
	switch b&60 | a&3 - 4 {
	case 0:
		goto n
	default:
		e = a
		g = c
		goto b
	case 2:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 12:
		goto s
	case 28:
		goto t
	case 29:
		goto u
	}
k:
	b = 32
	goto c
j:
	b = 264
	goto c
i:
	b = 8
	goto c
h:
	b = 16
	goto c
g:
	b = 132
	goto c
a:
	r = c + 1
	if l1 != r {
		a = d
		c = r
		goto f
	}
	goto m
r:
	d = a | 72
	goto a
o:
	if a&60 != 0 {
		e = a
		g = c
		goto b
	}
	d = a | 4
	goto a
u:
	if a&8 == 0 {
		e = a
		g = c
		goto b
	}
	d = a&448 | 2
	goto a
q:
	d = a | b | 64
	goto a
t:
	if a&8 == 0 {
		e = a
		g = c
		goto b
	}
	d = a&448 | 2
	goto a
p:
	if a&16 != 0 {
		goto v
	}
	q = a
w:
	d = q | b | 64
	goto a
s:
	if a&16 != 0 {
		e = a
		g = c
		goto b
	}
	if a&8 != 0 {
		d = a | b
		goto a
	}
	d = a&448 | b | 1
	goto a
n:
	if a&60 != 0 {
		e = a
		g = c
		goto b
	}
	d = a | b
	goto a
v:
	q = a&384 | 17
	goto w
l:
	v = int32(*(*uint8)(unsafe.Add(f, uint32(l0+s))))
	if v != 0 {
		l = j
		goto d
	}
	goto e
	goto e
}
func Fn7915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, j, e, f, g, k int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn4995(m, h, 1, l1, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4990(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(b, uint32(l0))) = c
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	m.StepsLeft = a
	return 1
c:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = e
	m.StepsLeft = a
	return e
d:
	base.MemoryCopy(m, c, f, g)
	goto e
}
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, n, t, o, d, p, g, q, r, h, i, j, e, s, k, l int32
	var c, u, v int32
	f = 0
	if l2 != 0 {
		goto c
	}
d:
	n = 0
	if base.B2i32(l0 == n)|base.B2i32(l1 == n) != 0 {
		c = f
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 0 {
		c = f
		goto a
	}
	o = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(g == 0)|base.B2i32(g != q) != 0 {
		k = g
		l = q
		goto b
	}
	r = 1
	h = p + r
	i = l1 + r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto b
	}
	s = 1
	if e == j {
		h = h + s
		i = i + s
		goto f
	}
	k = e
	l = j
b:
	if k-l != 0 {
		goto g
	}
	c = d
a:
	if c == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
g:
	o = d + 12
	goto e
h:
	m.StepsLeft = b
	return 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto j
}
func Fn7926(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(f) < 20 {
		c = 8739530
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g-10) < 4294967285 {
		c = 8754071
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 31 < uint32(h) {
		c = 8738765
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(i) < 5 {
		e = 1
		goto b
	}
	c = 8727373
a:
	d = 0
	m.StepsLeft = a - 1
	Fn7708(m, c, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	e = d
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
}
func Fn7939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, j, c, k, d, l, e, n, f, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if l2 < g {
		b = l3
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
		if h < l2 {
			b = l3
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
			if l1 < i {
				b = l3
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
				if j < l1 {
					b = l3
				} else {
					if l3 == -1 {
						c = 2130706432
					} else {
						c = l3
					}
					k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
					d = 2
					l = *(*int32)(unsafe.Add(a, uint32(k+l2<<(uint(d)%32))))
					e = *(*int32)(unsafe.Add(a, uint32(l+l1<<(uint(d)%32))))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
					if e == n {
						f = c
					} else {
						f = e
					}
					b = f
				}
			}
		}
	}
	return b
}
func Fn7950(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(0.75), base.F64_mul(a, a))
	}
	if base.F64_lt(a, float64(1.5)) != 0 {
		b = base.F64_add(a, float64(-1.5))
		c = base.F64_mul(base.F64_mul(b, b), float64(0.5))
	} else {
		c = float64(0)
	}
	return c
}
func Fn7963(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_le(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(1), base.F64_mul(a, base.F64_add(a, a)))
	}
	b = float64(1.5)
	if base.F64_le(a, b) != 0 {
		c = base.F64_add(base.F64_add(base.F64_mul(a, a), base.F64_mul(a, float64(-2.5))), b)
	} else {
		c = float64(0)
	}
	return c
}
func Fn7967(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, i, c, s, j, k, t, u, v, w, d, f, x, l, n, y float64
	var z, A, B, e, o float64
	var C, g, p, D, E, h, q, F int32
	if base.F64_eq(l0, float64(0)) != 0 {
		o = float64(1)
	} else {
		r = float64(0)
		if base.F64_lt(l0, r) != 0 {
			i = base.F64_neg(l0)
		} else {
			i = l0
		}
		if base.F64_lt(i, l1) == 0 {
			o = r
		} else {
			c = base.F64_mul(i, float64(3.141592653589793))
			C = m.G0
			g = C - 16
			m.G0 = g
			p = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
			if uint32(p) <= 1072243195 {
				if uint32(p) < 1045430272 {
					d = c
				} else {
					m.StepsLeft = a - 1
					s = Fn10510(m, c, float64(0), 0)
					b = m.M
					a = m.StepsLeft
					d = s
				}
			} else {
				if 2146435072 <= uint32(p) {
					d = base.F64_sub(c, c)
				} else {
					m.StepsLeft = a - 1
					D = Fn10509(m, c, g)
					b = m.M
					a = m.StepsLeft
					j = *(*float64)(unsafe.Add(b, uint32(g)+8))
					k = *(*float64)(unsafe.Add(b, uint32(g)))
					switch D&3 - 1 {
					case 0:
						m.StepsLeft = a - 1
						u = Fn10508(m, k, j)
						b = m.M
						a = m.StepsLeft
						d = u
					case 1:
						m.StepsLeft = a - 1
						v = Fn10510(m, k, j, 1)
						b = m.M
						a = m.StepsLeft
						d = base.F64_neg(v)
					case 2:
						m.StepsLeft = a - 1
						w = Fn10508(m, k, j)
						b = m.M
						a = m.StepsLeft
						d = base.F64_neg(w)
					default:
						m.StepsLeft = a - 1
						t = Fn10510(m, k, j, 1)
						b = m.M
						a = m.StepsLeft
						d = t
					}
				}
			}
			m.G0 = g + 16
			f = base.F64_div(c, l1)
			E = m.G0
			h = E - 16
			m.G0 = h
			q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
			if uint32(q) <= 1072243195 {
				if uint32(q) < 1045430272 {
					e = f
				} else {
					m.StepsLeft = a - 1
					x = Fn10510(m, f, float64(0), 0)
					b = m.M
					a = m.StepsLeft
					e = x
				}
			} else {
				if 2146435072 <= uint32(q) {
					e = base.F64_sub(f, f)
				} else {
					m.StepsLeft = a - 1
					F = Fn10509(m, f, h)
					b = m.M
					a = m.StepsLeft
					l = *(*float64)(unsafe.Add(b, uint32(h)+8))
					n = *(*float64)(unsafe.Add(b, uint32(h)))
					switch F&3 - 1 {
					case 0:
						m.StepsLeft = a - 1
						z = Fn10508(m, n, l)
						b = m.M
						a = m.StepsLeft
						e = z
					case 1:
						m.StepsLeft = a - 1
						A = Fn10510(m, n, l, 1)
						b = m.M
						a = m.StepsLeft
						e = base.F64_neg(A)
					case 2:
						m.StepsLeft = a - 1
						B = Fn10508(m, n, l)
						b = m.M
						a = m.StepsLeft
						e = base.F64_neg(B)
					default:
						m.StepsLeft = a - 1
						y = Fn10510(m, n, l, 1)
						b = m.M
						a = m.StepsLeft
						e = y
					}
				}
			}
			m.G0 = h + 16
			o = base.F64_div(base.F64_mul(base.F64_mul(l1, d), e), base.F64_mul(base.F64_mul(i, c), float64(3.141592653589793)))
		}
	}
	m.StepsLeft = a
	return o
}
func Fn7970(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_le(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(0.75), base.F64_mul(a, a))
	}
	if base.F64_le(a, float64(1.5)) != 0 {
		b = base.F64_add(base.F64_add(base.F64_mul(a, base.F64_mul(a, float64(0.5))), base.F64_mul(a, float64(-1.5))), float64(1.125))
	} else {
		b = float64(0)
	}
	return b
}
func Fn7977(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var g, c, d, e, b, f, i, j, h int32
	g = 0
	c = -7
	d = g
	e = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 == e {
		goto b
	}
	h = c + 7
	c = h
	d = d + 1
	e = int32(127)<<(uint(h)%32)&l0 + e
	goto a
c:
	m.StepsLeft = a
	return
b:
	b = c
	f = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 2 <= f {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7979(m, l0&127, l1)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn7979(m, int32(127)<<(uint(b)%32)&l0>>(uint(b)%32)|128, l1)
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		b = b - 7
		f = f - 1
		goto d
	}
f:
	m.StepsLeft = a
	return
}
func Fn7983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, d, i, j, f, k, l, n, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+13)))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+14)))
	*(*uint8)(unsafe.Add(b, uint32(d+256))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	*(*uint8)(unsafe.Add(b, uint32(d+512))) = uint8(n)
	g = 1
	e = e - g
	d = d + g
	goto a
b:
	m.StepsLeft = a - 1
	i = Fn7775(m, c+13, 3, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if i == 3 {
		goto d
	}
	f = 1
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn7985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, b, f, j, k, d, l, n, o, g, h, e int32
	i = m.G0
	b = i - 16
	m.G0 = b
	f = -1
	m.StepsLeft = a - 1
	j = Fn7775(m, b+15, 1, l0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		e = f
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
	l = base.B2i32(d == 0)
	*(*int32)(unsafe.Add(c, uint32(l2))) = l
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn7775(m, l1, d, l0)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
	if n != g {
		e = f
		goto b
	}
	h = g
d:
	e = h
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	h = 0
	goto d
}
func Fn8011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, i, o, f, b, j, k, l, n, g, p, q, h int32
	c = 0
	if l1 == c {
		h = c
		goto a
	}
	d = l1
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn8015(m, l1)
	a = m.StepsLeft
	f = int32(uint32(l1) >> (uint(o) % 32))
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f&1 != 0 {
		goto e
	}
	if b <= 0 {
		h = c
		goto a
	}
	k = int32(uint32(l0&l1) >> (uint(e) % 32))
	if 32 <= uint32(b) {
		goto f
	}
	l = k * 255
	n = -1
	g = int32(int64(n<<(uint(b)%32)) ^ int64(n))
	if 8 <= uint32(b) {
		goto g
	}
	q = base.I32_div_u_s(int32(uint32(g)>>1)+l, g)
	h = q
a:
	m.StepsLeft = a
	return h
c:
	i = 1
	d = int32(uint32(d) >> (uint(i) % 32))
	e = e + i
	goto b
e:
	j = 1
	f = int32(uint32(f) >> (uint(j) % 32))
	b = b + j
	goto d
f:
	m.StepsLeft = a
	return int32(uint32(k) >> 24)
g:
	p = base.I32_div_u_s(l, g)
	m.StepsLeft = a
	return p
}
func Fn8036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, h, i, j, k, c, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn7711(m, e, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = j
d:
	if c != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	h = Fn7712(m, e, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		goto d
	}
c:
	m.StepsLeft = b
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = 0
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn7746(m, c, l0, f, f, n, o, p, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = l
	goto a
	goto a
}
func Fn8073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, f, c, l, d, n, g, o, h, p, i, q, r, j int32
	e = 0
	k = m.G0
	f = 16
	c = k - f
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn7906(m, l, l0+f, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	j = e
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	g = m.T0[l2].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	i = g
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = i
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = 0
	m.StepsLeft = a - 1
	Fn10345(m, h, 2, 8427962, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = h
	goto e
}
func Fn8130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, i int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
		return c
	}
	switch l1 - 1 {
	case 0:
		d = *(*int32)(unsafe.Add(a, _consts[142]))
		return d
	case 1:
		e = *(*int32)(unsafe.Add(a, _consts[143]))
		return e
	case 2:
		f = *(*int32)(unsafe.Add(a, _consts[144]))
		return f
	case 3:
		g = *(*int32)(unsafe.Add(a, _consts[145]))
		return g
	case 4:
		h = *(*int32)(unsafe.Add(a, _consts[146]))
		return h
	default:
		if l1 <= 0 {
			b = 12505892
		} else {
			b = 12616612
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		return i
	}
}
func Fn8176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, y, n, j, c, d, o, S, z, T, U, V, W, A, p, B int32
	var X, C, D, g, q, E, F, Y, r, k, G, h, s, H, I, t int32
	var u, J, K, Z, v, l, L, i, w, N, O, e, f, x, aa, P int32
	var ab, ac, ad, ae, Q int32
	R = m.G0
	y = 16
	n = R - y
	m.G0 = n
	j = n + 8
	c = j
	d = l1 + y
	o = 2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o != 0 {
			S = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
			z = 1
			T = *(*int32)(unsafe.Add(a, uint32(d)))
			U = int32(uint32(T) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(U)
			V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(W)
			A = 4
			c = c + A
			d = d + A
			o = o - z
			continue
		}
		break
		break
	}
	p = 10822384
	B = 56
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = int32(uint32(X)>>3) & 63
	if uint32(C) < uint32(B) {
		D = B
	} else {
		D = 120
	}
	g = D - C
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = 3
	F = q + g<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = F
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Y + base.B2i32(uint32(F) < uint32(q)) + int32(uint32(g)>>29)
	r = int32(uint32(q)>>(uint(E)%32)) & 63
	k = 64 - r
	if uint32(g) < uint32(k) {
		s = 0
		H = r
	} else {
		G = l1 + 24
		if k != 0 {
			base.MemoryCopy(m, r+G, p, k)
		} else {
		}
		m.StepsLeft = b - 1
		Fn8175(m, l1, G)
		a = m.M
		b = m.StepsLeft
		h = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(g) <= uint32(h+63) {
				break
			}
			m.StepsLeft = b - 1
			Fn8175(m, l1, p+h)
			a = m.M
			b = m.StepsLeft
			h = h - -64
			continue
			break
		}
		s = h
		H = 0
	}
	I = g - s
	if I != 0 {
		base.MemoryCopy(m, l1+H+24, p+s, I)
	} else {
	}
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = 64
	K = u + J
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = K
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Z + base.B2i32(uint32(K) < uint32(u)) + 0
	v = int32(uint32(u)>>3) & 63
	l = J - v
	if uint32(t) < uint32(l) {
		w = 0
		N = v
	} else {
		L = l1 + 24
		if l != 0 {
			base.MemoryCopy(m, v+L, j, l)
		} else {
		}
		m.StepsLeft = b - 1
		Fn8175(m, l1, L)
		a = m.M
		b = m.StepsLeft
		i = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(t) <= uint32(i+63) {
				break
			}
			m.StepsLeft = b - 1
			Fn8175(m, l1, j+i)
			a = m.M
			b = m.StepsLeft
			i = i - -64
			continue
			break
		}
		w = i
		N = 0
	}
	O = t - w
	if O != 0 {
		base.MemoryCopy(m, l1+N+24, j+w, O)
	} else {
	}
	e = l0
	f = l1
	x = 4
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if x != 0 {
			aa = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
			P = 1
			ab = *(*int32)(unsafe.Add(a, uint32(f)))
			ac = int32(uint32(ab) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(e+P))) = uint8(ac)
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
			*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(ad)
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
			*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ae)
			Q = 4
			e = e + Q
			f = f + Q
			x = x - P
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = n + 16
	m.StepsLeft = b
	return
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, e, h, f, i, j, k, l, g int32
	b = l0
	c = l1
	e = int32(uint32(l2+3) >> 2)
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if e != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
			f = 1
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			j = int32(uint32(i) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(j)
			k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
			*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(k)
			l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(l)
			g = 4
			b = b + g
			c = c + g
			e = e - f
			continue
		}
		break
		break
	}
	m.StepsLeft = d
	return
}
func Fn8189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3766243637369397544
	return
}
func Fn8193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0))) = 7640891576956012808
	return
}
func Fn8194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1060366662362279074
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 3098927326965381290
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -4729309413028513390
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -7626776825740460061
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -7622211418569250115
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2563595384472711505
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6965556091613846334
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2463787394917988140
	return
}
func Fn8195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1230299281376055969
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4583966954114332360
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 8638871050018654530
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1111592415079452072
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 7466358040605728719
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2160240930085379202
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8350123849800275158
	*(*int64)(unsafe.Add(a, uint32(l0))) = -8341449602262348382
	return
}
func Fn8207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c int32
	b = l1&7 | (base.B2i32(l1+l2 != 1600) | base.B2i32(1599 < uint32(l1-1)))
	if b != 0 {
	} else {
		base.MemoryFill(m, l0, int32(0), int32(200))
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+200)) = l1
	}
	if b != 0 {
	} else {
		c = 6
		*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = l3
	}
	return
}
func Fn8218(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 10825504
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 24
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8217(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8217(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+24, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 24
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8217(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8217(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+24, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 4
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, e, h, i, f, j, k, l, g int32
	b = l0
	c = l1
	e = int32(uint32(l2+3) >> 2)
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if e != 0 {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(h)
			i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
			*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(i)
			f = 1
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			k = int32(uint32(j) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(k)
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
			g = 4
			b = b + g
			c = c + g
			e = e - f
			continue
		}
		break
		break
	}
	m.StepsLeft = d
	return
}
func Fn8222(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 10825504
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 28
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8221(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8221(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+28, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 28
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8221(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8221(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+28, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn8226(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 10825504
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 40
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8225(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8225(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+40, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 40
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8225(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8225(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+40, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 8
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn8227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4336155066020087143
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -8526495038839145832
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 8526495042105434608
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn8230(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 10825504
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 48
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8229(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8229(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+48, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 48
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8229(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8229(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+48, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 10
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn8236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l1 != 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	d = Fn8355(m, l0, l2, 8686182)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if 63 < uint32(e) {
		goto c
	}
	f = -2000
	g = *(*int32)(unsafe.Add(b, uint32(c)+100))
	h = e << 3
	if h+8 <= g {
		goto d
	}
	i = 0
e:
	if g < h {
		goto f
	}
	j = i
g:
	k = j
h:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return -1
b:
	k = d
	goto h
c:
	m.StepsLeft = a
	return -2000
d:
	i = f
	goto e
f:
	j = f
	goto g
}
func Fn8270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var f, b, d, i, c, e, j, g int32
	f = l0 + l1
	if l3 != 0 {
		b = l0
		d = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(b) {
				g = d
				break
			}
			i = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
			b = b + 1
			d = (d ^ i) * 16777619
			continue
			break
		}
	} else {
		c = l0
		e = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(c) {
				g = e
				break
			}
			j = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
			c = c + 1
			e = j ^ e*16777619
			continue
			break
		}
	}
	m.StepsLeft = a
	return g
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.StepsLeft
	h := m.M
	var f, b, c int32
	var d, i, e, j, g int64
	f = l0 + l1
	if l3 != 0 {
		b = l0
		d = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(b) {
				g = d
				break
			}
			i = int64(*(*uint8)(unsafe.Add(h, uint32(b))))
			b = b + 1
			d = (d ^ i) * 1099511628211
			continue
			break
		}
	} else {
		c = l0
		e = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(c) {
				g = e
				break
			}
			j = int64(*(*uint8)(unsafe.Add(h, uint32(c))))
			c = c + 1
			e = j ^ e*1099511628211
			continue
			break
		}
	}
	m.StepsLeft = a
	return g
}
func Fn8280(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var h, e, i, f, d, c, j, g int32
	h = m.G0
	e = h - 16
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = i * 9
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = (int32(uint32(f)>>11) ^ f) * 32769
	d = l0
	c = 3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != -1 {
			j = int32(*(*uint8)(unsafe.Add(b, uint32(e+12+c))))
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(j)
			g = 1
			d = d + g
			c = c - g
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, f, s, t, g, u, v, h, w, i, x, y, j, z int64
	var A, k, B, C, D, E, F, l int64
	var G, n, c, e, o, H, d int32
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = 0
	G = m.G0
	n = 16
	c = G - n
	m.G0 = c
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = s ^ (t - l5)
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	h = u ^ (v + l5)
	m.StepsLeft = b - 1
	Fn10625(m, c, g, f, h, f)
	a = m.M
	b = m.StepsLeft
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + n
	*(*int64)(unsafe.Add(a, uint32(l1))) = p + q ^ (r + (w ^ h*g))
	e = 16
	o = l4 + e
	i = 0
	H = m.G0
	d = H - e
	m.G0 = d
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int64)(unsafe.Add(a, uint32(o)+8))
	j = x ^ (y - l5)
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	A = *(*int64)(unsafe.Add(a, uint32(o)))
	k = z ^ (A + l5)
	m.StepsLeft = b - 1
	Fn10625(m, d, j, i, k, i)
	a = m.M
	b = m.StepsLeft
	B = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + e
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = D + E ^ (B ^ k*j + F)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	m.StepsLeft = b
	return
}
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, p, c, d, e, q, r, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if uint32(h) < uint32(l4) {
		goto e
	}
	if l4 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l3, l4)
a:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	c = l0
	d = l0
	e = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	base.MemoryFill(m, l0, int32(0), g)
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = q ^ 54
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(r)
	f = 1
	c = c + f
	d = d + f
	e = e - f
	goto f
}
func Fn8382(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, i, j, c, g, k, h, l, n int32
	d = l0 - 16
	e = l0 - 12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto a
	}
b:
	c = l0 - 4
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn8361(m, i, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		goto b
	}
e:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if h != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto d
f:
	base.MemoryFill(m, g, int32(0), h)
	goto g
}
func Fn8394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, e, k, l, n, f, g, o int32
	_ = k
	h = l2
	if l1&128 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(j) {
		f = d
		g = c
		goto d
	}
	e = d
e:
	m.StepsLeft = b - 1
	k = Fn5011(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = e
	g = n
d:
	*(*uint8)(unsafe.Add(a, uint32(f+g+15))) = uint8(h)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	goto b
c:
	e = 1
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn8403(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, g, c, h int32
	var i, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = g
	d = 1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(c) < uint32(f) {
			h = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			c = c + 1
			d = d + base.I64_extend_i32_u(base.B2i32(-65 < h))
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = d
	m.StepsLeft = b
	return
}
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, d, e, h, j, i int32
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
		j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(h))) = j
		i = 1
		b = b + i
		d = d + 4
		e = e - i
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn8440(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, l, c, d, e, n, o, p, g, q, h, i, j, r, s int32
	var t int32
	_ = s
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = f
	l = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	c = k
	d = l
	e = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return e
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 0 {
		goto f
	}
	h = e
g:
	i = 1
	c = c - i
	d = d + i
	e = h
	goto c
b:
	m.StepsLeft = a
	return 0
f:
	h = g
	goto g
e:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	s = m.T0[j].(func(*base.Module, int32) int32)(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, e, l, n, f, g, h, o, p int32
	if base.B2i32(1 < l3-l0)&base.B2i32(2 <= uint32(l2)) == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	c = j | k<<8
	if c == 65534 {
		goto c
	}
	f = 2
	if uint32(l1) <= uint32(f) {
		goto d
	}
	g = l1
e:
	if c == 65279 {
		goto f
	}
	h = l1
g:
	m.StepsLeft = a - 1
	o = Fn8473(m, l0, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	i = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a
	return i
c:
	d = 2
	if uint32(l1) <= uint32(d) {
		goto h
	}
	e = l1
i:
	m.StepsLeft = a - 1
	l = Fn8472(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
h:
	e = d
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	g = f
	goto e
f:
	h = g
	goto g
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var c, e, b, f, d, g, h int32
	c = l2
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= b {
		goto d
	}
	f = b + (c - 1)
	d = int32(uint32(f) >> 1)
	g = int32(*(*uint16)(unsafe.Add(i, uint32(l1+f&-2))))
	if l0 < g {
		goto e
	}
	if uint32(l0) <= uint32(g) {
		h = d
		goto a
	}
	b = d + 1
	goto c
f:
	m.StepsLeft = a
	return h
a:
	goto f
d:
	h = -1
	goto a
e:
	c = d
	e = b
	goto b
}
func Fn8569(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, d, k, l, n, o, e, p, q, r int32
	_ = h
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c&15 != 0 {
		goto b
	}
	d = c
c:
	if d&16 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 15, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if !(0 <= n) {
		m.StepsLeft = a
		return -1
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	q = m.T0[e].(func(*base.Module, int32) int32)(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, -1, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		d = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn8580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, c, e, f, g int32
	a = l3
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == c {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(d, uint32(a))))
	if e <= l0 {
		goto d
	}
b:
	a = a + 6
	c = c + 1
	goto c
a:
	m.StepsLeft = b
	return base.B2i32(uint32(c) < uint32(l2))
e:
	g = int32(*(*uint16)(unsafe.Add(d, uint32(a+4))))
	*(*int32)(unsafe.Add(d, uint32(l1))) = g + (l0 - e)
	goto a
d:
	f = int32(*(*uint16)(unsafe.Add(d, uint32(a+2))))
	if uint32(l0) <= uint32(f) {
		goto e
	}
	goto b
	goto b
}
func Fn8664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, j, l, n, f, o, k, p, q, r, g int32
	h = 0
	c = 28
	d = h
	e = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= c {
		goto d
	}
	if d&1 != 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 48, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
a:
	m.StepsLeft = a
	return g
d:
	i = int32(uint32(l0)>>(uint(c)%32)) & 15
	j = base.B2i32(i != 0) | d
	if j&1 != 0 {
		goto e
	}
	k = e
f:
	c = c - 4
	d = j
	e = k
	goto c
e:
	l = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[147]))))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f < 0 {
		g = f
		goto a
	}
	k = f
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn8669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var a, c, d, f, g, j, h, i int32
	a = l1
	c = 28
	d = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 0 <= c {
			f = int32(uint32(l0)>>(uint(c)%32)) & 15
			g = base.B2i32(f != 0) | d
			if g&1 != 0 {
				j = int32(*(*int8)(unsafe.Add(e, uint32(f)+uint32(_consts[147]))))
				*(*int32)(unsafe.Add(e, uint32(a))) = j
				h = a + 4
			} else {
				h = a
			}
			a = h
			c = c - 4
			d = g
			continue
		}
		break
		break
	}
	if d&1 != 0 {
		i = a
	} else {
		*(*int32)(unsafe.Add(e, uint32(a))) = 48
		i = a + 4
	}
	m.StepsLeft = b
	return i
}
func Fn8677(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, f, g, l, a, n, h, i, o, p, b, j, k int32
	if uint32(l0) <= 180 {
		goto a
	}
	g = int32(uint32(l0)>>16) ^ l0
	l = base.I32_rem_u_s(g*73244475, int32(306))
	a = int32(*(*int16)(unsafe.Add(c, uint32(l<<1)+uint32(_consts[148]))))
	if a <= 0 {
		goto b
	}
	n = base.I32_rem_u_s((a^g)*73244475, int32(1601))
	h = n
c:
	i = h << 3
	o = *(*int32)(unsafe.Add(c, uint32(i)+uint32(_consts[149])))
	if l0 == o {
		goto d
	}
	b = -1
e:
	if b == -1 {
		goto f
	}
	j = b
g:
	k = j
h:
	return k
a:
	if 25 < uint32(l0-97) {
		k = l0
		goto h
	}
	d = l0 - 32
	if l1 == 11563876 {
		goto i
	}
	e = d
j:
	if l0 == 105 {
		goto k
	}
	f = d
l:
	return f
i:
	e = 304
	goto j
k:
	f = e
	goto l
b:
	h = 0 - a
	goto c
d:
	p = *(*int32)(unsafe.Add(c, uint32(i)+uint32(_consts[150])))
	b = p
	goto e
f:
	j = l0
	goto g
}
func Fn8685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, i, j, f int32
	c = int32(uint32(l0)>>16) ^ l0
	g = base.I32_rem_u_s(c*73244475, l2)
	a = int32(*(*int16)(unsafe.Add(b, uint32(l1+g<<1))))
	if a <= 0 {
		d = 0 - a
	} else {
		h = base.I32_rem_u_s((a^c)*73244475, l4)
		d = h
	}
	e = l3 + d<<3
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if l0 == i {
		j = *(*int32)(unsafe.Add(b, uint32(e)+4))
		f = j
	} else {
		f = -1
	}
	return f
}
func Fn8688(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, p, c, q, r, s, h, t, i, u, d, v, j int32
	var w, k, x, l, y, e, z, A, B int32
	_ = A
	n = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if n == 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if s == 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if w == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[152]))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	if g != 0 {
		goto n
	}
o:
	c = 8666661
a:
	m.StepsLeft = b - 1
	q = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8702(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto g
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		c = f
		goto a
	}
	goto m
n:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		c = g
		goto a
	}
	goto o
b:
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, _consts[156]))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if i != 0 {
		goto r
	}
s:
	d = 8666661
c:
	m.StepsLeft = b - 1
	v = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn8712(m, d, v)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = j
	*(*int32)(unsafe.Add(a, _consts[158])) = j
t:
	goto i
p:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		d = h
		goto c
	}
	goto q
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u != 0 {
		d = i
		goto c
	}
	goto s
j:
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	if k != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, _consts[153]))
	if l != 0 {
		goto w
	}
d:
	e = 8666661
e:
	m.StepsLeft = b - 1
	z = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn8704(m, e, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto k
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		e = k
		goto e
	}
	goto v
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		e = l
		goto e
	}
	goto d
	goto d
}
func Fn8702(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, f, i, d int32
	e = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto b
	}
	if l0 == 0 {
		d = 11556944
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn10345(m, 8524914, 2, 8523534, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	d = 11556944
a:
	*(*int32)(unsafe.Add(b, _consts[160])) = d
	*(*int32)(unsafe.Add(b, _consts[161])) = d
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	h = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn8655(m, l0, h)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto c
	}
	d = f
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - b - 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	if l1 != 11556944 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if f == 4 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g | 512
		}
	}
	return b
}
func Fn8747(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, e, g, h int32
	if uint32(l0) < 4352 {
		goto a
	}
	b = 126
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) <= uint32(c) {
		goto a
	}
	d = int32(uint32(b+c) >> 1)
	e = d << 3
	g = *(*int32)(unsafe.Add(f, uint32(e)+uint32(_consts[162])))
	if uint32(l0) < uint32(g) {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(f, uint32(e)+uint32(_consts[163])))
	if uint32(l0) <= uint32(h) {
		goto c
	}
	c = d + 1
	goto b
a:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return 2
}
func Fn8755(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var g, d, a, e, h, i, j, f int32
	g = 0
	d = l0
	a = g
	e = g
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		h = *(*int32)(unsafe.Add(c, uint32(l1)))
		if uint32(e) < uint32(h) {
			i = *(*int32)(unsafe.Add(c, uint32(d)))
			j = *(*int32)(unsafe.Add(c, uint32(i)))
			if j <= 8 {
				f = a + 1
			} else {
				if a == 0 {
					f = 0
				} else {
					*(*int32)(unsafe.Add(c, uint32(d-a<<2))) = i
					f = a
				}
			}
			d = d + 4
			a = f
			e = e + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = h - a
	m.StepsLeft = b
	return
}
func Fn8800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, e, i, c, j, k, l, n, o, p, q, r int32
	_ = l
	if l1 != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(b, _consts[159]))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, _consts[153]))
	if e != 0 {
		goto h
	}
b:
	c = 8666661
c:
	j = 0
	*(*uint8)(unsafe.Add(b, _consts[155])) = uint8(j)
	m.StepsLeft = a - 1
	k = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn8704(m, c, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	o = 1
	*(*uint8)(unsafe.Add(b, _consts[155])) = uint8(o)
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn8704(m, l1+16, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
d:
	m.StepsLeft = a - 1
	Fn10345(m, 8524914, 8192, 8583730, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g != 0 {
		goto i
	}
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h != 0 {
		c = d
		goto c
	}
	goto g
h:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i != 0 {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, e, n, c, h, o, f, p, q, g, i int32
	if l1 != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, _consts[156]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	if e != 0 {
		goto f
	}
g:
	c = 8666661
a:
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(h)
	m.StepsLeft = b - 1
	o = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn8712(m, c, o)
	a = m.M
	b = m.StepsLeft
	if f == h {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = f
	*(*int32)(unsafe.Add(a, _consts[158])) = f
h:
	m.StepsLeft = b
	return 0
i:
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	g = Fn8712(m, l1+16, q)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = g
	*(*int32)(unsafe.Add(a, _consts[158])) = g
	i = 0
k:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	Fn10345(m, 8524914, 8192, 8583688, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto i
	}
	goto c
l:
	m.StepsLeft = b
	return 0
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l != 0 {
		c = d
		goto a
	}
	goto e
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n != 0 {
		c = e
		goto a
	}
	goto g
j:
	i = -1
	goto k
}
func Fn8838(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, c, k, l, n, o, d, p, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		m.StepsLeft = b - 1
		Fn670(m)
		a = m.M
		b = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = i - 4
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+4))
		d = o
	} else {
		d = c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		f = 6
	} else {
		f = 262
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
}
func Fn8862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, O, P, B, Q, o, c, d, p, R, C, g, q, S, T, h int32
	var r, U, V, e, s, t, D, W, X, u, v, E, Y, Z, w, i int32
	var F, aa, ab, G, ac, ad, j, f, x, ae, H, k, y, af, ag, l int32
	var z, ah, ai, n, aj, I, ak, al, J, K, L, N int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if A == -1 {
		goto i
	}
	B = A
j:
	Q = *(*int32)(unsafe.Add(b, _consts[93]))
	o = Q + B*12 + 4
	c = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(d) < uint32(c) {
		goto k
	}
	p = d
l:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	C = R & 4
	if C != 0 {
		goto m
	}
	h = d
	r = d*24 + 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == p {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U+r))))
	if V != 0 {
		e = h
		goto b
	}
	h = h + 1
	r = r + 24
	goto n
i:
	m.StepsLeft = a - 1
	Fn8831(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		B = P
		goto j
	}
o:
	m.StepsLeft = a
	return 0
c:
	i = l0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if F&33554432 != 0 {
		goto q
	}
	if F&16777216 != 0 {
		goto r
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	G = base.B2i32(ab == 8)
s:
	if G != 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(f) < uint32(j) {
		goto u
	}
	x = f
v:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	H = ae & 4
	if H == 0 {
		goto w
	}
	l = f
	z = f<<4 | 8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == x {
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+z))))
	if ai != 0 {
		n = l
		goto e
	}
	l = l + 1
	z = z + 16
	goto x
k:
	p = c
	goto l
a:
	goto c
b:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if C != 0 {
		goto y
	}
	u = e
	v = e*24 + 32
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == c-1 {
		goto f
	}
	E = u + 1
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+v))))
	if Z == 0 {
		u = E
		v = v + 24
		goto z
	}
	w = E
g:
	*(*int32)(unsafe.Add(b, uint32(o))) = w
	goto c
m:
	g = d
	q = d<<4 | 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == p {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+q))))
	if T != 0 {
		e = g
		goto b
	}
	g = g + 1
	q = q + 16
	goto A
f:
	w = c
	goto g
y:
	s = e
	t = e<<4 + 24
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == c-1 {
		goto f
	}
	D = s + 1
	W = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+t))))
	if X == 0 {
		s = D
		t = t + 16
		goto B
	}
	w = D
	goto g
q:
	aa = *(*int32)(unsafe.Add(b, uint32(i)))
	i = aa - 56
	goto p
r:
	G = 1
	goto s
t:
	m.StepsLeft = a - 1
	ac = Fn8832(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto o
	}
	m.StepsLeft = a
	return ac
h:
	if L == 3 {
		goto C
	}
	N = 0
D:
	m.StepsLeft = a
	return N
u:
	x = j
	goto v
d:
	L = 3
	goto h
e:
	aj = base.B2i32(uint32(j) <= uint32(n))
	if uint32(j) <= uint32(n) {
		goto E
	}
	I = 2
F:
	if aj|H != 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(b, uint32(ak+n*24)+20))
	if al != 0 {
		goto H
	}
	J = 2
I:
	K = J
J:
	L = K
	goto h
w:
	k = f
	y = f*24 + 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == x {
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af+y))))
	if ag != 0 {
		n = k
		goto e
	}
	k = k + 1
	y = y + 24
	goto K
E:
	I = 3
	goto F
G:
	K = I
	goto J
H:
	J = 1
	goto I
C:
	N = -1
	goto D
}
func Fn8867(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, c, x, y, z, o, p, A, B, q, C, e, d, i, D int32
	var r, f, j, E, F, g, k, G, H, h, I, s, J, K, t, u int32
	var v, w int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = l - 56
	m.StepsLeft = a - 1
	c = Fn8817(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != 0 {
		goto e
	}
	o = l - 36
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p == -1 {
		goto f
	}
	q = p
g:
	C = *(*int32)(unsafe.Add(b, _consts[93]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(C+q*12+4)))
	if uint32(d) < uint32(e) {
		goto h
	}
	i = d
i:
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = D & 4
	if r == 0 {
		goto j
	}
	g = d
	k = d<<4 | 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == i {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G+k))))
	if H != 0 {
		h = g
		goto c
	}
	g = g + 1
	k = k + 16
	goto k
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn8831(m, c, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(o)))
	q = B
	goto g
d:
	if v == 3 {
		goto l
	}
	w = 3
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = w
	m.StepsLeft = a
	return
h:
	i = e
	goto i
b:
	v = 3
	goto d
c:
	I = base.B2i32(uint32(e) <= uint32(h))
	if uint32(e) <= uint32(h) {
		goto n
	}
	s = 2
o:
	if I|r != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	K = *(*int32)(unsafe.Add(b, uint32(J+h*24)+20))
	if K != 0 {
		goto q
	}
	t = 2
r:
	u = t
s:
	v = u
	goto d
j:
	f = d
	j = d*24 + 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == i {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+j))))
	if F != 0 {
		h = f
		goto c
	}
	f = f + 1
	j = j + 24
	goto t
n:
	s = 3
	goto o
p:
	u = s
	goto s
q:
	t = 1
	goto r
l:
	w = 2
	goto m
}
func Fn8874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, c, g, h, i, j, k, l int32
	d = 1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if f&d != 0 {
		goto c
	}
	switch l1 - 1 {
	case 0:
		e = d
		goto b
	default:
	case 2, 3:
		goto d
	}
c:
	m.StepsLeft = a - 1
	k = Fn4439(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	c = Fn8817(m, l0-56)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = j + 1
	m.StepsLeft = a
	return c
d:
	e = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn4533(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn8878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if f&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4436(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn8871(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn4418(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	d = 6
	goto d
}
func Fn8879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4436(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	k = Fn8821(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	n = Fn4436(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4436(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn8827(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = l2
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	l = Fn4408(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = l
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn8882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4436(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	k = Fn8872(m, l0, c, l2, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	n = Fn4399(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn8883(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, f, g, i, n, o, p, q, j, e, h, r, d, s, t int32
	var k, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	if c != -1 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if d == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn4360(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0-56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[93]))
	f = l + c*12
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g-1) {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if i == 255 {
		goto c
	}
	n = i - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(n)
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c != o {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p-1 == c {
		goto i
	}
j:
	goto f
g:
	m.StepsLeft = b - 1
	Fn4531(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	j = 12
	e = c
	h = q + c*j - j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		goto d
	}
	e = e - 1
	h = h - 12
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[92])) = e
	goto j
d:
	goto l
b:
	m.StepsLeft = b
	return
}
func Fn8894(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, k, l, n, e, o int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(d+c*40)))
	m.StepsLeft = a - 1
	Fn99(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4647(m, j+k*40+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = n - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	c = e
	goto d
e:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn8900(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, e, j, k, f, l, g, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-88)))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c-84)))
	f = *(*int32)(unsafe.Add(b, uint32(d+k*40)))
	l = *(*int32)(unsafe.Add(b, uint32(f)+64))
	g = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
b:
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
d:
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8909(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
	m.StepsLeft = a - 1
	h = Fn709(m, g, 8508390, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d <= -2 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f-72))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8677920, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8916(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, e, k, c, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = i - 88
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn8917(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&64 != 0 {
		goto e
	}
	f = 262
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
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8591515, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	f = 6
	goto f
}
func Fn8948(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, e, i, c, j, k int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if h == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-28)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = k + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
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
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8591515, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn8961(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, e, l, n, o, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-36)))
	if e != -1 {
		goto c
	}
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c-80))))
	if o != 0 {
		goto e
	}
	f = 2
f:
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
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
h:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8591515, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c-56)))
	n = *(*int32)(unsafe.Add(b, uint32(c-40)))
	if e <= l-n {
		g = 2
		goto g
	}
	goto d
e:
	f = 3
	goto f
}
func Fn8962(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l, n, o, p int32
	_ = o
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto d
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn8935(m, e, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c-36)))
	if f != -1 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	o = Fn8929(m, e, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return
c:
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
d:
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
e:
	l = *(*int32)(unsafe.Add(b, uint32(c-56)))
	n = *(*int32)(unsafe.Add(b, uint32(c-40)))
	if f <= l-n {
		goto f
	}
	goto b
	goto b
}
func Fn8970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, e, k, c, l, n, o, p, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if j == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-96)))
	if c != 0 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
b:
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
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8591515, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	f = 3
g:
	g = f
	goto e
f:
	f = 2
	goto g
}
func Fn8985(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l int32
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
	f = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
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
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, e, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn8998(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, l, n, f, o, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-24)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = c - 120
	m.StepsLeft = a - 1
	o = Fn8995(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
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
d:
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
e:
	m.StepsLeft = a - 1
	Fn8996(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8999(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, e, j, f, d, k, l, n, o, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto d
	}
	f = c - 120
	d = *(*int32)(unsafe.Add(b, uint32(c-96)))
	if d == 0 {
		goto b
	}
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
		goto b
	}
	m.StepsLeft = a - 1
	Fn8935(m, f, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn8996(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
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
d:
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
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, f, j, c, k, l, d, n int32
	if l2 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h-88)))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn4959(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn98(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = n + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 11676144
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
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8576694, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9032(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, h, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if f != 0 {
		goto f
	}
b:
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+64)) = uint8(k)
g:
	m.StepsLeft = a
	return
d:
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
		goto h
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
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto e
h:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	i = Fn3159(m, f, l0 - -64)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn9046(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn9047(m, f-4168)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h&64 == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9052(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, D, E, k, F, l, n, o, p, G, q, H, I int32
	var r, h, J, d, e, s, K, i, t, u, L, v, N, w, x, f int32
	var g, y, j, z int32
	var O, P int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (A-int32(uint32(B^-1)>>30)&1)<<4+4216)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(116))
	D = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	E = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	k = c + 4168
	m.StepsLeft = b - 1
	Fn4356(m, k, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 4200
	p = n << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+q)))
	r = I
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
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
	m.StepsLeft = b
	return k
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
	K = *(*int32)(unsafe.Add(a, uint32(d+s)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	N = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = N
	w = 16
	x = d + w
	if x != h+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	goto i
}
func Fn9077(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d-4136)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn709(m, g, 8719337, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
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
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9051(m, j, d-4168, 0, k, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9082(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, f, g, n, o, d, p, h, q, r, s, t, e int32
	var i int32
	_ = n
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(c-4144)))
	*(*int32)(unsafe.Add(b, uint32(c-4120))) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if f != 0 {
		goto d
	}
e:
	d = c - 4104
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9032(m, c-4168)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l&4096 == 0 {
		goto g
	}
	h = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if q != 46 {
		e = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if r == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if s != 46 {
		e = h
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	e = base.B2i32(t == 0)
b:
	i = e
i:
	if i != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
c:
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
d:
	g = 0
	m.StepsLeft = a - 1
	n = Fn3139(m, f, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
h:
	i = 1
	goto i
}
func Fn9084(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn709(m, g, 8513353, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	if h != -1 {
		d = f - 4144
		j = *(*int32)(unsafe.Add(b, uint32(c)+12))
		k = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = j&32752 | k&-32753
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn9087(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn670(m)
		a = m.M
		b = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f-4124)))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if g&64 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
			m.StepsLeft = b
			return
		}
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
}
func Fn9091(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, k, d, l, e, n, f, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j-4128)))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 9406272 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
a:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8576720, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	if l != 0 {
		goto f
	}
	e = 0
g:
	n = *(*int32)(unsafe.Add(b, uint32(d+e)))
	f = n
	goto d
f:
	e = 76
	goto g
}
func Fn9099(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, d, e, f, n, o, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c-4144))))
	if j&2 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn3128(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		goto e
	}
	g = 3
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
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
	k = *(*int32)(unsafe.Add(b, uint32(c-4096)))
	if k != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c-4104))))
	if l != 0 {
		goto h
	}
	d = 2
i:
	e = d
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
g:
	e = 3
	goto j
h:
	d = 3
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	g = 2
	goto f
}
func Fn9110(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn709(m, g, 8513353, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f-4092))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	var j, k int64
	if l2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn9138(m, g-4168)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 11682672
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = k
	m.StepsLeft = b
	return c
a:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8566982, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn9142(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, e, i, f, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(b, uint32(d)+48))
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = g + 1
	m.StepsLeft = a - 1
	Fn9032(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn9147(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, g, k, l, d, n, h, o, p, q, r, e, i, s int32
	var t int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if f != 0 {
		goto c
	}
d:
	d = c - -64
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9032(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if j&4096 == 0 {
		goto f
	}
	h = 0
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if o != 46 {
		e = h
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if p == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if q != 46 {
		e = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	e = base.B2i32(r == 0)
b:
	i = e
h:
	if i != 0 {
		goto e
	}
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if s != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	k = Fn3139(m, f, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	i = 1
	goto h
i:
	m.StepsLeft = a - 1
	Fn4647(m, l0+72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	goto j
}
func Fn9156(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q, r int32
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto c
	}
	g = 1
	h = 9
	i = f
	j = 18
d:
	m.StepsLeft = a - 1
	Fn672(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn9355(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn9168(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, o, d, i, c, j, t, p, e, k, u, v, f, l, w int32
	var x, g, q, h, y, z, A, B, n, C int32
	_ = z
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = o + -64
	i = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if uint32(c) < uint32(i) {
		goto e
	}
	j = c
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	p = t & 4
	if p != 0 {
		goto g
	}
	f = c
	l = c*24 + 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == j {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+l))))
	if x != 0 {
		g = f
		goto c
	}
	f = f + 1
	l = l + 24
	goto h
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return
	}
i:
	m.StepsLeft = a
	return
b:
	if h == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)))
	n = *(*int32)(unsafe.Add(b, uint32(B)))
	C = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = C + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
e:
	j = i
	goto f
a:
	h = 0
	goto b
c:
	if uint32(i) <= uint32(g) {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if p != 0 {
		goto k
	}
	h = q + g*24
	goto b
g:
	e = c
	k = c<<4 | 8
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == j {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+k))))
	if v != 0 {
		g = e
		goto c
	}
	e = e + 1
	k = k + 16
	goto l
k:
	h = q + g<<4
	goto b
j:
	y = *(*int32)(unsafe.Add(b, _consts[167]))
	m.StepsLeft = a - 1
	z = Fn506(m, y, 8463713, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	m.StepsLeft = a
	return
}
func Fn9183(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, o, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn709(m, g, 8633190, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn9162(m, f+-64, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(b, _consts[169]))
	if d != 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 8 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-12))))
	if g&2 == 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4415(m, l0, l1, l2)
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
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	j = Fn9150(m, l0+-64, i, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn9217(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, n, e, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn709(m, h, 8513353, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	if i != -1 {
		d = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if d < 0 {
			f = 2
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			l = *(*int32)(unsafe.Add(a, uint32(k-24)))
			n = *(*int32)(unsafe.Add(a, uint32(l)+8))
			if d < n {
				e = 3
			} else {
				e = 2
			}
			f = e
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn9228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, f, g, c, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	if l3&2 != 0 {
		goto c
	}
	f = l2
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = l2 + 4
	g = k - 1
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l + 1
	goto f
}
func Fn9261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, d, l, n, o int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if e == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn9262(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[13]))
	if i != 0 {
		goto b
	}
	c = g
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(j) <= uint32(c) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = k + c<<4
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn4685(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	m.StepsLeft = a
	return base.B2i32(o != 1)
b:
	m.StepsLeft = a
	return 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, g, k, l int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[170]))
	if d == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+248))
	f = *(*int32)(unsafe.Add(b, uint32(i)+8))
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j == e {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	g = c
d:
	m.StepsLeft = a - 1
	Fn3206(m, f, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn9266(m, l0-16, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto e
c:
	g = l1
	goto d
b:
	m.StepsLeft = a
	return
}
func Fn9288(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, j, k, e, l, n, f, o, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = k - 16
	m.StepsLeft = a - 1
	l = Fn9289(m, e, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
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
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn9290(m, q, f, l0+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto d
e:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = p + 1
	goto f
}
func Fn9301(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, j, e, k, f, l, n, o, p, q int32
	_ = n
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c - 16
	m.StepsLeft = a - 1
	i = Fn9289(m, d, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
c:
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
d:
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if k != 0 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[167]))
	m.StepsLeft = a - 1
	n = Fn506(m, l, 8480498, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	p = *(*int32)(unsafe.Add(b, uint32(c-12)))
	m.StepsLeft = a - 1
	Fn9299(m, l1, f, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn9305(m *base.Module, l0 int32, l1 int32) {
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
		goto b
	}
c:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	j = Fn9306(m, h, i, 0)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(l1))) = j
	goto c
}
func Fn9308(m *base.Module, l0 int32, l1 int32) {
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
		goto b
	}
c:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	j = Fn9309(m, h, i, 0)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(l1))) = j
	goto c
}
func Fn9328(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f | 2
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(g) <= uint32(d) {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(c)+28))
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, l+n*d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = d + 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h & -3
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9354(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q, r int32
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto c
	}
	g = 18
	h = 9
	i = f
	j = 1
d:
	m.StepsLeft = a - 1
	Fn672(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn9355(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn9356(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q int32
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto a
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto b
	}
	g = 18
	h = 9
	i = f
	j = 1
c:
	m.StepsLeft = a - 1
	Fn672(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return
a:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn9367(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, f, k, l, n, o, g, c, p, q, r, s, d int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if h&1 != 0 {
		goto c
	}
	e = l0 + 180
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn1424(m, k+16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		d = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 0
	m.StepsLeft = b - 1
	c = Fn3160(m, o+16, 8608286, 18, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if q&1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[171]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(r+s*12))) = c
	d = c
a:
	m.StepsLeft = b
	return d
c:
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	e = i + j*12
	goto d
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = c
	m.StepsLeft = b
	return c
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, i, d, e, j, f, g int32
	b = l1
	c = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			i = b&7 | 48
			*(*uint8)(unsafe.Add(h, uint32(c+(l0-1)))) = uint8(i)
			b = int32(uint32(b) >> 3)
			c = c - 1
			continue
		}
		break
		break
	}
	if b == 0 {
		g = 0
	} else {
		d = l0
		e = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if e == 0 {
				g = -1
				break
			}
			j = 55
			*(*uint8)(unsafe.Add(h, uint32(d))) = uint8(j)
			f = 1
			d = d + f
			e = e - f
			continue
			break
		}
	}
	m.StepsLeft = a
	return g
}
func Fn9442(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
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
	Fn9559(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[172])))
	if h == 1 {
		goto d
	}
e:
	j = int32(*(*uint8)(unsafe.Add(b, _consts[173])))
	if j == 1 {
		goto f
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
	Fn736(m, l1, 8614451, 2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8673046, 5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, h, e, i, f int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	m.StepsLeft = a - 1
	Fn4569(m, l0, 5279, b+4)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4569(m, l0, 5280, b+12)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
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
	*(*int32)(unsafe.Add(c, uint32(l2))) = e
	f = -1
	goto c
}
func Fn9488(m *base.Module, l0 int32, l1 int32) {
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
	f = d + 208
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
	n = *(*int32)(unsafe.Add(b, _consts[174]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn527(m, n, e, 8424986, e)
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
func Fn9502(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n & -61952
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
	j = *(*int32)(unsafe.Add(b, _consts[174]))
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
func Fn9545(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e, i, j, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+107)))
	if f&1 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+76))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = d - 1
	if d <= 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn9546(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+106)))
	if i&32 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9541(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn9540(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(g)+76)) = 0
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn9549(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn1917(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	m.StepsLeft = a - 1
	Fn1909(m, c, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1918(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn9597(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&12582912 == 4194304 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9610(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[175]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn9619(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, d, i, j, k, l, c, n, o int32
	_ = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-32)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	j = Fn506(m, i, 8465161, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9623(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, k, l, d, n int32
	_ = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-32)))
	c = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l == 8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	j = Fn506(m, i, 8465161, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn9631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var f, a, d, g, h, e int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	a = f
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(a+24))))
	if base.B2i32(2 <= uint32(d-63))&base.B2i32(d != 164) == 0 {
		goto b
	}
c:
	a = a + 28
	goto a
d:
	if d == 64 {
		goto e
	}
	e = 0
f:
	m.StepsLeft = b
	return e
b:
	g = *(*int32)(unsafe.Add(c, uint32(a+4)))
	if g == l1+1 {
		goto d
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(c, uint32(a+8)))
	e = h
	goto f
}
func Fn9636(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9581(m, f, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn9643(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, d, n, o, e, p, f, q, g, h, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l-16)))
	if c == 0 {
		goto b
	}
	f = 2
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if g&f != 0 {
		goto c
	}
	h = f
d:
	if g&33554431 != 0 {
		goto e
	}
	i = 3
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
g:
	m.StepsLeft = a
	return
a:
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
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	o = *(*int32)(unsafe.Add(b, _consts[175]))
	if n == o {
		goto g
	}
	goto j
c:
	h = 3
	goto d
e:
	i = h
	goto f
}
func Fn9647(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[175]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn9648(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n != 0 {
		goto c
	}
	f = 3
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 2
	goto d
}
func Fn9662(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j int32
	var k int64
	_ = i
	f = m.G0
	c = f - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d&2097152 != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = k
	e = c + 16
	m.StepsLeft = a - 1
	Fn9640(m, c+8, e, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn4551(m, h, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d & -2097153
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn9674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&l2 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9691(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 119
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[175]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn9693(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if n != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9701(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if n&33554431 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n&l2 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9707(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 39
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[175]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn9727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if n&l2 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9732(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-16)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+304))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l == 2 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a - 1
	Fn9603(m, l0, l1, k, 0, c, 1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[175]))
	if h == i {
		goto e
	}
	goto g
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+320))
	f = n
	goto d
}
func Fn9733(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+188))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
e:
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
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn9622(m, c, f, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, g, b, f, h, i, j, k, c int32
	_ = j
	e = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if f&4 != 0 {
		goto d
	}
	if l3&f != 0 {
		goto b
	}
	c = e
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	Fn9622(m, l1, l0, 0, b)
	d = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn4552(m, l2, b)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = 1
	goto a
d:
	if l3&f == 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	if h != l1 {
		c = e
		goto a
	}
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn9756(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 65632
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[175]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn9775(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
e:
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
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn9581(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9779(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+324))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9614(m, l1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn9781(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, d, e, p, q, f, r, g, s, c, h, i, t, j int32
	var k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	c = s
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	h = c - 1
	i = h + (g + 16)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != 92 {
		c = h
		goto c
	}
	j = i
e:
	if j != 0 {
		goto f
	}
	k = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
i:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[13]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8425164, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	m.StepsLeft = a
	return
j:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[175]))
	if p == q {
		goto h
	}
	goto k
d:
	j = 0
	goto e
f:
	k = 3
	goto g
}
func Fn9790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto c
	}
	g = 1
d:
	if g&l2 != 0 {
		goto e
	}
	h = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
g:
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
h:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[175]))
	if l == n {
		goto g
	}
	goto j
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = p
	goto d
e:
	h = 3
	goto f
}
func Fn9800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if l2^base.B2i32(n != 0) != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, c, p int32
	_, _ = f, j
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e != 0 {
		goto c
	}
a:
	f = 12716212
	g = *(*int32)(unsafe.Add(b, _consts[176]))
	*(*int32)(unsafe.Add(b, _consts[176])) = l3
	h = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+24))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l1, l5, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[176])) = g
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	l = Fn4423(m, l0, 1, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn3205(m, l, l4, o, c, 1, l5, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn9815(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, e, k, l, f, n, g, h, o, p int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g != 0 {
		goto d
	}
	h = c - 12
e:
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn9581(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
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
	e = *(*int32)(unsafe.Add(b, _consts[13]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8425164, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = *(*int32)(unsafe.Add(b, _consts[175]))
	if k == l {
		goto f
	}
	goto h
d:
	h = g + 20
	goto e
}
func Fn9820(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto c
	}
	h = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[175]))
	if l == n {
		goto e
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if p&33554431 != 0 {
		goto i
	}
	g = 2
j:
	h = g
	goto d
i:
	g = 3
	goto j
}
func Fn9823(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto c
	}
	h = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[175]))
	if l == n {
		goto e
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if p != 0 {
		goto i
	}
	g = 2
j:
	h = g
	goto d
i:
	g = 3
	goto j
}
func Fn9859(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, d, e, p, q, f, r, s, g, t, c, h, i, u int32
	var j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+4))
	g = *(*int32)(unsafe.Add(b, uint32(s)))
	t = *(*int32)(unsafe.Add(b, uint32(g)+12))
	c = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	h = c - 1
	i = h + (g + 16)
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if u != 92 {
		c = h
		goto c
	}
	j = i
e:
	if j != 0 {
		goto f
	}
	k = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
i:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[13]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8425164, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	m.StepsLeft = a
	return
j:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[175]))
	if p == q {
		goto h
	}
	goto k
d:
	j = 0
	goto e
f:
	k = 3
	goto g
}
func Fn9862(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[175]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn9863(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, e, j, u, v, k, w, l, f, x, y, c, d, z int32
	var g, A, B, h, i, n, C, o, D, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = y
	d = x << 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A != B {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if h == i {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != C {
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	D = Fn10583(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto b
	}
a:
	p = 16
	c = c + p
	d = d - p
	goto f
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4470(m, k, 8425164, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = *(*int32)(unsafe.Add(a, _consts[175]))
	if u == v {
		goto c
	}
	goto i
j:
	if d != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto c
b:
	goto j
k:
	q = 3
	goto l
}
func Fn9866(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, e, j, k, l, n, o, p int32
	_ = o
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn9715(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[13]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+19)))
	if k&16 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	n = *(*int32)(unsafe.Add(b, _consts[175]))
	m.StepsLeft = a - 1
	o = Fn527(m, n, -1, 8503414, c)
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
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9871(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+308))
	if n != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9884(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, d, e, p, q, f, r, g, s, c, h, i, t, j int32
	var k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	c = s
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	h = c - 1
	i = h + (g + 16)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != 92 {
		c = h
		goto c
	}
	j = i
e:
	if j != 0 {
		goto f
	}
	k = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
i:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[13]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8425164, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	m.StepsLeft = a
	return
j:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[175]))
	if p == q {
		goto h
	}
	goto k
d:
	j = 0
	goto e
f:
	k = 3
	goto g
}
func Fn9888(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n&4 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn9893(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, f, l, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-16)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn9603(m, l0, l1, k, f, f, 64, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto d
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[175]))
	if h == i {
		goto c
	}
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn9906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j, k int32
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l1))) = g + 1
	d = 262
c:
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = d
	m.StepsLeft = a - 1
	Fn9901(m, 12724888, 1, b+16, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn9902(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return i
b:
	d = 6
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn9907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, e, g, h, i, d, j, k int32
	f = m.G0
	a = f - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = 4
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = l1
	e = 1
	m.StepsLeft = b - 1
	Fn9901(m, 12724904, e, a+16, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	switch h - 3 {
	case 0:
		d = e
		goto a
	case 1:
		goto c
	default:
	}
	d = -1
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = d
	m.StepsLeft = b - 1
	Fn4647(m, a)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(c, uint32(l2)))
		m.G0 = a + 32
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(c, uint32(a)))
	d = i
	goto a
}
func Fn9909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, e int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	if g != 0 {
		goto b
	}
	e = 0
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if h&64 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + 1
	d = 262
e:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	m.StepsLeft = a - 1
	Fn9901(m, 12724936, 1, c+16, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn9902(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = k
	goto c
d:
	d = 6
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn9918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, d, c, z, A, B, C, l, i, D, E, F, n, G, o int32
	var e, f, H, I, J, p, K, L, q, N, O, g, P, r, Q, R int32
	var S, j, s, t, T, U, k, u, v, w, x int32
	_ = Q
	h = 0
	y = m.G0
	d = y - 4096
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(z) <= uint32(A) {
		g = h
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn9941(m, l1)
	a = m.M
	b = m.StepsLeft
	if B == -1 {
		g = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(C+(i+D<<1)-4086) < 4294963199 {
		g = h
		goto a
	}
	if i != 0 {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = d + F
	G = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(G)
	o = l1 + 16
	e = n + 6
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < H {
		goto g
	}
	p = e - 5
	K = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+N))) = uint8(O)
	g = d
a:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != -1 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	R = Fn10452(m, d)
	a = m.M
	b = m.StepsLeft
	if R != -1 {
		goto c
	}
	S = m.G0
	j = S - 16
	m.G0 = j
	m.StepsLeft = b - 1
	s = Fn10440(m, d, j+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	t = -1
	if s == t {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	U = m.G0
	k = U - 96
	m.G0 = k
	m.StepsLeft = b - 1
	u = Fn10432(m, s, 1, T, k+32)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto m
	}
	v = 0
n:
	m.G0 = k + 96
	w = v
o:
	m.G0 = j + 16
	if w == 0 {
		goto b
	}
c:
	x = 0
p:
	m.G0 = d + 4096
	m.StepsLeft = b
	return x
b:
	x = -1
	goto p
d:
	base.MemoryCopy(m, d, l+16, i)
	goto e
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(e-4))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e-5))) = uint8(I)
	e = e + 2
	f = f + 1
	goto f
h:
	base.MemoryCopy(m, e, o, q)
	goto i
j:
	m.StepsLeft = b - 1
	Q = Fn10426(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[20])) = 44
	w = t
	goto o
q:
	v = -1
	goto n
m:
	*(*int32)(unsafe.Add(a, _consts[20])) = u
	goto q
}
func Fn9936(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = 0
	*(*uint16)(unsafe.Add(a, _consts[180])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*uint16)(unsafe.Add(a, _consts[182])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[183])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	c = 1
	*(*uint8)(unsafe.Add(a, _consts[185])) = uint8(c)
	*(*uint8)(unsafe.Add(a, _consts[186])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[187])) = b
	*(*int64)(unsafe.Add(a, _consts[188])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[190])) = d
	return
}
func Fn9941(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var e, b, c, f, d, g, h, i int32
	e = *(*int32)(unsafe.Add(j, uint32(l0)+12))
	if uint32(e-257) < 4294967040 {
		goto a
	}
	b = e
	c = l0 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if b == f {
		i = f
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	g = 255
	if base.B2i32(base.B2i32(uint32((d&223-65)&g) < 26)|base.B2i32(uint32((d-48)&g) < 10) == 0)&base.B2i32(d&254 != 44) != 0 {
		goto a
	}
	h = 1
	b = b - h
	c = c + h
	goto c
b:
	m.StepsLeft = a
	return i
a:
	i = -1
	goto b
}
func Fn9954(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, d, g, h, i int32
	f = m.G0
	b = f - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, _consts[191]))
	if e != 0 {
		goto a
	}
	d = 0
b:
	g = *(*int32)(unsafe.Add(c, _consts[192]))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8461360, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = a
	return
a:
	d = e + 16
	goto b
c:
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l0
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8693756, b+16)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
}
func Fn9957(m *base.Module, l0 int32) {
	a := m.M
	var e, f, j, g, h, i, b, k, l, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 10 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
		g = f + 8
		h = j
	} else {
		g = l0
		h = e
	}
	if h != 6 {
		c = 0
		d = 1
	} else {
		i = 0
		b = *(*int32)(unsafe.Add(a, uint32(g)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		if k&64 != 0 {
			c = b
			d = i
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
			c = b
			d = i
		}
	}
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[181])) = c
	return
}
func Fn9958(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, q, r, H, s, t, u, c, v, I, J, i, j, K, w int32
	var k, x, g, h, L, y, N, O, z, l, A, n, d, B, C, P int32
	var D, E, F, e, Q, R, o, p int32
	_ = I
	G = *(*int32)(unsafe.Add(a, _consts[181]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4501(m, 12716056, l0, l1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if q == 10 {
		goto f
	}
	s = f
	t = q
g:
	if t&255 != 7 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	c = *(*int32)(unsafe.Add(a, _consts[194]))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto h
	}
	i = v
i:
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(K|i)<<2)))
	if w == -1 {
		goto b
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == c {
		n = k
		goto c
	}
	g = k
	h = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(L != i) != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != N {
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn10583(m, h+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = g
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto b
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != c {
		g = l
		h = A
		goto j
	}
	n = l
c:
	d = n
k:
	if d == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 10 {
		goto l
	}
	D = d
	E = B
m:
	if E != 6 {
		goto n
	}
	F = 0
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		o = e
		p = F
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
	o = e
	p = F
e:
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(p)
	*(*int32)(unsafe.Add(a, _consts[181])) = o
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = H
	goto g
h:
	m.StepsLeft = b - 1
	I = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = J
	goto i
b:
	d = 0
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = C + 8
	E = P
	goto m
n:
	o = 0
	p = 1
	goto e
}
func Fn10026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, j, k, l, A, n, o, p, q, r, g, s, t, u int32
	var v, B, w, h, c, x, C, y, D, z, E, i int32
	e = l1 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = e + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	j = f & 255
	if base.B2i32(j == 32)|base.B2i32(4294967290 < uint32(f-14)) != 0 {
		e = d
		goto c
	}
	k = 1
	switch j - 43 {
	case 0:
		l = k
		goto a
	default:
	case 2:
		goto d
	}
	n = d - 1
	o = f
	p = k
e:
	q = 0
	r = o - 48
	if uint32(r) <= 9 {
		goto f
	}
	h = q
g:
	if p != 0 {
		goto h
	}
	c = h
i:
	if c < 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y == 0 {
		i = c
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1+y)+15)))
	if D != 37 {
		i = c
		goto b
	}
	if 101 <= uint32(c) {
		goto k
	}
	i = 0 - c
b:
	*(*int32)(unsafe.Add(b, _consts[195])) = i
	m.StepsLeft = a
	return 0
a:
	A = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	n = d
	o = A
	p = l
	goto e
d:
	l = 0
	goto a
f:
	g = n + 1
	s = r
	t = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 10
	v = t*u - s
	B = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	w = B - 48
	if uint32(w) < uint32(u) {
		g = g + 1
		s = w
		t = v
		goto l
	}
	h = v
	goto g
h:
	c = 0 - h
	goto i
j:
	x = 0
	m.StepsLeft = a - 1
	Fn10345(m, x, 2, 8679975, x)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return -1
	}
m:
	m.StepsLeft = a
	return 0
k:
	z = 0
	m.StepsLeft = a - 1
	Fn10345(m, z, 2, 8707958, z)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto m
	}
	m.StepsLeft = a
	return -1
}
func Fn10030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, j, o, k, g, e, h, i, l, p, n, a, f int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if l1 == 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
	k = 8
g:
	g = *(*int32)(unsafe.Add(c, uint32(d+k)))
	if l1 != 0 {
		goto h
	}
	e = 0
i:
	if g == e {
		goto j
	}
	if g == 0 {
		goto k
	}
	if e == 0 {
		goto l
	}
	h = g
	i = e
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if l != p {
		goto n
	}
	n = 1
	if l != 0 {
		h = h + n
		i = i + n
		goto m
	}
	a = 1
a:
	if a != 0 {
		f = 1
		goto b
	}
d:
	f = 0
b:
	m.StepsLeft = b
	return f
c:
	j = 1
	if d == 0 {
		f = j
		goto b
	}
	o = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if o != 0 {
		goto e
	}
	f = j
	goto b
f:
	k = 12
	goto g
h:
	e = l1 + 16
	goto i
j:
	a = 1
	goto a
k:
	a = 0
	goto a
l:
	a = 0
	goto a
n:
	a = 0
	goto a
}
func Fn10062(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, j, f, g, c, k, d, l, h, n, o, p int32
	_ = o
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if i == 0 {
		goto b
	}
	e = l0 + 32
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(j-72)))
	if f != 0 {
		goto c
	}
d:
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8576524, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = c
e:
	m.StepsLeft = a - 1
	Fn4647(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = h
	if d == h {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	o = Fn10035(m, l0, n, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		d = g
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn10071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j int32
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
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 11723840
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = j - 72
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
func Fn10143(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	d = m.G0
	b = d - 48
	m.G0 = b
	m.StepsLeft = a - 1
	Fn1393(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+36)) = 8533890
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = 8409129
	m.StepsLeft = a - 1
	Fn1396(m, 2, b+32)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = 8533890
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 8408978
	m.StepsLeft = a - 1
	Fn1396(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8670138
	*(*int32)(unsafe.Add(c, uint32(b))) = 8495156
	m.StepsLeft = a - 1
	Fn1396(m, 2, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 48
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn10151(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if e != 7 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(f) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4533(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if i&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j - 1
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.StepsLeft = b
	return k + 8
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
}
func Fn10183(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn709(m, e, 8633190, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-280)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)+84))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn10185(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn709(m, e, 8633190, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-280)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)+36))
		o = *(*int32)(unsafe.Add(a, uint32(n)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn10186(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn709(m, e, 8633190, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-280)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)+36))
		o = *(*int32)(unsafe.Add(a, uint32(n)+32))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, l, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	i = Fn4539(m, 12725600, d, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	e = l - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn10397(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h int32
	m.StepsLeft = a - 1
	c = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, _consts[197]))
	f = *(*int32)(unsafe.Add(b, _consts[198]))
	if uint32(8388608-(d+f)) <= uint32(c) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[199])) = uint8(g)
		m.StepsLeft = a
		return
	}
	if c != 0 {
		base.MemoryCopy(m, d+21114848, l0, c)
	} else {
	}
	e = c + d
	h = 10
	*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[200]))) = uint8(h)
	*(*int32)(unsafe.Add(b, _consts[197])) = e + 1
	m.StepsLeft = a
	return
}
func Fn10399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, d, c int32
	b = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, _consts[201])) = b
	e = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	if e != 0 {
		d = 3
	} else {
		d = l0
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = d
	c = *(*int32)(unsafe.Add(a, _consts[197]))
	if c != 0 {
		base.MemoryCopy(m, b+12726232, int32(21114848), c)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + b + 8
	return
}
func Fn10404(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b int32
	a = 1
	if uint32(l1) <= uint32(a) {
		b = a
	} else {
		b = l1
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l0
	{
		m.ExcTag = uint32(int32(0))
		m.ExcVals[0] = uint64(uint32(l0 + 8))
		m.ExcPending = 1
	}
	return
}
func Fn10417(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i int32
	var d, e, f int64
	_ = h
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 != 0 {
		*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
		m.StepsLeft = a - 1
		h = Fn10427(m, 0, 1000, b+8)
		c = m.M
		a = m.StepsLeft
		d = *(*int64)(unsafe.Add(c, uint32(b)+8))
		e = 1000000000
		f = base.I64_div_u_s(d, e)
		*(*int64)(unsafe.Add(c, uint32(l0))) = f
		i = base.I32_div_u_s(base.I32_wrap_i64(d-f*e), int32(1000))
		*(*int64)(unsafe.Add(c, uint32(l0)+8)) = base.I64_extend_i32_u(i)
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return 0
}
func Fn10418(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, e, f int32
	var g, h, i, l int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[203]))
	m.StepsLeft = b - 1
	d = Fn10427(m, k, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[20])) = d
		f = -1
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		g = *(*int64)(unsafe.Add(a, uint32(c)+8))
		h = 1000000000
		i = base.I64_div_u_s(g, h)
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		l = g - i*h
		*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(l)
		f = e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn10424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, d, e, h, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	m.StepsLeft = b - 1
	d = Fn10429(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[20])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn10425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, d, e, h, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	m.StepsLeft = b - 1
	d = Fn10431(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[20])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn10446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10440(m, l0, c+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[20])) = 44
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[61]))
		m.StepsLeft = a - 1
		i = Fn10436(m, d, h, l1)
		b = m.M
		a = m.StepsLeft
		f = i
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn10458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, e, h, d int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if 4 <= uint32(l3) {
		*(*int32)(unsafe.Add(c, _consts[20])) = 58
		d = -1
	} else {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
		m.StepsLeft = b - 1
		g = m.Wasi_snapshot_preview1.Sock_recv(m, l0, a+8, int32(1), l3, a+4, a+2)
		c = m.M
		b = m.StepsLeft
		e = g & 65535
		if e != 0 {
			*(*int32)(unsafe.Add(c, _consts[20])) = e
			d = -1
		} else {
			h = *(*int32)(unsafe.Add(c, uint32(a)+4))
			d = h
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return d
}
func Fn10459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, e, h, d int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if l3 != 0 {
		*(*int32)(unsafe.Add(c, _consts[20])) = 58
		d = -1
	} else {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
		m.StepsLeft = b - 1
		g = m.Wasi_snapshot_preview1.Sock_send(m, l0, a+8, int32(1), int32(0), a+4)
		c = m.M
		b = m.StepsLeft
		e = g & 65535
		if e != 0 {
			*(*int32)(unsafe.Add(c, _consts[20])) = e
			d = -1
		} else {
			h = *(*int32)(unsafe.Add(c, uint32(a)+4))
			d = h
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return d
}
func Fn10477(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, ac, u, v, w, x, j, y, k, z, A, l, B, C int64
	var D, E, F, G, H, I, d, J, ad, e, n, K, ae, f, o, L int32
	var af, g, N, b, O, P, p, Q, q, R, S, h, ag, r, T, U int32
	var V, W, X, i, ah, Y, Z, ai, aa, s, ab int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(t-67908586878892801) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[20])) = 61
	ab = 0
d:
	m.StepsLeft = c
	return ab
b:
	D = l1 + 32
	E = l1 + 36
	F = l1 + 40
	if D != 0 {
		goto e
	}
f:
	if E != 0 {
		goto g
	}
h:
	if F != 0 {
		goto i
	}
j:
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	u = t + ac
	G = 0
	H = -1
	if uint64(u-67908586878892801) < 18310926899920143615 {
		s = H
		goto a
	}
	v = u - 951868800
	w = 86400
	x = base.I64_div_s(v, w)
	j = v - x*w
	y = 63
	k = j>>(uint(y)%64) + x
	z = 146097
	A = base.I64_div_s(k, z)
	l = k - A*z
	I = base.I32_wrap_i64(l)
	if l < 0 {
		goto k
	}
	d = I
l:
	J = 36524
	ad = base.I32_div_u_s(d, J)
	if uint32(d-146096) < uint32(J) {
		goto m
	}
	e = ad
n:
	n = e*-36524 + d
	K = 1461
	ae = base.I32_div_s(n, K)
	if uint32(n-36525) < uint32(K) {
		goto o
	}
	f = ae
p:
	o = f*-1461 + n
	L = 365
	af = base.I32_div_s(o, L)
	if uint32(o-1460) < uint32(L) {
		goto q
	}
	g = af
r:
	N = 31
	b = g*-365 + o
	if N <= b {
		goto s
	}
	S = b
	h = G
t:
	ag = base.B2i32(9 < uint32(h))
	B = (l>>(uint(y)%64)+A)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ag)
	if uint64(B-2147483548) < 18446744069414584320 {
		s = H
		goto a
	}
	r = 0
	T = 306
	if b < T {
		goto u
	}
	U = b - T
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U
	C = base.I64_rem_s(k+3, int64(7))
	V = base.I32_wrap_i64(C)
	if C < 0 {
		goto w
	}
	W = V
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + 1
	X = base.I32_wrap_i64(j)
	if j < 0 {
		goto y
	}
	i = X
z:
	ah = base.I32_div_u_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(B) + 100
	Y = 60
	Z = base.I32_div_u_s(i, Y)
	ai = base.I32_rem_u_s(Z, Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	if 9 < uint32(h) {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - Z*60
	s = 0
a:
	if 0 <= s {
		ab = l1
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(F))) = 11742710
	goto j
k:
	d = I + 146097
	goto l
m:
	e = 3
	goto n
o:
	f = 24
	goto p
q:
	g = 3
	goto r
s:
	O = b
	P = N
	p = G
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = p + 1
	q = O - P
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[204]))))
	if R <= q {
		O = q
		P = R
		p = Q
		goto C
	}
	S = q
	h = Q
	goto t
u:
	U = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
	goto v
w:
	W = V + 7
	goto x
y:
	i = X + 86400
	goto z
A:
	aa = -10
	goto B
}
func Fn10540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, e, f, h, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	e = -1
	if l2 < 0 {
		*(*int32)(unsafe.Add(c, _consts[20])) = 28
		d = e
	} else {
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
		m.StepsLeft = a - 1
		f = Fn10431(m, l0, l1, l2, b+12)
		c = m.M
		a = m.StepsLeft
		if f != 0 {
			*(*int32)(unsafe.Add(c, _consts[20])) = f
			d = e
		} else {
			h = *(*int32)(unsafe.Add(c, uint32(b)+12))
			d = h
		}
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn10542(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c - 1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
	return 0
}
func Fn10545(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, d, k, l int32
	m.StepsLeft = a - 1
	e = Fn10546(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j&1 == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return e | h
a:
	m.StepsLeft = a
	return 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto d
	}
e:
	if c != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(b, _consts[205]))
	if l0 == k {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn10608(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10608(m, l0)
	b = m.M
	a = m.StepsLeft
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(d)+52)) = c
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[205])) = c
	goto i
}
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if l1 == 2 {
		goto b
	}
	if 1 < uint32(l1) {
		c = b
		goto c
	}
	if l1 != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e | 64
	c = 0
c:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
}
func Fn10571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var k, a, c, S, D, l, v, n, T, E, o, w, p, U, x, q int32
	var y, r, V, F, G, e, f, i, H, W, s, z, X, I, J, K int32
	var L, A, N, B, g, h, t, O, Y, P, Q, C, u, j, R int32
	k = 0
	a = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	c = l2 + 256
	if base.B2i32(a&3 == k)|base.B2i32(c == k) == k {
		goto d
	}
	e = a
	f = c
	i = base.B2i32(c != k)
b:
	if i == 0 {
		goto c
	}
	H = 0
	W = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(H == W)|base.B2i32(uint32(f) < 4) == H {
		goto e
	}
	N = e
	B = f
f:
	if B == 0 {
		goto c
	}
	g = N
	h = B
a:
	t = g
	O = h
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if 0 == Y {
		goto h
	}
	P = 1
	Q = O - P
	if Q != 0 {
		t = t + P
		O = Q
		goto g
	}
c:
	C = 0
i:
	if C != 0 {
		goto j
	}
	u = c
k:
	if uint32(u) < uint32(l2) {
		goto l
	}
	j = l2
m:
	if j != 0 {
		goto n
	}
o:
	R = a + u
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = j + a
	m.StepsLeft = d
	return j
d:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if S == 0 {
		goto p
	}
	D = 1
	l = c - D
	v = 0
	n = a + D
	if base.B2i32(n&3 == v)|base.B2i32(l == v) != 0 {
		e = n
		f = l
		i = base.B2i32(l != v)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if T == 0 {
		g = n
		h = l
		goto a
	}
	E = 2
	o = c - E
	w = 0
	p = a + E
	if base.B2i32(p&3 == w)|base.B2i32(o == w) != 0 {
		e = p
		f = o
		i = base.B2i32(o != w)
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if U == 0 {
		g = p
		h = o
		goto a
	}
	x = 3
	q = c - x
	y = 0
	r = a + x
	if base.B2i32(r&x == y)|base.B2i32(q == y) != 0 {
		e = r
		f = q
		i = base.B2i32(q != y)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V == 0 {
		g = r
		h = q
		goto a
	}
	F = 4
	G = c - F
	e = a + F
	f = G
	i = base.B2i32(G != 0)
	goto b
p:
	g = a
	h = c
	goto a
e:
	s = e
	z = f
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	X = *(*int32)(unsafe.Add(b, uint32(s)))
	I = X ^ 0
	J = -2139062144
	if (16843008-I|I)&J != J {
		g = s
		h = z
		goto a
	}
	K = 4
	L = s + K
	A = z - K
	if 3 < uint32(A) {
		s = L
		z = A
		goto q
	}
	N = L
	B = A
	goto f
h:
	C = t
	goto i
j:
	u = C - a
	goto k
l:
	j = u
	goto m
n:
	base.MemoryCopy(m, l1, a, j)
	goto o
}
func Fn10589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, j, k, e, f, g, b, l, h, i int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if base.B2i32(d == 0)|base.B2i32(d != j) != 0 {
		h = d
		i = j
		goto a
	}
	k = 1
	e = l0 + k
	f = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	b = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if b == 0 {
		h = b
		i = g
		goto a
	}
	l = 1
	if b == g {
		e = e + l
		f = f + l
		goto b
	}
	h = b
	i = g
a:
	m.StepsLeft = a
	return h - i
}
func Fn10593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, l, n, c, i, d, o, j, k int32
	e = *(*int32)(unsafe.Add(b, _consts[206]))
	if e == 0 {
		goto a
	}
	g = e
b:
	if uint32(l0) <= 76 {
		goto c
	}
	h = 0
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[207]))))
	n = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	c = Fn10499(m, l+11740984, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	if uint32(l2) <= uint32(i) {
		goto e
	}
	j = i + 1
	if j != 0 {
		goto f
	}
g:
	k = 0
h:
	m.StepsLeft = a
	return k
a:
	f = 29503808
	*(*int32)(unsafe.Add(b, _consts[206])) = f
	g = f
	goto b
c:
	h = l0
	goto d
e:
	if l2 == 0 {
		k = 68
		goto h
	}
	d = l2 - 1
	if d != 0 {
		goto i
	}
j:
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(o)
	m.StepsLeft = a
	return 68
i:
	base.MemoryCopy(m, l1, c, d)
	goto j
f:
	base.MemoryCopy(m, l1, c, j)
	goto g
}
func Fn10605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, O, f, j, P, k, l, B, Q, C, D, E, n, o, R int32
	var p, F, q, r, G, S, s, c, T, H, U, d, t, V, W, u int32
	var v, I, X, J, K, L, w, x, Y, y, N, g, z, Z, aa int32
	var h, i int64
	if l0 != 0 {
		e = l0
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		e = A
		goto b
	}
	m.StepsLeft = b
	return 0
b:
	O = m.G0
	f = O - 32
	h = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j == 0 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if P != 0 {
		goto f
	}
	r = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = r + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	if S == j {
		r = G
		goto g
	}
	s = G - 1
c:
	c = s + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T == 0 {
		goto h
	}
	U = m.G0
	d = U - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	W = Fn10588(m, c, base.I32_extend8_s(t))
	a = m.M
	b = m.StepsLeft
	g = W
a:
	m.G0 = d + 32
	z = g - c + c
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return c
e:
	s = 0
	goto c
f:
	k = l1 + 1
	l = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = f + int32(uint32(l)>>3)&28
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(Q) | int64(C<<(uint(l)%32)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		k = k + C
		l = D
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == 0 {
		q = e
		goto d
	}
	n = e
	o = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(o)>>3)&28)))
	if int32(uint32(R)>>(uint(o)%32))&1 == 0 {
		q = n
		goto d
	}
	p = n + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if F != 0 {
		n = p
		o = F
		goto m
	}
	q = p
d:
	s = q - e
	goto c
h:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	m.StepsLeft = b
	return H
n:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	u = l1 + 1
	v = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = d + int32(uint32(v)>>3)&28
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = int32(int64(X) | int64(J<<(uint(v)%32)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K != 0 {
		u = u + J
		v = K
		goto o
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		g = c
		goto a
	}
	w = c
	x = L
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(x)>>3)&28)))
	if int32(uint32(Y)>>(uint(x)%32))&1 != 0 {
		g = w
		goto a
	}
	y = w + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if N != 0 {
		w = y
		x = N
		goto p
	}
	g = y
	goto a
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if V != 0 {
		goto n
	}
	goto j
k:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + 1
	m.StepsLeft = b
	return c
}
func Fn10609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i := m.M
	var d, e, f, b, c, j, g int32
	var h int64
	d = 0
	if l0 == d {
		b = d
	} else {
		h = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		e = base.I32_wrap_i64(h)
		if uint32(l0|l1) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(h)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	}
	m.StepsLeft = a - 1
	c = Fn10607(m, b)
	i = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(i, uint32(c-4))))
		g = 0
		if base.B2i32(j&3 == g)|base.B2i32(b == g) != 0 {
		} else {
			base.MemoryFill(m, c, int32(0), b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn10615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var a, b, c, d int64
	var e, f int32
	a = l1 & 9223372036854775807
	b = 9223090561878065152
	if a == b {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(b) < uint64(a))
	}
	c = l3 & 9223372036854775807
	d = 9223090561878065152
	if c == d {
		f = base.B2i32(l2 != 0)
	} else {
		f = base.B2i32(uint64(d) < uint64(c))
	}
	return e | f
}
func Fn10619(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, g, c int32
	var d, h, i, e, f, n, o, j, k int64
	l = m.G0
	a = l - 16
	m.G0 = a
	if l1 != 0 {
		d = base.I64_extend_i32_u(l1)
		h = 0
		g = base.I32_clz(l1)
		c = 112 - (g ^ 31)
		if c&64 != 0 {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c+-64)) % 64)
		} else {
			if c == 0 {
				e = d
				f = h
			} else {
				i = base.I64_extend_i32_u(c)
				e = d << (uint(i) % 64)
				f = h<<(uint(i)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		n = *(*int64)(unsafe.Add(b, uint32(a)+8))
		o = *(*int64)(unsafe.Add(b, uint32(a)))
		j = n ^ 281474976710656 + base.I64_extend_i32_u(16414-g)<<48
		k = o
	} else {
		j = 0
		k = 0
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	m.G0 = a + 16
	return
}
func Fn10626(m *base.Module, l0 int32, l1 float32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[208]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn709(m, 1, 8633190, c)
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
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	k = *(*int32)(unsafe.Add(b, uint32(j-40)))
	m.StepsLeft = a - 1
	l = Fn8034(m, k, l2, l1, float32(0))
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 1 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn10641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var d, e, f, g, o, b, p, h, i, q, r, a, j, k, l, n int32
	if uint32(l0) <= uint32(l6) {
		goto a
	}
	g = int32(uint32(l0)>>16) ^ l0
	o = base.I32_rem_u_s(g*73244475, l4)
	b = int32(*(*int16)(unsafe.Add(c, uint32(l5+o<<1))))
	if b <= 0 {
		goto b
	}
	p = base.I32_rem_u_s((b^g)*73244475, l2)
	h = p
c:
	i = l3 + h<<3
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	if l0 == q {
		goto d
	}
	a = -1
e:
	if l1 == 11563876 {
		goto f
	}
	j = a
g:
	if l0 == 304 {
		goto h
	}
	k = a
i:
	if a == -1 {
		goto j
	}
	l = k
k:
	n = l
l:
	return n
a:
	if 25 < uint32(l0-65) {
		n = l0
		goto l
	}
	d = l0 | 32
	if l1 == 11563876 {
		goto m
	}
	e = d
n:
	if l0 == 73 {
		goto o
	}
	f = d
p:
	return f
m:
	e = 305
	goto n
o:
	f = e
	goto p
b:
	h = 0 - b
	goto c
d:
	r = *(*int32)(unsafe.Add(c, uint32(i)+4))
	a = r
	goto e
f:
	j = 105
	goto g
h:
	k = j
	goto i
j:
	l = l0
	goto k
}
func Fn10645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j int32
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 28
	m.StepsLeft = b - 1
	f = Fn709(m, e, 8508390, a)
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
	m.G0 = a + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = 4
	h = *(*int32)(unsafe.Add(c, uint32(a)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = h
	i = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn8847(m, l1, i-56, l2, 5, a+8)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10650(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn709(m, g, 8513353, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d-l1))) = l
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8591515, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, h, e, i, j, k, c, l, n, o, p, q, r int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	i = Fn9048(m, e-4168)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[167]))
	c = d + 8
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[209])) = k
	*(*int32)(unsafe.Add(a, _consts[210])) = 1
	o = *(*int32)(unsafe.Add(a, uint32(e-4152)))
	m.StepsLeft = b - 1
	Fn2999(m, o, l2, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[210])) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[209])) = r
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	goto e
}
func Fn10659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n == l2 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn10660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&l2 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn10661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&l3 == l2 {
		goto c
	}
	f = l4
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = l5
	goto d
}
func Fn10664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if n == l2 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[175]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn10672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, g, i, j, w, x, b, k, l, f, y, n, z, h, o int32
	var c, A, B, C, D, p, e, q, r, s, t, u, E, F, G int64
	v = m.G0
	g = v - 16
	m.G0 = g
	m.StepsLeft = d - 1
	i = Fn10440(m, l0, g+12, 29503500, 29503504, 1)
	a = m.M
	d = m.StepsLeft
	j = -1
	if i == j {
		*(*int32)(unsafe.Add(a, _consts[20])) = 44
		o = j
	} else {
		w = *(*int32)(unsafe.Add(a, _consts[61]))
		x = m.G0
		b = x + -64
		m.G0 = b
		k = -1
		m.StepsLeft = d - 1
		l = Fn10432(m, i, (l2^k)&1, w, b)
		a = m.M
		d = m.StepsLeft
		if l != 0 {
			*(*int32)(unsafe.Add(a, _consts[20])) = l
			h = k
		} else {
			c = 0
			*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
			A = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(l1)+16)) = A
			B = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l1)+8)) = B
			C = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l1))) = C
			*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
			*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
			D = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l1)+48)) = D
			*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
			f = 0
			*(*int32)(unsafe.Add(a, uint32(l1)+100)) = f
			*(*int32)(unsafe.Add(a, uint32(l1)+84)) = f
			p = *(*int64)(unsafe.Add(a, uint32(b)+56))
			e = 1000000000
			q = base.I64_div_u_s(p, e)
			*(*int64)(unsafe.Add(a, uint32(l1)+104)) = q
			r = *(*int64)(unsafe.Add(a, uint32(b)+48))
			s = base.I64_div_u_s(r, e)
			*(*int64)(unsafe.Add(a, uint32(l1)+88)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)+40))
			u = base.I64_div_u_s(t, e)
			*(*int64)(unsafe.Add(a, uint32(l1)+72)) = u
			E = t - u*e
			*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(E)
			F = r - s*e
			*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(F)
			G = p - q*e
			*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(G)
			*(*int32)(unsafe.Add(a, uint32(l1)+140)) = f
			*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
			*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
			*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
			y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
			n = (y - 2) & 255
			if 5 < uint32(n) {
				h = f
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[211])))
				*(*int32)(unsafe.Add(a, uint32(l1+24))) = z
				h = f
			}
		}
		m.G0 = b - -64
		o = h
	}
	m.G0 = g + 16
	m.StepsLeft = d
	return o
}
func Fn10673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, d, f, h, i, j, k int32
	var e, l int64
	g = m.G0
	a = g - 112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = base.I64_extend_i32_s(l0 - l0)
	if 1|base.B2i32(base.I64_extend_i32_s(d-l0) <= e) != 0 {
		f = d
	} else {
		f = l0 + base.I32_wrap_i64(e)
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = f
	m.StepsLeft = c - 1
	l = Fn10570(m, a, l2, 1, l3)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if l1 != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(a)+96))
		j = *(*int32)(unsafe.Add(b, uint32(a)+4))
		k = *(*int32)(unsafe.Add(b, uint32(a)+40))
		*(*int32)(unsafe.Add(b, uint32(l1))) = i + (l0 + (j - k))
	} else {
	}
	m.G0 = a + 112
	m.StepsLeft = c
	return base.I32_wrap_i64(l)
}
func Fn10684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, o, f, p, c, q, r, g, h, s, i, j, k, l, t int32
	var n, u int32
	d = 0
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn689(m, c, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto b
	}
	i = c
	j = 9
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, j, k, 0, l, i)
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
	Fn1497(m, n, l2, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	n = r
	goto b
}
func Fn10700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, e, j, k, c, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(d-4)))
	e = d - 8
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o&64 != 0 {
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
	m.StepsLeft = a - 1
	Fn2711(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 6
	goto e
}
func Fn10727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		m.StepsLeft = b - 1
		Fn670(m)
		a = m.M
		b = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if g == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l4)))
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if d&65280 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
		}
	}
	m.StepsLeft = b
	return
}
func Fn10737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn709(m, e, 8633190, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	if g == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-l2)))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = k
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
