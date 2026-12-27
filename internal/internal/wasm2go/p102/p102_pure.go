package p102

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p96"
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
			h = Fn18600(m, e, g)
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
		o = Fn18597(m, i)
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
			h = Fn18600(m, e, g)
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
		k = Fn18597(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
	}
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
	l = Fn5014(m, e)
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
	j = Fn4964(m, e)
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
	o = 13593540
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
	Fn4505(m, f, 8630876, f)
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
	c = Fn4996(m)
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8993472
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
	Fn4505(m, e, 8703483, e)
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
	e = Fn5015(m, i, d*12)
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
	Fn4505(m, f, 8657258, f)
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
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		d = 8790864
		goto a
	}
	if c&1 != 0 {
		d = 8794793
		goto a
	}
	if c&268435456 != 0 {
		d = 8792870
		goto a
	}
	f = 0
	if c&64 == f {
		g = f
		goto b
	}
	d = 8791069
a:
	i = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	*(*int32)(unsafe.Add(e, uint32(b))) = i
	m.StepsLeft = a - 1
	j = Fn4482(m, 0, d, b)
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
	d = 8472813
a:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	k = Fn4482(m, 0, 8791854, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	f = k
	goto b
d:
	d = 8447362
	goto a
e:
	d = 8707150
	goto a
f:
	d = 8588019
	goto a
g:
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
	j = *(*int32)(unsafe.Add(b, _consts[4]))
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
	n = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4536(m, c, l1, n)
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
	i = *(*int32)(unsafe.Add(b, _consts[4]))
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
func Fn290(m *base.Module, l0 int32) int32 {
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
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5])))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5]))) = g
	e = d
b:
	*(*int64)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn4501(m, 1, 8395185, 0)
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
	c = Fn18597(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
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
	z = Fn18562(m, d+16)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(z != 0)
d:
	if f != 0 {
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 8635389, 3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	m.StepsLeft = a
	return
e:
	G = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 8587761, 2)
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
	F = Fn18562(m, c+16)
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
	u = Fn4731(m, d+16, j, 8641412, j)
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
	w = Fn4731(m, d+16, k, 8489871, k)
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
	y = Fn4731(m, d+16, n, 8577097, n)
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
	A = Fn4731(m, c+16, p, 8641412, p)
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
	C = Fn4731(m, c+16, q, 8489871, q)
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
	E = Fn4731(m, c+16, s, 8577097, s)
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
func Fn368(m *base.Module, l0 int32, l1 int32) {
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
	d = 8473262
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4501(m, 16, 8794695, c)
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
	d = 8447944
	goto b
e:
	d = 8707302
	goto b
f:
	d = 8589963
	goto b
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
	G = *(*int32)(unsafe.Add(b, _consts[7]))
	if G == 0 {
		g = d
		goto a
	}
	h = l0
	i = 8997536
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
	x = Fn3232(m)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto i
	}
	k = 8778124
j:
	m.StepsLeft = a - 1
	H = Fn18585(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn4802(m, 8997536, 24, k, H, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, _consts[8]))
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
	P = Fn18572(m, f+16, c+16, C)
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
	Fn4966(m, c)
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
	J = Fn4520(m, c)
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
func Fn505(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, h, i, j, f, k int32
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	if c == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = d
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
	Fn4665(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4404(m, c)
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
func Fn515(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	if f != d {
		goto c
	}
	h = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	e = Fn798(m, h, q, s, 0, c)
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
	w = Fn4695(m, e, 0)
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
	Fn671(m)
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
	o = Fn4753(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto h
	}
	g = 13595204
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
	goto d
h:
	g = 13595080
	goto i
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	i = v
	goto f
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
	c = Fn4481(m, 0, l2, l3)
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
	Fn4966(m, c)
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
	Fn18598(m, c)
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
	f = Fn4481(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[9]))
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
	j = Fn4707(m, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4501(m, 1, 8790958, c)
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
func Fn530(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[13]))
	if d != c {
		goto e
	}
	r = i
f:
	m.StepsLeft = a - 1
	Fn501(m, r)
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
	Fn4505(m, s, 8679225, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, l0)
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
	Fn4501(m, 16, 8558492, 0)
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
	c = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5014(m, c&-8+24)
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
		d = 13688864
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
	g = *(*int32)(unsafe.Add(a, _consts[14]))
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
		f = *(*int32)(unsafe.Add(a, _consts[14]))
		if uint32(e) < uint32(f) {
			g = e
		} else {
			g = f
		}
		h = g
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn667(m *base.Module, l0 int32) int32 {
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
		f = 8599186
		goto a
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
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
	f = 8641412
	goto a
d:
	return 8654103
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	return j + 16
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, k, l, f, n, g, h int32
	i = *(*int32)(unsafe.Add(b, _consts[7]))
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
	i = *(*int32)(unsafe.Add(b, _consts[16]))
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
func Fn818(m *base.Module, l0 int32) {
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
	g = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	h = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	d = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 1725
	m.StepsLeft = a - 1
	j = Fn4572(m, 13596132, d, c)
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
	Fn18598(m, d)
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
	d = Fn3164(m, l0, 8, 0, b+12)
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
	Fn3093(m, l0, 8548909, 2, 1, 56, 8548869, 0)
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
	e = Fn3164(m, l0, d, 0, b+d)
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
	Fn3093(m, l0, 8548909, 2, 1, 56, 8548869, 0)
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
	t = Fn18447(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn18585(m, t)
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
	v = 8523133
	if (l1^v)&3 != 0 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(W)
	if W == 0 {
		goto n
	}
	X = 1
	w = l1 + X
	j = l2 - X
	x = 0
	au = 8523134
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
	s = Fn18447(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	N = Fn18585(m, s)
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
	ar = Fn5023(m, R)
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
	R = 8523133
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
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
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
	av = 8523135
	if 0|base.B2i32(k == z) != z {
		c = k
		f = av
		d = y
		i = base.B2i32(k != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[20])))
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
	aw = 8523136
	if 1|base.B2i32(l == B) != B {
		c = l
		f = aw
		d = A
		i = base.B2i32(l != B)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[21])))
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(ac)
	if ac == 0 {
		e = l
		g = A
		goto a
	}
	ad = 4
	ae = l2 - ad
	c = ae
	f = 8523137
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
	g = Fn4536(m, h, 8675205, 27)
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
	i = 8555244
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn4505(m, 0, 8560342, d)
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
	Fn4966(m, b)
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
		e = 9060912
	} else {
		e = 9060880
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
func Fn886(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, d, i, j, k, f, l, n, o, p int32
	_ = k
	e = *(*int32)(unsafe.Add(b, _consts[22]))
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
	l = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	Fn4598(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	Fn5011(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[22])) = 0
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
	k = Fn18434(m, j+16)
	b = m.M
	a = m.StepsLeft
	goto e
a:
	m.StepsLeft = a
	return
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
	k = Fn5023(m, j)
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
	Fn4966(m, d)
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
func Fn974(m *base.Module, l0 int32) int64 {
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
func Fn1046(m *base.Module, l0 int32) {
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
func Fn1063(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4420(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn4568(m, f)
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
	j = Fn4579(m, d, 8660432, 13, c)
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
	n = Fn4579(m, d, 8667785, 8, c)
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn1101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, i, f, j, k, l, g int32
	d = *(*int32)(unsafe.Add(b, _consts[23]))
	if d != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[23])) = e
	c = *(*int32)(unsafe.Add(b, _consts[24]))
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
	Fn4665(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[24])) = g
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	Fn4966(m, d)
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
	Fn4404(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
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
	d = *(*int32)(unsafe.Add(a, _consts[25]))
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
	j = *(*int32)(unsafe.Add(a, _consts[7]))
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
	p = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn1259(m *base.Module, l0 int32) {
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
	l = Fn980(m, g)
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
	Fn1253(m, l0)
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
	Fn978(m, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn1138(m, j)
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
	Fn1258(m, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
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
	o = Fn5047(m, d, g, 0)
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
	c = Fn5022(m, 1, 44)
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
	h = Fn5014(m, d)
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
	w = *(*int32)(unsafe.Add(b, _consts[28]))
	if w == l {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[29]))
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
	y = *(*int32)(unsafe.Add(b, _consts[30]))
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
	c = Fn18585(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5014(m, c&-8+24)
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
	Fn4966(m, e)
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
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto o
	}
	goto l
n:
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
o:
	m.StepsLeft = a
	return 0
}
func Fn1522(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn1698(m, 9616356)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9616356
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	d = Fn4536(m, i+44, 8648484, 8)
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
	Fn4399(m, c, l0)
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
	p = *(*int32)(unsafe.Add(b, _consts[31]))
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
	D = Fn4405(m, p, l1)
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
	d = Fn4408(m, c)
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
func Fn1933(m *base.Module, l0 int32) {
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
			Fn18598(m, d)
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
				Fn18598(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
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
	Fn4966(m, d)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4966(m, e)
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
	j = Fn4535(m, i+44, 8517694, 17)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = 0
	m.StepsLeft = a - 1
	Fn3240(m, j, l0+8, l, c, d, d, d, d)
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
	Fn4682(m, c)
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
	g = Fn4597(m, f, base.I32_rotl(l0, int32(29)))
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
	Fn4598(m, d)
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
	Fn4966(m, e)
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
	Fn18598(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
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
	Fn4682(m, l0+16)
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
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	g = Fn507(m, f, 8535482, 0)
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
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(c) <= 4 {
		goto c
	}
	h = 8548805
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
	o = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[34])))
	h = o
	goto d
}
func Fn2040(m *base.Module, l0 int32) int32 {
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
	c = Fn5014(m, (D-int32(uint32(E^-1)>>30)&1)<<4+104)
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
	Fn4391(m, h, l0)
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
func Fn2092(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4536(m, l1, 8421892, 4)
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
	x = Fn4695(m, f, 0)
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
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn2361(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	f = Fn2362(m, e, (i*l1+3)&-4)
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
	g = Fn2368(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	m.StepsLeft = a - 1
	l = Fn2369(m, g, l1)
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
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) {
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
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn2358(m, f, g)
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
	o = Fn2360(m, n)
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
	e = Fn2357(m, g)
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
func Fn2653(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn2684(m, 8778379, 1, l1)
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
	e = Fn2655(m, l0+4, l1)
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
	q = Fn2684(m, 8778297, 1, l1)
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
	l = Fn2654(m, k, l1)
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
	i = Fn2684(m, g, h, l1)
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
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn2606(m, d, i, c)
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
func Fn2658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = 10556816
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
	u = Fn2631(m, l0, 7)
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
	v = Fn2631(m, l0, 8)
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
	s = Fn2631(m, l0, 6)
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
	r = 10556560
	x = 10
	goto i
g:
	g = f
	w = 8
	o = 10565632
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
func Fn2667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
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
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn5047(m, l2, f, 0)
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
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn5014(m, c&-8+24)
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
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn5014(m, c&-8+24)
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
func Fn2696(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn5014(m, h&-8+24)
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
	w = Fn18478(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	y = Fn18478(m, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn851(m, c+1)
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
func Fn2709(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4683(m, c+8)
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
	n = *(*int32)(unsafe.Add(b, _consts[9]))
	if n != 0 {
		goto g
	}
	d = 0
h:
	e = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn4682(m, l1)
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
func Fn2809(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3170(m, l0, l1, 511, 0)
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
	k = Fn18569(m, l1, 0, 10)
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
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn3161(m, l1, c, l)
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
	t = *(*int32)(unsafe.Add(b, uint32((s^e)&255<<2)+uint32(_consts[35])))
	o = 1
	e = t ^ int32(uint32(e)>>8)
	g = g + o
	h = h - o
	goto e
}
func Fn2892(m *base.Module, l0 int32, l1 int32) {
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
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
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	d = *(*int32)(unsafe.Add(a, _consts[36]))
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
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn18536(m, l0)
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
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn1311(m, c+15, 1)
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
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn4695(m, l0, 0)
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
func Fn2970(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8680388
	*(*int32)(unsafe.Add(b, uint32(c))) = 8427944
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
	f = Fn326(m, 8614925, 13)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto b
	}
	g = 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = 8601079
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
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	g = Fn18422(m, l1, d+12, 30490332, 30490336, 1)
	b = m.M
	a = m.StepsLeft
	if g == -1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	e = Fn18417(m, g, t, 67117060)
	b = m.M
	a = m.StepsLeft
	if e == -1 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn18418(m, e)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		f = h
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn18407(m, e)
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
	i = Fn3153(m, 10604420, c, 0, l2)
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
	Fn18598(m, x)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn18598(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn18407(m, w)
	b = m.M
	a = m.StepsLeft
b:
	j = 0
i:
	m.StepsLeft = a
	return j
d:
	k = 9638352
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
func Fn3083(m *base.Module, l0 int32) {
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
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4966(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4966(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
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
	Fn18598(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn3099(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn799(m, h, i, 8473968, 6, 1, 0)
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
func Fn3100(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[43]))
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
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[43])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4682(m, c+8)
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
	Fn4682(m, c+8)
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
	Fn3197(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto i
}
func Fn3145(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn18364(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn18585(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5014(m, c&-8+24)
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
	base.MemoryCopy(m, f, e, c)
	goto d
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn3166(m, l0, l1, l2)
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
	Fn3093(m, l0, d, 8, d, 13, 8679465, d)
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
	k = Fn3158(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
	goto e
}
func Fn3187(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn18469(m, g)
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
	k = *(*int32)(unsafe.Add(b, _consts[44]))
	if k == 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	u = Fn4571(m, l, l0, c)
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
	Fn3188(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, _consts[44]))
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
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn3190(m, l0, c+12, f)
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
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn3238(m, b, d)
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
func Fn3253(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(c, _consts[9]))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	d = l1 & 15
	if d == 6 {
		goto d
	}
	e = 8710855
e:
	if d == 5 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a - 1
	Fn3252(m, l1, f, b)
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
	Fn529(m, 8617191, 0)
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
	e = 8710801
	goto e
f:
	f = 8710877
	goto g
}
func Fn3288(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3289(m, l1)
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
	l = *(*int32)(unsafe.Add(b, _consts[9]))
	if l != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn4585(m, l0, l1, 13689280)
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
	Fn4600(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn3308(m, l0, l1, l2, l3, d+12)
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
	Fn4665(m, c)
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
	Fn4681(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3327(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, k, l, i, d, c, n, e, o, f, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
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
	k = Fn3328(m, l0, h)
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
	g = *(*int32)(unsafe.Add(b, _consts[7]))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	if p != 1 {
		d = g
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3328(m, g, f)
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
func Fn3354(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4717(m, l0+n, e, h)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13689280
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3305(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13689280
	goto e
}
func Fn3363(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3362(m, l0, l1, d, c)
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
func Fn3364(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3362(m, l0, l1, d, c)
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
func Fn3365(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3362(m, l0, l1, d, c)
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
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3367(m, l0, l1, d, c)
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
func Fn3369(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3367(m, l0, l1, d, c)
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
func Fn3370(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3367(m, l0, l1, d, c)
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
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3380(m, l0, l1, d, c)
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
func Fn3382(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3380(m, l0, l1, d, c)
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
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3384(m, l0, l1, d, c)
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
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3384(m, l0, l1, d, c)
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
func Fn3389(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3388(m, l0, l1, d, c)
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
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3388(m, l0, l1, d, c)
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
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4714(m, l0+n, e, h)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13689280
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3305(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13689280
	goto e
}
func Fn3411(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4720(m, l0+n, e, h)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13689280
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3305(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13689280
	goto e
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3599(m, l0+g, f, c, l1, l0)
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
	Fn3305(m, d, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 13689280
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
}
func Fn3620(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3621(m, l0, l1)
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
func Fn3626(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3627(m, l0, l1)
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
func Fn3696(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3694(m, l0, l1)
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
	Fn4681(m, j)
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
func Fn3802(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4681(m, n)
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
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn3261(m, h, l2)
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
	Fn4681(m, o)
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
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn4013(m, l0, l1, e, c)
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
func Fn4098(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[46]))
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
	R = Fn18572(m, f+16, d+16, z)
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
	aa = Fn4796(m, o, i, u)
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
	C = *(*int32)(unsafe.Add(a, _consts[46]))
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
	X = Fn18572(m, h+16, c+16, G)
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
	Fn688(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto m
n:
	m.StepsLeft = b - 1
	S = Fn4520(m, c)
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
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[7])) = i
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
func Fn4162(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[9])) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+68))
	q = base.I32_div_s(l1-p, int32(28))
	m.StepsLeft = b - 1
	r = Fn4115(m, l0, l1, n, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return r
a:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if g != 1 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)+68))
		e = 28
		m.StepsLeft = b
		return k + d*e + e
	}
	m.StepsLeft = b - 1
	h = Fn3328(m, l0, l1)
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
func Fn4171(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if k != 1 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn3328(m, l0, e)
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
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4737(m, l0+n, e, h)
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
	Fn3305(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 13689280
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3305(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 13689280
	goto e
}
func Fn4241(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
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
	k = Fn3328(m, l0, d)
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
func Fn4242(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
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
	k = Fn3328(m, l0, d)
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
func Fn4257(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn18572(m, e+16, c+16, q)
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
func Fn4267(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4600(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn4287(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4288(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4362(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4364(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4402(m *base.Module) {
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
func Fn4405(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4490(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	g = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	Fn18384(m, g, -1)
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
	Fn18450(m, -1)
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
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn18562(m, l1+16)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(u != 0)
b:
	v = 13688748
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
	n = Fn4964(m, 65536)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	z = 13688744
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
	C = Fn18398(m, 12303048, c)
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
	p = Fn4731(m, l1+16, i, 8641412, i)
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
	r = Fn4731(m, l1+16, j, 8489871, j)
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
	t = Fn4731(m, l1+16, l, 8577097, l)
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
func Fn4533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, e, g int32
	m.StepsLeft = a - 1
	b = Fn5017(m, 1, l1, l3&-8+24)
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
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn4536(m, l0, c, l2)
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
	k = Fn5014(m, e)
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(o)
	d = d + 1
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	j = q
	goto g
h:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn4549(m *base.Module, l0 int32) {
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
	k = Fn5014(m, c<<4|8)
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
	g = Fn4964(m, c<<4|8)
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
	i = Fn4999(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto b
}
func Fn4555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var k, l, n, a, d, e, o, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, _consts[71]))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(c, _consts[72]))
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
func Fn4651(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4540(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	l = Fn4572(m, e, k, c)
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
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn4995(m)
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10630224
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
	k = Fn4564(m, f-48, 0)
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
func Fn4656(m *base.Module, l0 int32) {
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
	Fn4601(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4598(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4395(m, l0)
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
	Fn4631(m, k<<3, c|1, 0)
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
func Fn4661(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn4682(m *base.Module, l0 int32) {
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
	Fn4665(m, g)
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
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[73])))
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
func Fn4753(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn4818(m, l2)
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
func Fn4851(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn4880(m *base.Module, l0 int32) int32 {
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
	l = Fn4870(m, b)
	c = m.M
	a = m.StepsLeft
	if l != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	n = Fn4869(m, b)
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
func Fn4881(m *base.Module, l0 int32) int32 {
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
									p = Fn4881(m, o)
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
func Fn4889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, e, f, g, j, b int32
	h = *(*int32)(unsafe.Add(c, _consts[74]))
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
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[70]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[70]))))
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
	t = *(*int32)(unsafe.Add(b, uint32((l0-1)&65535<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	m.StepsLeft = a - 1
	Fn4501(m, 64, 8652846, c)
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
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4850(m, e, j)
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
	o = Fn4867(m, l0, 51, c+8, g)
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
	l = Fn4867(m, l0, 52, e, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn4950(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(b, _consts[54]))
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
func Fn5006(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, e, f, o, p, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[76]))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j != 0 {
		goto a
	}
	e = l0 + 4095
	m.StepsLeft = a - 1
	f = Fn5007(m, c, int32(uint32(e)>>12))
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
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn4964(m, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[76]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4961(m, h, 8905009, c)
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
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn5015(m, l0, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[76]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4961(m, h, 8905009, c)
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
func Fn5020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn5021(m, l0, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[76]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4961(m, h, 8905009, c)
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
func Fn5024(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn5014(m, e)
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
	h = *(*int32)(unsafe.Add(b, _consts[76]))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4961(m, i, 8916050, c)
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
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[76]))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+164)))
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+164)) = uint8(e)
	m.StepsLeft = a - 1
	f = Fn5017(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, _consts[76]))
	*(*uint8)(unsafe.Add(b, uint32(h)+164)) = uint8(d)
	m.StepsLeft = a
	return f
}
func Fn5063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5106(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, d, i, j, e, f int32
	g = *(*int32)(unsafe.Add(c, _consts[77]))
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
	d = Fn5092(m, b)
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
	Fn5096(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5202(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(c, _consts[78]))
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
func Fn5213(m *base.Module, l0 int32, l1 int32) int32 {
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
	aL = Fn18578(m, ah, l1)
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
	aT = Fn18578(m, aF, l1)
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
	a2 = Fn5061(m, l1, 8432188)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		j = i
		goto a
	}
	j = 13188144
	goto a
x:
	m.StepsLeft = b - 1
	a0 = Fn5061(m, l1, 8545993)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	a1 = Fn5061(m, l1, 8479303)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		j = i
		goto a
	}
	n = 13188064
	goto e
y:
	m.StepsLeft = b - 1
	aZ = Fn5061(m, l1, 8448702)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		j = i
		goto a
	}
	n = 13187904
	goto e
z:
	m.StepsLeft = b - 1
	aY = Fn5061(m, l1, 8444727)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		j = i
		goto a
	}
	n = 13187824
	goto e
F:
	n = 13187984
	goto e
}
func Fn5228(m *base.Module, l0 int32, l1 int32) int32 {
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
	aN = Fn18578(m, ah, l1)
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
	aU = Fn18578(m, aH, l1)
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
func Fn5267(m *base.Module, l0 int32, l1 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 2862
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
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn18410(m, p, c+8, 1, c+4)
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
	t = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[79])))
	l = t
	goto j
}
func Fn5301(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[80]))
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
	Fn5162(m, c)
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
	Fn5281(m, d)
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
	Fn5162(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto k
}
func Fn5352(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5370(m *base.Module, l0 int32) {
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
	Fn5470(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5368(m, g, h)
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
	p = *(*int32)(unsafe.Add(b, _consts[80]))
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
	j = *(*int32)(unsafe.Add(b, _consts[80]))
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
	l = *(*int32)(unsafe.Add(b, _consts[80]))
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
	Fn5111(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5371(m *base.Module, l0 int32, l1 int32) {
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
	Fn5470(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5368(m, g, h)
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
	p = *(*int32)(unsafe.Add(b, _consts[80]))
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
	j = *(*int32)(unsafe.Add(b, _consts[80]))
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
	l = *(*int32)(unsafe.Add(b, _consts[80]))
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
	Fn5111(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn5421(m, l2, d+12)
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
	t = Fn5142(m, s, i, k, l1, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn5143(m, e, i, k, l1, t, j+12)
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
	x = *(*int32)(unsafe.Add(b, _consts[80]))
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
func Fn5420(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5465(m, l0, l1, l2, h)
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
	n = Fn5477(m, c)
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
	q = Fn5058(m, p)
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
func Fn5512(m *base.Module, l0 int32) int32 {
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
func Fn5560(m *base.Module, l0 int32) int32 {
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
func Fn5571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, e, h, i, j int32
	var d int64
	f = *(*int32)(unsafe.Add(a, _consts[77]))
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
	e = Fn5566(m, l0)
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
	i = *(*int32)(unsafe.Add(a, _consts[80]))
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
func Fn5596(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5628(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c))) = 8748282
	m.StepsLeft = a - 1
	Fn5557(m, l0, 25, 8965463, c)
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
func Fn5760(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, h, d, i, j, e int32
	var f int64
	g = *(*int32)(unsafe.Add(b, _consts[77]))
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
	Fn5520(m, d, d, d, 19, d)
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
func Fn5794(m *base.Module, l0 int32, l1 int32) {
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
func Fn5807(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5823(m *base.Module, l0 int32) int32 {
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
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn5319(m, l0, l1, l2, 0)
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
	c = Fn5806(m, d, l3)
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
	k = Fn5839(m, c, l3, l4, l5)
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
	Fn5814(m, c)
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
	Fn5301(m, d)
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
func Fn5856(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn5058(m, 8951758)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5072(m, f, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5072(m, h, 8987272)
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
	n = *(*int32)(unsafe.Add(b, _consts[80]))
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
	Fn5859(m, l0, 2, e, c, c, d, l1, c, c, c)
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
func Fn5863(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn6026(m, l1)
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
	j = Fn6025(m, l1)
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
func Fn5893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e, j, k, l, n, o, p, q, r int32
	m.StepsLeft = a - 1
	d = Fn5477(m, l1)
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
	e = Fn5542(m, i, c, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[80]))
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
	g = Fn5058(m, 8993003)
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
	Fn5520(m, o, p, q, 16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6058(m *base.Module, l0 int32) {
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
func Fn6092(m *base.Module, l0 int32) int32 {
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
func Fn6221(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4990(m)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10699328
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	m.StepsLeft = b
	return
}
func Fn6228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn5047(m, l0, e, 0)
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
func Fn6257(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6264(m *base.Module, l0 int32, l1 int32) {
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
	Fn11740(m, o, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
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
func Fn6313(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, o, h, i, d, j, k, l, f, n, e int32
	g = 0
	m.StepsLeft = a - 1
	c = Fn11720(m)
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
func Fn6348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn6344(m, a+28, 0, a+24, a+20, a+16, l2, l3)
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
func Fn6390(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn6238(m, g, l0)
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
	Fn11740(m, c, 8993003, 0)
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
func Fn6399(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[81]))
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
	f = *(*int32)(unsafe.Add(a, _consts[81]))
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
	j = Fn6282(m, E)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	m.StepsLeft = b - 1
	n = Fn6282(m, F)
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
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn6460(m, 0, l0, l1, l2, l3)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8709180)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 3, 524550, c, c)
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
	p = Fn6461(m, l0, l0, l2)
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
	n = Fn6464(m, l0, l0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto g
}
func Fn6479(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = Fn6502(m, l0, af+1)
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
func Fn6484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn6432(m, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6434(m, l4)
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
	F = Fn6453(m, d, l1, l2, l4)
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
	H = Fn6485(m, l0, d, l3)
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
	D = Fn6445(m, d, l1, l4)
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
func Fn6492(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn6501(m, l0+e, l1+e)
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
	j = Fn6501(m, l0+f, l1+f)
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
	l = Fn6501(m, l0+g, l1+g)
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
func Fn6498(m *base.Module, l0 int32) {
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
	Fn11740(m, d, 8993003, 0)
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
	Fn11740(m, l0, 8993003, 0)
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
	Fn6426(m, d, e<<2, 8993003, 0)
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
func Fn6523(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d int32
	if 15359 < l0 {
		a = 256
		goto a
	}
	if 7679 < l0 {
		a = 192
		goto a
	}
	if 3071 < l0 {
		a = 128
		goto a
	}
	if 2047 < l0 {
		a = 112
		goto a
	}
	if l0 < 1024 {
		goto b
	}
	a = 80
a:
	if l1 != -1 {
		goto c
	}
	d = a
d:
	return d
b:
	return 0
c:
	if l1 < 160 {
		goto e
	}
	b = int32(uint32(l1) >> 1)
	if uint32(b) < uint32(a) {
		goto f
	}
	c = a
g:
	d = c
	goto d
e:
	return 0
f:
	c = b
	goto g
}
func Fn6554(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn6552(m, l0, c+2)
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
	j = Fn6553(m, l0, c)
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
func Fn6630(m *base.Module, l0 int32) int32 {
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
	l = Fn6622(m, c+8, l0, 10)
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
func Fn6653(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn6642(m, c+12, e, e)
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
func Fn6654(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn18572(m, v, w, d)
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
	s = Fn18572(m, B, C, g)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		h = s
		goto b
	}
	goto c
	goto c
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn11737(m, 20, 8993003, f)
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
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn6688(m, l0, l2, c+12)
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
func Fn6795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, h, F, i, G, r, s, H, t, d, j, I, k, J, u int32
	var v, K, w, x, e, l, L, n, N, y, z, O, A, f, o, P int32
	var p, Q, B, C, R, D, S, T, E, U, g int32
	q = 1
	c = l0
	h = 8577097
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	i = Fn6282(m, F)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	r = Fn6282(m, G)
	b = m.M
	a = m.StepsLeft
	if i != r {
		t = r
		goto d
	}
	s = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H != 0 {
		c = c + s
		h = h + s
		goto c
	}
	t = i
d:
	if i-t == 0 {
		g = q
		goto a
	}
	d = l0
	j = 8641412
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	k = Fn6282(m, I)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	u = Fn6282(m, J)
	b = m.M
	a = m.StepsLeft
	if k != u {
		w = u
		goto f
	}
	v = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if K != 0 {
		d = d + v
		j = j + v
		goto e
	}
	w = k
f:
	if k-w == 0 {
		g = q
		goto a
	}
	x = 0
	e = l0
	l = 8635295
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	n = Fn6282(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	y = Fn6282(m, N)
	b = m.M
	a = m.StepsLeft
	if n != y {
		A = y
		goto h
	}
	z = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if O != 0 {
		e = e + z
		l = l + z
		goto g
	}
	A = n
h:
	if n-A == 0 {
		g = x
		goto a
	}
	f = l0
	o = 8654103
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	p = Fn6282(m, P)
	b = m.M
	a = m.StepsLeft
	Q = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	B = Fn6282(m, Q)
	b = m.M
	a = m.StepsLeft
	if p != B {
		D = B
		goto j
	}
	C = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if R != 0 {
		f = f + C
		o = o + C
		goto i
	}
	D = p
j:
	if p-D == 0 {
		g = x
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8597639)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11734(m, 14, 122, E, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
}
func Fn6797(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn6342(m, l1, 8975029, c)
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
	h = Fn6342(m, l1, 8960887, c+16)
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
func Fn6875(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, k, o, e, c, f, g, p, q, r, b, s, l, h, t, u int32
	var v, w, n, i int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == j {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	e = o
f:
	if 0 < e {
		goto g
	}
a:
	i = 0
b:
	m.StepsLeft = d
	return i
e:
	e = -1
	goto f
g:
	c = j
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = 0
	if base.B2i32(f == g)|base.B2i32(c < g) != 0 {
		b = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p <= c {
		b = 0
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+c<<2)))
	b = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = 135
	if s&l != l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == h {
		i = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t != u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v == w {
		i = b
		goto b
	}
d:
	n = c + 1
	if e != n {
		c = n
		goto h
	}
	goto a
	goto a
}
func Fn6916(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7032(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, d, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	e = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = e
	m.StepsLeft = a - 1
	g = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = g
	m.StepsLeft = a - 1
	c = Fn6253(m, 1)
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
	Fn6498(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn6498(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn6498(m, o)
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
func Fn7039(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, k, d, e, l, n, o, p, q, r, f int32
	m.StepsLeft = a - 1
	g = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	m.StepsLeft = a - 1
	i = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = i
	m.StepsLeft = a - 1
	c = Fn6253(m, 1)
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
	Fn6498(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6498(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6498(m, q)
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
func Fn7059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, ag, ah, C, ai, aj, d, e, f, ak, D, al, g, c, E int32
	var F, G, h, H, I, i, j, J, K, k, l, L, n, o, N, p int32
	var q, O, P, Q, R, S, T, U, V, am, r, W, X, s, Y, t int32
	var u, Z, v, w, aa, x, y, ab, ac, z, ad, ae, an, ao, af, ap int32
	var aq int32
	A = 0
	if l1 != 0 {
		goto d
	}
	B = A
e:
	if B == 0 {
		goto f
	}
	if l2 == 0 {
		af = A
		goto b
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	f = e - 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if ak&4 != 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(l2)))
	r = *(*int32)(unsafe.Add(b, uint32(am+f<<2)))
	W = 0
	X = 16
	s = int32(uint32(r) >> (uint(X) % 32))
	if s != 0 {
		goto i
	}
	Y = W
j:
	if s != 0 {
		goto k
	}
	t = r
l:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto m
	}
	Z = 0
n:
	if u != 0 {
		goto o
	}
	v = t
p:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto q
	}
	aa = 0
r:
	if w != 0 {
		goto s
	}
	x = v
t:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto u
	}
	ab = 0
v:
	if y != 0 {
		goto w
	}
	ac = x
x:
	z = f<<5 | base.B2i32(r != W) | Y | Z | aa | ab + base.B2i32(1 < uint32(ac))
c:
	ad = base.I32_div_s(z+7, int32(8))
	if base.B2i32(aj != 0) == 0 {
		af = ad
		goto b
	}
	ae = 1
	m.StepsLeft = a - 1
	an = Fn7060(m, l0, l1, l2, ad+ae, ae)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a
	return an
d:
	B = l0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8808770)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, C, C)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	ap = Fn7060(m, l0, l1, l2, af, 2)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a
	return ap
g:
	D = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 0 < D {
		goto y
	}
	U = d
z:
	if e != 0 {
		goto A
	}
	V = 0
B:
	z = V
	goto c
y:
	al = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = al
	c = f
	E = d
	F = D
	G = d
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto D
	}
	h = -1
E:
	H = 0
	I = 16
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	j = int32(uint32(i) >> (uint(I) % 32))
	if j != 0 {
		goto F
	}
	J = H
G:
	K = 0
	if j != 0 {
		goto H
	}
	k = i
I:
	l = int32(uint32(k) >> 8)
	if l != 0 {
		goto J
	}
	L = K
K:
	if l != 0 {
		goto L
	}
	n = k
M:
	o = int32(uint32(n) >> 4)
	if o != 0 {
		goto N
	}
	N = 0
O:
	if o != 0 {
		goto P
	}
	p = n
Q:
	q = int32(uint32(p) >> 2)
	if q != 0 {
		goto R
	}
	O = 0
S:
	if q != 0 {
		goto T
	}
	P = p
U:
	if c != 0 {
		goto V
	}
	Q = J | base.B2i32(i != K) | L | N | O + base.B2i32(1 < uint32(P))
W:
	R = (h^-1)&32 + E + Q
	S = 1
	T = F - S
	if T != 0 {
		g = g + 4
		c = c - S
		E = R
		F = T
		G = h
		goto C
	}
	U = R
	goto z
D:
	h = G
	goto E
F:
	J = I
	goto G
H:
	k = j
	goto I
J:
	L = 8
	goto K
L:
	n = l
	goto M
N:
	N = 4
	goto O
P:
	p = o
	goto Q
R:
	O = 2
	goto S
T:
	P = q
	goto U
V:
	Q = H
	goto W
A:
	V = U
	goto B
h:
	z = 0
	goto c
i:
	Y = X
	goto j
k:
	t = s
	goto l
m:
	Z = 8
	goto n
o:
	v = u
	goto p
q:
	aa = 4
	goto r
s:
	x = w
	goto t
u:
	ab = 2
	goto v
w:
	ac = y
	goto x
}
func Fn7061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aj = Fn7060(m, l0, 8415747, l1, ai, 1)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8749517)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, A, A)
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
	al = Fn7060(m, l0, 8415747, l1, l2, 2)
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
func Fn7109(m *base.Module, l0 int32) int32 {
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
	Fn6645(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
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
func Fn7113(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, f, i, j, k, l int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn11736(m, 8, 8993003, 0)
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
	Fn11740(m, d, 8993003, d)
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
	j = Fn6315(m, i)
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
	m.StepsLeft = a
	return 0
}
func Fn7125(m *base.Module, l0 int32) {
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
	Fn11740(m, d, 8993003, 0)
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
	Fn11740(m, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11740(m, i, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11740(m, k, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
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
func Fn7127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, d, k, g, e, l, h, n, i int32
	m.StepsLeft = a - 1
	c = Fn7128(m, l1, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		g = d
		goto b
	}
	h = -1
d:
	m.StepsLeft = a - 1
	Fn7125(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = h
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
b:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	m.StepsLeft = a - 1
	e = Fn6261(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < e {
		i = e
		goto e
	}
	h = e - 1
	goto d
}
func Fn7129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, d, k, g, e, l, h, n, i int32
	m.StepsLeft = a - 1
	c = Fn7128(m, l1, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		g = d
		goto b
	}
	h = -1
d:
	m.StepsLeft = a - 1
	Fn7125(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = h
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
b:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l6
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	m.StepsLeft = a - 1
	e = Fn6261(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < e {
		i = e
		goto e
	}
	h = e - 1
	goto d
}
func Fn7131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn6498(m, c)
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
	Fn6498(m, d)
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
	Fn6498(m, e)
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
func Fn7188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11740(m, c, 8993003, 0)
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
	e = Fn6298(m, l1, l2)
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
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l3
	h = 1
f:
	m.StepsLeft = a
	return h
a:
	if l1 == c {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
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
	e = Fn6298(m, l1, l2)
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
func Fn7268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, d, j, k, e, l, n, o, p, q, r, s int32
	var t, u int32
	var v, w int64
	m.StepsLeft = b - 1
	c = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if g&1 == 0 {
		e = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	d = Fn6493(m, l1+80, h, i, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn6496(m, c)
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
	m.StepsLeft = b
	return 0
b:
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l&-4 | (n&1 | 4) | 2
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l3, o, c, p, l0, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6496(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(s != 0)
}
func Fn7310(m *base.Module, l0 int32, l1 int32) {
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
	Fn7316(m, G, l1+80)
	a = m.M
	i = m.StepsLeft
	d = c + 48
	m.StepsLeft = i - 1
	Fn7314(m, d, l1, G)
	a = m.M
	i = m.StepsLeft
	m.StepsLeft = i - 1
	Fn7314(m, c, l1+40, G)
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
func Fn7364(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, j, f, g int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 32, 8993003, 0)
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
	e = Fn11737(m, d, 8993003, 0)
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
func Fn7384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8539053)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 60, 786690, g, g)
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
	j = Fn8834(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8833(m, j, l1)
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
func Fn7392(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var J, c, g, K, h, i, j, k, L, N, O, l, P, n, Q, d int32
	var o, R, p, q, r, s, S, T, U, t, V, u, W, e, v, X int32
	var w, x, y, z, Y, Z, aa, A, ab, B, ac, f, C, ad, D, E int32
	var F, G, ae, af, ag, H, ah, I, ai, ak, aj int32
	J = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		g = 0
		if c == g {
			n = g
		} else {
			K = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			if K == 0 {
				n = g
			} else {
				h = 0
				i = K
				j = c + 1
				k = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					L = i & 223
					N = (i ^ int32(uint32(L)>>2)) & 15
					O = k | base.I32_extend8_s(L)
					l = int32(int64(h<<(uint(N)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(h))>>(uint(base.I64_extend_i32_u(32-N))%64))))) ^ O*O
					P = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
					if P != 0 {
						h = l
						i = P
						j = j + 1
						k = k + 256
						continue
					}
					break
					break
				}
				n = int32(uint32(l)>>16) ^ l
			}
		}
		Q = n*23 + 8993
	} else {
		Q = 8993
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		o = 0
		if d == o {
			u = o
		} else {
			R = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if R == 0 {
				u = o
			} else {
				p = 0
				q = R
				r = d + 1
				s = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					S = q & 223
					T = (q ^ int32(uint32(S)>>2)) & 15
					U = s | base.I32_extend8_s(S)
					t = int32(int64(p<<(uint(T)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(p))>>(uint(base.I64_extend_i32_u(32-T))%64))))) ^ U*U
					V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
					if V != 0 {
						p = t
						q = V
						r = r + 1
						s = s + 256
						continue
					}
					break
					break
				}
				u = int32(uint32(t)>>16) ^ t
			}
		}
		W = u
	} else {
		W = J
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		v = 0
		if e == v {
			B = v
		} else {
			X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			if X == 0 {
				B = v
			} else {
				w = 0
				x = X
				y = e + 1
				z = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					Y = x & 223
					Z = (x ^ int32(uint32(Y)>>2)) & 15
					aa = z | base.I32_extend8_s(Y)
					A = int32(int64(w<<(uint(Z)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(w))>>(uint(base.I64_extend_i32_u(32-Z))%64))))) ^ aa*aa
					ab = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
					if ab != 0 {
						w = A
						x = ab
						y = y + 1
						z = z + 256
						continue
					}
					break
					break
				}
				B = int32(uint32(A)>>16) ^ A
			}
		}
		ac = B
	} else {
		ac = J
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		C = 0
		if f == C {
			I = C
		} else {
			ad = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
			if ad == 0 {
				I = C
			} else {
				D = 0
				E = ad
				F = f + 1
				G = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					ae = E & 223
					af = (E ^ int32(uint32(ae)>>2)) & 15
					ag = G | base.I32_extend8_s(ae)
					H = int32(int64(D<<(uint(af)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(D))>>(uint(base.I64_extend_i32_u(32-af))%64))))) ^ ag*ag
					ah = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
					if ah != 0 {
						D = H
						E = ah
						F = F + 1
						G = G + 256
						continue
					}
					break
					break
				}
				I = int32(uint32(H)>>16) ^ H
			}
		}
		ai = I
	} else {
		ai = 0
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aj = 23
	m.StepsLeft = a
	return ak ^ (ai + (ac+(Q+W)*aj)*aj)
}
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8475(m, q, 0, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
}
func Fn7463(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8516108)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 786690, e, e)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8516108)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524550, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn6253(m, 0)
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
	h = Fn7477(m, g, e)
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
	Fn6264(m, e, 3456)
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
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6544(m, c, 80, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8475(m, 0, c, c+92)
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
func Fn7676(m *base.Module, l0 int32) int32 {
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
	d = Fn7579(m, 8579078)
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
	n = Fn7576(m, l, d)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, e, 8444188)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8579078
	m.StepsLeft = a - 1
	Fn11734(m, 11, 121, 8504848, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e
	goto c
}
func Fn7766(m *base.Module, l0 int32) int32 {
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
	d = Fn7765(m, l0)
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
	o = Fn6660(m, 0, c+12, g, l)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn7793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, l, n, h, d, f, o, p, q, g, r, s, i, t, j int32
	var u, v, k, w int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn6859(m, l1)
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
	Fn6858(m, e)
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
	u = Fn6857(m, e)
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
	r = Fn6833(m, e, g, base.B2i32(d == 0))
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
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, d, k, l, n, o, f, p, q, r int32
	m.StepsLeft = a - 1
	c = Fn8428(m, l5, 0, l7, l8)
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
	k = Fn7592(m, c, d, l6, d, l5)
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
	Fn8405(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8430(m, c)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411218)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524294, e, e)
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
	n = Fn7814(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto d
}
func Fn7825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn7824(m, l1, b+12)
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
	Fn6645(m, f)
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
	l = Fn6659(m, l2, b+8, e, l0, l3, l4)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn7824(m, l1, b+12)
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
	Fn6645(m, f)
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
	n = Fn6659(m, l2, b+8, e, l0, g, g)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = n
	goto e
}
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn6253(m, 1)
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
	i = Fn6506(m, l1, l2, f)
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
	Fn6498(m, d)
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
	Fn6496(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn6253(m, 9)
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
	i = Fn6506(m, l1, l2, f)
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
	Fn6498(m, c)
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
	Fn6496(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, c, j, k, f, l, n, o, p, q, d int32
	_, _ = j, p
	e = 0
	m.StepsLeft = a - 1
	g = Fn6501(m, l1, l0)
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
	j = Fn7240(m, l4, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn7244(m, l1, l3, l2, l4)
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
	n = Fn6477(m, l1, 2)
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
	p = Fn7240(m, l4, 2, c)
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
func Fn7942(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, i, f, j, k, d, g, h int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn11737(m, 4416, 8993003, e)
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
	f = Fn8530(m)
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
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn8437(m, g, l1, c)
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
	n = Fn6326(m, e, l1, l2)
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
func Fn8014(m *base.Module, l0 int32) {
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
	c = Fn6560(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6401(m, c, 1, l0)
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
	j = Fn6561(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6401(m, j, 1, l0)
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
	p = Fn6560(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6401(m, p, 32769, c)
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
	u = Fn6561(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn6401(m, u, 32769, c)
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
func Fn8057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, f, c, i, d int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11740(m, g, 8993003, 0)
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
	c = Fn11736(m, l2, 8993003, f)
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
func Fn8063(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8391936)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8391936)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 101, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8075(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8487422)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, d, d)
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
func Fn8098(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var l, n, f, g, o, h, i, a, p, d, j, q, k, e int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = c - 1
	Fn8112(m, l)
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
		a = 13227296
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
	j = Fn8083(m, d)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 8819080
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
	a = 13227408
	goto a
f:
	a = 13227400
	goto a
r:
	a = 13227392
	goto a
e:
	a = 13227384
	goto a
q:
	a = 13227376
	goto a
o:
	a = 13227368
	goto a
m:
	a = 13227360
	goto a
k:
	a = 13227352
	goto a
i:
	a = 13227344
	goto a
h:
	a = 13227336
	goto a
p:
	a = 13227328
	goto a
n:
	a = 13227320
	goto a
l:
	a = 13227312
	goto a
j:
	a = 13227304
	goto a
s:
	m.StepsLeft = c
	return 0
}
func Fn8123(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L, c, u, N, v, q, g, O, h, w, i, x, y, P, z int32
	var Q, A, B, j, r, d, R, e, C, D, s, k, S, l, E, n int32
	var F, G, T, H, U, I, J, o, t, f, V, W, K, X int32
	_ = N
	p = 786690
	if l0 == 0 {
		f = p
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == 0 {
		f = p
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		f = p
		goto a
	}
	u = 123
	N = 13188376
	if c == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto h
	}
	g = 1
i:
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	if q != O {
		j = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, _consts[83]))
	if w < h {
		j = g
		goto b
	}
	if w <= h {
		goto j
	}
k:
	if q != 0 {
		goto l
	}
	B = -1
m:
	j = B
b:
	r = j
e:
	if r < 0 {
		f = u
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if e != 0 {
		goto n
	}
	C = 0
o:
	if C == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto q
	}
	k = 1
r:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s != S {
		o = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E < l {
		o = k
		goto c
	}
	if E <= l {
		goto s
	}
t:
	if s != 0 {
		goto u
	}
	J = -1
v:
	o = J
c:
	t = o
f:
	if 0 <= t {
		f = u
		goto a
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8607834)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	K = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, f, K, K)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
g:
	if c != 0 {
		goto w
	}
	v = 1
x:
	r = v
	goto e
w:
	v = -1
	goto x
h:
	g = -1
	goto i
j:
	i = h<<2 - 4
	x = h + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x - 1
	if y <= 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(P+i)))
	Q = *(*int32)(unsafe.Add(a, _consts[84]))
	A = *(*int32)(unsafe.Add(a, uint32(Q+i)))
	if uint32(A) < uint32(z) {
		j = g
		goto b
	}
	if uint32(A) <= uint32(z) {
		i = i - 4
		x = y
		goto y
	}
	goto k
z:
	r = 0
	goto e
l:
	B = 1
	goto m
n:
	C = d
	goto o
p:
	if d != 0 {
		goto A
	}
	D = base.B2i32(e != 0)
B:
	t = D
	goto f
A:
	D = -1
	goto B
q:
	k = -1
	goto r
s:
	n = l<<2 - 4
	F = l + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G <= 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(T+n)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(U+n)))
	if uint32(I) < uint32(H) {
		o = k
		goto c
	}
	if uint32(I) <= uint32(H) {
		n = n - 4
		F = G
		goto C
	}
	goto t
D:
	t = 0
	goto f
u:
	J = 1
	goto v
d:
	m.StepsLeft = b
	return 0
}
func Fn8125(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, i, j, d, k, l, n, o, p, q, r, s, e int32
	var t int32
	c = 0
	if l0 == c {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn6427(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn8122(m, l0, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o != 0 {
		goto f
	}
c:
	e = 1
b:
	m.StepsLeft = a - 1
	Fn6431(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402214)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786690, f, f)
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
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	p = Fn8123(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8124(m, l0, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = c
		goto b
	}
	goto c
	goto c
}
func Fn8132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, l, c, f, n, g, o, h, p, i, q, d int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	k = Fn8054(m, j)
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
	n = Fn6509(m, f, l1, c, 0, 1)
	b = m.M
	a = m.StepsLeft
	g = n
e:
	if g != -1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, h, 8453757)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 100, i, i)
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
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn6253(m, 9)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8415688)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 524291, g, g)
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
	i = Fn6506(m, l1, l2, e)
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
func Fn8143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	m.StepsLeft = b - 1
	v = Fn6515(m, k, u)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	x = Fn6515(m, l, w)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	m.StepsLeft = b - 1
	z = Fn6515(m, n, y)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto b
	}
	e = g*28 + 13231056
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
	C = Fn5178(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	m.StepsLeft = b - 1
	D = Fn6575(m, e)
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
	Fn7276(m, q)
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
	h = Fn7275(m, 0)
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
	e = d + 13231056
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
	B = Fn5113(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto l
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn8235(m, g)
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
	o = Fn8231(m, n)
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
	t = Fn8152(m, l0, l1, l2)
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
	j = Fn8234(m, i)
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
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn8235(m, g)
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
	o = Fn8231(m, n)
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
	t = Fn8152(m, l0, l1, l2)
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
	j = Fn8234(m, i)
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
func Fn8283(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, d, e, i, j, f, g int32
	m.StepsLeft = c - 1
	b = Fn11737(m, 56, 8993003, 0)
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
func Fn8318(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, e, d, h, i, f int32
	var j int64
	m.StepsLeft = c - 1
	b = Fn11736(m, 24, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*int64)(unsafe.Add(a, uint32(b))) = 962072676352
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
		d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		h = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		j = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b))) = j
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		f = 1
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn8338(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn8110(m)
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
	o = Fn8126(m, c, n)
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
	Fn8112(m, c)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8586679)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 139, f, f)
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
	g = Fn8228(m, l1, 408, c)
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
func Fn8346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, d, h, e, i, j, k, l, n, o, f, c, p, q int32
	m.StepsLeft = a - 1
	b = Fn8429(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn8447(m, l0, 8861044, l4)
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
	i = Fn8436(m, b, d, e)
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
	k = Fn8437(m, b, l3, 57)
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
	n = Fn8440(m, b, l1, l2)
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
	Fn8430(m, b)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8425(m, d)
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
func Fn8356(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn8354(m, o, p, q, s, d, d, d)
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
	w = Fn8228(m, l0, v, h)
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
func Fn8358(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, e, l, c, n, o, p, q, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(g)+72))
	m.StepsLeft = a - 1
	d = Fn8230(m, h)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8854197)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 116, e, e)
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
	p = Fn7320(m, l3, l4, l1, d+9, c, c, c, c, c, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
	goto d
}
func Fn8484(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn8481(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8852032
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 8852081
	m.StepsLeft = b - 1
	Fn11730(m, 4, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn8583(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(a))) = 8468209
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = f
	m.StepsLeft = c - 1
	h = Fn8535(m, l0, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = c
	return
}
func Fn8608(m *base.Module, l0 int32) int32 {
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
func Fn8609(m *base.Module, l0 int32) int32 {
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
func Fn8610(m *base.Module, l0 int32) int32 {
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
func Fn8611(m *base.Module, l0 int32) int32 {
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
func Fn8644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11732(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8667856)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 110, b, b)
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
	Fn11732(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8667856)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 122, c, c)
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
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6496(m, e)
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
	Fn6496(m, j)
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
func Fn8709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn7863(m, g)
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
	Fn8674(m, j)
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
	e = Fn8673(m, 0)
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
func Fn8713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, j, k, l, e, n, o, p, q, r, f int32
	m.StepsLeft = a - 1
	c = Fn6587(m, 13263028)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l2 != 20 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	k = Fn8030(m, c, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	m.StepsLeft = a - 1
	n = Fn8033(m, c+4, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn8030(m, c+16, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		f = c
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn8703(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
g:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn6420(m, 2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6624(m, d, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	goto d
e:
	e = l1
	goto f
}
func Fn8757(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn7275(m, 0)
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
	k = Fn7194(m, c+f, g+f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	if j != 13263952 {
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
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn8887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l4)))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(d+c) {
		goto d
	}
	if c != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = j + k
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	goto c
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
	Fn11733(m, 8993003, 0, 8769583)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, e, e)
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
e:
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	base.MemoryCopy(m, l0+d, i, c)
	goto f
}
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, k, d, e int32
	if uint32(l2) <= 16 {
		goto b
	}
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
	Fn11733(m, 8993003, 0, 8415619)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 109, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	k = j | 4
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(k)
	d = 0
	e = base.B2i32(l2 == d)
	if e == d {
		goto e
	}
f:
	if e == 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return 1
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if l2 == f {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, l0+32, l1, l2)
	goto f
g:
	base.MemoryCopy(m, l0, l1, l2)
	goto h
}
func Fn8910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) {
	a := m.M
	var d, e, b, f, g, h, c int32
	if base.B2i32(l5&512 == 0) == 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		e = d | 64
		*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(e)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	b = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = int32(uint32(l3) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = int32(uint32(l1) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = int32(uint32(l2) >> (uint(b) % 32))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	g = f | int32(uint32(base.I32_wrap_i64(l5))>>(uint(b)%32))&32 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(g)
	if l7 != 0 {
		if l7 == 0 {
			c = 0
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l7)+4))
			c = h
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = c
	} else {
	}
	return
}
func Fn8914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, c, k, l, n, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(d) <= uint32(l3) {
		goto a
	}
b:
	m.StepsLeft = a
	return 1
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if e != 0 {
		goto c
	}
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l2+c, l1+c, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	g = c + d
	if uint32(g) <= uint32(l3-d) {
		c = g
		goto d
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	f = 1
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, h, int32(uint32(i)>>(uint(f)%32))&f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 1
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn9048(m *base.Module, l0 int32) {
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
	Fn8529(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn8529(m, o)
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
	Fn8531(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn7015(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	Fn6756(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
	m.StepsLeft = a - 1
	Fn6408(m, c, 16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, l0+32, 16)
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
func Fn9053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	p = Fn9054(m, l0, l5)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445374)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, c, c)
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
func Fn9055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	p = Fn9054(m, l0, l5)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445374)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, c, c)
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
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, i, b, e, g, h, j, k, f int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(d, uint32(b)+15)) = uint8(c)
	*(*uint8)(unsafe.Add(d, uint32(b)+14)) = uint8(c)
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if e&2 == c {
		f = c
		goto a
	}
	g = 0
	h = 9
	if base.B2i32(e&4 == g)|base.B2i32(e&h == h) == g {
		goto b
	}
c:
	*(*int32)(unsafe.Add(d, uint32(l2))) = 0
	f = 1
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	j = Fn9150(m, l0, b+14, l2, b+15, 0)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j == 0 {
		f = c
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
		x = p ^ az ^ v ^ R
		d = 16
		b = 255
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[89]))))
		j = 24
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(j)%32)))+uint32(_consts[89]))))
		e = 8
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[89]))))
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(x&b)+uint32(_consts[89]))))
		S = aA<<(uint(d)%32) | aB<<(uint(j)%32) | aC<<(uint(e)%32) | aD
		y = 13
		z = 23
		q = ai ^ base.I32_rotl(S, y) ^ base.I32_rotl(S, z) ^ S
		*(*int32)(unsafe.Add(a, uint32(w))) = q
		ak = 4
		aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
		A = p ^ aE ^ v ^ q
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[89]))))
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(j)%32)))+uint32(_consts[89]))))
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[89]))))
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(A&b)+uint32(_consts[89]))))
		T = aF<<(uint(d)%32) | aG<<(uint(j)%32) | aH<<(uint(e)%32) | aI
		B = R ^ (base.I32_rotl(T, y) ^ base.I32_rotl(T, z)) ^ T
		*(*int32)(unsafe.Add(a, uint32(w+ak))) = B
		aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
		C = p ^ aJ ^ q ^ B
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[89]))))
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(j)%32)))+uint32(_consts[89]))))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[89]))))
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(C&b)+uint32(_consts[89]))))
		U = aK<<(uint(d)%32) | aL<<(uint(j)%32) | aM<<(uint(e)%32) | aN
		V = v ^ (base.I32_rotl(U, y) ^ base.I32_rotl(U, z)) ^ U
		*(*int32)(unsafe.Add(a, uint32(w+e))) = V
		aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
		D = q ^ aO ^ B ^ V
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[89]))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(j)%32)))+uint32(_consts[89]))))
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[89]))))
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(D&b)+uint32(_consts[89]))))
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
		an = 4614
	} else {
		an = 4626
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
		aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
		J = r ^ aT ^ H ^ X
		f = 16
		c = 255
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&c)+uint32(_consts[89]))))
		l = 24
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(l)%32)))+uint32(_consts[89]))))
		g = 8
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&c)+uint32(_consts[89]))))
		aX = int32(*(*uint8)(unsafe.Add(a, uint32(J&c)+uint32(_consts[89]))))
		Y = aU<<(uint(f)%32) | aV<<(uint(l)%32) | aW<<(uint(g)%32) | aX
		K = 13
		L = 23
		s = at ^ base.I32_rotl(Y, K) ^ base.I32_rotl(Y, L) ^ Y
		*(*int32)(unsafe.Add(a, uint32(I))) = s
		av = 4
		aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
		N = r ^ aY ^ H ^ s
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&c)+uint32(_consts[89]))))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(l)%32)))+uint32(_consts[89]))))
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&c)+uint32(_consts[89]))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N&c)+uint32(_consts[89]))))
		Z = aZ<<(uint(f)%32) | a0<<(uint(l)%32) | a1<<(uint(g)%32) | a2
		O = X ^ (base.I32_rotl(Z, K) ^ base.I32_rotl(Z, L)) ^ Z
		*(*int32)(unsafe.Add(a, uint32(I+av))) = O
		a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
		P = r ^ a3 ^ s ^ O
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&c)+uint32(_consts[89]))))
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32)))+uint32(_consts[89]))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&c)+uint32(_consts[89]))))
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(P&c)+uint32(_consts[89]))))
		aa = a4<<(uint(f)%32) | a5<<(uint(l)%32) | a6<<(uint(g)%32) | a7
		ab = H ^ (base.I32_rotl(aa, K) ^ base.I32_rotl(aa, L)) ^ aa
		*(*int32)(unsafe.Add(a, uint32(I+g))) = ab
		a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
		Q = s ^ a8 ^ O ^ ab
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&c)+uint32(_consts[89]))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(l)%32)))+uint32(_consts[89]))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&c)+uint32(_consts[89]))))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(Q&c)+uint32(_consts[89]))))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 4614
	*(*int64)(unsafe.Add(a, uint32(l0)+404)) = 0
	m.StepsLeft = h
	return 1
}
func Fn9356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9366(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn18578(m, 8585701, i)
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
	w = Fn18578(m, 8585694, o)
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
	x = Fn6712(m, f, 32)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, r, 8484810)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 104, s, s)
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
	u = Fn6712(m, d, 16)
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
func Fn9479(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn18578(m, 8637126, h)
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
	q = Fn6712(m, f, p)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8484508)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 104, l, l)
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
func Fn9489(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn18578(m, 8637126, h)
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
	q = Fn6712(m, f, p)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8484683)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 104, l, l)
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
func Fn9570(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn18578(m, 8637126, q)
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
	J = Fn18578(m, 8636566, x)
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
	H = Fn6712(m, g, v)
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
	O = Fn6712(m, k, C)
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
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, l, n, f, o, e, p, q, c, r, s, g int32
	m.StepsLeft = a - 1
	h = Fn9576(m, l0, l3)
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
	r = Fn8545(m, d, c, c, c, c)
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
	j = Fn8571(m, d)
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
	p = Fn8545(m, d, e, e, l1, e)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8401425)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, v, i, j, d, w, x, k, y, l, n, z, A, o int32
	var e, p, B, q, r, f, s, C, D, t, E, F, u int32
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
	v = Fn18578(m, 8637126, h)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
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
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	m.StepsLeft = a - 1
	k = Fn8576(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	if l < k {
		goto h
	}
	n = l
i:
	m.StepsLeft = a - 1
	z = Fn6712(m, d, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		m.StepsLeft = a
		return 0
	}
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto c
	}
	e = l1
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn18578(m, 8636566, p)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto k
	}
	q = e + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		e = q
		p = r
		goto j
	}
c:
	f = 0
l:
	if f != 0 {
		goto m
	}
n:
	u = 1
o:
	m.StepsLeft = a
	return u
e:
	d = c
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	n = k
	goto i
k:
	f = e
	goto l
m:
	s = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if s != 0 {
		goto p
	}
	t = 0
q:
	m.StepsLeft = a - 1
	E = Fn6706(m, f, t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		u = 0
		goto o
	}
	goto n
p:
	m.StepsLeft = a - 1
	C = Fn8575(m, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = C
	goto q
}
func Fn9600(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, l, n, o, e int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 1224, 8993003, 0)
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
	d = Fn8429(m)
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
	Fn8430(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8876(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn6408(m, c+36, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn6408(m, c+708, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9629(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn18578(m, 8405256, i)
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
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8401437)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 105, l, l)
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
func Fn9665(m *base.Module, l0 int32) {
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
	Fn8876(m, l0+32)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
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
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11742(m, g, h, 8993003, 0)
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
func Fn9674(m *base.Module, l0 int32) {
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
	Fn8876(m, l0+4)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11742(m, g, h, 8993003, 0)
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
func Fn9675(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8876(m, l0+4)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11740(m, f, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11742(m, h, i, 8993003, 0)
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
func Fn9721(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn18578(m, 8637126, f)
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
	l = Fn8576(m, i)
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
	v = Fn6712(m, d, p)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, j, 8636502)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 129, k, k)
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
func Fn9734(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, d, n int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8873(m, l0+4)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11742(m, g, h, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11742(m, j, k, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = b - 1
	Fn11740(m, l0, 8993003, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn9753(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, k, l, n, f, o, g, p, h, q, i, r, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	l = m.T0[e].(func(*base.Module, int32) int32)(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	g = 182
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, h, 8628848)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, g, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = h
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	f = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f != 0 {
		c = d
		goto b
	}
	g = 180
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn18578(m, 8425678, i)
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
	v = Fn18578(m, 8528933, n)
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
	t = Fn6712(m, d, s)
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
	x = Fn6712(m, g, w)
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
func Fn9780(m *base.Module, l0 int32) {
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
	Fn7015(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8876(m, l0+4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	m.StepsLeft = a - 1
	Fn11742(m, g, h, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	m.StepsLeft = a - 1
	Fn11742(m, j, k, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, l0, 172)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+148)) = c
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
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
func Fn9809(m *base.Module, l0 int32) int32 {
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
	Fn6408(m, c+28, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+60, 16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+76, 16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+96, 48)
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
func Fn9820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn8430(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn8429(m)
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
	l = Fn9832(m, l0, h, 255, l1, l2, l3, l4, l5, l6)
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
	p = Fn9832(m, l0, d+131, c, h, o, c, c, c, c)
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
func Fn9822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn9832(m, l0, d, 1, e, h, l1, l2, l3, l4)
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
	l = Fn9832(m, l0, d, c, e, k, c, c, c, c)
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
func Fn9840(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn18578(m, 8648399, j)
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
	x = Fn6706(m, d, w)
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
	z = Fn18578(m, 8612652, o)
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
	A = Fn6706(m, f, 1024)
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
	C = Fn18578(m, 8425678, s)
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
	D = Fn6712(m, h, 128)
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
func Fn9916(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, e, k, l, f int32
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
	i = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	if i != 0 {
		goto b
	}
	c = 8854288
c:
	m.StepsLeft = a - 1
	d = Fn8083(m, c)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 8819080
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
	c = 8857151
	goto c
d:
	m.StepsLeft = a
	return -2
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 4096
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	k = Fn9967(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
	goto f
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, k, e, f, l, g, n, o, d int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if h == c {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn7355(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if k != 0 {
		goto c
	}
	e = 8854288
d:
	m.StepsLeft = b - 1
	f = Fn8083(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 8819080
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = g + 1
	if base.B2i32(0 < g) == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8192
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	n = Fn9967(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	e = 8857151
	goto d
e:
	m.StepsLeft = b
	return -2
}
func Fn9992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n, o int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e
c:
	m.StepsLeft = a - 1
	c = Fn11737(m, 24, 8993003, 0)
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
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	g = Fn9993(m, c, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn11742(m, i, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11740(m, l, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn10028(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, e, d, j, k, l, n, o, p, f, q, r int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn10045(m, g, h, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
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
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	l = Fn10042(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8586783)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 121, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	Fn10039(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	d = 0
	m.StepsLeft = a - 1
	j = Fn10036(m, c, d, d, l0+8, e, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn10083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn11737(m, 28, 8993003, 0)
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
	g = Fn10084(m, c, l2)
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
	Fn6426(m, i, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8873(m, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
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
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, l, n, o, p, q, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g != h {
		d = 0
		goto a
	}
	if l2&3 == 0 {
		goto c
	}
	c = 0
	if base.B2i32(f == c)|base.B2i32(e == c) != 0 {
		d = base.B2i32(base.B2i32(f != c)^base.B2i32(e != c) == c)
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	k = Fn8227(m, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	p = Fn8227(m, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = base.B2i32(p != 0)
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	i = Fn8431(m, d, c, c)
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
	k = Fn8437(m, d, l1, f)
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
	n = Fn8437(m, d, l3, 32)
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
	p = Fn8437(m, d, l2, f)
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
	r = Fn8440(m, d, l4, f)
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
func Fn10194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	i = Fn8431(m, d, c, c)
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
	k = Fn8437(m, d, l1, f)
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
	n = Fn8437(m, d, l2, 32)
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
	p = Fn8437(m, d, l3, l4)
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
	r = Fn8440(m, d, l5, f)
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
func Fn10208(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e, j, k, l, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if c != d {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+160)) = 0
	m.StepsLeft = a - 1
	Fn8425(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	m.StepsLeft = a - 1
	Fn6756(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = 0
	m.StepsLeft = a - 1
	Fn6408(m, l0, 64)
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
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn8425(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	e = i
	goto e
}
func Fn10304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn7301(m, k)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445222)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 114, e, e)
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
func Fn10331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn10306(m, l0, l1, l2, l3, g, h)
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
	j = Fn8439(m, f, g, b+12)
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
func Fn10387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn8437(m, f, l1, l2)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8649598)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 240, g, g)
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
func Fn10509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn8112(m, k)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445220)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 114, e, e)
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
func Fn10536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn10511(m, l0, l1, l2, l3, g, h)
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
	j = Fn8439(m, f, g, b+12)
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
func Fn10578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, f, l, e, g, h, n, o, p, q, i, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	f = Fn7008(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	i = f
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	e = 0
	if uint32(l3) < uint32(f) {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if g != l5 {
		goto e
	}
	h = 0
f:
	if h != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = Fn10573(m, l4, l5, l1, c+12, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o <= 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = q
	goto d
e:
	h = g
	goto f
}
func Fn10870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn6626(m, d, 0)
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
	o = Fn6599(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6421(m, c)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538873)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 221, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538873)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn6626(m, d, 0)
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
	o = Fn6599(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6421(m, c)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538978)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 220, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538978)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	i = Fn10704(m, h, l1, c+12, c+8)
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
	o = Fn11225(m, k, l, l3, l4, e, l0+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11740(m, q, 8993003, 0)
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
func Fn11248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k, l, n int32
	_ = l
	m.StepsLeft = a - 1
	d = Fn8872(m, l0, l1)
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
	c = Fn11737(m, 48, 8993003, 0)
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
	Fn11246(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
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
	Fn11733(m, 8993003, 0, 8595148)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524345, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6315(m, d)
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
func Fn11278(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn18578(m, 8660755, i)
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
	q = Fn6709(m, g, l0+28)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, l, 8484325)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 103, n, n)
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
func Fn11280(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn18578(m, 8660755, h)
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
	p = Fn6709(m, f, l0+28)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8484325)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 103, l, l)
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
func Fn11340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6408(m, d, 216)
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
func Fn11457(m *base.Module, l0 int32) {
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
	Fn8876(m, l0+4)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11742(m, g, h, 8993003, 0)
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
func Fn11458(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8876(m, l0+4)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11740(m, f, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11742(m, h, i, 8993003, 0)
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
func Fn11524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, c, k, l, n, o, f, d int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	e = Fn8526(m, g)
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
	c = Fn11736(m, l2, 8993003, 0)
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
	i = Fn11485(m, l1, l2, l3, l4, l5)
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
	l = Fn6760(m, e, c, l2, 0, l4, l5)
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
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn11538(m *base.Module, l0 int32) int32 {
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
	l = Fn11751(m, 13694556, 7405)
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
	o = *(*int32)(unsafe.Add(b, _consts[93]))
	if o == 0 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[94]))
	if uint32(g) <= 255 {
		goto d
	}
	h = 0
e:
	c = h
b:
	q = int32(*(*uint8)(unsafe.Add(b, _consts[96])))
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
	p = *(*int32)(unsafe.Add(b, uint32(g<<3)+uint32(_consts[95])))
	h = p
	goto e
f:
	j = 13694388
	goto g
h:
	e = c
	goto i
}
func Fn11549(m *base.Module, l0 int32) int32 {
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
	l = Fn11751(m, 13694556, 7405)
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
	o = *(*int32)(unsafe.Add(c, _consts[93]))
	if o == 0 {
		b = d
		goto b
	}
	g = *(*int32)(unsafe.Add(c, _consts[94]))
	if uint32(g) <= 255 {
		goto d
	}
	h = 0
e:
	b = h
b:
	q = int32(*(*uint8)(unsafe.Add(c, _consts[96])))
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
	p = *(*int32)(unsafe.Add(c, uint32(g<<3)+uint32(_consts[95])))
	h = p
	goto e
f:
	j = 13694388
	goto g
h:
	e = b
	goto i
}
func Fn11584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6408(m, c, 216)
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
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8926(m, l2, l1, l3, c, e, f)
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
	Fn8925(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8926(m, l2, l1, l3, c, e, f)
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
	Fn8925(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8926(m, l2, l1, l3, c, e, f)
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
	Fn8925(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7768(m, e, d, d, d, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7769(m, e, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn7771(m, l3, e, l2, 0)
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
	Fn12019(m)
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
	Fn18325(m, 0, 2, 8509597, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn11802(m *base.Module, l0 int32) {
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
	if base.B2i32(f == g)|base.B2i32(f == 13259000) == g {
		goto i
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11971(m, n)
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
	Fn8226(m, c)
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
	Fn6806(m, d)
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
	Fn6806(m, e)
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
	Fn11968(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11832(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, f, g int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn11737(m, 64, 8993003, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	g = d
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	e = Fn11736(m, 20, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e != 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+24)) = 17179869184
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 20
		*(*int32)(unsafe.Add(b, uint32(c))) = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		f = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
		g = f
		goto c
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
func Fn11936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, j, k, l, c, n, o, g, d, p, h, q, r, s, e int32
	f = 1
	m.StepsLeft = a - 1
	i = Fn6560(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn8018(m, i)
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
	c = Fn8026(m, l1, -1, 0)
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
	q = Fn6261(m, h, c)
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
	Fn8024(m, c)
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
	Fn6418(m, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
d:
	m.StepsLeft = a - 1
	d = Fn6253(m, 0)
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
func Fn11959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, e, k, l, n, f, o, p, q int32
	m.StepsLeft = a - 1
	c = Fn7924(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6416(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6418(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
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
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8717282)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 160, d, d)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8717282)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524301, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11978(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[97]))
	j = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	f = Fn11944(m, i, j)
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
	l = Fn7134(m, 7639, 8797188, l0, c+12, 0)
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
	Fn11940(m, g)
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
func Fn12004(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	i = Fn507(m, h, 8718682, 0)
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
func Fn12019(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, f, g, k, c, h, l, d, n, o, i, p int32
	m.StepsLeft = a - 1
	e = Fn11723(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, _consts[100]))
	if f == 0 {
		goto d
	}
	c = f
e:
	h = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+64))
	d = base.I32_rem_s(l+1, int32(16))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = d
	n = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if n == d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(c+d<<2))) = h
	m.StepsLeft = a - 1
	i = Fn11723(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		h = i
		goto f
	}
	goto c
d:
	m.StepsLeft = a - 1
	g = Fn5044(m, 1, 72)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[100])) = g
	c = g
	goto e
g:
	o = base.I32_rem_s(base.I32_extend8_s(d+1), int32(16))
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = o
	goto h
}
func Fn12021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn18323(m, 0, 2, l2, u)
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
	k = *(*int32)(unsafe.Add(a, _consts[101]))
	d = *(*int32)(unsafe.Add(a, _consts[7]))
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
	p = *(*int32)(unsafe.Add(a, _consts[102]))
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
func Fn12049(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn710(m, h, 8389736, c)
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
	f = Fn11815(m, k, d, e, e, d)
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
	Fn11994(m, l1, f, 0)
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
func Fn12073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, e, j, k, l, n, f, o, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = Fn8229(m, g)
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
	Fn18325(m, f, 2, 8663563, f)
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
	Fn18325(m, e, 2, 8459727, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	k = Fn8694(m, l0, 6)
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
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12088(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 7778
	*(*int32)(unsafe.Add(b, uint32(c))) = 7779
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	c = Fn18597(m, l0)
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
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			l = Fn12136(m, l0, l1, l2, l3, l4, k, i)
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
func Fn12230(m *base.Module, l0 int32) int32 {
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
	Fn12217(m, c, f, f)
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
	o = Fn12221(m, c, 2)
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
	l = Fn12220(m, c)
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
func Fn12299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, f, g, l, d, c, h, n, i, e int32
	j = *(*int32)(unsafe.Add(b, _consts[103]))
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
func Fn12304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12320(m *base.Module, l0 int32) int32 {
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
func Fn12382(m *base.Module, l0 int32, l1 int32) {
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
b:
	j = *(*int32)(unsafe.Add(a, uint32(d-8)))
	k = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	g = Fn12307(m, j, k)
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
func Fn12409(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn18572(m, f+16, c+16, s)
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
	y = Fn4520(m, c)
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
	o = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	v = 0
	m.StepsLeft = b - 1
	Fn4539(m, o, v, 7934, v)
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
	H = Fn4574(m, h, G, d)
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
func Fn12423(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, j, b, k, l, g, d, h, e, f, n int32
	m.StepsLeft = a - 1
	Fn12424(m, l0, l1)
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
	Fn12424(m, l0, b)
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
	Fn4505(m, f, 8902563, f)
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
func Fn12431(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, e, j, k, l, f, n, o, p, q, r int32
	m.StepsLeft = a - 1
	Fn4598(m, l0+16)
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
	Fn4966(m, l0)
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
	Fn4598(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn5011(m, p)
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
	Fn5431(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12436(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p int32
	var d int64
	m.StepsLeft = b - 1
	c = Fn4964(m, 24)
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
	h = Fn5058(m, g)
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
	l = Fn5058(m, k)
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
	Fn6187(m, o, c)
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
func Fn12462(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn5505(m, h, 8472813, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn12463(m, i, c+15)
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
	Fn12461(m, l1, d, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5023(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto d
e:
	q = *(*int32)(unsafe.Add(b, _consts[80]))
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
func Fn12465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn12466(m, l1, c+15)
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
	Fn12467(m, l0-72, l3, h)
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
	Fn4505(m, d, 8425525, d)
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
	Fn4506(m, l, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn12472(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn18585(m, c+16)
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
	o = Fn13537(m, n, 0, 8472813, e+16)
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
	Fn4509(m, 8491304, 0)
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
func Fn12497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn13543(m, c, l1+16, p)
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
	e = Fn5505(m, c, l1+16, l2)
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
	s = Fn5504(m, c, l1+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = s
	goto a
}
func Fn12571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, o, e, p, q int32
	_ = p
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	c = Fn2394(m, f, 68)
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
	k = Fn2610(m, c+d, l1+d, j)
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
	n = Fn12566(m, c, l1)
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
	p = Fn12572(m, c)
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
func Fn12586(m *base.Module, l0 int32) {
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
	h = Fn2392(m, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	k = Fn2392(m, j, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	o = Fn12546(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	r = Fn12546(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	u = Fn12546(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	x = Fn12546(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn2360(m, l0)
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
	e = Fn2396(m, d, l0)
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
func Fn12685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[104]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[104]))))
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
	t = Fn12633(m, l0, l1, e)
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
	Fn12620(m, p, l1, 18)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 8177
		m.StepsLeft = a
		return l1
	}
g:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8198
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a
	return l1 + (c - s)
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c
	goto i
}
func Fn12733(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12620(m, f, l2, b)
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
func Fn12740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, l, d, e, f, n, o, p, g, q, h int32
	m.StepsLeft = a - 1
	c = Fn12747(m, l0)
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[105]))))
	if o == 2 {
		d = d - f
		e = e + f
		goto e
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+41)) = uint8(p)
b:
	m.StepsLeft = a - 1
	g = Fn12804(m, l0, l1)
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
func Fn12791(m *base.Module, l0 int32) int32 {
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
	d = Fn2371(m, c, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	g = Fn2371(m, f, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn2371(m, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	n = Fn2371(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = n
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	q = Fn2371(m, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = q
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn12731(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	m.StepsLeft = a - 1
	v = Fn2360(m, l0)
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
func Fn12834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn2398(m, l0)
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
func Fn12838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn5047(m, l0, e, 0)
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
func Fn12839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	m.StepsLeft = a - 1
	c = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto a
	}
	f = c
b:
	m.StepsLeft = a - 1
	n = Fn5047(m, l0, f, 0)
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
func Fn12873(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(c, uint32(l0))) = 8275
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	k = Fn12874(m, l0, d)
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
func Fn12923(m *base.Module, l0 int32) {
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
func Fn12929(m *base.Module, l0 int32) {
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
func Fn12936(m *base.Module, l0 int32, l1 int32) {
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
	Fn12932(m, o)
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
	Fn12932(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	l = Fn2396(m, k, c)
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
	Fn12932(m, g)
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
	Fn12932(m, e)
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
func Fn12995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn12957(m, d+12, l3)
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
	q = Fn12957(m, c+12, l3)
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
	s = Fn12978(m, l0, l1, l2, l3)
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
	o = Fn12967(m, e)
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
func Fn13022(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5389(m, j, l0)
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
func Fn13028(m *base.Module, l0 int32, l1 int32) {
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
	k = 8719583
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
func Fn13044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = Fn5508(m, l1, l4, q)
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
	s = 8896995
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
	E = Fn5061(m, l4, v)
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
func Fn13092(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, l, n, o, e, p int32
	_ = h
	m.StepsLeft = b - 1
	c = Fn13018(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	h = Fn719(m, c, g)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
	m.StepsLeft = b - 1
	Fn12491(m, l0, j-16, d, d, d, 11035544)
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
	Fn4665(m, n)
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
func Fn13096(m *base.Module, l0 int32, l1 int32) int32 {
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
		f = 8439480
	}
g:
	m.StepsLeft = a - 1
	Fn12437(m, 3, f, 1)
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
	f = 8439320
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn13114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	g = Fn5523(m, a, a, a, l0, l1, 21, l2, 2, a, a, l3, a, a, a, a, l4, l5)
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
	Fn5520(m, d, d, d, 21, d)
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
func Fn13201(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn5486(m, l, 0)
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
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn13225(m *base.Module, l0 int32, l1 int32) {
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
	Fn4505(m, 0, 8793108, c)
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
func Fn13232(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5277(m, f)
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
	Fn5281(m, g)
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
	r = Fn5058(m, f)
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
	Fn12438(m, 11, 1)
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
	Fn4509(m, 8629887, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(b, _consts[80]))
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
func Fn13274(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, f, d, j int32
	m.StepsLeft = a - 1
	Fn13312(m, l0, l1)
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
	Fn13312(m, c, l1)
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
	Fn13312(m, d, l1)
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
func Fn13326(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn690(m, c, g)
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
	Fn673(m, i, k, 0, l, j)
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
	Fn13327(m, l1, n, u)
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
	Fn672(m, f, f)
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
func Fn13341(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4682(m, c)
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
	Fn4966(m, l1)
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
	k = Fn4587(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	f = Fn4540(m)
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
func Fn13396(m *base.Module, l0 int32) {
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
				i = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(i)
				j = int32(*(*uint16)(unsafe.Add(a, _consts[108])))
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
				k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 3
			}
		}
	} else {
	}
	return
}
func Fn13440(m *base.Module, l0 int32, l1 int32) {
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
	Fn4505(m, 0, 8793108, c)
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
func Fn13480(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = Fn18572(m, e+16, l1+16, p)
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
	Fn4505(m, 0, 8790391, c)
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
	Fn4453(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto j
f:
	m.StepsLeft = b - 1
	u = Fn4520(m, l1)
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
func Fn13488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn13511(m, d, c+12)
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
	t = Fn13369(m, l0-16)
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
func Fn13498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[17]))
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
	i = Fn4574(m, l0, d, c)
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
	Fn18598(m, d)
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
func Fn13512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn5425(m, e, j, e)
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
	h = 8482406
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn5450(m, d, 0, h, p)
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
	l = Fn5058(m, g)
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
func Fn13513(m *base.Module, l0 int32, l1 int32) {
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
	S = *(*int32)(unsafe.Add(a, _consts[109]))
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
	W = 13704052
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto j
	}
	k = v
k:
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	Z = *(*int32)(unsafe.Add(a, _consts[111]))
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
	ac = Fn18572(m, h+16, c+16, y)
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
	Fn4391(m, C, l0)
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
	X = Fn4520(m, c)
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
func Fn13514(m *base.Module, l0 int32) {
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
	Fn5470(m, b)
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
	Fn13514(m, k)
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
	Fn13514(m, n)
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
func Fn13519(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn18585(m, f)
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
func Fn13524(m *base.Module, l0 int32) {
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
	Fn13524(m, b)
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
	Fn13522(m, b)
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
	Fn5470(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13523(m, b)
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
func Fn13591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[112])) = 516
b:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[113])))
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
	q = Fn18479(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn18479(m, j)
	b = m.M
	a = m.StepsLeft
	if q == r {
		goto c
	}
	f = d
	g = e
a:
	m.StepsLeft = a - 1
	s = Fn18479(m, g)
	b = m.M
	a = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	u = Fn18479(m, t)
	b = m.M
	a = m.StepsLeft
	if s-u != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(b, _consts[112])) = v
	if c == -84 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4499(m, 8192, 8731315, 0)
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
func Fn13593(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	if e != l1 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	i = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
}
func Fn13600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(e) <= uint32(l1) {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = *(*int32)(unsafe.Add(b, uint32(g)+84))
	if c != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	j = Fn13601(m, l0, l1, 2307)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(i - -64)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 1, 2051, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.B2i32(d == 0)|base.B2i32(d&255 != 7) != 0 {
		goto b
	}
	goto g
a:
	m.StepsLeft = a
	return
}
func Fn13626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, l, d, n, t, o, e, p, q, f, g, h, c, r, i, j int32
	var s int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k == 0 {
		goto d
	}
	l = l0 + 20
	d = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, uint32(t)+8))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(e == 0)|base.B2i32(e != p) != 0 {
		i = e
		j = p
		goto a
	}
	q = 1
	f = o + q
	g = l1 + q
f:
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
		goto f
	}
	i = c
	j = h
a:
	if i-j == 0 {
		goto g
	}
	s = d + 4
	if uint32(s) < uint32(l+k<<2) {
		d = s
		goto e
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return n
}
func Fn13658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, a, d, f, g, h, i, j, e, l, n int32
	k = m.G0
	a = k - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	if l2 != 0 {
		d = l2
	} else {
		d = l3
	}
	if d != 0 {
		f = d
	} else {
		f = 72
	}
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = f
	if l3 != 0 {
		g = l3
	} else {
		g = l2
	}
	if l2 != 0 {
		h = g
	} else {
		h = l3
	}
	if d != 0 {
		i = h
	} else {
		i = 72
	}
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = i
	j = 64
	if l1 <= j {
		e = j
	} else {
		e = l1
	}
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = e
	m.StepsLeft = b - 1
	l = Fn13657(m, l0, a+12)
	c = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 32
	m.StepsLeft = b
	return l
}
func Fn13682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, j, k, g, b, l, d, h, i int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if uint32(l1) < uint32(e) {
		goto b
	}
	i = 85
c:
	m.StepsLeft = a
	return i
b:
	f = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	if f != 0 {
		goto d
	}
	g = e - l1
	if uint32(g) < uint32(l3) {
		goto e
	}
	b = l3
f:
	if base.B2i32(l3 == 0)|base.B2i32(b == 0) != 0 {
		d = b
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	base.MemoryCopy(m, l2, l+l1, b)
	d = b
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l1 + d
	if uint32(d) < uint32(l3) {
		goto g
	}
	h = 0
h:
	i = h
	goto c
d:
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	b = g
	goto f
g:
	h = 85
	goto h
}
func Fn13683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, j, k, h, c, l, e, n, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(d) < uint32(f) {
		goto b
	}
	i = 0
c:
	m.StepsLeft = a
	return i
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	h = f - d
	if uint32(h) < uint32(l2) {
		goto e
	}
	c = l2
f:
	if base.B2i32(l2 == 0)|base.B2i32(c == 0) != 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, l1, l+d, c)
	e = c
a:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = n + e
	i = e
	goto c
d:
	m.StepsLeft = a - 1
	j = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	c = h
	goto f
}
func Fn13804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, l, f, g, h, i, n, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+448))
	a = *(*int32)(unsafe.Add(b, uint32(l0)+452))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+456))
	if 0 <= l1 {
		e = l1 + l2 + (d - a)
		l = base.I32_rem_s(e, c)
		f = e - l + a
		if f < 0 {
			g = a
		} else {
			g = f
		}
		return g
	}
	h = 0
	i = d + l2 - (l1 + a)
	n = base.I32_rem_s(i, c)
	j = n - (i + a)
	if h < j {
		k = h - a
	} else {
		k = j
	}
	return k
}
func Fn13805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, e, j, f, g, b, k, h, i int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+452))
	d = *(*int32)(unsafe.Add(c, uint32(l0)+456))
	if 0 <= l1 {
		e = 0
		j = *(*int32)(unsafe.Add(c, uint32(l0)+448))
		f = (l1+l2+d-a)&(e-j) + a
		if f < e {
			g = a
		} else {
			g = f
		}
		return g
	}
	b = 0
	k = *(*int32)(unsafe.Add(c, uint32(l0)+448))
	h = b - (a + (l2+d-(l1+a))&(b-k))
	if b < h {
		i = b - a
	} else {
		i = h
	}
	return i
}
func Fn13875(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, f, g, r, d, h, i, e, j, s, t, u, k, c, l int32
	var n, o, v, w, x, y, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+552))
	r = *(*int32)(unsafe.Add(a, uint32(f)+96))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto g
	}
	i = d + 20
	e = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	u = Fn18578(m, t, 8529446)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto i
	}
	k = e + 4
	if uint32(k) < uint32(i+h<<2) {
		e = k
		goto h
	}
	c = 0
a:
	l = 0
	if base.B2i32(c == l)|base.B2i32(g == l) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if o == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto e
f:
	c = 0
	goto a
g:
	c = 0
	goto a
i:
	c = j
	goto a
c:
	m.StepsLeft = b
	return
}
func Fn13898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var l, b, g, c, d, e, h, i, j, k, n int32
	l = m.G0
	b = l - 16
	m.G0 = b
	g = 4
	if uint32(g) <= uint32(l1) {
		c = g
	} else {
		c = l1
	}
	if l1 != 0 {
		d = b
		e = l2
		h = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(f, uint32(e)))
			*(*int32)(unsafe.Add(f, uint32(d))) = (i + i>>31 + 32768) & -65536 >> 16
			j = 4
			k = h - 1
			if k != 0 {
				d = d + j
				e = e + j
				h = k
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	n = Fn13893(m, l0, c, b)
	f = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	m.StepsLeft = a
	return n
}
func Fn13920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, i, d, g, j, k, l, h, n, o, p, e int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	i = *(*int32)(unsafe.Add(a, uint32(c)+1188))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1<<1))))
	if d == 65535 {
		e = f
		goto a
	}
	if 391 <= uint32(d) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+3080))
	if h == 0 {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	e = o
a:
	m.StepsLeft = b
	return e
b:
	g = d - 391
	j = *(*int32)(unsafe.Add(a, uint32(c)+1356))
	if uint32(j) <= uint32(g) {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	l = *(*int32)(unsafe.Add(a, uint32(k+g<<2)))
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b
	return 0
}
func Fn13936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, n, o, p, q, r, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if d != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	m.StepsLeft = b - 1
	q = Fn13938(m, p+1204, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, c+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		o = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = o
		e = k
		goto c
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn13937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o, p int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	n = *(*int32)(unsafe.Add(a, uint32(e)+1236))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+1204))
	m.StepsLeft = b - 1
	Fn13686(m, o, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, i, c+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
}
func Fn13965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, f, k, l, n, o, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+600))
	if c == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	if h&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	if d == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	if i == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(d)+3116)))
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	f = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		g = f
		goto d
	}
a:
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = n
d:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 11
b:
	m.StepsLeft = a
	return 0
}
func Fn13969(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, d, g, h, e, i, q, r, s, j, c, k, t int32
	var l, u, v, w int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if n&8 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+580))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	d = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g == 0 {
		goto e
	}
	h = d + 20
	e = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	m.StepsLeft = a - 1
	s = Fn18578(m, r, 8435765)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto g
	}
	j = e + 4
	if uint32(j) < uint32(h+g<<2) {
		e = j
		goto f
	}
	c = 0
b:
	m.StepsLeft = a - 1
	k = Fn13667(m, c, 8672403, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = a
	return u
a:
	if f == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+1348))
	m.StepsLeft = a
	return w
d:
	c = 0
	goto b
e:
	c = 0
	goto b
g:
	c = i
	goto b
c:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
}
func Fn13972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, p, q, f, i, j, g, k, r, s, t, l, c, n, u int32
	var o, v, w, d int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(h == 11261216)|base.B2i32(h == 11261256) != 0 {
		d = 150
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+96))
	f = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if f == e {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if i == 0 {
		goto e
	}
	j = f + 20
	g = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+8))
	m.StepsLeft = a - 1
	t = Fn18578(m, s, 8435765)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto g
	}
	l = g + 4
	if uint32(l) < uint32(j+i<<2) {
		g = l
		goto f
	}
	c = 0
b:
	m.StepsLeft = a - 1
	n = Fn13667(m, c, 8479185, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if n == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	v = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	d = v
a:
	m.StepsLeft = a
	return d
d:
	c = 0
	goto b
e:
	c = 0
	goto b
g:
	c = k
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn13988(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var t, h, i, c, d, u, j, v, w, x, k, y, l, g, f, n int32
	var o, p, q, r, z, A, b, B, C, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(t) < uint32(h+20) {
		m.StepsLeft = e
		return 161
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d != 255 {
		if d != 30 {
			g = c + 1
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			switch d - 28 {
			case 0:
				if base.B2i32(uint32(f) < uint32(g))|base.B2i32(uint32(c+3) <= uint32(f)) == 0 {
					b = 0
				} else {
					n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
					o = 8
					b = base.I32_extend16_s(n<<(uint(o)%32) | int32(uint32(n)>>(uint(o)%32)))
				}
			case 1:
				if base.B2i32(uint32(f) < uint32(g))|base.B2i32(uint32(c+5) <= uint32(f)) == 0 {
					b = 0
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(c)+1))
					q = 16711935
					b = base.I32_rotr(p&q, int32(8)) | base.I32_rotr(p, int32(24))&q
				}
			default:
				if uint32(d) <= 246 {
					b = d - 139
				} else {
					r = base.B2i32(uint32(f) < uint32(g)) | base.B2i32(uint32(c+2) <= uint32(f))
					if uint32(d) <= 250 {
						if r == 0 {
							b = 0
						} else {
							z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
							b = z | d<<8 - 63124
						}
					} else {
						if r == 0 {
							b = 0
						} else {
							A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
							b = 64148 - (A | d<<8)
						}
					}
				}
			}
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			j = 0
			m.StepsLeft = e - 1
			v = Fn13984(m, c, u, j, j)
			a = m.M
			e = m.StepsLeft
			b = v >> 16
		}
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		k = 8
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		l = 16
		b = ((w|(x<<(uint(k)%32)|y<<(uint(l)%32)))<<(uint(k)%32) + 32768) >> (uint(l) % 32)
	}
	if uint32(b-17) < 4294967281 {
		m.StepsLeft = e
		return 3
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+172)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(b)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(uint32(B-C)>>2) - 4
	*(*uint16)(unsafe.Add(a, uint32(i)+174)) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(l0)+38)) = uint16(s)
	m.StepsLeft = e
	return 0
}
func Fn14000(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, f, g, r, d, h, i, e, j, s, t, u, k, c, l int32
	var n, o, v, w, x, y, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+320))
	r = *(*int32)(unsafe.Add(a, uint32(f)+96))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto g
	}
	i = d + 20
	e = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	u = Fn18578(m, t, 8529446)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto i
	}
	k = e + 4
	if uint32(k) < uint32(i+h<<2) {
		e = k
		goto h
	}
	c = 0
a:
	l = 0
	if base.B2i32(c == l)|base.B2i32(g == l) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if o == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto e
f:
	c = 0
	goto a
g:
	c = 0
	goto a
i:
	c = j
	goto a
c:
	m.StepsLeft = b
	return
}
func Fn14029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, d, c, e, f, L, l, n, t, o, u, v, g, p, h int32
	var i, N, q, r, w, s, x, y int32
	var z, j, A, B, C, D, O, E, k, F, G, H, I, P int64
	_, _, _ = J, L, N
	m.StepsLeft = b - 1
	J = Fn14030(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		m.StepsLeft = b
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if d == c {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l3)))
		if e != 0 {
			f = 0
			z = base.I64_extend_i32_s(c)
			L = base.B2i32(c < f)
			if c < f {
				j = 0 - z
			} else {
				j = z
			}
			if j == 0 {
				l = 2147483647
			} else {
				A = base.I64_extend_i32_s(d)
				if d < 0 {
					B = 0 - A
				} else {
					B = A
				}
				C = base.I64_extend_i32_s(e)
				if e < 0 {
					D = 0 - C
				} else {
					D = C
				}
				O = base.I64_div_u_s(B*D+int64(uint64(j)>>1), j)
				l = base.I32_wrap_i64(O)
			}
			n = 0
			t = e>>31 | 1
			if d < n {
				o = n - t
			} else {
				o = t
			}
			if c < f {
				u = n - o
			} else {
				u = o
			}
			if u < 0 {
				v = f - l
			} else {
				v = l
			}
			*(*int32)(unsafe.Add(a, uint32(l3))) = v
		} else {
		}
		g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		if g == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+300))
			h = *(*int32)(unsafe.Add(a, uint32(l0)+304))
			i = 0
			E = base.I64_extend_i32_s(h)
			N = base.B2i32(h < i)
			if h < i {
				k = 0 - E
			} else {
				k = E
			}
			if k == 0 {
				q = 2147483647
			} else {
				F = base.I64_extend_i32_s(p)
				if p < 0 {
					G = 0 - F
				} else {
					G = F
				}
				H = base.I64_extend_i32_s(g)
				if g < 0 {
					I = 0 - H
				} else {
					I = H
				}
				P = base.I64_div_u_s(G*I+int64(uint64(k)>>1), k)
				q = base.I32_wrap_i64(P)
			}
			r = 0
			w = g>>31 | 1
			if p < r {
				s = r - w
			} else {
				s = w
			}
			if h < i {
				x = r - s
			} else {
				x = s
			}
			if x < 0 {
				y = i - q
			} else {
				y = q
			}
			*(*int32)(unsafe.Add(a, uint32(l3)+4)) = y
		}
	}
	m.StepsLeft = b
	return 0
}
func Fn14048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, t, u, c, o, e, v, f, p, q, g, h, i, d, r int32
	var j, k, w, x, y, z, s int32
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+420))
	if l < n {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
c:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+424))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c = l
	o = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c+t)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if u != v {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto b
	}
	q = 1
	g = l1 + q
	h = e + q
f:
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
	r = 1
	if d == i {
		g = g + r
		h = h + r
		goto f
	}
	j = d
	k = i
b:
	if j-k != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+428))
	x = *(*int32)(unsafe.Add(b, uint32(w+c)))
	m.StepsLeft = a - 1
	y = Fn18569(m, x, 0, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	m.StepsLeft = a
	return y
a:
	s = o - 1
	if s != 0 {
		c = c + 4
		o = s
		goto e
	}
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn14056(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if c != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn13604(m, d, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	goto c
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)+160))
	if e != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(c)+168))
	m.StepsLeft = a - 1
	Fn13604(m, d, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+168)) = 0
	m.StepsLeft = a - 1
	Fn13604(m, d, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+132)) = 0
	goto e
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	Fn13686(m, f, c+160)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
}
func Fn14068(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, g, h, f, i, j, k, l int32
	var d int64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	g = Fn2130(m, c+12)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn13604(m, e, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn13604(m, e, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn14091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, k, g, h, l, i, n, j, o, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	f = int32(uint32(l1)>>8) - e
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(k-e+1) <= uint32(f) {
		c = d
	} else {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
		h = l1&255 - g
		l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
		i = l - g + 1
		if uint32(i) <= uint32(h) {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(b)+12))
			j = 1
			o = int32(*(*uint16)(unsafe.Add(a, uint32(n+i*f<<(uint(j)%32)+h<<(uint(j)%32)))))
			c = o
		}
	}
	return c
}
func Fn14148(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, e, h, i, j, k int32
	var l, n int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1512))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	l = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = l
	n = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = n
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1508))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1508))
	m.StepsLeft = b - 1
	Fn13604(m, f, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+1508)) = 0
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn14157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, d, c, h, f int32
	g = m.G0
	e = 16
	d = g - e
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn13602(m, l1, e, d+12)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
		*(*int32)(unsafe.Add(a, uint32(c))) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return f
}
func Fn14178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, g, d, c, p, h, q, e, f, i, j, k, l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = o + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(g) {
		goto b
	}
	c = d
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = p + d
	if uint32(c) < uint32(h) {
		goto d
	}
a:
	k = 0
	l = k
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	m.StepsLeft = b
	return n
b:
	c = g
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = q + c<<1
	f = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if i != 0 {
		l = f
		n = i
		goto e
	}
	j = f + 1
	if h != j {
		e = e + 2
		f = j
		goto f
	}
	goto a
	goto a
}
func Fn14317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, j, h, i, k, l, n, d int32
	e = 142
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+152)))
	if f == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	c = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 == j {
		goto c
	}
d:
	i = c + 16
	if uint32(i) < uint32(g+f<<4) {
		c = i
		goto b
	}
	d = e
a:
	m.StepsLeft = a
	return d
e:
	if l3 != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(b, uint32(c+8)))
	m.StepsLeft = a - 1
	l = Fn13677(m, l2, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	d = l
	goto a
c:
	h = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if h != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn14361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, i, j, b int32
	e = l3
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) < uint32(f) {
		b = c
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if uint32(g+h-3) < uint32(l1) {
			b = c
		} else {
			d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			if 2 < uint32(d) {
				b = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = d
				i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1 + 3
				*(*uint8)(unsafe.Add(a, uint32(l2)+16)) = uint8(e)
				*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
				*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i | j<<8
				b = 1
			}
		}
	}
	return b
}
func Fn14385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, i, f, j, g, k, l, n, o, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn14386(m, l0, 8778885, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn14386(m, l0, 8817844, b+8)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 6
	k = *(*int32)(unsafe.Add(c, uint32(b)))
	if k != 1 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if l != 1 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(l1))) = n
	o = *(*int32)(unsafe.Add(c, uint32(b)+4))
	*(*int32)(unsafe.Add(c, uint32(l2))) = o
	d = 0
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn14432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, G, i, j, k, c, H, l, n, Q, o, I, p, q, r, d int32
	var J, s, t, R, u, K, v, w, x, e, L, y, z, S, A, N int32
	var B, C, D, f, O, E, F, T, g, P int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if base.B2i32(h == 0)|base.B2i32(h != G) != 0 {
		l = h
		n = G
		goto b
	}
	i = l1 + 1
	j = 8755741
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c == 0 {
		l = c
		n = k
		goto b
	}
	H = 1
	if c == k {
		i = i + H
		j = j + H
		goto f
	}
	l = c
	n = k
b:
	if l-n == 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if base.B2i32(o == 0)|base.B2i32(o != I) != 0 {
		s = o
		t = I
		goto c
	}
	p = l1 + 1
	q = 8579005
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if d == 0 {
		s = d
		t = r
		goto c
	}
	J = 1
	if d == r {
		p = p + J
		q = q + J
		goto h
	}
	s = d
	t = r
c:
	if s-t == 0 {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if base.B2i32(u == 0)|base.B2i32(u != K) != 0 {
		y = u
		z = K
		goto d
	}
	v = l1 + 1
	w = 8408564
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if e == 0 {
		y = e
		z = x
		goto d
	}
	L = 1
	if e == x {
		v = v + L
		w = w + L
		goto j
	}
	y = e
	z = x
d:
	if y-z == 0 {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if base.B2i32(A == 0)|base.B2i32(A != N) != 0 {
		E = A
		F = N
		goto e
	}
	B = l1 + 1
	C = 8479212
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if f == 0 {
		E = f
		F = D
		goto e
	}
	O = 1
	if f == D {
		B = B + O
		C = C + O
		goto l
	}
	E = f
	F = D
e:
	if E-F != 0 {
		P = 12
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	g = T
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	P = 0
m:
	m.StepsLeft = b
	return P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = Q
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	g = R
	goto a
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	g = S
	goto a
}
func Fn14445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var f, l, g, h, i, e, n, j, k, c, o, p, q, r, s, b int32
	var t, u int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if base.B2i32(f == 0)|base.B2i32(f != l) != 0 {
		j = f
		k = l
		goto b
	}
	g = l1 + 1
	h = 8486684
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto b
	}
	n = 1
	if e == i {
		g = g + n
		h = h + n
		goto c
	}
	j = e
	k = i
b:
	if j-k != 0 {
		b = 12
		goto a
	}
	c = 6
	if l3 == 1 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r == 0 {
		b = c
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = u
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(s)
	b = 0
a:
	m.StepsLeft = d
	return b
}
func Fn14467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b int32
	if l1 == -1 {
		goto b
	}
	if l1 < -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if c != 0 {
		goto c
	}
	if 255 < uint32(l1) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if b != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+uint32(_consts[127]))) = 127
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = l1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+b<<2)+uint32(_consts[127]))) = 0
	goto e
}
func Fn14471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, d, k, l, n, o, p, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if l2 < e {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	if f < l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if l1 < g {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if h < l1 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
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
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	d = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(d)%32))))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<(uint(d)%32))))
	return l
}
func Fn14473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, p, f, q, r, s, t, u, b, c, v int32
	var w, x, g, e, h, y, z, A, i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if l2 < j {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	if k < l2 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if l1 < l {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if n < l1 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	f = 2
	q = *(*int32)(unsafe.Add(a, uint32(p+l2<<(uint(f)%32))))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1<<(uint(f)%32))))
	c = r
	goto c
d:
	i = c
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0+c<<2)+uint32(_consts[127])))
	g = x << 24
	goto f
}
func Fn14477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, n, b, d, i, y, o, p, j, q, r, k, z, s, t, l int32
	var u, v, e, f, w, x, g int32
	h = *(*int32)(unsafe.Add(c, uint32(l0)+uint32(_consts[133])))
	if 2 <= h {
		n = int32(uint32(h) >> 1)
		b = l1 - n
		d = l1 + h + (n ^ -1)
		if base.B2i32(b != d)|base.B2i32(l2 != l3) == 0 {
			m.StepsLeft = a - 1
			Fn14469(m, l0, b, l2, l4)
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
						Fn14469(m, l0, f, e, l4)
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
			Fn14469(m, l0, l1, g, l4)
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
func Fn14525(m *base.Module, l0 int32) int32 {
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
	a = Fn5026(m, 36)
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 9436
	*(*int32)(unsafe.Add(b, uint32(a))) = 9437
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 9438
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 9439
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9440
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 9441
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 9442
	e = a
a:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
}
func Fn14539(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14540(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn14682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, j, e, f, g, k int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn5031(m, h, 1, l1, 0)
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
	c = Fn5026(m, l1)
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
	Fn4966(m, f)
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
func Fn14683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, j, c, k, d, l, e, n, f, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if l2 < g {
		b = l3
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
		if h < l2 {
			b = l3
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
			if l1 < i {
				b = l3
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
				if j < l1 {
					b = l3
				} else {
					if l3 == -1 {
						c = 2130706432
					} else {
						c = l3
					}
					k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
					d = 2
					l = *(*int32)(unsafe.Add(a, uint32(k+l2<<(uint(d)%32))))
					e = *(*int32)(unsafe.Add(a, uint32(l+l1<<(uint(d)%32))))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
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
func Fn14717(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn14730(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn14737(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn14744(m *base.Module, l0 int32, l1 int32) {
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
	Fn14746(m, l0&127, l1)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn14746(m, int32(127)<<(uint(b)%32)&l0>>(uint(b)%32)|128, l1)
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
func Fn14750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn14542(m, c+13, 3, l0)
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
func Fn14752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn14542(m, b+15, 1, l0)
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
	n = Fn14542(m, l1, d, l0)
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
func Fn14778(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn14782(m, l1)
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
func Fn14803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, h, i, j, k, c, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn14455(m, e, d)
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
	h = Fn14456(m, e, d)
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = 0
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn14491(m, c, l0, f, f, n, o, p, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = l
	goto a
	goto a
}
func Fn14898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, i int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
		return c
	}
	switch l1 - 1 {
	case 0:
		d = *(*int32)(unsafe.Add(a, _consts[135]))
		return d
	case 1:
		e = *(*int32)(unsafe.Add(a, _consts[136]))
		return e
	case 2:
		f = *(*int32)(unsafe.Add(a, _consts[137]))
		return f
	case 3:
		g = *(*int32)(unsafe.Add(a, _consts[138]))
		return g
	case 4:
		h = *(*int32)(unsafe.Add(a, _consts[139]))
		return h
	default:
		if l1 <= 0 {
			b = 13472164
		} else {
			b = 13582884
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		return i
	}
}
func Fn14947(m *base.Module, l0 int32, l1 int32) {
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
	p = 11353072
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
		Fn14946(m, l1, G)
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
			Fn14946(m, l1, p+h)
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
		Fn14946(m, l1, L)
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
			Fn14946(m, l1, j+i)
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
func Fn14989(m *base.Module, l0 int32, l1 int32) {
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
	l = 11356192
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
		Fn14988(m, l1, B)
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
			Fn14988(m, l1, l+g)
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
		Fn14988(m, l1, G)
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
			Fn14988(m, l1, q+h)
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
func Fn14993(m *base.Module, l0 int32, l1 int32) {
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
	l = 11356192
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
		Fn14992(m, l1, B)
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
			Fn14992(m, l1, l+g)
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
		Fn14992(m, l1, G)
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
			Fn14992(m, l1, q+h)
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
func Fn14997(m *base.Module, l0 int32, l1 int32) {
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
	l = 11356192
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
		Fn14996(m, l1, B)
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
			Fn14996(m, l1, l+g)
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
		Fn14996(m, l1, G)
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
			Fn14996(m, l1, q+h)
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
func Fn15001(m *base.Module, l0 int32, l1 int32) {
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
	l = 11356192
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
		Fn15000(m, l1, B)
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
			Fn15000(m, l1, l+g)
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
		Fn15000(m, l1, G)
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
			Fn15000(m, l1, q+h)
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
func Fn15135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn15190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn15211(m *base.Module, l0 int32) int32 {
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
func Fn15242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn15244(m, l0, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	i = *(*int32)(unsafe.Add(b, _consts[140]))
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
	l = Fn15243(m, l0, e, l2, l3)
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
func Fn15340(m *base.Module, l0 int32) int32 {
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
func Fn15435(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[141]))))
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
func Fn15459(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, p, c, q, r, s, h, t, i, u, d, v, j int32
	var w, k, x, l, y, e, z, A, B int32
	_ = A
	n = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if n == 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if s == 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if w == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[143]))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, _consts[144]))
	if g != 0 {
		goto n
	}
o:
	c = 8858368
a:
	m.StepsLeft = b - 1
	q = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn15473(m, c, q)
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
	h = *(*int32)(unsafe.Add(a, _consts[147]))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, _consts[144]))
	if i != 0 {
		goto r
	}
s:
	d = 8858368
c:
	m.StepsLeft = b - 1
	v = Fn18585(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn15483(m, d, v)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = j
	*(*int32)(unsafe.Add(a, _consts[149])) = j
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
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	if k != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, _consts[144]))
	if l != 0 {
		goto w
	}
d:
	e = 8858368
e:
	m.StepsLeft = b - 1
	z = Fn18585(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn15475(m, e, z)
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
func Fn15518(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(f, uint32(e)+uint32(_consts[151])))
	if uint32(l0) < uint32(g) {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(f, uint32(e)+uint32(_consts[152])))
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
func Fn15526(m *base.Module, l0 int32, l1 int32) {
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
func Fn15571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = *(*int32)(unsafe.Add(b, _consts[150]))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, _consts[144]))
	if e != 0 {
		goto h
	}
b:
	c = 8858368
c:
	j = 0
	*(*uint8)(unsafe.Add(b, _consts[146])) = uint8(j)
	m.StepsLeft = a - 1
	k = Fn18585(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn15475(m, c, k)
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
	*(*uint8)(unsafe.Add(b, _consts[146])) = uint8(o)
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn15475(m, l1+16, p)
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
	Fn18325(m, 8624745, 8192, 8729986, 0)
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
func Fn15572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[147]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[144]))
	if e != 0 {
		goto f
	}
g:
	c = 8858368
a:
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(h)
	m.StepsLeft = b - 1
	o = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn15483(m, c, o)
	a = m.M
	b = m.StepsLeft
	if f == h {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = f
	*(*int32)(unsafe.Add(a, _consts[149])) = f
h:
	m.StepsLeft = b
	return 0
i:
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	g = Fn15483(m, l1+16, q)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = g
	*(*int32)(unsafe.Add(a, _consts[149])) = g
	i = 0
k:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	Fn18325(m, 8624745, 8192, 8729944, 0)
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
func Fn15638(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn15588(m, n)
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
	C = *(*int32)(unsafe.Add(b, _consts[72]))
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
	Fn15602(m, c, n)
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
func Fn15649(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn4471(m, l0, l1, 2, 0)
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
	Fn15642(m, l0, c)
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
	Fn4453(m, l0, l1, l2)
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
func Fn15650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn4471(m, l0, l1, 2, 0)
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
	k = Fn15592(m, l0, c, l2)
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
	n = Fn4471(m, l0, l1, l2, l3)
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
func Fn15652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn4471(m, l0, l1, 2, 0)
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
	Fn15598(m, l0, c, l2)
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
	l = Fn4443(m, l0, l1, l2, l3)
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
func Fn15653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn4471(m, l0, l1, 2, 0)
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
	k = Fn15643(m, l0, c, l2, l4)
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
	n = Fn4434(m, l0, l1, l2, l3, l4)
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
func Fn15665(m *base.Module, l0 int32) {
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
	Fn4682(m, j+k*40+8)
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
	Fn4966(m, d)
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
func Fn15671(m *base.Module, l0 int32, l1 int32) {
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
	Fn4505(m, e, 8739926, e)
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
func Fn15680(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8596240, c)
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
	Fn680(m, 1, 8891974, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15719(m *base.Module, l0 int32, l1 int32) {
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
	Fn4505(m, e, 8739926, e)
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
func Fn15732(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4505(m, d, 8739926, d)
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
func Fn15733(m *base.Module, l0 int32, l1 int32) {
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
	Fn15706(m, e, 1)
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
	o = Fn15700(m, e, 1)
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
e:
	l = *(*int32)(unsafe.Add(b, uint32(c-56)))
	n = *(*int32)(unsafe.Add(b, uint32(c-40)))
	if f <= l-n {
		goto f
	}
	goto b
	goto b
}
func Fn15770(m *base.Module, l0 int32, l1 int32) {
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
	Fn15706(m, f, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn15767(m, f)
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
func Fn15782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4995(m)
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
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 12206832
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
	Fn4505(m, f, 8720023, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn15803(m *base.Module, l0 int32) {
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	i = Fn3194(m, f, l0 - -64)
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
func Fn15817(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn15818(m, f-4168)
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
	j = *(*int32)(unsafe.Add(a, _consts[140]))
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
func Fn15853(m *base.Module, l0 int32, l1 int32) {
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
	Fn15803(m, c-4168)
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
	Fn671(m)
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
	n = Fn3174(m, f, g, g)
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
func Fn15858(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
}
func Fn15862(m *base.Module, l0 int32, l1 int32) {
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
	if k != 9638272 {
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
	Fn671(m)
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
	Fn4505(m, g, 8720049, g)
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
func Fn15870(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn3163(m, f)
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
func Fn15881(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8605104, c)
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
	Fn680(m, 1, 8896230, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn15909(m, g-4168)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 12213360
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
	Fn4505(m, e, 8703483, e)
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
func Fn15913(m *base.Module, l0 int32) {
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
	Fn15803(m, d)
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn15918(m *base.Module, l0 int32) {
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
	Fn15803(m, c)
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
	k = Fn3174(m, f, g, g)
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
	Fn4682(m, l0+72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	goto j
}
func Fn15927(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, h, g, 0, j, i)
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
	q = Fn16126(m, p)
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
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn15954(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn710(m, g, 8806630, c)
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
	n = Fn15933(m, f+-64, l)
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
func Fn15999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4966(m, i)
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
func Fn16043(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[154]))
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
	Fn3241(m, f, l0, g, l2)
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
	Fn16037(m, l0-16, l1, l2)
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
func Fn16059(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn16060(m, e, 1)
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
	Fn672(m, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn673(m, 1, c, c, c, c)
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
	Fn16061(m, q, f, l0+16)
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
func Fn16072(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn16060(m, d, 0)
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
	l = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	n = Fn507(m, l, 8548014, 0)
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
	Fn16070(m, l1, f, p)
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
func Fn16099(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	Fn4395(m, l0)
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
	Fn4966(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16125(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, h, j, 0, g, i)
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
	q = Fn16126(m, p)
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
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn16127(m *base.Module, l0 int32, l1 int32) {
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
func Fn16138(m *base.Module, l0 int32) {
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
	Fn4966(m, l)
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
	Fn4966(m, c)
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
func Fn16211(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn16208(m, e)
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
	Fn4505(m, 0, 8719778, c)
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
func Fn16264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16247(m, a+8, l2, l3)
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
func Fn16266(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[156]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[156]))))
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
func Fn16275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[158]))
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
	f = *(*int32)(unsafe.Add(b, _consts[157]))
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
func Fn16303(m *base.Module, l0 int32, l1 int32) {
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
	Fn16300(m, c)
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
func Fn16325(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16331(m *base.Module, l0 int32) int32 {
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
	j = Fn16321(m, l0)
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
	q = Fn16323(m, l0)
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
	o = Fn16322(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
}
func Fn16367(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o int32
	var d int64
	_, _ = i, k
	c = l0 - 8
	d = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2 <= uint64(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[159]))
	if e != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = d - 1
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 13710252
		j = *(*int32)(unsafe.Add(a, _consts[161]))
		*(*int32)(unsafe.Add(a, _consts[161])) = j - g
		k = 13710288
		l = *(*int32)(unsafe.Add(a, _consts[162]))
		*(*int32)(unsafe.Add(a, _consts[162])) = l - 1
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn16410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn16399(m, l0)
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
func Fn16411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, h, i, c, j, k int32
	e = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f <= d {
		m.StepsLeft = b - 1
		g = Fn16398(m, l0, e, l2, l3, l4, l5)
		a = m.M
		b = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = i + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	k = 253
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(k)
	m.StepsLeft = b
	return d
}
func Fn16516(m *base.Module, l0 int32) int32 {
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
	f = *(*int32)(unsafe.Add(b, _consts[159]))
	if f != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[163]))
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
	g = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = 13710252
		k = *(*int32)(unsafe.Add(b, _consts[161]))
		*(*int32)(unsafe.Add(b, _consts[161])) = k - h
		l = 13710288
		n = *(*int32)(unsafe.Add(b, _consts[162]))
		*(*int32)(unsafe.Add(b, _consts[162])) = n - 1
		goto e
	}
f:
	m.StepsLeft = a
	return 0
}
func Fn16542(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[159]))
	if d != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[163]))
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
	e = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	f = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = 13710252
		i = *(*int32)(unsafe.Add(a, _consts[161]))
		*(*int32)(unsafe.Add(a, _consts[161])) = i - f
		j = 13710288
		k = *(*int32)(unsafe.Add(a, _consts[162]))
		*(*int32)(unsafe.Add(a, _consts[162])) = k - 1
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn16551(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_, _, _ = e, k, n
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[159]))
	if g != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 13710252
	l = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = l - i
	n = 13710288
	o = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = o - 1
	goto e
}
func Fn16570(m *base.Module, l0 int32) int32 {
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
	e = Fn16421(m, c)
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
func Fn16633(m *base.Module, l0 int32, l1 int32) int32 {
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
				n = Fn16633(m, l0, l)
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
					r = Fn16633(m, l0, l)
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
				p = Fn16633(m, l0, o)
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
					u = Fn16633(m, l0, o)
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
func Fn16673(m *base.Module, l0 int32, l1 int32) {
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
func Fn16675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		h = Fn16410(m, l0, f, l2, l3, 0)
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
func Fn16676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		h = Fn16410(m, l0, f, l2, l3, l4)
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
func Fn16723(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, a, b, c, e, g, h, i int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+3)))
	a = 1
	b = 7
	c = 9
	e = 15
	g = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+2)))
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
	i = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	return (int32(uint32(base.I32_extend8_s(f<<(uint(a)%32)))>>(uint(b)%32))&c+f)&e | ((int32(uint32(base.I32_extend8_s(g<<(uint(a)%32)))>>(uint(b)%32))&c+g)<<4&240 | ((int32(uint32(base.I32_extend8_s(h<<(uint(a)%32)))>>(uint(b)%32))&c+h)&e<<8 | (int32(uint32(base.I32_extend8_s(i<<(uint(a)%32)))>>(uint(b)%32))&c+i)&e<<12))
}
func Fn16762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn16770(m, e, l2)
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
	j = Fn16839(m, i, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	m.StepsLeft = a
	return j
}
func Fn16809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, j, k, c, l, f, g, n, d int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+242)))
	if h != 0 {
		d = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(e)+376))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+280))
	k = *(*int32)(unsafe.Add(b, uint32(e)+372))
	m.StepsLeft = a - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 1 {
		goto c
	}
	if c&-3 == 0 {
		d = c
		goto a
	}
	f = 1
	g = 8562265
d:
	m.StepsLeft = a - 1
	Fn16295(m, l0, g, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	d = 1
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	f = 23
	g = 8719730
	goto d
}
func Fn16814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		i = Fn16410(m, l0, f, l2, g, g)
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
func Fn16822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, c, f, g int32
	_ = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = k + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 69
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(g)
	m.StepsLeft = b
	return
a:
	e = 0
	m.StepsLeft = b - 1
	i = Fn16410(m, l0, 69, l1, e, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn16829(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn16809(m, f, 31, h, n, h)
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
	Fn16295(m, f, 8788306, e)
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
func Fn16831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, e, c, j, f, k, d, l, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(i)+300))
	if e == 0 {
		goto a
	}
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 == j {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		c = f
		goto b
	}
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if k&3 != 0 {
		goto a
	}
	d = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1+44 == l {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h != 0 {
		d = h
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto d
f:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a
	return g
}
func Fn16872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn16310(m, h, l2, l3)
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
	l = Fn16806(m, d, 192, e, k, 0, i, -7)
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
func Fn16910(m *base.Module, l0 int32, l1 int32) {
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
	e = 8807893
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn16295(m, l0, 8482202, c)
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
	Fn16295(m, l0, 8482947, 0)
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
	j = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[164])))
	e = j
	goto c
}
func Fn16940(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn16410(m, c, 163, l1, l2, 0)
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
func Fn17085(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17111(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn16847(m, l0, i, 0)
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
	p = Fn16847(m, l0, o, 0)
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
	u = Fn17111(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn16777(m, l0, j, e, p, h, u)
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
	l = Fn16828(m, l0, c, d, d)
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
	r = Fn16828(m, l0, f, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto f
}
func Fn17114(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17154(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn16265(m, g, c+g)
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
	Fn16298(m, d, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17210(m *base.Module, l0 int32) {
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
	h = Fn16379(m, l0, 24)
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
	Fn16298(m, d, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn17226(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = Fn17227(m, l0, l1, l2, b)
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
	Fn16300(m, i)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn17258(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn17247(m, b, h)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = c - 1
	Fn16733(m, b, e, e)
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
func Fn17273(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn18600(m, f, l1+e)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*uint32)(unsafe.Add(b, uint32(c))) = uint32(j)
	m.StepsLeft = a - 1
	Fn16233(m, 7, 8491268, c)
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
func Fn17281(m *base.Module, l0 int32, l1 int32) {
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
	Fn17282(m, l0)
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
func Fn17338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn16418(m, i, l1, d, j, 10729)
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
func Fn17347(m *base.Module, l0 int32) int32 {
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
	c = Fn3195(m, o+16, 8766836, 18, g, g)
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
	r = *(*int32)(unsafe.Add(a, _consts[165]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(r+s*12))) = c
	d = c
a:
	m.StepsLeft = b
	return d
c:
	i = *(*int32)(unsafe.Add(a, _consts[165]))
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
func Fn17382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4604(m, l0, 11143, b+4)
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
	Fn4604(m, l0, 11144, b+12)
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
func Fn17525(m *base.Module, l0 int32) {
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
	Fn17526(m, l0)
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
	Fn17521(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn4966(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn17520(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, l0)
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
func Fn17577(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn17590(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[166]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn17599(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	j = Fn507(m, i, 8521327, 0)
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
func Fn17603(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	j = Fn507(m, i, 8521327, 0)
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
func Fn17616(m *base.Module, l0 int32, l1 int32) {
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
	Fn17561(m, f, l1)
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn17623(m *base.Module, l0 int32, l1 int32) {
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
b:
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	o = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17627(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[166]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn17671(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[166]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn17681(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn17687(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[166]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn17712(m *base.Module, l0 int32, l1 int32) {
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
	Fn17583(m, l0, l1, k, 0, c, 1, f)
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	i = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17713(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn17602(m, c, f, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn17736(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[166]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn17755(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn17561(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn17759(m *base.Module, l0 int32, l1 int32) {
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
	Fn17594(m, l1, f)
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn17761(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[9]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8455441, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17770(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17780(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn17788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	f = 13689604
	g = *(*int32)(unsafe.Add(b, _consts[167]))
	*(*int32)(unsafe.Add(b, _consts[167])) = l3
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
	*(*int32)(unsafe.Add(b, _consts[167])) = g
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	l = Fn4458(m, l0, 1, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn3240(m, l, l4, o, c, 1, l5, c, c)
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
func Fn17795(m *base.Module, l0 int32, l1 int32) {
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
	Fn17561(m, o, l1)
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
	e = *(*int32)(unsafe.Add(b, _consts[9]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8455441, f)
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
	l = *(*int32)(unsafe.Add(b, _consts[166]))
	if k == l {
		goto f
	}
	goto h
d:
	h = g + 20
	goto e
}
func Fn17800(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17803(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17839(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[9]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8455441, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17842(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[166]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn17843(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn18572(m, h+o, i+o, n)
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
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4505(m, k, 8455441, k)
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
	v = *(*int32)(unsafe.Add(a, _consts[166]))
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
func Fn17846(m *base.Module, l0 int32, l1 int32) {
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
	Fn17695(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[9]))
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
	n = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	o = Fn528(m, n, -1, 8587997, c)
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
	Fn4505(m, e, 8455441, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17864(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[9]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8455441, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[166]))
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
func Fn17887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn17881(m, 13711736, e, a+16, a)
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
	Fn4682(m, a)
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
func Fn17916(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = 0
	*(*uint16)(unsafe.Add(a, _consts[168])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	*(*uint16)(unsafe.Add(a, _consts[170])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[171])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	c = 1
	*(*uint8)(unsafe.Add(a, _consts[173])) = uint8(c)
	*(*uint8)(unsafe.Add(a, _consts[174])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[175])) = b
	*(*int64)(unsafe.Add(a, _consts[176])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[178])) = d
	return
}
func Fn17921(m *base.Module, l0 int32) int32 {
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
func Fn17934(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, d, g, h, i int32
	f = m.G0
	b = f - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, _consts[179]))
	if e != 0 {
		goto a
	}
	d = 0
b:
	g = *(*int32)(unsafe.Add(c, _consts[180]))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8515931, b)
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
	Fn18325(m, 0, 2, 8912843, b+16)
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
func Fn17937(m *base.Module, l0 int32) {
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
	*(*uint8)(unsafe.Add(a, _consts[181])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[169])) = c
	return
}
func Fn17938(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, q, r, H, s, t, u, c, v, I, J, i, j, K, w int32
	var k, x, g, h, L, y, N, O, z, l, A, n, d, B, C, P int32
	var D, E, F, e, Q, R, o, p int32
	_ = I
	G = *(*int32)(unsafe.Add(a, _consts[169]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4536(m, 13689448, l0, l1)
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
	c = *(*int32)(unsafe.Add(a, _consts[182]))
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
	O = Fn18572(m, h+16, c+16, y)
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
	*(*uint8)(unsafe.Add(a, _consts[181])) = uint8(p)
	*(*int32)(unsafe.Add(a, _consts[169])) = o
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
	I = Fn4520(m, c)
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
func Fn18006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[183])) = i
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
	Fn18325(m, x, 2, 8896141, x)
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
	Fn18325(m, z, 2, 8932043, z)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto m
	}
	m.StepsLeft = a
	return -1
}
func Fn18042(m *base.Module, l0 int32) {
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
	Fn4505(m, c, 8719806, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = c
e:
	m.StepsLeft = a - 1
	Fn4682(m, e)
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
	o = Fn18015(m, l0, n, 1)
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
func Fn18123(m *base.Module, l0 int32) {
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
	Fn1398(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+36)) = 8639364
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = 8428325
	m.StepsLeft = a - 1
	Fn1401(m, 2, b+32)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = 8639364
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 8428174
	m.StepsLeft = a - 1
	Fn1401(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8873475
	*(*int32)(unsafe.Add(c, uint32(b))) = 8575734
	m.StepsLeft = a - 1
	Fn1401(m, 2, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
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
func Fn18131(m *base.Module, l0 int32) int32 {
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
	g = Fn4568(m, c)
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
func Fn18163(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn710(m, e, 8806630, b)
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
func Fn18165(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn710(m, e, 8806630, b)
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
func Fn18166(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn710(m, e, 8806630, b)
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
func Fn18184(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[17]))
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
	i = Fn4574(m, 13712432, d, c)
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
	Fn18598(m, d)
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
func Fn18377(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h int32
	m.StepsLeft = a - 1
	c = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, _consts[185]))
	f = *(*int32)(unsafe.Add(b, _consts[186]))
	if uint32(8388608-(d+f)) <= uint32(c) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[187])) = uint8(g)
		m.StepsLeft = a
		return
	}
	if c != 0 {
		base.MemoryCopy(m, d+22101680, l0, c)
	} else {
	}
	e = c + d
	h = 10
	*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[188]))) = uint8(h)
	*(*int32)(unsafe.Add(b, _consts[185])) = e + 1
	m.StepsLeft = a
	return
}
func Fn18397(m *base.Module, l0 int32) int32 {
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
		h = Fn18408(m, 0, 1000, b+8)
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
func Fn18398(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn18408(m, k, 1, c+8)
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
func Fn18441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[41])) = 58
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
func Fn18442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn18532(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, d, k, l int32
	m.StepsLeft = a - 1
	e = Fn18535(m, l0)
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
	k = *(*int32)(unsafe.Add(b, _consts[189]))
	if l0 == k {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn18598(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn18598(m, l0)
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
	*(*int32)(unsafe.Add(b, _consts[189])) = c
	goto i
}
func Fn18594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn18577(m, c, base.I32_extend8_s(t))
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
func Fn18599(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn18597(m, b)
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
func Fn18606(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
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
func Fn18610(m *base.Module, l0 int32, l1 int32) {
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
func Fn18619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn8514(m, l0, l1)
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
	g = Fn11540(m, l0)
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
	h = Fn8520(m, g, k, 65536, 420)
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
	Fn6758(m, h)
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
	o = *(*int32)(unsafe.Add(b, uint32(j<<3)+uint32(_consts[95])))
	e = o
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	r = *(*int32)(unsafe.Add(b, uint32(l<<3)+uint32(_consts[95])))
	n = r
	goto f
g:
	m.StepsLeft = a - 1
	s = Fn11558(m, 0, g, 4009)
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
	*(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[95]))) = h
	goto j
}
func Fn18625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn18578(m, 8687587, g)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 104, k, k)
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
	u = Fn8908(m, l0, l1)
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
	n = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[190])))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	e = o
	goto h
i:
	m.StepsLeft = a - 1
	p = Fn6725(m, d, e)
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
func Fn18646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn11736(m, 28, 8993003, 0)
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
	Fn11740(m, i, 8993003, i)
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
	l = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[191])))
	g = l
	goto h
}
func Fn18676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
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
	Fn11732(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l7)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, c, c)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l7)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, b, b)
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
	g = Fn10817(m, l0, l1, l2, l13, l12, l11, l10, l5, l6, l9, l8)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
}
func Fn18678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn6626(m, d, 0)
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
	o = Fn6599(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6421(m, c)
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
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, l3, e, e)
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
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn7410(m, c+12, l1, 1)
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
	g = Fn8233(m, d, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8226(m, d)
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
	Fn8226(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn18711(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn690(m, c, g)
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
	Fn673(m, j, k, 0, l, i)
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
	Fn1502(m, n, l2, l1)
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
	Fn672(m, f, f)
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
func Fn18723(m *base.Module, l0 int32, l1 float32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[192]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn710(m, 1, 8806630, c)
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
	l = Fn14801(m, k, l2, l1, float32(0))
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
func Fn18737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	if l1 == 12094564 {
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
	if l1 == 12094564 {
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
func Fn18742(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn710(m, e, 8596240, a)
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
	Fn15618(m, l1, i-56, l2, 5, a+8)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18748(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn710(m, g, 8605104, c)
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
	Fn4505(m, e, 8739926, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn18757(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4505(m, 0, 8719778, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn18764(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn18765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4505(m, e, 8455441, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[166]))
	if j == k {
		goto e
	}
	goto h
c:
	f = l5
	goto d
}
func Fn18830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn8476(m, l2, 8821029, 5, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8482(m, 8585962, k, d)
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
	g = Fn8476(m, l2, 8820023, 4, d)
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
