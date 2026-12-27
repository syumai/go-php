package p95

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p89"
	"unsafe"
)

func Fn46(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, c, g int64
	var d, h, f int32
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	c = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 < uint64(c) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) <= uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(l1))) = g | base.I64_extend_i32_u(f&127)<<(uint(c)%64)
	if f < 0 {
		c = c + 7
		goto b
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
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
			h = Fn17684(m, e, g)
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
		o = Fn17681(m, i)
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
			h = Fn17684(m, e, g)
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
		k = Fn17681(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
	}
	m.StepsLeft = a
	return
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
	Fn4936(m, c)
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
	Fn17682(m, c)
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
	o = 13338388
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
func Fn131(m *base.Module, l0 int32, l1 int32) {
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
func Fn134(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn129(m, l0+16)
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
d:
	l = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if l == 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4475(m, f, 8628110, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4966(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn99(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8986800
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
	Fn4475(m, e, 8700082, e)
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
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	e = Fn4985(m, i, d*12)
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
func Fn182(m *base.Module, l0 int32, l1 int32) {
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
	Fn4475(m, f, 8654362, f)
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
	Fn671(m)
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
func Fn256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 8471392
a:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	k = Fn4452(m, 0, 8787681, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	f = k
	goto b
d:
	d = 8446175
	goto a
e:
	d = 8703749
	goto a
f:
	d = 8585768
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = *(*int32)(unsafe.Add(b, _consts[4]))
	if e != 0 {
		m.StepsLeft = a - 1
		c = Fn4965(m)
		b = m.M
		a = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = a
			return 0
		}
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = 210453397504
		*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
		base.MemoryCopy(m, c+16, int32(8485118), int32(49))
		g = 0
		*(*uint8)(unsafe.Add(b, uint32(c)+65)) = uint8(g)
		m.StepsLeft = a
		return c
	}
	d = *(*int32)(unsafe.Add(b, _consts[5]))
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = h | 536870912
	m.StepsLeft = a
	return 0
}
func Fn270(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[6]))
	e = *(*int32)(unsafe.Add(b, uint32(j+d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	k = Fn712(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
c:
	m.StepsLeft = a - 1
	n = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4506(m, c, l1, n)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = a - 1
	p = Fn269(m, h)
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
func Fn271(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[6]))
	e = *(*int32)(unsafe.Add(b, uint32(i+d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	j = Fn712(m, l0)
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
	o = Fn269(m, n)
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
func Fn299(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn310(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn315(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[7]))))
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
func Fn333(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn17647(m, d+16)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(z != 0)
d:
	if f != 0 {
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 8632582, 3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	m.StepsLeft = a
	return
e:
	G = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 8585510, 2)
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
	F = Fn17647(m, c+16)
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
	u = Fn4701(m, d+16, j, 8638543, j)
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
	w = Fn4701(m, d+16, k, 8488266, k)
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
	y = Fn4701(m, d+16, n, 8574873, n)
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
	A = Fn4701(m, c+16, p, 8638543, p)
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
	C = Fn4701(m, c+16, q, 8488266, q)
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
	E = Fn4701(m, c+16, s, 8574873, s)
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
func Fn348(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn349(m, g, c+8, g, c)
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
func Fn411(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = *(*int32)(unsafe.Add(b, _consts[9]))
	if G == 0 {
		g = d
		goto a
	}
	h = l0
	i = 8990864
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
	x = Fn3202(m)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto i
	}
	k = 8774443
j:
	m.StepsLeft = a - 1
	H = Fn17670(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn4772(m, 8990864, 24, k, H, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, _consts[10]))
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
	P = Fn17657(m, f+16, c+16, C)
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
	Fn4936(m, c)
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
	J = Fn4490(m, c)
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
func Fn448(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, i, 8471344, i)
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
func Fn486(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, i, k, 0, h, j)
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
	Fn672(m, d, d)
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
func Fn494(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8596233, a)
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
	Fn492(m, l1, 1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn505(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, h, i, j, f, k int32
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	if c == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = d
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
	Fn4635(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if f == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4374(m, c)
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
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4451(m, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn508(m, l0, c, l1)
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
	Fn4936(m, c)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn529(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4451(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = h + 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn505(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4677(m, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4471(m, 1, 8786785, c)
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
func Fn548(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4984(m, c&-8+24)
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
func Fn563(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4651(m, k)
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
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, e, h, d, i int32
	f = l0
	m.StepsLeft = a - 1
	c = Fn577(m, 12)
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
		d = 13433712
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
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g int32
	d = l0
	m.StepsLeft = c - 1
	b = Fn577(m, 44)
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
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	m.StepsLeft = c
	return b
}
func Fn592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, g, n, h int32
	i = l0
	m.StepsLeft = b - 1
	c = Fn577(m, 28)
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
		f = *(*int32)(unsafe.Add(a, _consts[13]))
		if uint32(e) < uint32(f) {
			g = e
		} else {
			g = f
		}
		h = g
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[13]))
		h = n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b
	return c
}
func Fn596(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn577(m, b<<3+12)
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
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, k, l, f, n, g, h int32
	i = *(*int32)(unsafe.Add(b, _consts[9]))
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
	k = Fn696(m, l0, l2, l3)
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
	f = Fn691(m, l0, l3)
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
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, e int32
	var k, f int64
	c = 0
	m.StepsLeft = b - 1
	g = Fn772(m, l0, c, c, c, l2, l3)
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
func Fn709(m *base.Module, l0 int32) {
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4427(m, j)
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
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[14]))
	if h == i {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn369(m, l0, h)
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
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn3134(m, l0, 8, 0, b+12)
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
	Fn3063(m, l0, 8546827, 2, 1, 56, 8546787, 0)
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
func Fn821(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3134(m, l0, d, 0, b+d)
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
	Fn3063(m, l0, 8546827, 2, 1, 56, 8546787, 0)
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
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn17537(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn17670(m, t)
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
	v = 8521194
	if (l1^v)&3 != 0 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(W)
	if W == 0 {
		goto n
	}
	X = 1
	w = l1 + X
	j = l2 - X
	x = 0
	au = 8521195
	if 0|base.B2i32(j == x) == x {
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
	s = Fn17537(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	N = Fn17670(m, s)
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
	ar = Fn4993(m, R)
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
	R = 8521194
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
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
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
	av = 8521196
	if 1|base.B2i32(k == z) != z {
		c = k
		f = av
		d = y
		i = base.B2i32(k != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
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
	aw = 8521197
	if 0|base.B2i32(l == B) != B {
		c = l
		f = aw
		d = A
		i = base.B2i32(l != B)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(ac)
	if ac == 0 {
		e = l
		g = A
		goto a
	}
	ad = 4
	ae = l2 - ad
	c = ae
	f = 8521198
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
func Fn838(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn4506(m, h, 8672038, 27)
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
	i = 8553146
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn4475(m, 0, 8558198, d)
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
	Fn4936(m, b)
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
func Fn840(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4549(m, k, 8672038, 27, c)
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
func Fn879(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn882(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, h, j int32
	var c, i int64
	if l2 == 88 {
		e = 9054240
	} else {
		e = 9054208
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
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn954(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = Fn945(m, l1, l0, 0)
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
	A = Fn945(m, l1, l0, e)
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
func Fn961(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, g, h, d, i, j, k, l, n int32
	e = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	c = Fn953(m, e, l1)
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
	k = Fn4993(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
	m.StepsLeft = b - 1
	Fn986(m, c)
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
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
func Fn984(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, c, k, d, f int32
	m.StepsLeft = a - 1
	g = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if e != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	i = Fn4993(m, l1)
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
	Fn4936(m, e)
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
func Fn1079(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4390(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn4538(m, f)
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
	j = Fn4549(m, d, 8657495, 13, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1205(m, l0-24, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4549(m, d, 8664789, 8, c)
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
func Fn1083(m *base.Module, l0 int32) {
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
	Fn982(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4365(m, l0)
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
	Fn4936(m, c)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4966(m)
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
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 9448288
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
	Fn4475(m, e, 8700082, e)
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
func Fn1101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, i, f, j, k, l, g int32
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if d != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[19])) = e
	c = *(*int32)(unsafe.Add(b, _consts[20]))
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
	Fn4635(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[20])) = g
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	Fn4936(m, d)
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
	Fn4374(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1155(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn1145(m, c+12, j)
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
	Fn4475(m, 0, 8453616, c)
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
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn975(m, s, 0)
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
	Fn957(m, c, f)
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
	Fn1138(m, n)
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
	x = Fn954(m, f, w, e+12, g, g)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(c)+176))
	z = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn957(m, c, y+z)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	m.StepsLeft = b - 1
	Fn957(m, c, base.I64_extend_i32_s(j*3600)+(f+base.I64_extend_i32_s(k)))
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k int32
	_ = e
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	e = Fn719(m, l0, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn983(m, l1+72)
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
func Fn1229(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	l = Fn719(m, l1, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	p = Fn983(m, o)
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
func Fn1231(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[9]))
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
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	e = Fn126(m, p)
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
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn5017(m, d, g, 0)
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
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i int32
	m.StepsLeft = b - 1
	c = Fn4992(m, 1, 44)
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
	h = Fn4984(m, d)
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
func Fn1331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, w, x, c, n, o, y, d, e, p, q, z, r, A, f, g int32
	var h, s, t, u, i, v, j, k int32
	l = 0
	w = *(*int32)(unsafe.Add(b, _consts[23]))
	if w == l {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[24]))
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
	y = *(*int32)(unsafe.Add(b, _consts[25]))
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
func Fn1382(m *base.Module, l0 int32) {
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
func Fn1383(m *base.Module, l0 int32) {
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
	Fn4936(m, d)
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
	Fn4936(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn17682(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1431(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, i, c, d, j, g, k, l, h int32
	f = 0
	m.StepsLeft = a - 1
	e = Fn1424(m, l0, f)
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
	c = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4984(m, c&-8+24)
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
	Fn4936(m, e)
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
func Fn1444(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, e int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if f == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[27]))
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
	c = Fn4934(m, 24)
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
func Fn1452(m *base.Module, l0 int32) int32 {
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto o
	}
	goto l
n:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
o:
	m.StepsLeft = a
	return 0
}
func Fn1520(m *base.Module, l0 int32, l1 int32) {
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
func Fn1685(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn1698(m, 9609684)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9609684
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	d = Fn4506(m, i+44, 8645607, 8)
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
func Fn1695(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a - 1
	j = Fn4390(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn4538(m, j)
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
	p = Fn4556(m, o, c)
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
	Fn671(m)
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
func Fn1701(m *base.Module, l0 int32) int32 {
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
	Fn4369(m, c, l0)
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
func Fn1778(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1782(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, k, j, 0, n, l)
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
	x = Fn1776(m, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1778(m, x, 1)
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
	Fn672(m, g, g)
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
func Fn1835(m *base.Module, l0 int32, l1 int32) {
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
func Fn1872(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(b, _consts[28]))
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
func Fn1908(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn4375(m, p, l1)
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
	d = Fn4378(m, c)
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
func Fn1934(m *base.Module, l0 int32) {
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
	Fn4936(m, d)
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4936(m, e)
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
func Fn1970(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8762136, a)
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
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2004(m *base.Module, l0 int32) int32 {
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
	j = Fn4505(m, i+44, 8515805, 17)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = 0
	m.StepsLeft = a - 1
	Fn3210(m, j, l0+8, l, c, d, d, d, d)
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
	Fn4652(m, c)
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
func Fn2010(m *base.Module, l0 int32) {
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
	g = Fn4567(m, f, base.I32_rotl(l0, int32(29)))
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
	Fn4568(m, d)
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
	Fn4936(m, e)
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
	Fn17682(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn2023(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = b - 1
		Fn671(m)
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
func Fn2029(m *base.Module, l0 int32, l1 int32) {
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
	Fn4652(m, l0+16)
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
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	g = Fn507(m, f, 8533484, 0)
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
func Fn2032(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	j = Fn507(m, i, 8533515, 0)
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
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2009(m, d, c-56)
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
func Fn2037(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(c) <= 4 {
		goto c
	}
	h = 8546723
d:
	m.StepsLeft = b - 1
	d = Fn270(m, n, h)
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
	Fn671(m)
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
	o = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[31])))
	h = o
	goto d
}
func Fn2042(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, i, e, f, j, k, l, n int32
	d = l0 - 56
	m.StepsLeft = a - 1
	Fn2010(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4652(m, l0-40)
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
	Fn4635(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4365(m, l0)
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
	Fn4374(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2067(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2070(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4506(m, l1, 8421087, 4)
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
	x = Fn4665(m, f, 0)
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
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2150(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2216(m *base.Module, l0 int32) int32 {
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
	s = Fn2217(m, l0)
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
func Fn2261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn2331(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	f = Fn2332(m, e, (i*l1+3)&-4)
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
	g = Fn2338(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	m.StepsLeft = a - 1
	l = Fn2339(m, g, l1)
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
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) {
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
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2581(m *base.Module, l0 int32) {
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
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(c, uint32(g)+uint32(_consts[32]))))
	k = int32(*(*uint8)(unsafe.Add(c, uint32(i)+uint32(_consts[32]))))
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
func Fn2623(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn2654(m, 8774698, 1, l1)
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
	e = Fn2625(m, l0+4, l1)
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
	q = Fn2654(m, 8774616, 1, l1)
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
	l = Fn2624(m, k, l1)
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
	i = Fn2654(m, g, h, l1)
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
func Fn2626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn2576(m, d, i, c)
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
func Fn2637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn5017(m, l2, f, 0)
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
func Fn2679(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4653(m, c+8)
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
	n = *(*int32)(unsafe.Add(b, _consts[11]))
	if n != 0 {
		goto g
	}
	d = 0
h:
	e = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn4652(m, l1)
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
	i = Fn776(m, c, l1)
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
func Fn2760(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, d int32
	var e int64
	_, _ = f, i
	m.StepsLeft = a - 1
	f = Fn2562(m, 13429056, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.MemoryFill(m, int32(13429056), int32(0), int32(40))
	m.StepsLeft = a - 1
	Fn2592(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, _consts[33])) = e
	*(*int64)(unsafe.Add(b, _consts[34])) = e
	c = 0
	*(*int32)(unsafe.Add(b, _consts[35])) = c
	m.StepsLeft = a - 1
	i = Fn2362(m, 13428768, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(b, _consts[36])) = 0
		d = 0
		*(*int32)(unsafe.Add(b, _consts[37])) = d
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2779(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3140(m, l0, l1, 511, 0)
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
	k = Fn17654(m, l1, 0, 10)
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
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn3131(m, l1, c, l)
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
	t = *(*int32)(unsafe.Add(b, uint32((s^e)&255<<2)+uint32(_consts[38])))
	o = 1
	e = t ^ int32(uint32(e)>>8)
	g = g + o
	h = h - o
	goto e
}
func Fn2865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn17621(m, l0)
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
	j = Fn1311(m, c+15, 1)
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
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, f, c, g, d, e, h, i int32
	m.StepsLeft = a - 1
	b = Fn2865(m, l0, l1, l2, l3)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2865(m, l0, l1, l2, l3)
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
	h = Fn2865(m, l0, l1, l2, l3)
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
func Fn2940(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, d, f, g, l, n, o int32
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8677188
	*(*int32)(unsafe.Add(b, uint32(c))) = 8427139
	m.StepsLeft = a - 1
	Fn1401(m, 2, c)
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
	f = Fn326(m, 8612563, 13)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto b
	}
	g = 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = 8598770
	m.StepsLeft = a - 1
	Fn1401(m, 2, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1454(m, l0)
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
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	g = Fn17512(m, l1, d+12, 30233116, 30233120, 1)
	b = m.M
	a = m.StepsLeft
	if g == -1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	e = Fn17507(m, g, t, 67117060)
	b = m.M
	a = m.StepsLeft
	if e == -1 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn17508(m, e)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		f = h
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn17497(m, e)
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
	i = Fn3123(m, 10596756, c, 0, l2)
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
	Fn17682(m, x)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn17682(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn17497(m, w)
	b = m.M
	a = m.StepsLeft
b:
	j = 0
i:
	m.StepsLeft = a
	return j
d:
	k = 9630688
	l = *(*int32)(unsafe.Add(b, _consts[39]))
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
	q = Fn1429(m, l1)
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
	*(*int32)(unsafe.Add(b, _consts[41])) = 44
	c = 0
	goto h
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn17480(m, i)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto b
	}
	f = c + 9
	m.StepsLeft = a - 1
	g = Fn17670(m, f)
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
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[42]))) = uint8(j)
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
func Fn3053(m *base.Module, l0 int32) {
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
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4936(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4936(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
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
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	i = Fn4451(m, 0, l5, l6)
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
	e = 8593794
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	Fn3060(m, e, g, l1, l2, l3, l4, i)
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
func Fn3066(m *base.Module, l0 int32) {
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn4936(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn4936(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, d)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn3069(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn799(m, h, i, 8472547, 6, 1, 0)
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
	Fn671(m)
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
func Fn3070(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[44]))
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[44])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4652(m, c+8)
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
	Fn4652(m, c+8)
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
	Fn3167(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto i
}
func Fn3126(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn3128(m, l0, e, e, f)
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
func Fn3157(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn17559(m, g)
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
	k = *(*int32)(unsafe.Add(b, _consts[45]))
	if k == 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	u = Fn4541(m, l, l0, c)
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
	Fn3158(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, _consts[45]))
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
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn3160(m, l0, c+12, f)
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
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn3208(m, b, d)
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
func Fn3223(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(c, _consts[11]))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	d = l1 & 15
	if d == 6 {
		goto d
	}
	e = 8707448
e:
	if d == 5 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a - 1
	Fn3222(m, l1, f, b)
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
	Fn529(m, 8614685, 0)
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
	e = 8707394
	goto e
f:
	f = 8707470
	goto g
}
func Fn3279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn3278(m, l0, l1, l2, l3, d+12)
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
	Fn4635(m, c)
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
	Fn4651(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3297(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, k, l, i, d, c, n, e, o, f, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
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
	k = Fn3298(m, l0, h)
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
	g = *(*int32)(unsafe.Add(b, _consts[9]))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	if p != 1 {
		d = g
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3298(m, g, f)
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
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4687(m, l0+f, g, l0+h)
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
	Fn4651(m, o)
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
	i = Fn4687(m, l0+f, l0+g, h)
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
	Fn4651(m, o)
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
func Fn3324(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4687(m, l0+n, e, h)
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
	Fn3275(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13434128
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3275(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13434128
	goto e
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
		*(*int32)(unsafe.Add(a, uint32(f))) = j << (uint(e) % 32)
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
		*(*int32)(unsafe.Add(a, uint32(f))) = j << (uint(e) % 32)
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
		*(*int32)(unsafe.Add(a, uint32(f))) = k << (uint(e) % 32)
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
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3337(m, l0, l1, d, c)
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
func Fn3339(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3337(m, l0, l1, d, c)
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
func Fn3340(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3337(m, l0, l1, d, c)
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
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3350(m, l0, l1, d, c)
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
func Fn3352(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3350(m, l0, l1, d, c)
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
func Fn3355(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3354(m, l0, l1, d, c)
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
func Fn3356(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3354(m, l0, l1, d, c)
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
func Fn3359(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3358(m, l0, l1, d, c)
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
func Fn3360(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3358(m, l0, l1, d, c)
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
func Fn3362(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4684(m, l0+f, g, l0+h)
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
	Fn4651(m, o)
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
	Fn4651(m, o)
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
func Fn3369(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13434128
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3275(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13434128
	goto e
}
func Fn3377(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4690(m, l0+f, l0+g, h)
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
	Fn4651(m, o)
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
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4690(m, l0+n, e, h)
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
	Fn3275(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13434128
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3275(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13434128
	goto e
}
func Fn3463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn3580(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3577(m, l0+16, f, c, l1, l0)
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
	Fn3275(m, d, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		f = 13434128
		goto b
	}
e:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	goto d
}
func Fn3586(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3569(m, l0+g, f, c, l1, l0)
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
	Fn3275(m, d, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 13434128
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
}
func Fn3663(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3664(m, l0, l1)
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
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4556(m, g, c)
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
	Fn3265(m)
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
	Fn4651(m, o)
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
func Fn3762(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3761(m, f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3772(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn666(m, f, l0+g)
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
	Fn4651(m, n)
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
func Fn3792(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3787(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3813(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3808(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3829(m, f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3832(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3829(m, l0+f, g, 1, l1, l0)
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
	Fn4651(m, l)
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
func Fn3834(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3829(m, l0+f, l0+g, 8, l1, l0)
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
	Fn4651(m, l)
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
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3829(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3889(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3906(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3905(m, f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3909(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3905(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4651(m, l)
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
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3224(m, i, j, k)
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
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn3231(m, h, l2)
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
	Fn4651(m, o)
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
func Fn3988(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn3983(m, l0, l1, e, c)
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
func Fn4126(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[9])) = i
	m.StepsLeft = b - 1
	Fn199(m, c, 1)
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
func Fn4141(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if k != 1 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn3298(m, l0, e)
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
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4707(m, l0+f, g, l0+h)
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
	Fn4651(m, o)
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
	i = Fn4707(m, l0+f, l0+g, h)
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
	Fn4651(m, o)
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
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4707(m, l0+n, e, h)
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
	Fn3275(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13434128
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3275(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13434128
	goto e
}
func Fn4211(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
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
	k = Fn3298(m, l0, d)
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
func Fn4212(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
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
	k = Fn3298(m, l0, d)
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
func Fn4227(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[47]))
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
	B = Fn17657(m, e+16, c+16, q)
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
func Fn4243(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4257(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4258(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4332(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4334(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4349(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn3983(m, l0, l1, e, c)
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
func Fn4361(m *base.Module, l0 int32, l1 int32) {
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
	Fn4373(m, l0)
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
func Fn4372(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var e, f, g, c, h, d, k, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[48]))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[49]))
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
func Fn4375(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4391(m *base.Module, l0 int32) int32 {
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
	n = Fn4388(m, b)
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
	k = Fn4377(m, b)
	c = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(c, uint32(k)))
	e = l
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn17657(m, e+16, l2+16, v)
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
	y = Fn4490(m, l2)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = z
	goto j
b:
	n = 0
	goto l
}
func Fn4460(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, c, g, h int32
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	if e == 0 {
		goto b
	}
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(d)
	c = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[54])) = c
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	g = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	Fn17474(m, g, -1)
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
	Fn17540(m, -1)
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
func Fn4485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn17647(m, l1+16)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(u != 0)
b:
	v = 13433596
	w = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(e)
	if base.B2i32(e == 0)|w&1 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4934(m, 65536)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	z = 13433592
	*(*int32)(unsafe.Add(a, _consts[57])) = n
	*(*int64)(unsafe.Add(a, _consts[58])) = 70368744187665
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	if B != 0 {
		goto l
	}
m:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	C = Fn17488(m, 12189320, c)
	a = m.M
	b = m.StepsLeft
	D = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[59])) = D + E*1000000000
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
	p = Fn4701(m, l1+16, i, 8638543, i)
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
	r = Fn4701(m, l1+16, j, 8488266, j)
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
	t = Fn4701(m, l1+16, l, 8574873, l)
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
	*(*int64)(unsafe.Add(a, _consts[60])) = d
	*(*int64)(unsafe.Add(a, _consts[61])) = d
	*(*int64)(unsafe.Add(a, _consts[62])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[63])) = d
	*(*int64)(unsafe.Add(a, _consts[64])) = d
	*(*int64)(unsafe.Add(a, _consts[65])) = d
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	g = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = g
	*(*int32)(unsafe.Add(a, _consts[68])) = g
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(g)
	goto m
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, e, g int32
	m.StepsLeft = a - 1
	b = Fn4987(m, 1, l1, l3&-8+24)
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
func Fn4505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, k, l, g, c, d, h, n, o, p, i, q, j, r int32
	f = m.G0
	e = l2 + 1
	if 32769 <= uint32(e) {
		goto b
	}
	g = f - (l2+16)&-16
	m.G0 = g
	c = g
c:
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l1 + d
	if uint32(h) < uint32(l1+l2) {
		goto e
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l2))) = uint8(p)
	m.StepsLeft = a - 1
	i = Fn4506(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		goto f
	}
	j = 0
g:
	if 32769 <= uint32(e) {
		goto h
	}
a:
	m.G0 = f
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	k = Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
i:
	m.StepsLeft = a
	return 0
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(o)
	d = d + 1
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	j = q
	goto g
h:
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn4519(m *base.Module, l0 int32) {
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
	k = Fn4984(m, c<<4|8)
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
	g = Fn4934(m, c<<4|8)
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
	i = Fn4969(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto b
}
func Fn4525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var k, l, n, a, d, e, o, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, _consts[70]))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(c, _consts[71]))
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
func Fn4621(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4510(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	l = Fn4542(m, e, k, c)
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
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn4965(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn99(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10622528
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
	k = Fn4534(m, f-48, 0)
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
func Fn4626(m *base.Module, l0 int32) {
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
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4568(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4365(m, l0)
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
	Fn4601(m, k<<3, c|1, 0)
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
func Fn4631(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[71]))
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
func Fn4646(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[73]))
	m.StepsLeft = a - 1
	g = Fn719(m, c, f)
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
	Fn4471(m, 1, 8538405, 0)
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
	*(*int32)(unsafe.Add(b, uint32(d)+160)) = 12934592
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 48
	*(*int32)(unsafe.Add(b, _consts[74])) = d
	m.StepsLeft = a - 1
	Fn4471(m, 1, 8711043, 0)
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
func Fn4715(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4714(m, c, g)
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
func Fn4794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn4788(m, l2)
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
func Fn4821(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn4850(m *base.Module, l0 int32) int32 {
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
	l = Fn4840(m, b)
	c = m.M
	a = m.StepsLeft
	if l != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	n = Fn4839(m, b)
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
func Fn4859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, e, f, g, j, b int32
	h = *(*int32)(unsafe.Add(c, _consts[75]))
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
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[7]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[7]))))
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
	t = *(*int32)(unsafe.Add(b, uint32((l0-1)&65535<<2)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	m.StepsLeft = a - 1
	Fn4471(m, 64, 8649969, c)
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
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4820(m, e, j)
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
	o = Fn4837(m, l0, 51, c+8, g)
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
	l = Fn4837(m, l0, 52, e, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn4987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn4984(m, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[77]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4931(m, h, 8898985, c)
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
func Fn4988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn4934(m, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[77]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4931(m, h, 8898985, c)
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
func Fn4991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	b = Fn17684(m, l0, l1)
	a = m.StepsLeft
	if b != 0 {
		c = 0
	} else {
		c = l1
	}
	if c == 0 {
		m.StepsLeft = a
		return b
	}
	m.StepsLeft = a - 1
	Fn4944(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4993(m *base.Module, l0 int32) int32 {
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
	h = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	d = h + 1
	if d == g {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn4984(m, d)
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
	j = *(*int32)(unsafe.Add(b, _consts[77]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	Fn4931(m, k, 8910026, c)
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
func Fn4994(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4984(m, e)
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
	h = *(*int32)(unsafe.Add(b, _consts[77]))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4931(m, i, 8910026, c)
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
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5076(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, d, i, j, e, f int32
	g = *(*int32)(unsafe.Add(c, _consts[78]))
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
	d = Fn5062(m, b)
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
	Fn5066(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5169(m *base.Module, l0 int32) int32 {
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
	e = *(*int32)(unsafe.Add(c, _consts[78]))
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
	g = Fn5157(m, b, l0)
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
	Fn5158(m, b)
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
func Fn5172(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(c, _consts[79]))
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
func Fn5183(m *base.Module, l0 int32, l1 int32) int32 {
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
	aL = Fn17663(m, ah, l1)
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
	aT = Fn17663(m, aF, l1)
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
	a2 = Fn5031(m, l1, 8431190)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		j = i
		goto a
	}
	j = 12935008
	goto a
x:
	m.StepsLeft = b - 1
	a0 = Fn5031(m, l1, 8543946)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	a1 = Fn5031(m, l1, 8477778)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		j = i
		goto a
	}
	n = 12934928
	goto e
y:
	m.StepsLeft = b - 1
	aZ = Fn5031(m, l1, 8447472)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		j = i
		goto a
	}
	n = 12934768
	goto e
z:
	m.StepsLeft = b - 1
	aY = Fn5031(m, l1, 8443540)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		j = i
		goto a
	}
	n = 12934688
	goto e
F:
	n = 12934848
	goto e
}
func Fn5198(m *base.Module, l0 int32, l1 int32) int32 {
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
	aN = Fn17663(m, ah, l1)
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
	aU = Fn17663(m, aH, l1)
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
func Fn5208(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn5379(m, l0+108, d, n)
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
func Fn5237(m *base.Module, l0 int32, l1 int32) {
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
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn17500(m, p, c+8, 1, c+4)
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
	*(*int32)(unsafe.Add(b, _consts[41])) = j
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
	s = *(*int32)(unsafe.Add(b, _consts[41]))
	k = s - 2
	if uint32(k) <= 73 {
		goto i
	}
	l = 1500
j:
	m.StepsLeft = a
	return 0 - l
i:
	t = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[80])))
	l = t
	goto j
}
func Fn5271(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[81]))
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
	Fn5132(m, c)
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
	Fn5251(m, d)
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
	Fn5132(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto k
}
func Fn5322(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5340(m *base.Module, l0 int32) {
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
	Fn5440(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5338(m, g, h)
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
	p = *(*int32)(unsafe.Add(b, _consts[81]))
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
	j = *(*int32)(unsafe.Add(b, _consts[81]))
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
	l = *(*int32)(unsafe.Add(b, _consts[81]))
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
	Fn5081(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5341(m *base.Module, l0 int32, l1 int32) {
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
	Fn5440(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5338(m, g, h)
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
	p = *(*int32)(unsafe.Add(b, _consts[81]))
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
	j = *(*int32)(unsafe.Add(b, _consts[81]))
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
	l = *(*int32)(unsafe.Add(b, _consts[81]))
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
	Fn5081(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5349(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[81]))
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
	f = *(*int32)(unsafe.Add(b, _consts[81]))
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
	h = *(*int32)(unsafe.Add(b, _consts[81]))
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
	j = *(*int32)(unsafe.Add(b, _consts[81]))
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
func Fn5390(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5530(m *base.Module, l0 int32) int32 {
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
func Fn5541(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, e, h, i, j int32
	var d int64
	f = *(*int32)(unsafe.Add(a, _consts[78]))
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
	e = Fn5536(m, l0)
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
	i = *(*int32)(unsafe.Add(a, _consts[81]))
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
func Fn5566(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5764(m *base.Module, l0 int32, l1 int32) {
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
func Fn5777(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5793(m *base.Module, l0 int32) int32 {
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
func Fn5833(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn5996(m, l1)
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
	j = Fn5995(m, l1)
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
func Fn5863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e, j, k, l, n, o, p, q, r int32
	m.StepsLeft = a - 1
	d = Fn5447(m, l1)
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
	e = Fn5512(m, i, c, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[81]))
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
	g = Fn5028(m, 8986334)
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
	Fn5490(m, o, p, q, 16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn5899(m, c, l1, c, l3, l4, l5, l6, c, l8)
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
func Fn5953(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, j, k, l, n, e, f, g, o int32
	d = 0
	h = *(*int32)(unsafe.Add(b, _consts[78]))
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
	Fn5490(m, g, e, f, 16, 0)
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
func Fn6028(m *base.Module, l0 int32) {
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
func Fn6062(m *base.Module, l0 int32) int32 {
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
func Fn6064(m *base.Module, l0 int32) {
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
func Fn6191(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4960(m)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10691632
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	m.StepsLeft = b
	return
}
func Fn6198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn5017(m, l0, e, 0)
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
func Fn6227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, i, f, j, g, e int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 < b) != 0 {
		e = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if c <= l1 {
			e = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			d = h + l1<<2
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if c-1 != l1 {
				f = (c + (l1 ^ -1)) << 2
				if f != 0 {
					base.MemoryCopy(m, d, d+4, f)
				} else {
				}
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				g = j - 1
			} else {
				g = l1
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = g
			e = i
		}
	}
	return e
}
func Fn6234(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, k, i, l, n, d, j, o, p, q int32
	e = 0
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 0 < f {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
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
	goto c
d:
	g = f
	c = e
	h = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(k+c)))
	if i != 0 {
		goto g
	}
	d = g
h:
	j = h + 1
	if j < d {
		g = d
		c = c + 4
		h = j
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l0)))
		d = n
		goto h
	}
a:
	m.StepsLeft = a
	return
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, o, h, p, i, d, e, f, q, r, s, g int32
	m.StepsLeft = a - 1
	c = Fn11516(m, l1, 3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if base.B2i32(l == 1) == 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	i = 24
f:
	d = *(*int32)(unsafe.Add(b, uint32(c+i)))
	e = l2 - 1
	f = 0
	if base.B2i32(d == f)|base.B2i32(e < f) != 0 {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q <= e {
		g = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+e<<2)))
	g = s
b:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8514459)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786703, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	i = 20
	goto f
}
func Fn6283(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, o, h, i, d, j, k, l, f, n, e int32
	g = 0
	m.StepsLeft = a - 1
	c = Fn11690(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c == 0 {
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+580))
	i = *(*int32)(unsafe.Add(b, uint32(c)+576))
	if h == i {
		e = g
		goto a
	}
	d = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = c - -64 + d<<2
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k == 0 {
		goto d
	}
	n = 1
	*(*int32)(unsafe.Add(b, uint32(j))) = k - n
	e = n
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
d:
	l = 0
	if d <= l {
		goto e
	}
	f = d - 1
f:
	if h != f {
		d = f
		goto c
	}
	e = l
	goto a
e:
	f = 15
	goto f
}
func Fn6318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, a, j, k, d, l, e, f, g, h int32
	i = m.G0
	a = i - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = l1
	m.StepsLeft = b - 1
	j = Fn6314(m, a+28, 0, a+24, a+20, a+16, l2, l3)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return 0
	}
	d = *(*int32)(unsafe.Add(c, uint32(a)+20))
	l = *(*int32)(unsafe.Add(c, uint32(a)+16))
	m.G0 = a + 32
	e = -1
	if d < 0 {
		f = e
	} else {
		f = d
	}
	if l != 0 {
		g = e
	} else {
		g = f
	}
	if j != 0 {
		h = g
	} else {
		h = -1
	}
	m.StepsLeft = b
	return h
}
func Fn6360(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, c, h, i, j, k, l, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = e<<13 ^ e
	d = int32(uint32(f)>>17) ^ f
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d<<5 ^ d
	if d&1 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = n + 1
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn6208(m, g, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, i)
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
	if l == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, k, e, t, l, c, f, g, u, v, w, h, x, y, z int32
	var A, B, C, D, d, i, E, j, F, n, o, G, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = r - s
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	l = t
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l <= c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[82]))
	g = 0
	if base.B2i32(f == g)|base.B2i32(c < g) != 0 {
		h = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u <= c {
		h = 0
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+c<<2)))
	h = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, x, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	m.StepsLeft = b
	return A
c:
	q = k
g:
	m.StepsLeft = b
	return q
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = C
	i = D
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	j = Fn6252(m, E)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	m.StepsLeft = b - 1
	n = Fn6252(m, F)
	a = m.M
	b = m.StepsLeft
	if j != n {
		p = n
		goto i
	}
	o = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if G != 0 {
		d = d + o
		i = i + o
		goto h
	}
	p = j
i:
	q = j - p
	goto g
d:
	l = -1
	goto e
f:
	m.StepsLeft = b
	return 0
}
func Fn6391(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if e&16 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6378(m, c, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d&16 == 0 {
		goto e
	}
d:
	if d&128 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11710(m, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, l, n, o, p, q, d, e int32
	if l0 == l2 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6430(m, 0, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a
	return e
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
	Fn11703(m, 8986334, 0, 8705773)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 3, 524550, c, c)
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn6431(m, l0, l0, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
g:
	e = d
	goto d
e:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a - 1
	n = Fn6434(m, l0, l0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto g
}
func Fn6449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, g, c, d, C, h, D, E, F, G, H, i, r, s, t int32
	var j, I, u, v, J, k, K, l, n, w, L, N, O, x, af, ag int32
	var ah, P, ai int32
	var Q, o, R, aj, S, ak, p, T, al, U, am, V, y, W, f, X int64
	var an, Y, z, Z, ao, aa, ap, q, ab, aq, ac, ar, ad, ae, A int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 0
	if e <= 0 {
		goto d
	}
	if 4 <= uint32(e) {
		goto e
	}
	r = g
	s = g
	t = e
	W = Q
f:
	f = base.I64_extend_i32_u(l1)
	j = 0
	X = W
	I = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int64(*(*uint32)(unsafe.Add(a, uint32(s+j))))
	Y = an*f + X
	*(*uint32)(unsafe.Add(a, uint32(r+j))) = uint32(Y)
	u = j + 4
	z = int64(uint64(Y) >> 32)
	v = I - 1
	if v != 0 {
		j = u
		X = z
		I = v
		goto g
	}
	if uint32(t) < 4 {
		A = z
		goto b
	}
	J = 0
	k = J
	K = J
	Z = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + (r + u)
	n = k + (s + u)
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	aa = ao*f + Z
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aa)
	w = 4
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(n+w))))
	q = 32
	ab = ap*f + int64(uint64(aa)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+w))) = uint32(ab)
	L = 8
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(n+L))))
	ac = aq*f + int64(uint64(ab)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+L))) = uint32(ac)
	N = 12
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(n+N))))
	ad = ar*f + int64(uint64(ac)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+N))) = uint32(ad)
	ae = int64(uint64(ad) >> (uint(q) % 64))
	O = K + w
	if v != O {
		k = k + 16
		K = O
		Z = ae
		goto h
	}
	A = ae
b:
	x = base.I32_wrap_i64(A)
i:
	if x == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ag = Fn6472(m, l0, af+1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto j
	}
	if ag == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai+P<<2))) = x
a:
	m.StepsLeft = b
	return 1
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	m.StepsLeft = b
	return 1
d:
	x = 0
	goto i
e:
	o = base.I64_extend_i32_u(l1)
	c = g
	d = g
	C = e
	R = Q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	S = aj*o + R
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(S)
	h = 4
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(d+h))))
	p = 32
	T = ak*o + int64(uint64(S)>>(uint(p)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+h))) = uint32(T)
	D = 8
	al = int64(*(*uint32)(unsafe.Add(a, uint32(d+D))))
	U = al*o + int64(uint64(T)>>(uint(p)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+D))) = uint32(U)
	E = 12
	am = int64(*(*uint32)(unsafe.Add(a, uint32(d+E))))
	V = am*o + int64(uint64(U)>>(uint(p)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+E))) = uint32(V)
	y = int64(uint64(V) >> (uint(p) % 64))
	F = 16
	G = c + F
	H = d + F
	i = C - h
	if uint32(h) <= uint32(i) {
		c = G
		d = H
		C = i
		R = y
		goto l
	}
	if i == 0 {
		A = y
		goto b
	}
	r = G
	s = H
	t = i
	W = y
	goto f
j:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return 0
}
func Fn6454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, A, B, d, C, D, E, F, G, H, I, e, q, J int32
	var r, h, K, f, i, g, j, s, k, t, L, N, l, n, u, o int32
	var O, P, p, Q, R, v, w, x int32
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if y+z <= A<<1 {
		goto f
	}
	x = c
g:
	m.StepsLeft = b
	return x
f:
	m.StepsLeft = b - 1
	Fn6402(m, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	if l1 == l2 {
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn6423(m, d, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = c
		goto b
	}
i:
	m.StepsLeft = b - 1
	H = Fn6455(m, l0, d, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
b:
	if l4 != 0 {
		goto j
	}
c:
	x = e
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	D = Fn6415(m, d, l1, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	e = c
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if q != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = r
	h = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	f = *(*int32)(unsafe.Add(a, uint32(K+r<<2)))
	if uint32(h) <= uint32(f) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	g = h - f
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = i - g
	j = 1
	s = (i - j) & 15
	if g&j == 0 {
		l = g
		n = s
		goto e
	}
	k = 1
	t = g - k
	if i&15 != k {
		l = t
		n = s - k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = N
	l = t
	n = 15
e:
	if h == f+j {
		goto d
	}
	u = l
	o = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto m
	}
	p = o - 1
n:
	if p != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = R
	v = 15
p:
	w = u - 2
	if w != 0 {
		u = w
		o = v
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = f
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = q - 1
	goto c
m:
	O = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = P
	p = 15
	goto n
o:
	v = p - 1
	goto p
}
func Fn6462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, k, g, l, n, o, p, q, c int32
	d = 0
	if l0 != l1 {
		goto c
	}
d:
	c = l0
a:
	m.StepsLeft = a
	return c
c:
	e = 4
	m.StepsLeft = a - 1
	h = Fn6471(m, l0+e, l1+e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	f = 24
	m.StepsLeft = a - 1
	j = Fn6471(m, l0+f, l1+f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		c = d
		goto a
	}
	g = 44
	m.StepsLeft = a - 1
	l = Fn6471(m, l0+g, l1+g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	p = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = p
	q = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = q
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn6464(m *base.Module, l0 int32) int32 {
	var h, i, a, j, b, c, k, d, e, l, f, g, n, o int32
	h = 0
	i = 16
	a = int32(uint32(l0) >> (uint(i) % 32))
	if a != 0 {
		j = i
	} else {
		j = h
	}
	if a != 0 {
		b = a
	} else {
		b = l0
	}
	c = int32(uint32(b) >> 8)
	if c != 0 {
		k = 8
	} else {
		k = 0
	}
	if c != 0 {
		d = c
	} else {
		d = b
	}
	e = int32(uint32(d) >> 4)
	if e != 0 {
		l = 4
	} else {
		l = 0
	}
	if e != 0 {
		f = e
	} else {
		f = d
	}
	g = int32(uint32(f) >> 2)
	if g != 0 {
		n = 2
	} else {
		n = 0
	}
	if g != 0 {
		o = g
	} else {
		o = f
	}
	return base.B2i32(l0 != h) | j | k | l | n + base.B2i32(1 < uint32(o))
}
func Fn6468(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c&2 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&8 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h&1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6396(m, d, e<<2, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn6487(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var c, i, d, e, j, g, f, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < c {
		goto a
	}
	h = c
b:
	if h == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = c
	e = i + c<<2 - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j != 0 {
		f = d
		goto f
	}
	g = 1
	if g < d {
		d = d - g
		e = e - 4
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	h = f
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	goto d
}
func Fn6524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d, n int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c = l1 + base.B2i32(e == 45)
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f != 48 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if g|32 != 120 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6522(m, l0, c+2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if l != 45 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a - 1
	j = Fn6523(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn6600(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, i, c, e, j, k, l, n, g, b int32
	var h int64
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == f {
		b = f
		goto a
	}
	e = -1
	j = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if j&-257 != 10 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(d, uint32(l0)))
	if 4 < k {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6592(m, c+8, l0, 10)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = e
		goto a
	}
	h = *(*int64)(unsafe.Add(d, uint32(c)+8))
	if uint64(h-2147483648) < 18446744069414584320 {
		goto c
	}
	g = base.I32_wrap_i64(h)
d:
	b = g
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
c:
	g = -1
	goto d
}
func Fn6623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, e, k, l, d, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch i - 1 {
	case 0, 4:
		d = l0
		goto a
	default:
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		d = l0
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn6612(m, c+12, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = l
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	if l2 != 0 {
		goto c
	}
	f = 0
d:
	if l1 == 1 {
		goto e
	}
	g = l2
f:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	f = 255
	goto d
e:
	g = f
	goto f
}
func Fn6624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, t, l, n, d, u, o, v, w, x, p, q, y, z int32
	var e, f, g, A, r, B, C, s, D, E, h, c int32
	i = 0
	j = -1
	if base.B2i32(l0 == i)|base.B2i32(l1 == i) != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != t {
		c = j
		goto a
	}
	switch k - 1 {
	case 0:
		goto d
	default:
	case 4:
		c = 0
		goto a
	case 5:
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	r = g - A
	if r != 0 {
		h = r
		goto b
	}
	if g != 0 {
		goto f
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = D - E
b:
	c = h
a:
	m.StepsLeft = b
	return c
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b
	return y - z
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = d - u
	if o != 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	x = Fn17657(m, v, w, d)
	a = m.M
	b = m.StepsLeft
	p = x
i:
	q = p
j:
	m.StepsLeft = b
	return q
g:
	p = o
	goto i
h:
	q = 0
	goto j
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	s = Fn17657(m, B, C, g)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		h = s
		goto b
	}
	goto c
	goto c
}
func Fn6655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, d, f, g int32
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = 4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 0
	m.StepsLeft = c - 1
	f = Fn6625(m, 12971788, a+20, a+28)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return base.B2i32(f != 0)
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, f, i, j, g, k, d int32
	c = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	if base.B2i32(l1 == c)|base.B2i32(l2 == c) != 0 {
		d = c
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = i & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b - 1
	g = Fn11707(m, 20, 8986334, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	if g == 0 {
		d = c
		goto a
	}
	d = 1
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
}
func Fn6669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, k, l, f, g, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 1
	if l2 == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6658(m, l0, l2, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = k + l2
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l + l2
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = 0
	if base.B2i32(f == g)|base.B2i32(l2 == g) != 0 {
		d = e
		goto a
	}
	base.MemoryCopy(m, f, l1, l2)
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	d = 0
	goto a
}
func Fn6767(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j, k int32
	_, _ = h, j
	f = m.G0
	c = f - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	j = Fn6312(m, l1, 8968360, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	h = Fn6312(m, l1, 8954218, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn6781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, f, k, c, l, g, n, h, o, i int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		c = 786690
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if e == 0 {
		c = 108
		goto b
	}
	m.StepsLeft = a - 1
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		i = f
		goto c
	}
	c = 106
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, g, 8757850)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 37, c, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = g
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
}
func Fn6886(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, b, f, g, h, d, i, j, k, a int32
	e = 0
	b = base.I32_div_s(l1, int32(32))
	if l1 < -31 {
		a = e
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		if f <= b {
			a = e
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)))
			h = *(*int32)(unsafe.Add(c, uint32(g+b<<2)))
			d = l1 - b<<5
			if d == 0 {
				a = h
			} else {
				i = int32(uint32(h) >> (uint(d) % 32))
				j = b + 1
				if f <= j {
					a = i
				} else {
					k = *(*int32)(unsafe.Add(c, uint32(g+j<<2)))
					a = int32(int64(k<<(uint(32-d)%32)) | int64(i))
				}
			}
		}
	}
	return a
}
func Fn6953(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, b, f, g, e, h, i int32
	d = 0
	if l0 <= d {
		goto a
	}
	b = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[83])))
	if f == l0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[84])))
	if g == l0 {
		goto d
	}
	e = b + 16
	if e != 656 {
		b = e
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[85])))
	m.StepsLeft = a
	return i
c:
	h = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[86])))
	m.StepsLeft = a
	return h
}
func Fn7002(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, d, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	e = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = e
	m.StepsLeft = a - 1
	g = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = g
	m.StepsLeft = a - 1
	c = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if j == 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn6468(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn6468(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn6468(m, o)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = 0
	m.StepsLeft = a
	return 1
}
func Fn7009(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, k, d, e, l, n, o, p, q, r, f int32
	m.StepsLeft = a - 1
	g = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	m.StepsLeft = a - 1
	i = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = i
	m.StepsLeft = a - 1
	c = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == 0 {
		goto b
	}
	if c != 0 {
		f = 1
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn6468(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6468(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6468(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn7026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, e, j, f, k, l, n, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	if l1 != 0 {
		goto b
	}
	d = 0
c:
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn7027(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	d = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, e, 8434055)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		g = e
		goto e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, k, l, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn7027(m, l0, 8583844, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, d, 8618317)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, ac, A, ad, ae, d, e, f, af, B, ag, g, c, C, D, E int32
	var h, F, G, i, j, H, I, k, l, J, n, o, K, p, q, L int32
	var N, O, P, Q, R, S, T, ah, r, U, V, s, W, t, u, X int32
	var v, w, Y, x, y, Z, aa, z, ai, aj, ak, al, am int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.B2i32(ae != 0) == 0 {
		goto b
	}
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = e - 1
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if af&4 != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(ah+f<<2)))
	U = 0
	V = 16
	s = int32(uint32(r) >> (uint(V) % 32))
	if s != 0 {
		goto g
	}
	W = U
h:
	if s != 0 {
		goto i
	}
	t = r
j:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto k
	}
	X = 0
l:
	if u != 0 {
		goto m
	}
	v = t
n:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto o
	}
	Y = 0
p:
	if w != 0 {
		goto q
	}
	x = v
r:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto s
	}
	Z = 0
t:
	if y != 0 {
		goto u
	}
	aa = x
v:
	z = f<<5 | base.B2i32(r != U) | W | X | Y | Z + base.B2i32(1 < uint32(aa))
c:
	ai = base.I32_div_s(z+7, int32(8))
	m.StepsLeft = a - 1
	aj = Fn7030(m, l0, 8415061, l1, ai, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return aj
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8745994)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, A, A)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	al = Fn7030(m, l0, 8415061, l1, l2, 2)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a
	return al
e:
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 < B {
		goto w
	}
	S = d
x:
	if e != 0 {
		goto y
	}
	T = 0
z:
	z = T
	goto c
w:
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = ag
	c = f
	C = d
	D = B
	E = d
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto B
	}
	h = -1
C:
	F = 0
	G = 16
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	j = int32(uint32(i) >> (uint(G) % 32))
	if j != 0 {
		goto D
	}
	H = F
E:
	I = 0
	if j != 0 {
		goto F
	}
	k = i
G:
	l = int32(uint32(k) >> 8)
	if l != 0 {
		goto H
	}
	J = I
I:
	if l != 0 {
		goto J
	}
	n = k
K:
	o = int32(uint32(n) >> 4)
	if o != 0 {
		goto L
	}
	K = 0
M:
	if o != 0 {
		goto N
	}
	p = n
O:
	q = int32(uint32(p) >> 2)
	if q != 0 {
		goto P
	}
	L = 0
Q:
	if q != 0 {
		goto R
	}
	N = p
S:
	if c != 0 {
		goto T
	}
	O = H | base.B2i32(i != I) | J | K | L + base.B2i32(1 < uint32(N))
U:
	P = (h^-1)&32 + C + O
	Q = 1
	R = D - Q
	if R != 0 {
		g = g + 4
		c = c - Q
		C = P
		D = R
		E = h
		goto A
	}
	S = P
	goto x
B:
	h = E
	goto C
D:
	H = G
	goto E
F:
	k = j
	goto G
H:
	J = 8
	goto I
J:
	n = l
	goto K
L:
	K = 4
	goto M
N:
	p = o
	goto O
P:
	L = 2
	goto Q
R:
	N = q
	goto S
T:
	O = F
	goto U
y:
	T = S
	goto z
f:
	z = 0
	goto c
g:
	W = V
	goto h
i:
	t = s
	goto j
k:
	X = 8
	goto l
m:
	v = u
	goto n
o:
	Y = 4
	goto p
q:
	x = w
	goto r
s:
	Z = 2
	goto t
u:
	aa = y
	goto v
}
func Fn7068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, j, k, d, l, n, o, p, q, r, s int32
	var t, u int32
	_ = p
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if l2 != 0 {
		goto d
	}
	d = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	m.StepsLeft = b - 1
	p = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, c, l0, l, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d = k
	goto e
}
func Fn7079(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e, h, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 0
	if base.B2i32(g == d)|base.B2i32(c == d) != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+29)))
	if h&2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn6615(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11710(m, j, 8986334, 0)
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
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn7083(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, f, i, j, k, l int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn11706(m, 8, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = f + e
	if f <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	j = Fn6285(m, i)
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
	m.StepsLeft = a
	return 0
}
func Fn7095(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if c&1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 3 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11710(m, g, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11710(m, i, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11710(m, k, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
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
func Fn7101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, h, a, i, g, j, k, e int32
	var f int64
	d = 0
	h = m.G0
	a = h - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+36)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 5
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if g == d {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	j = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l2, a+12)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 < j {
		e = d
		goto a
	}
	e = -1
a:
	m.G0 = a + 48
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
}
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	a := m.M
	var c, k, E, b, t, f, g, l, d, i, u, n, F, j, G, H int32
	var I, v, J, K, w, L, o, x, y, N, p, q, O, z, P, r int32
	var Q, A, B, C, R, h, S, T, s, D int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	k = 0
	if l0 == k {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if E&2 == 0 {
		goto a
	}
	b = 10737744
d:
	if c <= 0 {
		goto e
	}
	f = 4
	g = k
	l = k
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d = f + l1
	i = l0 + 8 + g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = u << 16
	if uint32(c+l) <= 2 {
		goto g
	}
	w = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i+w))))
	o = 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+o))))
	y = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(o)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d-y))) = uint8(N)
	p = f + l1
	q = 63
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+x&q))))
	*(*uint8)(unsafe.Add(a, uint32(p-w))) = uint8(O)
	z = L << 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(x|z)>>6)&q))))
	*(*uint8)(unsafe.Add(a, uint32(p-o))) = uint8(P)
	r = 3
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(n|z)>>12)&q))))
	*(*uint8)(unsafe.Add(a, uint32(p-r))) = uint8(Q)
	A = f + y
	B = g + r
	if c != B {
		f = A
		g = B
		l = l - r
		goto f
	}
	C = A - 4
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(C+l1))) = uint8(R)
	h = C
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if S&1 == 0 {
		goto h
	}
	s = h
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+s))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	m.StepsLeft = e
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = e
	return
a:
	b = 10737824
	goto d
e:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(t)
	h = t
	goto b
g:
	if g == c-2 {
		goto j
	}
	j = n
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(j)>>18)))))
	*(*uint8)(unsafe.Add(a, uint32(d-4))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(j)>>12)&63))))
	*(*uint8)(unsafe.Add(a, uint32(d-3))) = uint8(H)
	if c-1 != g {
		goto l
	}
	v = 61
m:
	*(*uint8)(unsafe.Add(a, uint32(d-2))) = uint8(v)
	J = 61
	*(*uint8)(unsafe.Add(a, uint32(d-1))) = uint8(J)
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	h = f
	goto b
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	j = F<<8 | n
	goto k
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(j)>>6)&63))))
	v = I
	goto m
h:
	T = 10
	*(*uint8)(unsafe.Add(a, uint32(l1+h))) = uint8(T)
	s = h + 1
	goto i
}
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h int32
	if l1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 == c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6468(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
b:
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l2 == d {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6468(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l2
c:
	if l3 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l3 == e {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6468(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l3
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, j, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto a
	}
b:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) == d {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	g = f
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
e:
	h = 1
f:
	m.StepsLeft = a
	return h
a:
	if l1 == c {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
g:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	e = Fn6268(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	if e != 0 {
		g = l2
		goto d
	}
	h = 0
	goto f
}
func Fn7206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, d, h, i, j, k, f, l, n, o, g, p int32
	_ = i
	switch l1 - 1126 {
	case 0:
		e = 12977920
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto h
	case 86:
		goto i
	case 87:
		goto j
	case 88:
		goto k
	case 89:
		goto l
	case 90:
		goto m
	case 91:
		goto n
	default:
	}
	switch l1 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
h:
	a = 0
a:
	if a != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	c = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8411131)
	c = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11704(m, 5, 114, g, g)
	c = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	a = e
	goto a
q:
	e = 12978284
	goto c
p:
	a = 12978256
	goto a
o:
	a = 12978228
	goto a
n:
	a = 12978200
	goto a
m:
	a = 12978172
	goto a
l:
	a = 12978144
	goto a
k:
	a = 12978116
	goto a
j:
	a = 12978088
	goto a
i:
	a = 12978060
	goto a
g:
	a = 12978032
	goto a
f:
	a = 12978004
	goto a
e:
	a = 12977976
	goto a
d:
	a = 12977948
	goto a
r:
	m.StepsLeft = b - 1
	d = Fn7245(m, l0)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	i = Fn7170(m, d+8, a)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if a == 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(c, uint32(a)+4))
	f = k
u:
	*(*int32)(unsafe.Add(c, uint32(d)+36)) = f
	l = *(*int32)(unsafe.Add(c, uint32(d)+112))
	*(*int32)(unsafe.Add(c, uint32(d)+112)) = l + 1
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 0
t:
	f = 0
	goto u
}
func Fn7236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, af, c, ag, d, g, h, i, ah, D, ai, j, e, E, F, G int32
	var k, H, I, l, n, J, K, o, p, L, q, r, N, s, t, O int32
	var P, Q, R, S, T, U, V, aj, u, W, X, v, Y, w, x, Z int32
	var y, z, aa, A, B, ab, ac, C, ad, f int32
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+104))
	af = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	m.StepsLeft = a - 1
	c = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		m.StepsLeft = a
		return 0
	}
	if c <= 0 {
		m.StepsLeft = a
		return c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = h - 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if ah&4 != 0 {
		D = *(*int32)(unsafe.Add(b, uint32(d)+8))
		if 0 < D {
			ai = *(*int32)(unsafe.Add(b, uint32(d)))
			j = ai
			e = i
			E = g
			F = D
			G = g
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if e != 0 {
					k = G
				} else {
					k = -1
				}
				H = 0
				I = 16
				l = *(*int32)(unsafe.Add(b, uint32(j)))
				n = int32(uint32(l) >> (uint(I) % 32))
				if n != 0 {
					J = I
				} else {
					J = H
				}
				K = 0
				if n != 0 {
					o = n
				} else {
					o = l
				}
				p = int32(uint32(o) >> 8)
				if p != 0 {
					L = 8
				} else {
					L = K
				}
				if p != 0 {
					q = p
				} else {
					q = o
				}
				r = int32(uint32(q) >> 4)
				if r != 0 {
					N = 4
				} else {
					N = 0
				}
				if r != 0 {
					s = r
				} else {
					s = q
				}
				t = int32(uint32(s) >> 2)
				if t != 0 {
					O = 2
				} else {
					O = 0
				}
				if t != 0 {
					P = t
				} else {
					P = s
				}
				if e != 0 {
					Q = H
				} else {
					Q = J | base.B2i32(l != K) | L | N | O + base.B2i32(1 < uint32(P))
				}
				R = (k^-1)&32 + E + Q
				S = 1
				T = F - S
				if T != 0 {
					j = j + 4
					e = e - S
					E = R
					F = T
					G = k
					continue
				}
				break
				break
			}
			U = R
		} else {
			U = g
		}
		if h != 0 {
			V = U
		} else {
			V = 0
		}
		C = V
	} else {
		if h == 0 {
			C = 0
		} else {
			aj = *(*int32)(unsafe.Add(b, uint32(d)))
			u = *(*int32)(unsafe.Add(b, uint32(aj+i<<2)))
			W = 0
			X = 16
			v = int32(uint32(u) >> (uint(X) % 32))
			if v != 0 {
				Y = X
			} else {
				Y = W
			}
			if v != 0 {
				w = v
			} else {
				w = u
			}
			x = int32(uint32(w) >> 8)
			if x != 0 {
				Z = 8
			} else {
				Z = 0
			}
			if x != 0 {
				y = x
			} else {
				y = w
			}
			z = int32(uint32(y) >> 4)
			if z != 0 {
				aa = 4
			} else {
				aa = 0
			}
			if z != 0 {
				A = z
			} else {
				A = y
			}
			B = int32(uint32(A) >> 2)
			if B != 0 {
				ab = 2
			} else {
				ab = 0
			}
			if B != 0 {
				ac = B
			} else {
				ac = A
			}
			C = i<<5 | base.B2i32(u != W) | Y | Z | aa | ab + base.B2i32(1 < uint32(ac))
		}
	}
	ad = base.I32_div_s(C+7, int32(8))
	f = ad - c
	if f <= 0 {
	} else {
		if c != 0 {
			base.MemoryCopy(m, l0+f, l0, c)
		} else {
		}
		if f == 0 {
		} else {
			base.MemoryFill(m, l0, int32(0), f)
		}
	}
	m.StepsLeft = a
	return ad
}
func Fn7280(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var aC, c, G, d, S, T, U, V, W, X, Y, Z, aa, H, I, e int32
	var f, j, ab, aD, ac, aE, k, aF, J, aG, ad, C, K, aH, l, ae int32
	var aI, L, aJ, aK, n, aL, aM, af, aN, o, ag, aO, ah, aP, aQ, p int32
	var aR, aS, aT, q, aU, aV, ai, aW, r, aX, aY, aZ, s, a0, aj, a1 int32
	var a2, D, a3, a4, a5, a6, b, ak, al, am, an, ao, ap, aq, ar, as int32
	var N, O, g, h, t, at, a7, au, a8, u, a9, P, ba, av, E, Q int32
	var bb, v, aw, bc, R, bd, be, w, bf, bg, ax, bh, x, ay, bi, az int32
	var bj, bk, y, bl, bm, bn, z, bo, bp, aA, bq, A, br, bs, bt, B int32
	var bu, aB, bv, bw, F, bx, by, bz, bA, bB, bC, bD int32
	aC = m.G0
	c = aC - 176
	m.G0 = c
	G = c + 96
	m.StepsLeft = i - 1
	Fn7286(m, G, l1+80)
	a = m.M
	i = m.StepsLeft
	d = c + 48
	m.StepsLeft = i - 1
	Fn7284(m, d, l1, G)
	a = m.M
	i = m.StepsLeft
	m.StepsLeft = i - 1
	Fn7284(m, c, l1+40, G)
	a = m.M
	i = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = 19
	e = 25
	f = 26
	j = ((S+(T+(U+(V+(W+(X+(Y+(Z+(aa+(H*I+16777216)>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+H)>>(uint(e)%32)*I + aa
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	ab = 16
	aD = int32(uint32(j) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(aD)
	ac = 8
	aE = int32(uint32(j) >> (uint(ac) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	k = Z + j>>(uint(f)%32)
	aF = int32(uint32(k) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aF)
	J = 6
	aG = int32(uint32(k) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aG)
	ad = 24
	C = 3
	K = 2
	aH = int32(uint32(j)>>(uint(ad)%32))&C | k<<(uint(K)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aH)
	l = Y + k>>(uint(e)%32)
	ae = 13
	aI = int32(uint32(l) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aI)
	L = 5
	aJ = int32(uint32(l) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(aJ)
	aK = l<<(uint(C)%32) | int32(uint32(k&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(aK)
	n = X + l>>(uint(f)%32)
	aL = int32(uint32(n) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(aL)
	aM = int32(uint32(n) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aM)
	af = 21
	aN = n<<(uint(L)%32) | int32(uint32(l&65011712)>>(uint(af)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aN)
	o = W + n>>(uint(e)%32)
	ag = 18
	aO = int32(uint32(o) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aO)
	ah = 10
	aP = int32(uint32(o) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aP)
	aQ = int32(uint32(o) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aQ)
	p = V + o>>(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
	aR = o<<(uint(J)%32) | int32(uint32(n&33030144)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aR)
	aS = int32(uint32(p) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aS)
	aT = int32(uint32(p) >> (uint(ac) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aT)
	q = U + p>>(uint(e)%32)
	aU = int32(uint32(q) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aU)
	aV = int32(uint32(q) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aV)
	ai = 1
	aW = int32(uint32(p)>>(uint(ad)%32))&ai | q<<(uint(ai)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aW)
	r = T + q>>(uint(f)%32)
	aX = int32(uint32(r) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aX)
	aY = int32(uint32(r) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aY)
	aZ = r<<(uint(C)%32) | int32(uint32(q&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aZ)
	s = S + r>>(uint(e)%32)
	a0 = int32(uint32(s) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(a0)
	aj = 4
	a1 = int32(uint32(s) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(a1)
	a2 = s<<(uint(aj)%32) | int32(uint32(r&31457280)>>(uint(af)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(a2)
	D = H + s>>(uint(f)%32)
	a3 = int32(uint32(D) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(a3)
	a4 = int32(uint32(D) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(a4)
	a5 = int32(uint32(D&33292288) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(a5)
	a6 = D<<(uint(J)%32) | int32(uint32(s&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(a6)
	b = c + 144
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = 19
	g = 25
	h = 26
	t = ((ak+(al+(am+(an+(ao+(ap+(aq+(ar+(as+(N*O+16777216)>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+N)>>(uint(g)%32)*O + as
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	at = 16
	a7 = int32(uint32(t) >> (uint(at) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a7)
	au = 8
	a8 = int32(uint32(t) >> (uint(au) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a8)
	u = ar + t>>(uint(h)%32)
	a9 = int32(uint32(u) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a9)
	P = 6
	ba = int32(uint32(u) >> (uint(P) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ba)
	av = 24
	E = 3
	Q = 2
	bb = int32(uint32(t)>>(uint(av)%32))&E | u<<(uint(Q)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bb)
	v = aq + u>>(uint(g)%32)
	aw = 13
	bc = int32(uint32(v) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bc)
	R = 5
	bd = int32(uint32(v) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bd)
	be = v<<(uint(E)%32) | int32(uint32(u&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(be)
	w = ap + v>>(uint(h)%32)
	bf = int32(uint32(w) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bf)
	bg = int32(uint32(w) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bg)
	ax = 21
	bh = w<<(uint(R)%32) | int32(uint32(v&65011712)>>(uint(ax)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bh)
	x = ao + w>>(uint(g)%32)
	ay = 18
	bi = int32(uint32(x) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bi)
	az = 10
	bj = int32(uint32(x) >> (uint(az) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bj)
	bk = int32(uint32(x) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bk)
	y = an + x>>(uint(h)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	bl = x<<(uint(P)%32) | int32(uint32(w&33030144)>>(uint(O)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bl)
	bm = int32(uint32(y) >> (uint(at) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bm)
	bn = int32(uint32(y) >> (uint(au) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bn)
	z = am + y>>(uint(g)%32)
	bo = int32(uint32(z) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bo)
	bp = int32(uint32(z) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bp)
	aA = 1
	bq = int32(uint32(y)>>(uint(av)%32))&aA | z<<(uint(aA)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bq)
	A = al + z>>(uint(h)%32)
	br = int32(uint32(A) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(br)
	bs = int32(uint32(A) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bs)
	bt = A<<(uint(E)%32) | int32(uint32(z&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bt)
	B = ak + A>>(uint(g)%32)
	bu = int32(uint32(B) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bu)
	aB = 4
	bv = int32(uint32(B) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bv)
	bw = B<<(uint(aB)%32) | int32(uint32(A&31457280)>>(uint(ax)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bw)
	F = N + B>>(uint(h)%32)
	bx = int32(uint32(F) >> (uint(az) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bx)
	by = int32(uint32(F) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(by)
	bz = int32(uint32(F&33292288) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bz)
	bA = F<<(uint(P)%32) | int32(uint32(B&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	bD = bB ^ bC<<7
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(bD)
	m.G0 = c + 176
	m.StepsLeft = i
	return
}
func Fn7334(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, j, f, g int32
	m.StepsLeft = a - 1
	c = Fn11707(m, 32, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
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
	d = 4096
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	e = Fn11707(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		f = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
		g = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, f, j, k, c, l, n, o, g, p, h, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d <= 0 {
		goto c
	}
	if l0 != 0 {
		h = d
		goto b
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
	Fn11703(m, 8986334, 0, 8537036)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 60, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a
	return base.B2i32(q == h)
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+40))
	f = i
f:
	m.StepsLeft = a - 1
	j = Fn8804(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8803(m, j, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	if c <= 0 {
		goto d
	}
	h = c
	goto b
e:
	f = 0
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn7409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, n, d, g, e, i, o, j, p, f, q, r, s, t int32
	var u, k int32
	_ = r
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if n != 0 {
		goto b
	}
	k = l2
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
b:
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(g < e) != 0 {
		f = e
		goto a
	}
	i = int32(uint32(g) >> 3)
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o <= i {
		f = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j == 0 {
		f = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j+i))))
	f = int32(uint32(p)>>(uint((g^-1)&7)%32)) & 1
a:
	if f != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(b, uint32(d+16)))
	if t != 0 {
		d = d + 12
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = u
	goto c
e:
	q = *(*int32)(unsafe.Add(b, uint32(d+4)))
	m.StepsLeft = a - 1
	r = Fn8445(m, q, 0, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
}
func Fn7433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, f, g, n, o, h, p, c, q, r, s, d int32
	if l0 == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = l
e:
	g = 0
	if base.B2i32(l1 < f)&base.B2i32(g <= l1) == g {
		goto f
	}
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 < c) != 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q <= l1 {
		d = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+l1<<2)))
	d = s
b:
	m.StepsLeft = a
	return d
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
	Fn11703(m, 8986334, 0, 8514219)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786690, e, e)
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
d:
	f = -1
	goto e
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8514219)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524550, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, n, j, e, c, f, o, p, q, g, h, r, k, s, l, t int32
	var u, v, d int32
	i = 0
	if l1 == i {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = n
e:
	if 0 < j {
		goto f
	}
	if l2 != 0 {
		d = l2
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = u
a:
	m.StepsLeft = a
	return d
d:
	j = -1
	goto e
f:
	e = l2
	c = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if base.B2i32(l1 == f)|base.B2i32(c < f) != 0 {
		g = f
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o <= c {
		g = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p+c<<2)))
	g = q
c:
	m.StepsLeft = a - 1
	h = Fn7447(m, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h != 0 {
		goto h
	}
	if l2 != 0 {
		d = 0
		goto a
	}
	m.StepsLeft = a - 1
	Fn6234(m, e, 3450)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
h:
	k = c + 1
	if l1 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = s
j:
	if k < l {
		e = h
		c = k
		goto g
	}
	d = h
	goto a
i:
	l = -1
	goto j
}
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, g, d, e, n, o, p, f, q, r, s, h, t, i int32
	var u, j int32
	_ = r
	k = m.G0
	c = k - 96
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = l2
	if l1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = l
d:
	if 0 < g {
		goto e
	}
	j = l2
f:
	m.G0 = c + 96
	m.StepsLeft = a
	return j
c:
	g = -1
	goto d
e:
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(d < e) != 0 {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n <= d {
		f = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(b, uint32(o+d<<2)))
	f = p
a:
	m.StepsLeft = a - 1
	Fn6514(m, c, 80, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8445(m, 0, c, c+92)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = d + 1
	if l1 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = t
i:
	if h < i {
		d = h
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+92))
	j = u
	goto f
b:
	m.StepsLeft = a
	return 0
h:
	i = -1
	goto i
}
func Fn7646(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, l, n, o, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn7549(m, 8576844)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn7546(m, l, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, e, 8443001)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8576844
	m.StepsLeft = a - 1
	Fn11704(m, 11, 121, 8502959, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e
	goto c
}
func Fn7736(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, g, h, l, n, o, p, q, r, s, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn7735(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto b
	}
	if l0 != 0 {
		goto c
	}
	e = 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if h != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 0, c+12, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	e = l0 + 8
	goto d
e:
	m.StepsLeft = a - 1
	l = m.T0[h].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn6630(m, 0, c+12, g, l)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn7763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, l, n, h, d, f, o, p, q, g, r, s, i, t, j int32
	var u, v, k, w int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn6829(m, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	k = 0
e:
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn6828(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	if c == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n
g:
	if 0 < h {
		goto h
	}
i:
	m.StepsLeft = a - 1
	u = Fn6827(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		goto b
	}
	k = e
	goto e
f:
	h = -1
	goto g
h:
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(d < f) != 0 {
		g = f
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o <= d {
		g = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p+d<<2)))
	g = q
c:
	m.StepsLeft = a - 1
	r = Fn6803(m, e, g, base.B2i32(d == 0))
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	i = d + 1
	if c == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	j = t
l:
	if i < j {
		d = i
		goto j
	}
	goto i
k:
	j = -1
	goto l
}
func Fn7775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, g, h, i, e, f, j, k, d int32
	m.StepsLeft = a - 1
	b = Fn6559(m, 12993512, l0, l1)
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
	*(*int32)(unsafe.Add(c, uint32(b)+216)) = l0
	h = *(*int32)(unsafe.Add(c, uint32(b)+220))
	m.StepsLeft = a - 1
	Fn11710(m, h, 8986334, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(c, uint32(b)+220)) = e
	if l1 == e {
		d = b
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn6265(m, l1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+220)) = f
	if f != 0 {
		d = b
		goto c
	}
	m.StepsLeft = a - 1
	Fn6609(m, b, 12993512)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, d, k, l, n, o, f, p, q, r int32
	m.StepsLeft = a - 1
	c = Fn8398(m, l5, 0, l7, l8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	k = Fn7562(m, c, d, l6, d, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	f = d
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8375(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8400(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410555)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 524294, e, e)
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
	n = Fn7784(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto d
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, i, b, e, j, f, k, l, n, g, o, h int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	h = d
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	e = Fn7794(m, l1, b+12)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if 0 <= e {
		goto d
	}
	g = d
e:
	m.StepsLeft = a - 1
	Fn6615(m, f)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		h = g
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(c, uint32(f)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = k
	m.StepsLeft = a - 1
	l = Fn6629(m, l2, b+8, e, l0, l3, l4)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn7796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, j, b, e, k, f, l, g, n, o, h, p, i int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	i = d
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	e = Fn7794(m, l1, b+12)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if 0 <= e {
		goto d
	}
	h = d
e:
	m.StepsLeft = a - 1
	Fn6615(m, f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(c, uint32(f)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l
	g = 0
	m.StepsLeft = a - 1
	n = Fn6629(m, l2, b+8, e, l0, g, g)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = n
	goto e
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, h, f, i, j, d, k, l, n, g int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		f = c
		goto b
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn6476(m, l1, l2, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l5)+20)))
	if k&1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6468(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn6466(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, h, f, i, j, c, k, l, n, g, o int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6223(m, 9)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn6476(m, l1, l2, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o | 4
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	if c == 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l5)+20)))
	if k&1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6468(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn6466(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, c, j, k, f, l, n, o, p, q, d int32
	_, _ = j, p
	e = 0
	m.StepsLeft = a - 1
	g = Fn6471(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = i | 4
	c = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	j = Fn7210(m, l4, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn7214(m, l1, l3, l2, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < f {
		goto b
	}
	if f < 0 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn6447(m, l1, 2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = c + 1
		goto e
	}
	d = e
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	p = Fn7210(m, l4, 2, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 1
	goto c
	goto b
}
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, e, f, l, g, n, o, d int32
	switch l0 - 2 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	}
a:
	d = 1
b:
	m.StepsLeft = a
	return d
d:
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	g = Fn6595(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if 1 < uint32(g) {
		d = e
		goto b
	}
	if g != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if o != 0 {
		d = e
		goto b
	}
	goto a
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6378(m, i, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn7904(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, e, c, k, f, l, n, g, d int32
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn6595(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 2 {
		d = 1
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6390(m, 2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		f = c
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	l = Fn6594(m, f, 2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = 0
		goto b
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = g
	d = g
	goto b
}
func Fn7912(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, i, f, j, k, d, g, h int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn11707(m, 4416, 8986334, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	h = e
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	f = Fn8500(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	if f != 0 {
		d = 1
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
		g = c + 320
		*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 1
		h = d
		goto c
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, l, e, i, n, o, c, p, j, q, r, s, t, k int32
	var u, v, w, f int32
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 <= d) != 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = 0
	if l0 == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = l
d:
	i = 0
	if base.B2i32(g == h)|base.B2i32(e == i) == i {
		goto e
	}
	c = d
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 0
	if base.B2i32(p == j)|base.B2i32(c <= j) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn8407(m, g, l1, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s & -16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return f
c:
	e = 0
	goto d
e:
	m.StepsLeft = b - 1
	n = Fn6296(m, e, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto f
	}
g:
	m.StepsLeft = b
	return 0
b:
	if e == 0 {
		f = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t & -16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v | w&15
	f = c
	goto a
}
func Fn7950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, g, d, e, h, f, i, j int32
	m.StepsLeft = a - 1
	b = Fn6559(m, 12995392, l0, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = l0
	if l1 == d {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn6265(m, l1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = e
	if e != 0 {
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11710(m, f, 8986334, f)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6609(m, b, 12995392)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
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
	return b
d:
	m.StepsLeft = a
	return b
}
func Fn7984(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var t, u, v, w, x int32
	_ = w
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn6530(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6371(m, c, 1, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn6531(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6371(m, j, 1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == d {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn6530(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6371(m, p, 32769, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	u = Fn6531(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn6371(m, u, 32769, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
}
func Fn8027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, f, c, i, d int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11710(m, g, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = 0
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		d = 1
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	c = Fn11706(m, l2, 8986334, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = c
	if c == 0 {
		d = f
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l2
	d = l2
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, l1, l2)
	goto d
}
func Fn8033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, i, j, k, l, f, n, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != c {
		goto c
	}
	m.StepsLeft = a - 1
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8391465)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786689, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8391465)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 101, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, d, k int32
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if f != 407 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if h == 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8485829)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786689, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto f
}
func Fn8068(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var l, n, f, g, o, h, i, a, p, d, j, q, k, e int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = c - 1
	Fn8082(m, l)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if l1 == f {
		e = 1
		goto b
	}
	g = -2
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(b, uint32(o)+16))
	i = 0
	switch h - 713 {
	case 0:
		goto e
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		d = i
		goto d
	case 2:
		goto f
	case 3:
		goto g
	case 8:
		goto h
	case 10:
		a = 12974160
		goto a
	case 13:
		goto i
	case 14:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 21:
		goto p
	default:
	}
	switch h - 409 {
	case 0:
		goto q
	default:
		d = i
	case 6:
		goto r
	}
d:
	if d == 0 {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	j = Fn8053(m, d)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = j
	if j == 0 {
		e = g
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = k + 1
	if base.B2i32(0 < k) == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 8814352
	e = 1
b:
	m.StepsLeft = c
	return e
c:
	m.StepsLeft = c
	return 0
a:
	p = *(*int32)(unsafe.Add(b, uint32(a)))
	d = p
	goto d
g:
	a = 12974272
	goto a
f:
	a = 12974264
	goto a
r:
	a = 12974256
	goto a
e:
	a = 12974248
	goto a
q:
	a = 12974240
	goto a
o:
	a = 12974232
	goto a
m:
	a = 12974224
	goto a
k:
	a = 12974216
	goto a
i:
	a = 12974208
	goto a
h:
	a = 12974200
	goto a
p:
	a = 12974192
	goto a
n:
	a = 12974184
	goto a
l:
	a = 12974176
	goto a
j:
	a = 12974168
	goto a
s:
	m.StepsLeft = c
	return 0
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, l, c, f, n, g, o, h, p, i, q, d int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	k = Fn8024(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = base.I32_div_s(k+7, int32(8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if uint32(l2) < uint32(c) {
		d = e
		goto b
	}
	if c < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn6479(m, f, l1, c, 0, 1)
	b = m.M
	a = m.StepsLeft
	g = n
e:
	if g != -1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, h, 8452477)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 100, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = h
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return c
d:
	g = -1
	goto e
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, k, f, l, n, g, o int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6223(m, 9)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	if c != 0 {
		e = c
		goto b
	}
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
	Fn11703(m, 8986334, 0, 8415002)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524291, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn6476(m, l1, l2, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = k + f
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, i, q, r, c, s, t, f, j, k, l, n, d, g, u int32
	var v, w, x, y, z, o, e, A, B, C, D, E, F int32
	switch l0 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 5:
		goto g
	}
h:
	m.StepsLeft = b
	return 1
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s & -61441
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t | 0
	f = 0
	if c == f {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == j {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = f
	g = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	m.StepsLeft = b - 1
	v = Fn6485(m, k, u)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	m.StepsLeft = b - 1
	x = Fn6485(m, l, w)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	m.StepsLeft = b - 1
	z = Fn6485(m, n, y)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto b
	}
	e = g*28 + 12977920
c:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	C = Fn5148(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	m.StepsLeft = b - 1
	D = Fn6545(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E + 1
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = F + 1
	goto h
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn7246(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return 2
e:
	m.StepsLeft = b - 1
	h = Fn7245(m, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h != 0 {
		goto m
	}
	i = 0
n:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b
	return 0
m:
	i = 2
	goto n
j:
	e = d + 12977920
	goto c
o:
	e = 0
	goto c
b:
	o = d + 28
	if o != 392 {
		d = o
		g = g + 1
		goto i
	}
	goto o
k:
	m.StepsLeft = b - 1
	B = Fn5083(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto l
}
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, f, h, i, j, k, l, n, o, p, q, e, r, s, t int32
	var u, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	f = Fn8205(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 116 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	o = Fn8201(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(o)+16))
	e = q
d:
	if e == 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if s != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	t = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	if f != 28 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8204(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(j)+16))
	e = l
	goto d
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, f, h, i, j, k, l, n, o, p, q, e, r, s, t int32
	var u, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	f = Fn8205(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 116 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	o = Fn8201(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(o)+12))
	e = q
d:
	if e == 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if s != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	t = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	if f != 28 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8204(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(j)+12))
	e = l
	goto d
}
func Fn8183(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, k, c, l, g, n, h, o, i int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, g, 8466716)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 166, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = g
e:
	m.StepsLeft = a
	return i
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 0 {
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+52))
	if f == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	if 0 < c {
		i = c
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8184(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, k, c, l, g, n, h, o, i int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, g, 8466659)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 168, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = g
e:
	m.StepsLeft = a
	return i
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 0 {
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if f == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	if 0 < c {
		i = c
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8218(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, k, c, l, g, n, h, o, i int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, g, 8633532)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 167, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = g
e:
	m.StepsLeft = a
	return i
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 0 {
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if f == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	if 0 < c {
		i = c
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8253(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, d, e, i, j, f, g int32
	m.StepsLeft = c - 1
	b = Fn11707(m, 56, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		d = 2
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = 2048
		e = 1
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = -2
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
		i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		if j == 912 {
			f = 6
		} else {
			f = e
		}
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		g = 1
	} else {
		g = 0
	}
	m.StepsLeft = c
	return g
}
func Fn8291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, f, k, l, n, o, p, q, r, s, t int32
	var u, d int32
	_ = l
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if g == c {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn7270(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn8198(m, l1, 116, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	p = Fn8185(m, l1, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8201(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn8284(m, r)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8584338)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 10, 107, e, e)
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
}
func Fn8308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, f, k, c, l, n, o, p, g, q, r, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn8080(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	o = Fn8096(m, c, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn8082(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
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
	Fn11703(m, 8986334, 0, 8584428)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 139, f, f)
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
	g = Fn8198(m, l1, 408, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	goto c
	goto c
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, d, h, e, i, j, k, l, n, o, f, c, p, q int32
	m.StepsLeft = a - 1
	b = Fn8399(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn8417(m, l0, 8855973, l4)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	i = Fn8406(m, b, d, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8407(m, b, l3, 57)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8410(m, b, l1, l2)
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
	c = f
b:
	m.StepsLeft = a - 1
	Fn8400(m, b)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8395(m, d)
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	c = 0
	goto b
e:
	f = -1
	goto f
}
func Fn8326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, e, f, g, k, l, n, o, p, q, r, s, d, h, t int32
	var u, v, w, x, i int32
	_ = w
	j = m.G0
	c = j - 16
	m.G0 = c
	e = c + 12
	f = c + 4
	if e != 0 {
		goto b
	}
c:
	if f != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = 0
	m.StepsLeft = b - 1
	h = Fn8324(m, o, p, q, s, d, d, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		i = 0
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	w = Fn8198(m, l0, v, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 1
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn8328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, q, r, s, t, u, v, J, w, c, d, x, e, y, f, K int32
	var g, L, z, N, O, A, P, Q, B, R, S, h, i, j, C, k int32
	var l, D, E, T, U, F, n, G, H, I, o int32
	p = -2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q == 0 {
		o = p
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == 0 {
		o = p
		goto b
	}
	s = 9
	t = r + s
	u = q + s
	v = 32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(J)))
	switch w - 1034 {
	case 0:
		c = v
		goto a
	case 1:
		goto c
	default:
	}
	if w == 1087 {
		c = v
		goto a
	}
	c = 57
a:
	d = 0
	if c == d {
		goto d
	}
	x = c & 3
	if 4 <= uint32(c) {
		goto e
	}
	j = d
	C = d
f:
	k = u + j
	l = t + j
	D = C
	E = x
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = T ^ U | D
	n = 1
	G = E - n
	if G != 0 {
		k = k + n
		l = l + n
		D = F
		E = G
		goto g
	}
	H = F
h:
	I = H & 255
i:
	o = base.B2i32(I == 0)
b:
	m.StepsLeft = b
	return o
c:
	c = 56
	goto a
d:
	I = 0
	goto i
e:
	e = d
	y = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = u + e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = t + e
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+z))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	A = 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+A))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g+A))))
	B = 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f+B))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g+B))))
	h = y | (K ^ L) | (N ^ O) | (P ^ Q) | (R ^ S)
	i = e + 4
	if c&-4 != i {
		e = i
		y = h
		goto j
	}
	if x == 0 {
		H = h
		goto h
	}
	j = i
	C = h
	goto f
}
func Fn8369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, e, l, c, n, o, p, q, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(g)+72))
	m.StepsLeft = a - 1
	d = Fn8200(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if l2 == 64 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8849131)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	c = 0
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	p = Fn7290(m, l3, l4, l1, d+9, c, c, c, c, c, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
	goto d
}
func Fn8371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, e, l, n, d, o, p, q, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(g)+72))
	m.StepsLeft = a - 1
	c = Fn8200(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l2 == 114 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8852001)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	d = 0
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	p = Fn8319(m, n, l3, l4, l1, c+9, d, d, d, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
	goto d
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, h, i, f, j, k, l, n, o, p, e, q, r, g int32
	d = 0
	m.StepsLeft = a - 1
	b = Fn11707(m, 36, 8986334, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	g = d
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = i | 1
	f = 0
	m.StepsLeft = a - 1
	j = Fn8402(m, b, l4, f, f)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn8407(m, b, l0, l1)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn8409(m, b, l2, l3)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = base.B2i32(o != 0)
b:
	m.StepsLeft = a - 1
	Fn8397(m, b, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, b, 8986334, 0)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = e
	goto d
}
func Fn8454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = Fn8451(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8846971
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 8847020
	m.StepsLeft = b - 1
	Fn11700(m, 4, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn8475(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	m.StepsLeft = a - 1
	Fn8480(m, 8561620, 3181, 3182)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8480(m, 8561580, 3994, 3995)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8480(m, 8561593, 3996, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8480(m, 8631237, 3997, 3998)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8480(m, 8476071, 7396, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8480(m, 8588507, 4004, 4005)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 1
		*(*uint8)(unsafe.Add(b, _consts[90])) = uint8(i)
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn8538(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	a = f - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(a))) = 8583719
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = e
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = c - 1
	i = Fn6711(m, g, h, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = c
		return 0
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+44))
	m.G0 = a + 48
	if i == 1 {
		d = k
	} else {
		d = 0
	}
	m.StepsLeft = c
	return d
}
func Fn8539(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, h, i, j, k, l, d int32
	var e int64
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(a))) = 8587713
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = c - 1
	j = Fn6711(m, h, i, a)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+44))
	m.G0 = a + 48
	if j != 0 {
		d = l
	} else {
		d = -1
	}
	m.StepsLeft = c
	return d
}
func Fn8540(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f, g, h, i, j int32
	var d int64
	e = m.G0
	a = e - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l1
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(a))) = 8587713
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = c - 1
	h = Fn6712(m, f, g, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	if h != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(a)+44))
		*(*int32)(unsafe.Add(b, uint32(l0)+80)) = j
	} else {
	}
	m.G0 = a + 48
	m.StepsLeft = c
	return
}
func Fn8553(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, d, e, h, i int32
	var f int64
	_ = h
	g = m.G0
	a = g - 48
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	e = d | 1
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = e
	if (d^e)&8192 != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(a))) = 8466819
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = f
	m.StepsLeft = c - 1
	h = Fn8505(m, l0, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = c
	return
}
func Fn8578(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1230299281376055969
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4583966954114332360
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 8638871050018654530
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1111592415079452072
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 7466358040605728719
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2160240930085379202
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8350123849800275158
	*(*int64)(unsafe.Add(a, uint32(l0))) = -8341449602262348382
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 120259084288
	return 1
}
func Fn8579(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1060366662362279074
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 3098927326965381290
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -4729309413028513390
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -7626776825740460061
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -7622211418569250115
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2563595384472711505
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6965556091613846334
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2463787394917988140
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 137438953472
	return 1
}
func Fn8580(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3766243637369397544
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 206158430208
	return 1
}
func Fn8581(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0))) = 7640891576956012808
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 274877906944
	return 1
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, b, f, g, h, c, i int32
	if l1 < l3 {
		goto b
	}
	if l3 < l1 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8664860)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 110, b, b)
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
	Fn11702(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8664860)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 122, c, c)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, l0, l2, l3)
	goto e
}
func Fn8649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, l, f, n, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1|e == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2|g == 0 {
		d = c
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
b:
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = n + f
	d = f
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	Fn6466(m, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
		i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i | 4
		goto d
	}
f:
	m.StepsLeft = b
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn6466(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l | 4
	goto b
	goto b
}
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, f, j, k, g, l, n, o, h, c int32
	d = 1
	switch l0 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 5:
		goto e
	}
b:
	m.StepsLeft = a
	return c
e:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if l != 1 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn7833(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 1 {
		goto f
	}
	h = 0
g:
	c = h
	goto b
d:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn8644(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a - 1
	e = Fn8643(m, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	if e != 0 {
		goto h
	}
	f = 0
i:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
h:
	f = 2
	goto i
f:
	h = 2
	goto g
}
func Fn8697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, k, l, n, o, p, q, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn6538(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 912 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn6300(m, l0, 8986308)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < n {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return e
b:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn7652(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = p
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	c = 0
	m.StepsLeft = a - 1
	d = Fn7865(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn8698(m, l0, c, d, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8673(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		e = c
		goto c
	}
	goto b
e:
	m.StepsLeft = a
	return 1
}
func Fn8727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, i, c, j, f, g, k, l, n, o, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn7245(m, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	if d != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = 8
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	k = Fn7164(m, c+f, g+f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	if j != 13010816 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)+112))
	h = 1
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = o + h
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(g)+64))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = n
	goto e
}
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, k, f, l, n, o, c int32
	switch l1 - 9 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = -2
	}
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	f = Fn8204(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	n = Fn7240(m, f, l3, 0, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
	goto a
c:
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if h != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn8204(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn7239(m, e, l3, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn8815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, g, h, i, e, j, b, k, l, n, f int32
	c = 0
	if l1 == c {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn6326(m, l0, l1, 1)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8433933)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 210, e, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = c
d:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	k = Fn8816(m, l0, b, l2)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		f = 1
		goto d
	}
	m.StepsLeft = a - 1
	Fn6241(m, b)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	b = 0
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l2 - d
	if uint32(c) < uint32(e) {
		b = c
	} else {
		b = e
	}
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l3)))
		base.MemoryCopy(m, l0+d, f, b)
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = g - b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + b
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + b
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	return j & (0 - l2)
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var f, g, b, a, d, e int32
	f = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	if g != 0 {
		a = l5
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if b == 0 {
		a = l5
		goto a
	}
	if uint32(l5) < uint32(b) {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l4 + l5 - b
	a = l5 - b
a:
	if uint32(l3) < uint32(a) {
		e = f
		goto b
	}
	d = 0
	if base.B2i32(a == d)|(base.B2i32(l1 == d)|base.B2i32(l1 == l4)) == d {
		goto c
	}
d:
	*(*int32)(unsafe.Add(c, uint32(l2))) = a
	e = 1
b:
	return e
c:
	base.MemoryCopy(m, l1, l4, a)
	goto d
}
func Fn9018(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p int32
	c = l0 + 16
	if c != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn8499(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn8499(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn8501(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn6985(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	Fn6726(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
	m.StepsLeft = a - 1
	Fn6378(m, c, 16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, l0+32, 16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+44)) = 8589934591
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, n, o, p, q, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	f = e | 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(f)
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	p = Fn9024(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
d:
	m.StepsLeft = a
	return d
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != l2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto d
	}
	goto c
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
	Fn11703(m, 8986334, 0, 8444187)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, c, c)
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
}
func Fn9025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, n, o, p, q, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	f = e & 254
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(f)
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	p = Fn9024(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
d:
	m.StepsLeft = a
	return d
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != l2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto d
	}
	goto c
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
	Fn11703(m, 8986334, 0, 8444187)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, c, c)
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
}
func Fn9100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, c, f, g, h, i, e int32
	b = l3
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 14 - d&7
	if uint32(c) <= uint32(l2) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b)
		f = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(f)
		g = int32(uint32(b) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(g)
		h = int32(uint32(b) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
		i = d & 191
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
		if c != 0 {
			base.MemoryCopy(m, l0+1, l1, c)
		} else {
		}
		e = 0
	} else {
		e = -1
	}
	return e
}
func Fn9250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, d, j, h, k, c, i int32
	var l, n int64
	if 8 <= uint32(l3) {
		e = l0 + 384
		f = l0 + 256
		g = l0 + 128
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			h = 1
			k = m.G0
			c = k - 16
			m.G0 = c
			l = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
			if int32(uint32(j)>>(uint(h)%32))&h != 0 {
				m.StepsLeft = a - 1
				Fn9242(m, c+8, g, f, e)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn9243(m, c+8, g, f, e)
				b = m.M
				a = m.StepsLeft
			}
			n = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = n
			m.G0 = c + 16
			i = d + 8
			if uint32(i) <= uint32(l3-8) {
				d = i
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
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, f, k, g, l, h, n, c int32
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	e = 1
	if l5 == d {
		c = e
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn9289(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = e
		goto b
	}
	f = 102
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, g, 8646515)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, f, h, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = g
b:
	m.StepsLeft = a
	return c
c:
	f = 106
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var ay, ad, ae, i, t, u, af, ag, ah, ai, p, v, R, n, aj, w int32
	var az, x, d, b, aA, j, aB, e, aC, aD, S, y, z, q, ak, aE int32
	var A, aF, aG, aH, aI, T, B, aJ, C, aK, aL, aM, aN, U, V, aO int32
	var D, aP, aQ, aR, aS, W, al, am, an, E, ao, ap, k, F, G, aq int32
	var ar, as, at, r, H, X, o, au, I, aT, J, f, c, aU, l, aV int32
	var g, aW, aX, Y, K, L, s, av, aY, N, aZ, a0, a1, a2, Z, O int32
	var a3, P, a4, a5, a6, a7, aa, ab, a8, Q, a9, ba, bb, bc, ac, aw int32
	var ax int32
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	ad = l0 + 128
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = 16711935
	t = 8
	u = 24
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = base.I32_rotr(ah&i, t) | base.I32_rotr(ah, u)&i ^ -1548633402
	p = base.I32_rotr(ae&i, t) | base.I32_rotr(ae, u)&i ^ -1301273892
	v = base.I32_rotr(af&i, t) | base.I32_rotr(af, u)&i ^ 1736282519
	R = base.I32_rotr(ag&i, t) | base.I32_rotr(ag, u)&i ^ 1453994832
	n = 0
	aj = -4
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		w = ad + n
		az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
		x = p ^ az ^ v ^ R
		d = 16
		b = 255
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[92]))))
		j = 24
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(j)%32)))+uint32(_consts[92]))))
		e = 8
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[92]))))
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(x&b)+uint32(_consts[92]))))
		S = aA<<(uint(d)%32) | aB<<(uint(j)%32) | aC<<(uint(e)%32) | aD
		y = 13
		z = 23
		q = ai ^ base.I32_rotl(S, y) ^ base.I32_rotl(S, z) ^ S
		*(*int32)(unsafe.Add(a, uint32(w))) = q
		ak = 4
		aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
		A = p ^ aE ^ v ^ q
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[92]))))
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(j)%32)))+uint32(_consts[92]))))
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[92]))))
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(A&b)+uint32(_consts[92]))))
		T = aF<<(uint(d)%32) | aG<<(uint(j)%32) | aH<<(uint(e)%32) | aI
		B = R ^ (base.I32_rotl(T, y) ^ base.I32_rotl(T, z)) ^ T
		*(*int32)(unsafe.Add(a, uint32(w+ak))) = B
		aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
		C = p ^ aJ ^ q ^ B
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[92]))))
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(j)%32)))+uint32(_consts[92]))))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[92]))))
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(C&b)+uint32(_consts[92]))))
		U = aK<<(uint(d)%32) | aL<<(uint(j)%32) | aM<<(uint(e)%32) | aN
		V = v ^ (base.I32_rotl(U, y) ^ base.I32_rotl(U, z)) ^ U
		*(*int32)(unsafe.Add(a, uint32(w+e))) = V
		aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
		D = q ^ aO ^ B ^ V
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[92]))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(j)%32)))+uint32(_consts[92]))))
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[92]))))
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(D&b)+uint32(_consts[92]))))
		W = aP<<(uint(d)%32) | aQ<<(uint(j)%32) | aR<<(uint(e)%32) | aS
		al = p ^ (base.I32_rotl(W, y) ^ base.I32_rotl(W, z)) ^ W
		*(*int32)(unsafe.Add(a, uint32(w+12))) = al
		am = aj + ak
		if uint32(am) < 28 {
			ai = q
			p = al
			v = V
			R = B
			n = n + d
			aj = am
			continue
		}
		break
		break
	}
	if ay&2 != 0 {
		an = 4608
	} else {
		an = 4620
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = an
	E = l1 + int32(uint32(l2)>>1)
	ao = l0 + 256
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = 16711935
	F = 8
	G = 24
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	at = base.I32_rotr(as&k, F) | base.I32_rotr(as, G)&k ^ -1548633402
	r = base.I32_rotr(ap&k, F) | base.I32_rotr(ap, G)&k ^ -1301273892
	H = base.I32_rotr(aq&k, F) | base.I32_rotr(aq, G)&k ^ 1736282519
	X = base.I32_rotr(ar&k, F) | base.I32_rotr(ar, G)&k ^ 1453994832
	o = 0
	au = -4
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		I = ao + o
		aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
		J = r ^ aT ^ H ^ X
		f = 16
		c = 255
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&c)+uint32(_consts[92]))))
		l = 24
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(l)%32)))+uint32(_consts[92]))))
		g = 8
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&c)+uint32(_consts[92]))))
		aX = int32(*(*uint8)(unsafe.Add(a, uint32(J&c)+uint32(_consts[92]))))
		Y = aU<<(uint(f)%32) | aV<<(uint(l)%32) | aW<<(uint(g)%32) | aX
		K = 13
		L = 23
		s = at ^ base.I32_rotl(Y, K) ^ base.I32_rotl(Y, L) ^ Y
		*(*int32)(unsafe.Add(a, uint32(I))) = s
		av = 4
		aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
		N = r ^ aY ^ H ^ s
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&c)+uint32(_consts[92]))))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(l)%32)))+uint32(_consts[92]))))
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&c)+uint32(_consts[92]))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N&c)+uint32(_consts[92]))))
		Z = aZ<<(uint(f)%32) | a0<<(uint(l)%32) | a1<<(uint(g)%32) | a2
		O = X ^ (base.I32_rotl(Z, K) ^ base.I32_rotl(Z, L)) ^ Z
		*(*int32)(unsafe.Add(a, uint32(I+av))) = O
		a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
		P = r ^ a3 ^ s ^ O
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&c)+uint32(_consts[92]))))
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32)))+uint32(_consts[92]))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&c)+uint32(_consts[92]))))
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(P&c)+uint32(_consts[92]))))
		aa = a4<<(uint(f)%32) | a5<<(uint(l)%32) | a6<<(uint(g)%32) | a7
		ab = H ^ (base.I32_rotl(aa, K) ^ base.I32_rotl(aa, L)) ^ aa
		*(*int32)(unsafe.Add(a, uint32(I+g))) = ab
		a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
		Q = s ^ a8 ^ O ^ ab
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&c)+uint32(_consts[92]))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(l)%32)))+uint32(_consts[92]))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&c)+uint32(_consts[92]))))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(Q&c)+uint32(_consts[92]))))
		ac = a9<<(uint(f)%32) | ba<<(uint(l)%32) | bb<<(uint(g)%32) | bc
		aw = r ^ (base.I32_rotl(ac, K) ^ base.I32_rotl(ac, L)) ^ ac
		*(*int32)(unsafe.Add(a, uint32(I+12))) = aw
		ax = au + av
		if uint32(ax) < 28 {
			at = s
			r = aw
			H = ab
			X = O
			o = o + f
			au = ax
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 4608
	*(*int64)(unsafe.Add(a, uint32(l0)+404)) = 0
	m.StepsLeft = h
	return 1
}
func Fn9326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
		e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	return 1
}
func Fn9336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, t, j, k, d, u, v, l, n, e, o, w, p, q int32
	var f, x, y, z, r, A, s, B, g int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto b
	}
	c = l1
	i = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn17663(m, 8583450, i)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	j = c + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		c = j
		i = k
		goto e
	}
b:
	d = 0
g:
	if d != 0 {
		goto h
	}
i:
	l = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	e = l1
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn17663(m, 8583443, o)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto k
	}
	p = e + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		e = p
		o = q
		goto j
	}
c:
	f = 0
l:
	if f == 0 {
		g = l
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn6682(m, f, 32)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = l
		goto d
	}
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, r, 8483245)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 104, s, s)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = r
d:
	m.StepsLeft = a
	return g
f:
	d = c
	goto g
h:
	m.StepsLeft = a - 1
	u = Fn6682(m, d, 16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto m
	}
	goto i
a:
	m.StepsLeft = a
	return 0
k:
	f = e
	goto l
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e int64
	var g, h, f, i, c, j, k, d, l, n int32
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+672)) = e
	*(*int64)(unsafe.Add(b, uint32(l0)+664)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+688)) = -1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+680)))
	h = g & 252
	*(*uint8)(unsafe.Add(b, uint32(l0)+680)) = uint8(h)
	f = l0 + 128
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if i&2 != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	l = Fn9331(m, f, l1, l2, d, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return l
a:
	c = 0
	m.StepsLeft = a - 1
	j = Fn9329(m, f, l1, l2, c, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	if c == -1 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+388))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	*(*int32)(unsafe.Add(b, uint32(l2))) = k
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8601738)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 166, d, d)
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
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	m.StepsLeft = a
	return 1
}
func Fn9449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, g, e, h, o, i, j, f, p, q, r, s, k, t, l int32
	var u, c int32
	if l0 == 0 {
		goto d
	}
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		c = d
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto c
	}
	e = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn17663(m, 8634269, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	i = e + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		e = i
		h = j
		goto e
	}
c:
	f = 0
g:
	if f == 0 {
		c = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	m.StepsLeft = a - 1
	q = Fn6682(m, f, p)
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
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8482943)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 104, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = k
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
f:
	f = e
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn9459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, g, e, h, o, i, j, f, p, q, r, s, k, t, l int32
	var u, c int32
	if l0 == 0 {
		goto d
	}
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		c = d
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto c
	}
	e = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn17663(m, 8634269, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	i = e + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		e = i
		h = j
		goto e
	}
c:
	f = 0
g:
	if f == 0 {
		c = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+232)))
	m.StepsLeft = a - 1
	q = Fn6682(m, f, p)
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
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8483118)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 104, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = k
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
f:
	f = e
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn9540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, D, r, s, g, E, c, F, t, h, u, G, i int32
	var v, H, I, w, j, x, J, y, z, k, K, d, L, A, l, B int32
	var N, n, C, O, P, o int32
	e = 0
	if base.B2i32(l1 == e)|0 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto a
	}
	f = l1
	q = p
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = Fn17663(m, 8634269, q)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		goto h
	}
	r = f + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		f = r
		q = s
		goto g
	}
a:
	g = 0
i:
	if g != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto b
	}
	j = l1
	x = w
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn17663(m, 8633738, x)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto m
	}
	y = j + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		j = y
		x = z
		goto l
	}
b:
	k = 0
n:
	if k != 0 {
		goto o
	}
p:
	o = 1
c:
	m.StepsLeft = a
	return o
h:
	g = f
	goto i
j:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(E)))
	if c == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	t = F
r:
	if t != 0 {
		goto s
	}
	v = 0
t:
	m.StepsLeft = a - 1
	H = Fn6682(m, g, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H == 0 {
		o = e
		goto c
	}
	goto k
q:
	t = 0
	goto r
s:
	h = 0
	if c == h {
		i = h
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u == 0 {
		i = h
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(u)+4))
	i = G
e:
	v = i
	goto t
d:
	m.StepsLeft = a
	return 0
m:
	k = j
	goto n
o:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(K)))
	if d == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	A = L
v:
	if A != 0 {
		goto w
	}
	C = 0
x:
	m.StepsLeft = a - 1
	O = Fn6682(m, k, C)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if O == 0 {
		o = e
		goto c
	}
	goto p
u:
	A = 0
	goto v
w:
	l = 0
	if d == l {
		n = l
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	if B == 0 {
		n = l
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(B)+4))
	n = N
f:
	C = n
	goto x
}
func Fn9545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, l, n, f, o, e, p, q, c, r, s, g int32
	m.StepsLeft = a - 1
	h = Fn9546(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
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
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	r = Fn8515(m, d, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto c
d:
	m.StepsLeft = a - 1
	j = Fn8541(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != l2 {
		goto e
	}
	e = 0
	m.StepsLeft = a - 1
	p = Fn8515(m, d, e, e, l1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(p != 0)
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8400846)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9570(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, l, n, o, e int32
	m.StepsLeft = a - 1
	c = Fn11707(m, 1224, 8986334, 0)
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
	d = Fn8399(m)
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
	Fn8400(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8846(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn6378(m, c+36, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn6378(m, c+708, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, p, j, k, e, d, q, r, s, l, t, c, n, u int32
	var v, w, x, y, z, g, A, B int32
	var o int64
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto b
	}
	f = l1
	i = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	p = Fn17663(m, 8404677, i)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto d
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto c
	}
b:
	e = 0
e:
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 1
d:
	e = f
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8400858)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 105, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	c = l0 + 16
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y & 268435455
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = 268435452
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z & g
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A & g
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B & g
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 32 {
		goto j
	}
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn9635(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8846(m, l0+32)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11712(m, g, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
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
func Fn9644(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8846(m, l0+4)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11712(m, g, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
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
func Fn9645(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8846(m, l0+4)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11710(m, f, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11712(m, h, i, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9662(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6985(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6985(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11712(m, i, j, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11712(m, l, n, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, q, g, h, d, i, r, j, s, k, t, l, u, n int32
	var o, p, v, w int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto b
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn17663(m, 8634269, f)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
b:
	d = 0
e:
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if i == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	l = Fn8546(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	if n < l {
		goto h
	}
	o = n
i:
	p = o
j:
	m.StepsLeft = a - 1
	v = Fn6682(m, d, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		m.StepsLeft = a
		return 0
	}
f:
	m.StepsLeft = a
	return 1
d:
	d = c
	goto e
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, j, 8633674)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 129, k, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		p = j
		goto j
	}
a:
	m.StepsLeft = a
	return 0
h:
	o = l
	goto i
}
func Fn9705(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8843(m, l0+4)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11712(m, f, g, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11712(m, i, j, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, r, j, k, d, s, t, u, e, l, f, n, v, o int32
	var p, g, w, x, y, q, z int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto a
	}
	c = l1
	i = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn17663(m, 8424873, i)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto e
	}
	j = c + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		c = j
		i = k
		goto d
	}
a:
	d = 0
f:
	if d != 0 {
		goto g
	}
	e = 0
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto b
	}
	f = l1
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn17663(m, 8526944, n)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto j
	}
	o = f + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		f = o
		n = p
		goto i
	}
b:
	g = 0
k:
	if g != 0 {
		goto l
	}
	q = e
m:
	z = *(*int32)(unsafe.Add(b, uint32(l1+q*20)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = base.B2i32(z == 0)
	m.StepsLeft = a
	return 1
n:
	m.StepsLeft = a
	return 0
e:
	d = c
	goto f
g:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	t = Fn6682(m, d, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t == 0 {
		goto n
	}
	e = 1
	goto h
c:
	m.StepsLeft = a
	return 0
j:
	g = f
	goto k
l:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	m.StepsLeft = a - 1
	x = Fn6682(m, g, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		q = e + 1
		goto m
	}
	m.StepsLeft = a
	return 0
}
func Fn9750(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6985(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8846(m, l0+4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	m.StepsLeft = a - 1
	Fn11712(m, g, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	m.StepsLeft = a - 1
	Fn11712(m, j, k, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, l0, 172)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+148)) = c
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, e, j, t, k, l, f, n, u, v, w, x, o, g, p int32
	var y, q, r, h, s, z, A, B, C, d int32
	c = 0
	if base.B2i32(l1 == c)|0 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto c
	}
	e = l1
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn17663(m, 8761431, j)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto g
	}
	k = e + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		e = k
		j = l
		goto f
	}
c:
	f = 0
h:
	if f != 0 {
		goto i
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	g = l1
	p = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn17663(m, 8426038, p)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto l
	}
	q = g + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		g = q
		p = r
		goto k
	}
d:
	h = 0
m:
	if h != 0 {
		goto n
	}
e:
	d = 1
a:
	m.StepsLeft = a
	return d
g:
	f = e
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(n)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	m.StepsLeft = a - 1
	w = Fn6695(m, f, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		d = c
		goto a
	}
	goto j
b:
	m.StepsLeft = a
	return 0
l:
	h = g
	goto m
n:
	s = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if s == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn8544(m, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn6695(m, h, z)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		d = c
		goto a
	}
	goto e
	goto e
}
func Fn9779(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	Fn6378(m, c+28, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c+60, 16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c+76, 16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c+96, 48)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
	}
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
	goto c
}
func Fn9788(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	m.StepsLeft = a - 1
	c = Fn6394(m, 356, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+132)) = 111
		*(*int32)(unsafe.Add(b, uint32(l0)+140)) = c
		d = 2147483647
		*(*int32)(unsafe.Add(b, uint32(l0)+92)) = d
		*(*int64)(unsafe.Add(b, uint32(l0)+84)) = 9223372034707292159
		*(*int32)(unsafe.Add(b, uint32(l0)+76)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 65536
		e = 1
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn9790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, i, j, g, k, h, l, n, c, o, p, q, e int32
	f = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn8400(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn8399(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	if g == 0 {
		e = f
		goto b
	}
	h = d + 20
	m.StepsLeft = a - 1
	l = Fn9802(m, l0, h, 255, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = f
		goto b
	}
	c = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	m.StepsLeft = a - 1
	p = Fn9802(m, l0, d+131, c, h, o, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, h, i, j, g, c, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	d = f + 131
	e = f + 20
	h = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	m.StepsLeft = a - 1
	i = Fn9802(m, l0, d, 1, e, h, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if g != 0 {
		goto c
	}
d:
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	m.StepsLeft = a - 1
	l = Fn9802(m, l0, d, c, e, k, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, e, d, g)
	goto d
}
func Fn9810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, v, k, l, d, w, x, y, n, e, o, z, p, q int32
	var f, A, B, r, g, s, C, t, u, h, D, E int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto b
	}
	c = l1
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn17663(m, 8645522, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto h
	}
	k = c + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		c = k
		j = l
		goto g
	}
b:
	d = 0
i:
	if d == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn6676(m, d, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		m.StepsLeft = a
		return 0
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	e = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn17663(m, 8610312, o)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto l
	}
	p = e + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		e = p
		o = q
		goto k
	}
c:
	f = 0
m:
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn6676(m, f, 1024)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
h:
	d = c
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto e
	}
	g = l1
	s = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn17663(m, 8424873, s)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto o
	}
	t = g + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		g = t
		s = u
		goto n
	}
e:
	h = 0
p:
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	D = Fn6682(m, h, 128)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
l:
	f = e
	goto m
f:
	m.StepsLeft = a
	return 1
o:
	h = g
	goto p
}
func Fn9886(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, a, f, g, j, b, h, i, k, c int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	if l1&3 == 0 {
		goto b
	}
	a = 0
	f = base.B2i32(l1&2 == a)
	g = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	if f|base.B2i32(g == a) == a {
		goto c
	}
	b = f & base.B2i32(g != a)
d:
	h = 0
	i = base.B2i32(l1&1 == h)
	if i|base.B2i32(b == h) != 0 {
		c = i & b
		goto a
	}
	k = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	c = base.B2i32(k != 0)
a:
	return c
b:
	return 1
c:
	j = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	b = base.B2i32(j != 0)
	goto d
}
func Fn9902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, h, i, j, g, k, l, n, d int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8022(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn8016(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = f
	d = 1
b:
	m.StepsLeft = a
	return d
a:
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
	Fn11703(m, 8986334, 0, 8541913)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 176, g, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, e, k, l, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7325(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	if i != 0 {
		goto b
	}
	c = 8849222
c:
	m.StepsLeft = a - 1
	d = Fn8053(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 8814352
	e = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = e + 1
	if 0 < e {
		goto e
	}
	f = 0
f:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	c = 8852085
	goto c
d:
	m.StepsLeft = a
	return -2
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 4096
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	k = Fn9937(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
	goto f
}
func Fn9998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, c, e int32
	f = m.G0
	b = f - 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = base.B2i32(uint32(l0) < 9)
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		return 0
	}
	d = 4 - l0
	c = d & (l0 - 8380422) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = e&d | c&(8380421-l0)
	return 1
}
func Fn10053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e
c:
	m.StepsLeft = a - 1
	c = Fn11707(m, 28, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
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
	g = Fn10054(m, c, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6396(m, i, j, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8843(m, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn10064(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, j, k, f, c, l int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		goto c
	}
	f = d
d:
	c = l0 + 32
	m.StepsLeft = b - 1
	Fn11710(m, f, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.StepsLeft = b - 1
	Fn6378(m, e, i<<9|64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = k
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn10129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, g, f, h, n, i, j, d, o, p, q, r, k, s, e int32
	c = 0
	if l0 == c {
		e = c
		goto a
	}
	if l1 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto c
	}
	f = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn17663(m, 8496297, h)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto f
	}
	i = f + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		f = i
		h = j
		goto e
	}
c:
	d = 0
g:
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o != 4 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11710(m, p, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	k = Fn6265(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = k
	if k == 0 {
		e = c
		goto a
	}
b:
	e = 1
a:
	m.StepsLeft = a
	return e
f:
	d = f
	goto g
d:
	m.StepsLeft = a
	return 0
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, d, i, j, k, l, n, o, p, q, r, s, e int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+144))
	f = *(*int32)(unsafe.Add(b, uint32(h)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = Fn8401(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8407(m, d, l1, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8407(m, d, l3, 32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn8407(m, d, l2, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8410(m, d, l4, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r == 1)
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, d, i, j, k, l, n, o, p, q, r, s, e int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+144))
	f = *(*int32)(unsafe.Add(b, uint32(h)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = Fn8401(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8407(m, d, l1, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8407(m, d, l2, 32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn8407(m, d, l3, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8410(m, d, l5, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r == 1)
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, e, k, l, n, f int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != h {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = d + 1
	if 0 < d {
		goto c
	}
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
	Fn11703(m, 8986334, 0, 8444055)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 786691, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
d:
	m.StepsLeft = a
	return f
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn7325(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
		f = 1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, f, k, l, n, o, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7271(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l4
	m.StepsLeft = a - 1
	n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n != 0)
b:
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444035)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 114, e, e)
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
}
func Fn10301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, i, b, f, g, j, k, l, h, n, o, e int32
	c = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(l0)+340))
	if f == 0 {
		e = c
		goto a
	}
	g = b + 16
	if l1 != 0 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = a - 1
	n = Fn10276(m, l0, l1, l2, l3, g, h)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
a:
	m.G0 = b + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	j = Fn8409(m, f, g, b+12)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(b)+12))
	h = l
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn10341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, f, k, g, l, n int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn11707(m, 168, 8986334, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	if l0 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = k
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	*(*int64)(unsafe.Add(b, uint32(c)+148)) = -4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	n = l | 2
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(n)
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	if l1 == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6265(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	goto d
e:
	g = 0
	goto f
}
func Fn10357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, h, i, g, j, k, l, n, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if e&1 != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		d = c
		goto a
	}
	if e&8 == 0 {
		goto c
	}
	k = e & 222
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(k)
	m.StepsLeft = a - 1
	l = Fn8407(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8646721)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 240, g, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn10376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, h, i, g, j, k, l, n, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == 0 {
		d = c
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if f&8 == 0 {
		goto c
	}
	k = f & 223
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(k)
	m.StepsLeft = a - 1
	l = Fn8407(m, e, l1, l2)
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
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8646721)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 240, g, g)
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
}
func Fn10479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, f, k, l, n, o, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8082(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l4
	m.StepsLeft = a - 1
	n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n != 0)
b:
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444033)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 114, e, e)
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
}
func Fn10506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, i, b, f, g, j, k, l, h, n, o, e int32
	c = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(l0)+336))
	if f == 0 {
		e = c
		goto a
	}
	g = b + 16
	if l1 != 0 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = a - 1
	n = Fn10481(m, l0, l1, l2, l3, g, h)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
a:
	m.G0 = b + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	j = Fn8409(m, f, g, b+12)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(b)+12))
	h = l
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn10545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, i, j, f int32
	m.StepsLeft = a - 1
	c = Fn11707(m, 344, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	if l0 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = h
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6265(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	d = 0
	goto f
b:
	*(*int32)(unsafe.Add(b, uint32(c)+13)) = 3362131
	*(*int32)(unsafe.Add(b, uint32(c)+332)) = 32
	f = c
	goto d
}
func Fn10546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, f, k, l, n, o, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8082(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
d:
	m.StepsLeft = a - 1
	n = Fn10547(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444740)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 114, e, e)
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
}
func Fn10570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l1 == 0 {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8443843)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 57, 122, 8479639, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+576)) = 0
	if l2 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn10571(m, l0, l3)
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
	m.StepsLeft = a - 1
	j = Fn10567(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
}
func Fn10840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, c, j, k, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6596(m, d, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6569(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6391(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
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
	Fn11703(m, 8986334, 0, 8536856)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 221, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536856)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, c, j, k, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6596(m, d, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6569(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6391(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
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
	Fn11703(m, 8986334, 0, 8536961)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 220, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536961)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, d, n, e, o, p, q, r, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn10674(m, h, l1, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	e = n
d:
	m.StepsLeft = a - 1
	o = Fn11195(m, k, l, l3, l4, e, l0+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11710(m, q, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = o
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	f = 1
	goto e
c:
	e = 0
	goto d
}
func Fn11218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k, l, n int32
	_ = l
	m.StepsLeft = a - 1
	d = Fn8842(m, l0, l1)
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
	c = Fn11707(m, 48, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11216(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8592887)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524345, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6285(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a
	return c
}
func Fn11248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, o, h, f, i, p, j, k, g, q, r, s, l, t, n int32
	var u, c int32
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 2676586395008836901
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 5931894172722287186
	if base.B2i32(l0 == e)|0 != 0 {
		c = e
		goto a
	}
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		c = d
		goto a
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
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn17663(m, 8657818, i)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto e
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto d
	}
c:
	g = 0
f:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6679(m, g, l0+28)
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
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, l, 8482760)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 103, n, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = l
a:
	m.StepsLeft = a
	return c
e:
	g = f
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn11250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, g, e, h, o, i, j, f, p, q, r, k, s, l, t int32
	var c int32
	if l0 == 0 {
		goto d
	}
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		c = d
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto c
	}
	e = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn17663(m, 8657818, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	i = e + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		e = i
		h = j
		goto e
	}
c:
	f = 0
g:
	if f == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6679(m, f, l0+28)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8482760)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 103, l, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = k
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
f:
	f = e
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn11310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, r, c, bm, bn, bo, h, ah, bp, bq, ai, br, aj, bs, ak, bt int32
	var al, bu, am, bv, an, bw, ao, bx, ap, by, aq, bz, ar, bA, as, bB int32
	var at, bC, au, bD, av, z, A, B, C, D, E, s, F, e, k, l int32
	var n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, f, d, bE, aH int32
	var bF, bG, aI, bH, aJ, bI, aK, bJ, aL, bK, aM, bL, aN, bM, aO, bN int32
	var aP, bO, aQ, bP, aR, bQ, aS, bR, aT, bS, aU, bT, aV, G, H, I int32
	var J, K, L, t, N, g, o, p, q, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, i, j, O, a7, P, a8, u, Q, R, S, T, U int32
	var a9, V, ba, W, bb, bU, v, bc, X, w, bV, bd, bW, Y, be, x int32
	var Z, aa, ab, ac, ad, bf, ae, bg, af, bh, bX, y, bi, ag, bY, bZ int32
	var bj, b0 int32
	var b1, bk, b2 int64
	bl = m.G0
	r = bl - 224
	m.G0 = r
	c = l0 + 128
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bm&2 == 0 {
		goto c
	}
d:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = 8
	ah = bo << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah | bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ai = bq << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aj = ai | br
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = bs << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	al = ak | bt
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	am = bu << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	an = am | bv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ao = bw << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ap = ao | bx
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aq = by << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	ar = aq | bz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	as = bA << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	at = as | bB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	au = bC << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	av = au | bD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	z = av
	A = aj
	B = al
	C = an
	D = ap
	E = ar
	s = -160
	F = at
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + s
	k = 9
	l = 7
	n = 65535
	aw = (F<<(uint(k)%32) | int32(uint32(z)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+212))) = aw
	ax = (E<<(uint(k)%32) | int32(uint32(F)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+208))) = ax
	ay = (D<<(uint(k)%32) | int32(uint32(E)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+204))) = ay
	az = (C<<(uint(k)%32) | int32(uint32(D)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+200))) = az
	aA = (B<<(uint(k)%32) | int32(uint32(C)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+196))) = aA
	*(*int32)(unsafe.Add(a, uint32(e+192))) = (A<<(uint(k)%32) | int32(uint32(B)>>(uint(l)%32))) & n
	if s != 0 {
		goto f
	}
g:
	m.G0 = r + 224
	m.StepsLeft = b
	return 1
h:
	f = 8
	d = r + f
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aH = bE << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH | bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aI = bG << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aJ = aI | bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aK = bI << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aL = aK | bJ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aM = bK << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aN = aM | bL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aO = bM << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aO
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aP = aO | bN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aQ = bO << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aR = aQ | bP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aS = bQ << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aT = aS | bR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aT
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aU = bS << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aU
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aV = aU | bT
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aV
	G = aV
	H = aJ
	I = aL
	J = aN
	K = aP
	L = aR
	t = -160
	N = aT
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + t
	o = 9
	p = 7
	q = 65535
	aW = (N<<(uint(o)%32) | int32(uint32(G)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+212))) = aW
	aX = (L<<(uint(o)%32) | int32(uint32(N)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+208))) = aX
	aY = (K<<(uint(o)%32) | int32(uint32(L)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+204))) = aY
	aZ = (J<<(uint(o)%32) | int32(uint32(K)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+200))) = aZ
	a0 = (I<<(uint(o)%32) | int32(uint32(J)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+196))) = a0
	*(*int32)(unsafe.Add(a, uint32(g+192))) = (H<<(uint(o)%32) | int32(uint32(I)>>(uint(p)%32))) & q
	if t != 0 {
		goto j
	}
	i = r + 200
	j = c
	O = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == a7 {
		X = a7
		goto a
	}
	a8 = base.I32_rem_s(int32(65537), P)
	if a8 == 0 {
		X = 1
		goto a
	}
	Q = P
	S = 1
	U = a8
	V = 0
	W = 65537
	u = Q
	R = S
	T = U
	a9 = V
	ba = W
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.I32_rem_s(u, T)
	bU = base.I32_div_s(ba, u)
	v = a9 - R*bU
	if bb != 0 {
		Q = T
		S = v
		U = bb
		V = R
		W = u
		u = Q
		R = S
		T = U
		a9 = V
		ba = W
		goto l
	}
	if v < 0 {
		goto m
	}
	bc = v
n:
	X = bc
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	w = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = 65535
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = (w - bV) & bd
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (w - bW) & bd
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Y == w {
		ag = w
		goto b
	}
	be = base.I32_rem_s(int32(65537), Y)
	if be == 0 {
		ag = 1
		goto b
	}
	Z = Y
	ab = 1
	ad = be
	ae = 0
	af = 65537
	x = Z
	aa = ab
	ac = ad
	bf = ae
	bg = af
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = base.I32_rem_s(x, ac)
	bX = base.I32_div_s(bg, x)
	y = bf - aa*bX
	if bh != 0 {
		Z = ac
		ab = y
		ad = bh
		ae = aa
		af = x
		x = Z
		aa = ab
		ac = ad
		bf = ae
		bg = af
		goto o
	}
	if y < 0 {
		goto p
	}
	bi = y
q:
	ag = bi
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	if O != 8 {
		goto r
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	bk = 32
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(b1, bk)
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = base.I64_rotl(b2, bk)
	m.StepsLeft = b - 1
	Fn6378(m, d, 216)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto s
	}
	goto g
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 1 < uint32(bn-3) {
		goto h
	}
	goto d
f:
	aB = *(*int32)(unsafe.Add(a, uint32(e+160)))
	aC = 9
	aD = 7
	aE = 65535
	aF = (aB<<(uint(aC)%32) | int32(uint32(A)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(e+220))) = aF
	aG = (z<<(uint(aC)%32) | int32(uint32(aB)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(e+216))) = aG
	z = aF
	A = aA
	B = az
	C = ay
	D = ax
	E = aw
	s = s + 32
	F = aG
	goto e
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(g+160)))
	a2 = 9
	a3 = 7
	a4 = 65535
	a5 = (a1<<(uint(a2)%32) | int32(uint32(H)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(g+220))) = a5
	a6 = (G<<(uint(a2)%32) | int32(uint32(a1)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(g+216))) = a6
	G = a5
	H = a0
	I = aZ
	J = aY
	K = aX
	L = aW
	t = t + 32
	N = a6
	goto i
m:
	bc = v + 65537
	goto n
p:
	bi = y + 65537
	goto q
r:
	bY = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(i-4)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bZ
	bj = 24
	i = i - bj
	j = j + bj
	O = O + 1
	goto k
s:
	m.StepsLeft = b
	return 0
}
func Fn11427(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8846(m, l0+4)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11710(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11712(m, g, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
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
func Fn11428(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8846(m, l0+4)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11710(m, f, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11712(m, h, i, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn11494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, c, k, l, n, o, f, d int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	e = Fn8496(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11706(m, l2, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	d = f
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	i = Fn11455(m, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto b
d:
	m.StepsLeft = a - 1
	l = Fn6730(m, e, c, l2, 0, l4, l5)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
		f = l2
		goto e
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn11508(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, o, g, p, h, c, q, i, j, e, f, r, s, k int32
	d = 0
	if l0 != 0 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn11721(m, 13439404, 7399)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[96]))
	if o == 0 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[97]))
	if uint32(g) <= 255 {
		goto d
	}
	h = 0
e:
	c = h
b:
	q = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	i = q & 1
	if i != 0 {
		goto f
	}
	j = c
g:
	if c != 0 {
		goto h
	}
	e = j
i:
	if c != 0 {
		f = e
		goto a
	}
	if i == 0 {
		k = d
		goto j
	}
	f = e
a:
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	k = base.B2i32(s == 1)
j:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, uint32(g<<3)+uint32(_consts[98])))
	h = p
	goto e
f:
	j = 13439236
	goto g
h:
	e = c
	goto i
}
func Fn11519(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, l, n, o, g, p, h, b, q, i, j, e, f, r, k int32
	d = 0
	if l0 != 0 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn11721(m, 13439404, 7399)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		b = d
		goto b
	}
	o = *(*int32)(unsafe.Add(c, _consts[96]))
	if o == 0 {
		b = d
		goto b
	}
	g = *(*int32)(unsafe.Add(c, _consts[97]))
	if uint32(g) <= 255 {
		goto d
	}
	h = 0
e:
	b = h
b:
	q = int32(*(*uint8)(unsafe.Add(c, _consts[99])))
	i = q & 1
	if i != 0 {
		goto f
	}
	j = b
g:
	if b != 0 {
		goto h
	}
	e = j
i:
	if b != 0 {
		f = e
		goto a
	}
	if i == 0 {
		k = d
		goto j
	}
	f = e
a:
	r = *(*int32)(unsafe.Add(c, uint32(f)+160))
	k = r
j:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(c, uint32(g<<3)+uint32(_consts[98])))
	h = p
	goto e
f:
	j = 13439236
	goto g
h:
	e = b
	goto i
}
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bq, s, br, A, bs, ak, bt, B, bu, al, d, bv, h, am, bw, bx int32
	var an, by, ao, bz, ap, bA, aq, bB, ar, bC, as, bD, at, bE, au, bF int32
	var av, bG, aw, bH, ax, bI, ay, bJ, az, bK, aA, C, D, E, F, G int32
	var H, t, I, e, k, l, n, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, f, c, bL, aM, bM, bN, aN, bO, aO, bP, aP, bQ, aQ, bR int32
	var aR, bS, aS, bT, aT, bU, aU, bV, aV, bW, aW, bX, aX, bY, aY, bZ int32
	var aZ, b0, a0, J, K, L, N, O, P, u, Q, g, o, p, q, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, r, i, j, R, bc, S int32
	var bd, v, T, U, V, W, X, be, Y, bf, Z, bg, b1, w, bh, aa int32
	var x, b2, bi, b3, ab, bj, y, ac, ad, ae, af, ag, bk, ah, bl, ai int32
	var bm, b4, z, bn, aj, b5, b6, bo, b7 int32
	var b8, bp, b9 int64
	bq = m.G0
	s = bq - 224
	m.G0 = s
	if l3 != 0 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = br
e:
	if A == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ak = bs & 983047
g:
	if ak == 4 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = bt
i:
	if B == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)+16))
	al = bu & 983047
k:
	if al != 3 {
		goto l
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = 8
	am = bv << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am | bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	an = bx << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ao = an | by
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ap = bz << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aq = ap | bA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ar = bB << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	as = ar | bC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	at = bD << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = at
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	au = at | bE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	av = bF << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aw = av | bG
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ax = bH << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	ay = ax | bI
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	az = bJ << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aA = az | bK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA
	C = aA
	D = ao
	E = aq
	F = as
	G = au
	H = aw
	t = -160
	I = ay
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = d + t
	k = 9
	l = 7
	n = 65535
	aB = (I<<(uint(k)%32) | int32(uint32(C)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+212))) = aB
	aC = (H<<(uint(k)%32) | int32(uint32(I)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+208))) = aC
	aD = (G<<(uint(k)%32) | int32(uint32(H)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+204))) = aD
	aE = (F<<(uint(k)%32) | int32(uint32(G)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+200))) = aE
	aF = (E<<(uint(k)%32) | int32(uint32(F)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+196))) = aF
	*(*int32)(unsafe.Add(a, uint32(e+192))) = (D<<(uint(k)%32) | int32(uint32(E)>>(uint(l)%32))) & n
	if t != 0 {
		goto n
	}
o:
	m.G0 = s + 224
	m.StepsLeft = b
	return 1
l:
	f = 8
	c = s + f
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aM = bL << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM | bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aN = bN << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aO = aN | bO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = bP << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aQ = aP | bQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aR = bR << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aS = aR | bS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aT = bT << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aU = aT | bU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aV = bV << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aW = aV | bW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aX = bX << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aY = aX | bY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aZ = bZ << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	a0 = aZ | b0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a0
	J = a0
	K = aO
	L = aQ
	N = aS
	O = aU
	P = aW
	u = -160
	Q = aY
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + u
	o = 9
	p = 7
	q = 65535
	a1 = (Q<<(uint(o)%32) | int32(uint32(J)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+212))) = a1
	a2 = (P<<(uint(o)%32) | int32(uint32(Q)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+208))) = a2
	a3 = (O<<(uint(o)%32) | int32(uint32(P)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+204))) = a3
	a4 = (N<<(uint(o)%32) | int32(uint32(O)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+200))) = a4
	a5 = (L<<(uint(o)%32) | int32(uint32(N)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+196))) = a5
	*(*int32)(unsafe.Add(a, uint32(g+192))) = (K<<(uint(o)%32) | int32(uint32(L)>>(uint(p)%32))) & q
	if u != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	i = s + 200
	j = r
	R = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 0
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == bc {
		aa = bc
		goto b
	}
	bd = base.I32_rem_s(int32(65537), S)
	if bd == 0 {
		aa = 1
		goto b
	}
	T = S
	V = 1
	X = bd
	Y = 0
	Z = 65537
	v = T
	U = V
	W = X
	be = Y
	bf = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = base.I32_rem_s(v, W)
	b1 = base.I32_div_s(bf, v)
	w = be - U*b1
	if bg != 0 {
		T = W
		V = w
		X = bg
		Y = U
		Z = v
		v = T
		U = V
		W = X
		be = Y
		bf = Z
		goto s
	}
	if w < 0 {
		goto t
	}
	bh = w
u:
	aa = bh
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	x = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = 65535
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = (x - b2) & bi
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (x - b3) & bi
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab == x {
		aj = x
		goto c
	}
	bj = base.I32_rem_s(int32(65537), ab)
	if bj == 0 {
		aj = 1
		goto c
	}
	ac = ab
	ae = 1
	ag = bj
	ah = 0
	ai = 65537
	y = ac
	ad = ae
	af = ag
	bk = ah
	bl = ai
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = base.I32_rem_s(y, af)
	b4 = base.I32_div_s(bl, y)
	z = bk - ad*b4
	if bm != 0 {
		ac = af
		ae = z
		ag = bm
		ah = ad
		ai = y
		y = ac
		ad = ae
		af = ag
		bk = ah
		bl = ai
		goto v
	}
	if z < 0 {
		goto w
	}
	bn = z
x:
	aj = bn
c:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	if R != 8 {
		goto y
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(r)+4))
	bp = 32
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = base.I64_rotl(b8, bp)
	b9 = *(*int64)(unsafe.Add(a, uint32(r)+196))
	*(*int64)(unsafe.Add(a, uint32(r)+196)) = base.I64_rotl(b9, bp)
	m.StepsLeft = b - 1
	Fn6378(m, c, 216)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto z
	}
	goto o
d:
	A = 0
	goto e
f:
	ak = 0
	goto g
h:
	B = 0
	goto i
j:
	al = 0
	goto k
n:
	aG = *(*int32)(unsafe.Add(a, uint32(e+160)))
	aH = 9
	aI = 7
	aJ = 65535
	aK = (aG<<(uint(aH)%32) | int32(uint32(D)>>(uint(aI)%32))) & aJ
	*(*int32)(unsafe.Add(a, uint32(e+220))) = aK
	aL = (C<<(uint(aH)%32) | int32(uint32(aG)>>(uint(aI)%32))) & aJ
	*(*int32)(unsafe.Add(a, uint32(e+216))) = aL
	C = aK
	D = aF
	E = aE
	F = aD
	G = aC
	H = aB
	t = t + 32
	I = aL
	goto m
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+160)))
	a7 = 9
	a8 = 7
	a9 = 65535
	ba = (a6<<(uint(a7)%32) | int32(uint32(K)>>(uint(a8)%32))) & a9
	*(*int32)(unsafe.Add(a, uint32(g+220))) = ba
	bb = (J<<(uint(a7)%32) | int32(uint32(a6)>>(uint(a8)%32))) & a9
	*(*int32)(unsafe.Add(a, uint32(g+216))) = bb
	J = ba
	K = a5
	L = a4
	N = a3
	O = a2
	P = a1
	u = u + 32
	Q = bb
	goto p
t:
	bh = w + 65537
	goto u
w:
	bn = z + 65537
	goto x
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i-4)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b6
	bo = 24
	i = i - bo
	j = j + bo
	R = R + 1
	goto r
z:
	m.StepsLeft = b
	return 0
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if d != 0 {
		goto b
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(c)+128))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8896(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8895(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, j, c, d, h, k, l, e, n, o, i int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+4))
	c = j
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if uint32(c) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	h = *(*int32)(unsafe.Add(b, uint32(d)+132))
	if h != 0 {
		goto d
	}
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+128))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, e+l2, e+l1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	i = e + c
	if uint32(i) <= uint32(l3-c) {
		e = i
		goto e
	}
	goto c
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, d, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 1
	}
f:
	m.StepsLeft = a
	return 0
}
func Fn11574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c int32
	switch l1 {
	case 0:
		goto a
	default:
		c = -1
	case 2:
		goto b
	case 3:
		goto c
	}
d:
	m.StepsLeft = a
	return c
c:
	if l2 <= 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	*(*int32)(unsafe.Add(b, uint32(i))) = l2
	c = 1
	goto d
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a - 1
	d = Fn8541(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+100))
		*(*int32)(unsafe.Add(b, uint32(f))) = d << 3
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn11589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(c)+252))
	if d != 0 {
		goto b
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(c)+248))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8896(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8895(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if 0 <= d {
		goto b
	}
	e = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	Fn8902(m, l2, l1, l3, h, l0+32, l0+48, c+12, 4435)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 1
	goto c
}
func Fn11628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(c)+284))
	if d != 0 {
		goto b
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(c)+280))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8896(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8895(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11701(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, e, f, g, h, l int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn11690(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	if d != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(d)+576))
		if l0 != 0 {
			e = 0
		} else {
			e = -1
		}
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
		f = e ^ -1
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
		g = 2
		h = d + k<<(uint(g)%32)
		l = *(*int32)(unsafe.Add(b, uint32(h)))
		*(*int32)(unsafe.Add(b, uint32(h))) = l | f&g
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, i, j, k, l, n, f int32
	d = 0
	g = m.G0
	c = g - 48
	m.G0 = c
	e = c + 16
	m.StepsLeft = a - 1
	Fn7738(m, e, d, d, d, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7739(m, e, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn7741(m, l3, e, l2, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	f = d
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8507708, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn11772(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, f, g, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = 0
	if base.B2i32(f == g)|base.B2i32(f == 13005864) == g {
		goto i
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11941(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn8196(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6776(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn6776(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto h
i:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11938(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, j, k, l, c, n, o, g, d, p, h, q, r, s, e int32
	f = 1
	m.StepsLeft = a - 1
	i = Fn6530(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn7988(m, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn7996(m, l1, -1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		goto d
	}
	h = g
e:
	m.StepsLeft = a - 1
	q = Fn6231(m, h, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = f
		goto b
	}
f:
	m.StepsLeft = a - 1
	Fn7994(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6388(m, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
d:
	m.StepsLeft = a - 1
	d = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d == 0 {
		goto f
	}
	h = d
	goto e
}
func Fn11916(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, f, d, i, e, j, k, l, g, n int32
	m.StepsLeft = a - 1
	c = Fn11915(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 0 {
		goto c
	}
	e = f
d:
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j | 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8743160)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 46, 524301, g, g)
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
	d = Fn6390(m, 4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 0 {
		goto e
	}
	e = d
	goto d
}
func Fn11948(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, j, f, k, l, n, g, o, d int32
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[100]))
	j = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	f = Fn11914(m, i, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if f == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn7104(m, 7633, 8792971, l0, c+12, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11910(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	d = g
	goto b
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, e, j, f, k, g, l, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	d = Fn6538(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	if d == 22 {
		goto d
	}
	f = 0
e:
	if c == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	g = k
g:
	if c != 0 {
	}
h:
	m.StepsLeft = a - 1
	l = Fn11816(m, l0, l1, l2, l3^1024, d, 0, f, 12995392, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
a:
	m.StepsLeft = a
	return 0
b:
	c = l1 + 24
	goto c
d:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(e)+4))
		f = j
		goto e
	}
	m.StepsLeft = a
	return 0
f:
	g = 0
	goto g
	goto h
}
func Fn11968(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, k, l, n, o, d, e int32
	_ = j
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-8)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+664))
	if l != 0 {
		d = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+584))
	if n != 0 {
		d = 1
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+744))
	d = o
a:
	if d != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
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
f:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	j = Fn507(m, i, 8715223, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn11974(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i, j, k, l, n int32
	_ = i
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = g - 8
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+744))
	if base.B2i32(k != 0) == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+748))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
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
d:
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	i = Fn507(m, h, 8715223, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn11991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, g, l, e, n, h, o, p, q, r, f, i, s int32
	var t, u, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if l1 == 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn17413(m, 0, 2, l2, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l != 1 {
		goto e
	}
	i = g
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn681(m, k, i, l0, l2, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 1 {
		f = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if o&252 != 204 {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[104]))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	f = r
b:
	i = f
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn12019(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, d, e, f, l, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn710(m, h, 8389265, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = 1
	e = 0
	m.StepsLeft = a - 1
	f = Fn11785(m, k, d, e, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11964(m, l1, f, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn12043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, e, j, k, l, n, f, o, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = Fn8199(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l2 == 0 {
		c = d
		goto b
	}
	if h != 6 {
		goto d
	}
	if l2 == 1 {
		c = d
		goto b
	}
	if l2 == 6 {
		goto e
	}
	f = 0
	m.StepsLeft = a - 1
	Fn17415(m, f, 2, 8660626, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = -1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	e = 0
	m.StepsLeft = a - 1
	Fn17415(m, e, 2, 8458406, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	k = Fn8664(m, l0, 6)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < k {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12058(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 7772
	*(*int32)(unsafe.Add(b, uint32(c))) = 7773
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	c = Fn17681(m, l0)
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
func Fn12099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			l = Fn12106(m, l0, l1, l2, l3, l4, k, i)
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
func Fn12199(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn12195(m, f)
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
	j = Fn3125(m, g, 3)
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
	Fn4936(m, c)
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
func Fn12200(m *base.Module, l0 int32) int32 {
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
	Fn12187(m, c, f, f)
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
	o = Fn12191(m, c, 2)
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
	l = Fn12190(m, c)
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
func Fn12269(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12290(m *base.Module, l0 int32) int32 {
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
func Fn12314(m *base.Module, l0 int32) {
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
	i = Fn12259(m, e, d, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = i
	f = 1
	m.StepsLeft = b - 1
	g = Fn12259(m, f, 0, f)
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
	h = Fn12259(m, c, 0, c)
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
func Fn12389(m *base.Module, l0 int32) {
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
	e = Fn5471(m, d, n)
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
	Fn5473(m, t, d)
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
func Fn12401(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, e, j, k, l, f, n, o, p, q, r int32
	m.StepsLeft = a - 1
	Fn4568(m, l0+16)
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
	Fn4936(m, l0)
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
	Fn4568(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn4981(m, p)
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
	Fn5401(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12404(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn4555(m, g, base.I32_rotl(l1, int32(29)), c)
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
	f = Fn4962(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = f
	d = 0
	m.StepsLeft = a - 1
	Fn4509(m, f, d, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn4521(m, k)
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
func Fn12406(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p int32
	var d int64
	m.StepsLeft = b - 1
	c = Fn4934(m, 24)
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
	h = Fn5028(m, g)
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
	l = Fn5028(m, k)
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
	Fn6157(m, o, c)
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
func Fn12432(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn5475(m, h, 8471392, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn12433(m, i, c+15)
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
	Fn12431(m, l1, d, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4993(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto d
e:
	q = *(*int32)(unsafe.Add(b, _consts[81]))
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
func Fn12435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn12436(m, l1, c+15)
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
	Fn12437(m, l0-72, l3, h)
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
	Fn4475(m, d, 8424720, d)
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
	Fn4476(m, l, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn12442(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn17670(m, c+16)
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
	o = Fn13507(m, n, 0, 8471392, e+16)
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
	Fn4479(m, 8489659, 0)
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
func Fn12481(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn12541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, o, e, p, q int32
	_ = p
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	c = Fn2364(m, f, 68)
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
	k = Fn2580(m, c+d, l1+d, j)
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
	n = Fn12536(m, c, l1)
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
	p = Fn12542(m, c)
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
func Fn12556(m *base.Module, l0 int32) {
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
	h = Fn2362(m, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	k = Fn2362(m, j, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	o = Fn12516(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	r = Fn12516(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	u = Fn12516(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	x = Fn12516(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn2330(m, l0)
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
	e = Fn2366(m, d, l0)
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
func Fn12593(m *base.Module, l0 int32, l1 int32) {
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
func Fn12597(m *base.Module, l0 int32) int32 {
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
func Fn12604(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn12608(m, l0, c)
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
func Fn12655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[32]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[32]))))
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
	t = Fn12603(m, l0, l1, e)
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
	Fn12590(m, p, l1, 18)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 8171
		m.StepsLeft = a
		return l1
	}
g:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8192
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a
	return l1 + (c - s)
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c
	goto i
}
func Fn12703(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12590(m, f, l2, b)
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
func Fn12705(m *base.Module, l0 int32) {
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
	Fn12590(m, k, l, 9)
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
	Fn12591(m, c, t)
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
func Fn12710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12747(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12761(m *base.Module, l0 int32) int32 {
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
	d = Fn2341(m, c, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	g = Fn2341(m, f, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn2341(m, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	n = Fn2341(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = n
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	q = Fn2341(m, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = q
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn12701(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	m.StepsLeft = a - 1
	v = Fn2330(m, l0)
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
func Fn12767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn12713(m, l0, 181, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn12713(m, l0, 178, c+8)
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
	h = Fn12768(m, l0, l1, l2)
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
	Fn12563(m, e, h)
	a = m.M
	b = m.StepsLeft
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	W = Fn2343(m, V, h)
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
	Y = Fn12573(m, h)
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
	Fn12565(m, e, h)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	k = h
	goto d
}
func Fn12780(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(i<<5+13198640+j<<2)))
	k = n & 8
	goto f
}
func Fn12783(m *base.Module, l0 int32, l1 int32) {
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
	Fn12725(m, l0)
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
	Fn12764(m, l0, l1, 22)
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
func Fn12785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = c*40 + 11030048
f:
	r = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if r != 13 {
		goto a
	}
	e = d
	f = 8594424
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
	l = Fn12522(m, q, 8805979, 13)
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
	u = Fn12772(m, l1)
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
func Fn12808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn5017(m, l0, e, 0)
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
func Fn12809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	m.StepsLeft = a - 1
	c = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto a
	}
	f = c
b:
	m.StepsLeft = a - 1
	n = Fn5017(m, l0, f, 0)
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
func Fn12823(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8264
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	i = Fn12824(m, l0, d)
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
func Fn12830(m *base.Module, l0 int32) int32 {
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
func Fn12840(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12843(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(c, uint32(l0))) = 8269
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	k = Fn12844(m, l0, d)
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
func Fn12853(m *base.Module, l0 int32) {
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
	Fn2351(m, n, c)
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
	k = Fn2366(m, h, j)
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
func Fn12899(m *base.Module, l0 int32) {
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
func Fn12906(m *base.Module, l0 int32, l1 int32) {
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
	Fn12902(m, o)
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
	Fn12902(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	l = Fn2366(m, k, c)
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
	Fn12902(m, g)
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
	Fn12902(m, e)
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
func Fn12914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, c, k, l, n, o int32
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e != 8320 {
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
	n = Fn12921(m, l0, l1)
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
func Fn12965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn12927(m, d+12, l3)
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
	q = Fn12927(m, c+12, l3)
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
	s = Fn12948(m, l0, l1, l2, l3)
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
	o = Fn12937(m, e)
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
func Fn12983(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	t = Fn12387(m, c, s)
	a = m.M
	b = m.StepsLeft
	f = t
c:
	g = f
b:
	m.StepsLeft = b - 1
	l = Fn13098(m, c, g)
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
	Fn12408(m, 11, 1)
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
func Fn12992(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5359(m, j, l0)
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
func Fn12998(m *base.Module, l0 int32, l1 int32) {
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
	k = 8716104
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
func Fn13014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = Fn5478(m, l1, l4, q)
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
	s = 8891307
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
	E = Fn5031(m, l4, v)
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
func Fn13066(m *base.Module, l0 int32, l1 int32) int32 {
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
		f = 8438299
	}
g:
	m.StepsLeft = a - 1
	Fn12407(m, 3, f, 1)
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
	f = 8438139
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn13084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	g = Fn5493(m, a, a, a, l0, l1, 21, l2, 2, a, a, l3, a, a, a, a, l4, l5)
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
	Fn5490(m, d, d, d, 21, d)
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
func Fn13126(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12408(m, 11, 1)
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
	Fn13508(m, c, l1, 0)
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
func Fn13171(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn5456(m, l, 0)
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
	Fn671(m)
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
	Fn4475(m, 0, 8788935, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn13195(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, 0, 8788935, c)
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
func Fn13244(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, f, d, j int32
	m.StepsLeft = a - 1
	Fn13282(m, l0, l1)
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
	Fn13282(m, c, l1)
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
	Fn13282(m, d, l1)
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
func Fn13366(m *base.Module, l0 int32) {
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
				i = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(i)
				j = int32(*(*uint16)(unsafe.Add(a, _consts[110])))
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
				k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 3
			}
		}
	} else {
	}
	return
}
func Fn13378(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn2588(m, 10553648, h+16, i)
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
	Fn4479(m, 8627171, 0)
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
	Fn12408(m, 11, 1)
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
	p = *(*int32)(unsafe.Add(b, _consts[81]))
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
	s = Fn5028(m, r)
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
func Fn13410(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, 0, 8788935, c)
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
func Fn13450(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = Fn17657(m, e+16, l1+16, p)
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
	Fn4475(m, 0, 8786218, c)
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
	Fn4423(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto j
f:
	m.StepsLeft = b - 1
	u = Fn4490(m, l1)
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
func Fn13468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[111]))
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
	i = Fn4544(m, l0, d, c)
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
	Fn17682(m, d)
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
func Fn13482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn5395(m, e, j, e)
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
	h = 8480841
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn5420(m, d, 0, h, p)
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
	l = Fn5028(m, g)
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
func Fn13484(m *base.Module, l0 int32) {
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
	Fn5440(m, b)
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
	Fn13484(m, k)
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
	Fn13484(m, n)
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
func Fn13489(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn17670(m, f)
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
func Fn13494(m *base.Module, l0 int32) {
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
	Fn13494(m, b)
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
	Fn13492(m, b)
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
	Fn5440(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13493(m, b)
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
func Fn13500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn5389(m, l0, l2)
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
	s = Fn5028(m, l0)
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
	c = Fn6073(m, l0, -1, e)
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
	f = Fn6073(m, k, -1, j)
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
func Fn13563(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	if e != l1 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	i = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
}
func Fn13588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, p, f, q, r, s, t, u, b, c, v int32
	var w, x, g, e, h, y, z, A, i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	if l2 < j {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
	if k < l2 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	if l1 < l {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
	if n < l1 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121])))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121])))
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	f = 2
	q = *(*int32)(unsafe.Add(a, uint32(p+l2<<(uint(f)%32))))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1<<(uint(f)%32))))
	c = r
	goto c
d:
	i = c
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0+c<<2)+uint32(_consts[124])))
	g = x << 24
	goto f
}
func Fn13618(m *base.Module, l0 int32) int32 {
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
	a = Fn4996(m, 36)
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 8765
	*(*int32)(unsafe.Add(b, uint32(a))) = 8766
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8767
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 8768
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8769
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 8770
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8771
	e = a
a:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
}
func Fn13632(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13786(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(f) < 20 {
		c = 8961979
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g-10) < 4294967285 {
		c = 8977941
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 31 < uint32(h) {
		c = 8961195
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(i) < 5 {
		e = 1
		goto b
	}
	c = 8948902
a:
	d = 0
	m.StepsLeft = a - 1
	Fn13568(m, c, d)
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
func Fn13799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, j, c, k, d, l, e, n, f, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	if l2 < g {
		b = l3
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
		if h < l2 {
			b = l3
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
			if l1 < i {
				b = l3
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
				if j < l1 {
					b = l3
				} else {
					if l3 == -1 {
						c = 2130706432
					} else {
						c = l3
					}
					k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
					d = 2
					l = *(*int32)(unsafe.Add(a, uint32(k+l2<<(uint(d)%32))))
					e = *(*int32)(unsafe.Add(a, uint32(l+l1<<(uint(d)%32))))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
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
func Fn13810(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn13823(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn13837(m *base.Module, l0 int32, l1 int32) {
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
	Fn13839(m, l0&127, l1)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn13839(m, int32(127)<<(uint(b)%32)&l0>>(uint(b)%32)|128, l1)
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
func Fn13845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn13635(m, b+15, 1, l0)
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
	n = Fn13635(m, l1, d, l0)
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
func Fn13871(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn13875(m, l1)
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
func Fn13896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, h, i, j, k, c, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121])))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn13571(m, e, d)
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
	h = Fn13572(m, e, d)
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = 0
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn13606(m, c, l0, f, f, n, o, p, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = l
	goto a
	goto a
}
func Fn13933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn13766(m, l, l0+f, e)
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
	Fn17415(m, h, 2, 8457506, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = h
	goto e
}
func Fn14036(m *base.Module, l0 int32, l1 int32) {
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
	p = 11239312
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
		Fn14035(m, l1, G)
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
			Fn14035(m, l1, p+h)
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
		Fn14035(m, l1, L)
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
			Fn14035(m, l1, j+i)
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
func Fn14037(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14049(m *base.Module, l0 int32, l1 int32) {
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
func Fn14053(m *base.Module, l0 int32, l1 int32) {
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
func Fn14054(m *base.Module, l0 int32, l1 int32) {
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
func Fn14055(m *base.Module, l0 int32, l1 int32) {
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
func Fn14078(m *base.Module, l0 int32, l1 int32) {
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
	l = 11242432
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
		Fn14077(m, l1, B)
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
			Fn14077(m, l1, l+g)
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
		Fn14077(m, l1, G)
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
			Fn14077(m, l1, q+h)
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
func Fn14079(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14082(m *base.Module, l0 int32, l1 int32) {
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
	l = 11242432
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
		Fn14081(m, l1, B)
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
			Fn14081(m, l1, l+g)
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
		Fn14081(m, l1, G)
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
			Fn14081(m, l1, q+h)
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
func Fn14086(m *base.Module, l0 int32, l1 int32) {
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
	l = 11242432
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
		Fn14085(m, l1, B)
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
			Fn14085(m, l1, l+g)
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
		Fn14085(m, l1, G)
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
			Fn14085(m, l1, q+h)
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
func Fn14090(m *base.Module, l0 int32, l1 int32) {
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
	l = 11242432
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
		Fn14089(m, l1, B)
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
			Fn14089(m, l1, l+g)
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
		Fn14089(m, l1, G)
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
			Fn14089(m, l1, q+h)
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
func Fn14135(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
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
func Fn14184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) {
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
	Fn17700(m, c, g, f, h, f)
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
	Fn17700(m, d, j, i, k, i)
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
func Fn14224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn14254(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn5017(m, l0, e, 0)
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
func Fn14300(m *base.Module, l0 int32) int32 {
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
func Fn14331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn14333(m, l0, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	i = *(*int32)(unsafe.Add(b, _consts[27]))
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
	l = Fn14332(m, l0, e, l2, l3)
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
func Fn14429(m *base.Module, l0 int32) int32 {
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
func Fn14524(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[126]))))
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
func Fn14529(m *base.Module, l0 int32, l1 int32) int32 {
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
				j = int32(*(*int8)(unsafe.Add(e, uint32(f)+uint32(_consts[126]))))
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
func Fn14548(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, p, c, q, r, s, h, t, i, u, d, v, j int32
	var w, k, x, l, y, e, z, A, B int32
	_ = A
	n = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if n == 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if s == 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if w == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[128]))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	if g != 0 {
		goto n
	}
o:
	c = 8853302
a:
	m.StepsLeft = b - 1
	q = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14562(m, c, q)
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
	h = *(*int32)(unsafe.Add(a, _consts[132]))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	if i != 0 {
		goto r
	}
s:
	d = 8853302
c:
	m.StepsLeft = b - 1
	v = Fn17670(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn14572(m, d, v)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = j
	*(*int32)(unsafe.Add(a, _consts[134])) = j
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
	k = *(*int32)(unsafe.Add(a, _consts[135]))
	if k != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, _consts[129]))
	if l != 0 {
		goto w
	}
d:
	e = 8853302
e:
	m.StepsLeft = b - 1
	z = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn14564(m, e, z)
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
func Fn14582(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l1 != 11973904 {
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
func Fn14607(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(f, uint32(e)+uint32(_consts[136])))
	if uint32(l0) < uint32(g) {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(f, uint32(e)+uint32(_consts[137])))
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
func Fn14615(m *base.Module, l0 int32, l1 int32) {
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
func Fn14660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = *(*int32)(unsafe.Add(b, _consts[135]))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, _consts[129]))
	if e != 0 {
		goto h
	}
b:
	c = 8853302
c:
	j = 0
	*(*uint8)(unsafe.Add(b, _consts[131])) = uint8(j)
	m.StepsLeft = a - 1
	k = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn14564(m, c, k)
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
	*(*uint8)(unsafe.Add(b, _consts[131])) = uint8(o)
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn14564(m, l1+16, p)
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
	Fn17415(m, 8622121, 8192, 8726507, 0)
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
func Fn14661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[132]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[129]))
	if e != 0 {
		goto f
	}
g:
	c = 8853302
a:
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(h)
	m.StepsLeft = b - 1
	o = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn14572(m, c, o)
	a = m.M
	b = m.StepsLeft
	if f == h {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = f
	*(*int32)(unsafe.Add(a, _consts[134])) = f
h:
	m.StepsLeft = b
	return 0
i:
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	g = Fn14572(m, l1+16, q)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = g
	*(*int32)(unsafe.Add(a, _consts[134])) = g
	i = 0
k:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	Fn17415(m, 8622121, 8192, 8726465, 0)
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
func Fn14698(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, c, k, l, n, o, d, p, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		m.StepsLeft = b - 1
		Fn671(m)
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
func Fn14727(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn14677(m, n)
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
	C = *(*int32)(unsafe.Add(b, _consts[71]))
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
	Fn671(m)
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
	Fn14691(m, c, n)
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
func Fn14738(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn4441(m, l0, l1, 2, 0)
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
	Fn14731(m, l0, c)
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
	Fn4423(m, l0, l1, l2)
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
func Fn14739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn4441(m, l0, l1, 2, 0)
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
	k = Fn14681(m, l0, c, l2)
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
	n = Fn4441(m, l0, l1, l2, l3)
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
func Fn14741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn4441(m, l0, l1, 2, 0)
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
	Fn14687(m, l0, c, l2)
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
	l = Fn4413(m, l0, l1, l2, l3)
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
func Fn14742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn4441(m, l0, l1, 2, 0)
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
	k = Fn14732(m, l0, c, l2, l4)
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
	n = Fn4404(m, l0, l1, l2, l3, l4)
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
func Fn14754(m *base.Module, l0 int32) {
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
	Fn100(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4652(m, j+k*40+8)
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
	Fn4936(m, d)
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
func Fn14760(m *base.Module, l0 int32, l1 int32) {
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
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8736447, e)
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
func Fn14808(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, e, 8736447, e)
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
func Fn14859(m *base.Module, l0 int32, l1 int32) {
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
	Fn14795(m, f, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn14856(m, f)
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
d:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8736447, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn14871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4965(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn99(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = n + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 12093104
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8700082, e)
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
	Fn4475(m, f, 8716544, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn14906(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn14907(m, f-4168)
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
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn671(m)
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
func Fn14912(m *base.Module, l0 int32) int32 {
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
	c = Fn4984(m, (A-int32(uint32(B^-1)>>30)&1)<<4+4216)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(116))
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	E = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	k = c + 4168
	m.StepsLeft = b - 1
	Fn4361(m, k, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = l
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
	H = *(*int32)(unsafe.Add(a, _consts[6]))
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
func Fn14937(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8938378, c)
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
	Fn14911(m, j, d-4168, 0, k, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn671(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
}
func Fn14959(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn3133(m, f)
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
func Fn14970(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8602785, c)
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
	Fn680(m, 1, 8890548, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn14998(m, g-4168)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 12099632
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
	Fn4475(m, e, 8700082, e)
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
func Fn15002(m *base.Module, l0 int32) {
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
	Fn14892(m, d)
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
	Fn4936(m, c)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn15007(m *base.Module, l0 int32) {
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
	Fn14892(m, c)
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
	k = Fn3144(m, f, g, g)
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
	Fn4652(m, l0+72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	goto j
}
func Fn15028(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	y = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	z = Fn507(m, y, 8517733, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	m.StepsLeft = a
	return
}
func Fn15043(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn710(m, g, 8802259, c)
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
	n = Fn15022(m, f+-64, l)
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
func Fn15077(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn710(m, h, 8602785, c)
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
func Fn15121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn15122(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[11]))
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
	l = Fn4691(m, d)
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
func Fn15132(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[143]))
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
	Fn3211(m, f, l0, g, l2)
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
	Fn15126(m, l0-16, l1, l2)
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
func Fn15161(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn15149(m, d, 0)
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
d:
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if k != 0 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	n = Fn507(m, l, 8545947, 0)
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
	Fn15159(m, l1, f, p)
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
func Fn15165(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8389063, a)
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
	j = Fn15166(m, h, i, 0)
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
func Fn15168(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn710(m, e, 8389063, a)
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
	j = Fn15169(m, h, i, 0)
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
func Fn15216(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, h, j, 0, g, i)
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
	Fn672(m, d, d)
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
func Fn15227(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, h, c, i, j, g, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	m.StepsLeft = a
	return
c:
	d = f
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e < h {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn4936(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto d
f:
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if i&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	g = j - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = d + 12
	e = e + 1
	goto e
b:
	m.StepsLeft = a
	return
}
func Fn15300(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, e, j, k, l, n, o, p, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d-8)))
	j = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn15297(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	f = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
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
d:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4475(m, 0, 8716299, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	f = 3
	goto f
}
func Fn15327(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, d, l int32
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if uint32(e) <= uint32(l1) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(l1) {
		c = 128
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(g) {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
	c = h
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + c
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn15353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, d, f, g, h int32
	e = m.G0
	a = e - 32
	m.G0 = a
	if 0 < l0 {
		goto a
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return l1
a:
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	m.StepsLeft = c - 1
	Fn15336(m, a+8, l2, l3)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+24))
		h = 0
		*(*uint8)(unsafe.Add(b, uint32(l1+g))) = uint8(h)
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn15355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, c, d, e, g, k, l, h, i, j int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = l0
	d = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if e == g {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[145]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[145]))))
	h = k - l
	if h != 0 {
		j = h
		goto a
	}
f:
	i = 1
	c = c + i
	d = d + i
	goto d
a:
	m.StepsLeft = a
	return j
b:
	if l1 != 0 {
		goto g
	}
	f = 0
h:
	j = f
	goto a
g:
	f = -1
	goto h
c:
	m.StepsLeft = a
	return 1
e:
	if e != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
}
func Fn15364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k, l int32
	var n int64
	e = m.G0
	c = e - 144
	m.G0 = c
	if l2 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[147]))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, 6)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = base.B2i32(k == 0)
c:
	m.G0 = c + 144
	m.StepsLeft = a
	return 0
b:
	f = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l1, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	n = *(*int64)(unsafe.Add(b, uint32(c)+48))
	d = base.B2i32(i&61440 != 32768) | base.B2i32(0 < n)
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	d = 0
	goto e
}
func Fn15392(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, d, e, f, k, l, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+296))
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if h&144 != 0 {
		goto b
	}
	j = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(j)
a:
	if base.B2i32(l1 == 3082)|base.B2i32(l1&251 != 10) == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn15389(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if e != 0 {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = g
	goto d
f:
	f = 0
	m.StepsLeft = a - 1
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = k
	goto g
}
func Fn15414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, j, d, k, g, l, h, i, n, o, p, q, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = b - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, e, 21, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if base.B2i32(d == 0)|base.B2i32(d == 12) != 0 {
		goto b
	}
	c = d
a:
	m.StepsLeft = b
	return c
b:
	g = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if l != 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if h == 0 {
		c = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn15420(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, k, d, l, n, o, p, q, r, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if f&4 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(g) < uint32(h) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn15410(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if d != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+156))
	n = *(*int32)(unsafe.Add(b, uint32(c)+168))
	if uint32(n) < uint32(l) {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn15412(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
f:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	e = d
	goto f
e:
	m.StepsLeft = a - 1
	o = Fn15411(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
}
func Fn15499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, i, j, c, e int32
	f = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn15488(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if i <= d {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = d + 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	c = j + d*20
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(e)
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn15587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < c {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l1 == 1 {
			d = *(*int32)(unsafe.Add(a, uint32(b)+44))
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = d - 1
		} else {
			if 2 <= c {
				e = *(*int32)(unsafe.Add(a, uint32(b)+44))
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = e - 1
			} else {
			}
			f = *(*int32)(unsafe.Add(a, uint32(b)+40))
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = f - 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	} else {
	}
	return 0
}
func Fn15606(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p int32
	_, _ = j, l
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	c = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, _consts[148]))
	if f != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	if e != 0 {
		c = e
		goto c
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(b, _consts[144]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = 13453036
		k = *(*int32)(unsafe.Add(b, _consts[150]))
		*(*int32)(unsafe.Add(b, _consts[150])) = k - h
		l = 13453072
		n = *(*int32)(unsafe.Add(b, _consts[151]))
		*(*int32)(unsafe.Add(b, _consts[151])) = n - 1
		goto e
	}
f:
	m.StepsLeft = a
	return 0
}
func Fn15632(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _ = h, j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto a
	}
b:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto b
c:
	e = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	f = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = 13453036
		i = *(*int32)(unsafe.Add(a, _consts[150]))
		*(*int32)(unsafe.Add(a, _consts[150])) = i - f
		j = 13453072
		k = *(*int32)(unsafe.Add(a, _consts[151]))
		*(*int32)(unsafe.Add(a, _consts[151])) = k - 1
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn15660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, j, k, f, g, h, i, l, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 3 <= uint32(d) {
		goto a
	}
	f = d
b:
	g = 0
	h = base.B2i32(f == g)
	i = g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if l&16 != 0 {
		goto d
	}
e:
	if h == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b - 1
	e = Fn15510(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	if e != 0 {
		h = 0
		i = e
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f = k
	goto b
h:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	goto e
f:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(o)
	goto g
}
func Fn15723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, l, n, c, q, r, s, d, e, f, o, p, g, t int32
	var u, v, k, w int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		m.StepsLeft = b
		return 0
	}
	if 2 <= l1 {
		i = l1 - 1
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		if j == 0 {
			d = 0
		} else {
			if 2 <= i {
				l = i - 1
				m.StepsLeft = b - 1
				n = Fn15723(m, l0, l)
				a = m.M
				b = m.StepsLeft
				c = *(*int32)(unsafe.Add(a, uint32(l0)))
				if c == 0 {
					d = n
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
					q = *(*int32)(unsafe.Add(a, uint32(c)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = q
					m.StepsLeft = b - 1
					r = Fn15723(m, l0, l)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					d = c
				}
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(j)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = s
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
				d = j
			}
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
			m.StepsLeft = b
			return d
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		if f == 0 {
			k = 0
		} else {
			if 2 <= i {
				o = i - 1
				m.StepsLeft = b - 1
				p = Fn15723(m, l0, o)
				a = m.M
				b = m.StepsLeft
				g = *(*int32)(unsafe.Add(a, uint32(l0)))
				if g == 0 {
					k = p
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
					t = *(*int32)(unsafe.Add(a, uint32(g)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = t
					m.StepsLeft = b - 1
					u = Fn15723(m, l0, o)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
					k = g
				}
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(f)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = v
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
				k = f
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
		m.StepsLeft = b
		return e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b
	return h
}
func Fn15724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, e, c, g, h, i, n, s, f, d, j, k, l, o, t, p int32
	var u, q int32
	r = m.G0
	e = r - 16
	m.G0 = e
	g = l0
	i = l1
	c = g
	h = i
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		n = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if n != 0 {
			s = m.G0
			f = s - 16
			m.G0 = f
			j = n
			l = h
			d = j
			k = l
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = *(*int32)(unsafe.Add(b, uint32(d)+12))
				if o != 0 {
					m.StepsLeft = a - 1
					Fn15724(m, o, k, f+12)
					b = m.M
					a = m.StepsLeft
					t = *(*int32)(unsafe.Add(b, uint32(f)+12))
					*(*int32)(unsafe.Add(b, uint32(t)+8)) = d
				} else {
					*(*int32)(unsafe.Add(b, uint32(k))) = d
				}
				p = *(*int32)(unsafe.Add(b, uint32(d)+8))
				if p != 0 {
					j = p
					l = d + 8
					d = j
					k = l
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(e+12))) = d
			m.G0 = f + 16
			u = *(*int32)(unsafe.Add(b, uint32(e)+12))
			*(*int32)(unsafe.Add(b, uint32(u)+8)) = c
		} else {
			*(*int32)(unsafe.Add(b, uint32(h))) = c
		}
		q = *(*int32)(unsafe.Add(b, uint32(c)+8))
		if q != 0 {
			g = q
			i = c + 8
			c = g
			h = i
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn15763(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, g, c, h, d, e, i, f, j, k, l, n, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 1
	c = q + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+c<<2))) = l1
	h = int32(uint32(c) >> (uint(g) % 32))
	if h == 0 {
		goto a
	}
	e = h
	f = c
	d = e
	i = f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 2
	k = l0 + d<<(uint(j)%32)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l0 + i<<(uint(j)%32)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(l) <= uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	p = int32(uint32(d) >> 1)
	if p != 0 {
		e = p
		f = d
		d = e
		i = f
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn15765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, h, i, j, c, e int32
	f = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g <= d {
		m.StepsLeft = b - 1
		h = Fn15499(m, l0, f, l2, l3, 0)
		a = m.M
		b = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = j + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	m.StepsLeft = b
	return d
}
func Fn15766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, h, i, j, c, e int32
	f = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g <= d {
		m.StepsLeft = b - 1
		h = Fn15499(m, l0, f, l2, l3, l4)
		a = m.M
		b = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = j + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	m.StepsLeft = b
	return d
}
func Fn15852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, k, d int32
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h <= c {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + 1
	d = l1 + c<<4
	*(*int32)(unsafe.Add(b, uint32(d+20))) = 0
	*(*int64)(unsafe.Add(b, uint32(d+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(d+8))) = l2
	m.StepsLeft = a
	return l1
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn15860(m, e, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
c:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn15929(m, i, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	m.StepsLeft = a
	return j
}
func Fn15904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, h, g, i, j, k, c, e int32
	f = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= d {
		g = 0
		m.StepsLeft = b - 1
		i = Fn15499(m, l0, f, l2, g, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = k + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	m.StepsLeft = b
	return d
}
func Fn15919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, f, g, k, l, h, n, o, p, q, c int32
	d = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if j != 172 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(g)+372))
	if k == 0 {
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+201)))
	if l != 0 {
		c = d
		goto a
	}
	h = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = Fn15899(m, f, 31, h, n, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = l1
	m.StepsLeft = a - 1
	Fn15384(m, f, 8784133, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = 2
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn15962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, e, k, l, n int32
	_ = l
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+241)))
	if g != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn15399(m, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(d)+108))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+252))
	m.StepsLeft = a - 1
	l = Fn15896(m, d, 192, e, k, 0, i, -7)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+252)) = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn15996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, f, g, i, j, k, l, n, o, p, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if d != 0 {
		goto d
	}
e:
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	if i <= l2 {
		c = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if j&2 != 0 {
		goto f
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(g+l2<<4+8)))
	m.StepsLeft = a - 1
	o = Fn15520(m, l0, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	e = Fn15996(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if e != 0 {
		c = e
		goto a
	}
	goto e
c:
	m.StepsLeft = a
	return 0
f:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		c = f
		goto a
	}
	goto b
	goto b
}
func Fn16000(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if g&2 != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	d = (i + 120) & 255
	if uint32(d) <= 2 {
		goto b
	}
	e = 8803476
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn15384(m, l0, 8480637, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn15384(m, l0, 8481382, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[152])))
	e = j
	goto c
}
func Fn16030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, h, i, j, d, f int32
	_ = h
	if 0 < l1 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+112))
	e = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if !(g <= e) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = e + 1
		j = *(*int32)(unsafe.Add(a, uint32(c)+104))
		d = j + e*20
		f = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(d))) = 163
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn15499(m, c, 163, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn16075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if e&64 == 0 {
		goto b
	}
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+6)))
	if g&8 == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn15384(m, l0, 8916559, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+22)))
	if f&32 == 0 {
		goto a
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+32)))
	if i&128 != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn16175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, k, l, f, n, g, h, o, p, e, i, q, j, r, c int32
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l != n {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if h != 0 {
		goto c
	}
b:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(r)
	c = 2
a:
	m.StepsLeft = b
	return c
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	e = o
	i = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if p == q {
		c = d
		goto a
	}
	j = i - 1
	if j != 0 {
		e = e + 2
		i = j
		goto d
	}
	goto b
	goto b
}
func Fn16201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, p, q, f, g, r, s, h int32
	var t, u, v, w, x int32
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	j = Fn15937(m, l0, i, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 0 {
		goto c
	}
	e = 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	p = Fn15937(m, l0, o, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f != 0 {
		goto e
	}
	h = 0
f:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn16201(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn15867(m, l0, j, e, p, h, u)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return w
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	m.StepsLeft = a - 1
	l = Fn15918(m, l0, c, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto d
e:
	g = 0
	m.StepsLeft = a - 1
	r = Fn15918(m, l0, f, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto f
}
func Fn16204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, h, c, f, i, g, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e <= 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = d + 16
	f = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != i {
		goto c
	}
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k | 536870912
a:
	m.StepsLeft = b
	return 0
c:
	g = f - 1
	if g != 0 {
		c = c + 48
		f = g
		goto b
	}
	goto a
	goto a
}
func Fn16244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, g, j, d, k, l, n int32
	var h, e, f int64
	i = m.G0
	c = i - 16
	m.G0 = c
	g = 8
	m.StepsLeft = a - 1
	Fn15354(m, g, c+g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	h = 0
	e = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if e < h {
		goto c
	}
	f = e
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if k&144 != 0 {
		goto e
	}
	n = 4
	*(*uint16)(unsafe.Add(b, uint32(d)+16)) = uint16(n)
	*(*int64)(unsafe.Add(b, uint32(d))) = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = h - e&9223372036854775807
	goto d
e:
	m.StepsLeft = a - 1
	Fn15387(m, d, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16300(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, h, i, j, c, d, k, l, n int32
	var f int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = j
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	h = Fn15468(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		goto c
	}
f:
	m.StepsLeft = b
	return
d:
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if k&144 != 0 {
		goto g
	}
	n = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(d))) = f
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto e
g:
	m.StepsLeft = b - 1
	Fn15387(m, d, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn16316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, x, y, z, A, f, j, B, C, k, D, E, d, g, h int32
	var l, F, G, H, n, o, I, p, q, J, r, K, L, N, O, P int32
	var s, t, Q, i, R, S, T int32
	var e, u, v, U int64
	var V float64
	w = m.G0
	b = w - 48
	m.G0 = b
	m.StepsLeft = c - 1
	x = Fn16317(m, l0, l1, l2, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if A == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(k-10000) < 4294952583 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = D
	g = k
	h = E
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if l&1 == 0 {
		goto i
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
j:
	U = *(*int64)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if R&144 != 0 {
		goto k
	}
d:
	T = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_div(base.F64_convert_i64_s(U), float64(8.64e+07))
	goto f
a:
	goto j
i:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(G)
	H = base.B2i32(d < 3)
	if d < 3 {
		goto l
	}
	n = d
m:
	o = 306001
	I = base.I32_div_s(n*o+o, int32(10000))
	p = g - H
	q = 100
	J = base.I32_div_u_s(p*36525+172251900, q)
	r = (p + 4800) & 65535
	K = base.I32_div_u_s(r, q)
	L = base.I32_div_u_s(r, int32(400))
	u = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(h+I+J-K+L+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*float64)(unsafe.Add(a, uint32(b)+32))
	v = base.I64_extend_i32_s(O*60000+P*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(V, float64(1000)), float64(0.5))) + u)
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		goto a
	}
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Q = l&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(b))) = v - base.I64_extend_i32_s(s*60000)
	goto a
g:
	f = 1
	j = 2000
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if B == 0 {
		d = f
		g = j
		h = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C != 24 {
		d = f
		g = j
		h = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = f
	g = j
	h = 2
	goto b
l:
	n = d + 12
	goto m
k:
	m.StepsLeft = c - 1
	Fn15389(m, i)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn16348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, e, j, d, k, l, n int32
	f = m.G0
	b = f - 128
	m.G0 = b
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	Fn16337(m, b, h)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = c - 1
	Fn15823(m, b, e, e)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = 74
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(k)
		l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
		n = l | 2048
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(n)
		m.G0 = b + 128
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn16363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, f, d, i, g int32
	var j int64
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 8
	f = l0 - e
	m.StepsLeft = a - 1
	d = Fn17684(m, f, l1+e)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*uint32)(unsafe.Add(b, uint32(c))) = uint32(j)
	m.StepsLeft = a - 1
	Fn15322(m, 7, 8489623, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	g = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int64)(unsafe.Add(b, uint32(d))) = base.I64_extend_i32_s(l1)
	g = d + 8
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn16371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, f, g, d, h, i, k, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = e - f + 2147418112
	if uint32(l1) < uint32(g) {
		goto c
	}
	d = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	h = f + (d - e)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = 10
	k = base.I32_div_u_s(d*9, i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h - l + i
	m.StepsLeft = b - 1
	Fn16372(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto b
c:
	d = l1
	goto d
e:
	m.StepsLeft = b
	return
}
func Fn16428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, d, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) <= uint32(e+l2) {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		h = g | 8
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(h)
		d = f - e
	} else {
		d = l2
	}
	if d == 0 {
		m.StepsLeft = b
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	k = Fn15507(m, i, l1, d, j, 10056)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return 0
	}
	if k != 0 {
		m.StepsLeft = b
		return -1
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n + d
	m.StepsLeft = b
	return d
}
func Fn16437(m *base.Module, l0 int32) int32 {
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
	l = Fn1429(m, k+16)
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
	c = Fn3165(m, o+16, 8763226, 18, g, g)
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
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(r+s*12))) = c
	d = c
a:
	m.StepsLeft = b
	return d
c:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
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
func Fn16472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4574(m, l0, 10470, b+4)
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
	Fn4574(m, l0, 10471, b+12)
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
func Fn16667(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16680(m *base.Module, l0 int32, l1 int32) {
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
c:
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn16693(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	j = Fn507(m, i, 8519388, 0)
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
func Fn16701(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16706(m *base.Module, l0 int32, l1 int32) {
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
	Fn16651(m, f, l1)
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn16717(m *base.Module, l0 int32, l1 int32) {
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
c:
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn16744(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16761(m *base.Module, l0 int32, l1 int32) {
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
c:
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn16771(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16773(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16777(m *base.Module, l0 int32, l1 int32) {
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
c:
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn16797(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16802(m *base.Module, l0 int32, l1 int32) {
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
	Fn16673(m, l0, l1, k, 0, c, 1, f)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	i = *(*int32)(unsafe.Add(b, _consts[154]))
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
func Fn16807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16692(m, l1, l0, 0, b)
	d = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn4557(m, l2, b)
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
func Fn16826(m *base.Module, l0 int32, l1 int32) {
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
c:
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn16845(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn16651(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn16849(m *base.Module, l0 int32, l1 int32) {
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
	Fn16684(m, l1, f)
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn16851(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[11]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4475(m, f, 8454132, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[154]))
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
func Fn16860(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[154]))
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
func Fn16870(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16885(m *base.Module, l0 int32, l1 int32) {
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
	Fn16651(m, o, l1)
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
	e = *(*int32)(unsafe.Add(b, _consts[11]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = a - 1
	Fn4475(m, f, 8454132, f)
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
	l = *(*int32)(unsafe.Add(b, _consts[154]))
	if k == l {
		goto f
	}
	goto h
d:
	h = g + 20
	goto e
}
func Fn16893(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[154]))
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
func Fn16932(m *base.Module, l0 int32, l1 int32) {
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
c:
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn16933(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn17657(m, h+o, i+o, n)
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
	Fn671(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4475(m, k, 8454132, k)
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
	v = *(*int32)(unsafe.Add(a, _consts[154]))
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
func Fn16941(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16954(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[11]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4475(m, f, 8454132, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[154]))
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
func Fn16958(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn16977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn16971(m, 13454520, e, a+16, a)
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
	Fn4652(m, a)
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
func Fn16988(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn17011(m, l1)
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[156]))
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
	R = Fn17524(m, d)
	a = m.M
	b = m.StepsLeft
	if R != -1 {
		goto c
	}
	S = m.G0
	j = S - 16
	m.G0 = j
	m.StepsLeft = b - 1
	s = Fn17512(m, d, j+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	t = -1
	if s == t {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[40]))
	U = m.G0
	k = U - 96
	m.G0 = k
	m.StepsLeft = b - 1
	u = Fn17503(m, s, 1, T, k+32)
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
	Q = Fn17497(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[41])) = 44
	w = t
	goto o
q:
	v = -1
	goto n
m:
	*(*int32)(unsafe.Add(a, _consts[41])) = u
	goto q
}
func Fn17024(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, d, g, h, i int32
	f = m.G0
	b = f - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, _consts[157]))
	if e != 0 {
		goto a
	}
	d = 0
b:
	g = *(*int32)(unsafe.Add(c, _consts[158]))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8514042, b)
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
	Fn17415(m, 0, 2, 8906819, b+16)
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
func Fn17028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, q, r, H, s, t, u, c, v, I, J, i, j, K, w int32
	var k, x, g, h, L, y, N, O, z, l, A, n, d, B, C, P int32
	var D, E, F, e, Q, R, o, p int32
	_ = I
	G = *(*int32)(unsafe.Add(a, _consts[159]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4506(m, 13434296, l0, l1)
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
	c = *(*int32)(unsafe.Add(a, _consts[160]))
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
	O = Fn17657(m, h+16, c+16, y)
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
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(p)
	*(*int32)(unsafe.Add(a, _consts[159])) = o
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
	I = Fn4490(m, c)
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
func Fn17132(m *base.Module, l0 int32) {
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
	Fn4475(m, c, 8716327, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = c
e:
	m.StepsLeft = a - 1
	Fn4652(m, e)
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
	o = Fn17105(m, l0, n, 1)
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
func Fn17221(m *base.Module, l0 int32) int32 {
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
	g = Fn4538(m, c)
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
func Fn17253(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn710(m, e, 8802259, b)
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
func Fn17255(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn710(m, e, 8802259, b)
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
func Fn17256(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn710(m, e, 8802259, b)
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
func Fn17274(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[111]))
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
	i = Fn4544(m, 13455216, d, c)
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
	Fn17682(m, d)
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
func Fn17467(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h int32
	m.StepsLeft = a - 1
	c = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, _consts[163]))
	f = *(*int32)(unsafe.Add(b, _consts[164]))
	if uint32(8388608-(d+f)) <= uint32(c) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[165])) = uint8(g)
		m.StepsLeft = a
		return
	}
	if c != 0 {
		base.MemoryCopy(m, d+21844464, l0, c)
	} else {
	}
	e = c + d
	h = 10
	*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[166]))) = uint8(h)
	*(*int32)(unsafe.Add(b, _consts[163])) = e + 1
	m.StepsLeft = a
	return
}
func Fn17487(m *base.Module, l0 int32) int32 {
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
		h = Fn17498(m, 0, 1000, b+8)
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
func Fn17488(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn17498(m, k, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[41])) = d
		f = -1
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
		g = *(*int64)(unsafe.Add(a, uint32(c)+8))
		h = 1000000000
		i = base.I64_div_u_s(g, h)
		*(*int64)(unsafe.Add(a, uint32(l1))) = i
		l = g - i*h
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(l)
		f = e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn17518(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn17512(m, l0, c+12, 30233116, 30233120, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[41])) = 44
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[40]))
		m.StepsLeft = a - 1
		i = Fn17507(m, d, h, l1)
		b = m.M
		a = m.StepsLeft
		f = i
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn17532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[41])) = 58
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
			*(*int32)(unsafe.Add(c, _consts[41])) = e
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
func Fn17551(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[41])) = 61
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 12191126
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
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[167]))))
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
func Fn17612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[41])) = 28
		d = e
	} else {
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
		m.StepsLeft = a - 1
		f = Fn17502(m, l0, l1, l2, b+12)
		c = m.M
		a = m.StepsLeft
		if f != 0 {
			*(*int32)(unsafe.Add(c, _consts[41])) = f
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
func Fn17667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, l, n, c, i, d, o, j, k int32
	e = *(*int32)(unsafe.Add(b, _consts[168]))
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
	l = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[169]))))
	n = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	c = Fn17571(m, l+12189400, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn17670(m, c)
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
	f = 30233424
	*(*int32)(unsafe.Add(b, _consts[168])) = f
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
func Fn17679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn17662(m, c, base.I32_extend8_s(t))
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
func Fn17683(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn17681(m, b)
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
func Fn17690(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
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
func Fn17694(m *base.Module, l0 int32, l1 int32) {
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
func Fn17703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, o, e, f, k, p, g, q, l, r, n, s, t, h, u int32
	var d, v, w, c int32
	_ = v
	i = l1 + l3
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(j) <= 255 {
		goto c
	}
	e = 0
d:
	if e != 0 {
		c = e
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn8484(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if k == 0 {
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn11510(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1+l2)))
	if uint32(l) <= 255 {
		goto e
	}
	n = 0
f:
	if n == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	h = Fn8490(m, g, k, 65536, 420)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	v = base.B2i32(uint32(d) <= 255)
	if uint32(d) <= 255 {
		goto i
	}
j:
	if uint32(d) <= 255 {
		c = h
		goto a
	}
	m.StepsLeft = a - 1
	Fn6728(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = 0
a:
	m.StepsLeft = a
	return c
c:
	o = *(*int32)(unsafe.Add(b, uint32(j<<3)+uint32(_consts[98])))
	e = o
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	r = *(*int32)(unsafe.Add(b, uint32(l<<3)+uint32(_consts[98])))
	n = r
	goto f
g:
	m.StepsLeft = a - 1
	s = Fn11528(m, 0, g, 4003)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = f
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[98]))) = h
	goto j
}
func Fn17709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, l, h, i, d, j, n, o, e, p, q, r, s, k int32
	var t, u, v int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		goto b
	}
	c = l1
	g = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn17663(m, 8684199, g)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto e
	}
	h = c + 20
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		c = h
		g = i
		goto d
	}
b:
	d = 0
f:
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if uint32(j) <= 2 {
		goto g
	}
	e = 0
h:
	if e != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 104, k, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	u = Fn8878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
e:
	d = c
	goto f
g:
	n = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[170])))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	e = o
	goto h
i:
	m.StepsLeft = a - 1
	p = Fn6695(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	goto j
a:
	m.StepsLeft = a
	return 0
}
func Fn17730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, e, c, k, f, l, g, h, i, n int32
	if l0 != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a - 1
	c = Fn11706(m, 28, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11710(m, i, 8986334, i)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	if l0 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = j
f:
	e = d
	goto c
e:
	d = 0
	goto f
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = l2 - 1454
	if uint32(f) <= 2 {
		goto g
	}
	g = 0
h:
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	m.StepsLeft = a
	return c
g:
	l = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[171])))
	g = l
	goto h
}
func Fn17759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, b, f, g, h, i, j, c, k int32
	if l3 != 0 {
		goto b
	}
	if l4&l14 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, l7)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, c, c)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	g = Fn10787(m, l0, l1, l2, l13, l12, l11, l10, l5, l6, l9, l8)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
}
func Fn17761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, c, j, k, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6596(m, d, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6569(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6391(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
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
	Fn11703(m, 8986334, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, l3, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn17769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, i, d, j, k, l, g, n, o, p, e int32
	f = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	d = Fn7380(m, c+12, l1, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != l2 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn8203(m, d, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8196(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	e = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8196(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn17774(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn710(m, e, 8802259, b)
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
func Fn17800(m *base.Module, l0 int32, l1 float32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[173]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn710(m, 1, 8802259, c)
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
	l = Fn13894(m, k, l2, l1, float32(0))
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
func Fn17814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	if l1 == 11980836 {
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
	if l1 == 11980836 {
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
func Fn17818(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn710(m, e, 8593979, a)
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
	Fn14707(m, l1, i-56, l2, 5, a+8)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17823(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8602785, c)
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
	Fn4475(m, e, 8736447, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17824(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn14908(m, e-4168)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[141]))
	c = d + 8
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[174])) = k
	*(*int32)(unsafe.Add(a, _consts[175])) = 1
	o = *(*int32)(unsafe.Add(a, uint32(e-4152)))
	m.StepsLeft = b - 1
	Fn3004(m, o, l2, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[175])) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[174])) = r
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	goto e
}
func Fn17830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if h == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d-l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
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
	Fn4475(m, 0, 8716299, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn17835(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, d, c, k, l, n int32
	var o, e int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(f)+16)))
	if 0 <= g {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+8))
	d = j
b:
	if d != 0 {
		goto c
	}
	e = 0
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if k&144 != 0 {
		goto e
	}
	n = 4
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(n)
	*(*int64)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	h = Fn15468(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto b
	}
f:
	m.StepsLeft = a
	return
c:
	o = *(*int64)(unsafe.Add(b, uint32(d)))
	e = o
	goto d
e:
	m.StepsLeft = a - 1
	Fn15387(m, c, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
}
func Fn17839(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn17840(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn17841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = l5
	goto d
}
func Fn17844(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn671(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4475(m, e, 8454132, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn17850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn17512(m, l0, g+12, 30233116, 30233120, 1)
	a = m.M
	d = m.StepsLeft
	j = -1
	if i == j {
		*(*int32)(unsafe.Add(a, _consts[41])) = 44
		o = j
	} else {
		w = *(*int32)(unsafe.Add(a, _consts[40]))
		x = m.G0
		b = x + -64
		m.G0 = b
		k = -1
		m.StepsLeft = d - 1
		l = Fn17503(m, i, (l2^k)&1, w, b)
		a = m.M
		d = m.StepsLeft
		if l != 0 {
			*(*int32)(unsafe.Add(a, _consts[41])) = l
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
				z = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[176])))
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
func Fn17907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l, n int32
	_, _ = g, i
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	d = c + 12
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn8446(m, l2, 8816156, 5, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8452(m, 8583711, k, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a - 1
	g = Fn8446(m, l2, 8815173, 4, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
