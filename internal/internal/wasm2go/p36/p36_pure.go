package p36

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p30"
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
			h = Fn6437(m, e, g)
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
		o = Fn6434(m, i)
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
			h = Fn6437(m, e, g)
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
		k = Fn6434(m, c)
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
	l = Fn4878(m, e)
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
	j = Fn4830(m, e)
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
	Fn4832(m, c)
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
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	c = d
	goto a
}
func Fn80(m *base.Module, l0 int32) {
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
	o = 11203380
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
func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, e, d, f, o, C, p, D, q, r, g, s, E int32
	var t, h, F, i, j, u, G, k, H, v, w, x, I, l, y, J int32
	var n int32
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == l2 {
		goto g
	}
	e = 0
	if l1 == e {
		n = e
		goto b
	}
	d = c + 28
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 1 {
		goto i
	}
	r = o
j:
	g = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d != 0 {
		goto k
	}
l:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = E + 16
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j == i {
		l = i
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if G == 1 {
		x = u
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn3096(m, j)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch H - 1 {
	case 0:
		x = k
		goto e
	case 1:
		goto m
	default:
		l = i
	}
d:
	y = l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4378(m, 8494244, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto o
	}
	n = e
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = B
	goto b
a:
	h = 8595730
	goto c
f:
	t = 8595730
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	h = t
	goto c
h:
	if d != 0 {
		goto f
	}
	goto a
p:
	if d == 0 {
		goto a
	}
	goto f
i:
	m.StepsLeft = b - 1
	p = Fn3096(m, f)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 1
	if uint32(q) < uint32((D-q)&255) {
		goto p
	}
	r = p
	goto j
k:
	if g != 0 {
		goto q
	}
	s = 8595730
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto l
q:
	s = 8560667
	goto r
e:
	I = *(*int32)(unsafe.Add(a, uint32(x)+8))
	l = I + 16
	goto d
m:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		goto s
	}
	w = 8455490
t:
	y = w
	goto n
s:
	w = v + 16
	goto t
o:
	m.StepsLeft = b
	return 0
}
func Fn90(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, g, h, i, j, e int32
	f = m.G0
	d = f - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn6434(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	h = Fn4456(m, 11203380, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if h == 0 {
		m.StepsLeft = b - 1
		Fn6435(m, c)
		a = m.M
		b = m.StepsLeft
		e = -1
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[5]))
		e = j - 1
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return e
}
func Fn128(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn126(m, l0+16)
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
	i = Fn127(m, c)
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
	Fn659(m)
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
func Fn131(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn126(m, l0+16)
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
	Fn659(m)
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
	Fn4376(m, f, 8473949, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4862(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn96(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8596192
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
	Fn4376(m, e, 8495126, e)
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
func Fn142(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, c, j, k, f, l, n, g, h, o, p int32
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	if e == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if i&4 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == 0 {
		goto a
	}
	if c&1 != 0 {
		goto b
	}
	f = c
c:
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 1 {
		goto d
	}
	g = e
e:
	h = f + g<<2
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 3 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn140(m, l0, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j+c)))
	f = k
	goto c
d:
	g = l
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn157(m *base.Module, l0 int32) {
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
	Fn4470(m, e)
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
	g = *(*int32)(unsafe.Add(b, _consts[8]))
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
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*int32)(unsafe.Add(b, uint32(i+f))) = 0
	m.StepsLeft = a
	return
}
func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	e = Fn4879(m, i, d*12)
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
func Fn179(m *base.Module, l0 int32, l1 int32) {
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
	Fn4376(m, f, 8482476, f)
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
	Fn659(m)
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
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3191(m, l1, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3192(m, l1, e, l2)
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
	Fn195(m, l0)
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
func Fn200(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var j, k, g, l, n, h, e, b, f, i, o, p, q, r, s, t int32
	var d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		d = l0
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		if k != 8 {
			d = l0
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			l = *(*int32)(unsafe.Add(a, uint32(g)+16))
			n = *(*int32)(unsafe.Add(a, _consts[9]))
			if l != n {
				d = l0
			} else {
				e = l0 + 32
				f = g
				h = e
				b = f
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					o = *(*int32)(unsafe.Add(a, uint32(b)+128))
					p = *(*int32)(unsafe.Add(a, uint32(o)+128))
					if p != 0 {
						q = *(*int32)(unsafe.Add(a, uint32(b)+48))
						*(*int32)(unsafe.Add(a, uint32(q)+32)) = i
						r = *(*int32)(unsafe.Add(a, uint32(b)+128))
						e = b + 48
						f = r
						h = e
						b = f
						continue
					}
					break
					break
				}
				s = *(*int32)(unsafe.Add(a, uint32(b)+48))
				*(*int32)(unsafe.Add(a, uint32(s)+32)) = i
				t = *(*int32)(unsafe.Add(a, uint32(b)+48))
				d = t
			}
		}
	}
	m.StepsLeft = c
	return d
}
func Fn210(m *base.Module, l0 int32, l1 int32) {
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
	Fn209(m, c)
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
	r = Fn203(m, c)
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
	Fn659(m)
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
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, f, i, j, k, l, g, n, o, c, p, q, d, r int32
	_, _ = i, n
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(h)+48))
	if e == 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k)+5)))
	if l&16 != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	n = Fn498(m, g, 8494833, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	f = 0
	m.StepsLeft = a - 1
	i = Fn498(m, f, 8436210, f)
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
b:
	m.StepsLeft = a - 1
	c = Fn4861(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn96(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8598000
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
}
func Fn237(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = b - 1
		Fn659(m)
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
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var s, t, c, d, u, e, v, k, w, f, g, h, l, n, o, i int32
	var p, j, q, r int32
	if l0 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = t
	d = s << 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if u == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if v != l3 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	w = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if w != l2 {
		goto a
	}
	f = 0
	if l2 == f {
		j = f
		goto c
	}
	g = k + 16
	h = l1
	l = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == o {
		goto g
	}
	j = n - o
c:
	if j == 0 {
		r = e
		goto d
	}
a:
	q = 16
	c = c + q
	d = d - q
	goto e
d:
	m.StepsLeft = a
	return r
b:
	r = 0
	goto d
g:
	i = 1
	p = l - i
	if p != 0 {
		g = g + i
		h = h + i
		l = p
		goto f
	}
	j = f
	goto c
}
func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		d = 8528614
		goto a
	}
	if c&1 != 0 {
		d = 8532070
		goto a
	}
	if c&268435456 != 0 {
		d = 8530206
		goto a
	}
	f = 0
	if c&64 == f {
		g = f
		goto b
	}
	d = 8528819
a:
	i = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	*(*int32)(unsafe.Add(e, uint32(b))) = i
	m.StepsLeft = a - 1
	j = Fn4353(m, 0, d, b)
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
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 8417853
a:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	k = Fn4353(m, 0, 8529604, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	f = k
	goto b
d:
	d = 8407563
	goto a
e:
	d = 8496683
	goto a
f:
	d = 8460328
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = *(*int32)(unsafe.Add(b, _consts[10]))
	if e != 0 {
		m.StepsLeft = a - 1
		c = Fn4861(m)
		b = m.M
		a = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = a
			return 0
		}
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = 210453397504
		*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
		base.MemoryCopy(m, c+16, int32(8422398), int32(49))
		g = 0
		*(*uint8)(unsafe.Add(b, uint32(c)+65)) = uint8(g)
		m.StepsLeft = a
		return c
	}
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = h | 536870912
	m.StepsLeft = a
	return 0
}
func Fn267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, C, af, D, E, ag, ah, j, ai, k, aj, l, ak, F, n, al int32
	var q, f, G, H, I, J, r, K, L, N, s, O, P, am, h, o int32
	var Q, c, t, i, d, R, an, ao, ap, aq, ar, as, at, au, e, S int32
	var g, av, T, u, aw, U, v, ax, V, w, ay, W, x, az, X, y int32
	var aA, Y, Z, aB, z, aa, aC, ab, ac, p, aD, A, aE, aF, B, aG int32
	var ad, aH, aI int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ae&1 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if C == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(af+C)))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ag = Fn700(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	j = ag
f:
	if l1&3 == 0 {
		f = l1
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ai == 0 {
		goto p
	}
	k = l1 + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj == 0 {
		h = k
		goto b
	}
	l = l1 + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ak == 0 {
		h = l
		goto b
	}
	F = 3
	n = l1 + F
	if n&F == 0 {
		f = n
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if al == 0 {
		h = n
		goto b
	}
	q = l1 + 4
	if q&3 != 0 {
		h = q
		goto b
	}
	f = q
a:
	G = f - 5
	H = f - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	r = H + I
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = r
		goto q
	}
	N = J
	s = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am != 0 {
		N = P
		s = s + O
		goto r
	}
	h = P
b:
	o = h - l1
s:
	Q = 0
	c = 5381
	t = Q
	i = Q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + t
	R = o + i
	if 8 <= uint32(R) {
		goto u
	}
	g = l1 - i
	switch R - 1 {
	case 0:
		goto v
	case 1:
		X = c
		y = g
		goto g
	case 2:
		goto w
	case 3:
		V = c
		w = g
		goto h
	case 4:
		goto x
	case 5:
		T = c
		u = g
		goto i
	case 6:
		goto y
	default:
		z = c
	}
z:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = aa + (aC|z)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto B
	}
	p = ac + aa
	aD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aD != z|-2147483648 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aE != o {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn6410(m, A+16, l1, o)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		B = p
		goto j
	}
c:
	ab = p + 12
	goto A
d:
	j = l0 + 132
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		j = E
		goto f
	}
	goto o
e:
	m.StepsLeft = b
	return 0
p:
	o = 0
	goto s
C:
	if B != 0 {
		goto D
	}
	ad = 0
E:
	m.StepsLeft = b - 1
	aH = Fn266(m, ad)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	m.StepsLeft = b
	return aH
u:
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	S = 8
	c = an + (ao+(ap+(aq+(ar+(as+(at+(au+c*e)*e)*e)*e)*e)*e)*e)*e
	t = t + S
	i = i - S
	goto t
k:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	z = aB + Y*33
	goto z
g:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	Y = aA + X*33
	Z = y + 1
	goto k
l:
	az = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	X = az + W*33
	y = x + 1
	goto g
h:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	W = ay + V*33
	x = w + 1
	goto l
m:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	V = ax + U*33
	w = v + 1
	goto h
i:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	U = aw + T*33
	v = u + 1
	goto m
y:
	av = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	T = av + c*33
	u = l1 - i + 1
	goto i
v:
	Y = c
	Z = g
	goto k
w:
	W = c
	x = g
	goto l
x:
	U = c
	v = g
	goto m
j:
	goto C
B:
	B = 0
	goto j
D:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = aG
	goto E
}
func Fn268(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	e = *(*int32)(unsafe.Add(b, uint32(i+d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	j = Fn700(m, l0)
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
	o = Fn266(m, n)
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
func Fn287(m *base.Module, l0 int32) int32 {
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
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[12])))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[12]))) = g
	e = d
b:
	*(*int64)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn4372(m, 1, 8391126, 0)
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
	c = Fn6434(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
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
func Fn296(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn297(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn306(m *base.Module, l0 int32) int32 {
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
	h = Fn287(m, b)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(d, uint32(h))) = b
	i = h + 4
	*(*int32)(unsafe.Add(d, _consts[13])) = i
	m.StepsLeft = a
	return i
}
func Fn307(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn312(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))))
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
func Fn326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, k, f, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn324(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	m.StepsLeft = a - 1
	Fn4370(m, 2, 8532357, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	f = k - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4832(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6435(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn328(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn6400(m, d+16)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(z != 0)
d:
	if f != 0 {
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 8475928, 3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	m.StepsLeft = a
	return
e:
	G = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 8460196, 2)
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
	F = Fn6400(m, c+16)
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
	u = Fn4599(m, d+16, j, 8477641, j)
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
	w = Fn4599(m, d+16, k, 8423668, k)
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
	y = Fn4599(m, d+16, n, 8454923, n)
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
	A = Fn4599(m, c+16, p, 8477641, p)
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
	C = Fn4599(m, c+16, q, 8423668, q)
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
	E = Fn4599(m, c+16, s, 8454923, s)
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
func Fn342(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn343(m, g, c+8, g, c)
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
func Fn362(m *base.Module, l0 int32, l1 int32) {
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
	d = 8418074
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4372(m, 16, 8531972, c)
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
	d = 8407571
	goto b
e:
	d = 8496753
	goto b
f:
	d = 8460384
	goto b
}
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l int32
	var n int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	m.StepsLeft = c - 1
	f = Fn4663(m, b+24, e)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn4372(m, 64, 8531398, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
}
func Fn369(m *base.Module, l0 int32, l1 int32) {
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
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, f, B, g, C, l, h, D, i, d, n, o, p, q, j, r int32
	var s, t, k, u, v, E, e, w, F, c, x, G, y, H, I, z int32
	var J, K, L, N, O int32
	if l2&3 == 0 {
		d = l2
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if A == 0 {
		goto d
	}
	f = l2 + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if B == 0 {
		e = f
		goto b
	}
	g = l2 + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		e = g
		goto b
	}
	l = 3
	h = l2 + l
	if h&l == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		e = h
		goto b
	}
	i = l2 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	n = d - 5
	o = d - 4
e:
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
		goto e
	}
	t = q
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E != 0 {
		t = v
		k = k + u
		goto f
	}
	e = v
b:
	w = e - l2
g:
	F = m.G0
	c = F - 32
	m.G0 = c
	x = l3 & 1
	G = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	y = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l2, w, x)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = y
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3&255 | l4<<8
	I = *(*int32)(unsafe.Add(b, uint32(y)+4))
	if I&64 != 0 {
		goto h
	}
	z = 262
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = z
	J = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = K
	m.StepsLeft = a - 1
	N = Fn398(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return N
d:
	w = 0
	goto g
c:
	m.StepsLeft = a
	return 0
h:
	z = 6
	goto i
}
func Fn403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, aa, o, p, A, B, C, q, D, E, F, c, ab, h, ac, i int32
	var ad, G, j, ae, r, e, H, I, J, K, s, L, N, O, t, P int32
	var Q, af, f, R, d, ag, S, T, ah, ai, u, v, aj, U, w, V int32
	var k, l, ak, W, al, am, X, x, Y, y, z, an, Z, ao, n int32
	_ = ah
	g = 0
	if l1 != 24 {
		n = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, _consts[4]))
	if aa == 0 {
		n = g
		goto c
	}
	o = l0
	p = 8600256
	A = 24
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B == C {
		goto i
	}
	E = B - C
j:
	if E != 0 {
		n = g
		goto c
	}
	m.StepsLeft = a - 1
	F = Fn3104(m)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto k
	}
	c = 8523195
l:
	if c&3 == 0 {
		e = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab == 0 {
		goto m
	}
	h = c + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ac == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad == 0 {
		f = i
		goto b
	}
	G = 3
	j = c + G
	if j&G == 0 {
		e = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae == 0 {
		f = j
		goto b
	}
	r = c + 4
	if r&3 != 0 {
		f = r
		goto b
	}
	e = r
a:
	H = e - 5
	I = e - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 4
	K = H + J
	s = I + J
	L = *(*int32)(unsafe.Add(b, uint32(s)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = s
		goto n
	}
	O = K
	t = s
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 1
	Q = O + P
	af = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if af != 0 {
		O = Q
		t = t + P
		goto o
	}
	f = Q
b:
	R = f - c
p:
	m.StepsLeft = a - 1
	d = Fn4668(m, 8600256, 24, c, R, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(b, _consts[17]))
	T = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if T == 0 {
		goto q
	}
	u = T
r:
	v = *(*int32)(unsafe.Add(b, uint32(S)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(S)+12))
	U = *(*int32)(unsafe.Add(b, uint32(v+(aj|u)<<2)))
	if U == -1 {
		goto e
	}
	w = U + v
	V = *(*int32)(unsafe.Add(b, uint32(w)+20))
	if V == d {
		y = w
		goto f
	}
	k = w
	l = V
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ak != u) != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, uint32(l)+12))
	al = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if W != al {
		goto g
	}
	m.StepsLeft = a - 1
	am = Fn6410(m, l+16, d+16, W)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		y = k
		goto f
	}
g:
	X = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if X == -1 {
		goto e
	}
	x = X + v
	Y = *(*int32)(unsafe.Add(b, uint32(x)+20))
	if Y != d {
		k = x
		l = Y
		goto s
	}
	y = x
f:
	z = y
t:
	if z != 0 {
		goto u
	}
	Z = g
v:
	m.StepsLeft = a - 1
	Fn4832(m, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	n = Z
c:
	m.StepsLeft = a
	return n
i:
	q = 1
	D = A - q
	if D != 0 {
		o = o + q
		p = p + q
		A = D
		goto h
	}
	E = 0
	goto j
k:
	c = F + 16
	goto l
m:
	R = 0
	goto p
d:
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a - 1
	ah = Fn4391(m, d)
	b = m.M
	a = m.StepsLeft
	ai = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = ai
	goto r
e:
	z = 0
	goto t
u:
	an = *(*int32)(unsafe.Add(b, uint32(z)))
	Z = an
	goto v
}
func Fn408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, f, l, n, g, o, p, h, i, c, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < e {
		goto a
	}
	f = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn4882(m, l, n, f, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = p
	i = g
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	m.StepsLeft = b
	return j
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = d
	i = k
	goto c
b:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, i+h*c, l1, c)
	goto e
}
func Fn414(m *base.Module, l0 int32, l1 int32) {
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
	Fn4832(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	goto e
}
func Fn418(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4855(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
func Fn428(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn678(m, c, g)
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
	Fn661(m, j, k, 0, l, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(n)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn660(m, f, f)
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
func Fn437(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, u, h, v, c, w, x, i, j, y, k, l, n, o, z int32
	var p, q, d, e, r, A, s, B, C, t int32
	f = 0
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn678(m, c, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		p = j
		goto b
	}
	k = c
	l = 9
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn661(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	q = 11299408
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(q)))
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto i
	}
j:
	q = d + 32
	goto g
d:
	h = 1
	m.StepsLeft = a - 1
	Fn660(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	p = x
	goto b
k:
	m.StepsLeft = a - 1
	B = Fn406(m, p, s, 256)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	t = 2
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
c:
	goto k
h:
	s = 0
	goto c
i:
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r|base.B2i32(A != 1) != 0 {
		s = r
		goto c
	}
	goto j
l:
	t = 3
	goto m
}
func Fn439(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, i, 8417805, i)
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
func Fn468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, d, k, l, c, n, o, p int32
	var q int64
	_, _ = j, o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if g != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	if i == 0 {
		goto d
	}
	j = 11299664
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	if d <= 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[22]))
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	c = k + l*(d-1)
f:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[20])) = n
	*(*int64)(unsafe.Add(a, _consts[24])) = q
	o = 11299664
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = p - 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn4552(m, 11299616)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
	goto g
e:
	c = 0
	goto f
}
func Fn477(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, i, k, 0, h, j)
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
	Fn660(m, d, d)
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
func Fn485(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn698(m, e, 8462991, a)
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
	Fn483(m, l1, 1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	c = Fn4352(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn494(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[25]))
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
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn496(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, h, i, j, f, k int32
	c = *(*int32)(unsafe.Add(a, _consts[26]))
	if c == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = d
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
	Fn4535(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4275(m, c)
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
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn4553(m, c+32)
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
	Fn768(m, e, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, l4)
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
func Fn506(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if f != d {
		goto c
	}
	h = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[29]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	e = Fn777(m, h, q, s, 0, c)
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
	w = Fn4564(m, e, 0)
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
	Fn659(m)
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
	o = Fn4621(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto h
	}
	g = 11205044
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
	goto d
h:
	g = 11204920
	goto i
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	i = v
	goto f
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4352(m, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn499(m, l0, c, l1)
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
	Fn4832(m, c)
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
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn520(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4352(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = h + 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn496(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4575(m, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4372(m, 1, 8528708, c)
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
func Fn521(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[30]))
	if d != c {
		goto e
	}
	r = i
f:
	m.StepsLeft = a - 1
	Fn492(m, r)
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
	Fn4376(m, s, 8489464, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, l0)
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
	Fn4372(m, 16, 8449662, 0)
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
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, A, B, g, C, h, D, o, i, E, j, c, p, q, r, s int32
	var k, t, u, v, l, w, x, F, e, d, f, G, y, H, z int32
	n = 0
	base.MemoryFill(m, l0+4, n, int32(36))
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	A = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(A)
	if l2 != 0 {
		goto c
	}
	z = n
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = z
	m.StepsLeft = a
	return
c:
	if l2&3 == 0 {
		c = l2
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if B == 0 {
		goto e
	}
	g = l2 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		e = g
		goto b
	}
	h = l2 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		e = h
		goto b
	}
	o = 3
	i = l2 + o
	if i&o == 0 {
		c = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		e = i
		goto b
	}
	j = l2 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
a:
	p = c - 5
	q = c - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	k = q + r
	t = *(*int32)(unsafe.Add(b, uint32(k)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = k
		goto f
	}
	v = s
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if F != 0 {
		v = x
		l = l + w
		goto g
	}
	e = x
b:
	d = e - l2
h:
	m.StepsLeft = a - 1
	f = Fn4878(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	y = f + 16
	if d != 0 {
		goto j
	}
k:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(H)
	z = f
	goto d
e:
	d = 0
	goto h
i:
	m.StepsLeft = a
	return
j:
	base.MemoryCopy(m, y, l2, d)
	goto k
}
func Fn539(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, k, f, l, n, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[31]))
	if e != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, _consts[32]))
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
func Fn543(m *base.Module, l0 int32) int32 {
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
			*(*int32)(unsafe.Add(c, _consts[33])) = 8
			i = -1
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		k = Fn6253(m, i, a)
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
func Fn546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, n, t, e, f, g, u, o, h, i, j, p, q, r, k, s int32
	var l, v, w, x, y, c int32
	d = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if n != t {
		c = d
		goto a
	}
	switch n {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(x == y)
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b
	return base.B2i32(v == w)
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == f {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != u {
		c = d
		goto a
	}
	o = 16
	h = 0
	if g == h {
		l = h
		goto b
	}
	i = e + o
	j = f + o
	p = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q == r {
		goto h
	}
	l = q - r
b:
	m.StepsLeft = b
	return base.B2i32(l == 0)
f:
	m.StepsLeft = b
	return 1
h:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto g
	}
	l = h
	goto b
}
func Fn552(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4551(m, k)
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
func Fn572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, e, h, d, i int32
	f = l0
	m.StepsLeft = a - 1
	c = Fn566(m, 12)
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
		d = 11298672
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
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g int32
	d = l0
	m.StepsLeft = c - 1
	b = Fn566(m, 44)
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
	g = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	m.StepsLeft = c
	return b
}
func Fn581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, g, n, h int32
	i = l0
	m.StepsLeft = b - 1
	c = Fn566(m, 28)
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
		f = *(*int32)(unsafe.Add(a, _consts[34]))
		if uint32(e) < uint32(f) {
			g = e
		} else {
			g = f
		}
		h = g
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[34]))
		h = n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b
	return c
}
func Fn585(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn566(m, b<<3+12)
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
func Fn601(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 < c) {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g + 4
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(l) {
		i = d
		j = e
		k = g
		goto c
	}
	f = e
d:
	m.StepsLeft = a - 1
	n = Fn4910(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+12))
	i = h
	j = f
	k = p
c:
	*(*int32)(unsafe.Add(b, uint32(i+k)+16)) = 538976288
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = j
	c = c - 1
	goto a
b:
	f = 4
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn655(m *base.Module, l0 int32) int32 {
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
		f = 8463491
		goto a
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[35])))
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
	f = 8477641
	goto a
d:
	return 8481743
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	return j + 16
}
func Fn659(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, j, k, e, l, f, n int32
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(b, _consts[4]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	c = Fn3099(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a - 1
	Fn4379(m, 8455939, d)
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
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, e, d, g, h, i int32
	var j int64
	f = m.G0
	b = f - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto b
	}
	if e&1 != 0 {
		goto c
	}
	if e&268435456 != 0 {
		goto d
	}
	d = 8417853
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if g == 1 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	Fn4370(m, l0, 8572349, b+16)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto f
	}
g:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	d = 8407563
	goto a
c:
	d = 8496683
	goto a
d:
	d = 8460328
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn4370(m, l0, 8529642, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
f:
	m.StepsLeft = c
	return
}
func Fn675(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e int32
	a = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	if a&2 != 0 {
		if l1 != 0 {
			b = 8407571
		} else {
			b = 8407563
		}
		return b
	}
	if a&1 != 0 {
		if l1 != 0 {
			c = 8496753
		} else {
			c = 8496683
		}
		return c
	}
	if a&268435456 != 0 {
		if l1 != 0 {
			d = 8460384
		} else {
			d = 8460328
		}
		return d
	}
	if l1 != 0 {
		e = 8418074
	} else {
		e = 8417853
	}
	return e
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, k, l, f, n, g, h int32
	i = *(*int32)(unsafe.Add(b, _consts[4]))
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
	k = Fn684(m, l0, l2, l3)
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
	f = Fn679(m, l0, l3)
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
func Fn695(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, d, k, l, g, n int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(f)+4))
		d = j + 16
	} else {
		d = 8595730
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if k != 0 {
		g = 8560667
	} else {
		g = 8595730
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	m.StepsLeft = c - 1
	Fn4372(m, 16, 8432349, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, e int32
	var k, f int64
	c = 0
	m.StepsLeft = b - 1
	g = Fn753(m, l0, c, c, c, l2, l3)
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
func Fn697(m *base.Module, l0 int32) {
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
	Fn4832(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4328(m, j)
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
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, k, h, r, l, e, s, i, j, n, o, c, g, t, u int32
	var p, d, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	f = q - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = f + 12
	e = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		d = e
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		d = e
		goto a
	}
	c = j - 48
	g = i + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = c
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		d = e
		goto a
	}
	c = c*10 + p
	g = g + 1
	goto g
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	y = Fn4449(m, k, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	w = Fn4458(m, k, v, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t == 45 {
		goto j
	}
	if c < 0 {
		d = e
		goto a
	}
k:
	d = 1
	goto a
j:
	if c-1 < 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - c
	goto k
d:
	m.StepsLeft = a
	return
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, A, h, B, i, C, o, j, D, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, E, f, d, g, F, y, G, H, I int32
	var J int32
	_ = I
	z = m.G0
	e = z - 16
	m.G0 = e
	if l2&3 == 0 {
		c = l2
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if A == 0 {
		goto d
	}
	h = l2 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B == 0 {
		f = h
		goto b
	}
	i = l2 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if C == 0 {
		f = i
		goto b
	}
	o = 3
	j = l2 + o
	if j&o == 0 {
		c = j
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if D == 0 {
		f = j
		goto b
	}
	k = l2 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
a:
	p = c - 5
	q = c - 4
e:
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
		goto e
	}
	v = s
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	E = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if E != 0 {
		v = x
		n = n + w
		goto f
	}
	f = x
b:
	d = f - l2
g:
	m.StepsLeft = a - 1
	g = Fn4878(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto h
	}
i:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(G)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	I = Fn4458(m, H, l1, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	d = 0
	goto g
c:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, y, l2, d)
	goto i
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn4878(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	e = d + 16
	if l3 != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+e))) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn4458(m, i, l1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	base.MemoryCopy(m, e, l2, l3)
	goto c
}
func Fn723(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, A, h, B, i, C, o, j, D, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, E, f, d, g, F, y, G, H, I int32
	var J int32
	_ = I
	z = m.G0
	e = z - 16
	m.G0 = e
	if l1&3 == 0 {
		c = l1
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if A == 0 {
		goto d
	}
	h = l1 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B == 0 {
		f = h
		goto b
	}
	i = l1 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if C == 0 {
		f = i
		goto b
	}
	o = 3
	j = l1 + o
	if j&o == 0 {
		c = j
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if D == 0 {
		f = j
		goto b
	}
	k = l1 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
a:
	p = c - 5
	q = c - 4
e:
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
		goto e
	}
	v = s
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	E = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if E != 0 {
		v = x
		n = n + w
		goto f
	}
	f = x
b:
	d = f - l1
g:
	m.StepsLeft = a - 1
	g = Fn4878(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto h
	}
i:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(G)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	I = Fn4456(m, H, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	d = 0
	goto g
c:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, y, l1, d)
	goto i
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn4878(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	e = d + 16
	if l2 != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+e))) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn4456(m, i, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	base.MemoryCopy(m, e, l1, l2)
	goto c
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[36]))
	if h == i {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn363(m, l0, h)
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
func Fn762(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, A, h, B, i, C, o, j, D, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, E, f, d, g, F, y, G, H, I int32
	_ = H
	z = m.G0
	e = z - 16
	m.G0 = e
	if l1&3 == 0 {
		c = l1
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if A == 0 {
		goto d
	}
	h = l1 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B == 0 {
		f = h
		goto b
	}
	i = l1 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if C == 0 {
		f = i
		goto b
	}
	o = 3
	j = l1 + o
	if j&o == 0 {
		c = j
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if D == 0 {
		f = j
		goto b
	}
	k = l1 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
a:
	p = c - 5
	q = c - 4
e:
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
		goto e
	}
	v = s
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	E = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if E != 0 {
		v = x
		n = n + w
		goto f
	}
	f = x
b:
	d = f - l1
g:
	m.StepsLeft = a - 1
	g = Fn4878(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto h
	}
i:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(G)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	m.StepsLeft = a - 1
	H = Fn757(m, l0, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	d = 0
	goto g
c:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, y, l1, d)
	goto i
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn4878(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	e = d + 16
	if l2 != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+e))) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	i = Fn757(m, l0, c)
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
b:
	base.MemoryCopy(m, e, l1, l2)
	goto c
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, B, h, C, i, D, o, j, E, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, F, f, d, g, G, y, z, H int32
	A = m.G0
	e = A - 16
	m.G0 = e
	if l4&3 == 0 {
		c = l4
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	if B == 0 {
		goto d
	}
	h = l4 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		f = h
		goto b
	}
	i = l4 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == 0 {
		f = i
		goto b
	}
	o = 3
	j = l4 + o
	if j&o == 0 {
		c = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E == 0 {
		f = j
		goto b
	}
	k = l4 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
a:
	p = c - 5
	q = c - 4
e:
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
		goto e
	}
	v = s
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		v = x
		n = n + w
		goto f
	}
	f = x
b:
	d = f - l4
g:
	m.StepsLeft = a - 1
	g = Fn4878(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(b, uint32(g)+4)) = 22
	y = g + 16
	if d != 0 {
		goto h
	}
i:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(z)
	*(*int32)(unsafe.Add(b, uint32(g))) = z
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	m.StepsLeft = a - 1
	Fn769(m, l0, l1, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	d = 0
	goto g
c:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, y, l4, d)
	goto i
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, f, i int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn4878(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 22
	e = d + 16
	if l3 != 0 {
		goto b
	}
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+e))) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn769(m, l0, l1, 8520851, 4, c)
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
b:
	base.MemoryCopy(m, e, l2, l3)
	goto c
}
func Fn784(m *base.Module) {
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
			f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[37])))
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if d != 0 {
					g = *(*int32)(unsafe.Add(b, uint32(d)+12))
					m.StepsLeft = a - 1
					Fn6435(m, d)
					b = m.M
					a = m.StepsLeft
					d = g
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[37]))) = 0
			c = c + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, _consts[38])) = 0
	m.StepsLeft = a
	return
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, g, c, h, i, z, A, j, B, C, D, E, F, G, am int32
	var H, I, k, d, l, n, J, K, o, L, N, O, P, Q, R, an int32
	var S, T, p, e, q, r, U, V, s, W, X, Y, Z, aa, ab, ao int32
	var ac, ad, t, f, u, v, ae, af, w, ag, ah, ai, aj, ak, al, ap int32
	if uint32(l1) < 7 {
		goto a
	}
	x = 8568940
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
	S = 8568948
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
	ac = 8568948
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
	H = 8568940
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
func Fn828(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn831(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, h, j int32
	var c, i int64
	if l2 == 88 {
		e = 8663440
	} else {
		e = 8663408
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
func Fn835(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, d, i, j, k, f, l, n, o, p int32
	_ = k
	e = *(*int32)(unsafe.Add(b, _consts[39]))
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
	l = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	Fn4468(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	Fn4875(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[39])) = 0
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
	k = Fn6285(m, j+16)
	b = m.M
	a = m.StepsLeft
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, d, g, h, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(e) <= uint32(d) {
		goto a
	}
	if uint32(e) < uint32(l2+d) {
		goto b
	}
	b = l2
c:
	if b != 0 {
		goto d
	}
e:
	return 0
d:
	if b != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + b
	return b
a:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	h = g | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(h)
	goto e
b:
	b = e - d
	goto c
f:
	base.MemoryCopy(m, l1, d+f+16, b)
	goto g
}
func Fn874(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, f, g, d, j, k int32
	m.StepsLeft = a - 1
	c = Fn4854(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	i = *(*int32)(unsafe.Add(b, _consts[40]))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if l0 == 4 {
		goto b
	}
	f = 8519854
c:
	if l0 == 1 {
		goto d
	}
	g = f
e:
	m.StepsLeft = a - 1
	d = Fn3026(m, 8664144, c, e, g)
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
	f = 8519862
	goto c
d:
	g = 8519748
	goto e
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, f, g, e, k, l, d, n, o, p, q int32
	m.StepsLeft = b - 1
	c = Fn4885(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l2 != 0 {
		goto b
	}
c:
	if l0 == 4 {
		goto d
	}
	f = 8519854
e:
	if l0 == 1 {
		goto f
	}
	g = f
g:
	m.StepsLeft = b - 1
	e = Fn3026(m, 8664180, c, 0, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = l | 2
	m.StepsLeft = b - 1
	d = Fn874(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = e
		o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
		p = o | 16
		*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(p)
		q = *(*int32)(unsafe.Add(a, uint32(d)+84))
		*(*int32)(unsafe.Add(a, uint32(d)+84)) = q | 128
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	i = Fn4886(m, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto c
d:
	f = 8519862
	goto e
f:
	g = 8519748
	goto g
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, d int64
	var e, f, u, g, v, w, x, y, o, h, p, q, i, j, k, c int32
	var r, l, n, s int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	d = t
	e = 8
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = u + e
	v = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if l1 != v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if l2 != w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	o = x + y
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(h == 0)|base.B2i32(h != p) != 0 {
		l = h
		n = p
		goto b
	}
	q = 1
	i = l3 + q
	j = o + q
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
	r = 1
	if c == k {
		i = i + r
		j = j + r
		goto f
	}
	l = c
	n = k
b:
	if l-n == 0 {
		s = f
		goto c
	}
a:
	d = d - 1
	e = e + 20
	f = f + 1
	goto d
g:
	m.StepsLeft = b
	return s
c:
	goto g
e:
	s = -9999999
	goto c
}
func Fn902(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = Fn893(m, l1, l0, 0)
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
	A = Fn893(m, l1, l0, e)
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
func Fn909(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, g, h, d, i, j, k, l, n int32
	e = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	c = Fn901(m, e, l1)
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
	k = Fn4886(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
	m.StepsLeft = b - 1
	Fn934(m, c)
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
	Fn4832(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn920(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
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
func Fn922(m *base.Module, l0 int32) int64 {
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
func Fn932(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, f, B, g, C, n, h, D, i, c, o, p, q, r, j, s int32
	var t, u, k, v, w, E, d, x, y, F, G, H, e, I, l, z int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if A == 0 {
		goto c
	}
	f = l1 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if B == 0 {
		d = f
		goto b
	}
	g = l1 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		d = g
		goto b
	}
	n = 3
	h = l1 + n
	if h&n == 0 {
		c = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		d = h
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
a:
	o = c - 5
	p = c - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	j = p + q
	s = *(*int32)(unsafe.Add(b, uint32(j)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = j
		goto d
	}
	u = r
	k = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E != 0 {
		u = w
		k = k + v
		goto e
	}
	d = w
b:
	x = d - l1
f:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if y != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	G = Fn4886(m, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = G
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != x {
		goto k
	}
	m.StepsLeft = a
	return
c:
	x = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn4832(m, y)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+60)) = 0
		goto h
	}
i:
	m.StepsLeft = a
	return
k:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1+e))))
	if uint32(l-97) < 26 {
		goto l
	}
	z = l
m:
	*(*uint8)(unsafe.Add(b, uint32(I+e))) = uint8(z)
	e = e + 1
	goto j
l:
	z = l & 95
	goto m
}
func Fn939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var X, g, Y, h, Z, z, i, aa, p, c, A, B, C, D, q, E int32
	var F, G, r, H, I, ab, e, j, ac, k, ad, l, ae, J, n, af int32
	var s, d, K, L, N, O, t, P, Q, R, u, S, T, ag, f, o int32
	var U, v, w, x, y, ah, ai, V, W int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if X == 0 {
		goto e
	}
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if Y == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Z == 0 {
		e = h
		goto b
	}
	z = 3
	i = l0 + z
	if i&z == 0 {
		c = i
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aa == 0 {
		e = i
		goto b
	}
	p = l0 + 4
	if p&3 != 0 {
		e = p
		goto b
	}
	c = p
a:
	A = c - 5
	B = c - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	q = B + C
	E = *(*int32)(unsafe.Add(b, uint32(q)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = q
		goto f
	}
	G = D
	r = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ab != 0 {
		G = I
		r = r + H
		goto g
	}
	e = I
b:
	j = e - l0
h:
	if l1&3 == 0 {
		d = l1
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ac == 0 {
		goto i
	}
	k = l1 + 1
	if k&3 == 0 {
		d = k
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ad == 0 {
		f = k
		goto d
	}
	l = l1 + 2
	if l&3 == 0 {
		d = l
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ae == 0 {
		f = l
		goto d
	}
	J = 3
	n = l1 + J
	if n&J == 0 {
		d = n
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if af == 0 {
		f = n
		goto d
	}
	s = l1 + 4
	if s&3 != 0 {
		f = s
		goto d
	}
	d = s
c:
	K = d - 5
	L = d - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	O = K + N
	t = L + N
	P = *(*int32)(unsafe.Add(b, uint32(t)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = t
		goto j
	}
	R = O
	u = t
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ag != 0 {
		R = T
		u = u + S
		goto k
	}
	f = T
d:
	o = f - l1
l:
	if l0 == l1 {
		goto m
	}
	if uint32(j) < uint32(o) {
		goto n
	}
	U = o
o:
	v = l0
	w = l1
	x = U
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == 0 {
		goto q
	}
	y = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[41]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[41]))))
	if V == W {
		v = v + y
		w = w + y
		x = x - y
		goto p
	}
	m.StepsLeft = a
	return V - W
e:
	j = 0
	goto h
i:
	o = 0
	goto l
m:
	m.StepsLeft = a
	return 0
n:
	U = j
	goto o
q:
	m.StepsLeft = a
	return j - o
}
func Fn960(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var g, d, h, i, e, j, k, f, l int32
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 2147483648 <= uint64(c) {
		m.StepsLeft = b - 1
		Fn956(m)
		a = m.M
		b = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return -1
	}
	d = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = -4
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i & e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j & e
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if k != 0 {
		f = 3
	} else {
		f = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l & -4
	m.StepsLeft = b
	return 0
}
func Fn968(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, d, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-16)))
	k = *(*int32)(unsafe.Add(a, uint32(c-8)))
	m.StepsLeft = b - 1
	Fn958(m, l1, j, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	m.StepsLeft = b
	return
}
func Fn985(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, e int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if f == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[40]))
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
	c = Fn4830(m, 24)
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
func Fn993(m *base.Module, l0 int32) int32 {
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
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto o
	}
	goto l
n:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
o:
	m.StepsLeft = a
	return 0
}
func Fn997(m *base.Module, l0 int32) {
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
	Fn6435(m, e)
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
	Fn4468(m, g)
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
func Fn1001(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, d, A, g, B, h, C, n, i, D, j, c, o, p, q, r int32
	var k, s, t, u, l, v, w, E, e, x, F, f, G, H, I, J int32
	var K, y int32
	_ = H
	z = m.G0
	d = z - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto e
	}
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		e = h
		goto b
	}
	n = 3
	i = l0 + n
	if i&n == 0 {
		c = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == 0 {
		e = i
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
a:
	o = c - 5
	p = c - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	k = p + q
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = k
		goto f
	}
	u = r
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if E != 0 {
		u = w
		l = l + v
		goto g
	}
	e = w
b:
	x = e - l0
h:
	F = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	f = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, x, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = 1716
	m.StepsLeft = a - 1
	H = Fn4442(m, 11210368, f, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	y = K - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = y
	if y != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6435(m, f)
	b = m.M
	a = m.StepsLeft
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	x = 0
	goto h
c:
	m.StepsLeft = a
	return
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn3037(m, l0, 8, 0, b+12)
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
	Fn2966(m, l0, 8446288, 2, 1, 56, 8446248, 0)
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
func Fn1004(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3037(m, l0, d, 0, b+d)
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
	Fn2966(m, l0, 8446288, 2, 1, 56, 8446248, 0)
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
func Fn1008(m *base.Module, l0 int32) {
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
func Fn1009(m *base.Module, l0 int32) {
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
	Fn4832(m, d)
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
	Fn4832(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6435(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6435(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1018(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, i, f, j, g, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j - 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn1014(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn77(m, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1079(m *base.Module, l0 int32) {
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
func Fn1083(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aw, S, T, l, d, e, n, U, o, p, q, r, ax, ay, V int32
	var W, X, Y, Z, aa, s, t, u, f, g, v, ab, w, x, y, z int32
	var az, aA, ac, ad, ae, af, ag, ah, A, B, C, h, i, D, ai, E int32
	var F, G, H, aB, aC, aj, ak, al, am, an, ao, I, J, K, j, k int32
	var L, ap, N, O, P, Q, aD, aE, aq, ar, as, at, au, av, R, aF int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = aw - 9
	if int32(1)<<(uint(S)%32)&8388639 != 0 {
		goto g
	}
	T = 0
h:
	if T != 0 {
		goto b
	}
	l = 8499889
	m.StepsLeft = a - 1
	d = Fn6423(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn6423(m, l)
	b = m.M
	a = m.StepsLeft
	if c == l {
		goto i
	}
	if uint32(d) < uint32(e) {
		goto j
	}
	n = e
k:
	if 2 < uint32(n) {
		goto l
	}
	U = n
m:
	o = c
	p = l
	q = U
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto o
	}
	r = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[41]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[41]))))
	if V == W {
		o = o + r
		p = p + r
		q = q - r
		goto n
	}
	s = V - W
c:
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = 8497225
	m.StepsLeft = a - 1
	f = Fn6423(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn6423(m, u)
	b = m.M
	a = m.StepsLeft
	if t == u {
		goto p
	}
	if uint32(f) < uint32(g) {
		goto q
	}
	v = g
r:
	if 2 < uint32(v) {
		goto s
	}
	ab = v
t:
	w = t
	x = u
	y = ab
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto v
	}
	z = 1
	az = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[41]))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[41]))))
	if ac == ad {
		w = w + z
		x = x + z
		y = y - z
		goto u
	}
	A = ac - ad
d:
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	C = 8401792
	m.StepsLeft = a - 1
	h = Fn6423(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn6423(m, C)
	b = m.M
	a = m.StepsLeft
	if B == C {
		goto w
	}
	if uint32(h) < uint32(i) {
		goto x
	}
	D = i
y:
	if 2 < uint32(D) {
		goto z
	}
	ai = D
A:
	E = B
	F = C
	G = ai
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto C
	}
	H = 1
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[41]))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[41]))))
	if aj == ak {
		E = E + H
		F = F + H
		G = G - H
		goto B
	}
	I = aj - ak
e:
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = 8469116
	m.StepsLeft = a - 1
	j = Fn6423(m, J)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn6423(m, K)
	b = m.M
	a = m.StepsLeft
	if J == K {
		goto D
	}
	if uint32(j) < uint32(k) {
		goto E
	}
	L = k
F:
	if 2 < uint32(L) {
		goto G
	}
	ap = L
H:
	N = J
	O = K
	P = ap
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto J
	}
	Q = 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[41]))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[41]))))
	if aq == ar {
		N = N + Q
		O = O + Q
		P = P - Q
		goto I
	}
	R = aq - ar
f:
	if R != 0 {
		goto b
	}
a:
	aF = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = aF + 2
b:
	m.StepsLeft = a
	return
g:
	T = base.B2i32(uint32(S) <= 23)
	goto h
i:
	s = 0
	goto c
j:
	n = d
	goto k
l:
	U = 2
	goto m
o:
	X = 2
	if uint32(X) < uint32(d) {
		goto K
	}
	Y = d
L:
	Z = 2
	if uint32(Z) < uint32(e) {
		goto M
	}
	aa = e
N:
	s = Y - aa
	goto c
K:
	Y = X
	goto L
M:
	aa = Z
	goto N
p:
	A = 0
	goto d
q:
	v = f
	goto r
s:
	ab = 2
	goto t
v:
	ae = 2
	if uint32(ae) < uint32(f) {
		goto O
	}
	af = f
P:
	ag = 2
	if uint32(ag) < uint32(g) {
		goto Q
	}
	ah = g
R:
	A = af - ah
	goto d
O:
	af = ae
	goto P
Q:
	ah = ag
	goto R
w:
	I = 0
	goto e
x:
	D = h
	goto y
z:
	ai = 2
	goto A
C:
	al = 2
	if uint32(al) < uint32(h) {
		goto S
	}
	am = h
T:
	an = 2
	if uint32(an) < uint32(i) {
		goto U
	}
	ao = i
V:
	I = am - ao
	goto e
S:
	am = al
	goto T
U:
	ao = an
	goto V
D:
	R = 0
	goto f
E:
	L = j
	goto F
G:
	ap = 2
	goto H
J:
	as = 2
	if uint32(as) < uint32(j) {
		goto W
	}
	at = j
X:
	au = 2
	if uint32(au) < uint32(k) {
		goto Y
	}
	av = k
Z:
	R = at - av
	goto f
W:
	at = as
	goto X
Y:
	av = au
	goto Z
}
func Fn1096(m *base.Module, l0 int32, l1 int32) {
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
func Fn1112(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4291(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn4438(m, f)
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
	j = Fn4449(m, d, 8483418, 13, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1238(m, l0-24, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4449(m, d, 8485336, 8, c)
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
func Fn1116(m *base.Module, l0 int32) {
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
	Fn930(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4266(m, l0)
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
	Fn4832(m, c)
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
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn1117(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, e, j, f, k, d, l, g int32
	m.StepsLeft = a - 1
	c = Fn4291(m, l0)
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
	Fn1249(m, l0-16, d)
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
	f = Fn4438(m, c)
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
func Fn1122(m *base.Module, l0 int32) int32 {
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
	c = Fn4878(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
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
	Fn4262(m, i, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4862(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn96(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 9216832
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
	Fn4376(m, e, 8495126, e)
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
func Fn1134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, i, f, j, k, l, g int32
	d = *(*int32)(unsafe.Add(b, _consts[43]))
	if d != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[43])) = e
	c = *(*int32)(unsafe.Add(b, _consts[44]))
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
	Fn4535(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[44])) = g
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	Fn4832(m, d)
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
	Fn4275(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1163(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, _consts[45]))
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
	Fn935(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[45])) = 0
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
	*(*int32)(unsafe.Add(b, _consts[45])) = c
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn935(m, c)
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
func Fn1188(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn1178(m, c+12, j)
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
	Fn4376(m, 0, 8409840, c)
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
	Fn659(m)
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
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn923(m, s, 0)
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
	Fn905(m, c, f)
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
	Fn1171(m, n)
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
	x = Fn902(m, f, w, e+12, g, g)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(c)+176))
	z = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn905(m, c, y+z)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	m.StepsLeft = b - 1
	Fn905(m, c, base.I64_extend_i32_s(j*3600)+(f+base.I64_extend_i32_s(k)))
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn1234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, B, e, c, p, W, aF, aG, aH, aI, aJ, aK, aL, aM, h int32
	var X, l, aN, Y, C, aO, Z, D, aP, aa, E, aQ, ab, F, aR, ac int32
	var G, aS, ad, ae, aT, H, af, aU, ag, ah, s, aV, I, aW, aX, t int32
	var J, K, ai, f, d, q, aj, aY, aZ, a0, a1, a2, a3, a4, a5, i int32
	var ak, n, a6, al, L, a7, am, N, a8, an, O, a9, ao, P, ba, ap int32
	var Q, bb, aq, ar, bc, R, as, bd, at, au, u, be, S, bf, bg, v int32
	var bh, bi, bj, j, bk, w, bl, x, bm, y, bn, z, bo, T, o, av int32
	var aw, ax, ay, U, az, aA, aB, V, aC, aD, bp, r, aE, bq, br, bs int32
	var k int32
	g = 0
	A = 8483418
	B = 13
	e = 5381
	c = g
	p = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = B + p
	if 8 <= uint32(W) {
		goto u
	}
	l = A - p
	switch W - 1 {
	case 0:
		goto v
	case 1:
		ac = e
		G = l
		goto f
	case 2:
		goto w
	case 3:
		aa = e
		E = l
		goto g
	case 4:
		goto x
	case 5:
		Y = e
		C = l
		goto h
	case 6:
		goto y
	default:
		H = e
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = af + (aU|H)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto B
	}
	s = ah + af
	aV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aV != H|-2147483648 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aW != B {
		goto d
	}
	m.StepsLeft = b - 1
	aX = Fn6410(m, I+16, A, B)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		t = s
		goto i
	}
d:
	ag = s + 12
	goto A
a:
	m.StepsLeft = b
	return k
C:
	if t == 0 {
		k = g
		goto a
	}
	J = 8485336
	K = 8
	ai = 0
	f = 5381
	d = ai
	q = ai
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = K + q
	if 8 <= uint32(aj) {
		goto E
	}
	n = J - q
	switch aj - 1 {
	case 0:
		goto F
	case 1:
		ap = f
		Q = n
		goto j
	case 2:
		goto G
	case 3:
		an = f
		O = n
		goto k
	case 4:
		goto H
	case 5:
		al = f
		L = n
		goto l
	case 6:
		goto I
	default:
		R = f
	}
J:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = as + (bd|R)<<2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == -1 {
		goto L
	}
	u = au + as
	be = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if be != R|-2147483648 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if S == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bf != K {
		goto e
	}
	m.StepsLeft = b - 1
	bg = Fn6410(m, S+16, J, K)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		v = u
		goto m
	}
e:
	at = u + 12
	goto K
u:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	h = 33
	X = 8
	e = aF + (aG+(aH+(aI+(aJ+(aK+(aL+(aM+e*h)*h)*h)*h)*h)*h)*h)*h
	c = c + X
	p = p - X
	goto t
n:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	H = aT + ad*33
	goto z
f:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ad = aS + ac*33
	ae = G + 1
	goto n
o:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ac = aR + ab*33
	G = F + 1
	goto f
g:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ab = aQ + aa*33
	F = E + 1
	goto o
p:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	aa = aP + Z*33
	E = D + 1
	goto g
h:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	Z = aO + Y*33
	D = C + 1
	goto p
y:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	Y = aN + e*33
	C = A - p + 1
	goto h
v:
	ad = e
	ae = l
	goto n
w:
	ab = e
	F = l
	goto o
x:
	Z = e
	D = l
	goto p
i:
	goto C
B:
	t = 0
	goto i
M:
	if v == 0 {
		k = g
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bh != 4 {
		k = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(bi-4) < 4294967293 {
		k = g
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if bj != 6 {
		k = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = j + 16
	if w&3 == 0 {
		o = w
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bl == 0 {
		goto N
	}
	x = j + 17
	if x&3 == 0 {
		o = x
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bm == 0 {
		r = x
		goto c
	}
	y = j + 18
	if y&3 == 0 {
		o = y
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bn == 0 {
		r = y
		goto c
	}
	z = j + 19
	if z&3 == 0 {
		o = z
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bo == 0 {
		r = z
		goto c
	}
	T = j + 20
	if T&3 != 0 {
		r = T
		goto c
	}
	o = T
b:
	av = o - 5
	aw = o - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	U = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = U
		goto O
	}
	aB = ay
	V = U
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bp != 0 {
		aB = aD
		V = V + aC
		goto P
	}
	r = aD
c:
	aE = r - w
Q:
	if bk != aE {
		k = g
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	br = Fn1231(m, bq, j, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto R
	}
	k = br
	goto a
E:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	i = 33
	ak = 8
	f = aY + (aZ+(a0+(a1+(a2+(a3+(a4+(a5+f*i)*i)*i)*i)*i)*i)*i)*i
	d = d + ak
	q = q - ak
	goto D
q:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	R = bc + aq*33
	goto J
j:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aq = bb + ap*33
	ar = Q + 1
	goto q
r:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	ap = ba + ao*33
	Q = P + 1
	goto j
k:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	ao = a9 + an*33
	P = O + 1
	goto r
s:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	an = a8 + am*33
	O = N + 1
	goto k
l:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	am = a7 + al*33
	N = L + 1
	goto s
I:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	al = a6 + f*33
	L = J - q + 1
	goto l
F:
	aq = f
	ar = n
	goto q
G:
	ao = f
	P = n
	goto r
H:
	am = f
	N = n
	goto s
m:
	goto M
L:
	v = 0
	goto m
N:
	aE = 0
	goto Q
R:
	m.StepsLeft = b
	return 0
}
func Fn1235(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn1234(m, c+12, k)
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
	Fn4376(m, e, 8410533, e)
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
	Fn659(m)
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
func Fn1246(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q, r, s int32
	var t, u int32
	_ = r
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 7 {
		goto c
	}
	g = 6
	h = 9
	i = f
	j = 1
d:
	m.StepsLeft = a - 1
	Fn661(m, h, j, 0, g, i)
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
	q = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	r = Fn707(m, l1, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn1247(m, t-16, p)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn660(m, d, d)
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
func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k int32
	_ = e
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	e = Fn707(m, l0, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn931(m, l1+72)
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
func Fn1262(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	l = Fn707(m, l1, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	p = Fn931(m, o)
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
	Fn659(m)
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
	Fn1171(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1264(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn659(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	e = Fn123(m, p)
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
func Fn1269(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, o, C, c, D, h, E, i, F, p, j, G, k, d, q int32
	var r, s, t, l, u, v, w, n, x, y, H, f, e, g, I, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn1139(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if o != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
e:
	c = *(*int32)(unsafe.Add(b, uint32(o)))
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D == 0 {
		goto g
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if F == 0 {
		f = i
		goto b
	}
	p = 3
	j = c + p
	if j&p == 0 {
		d = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	q = d - 5
	r = d - 4
h:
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
		goto h
	}
	w = t
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		w = y
		n = n + x
		goto i
	}
	f = y
b:
	e = f - c
j:
	m.StepsLeft = a - 1
	g = Fn4878(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(e+z))) = uint8(J)
	goto f
g:
	e = 0
	goto j
k:
	base.MemoryCopy(m, z, c, e)
	goto l
}
func Fn1281(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, g, i, e, p, q, c, j, k, f, r, s, t, u, v int32
	var l, w, d, x, h, y, z int32
	var A int64
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = n
	i = 0
	e = o
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		m.StepsLeft = a
		return
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p&4 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+20))
	c = q
	j = e + 24
g:
	if c == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if base.B2i32(k == 0)|base.B2i32(k == 10) != 0 {
		goto c
	}
	f = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch r - 3 {
	case 0:
		goto h
	default:
		d = f
	case 2:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 8:
		goto l
	case 13:
		goto m
	case 15:
		goto n
	}
a:
	h = d
d:
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn1185(m, y, c, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto o
	}
c:
	g = g - 1
	i = c
	e = j
	goto e
f:
	c = i
	j = e + 16
	goto g
b:
	h = 1
	goto d
n:
	m.StepsLeft = a - 1
	x = Fn6410(m, c+16, 8481117, 18)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(x == 0)
	goto d
m:
	l = 16
	m.StepsLeft = a - 1
	w = Fn6410(m, c+l, 8481136, l)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(w == 0)
	goto a
l:
	m.StepsLeft = a - 1
	v = Fn6410(m, c+16, 8427144, 11)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	d = f
	goto a
k:
	A = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if A == 7809653462537629289 {
		goto b
	}
	d = f
	goto a
h:
	m.StepsLeft = a - 1
	u = Fn6410(m, c+16, 8499630, 3)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	d = f
	goto a
j:
	m.StepsLeft = a - 1
	t = Fn6410(m, c+16, 8404451, 7)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	d = f
	goto a
i:
	m.StepsLeft = a - 1
	s = Fn6410(m, c+16, 8402511, 5)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		d = f
		goto a
	}
	goto b
o:
	m.StepsLeft = a
	return
}
func Fn1287(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, j, k, l, c int32
	var f, g, h, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(b-20)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b-24)))
		f = *(*int64)(unsafe.Add(a, uint32(e)+176))
		g = *(*int64)(unsafe.Add(a, uint32(d)+176))
		if f == g {
			h = *(*int64)(unsafe.Add(a, uint32(d)+48))
			i = *(*int64)(unsafe.Add(a, uint32(e)+48))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b-6))))
			if j == 1 {
				c = base.B2i32(h < i)
			} else {
				c = base.B2i32(h <= i)
			}
		} else {
			c = base.B2i32(g <= f)
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		l = *(*int32)(unsafe.Add(a, uint32(b-12)))
		c = base.B2i32(l <= k)
	}
	return 0 - c
}
func Fn1292(m *base.Module, l0 int32) {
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
	l = Fn928(m, g)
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
	Fn1286(m, l0)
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
	Fn926(m, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	Fn1171(m, j)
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
	Fn1291(m, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1309(m *base.Module, l0 int32) {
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
	g = Fn4407(m, h, 8488249, 27)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8389393
	if b != 0 {
		goto d
	}
	i = 8447764
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn6185(m, 0, 2, 8450909, d)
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
	Fn4832(m, b)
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
func Fn1310(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn4407(m, h, 8488249, 27)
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
	i = 8447764
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn4376(m, 0, 8450909, d)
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
	Fn4832(m, b)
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
func Fn1312(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4449(m, k, 8488249, 27, c)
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
func Fn1373(m *base.Module, l0 int32, l1 int32) {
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
func Fn1375(m *base.Module, l0 int32, l1 int32) {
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
func Fn1399(m *base.Module, l0 int32) int64 {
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
func Fn1401(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn1554(m, l0+d, 8)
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
	j = Fn4456(m, l1, b)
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
func Fn1536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, i, L, N, u, j, k, v, d, c, g, w, O, P, Q int32
	var R, S, T, U, V, e, x, f, W, y, l, X, z, n, Y, A int32
	var o, Z, B, p, aa, C, q, ab, D, E, ac, r, F, ad, G, H int32
	var h, ae, s, af, ag, t, ah, I, ai int32
	var aj int64
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == 1 {
		goto i
	}
	m.StepsLeft = b - 1
	i = Fn1549(m, 9217636)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9217636
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = N + 44
	j = 8480866
	k = 8
	v = 0
	d = 5381
	c = v
	g = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = k + g
	if 8 <= uint32(w) {
		goto l
	}
	f = j - g
	switch w - 1 {
	case 0:
		goto m
	case 1:
		C = d
		q = f
		goto b
	case 2:
		goto n
	case 3:
		A = d
		o = f
		goto c
	case 4:
		goto o
	case 5:
		y = d
		l = f
		goto d
	case 6:
		goto p
	default:
		r = d
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	G = F + (ad|r)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto s
	}
	h = H + F
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ae != r|-2147483648 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af != k {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn6410(m, s+16, j, k)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		t = h
		goto e
	}
a:
	G = h + 12
	goto r
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l1-8)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b
	return
t:
	if t != 0 {
		goto u
	}
	I = 0
v:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ai)
	m.StepsLeft = b
	return
l:
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	e = 33
	x = 8
	d = O + (P+(Q+(R+(S+(T+(U+(V+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + x
	g = g - x
	goto k
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	r = ac + D*33
	goto q
b:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	D = ab + C*33
	E = q + 1
	goto f
g:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	C = aa + B*33
	q = p + 1
	goto b
c:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = Z + A*33
	p = o + 1
	goto g
h:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = Y + z*33
	o = n + 1
	goto c
d:
	X = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	z = X + y*33
	n = l + 1
	goto h
p:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	y = W + d*33
	l = j - g + 1
	goto d
m:
	D = d
	E = f
	goto f
n:
	B = d
	p = f
	goto g
o:
	z = d
	n = f
	goto h
e:
	goto t
s:
	t = 0
	goto e
u:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	I = ah
	goto v
}
func Fn1546(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4411(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a - 1
	j = Fn4291(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn4438(m, j)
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
	p = Fn4456(m, o, c)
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
	Fn659(m)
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
func Fn1552(m *base.Module, l0 int32) int32 {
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
	Fn4270(m, c, l0)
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
func Fn1627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, h, i, u, j, k, v, w, l, n, o, c, p, q, r int32
	var x, g, s, y, e, z, t int32
	var A int64
	f = l1 + 32
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d = Fn4489(m, l1, f)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 12 {
		goto d
	}
	j = d
	k = h
e:
	if k&255 == 0 {
		goto f
	}
	o = j
g:
	c = o
h:
	if c == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p&65280 == 0 {
		e = c
		goto a
	}
	if p&255 == 10 {
		goto j
	}
	g = c
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
	e = g
a:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	t = z
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	m.StepsLeft = b
	return
c:
	c = 0
	goto h
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	j = i
	k = u
	goto e
f:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	w = Fn4485(m, l1, f)
	a = m.M
	b = m.StepsLeft
	l = w
n:
	n = 0
	if l == n {
		goto b
	}
	o = n
	goto g
m:
	m.StepsLeft = b - 1
	v = Fn4484(m, l1, f)
	a = m.M
	b = m.StepsLeft
	l = v
	goto n
i:
	t = 2
	goto l
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if x == 0 {
		e = r
		goto a
	}
	g = r
	goto k
}
func Fn1628(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1632(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, k, j, 0, n, l)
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
	x = Fn1626(m, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1628(m, x, 1)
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
	Fn660(m, g, g)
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
func Fn1633(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, K, q, L, r, s, N, t, u, v, w, O, c, P, x, g int32
	var y, z, Q, A, B, R, C, D, E, k, d, l, S, F, G, h int32
	var n, T, U, H, i, o, V, W, j, I, X, J, f, Y, Z, aa int32
	var e int32
	p = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != p {
		goto d
	}
	s = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if uint32((N-7)&255) < 2 {
		goto e
	}
	t = 1
	u = 9
	v = s
	w = 6
f:
	m.StepsLeft = a - 1
	Fn661(m, u, t, 0, w, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	c = Fn1626(m, s, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = c + 32
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn4489(m, c, x)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if y == 12 {
		goto i
	}
	A = g
	B = y
j:
	if B&255 == 0 {
		goto k
	}
	D = A
l:
	E = D
m:
	if E != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return
d:
	q = 1
	m.StepsLeft = a - 1
	Fn660(m, q, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		t = r
		u = p
		v = 0
		w = r
		goto f
	}
b:
	m.StepsLeft = a
	return
h:
	E = 0
	goto m
i:
	z = *(*int32)(unsafe.Add(b, uint32(g)))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	A = z
	B = Q
	goto j
k:
	m.StepsLeft = a - 1
	R = Fn4484(m, c, x)
	b = m.M
	a = m.StepsLeft
	C = 0
	if R == C {
		goto g
	}
	D = C
	goto l
n:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(c+32)))
	if uint32(d) < uint32(k) {
		goto p
	}
	l = d
q:
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = S & 4
	if F != 0 {
		goto r
	}
	H = 1
	i = d
	o = d*24 + 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == l {
		e = H
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+o))))
	if W != 0 {
		j = i
		I = H
		goto c
	}
	i = i + 1
	o = o + 24
	goto s
p:
	l = k
	goto q
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto o
c:
	if uint32(k) <= uint32(j) {
		e = I
		goto a
	}
	if F != 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	J = X + j*24
	f = *(*int32)(unsafe.Add(b, uint32(J)+20))
	if f != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(b, uint32(J)+16))
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
v:
	e = 4
	goto a
r:
	G = 1
	h = d
	n = d<<4 | 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == l {
		e = G
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T+n))))
	if U != 0 {
		j = h
		I = G
		goto c
	}
	h = h + 1
	n = n + 16
	goto w
t:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto v
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if Y&64 == 0 {
		Z = *(*int32)(unsafe.Add(b, uint32(f)))
		*(*int32)(unsafe.Add(b, uint32(f))) = Z + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0&-9 - 1 {
	case 0:
		if l1 != 0 {
			a = 587
		} else {
			a = 588
		}
		return a
	case 1:
		if l0&8 != 0 {
			if l1 != 0 {
				b = 589
			} else {
				b = 590
			}
			return b
		}
		if l1 != 0 {
			c = 591
		} else {
			c = 592
		}
		return c
	default:
		if l1 != 0 {
			g = 599
		} else {
			g = 600
		}
		return g
	case 4:
		if l1 != 0 {
			f = 597
		} else {
			f = 598
		}
		return f
	case 5:
		if l0&8 != 0 {
			if l1 != 0 {
				d = 593
			} else {
				d = 594
			}
			return d
		}
		if l1 != 0 {
			e = 595
		} else {
			e = 596
		}
		return e
	}
}
func Fn1685(m *base.Module, l0 int32, l1 int32) {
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
func Fn1722(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(b, _consts[73]))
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
func Fn1747(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn1748(m, l0)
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
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, h, i, l, c, e, f, g, n, o int32
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if d != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(d)))
		h = k
	} else {
		h = 0
	}
	m.StepsLeft = a - 1
	i = Fn1750(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	if i != 0 {
	} else {
		c = d
		e = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c == 0 {
				break
			}
			f = c + e<<2 + 8
			g = e
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(c)))
				if g < n {
					*(*int32)(unsafe.Add(b, uint32(f))) = 0
					f = f + 4
					g = g + 1
					continue
				}
				break
				break
			}
			o = *(*int32)(unsafe.Add(b, uint32(c)+4))
			c = o
			e = 0
			continue
			break
		}
	}
	m.StepsLeft = a
	return i
}
func Fn1758(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn4276(m, p, l1)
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
	d = Fn4279(m, c)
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
func Fn1759(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, k, l, h, d, n, i, j, e, f, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto c
	}
	h = 10
d:
	d = 0
	m.StepsLeft = a - 1
	Fn661(m, h, c, d, d, d)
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
	i = 0
	if i < c {
		goto f
	}
	j = i
g:
	e = j
	f = l0 + 48
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1757(m, f, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = e - 1
	f = f + 16
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		h = g
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	j = c
	goto g
}
func Fn1761(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, k, l, h, d, n, i, j, e, f, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto c
	}
	h = 10
d:
	d = 0
	m.StepsLeft = a - 1
	Fn661(m, h, c, d, d, d)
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
	i = 0
	if i < c {
		goto f
	}
	j = i
g:
	e = j
	f = l0 + 48
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1760(m, f, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = e - 1
	f = f + 16
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		h = g
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	j = c
	goto g
}
func Fn1772(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, e, l, n, f, g, h int32
	i = *(*int32)(unsafe.Add(a, _consts[74]))
	if i == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	c = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4410(m, c, 16, 131, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	if l != 0 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	f = c
	g = 1
e:
	*(*int32)(unsafe.Add(a, _consts[75])) = g
	h = f
d:
	m.StepsLeft = b
	return h
f:
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	f = n
	g = d + 1
	goto e
b:
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	if d != 0 {
		goto f
	}
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn1782(m *base.Module, l0 int32) {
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
			Fn6435(m, d)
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
				Fn6435(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn6435(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn1783(m *base.Module, l0 int32) {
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
	Fn4832(m, d)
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
	Fn4832(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4832(m, e)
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
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, i, j, k, c, d int32
	var g int64
	e = l4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 622
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 623
	*(*int32)(unsafe.Add(a, uint32(l0))) = 624
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = g
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		c = l1
		d = l2
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn4887(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = j
	d = l2
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	m.StepsLeft = b
	return
b:
	f = 0
	c = f
	d = f
	goto a
c:
	m.StepsLeft = b - 1
	h = Fn4888(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		d = l2
		goto a
	}
d:
	m.StepsLeft = b
	return
}
func Fn1819(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn698(m, e, 8519595, a)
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
func Fn1840(m *base.Module, l0 int32) {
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
	Fn1836(m, e)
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
	Fn4832(m, d)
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
	Fn4832(m, c)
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
	Fn6435(m, d)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1853(m *base.Module, l0 int32) int32 {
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
	j = Fn4406(m, i+44, 8433707, 17)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = 0
	m.StepsLeft = a - 1
	Fn3112(m, j, l0+8, l, c, d, d, d, d)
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
	Fn4552(m, c)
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
func Fn1859(m *base.Module, l0 int32) {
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
	g = Fn4467(m, f, base.I32_rotl(l0, int32(29)))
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
	Fn4468(m, d)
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
	Fn4832(m, e)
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
	Fn6435(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn1865(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
func Fn1872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = b - 1
		Fn659(m)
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
func Fn1878(m *base.Module, l0 int32, l1 int32) {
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
	Fn4552(m, l0+16)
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
	f = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	g = Fn498(m, f, 8440751, 0)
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
func Fn1879(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, x, j, y, k, e, z, l, n, o, p, A, B, f, C, D int32
	var E, c, g, d, q, r, s, t, u, F, G, v, H, w, h, I int32
	var J, K, L int32
	_ = K
	i = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != i {
		goto d
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 7 {
		goto e
	}
	l = e
	n = 9
	o = 6
	p = 1
f:
	m.StepsLeft = a - 1
	Fn661(m, n, p, 0, o, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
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
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto h
	}
	q = 8
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+q))))
	if r != q {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+16))
	u = *(*int32)(unsafe.Add(b, _consts[78]))
	if t != u {
		goto j
	}
	v = s
k:
	H = *(*int32)(unsafe.Add(b, uint32(v-8)))
	w = int32(int64(d) | int64(int32(1)<<(uint(H-1)%32)))
l:
	c = c + (C<<1&8 ^ 24)
	g = g - 1
	d = w
	goto g
d:
	j = 1
	m.StepsLeft = a - 1
	Fn660(m, j, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = 0
		l = k
		n = i
		o = 0
		p = k
		goto f
	}
a:
	m.StepsLeft = a
	return
c:
	if h == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	K = Fn1877(m, J-56, h)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = 0
	goto c
h:
	h = d
	goto c
i:
	if r == 0 {
		w = d
		goto l
	}
	goto b
j:
	m.StepsLeft = a - 1
	F = Fn4621(m, t, u)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	v = G
	goto k
m:
	m.StepsLeft = a - 1
	Fn667(m, 1, 8421951, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1881(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	j = Fn498(m, i, 8440782, 0)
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
	Fn659(m)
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
	Fn1858(m, d, c-56)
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
func Fn1886(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(c) <= 4 {
		goto c
	}
	h = 8446204
d:
	m.StepsLeft = b - 1
	d = Fn267(m, n, h)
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
	Fn659(m)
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
	o = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[80])))
	h = o
	goto d
}
func Fn1889(m *base.Module, l0 int32) int32 {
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
	c = Fn4878(m, (D-int32(uint32(E^-1)>>30)&1)<<4+104)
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
	Fn4262(m, h, l0)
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
	I = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn1891(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, i, e, f, j, k, l, n int32
	d = l0 - 56
	m.StepsLeft = a - 1
	Fn1859(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, l0-40)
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
	Fn4535(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4266(m, l0)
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
	Fn4275(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1892(m *base.Module, l0 int32) int32 {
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
	c = Fn4878(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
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
	Fn4262(m, h, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn1900(m *base.Module, l0 int32, l1 int32) {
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
func Fn1916(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, k, R, S, T, U, V, x, W, y, X, z, e, A, o int32
	var p, B, d, c, i, C, Y, Z, aa, ab, ac, ad, ae, af, g, D int32
	var h, ag, E, q, ah, F, r, ai, G, s, aj, H, t, ak, I, u int32
	var al, J, K, am, v, L, an, N, O, l, ao, w, ap, aq, j, ar int32
	var as, at, au, n, av, P int32
	f = 0
	Q = m.G0
	k = Q - 16
	m.G0 = k
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R != 60 {
		e = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if S != 36 {
		e = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if T != 50 {
		e = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if U != 121 {
		e = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V != 36 {
		e = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if 9 < uint32((x-48)&255) {
		e = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	y = W - 48
	if 9 < uint32(y&255) {
		e = f
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if X != 36 {
		e = f
		goto a
	}
	z = y&255 + (x*10+32)&254
	*(*int32)(unsafe.Add(a, uint32(k+12))) = z
	e = base.B2i32(uint32(z-4) < 28)
a:
	if e != 0 {
		goto k
	}
	P = 1
l:
	m.G0 = k + 16
	m.StepsLeft = b
	return P
k:
	A = 12
	if l1 == 0 {
		n = A
		goto b
	}
	o = 8399666
	p = 4
	B = 0
	d = 5381
	c = B
	i = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = p + i
	if 8 <= uint32(C) {
		goto n
	}
	h = o - i
	switch C - 1 {
	case 0:
		goto o
	case 1:
		I = d
		u = h
		goto d
	case 2:
		goto p
	case 3:
		G = d
		s = h
		goto e
	case 4:
		goto q
	case 5:
		E = d
		q = h
		goto f
	case 6:
		goto r
	default:
		v = d
	}
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = L + (an|v)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto u
	}
	l = O + L
	ao = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ao != v|-2147483648 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ap != p {
		goto c
	}
	m.StepsLeft = b - 1
	aq = Fn6410(m, w+16, o, p)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		j = l
		goto g
	}
c:
	N = l + 12
	goto t
b:
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = base.B2i32(av != n)
	goto l
v:
	if j == 0 {
		n = A
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ar == 4 {
		goto w
	}
	m.StepsLeft = b - 1
	at = Fn4564(m, j, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto x
	}
	n = at
	goto b
n:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	g = 33
	D = 8
	d = Y + (Z+(aa+(ab+(ac+(ad+(ae+(af+d*g)*g)*g)*g)*g)*g)*g)*g
	c = c + D
	i = i - D
	goto m
h:
	am = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	v = am + J*33
	goto s
d:
	al = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	J = al + I*33
	K = u + 1
	goto h
i:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	I = ak + H*33
	u = t + 1
	goto d
e:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	H = aj + G*33
	t = s + 1
	goto i
j:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	G = ai + F*33
	s = r + 1
	goto e
f:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = ah + E*33
	r = q + 1
	goto j
r:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	E = ag + d*33
	q = o - i + 1
	goto f
o:
	J = d
	K = h
	goto h
p:
	H = d
	t = h
	goto i
q:
	F = d
	r = h
	goto j
g:
	goto v
u:
	j = 0
	goto g
w:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	n = as
	goto b
x:
	m.StepsLeft = b
	return 0
}
func Fn1924(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, g, i, j, n, h, c, d, o, k, p, f int32
	e = 0
	if l0 == e {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l) < 3 {
		f = e
		goto a
	}
	g = l0 + 17
	i = 36
	m.StepsLeft = a - 1
	j = Fn6415(m, g, i)
	b = m.M
	a = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if n == i {
		goto b
	}
	h = 0
c:
	if h == 0 {
		f = e
		goto a
	}
	c = h - g
	m.StepsLeft = a - 1
	d = Fn4878(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto e
	}
f:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(p)
	f = d
a:
	m.StepsLeft = a
	return f
b:
	h = j
	goto c
d:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, k, g, c)
	goto f
}
func Fn1925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, g, l, n, d, h, o, i, p, j, q, r, f int32
	m.StepsLeft = a - 1
	c = Fn1924(m, l0)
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
	g = Fn4409(m, 11292764, c)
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
	Fn4832(m, c)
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
	Fn6435(m, c)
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
func Fn1933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, g, d, h, j, k, l, n, o, e int32
	var p int64
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 == f {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, n, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = p + base.I64_extend_i32_u(l1)
	e = f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	d = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 65 <= uint32(d) {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn1936(m, l0, d, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
	goto a
e:
	m.StepsLeft = a - 1
	h = Fn1936(m, l0, 64, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		e = h
		goto a
	}
	d = d + -64
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn1948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1971(m *base.Module, l0 int32) int32 {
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
	Fn6185(m, d, 8192, 8511676, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[89]))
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
	Fn4378(m, 8510853, 0)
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
	Fn667(m, 1, 8494154, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f
	goto e
}
func Fn1984(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1992(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, e, l, a, f, d, g, n, h int32
	var i, j, o, p int64
	k = l1
	e = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+14)) = uint16(e)
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	f = -1
	if l2 == e {
		d = f
	} else {
		i = *(*int64)(unsafe.Add(b, uint32(l2)))
		if 2147482 < uint64(i) {
			d = f
		} else {
			j = 1000
			o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
			p = base.I64_div_s(o, j)
			d = base.I32_wrap_i64(i*j + p)
		}
	}
	m.StepsLeft = c - 1
	g = Fn6249(m, a+8, 1, d)
	b = m.M
	c = m.StepsLeft
	n = int32(*(*int16)(unsafe.Add(b, uint32(a)+14)))
	m.G0 = a + 16
	if 0 < g {
		h = n
	} else {
		h = g
	}
	m.StepsLeft = c
	return h
}
func Fn2038(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, q, d, l, r, s, H, t, u, c, I, i, J, j, K, v int32
	var k, L, n, e, w, x, y, z, o, A, B, C, p, D, E, N int32
	var g, f, h, O, F, P int32
	G = m.G0
	q = 1024
	d = G - q
	m.G0 = d
	m.StepsLeft = a - 1
	l = Fn6297(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn6423(m, l)
	b = m.M
	a = m.StepsLeft
	if uint32(q) <= uint32(r) {
		goto c
	}
	t = r + 1
	if t != 0 {
		goto d
	}
e:
	u = 0
f:
	if u != 0 {
		goto g
	}
	c = d
h:
	if c&3 == 0 {
		e = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if I == 0 {
		goto i
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	v = 3
	k = c + v
	if k&v == 0 {
		e = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if L == 0 {
		g = k
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		g = n
		goto b
	}
	e = n
a:
	w = e - 5
	x = e - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(b, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto j
	}
	C = z
	p = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	E = C + D
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if N != 0 {
		C = E
		p = p + D
		goto k
	}
	g = E
b:
	f = g - c
l:
	m.StepsLeft = a - 1
	h = Fn4878(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	F = h + 16
	if f != 0 {
		goto n
	}
o:
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(f+F))) = uint8(P)
	m.G0 = d + 1024
	m.StepsLeft = a
	return h
c:
	s = 1023
	base.MemoryCopy(m, d, l, s)
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(H)
	u = 68
	goto f
d:
	base.MemoryCopy(m, d, l, t)
	goto e
g:
	c = 8436718
	goto h
i:
	f = 0
	goto l
m:
	m.StepsLeft = a
	return 0
n:
	base.MemoryCopy(m, F, c, f)
	goto o
}
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn6297(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn6423(m, t)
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
	v = 8436718
	if (l1^v)&3 != 0 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(W)
	if W == 0 {
		goto n
	}
	X = 1
	w = l1 + X
	j = l2 - X
	x = 0
	au = 8436719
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
	s = Fn6297(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	N = Fn6423(m, s)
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
	ar = Fn4886(m, R)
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
	R = 8436718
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
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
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
	av = 8436720
	if 1|base.B2i32(k == z) != z {
		c = k
		f = av
		d = y
		i = base.B2i32(k != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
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
	aw = 8436721
	if 0|base.B2i32(l == B) != B {
		c = l
		f = aw
		d = A
		i = base.B2i32(l != B)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(ac)
	if ac == 0 {
		e = l
		g = A
		goto a
	}
	ad = 4
	ae = l2 - ad
	c = ae
	f = 8436722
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
func Fn2052(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4832(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4832(m, y)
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
		Fn6435(m, r)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6435(m, q)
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
		Fn6435(m, u)
		b = m.M
		a = m.StepsLeft
		f = f + 4
		g = g + 1
		goto l
	}
	m.StepsLeft = a - 1
	Fn6435(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4832(m, k)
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
	Fn4832(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2062(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, e, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
b:
	c = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+48)) = 0
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if g != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9231632, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, 9231632, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = f
		goto d
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn2072(m *base.Module, l0 int32) int32 {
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
	s = Fn2073(m, l0)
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
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn2068(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn2068(m, F)
	b = m.M
	a = m.StepsLeft
	z = x<<4 + y
	m.StepsLeft = a - 1
	H = Fn2076(m, z)
	b = m.M
	a = m.StepsLeft
	if H != 0 {
		goto i
	}
	I = 37
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(I)
	A = 1
	m.StepsLeft = a - 1
	J = Fn2069(m, x, A)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(J)
	m.StepsLeft = a - 1
	K = Fn2069(m, y, A)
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
func Fn2087(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, e, n, o, p, q, r, f int32
	c = 0
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	h = *(*int32)(unsafe.Add(a, _consts[95]))
	if h == c {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[96]))
	if i == 0 {
		e = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	if j == 0 {
		e = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	if k == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[94]))
	e = base.B2i32(l != 0)
a:
	if e != 1 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n == 1 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn2086(m, l0, d+12, 9231632)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	f = c
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
d:
	f = 10
	goto b
e:
	f = 2
	goto b
c:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn2077(m, l0, q, 9231632)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = 3
	goto b
}
func Fn2094(m *base.Module, l0 int32, l1 int32) {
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
func Fn2103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, f, g, d, k, l, n int32
	_ = j
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, 9231632, 1, 16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if c == 0 {
		m.StepsLeft = b
		return 0
	}
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	j = base.B2i32(l1 == l2)
	if l1 == l2 {
		f = e
	} else {
		f = l2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if l1 == l2 {
		g = e
	} else {
		g = l1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(d)+52))
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = c
	m.StepsLeft = b
	return 1
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, l, g, n, c, o, x, h, e, p, f int32
	var i, y, j, z, q, k, A, B, d, C, D, E, F, G int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l1
	s = 9231632
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, 4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+20))
	o = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	e = 1
	if base.B2i32(g == o)|base.B2i32(n == o)|base.B2i32(uint32(c) <= uint32(n)) != 0 {
		d = e
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(p)
	f = h + 12
	m.StepsLeft = b - 1
	i = Fn2097(m, f, n, c)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == p)|base.B2i32(uint32(c) <= uint32(i)) != 0 {
		d = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y != 46 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2094(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn2097(m, f, i+1, c)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(j == 0)|base.B2i32(uint32(c) <= uint32(j)) != 0 {
		d = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z != 46 {
		d = e
		goto a
	}
	q = 1
	m.StepsLeft = b - 1
	Fn2094(m, f, g+q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn2097(m, f, j+q, c)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(uint32(c) <= uint32(k)) != 0 {
		d = e
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 46 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2094(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn2097(m, f, k+1, c)
	a = m.M
	b = m.StepsLeft
	if B != c {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2094(m, f, g+3)
	a = m.M
	b = m.StepsLeft
	d = 0
a:
	m.G0 = h + 16
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	E = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, 9231632, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
	goto e
}
func Fn2177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, f, j, c, k, l, n, o, p, g, d int32
	_ = l
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if k != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4553(m, c+8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
e:
	p = *(*int32)(unsafe.Add(b, _consts[26]))
	if p != 0 {
		goto f
	}
	g = 0
g:
	d = g
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if h&64 != 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if f != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4470(m, l1)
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
d:
	m.StepsLeft = a - 1
	l = Fn764(m, c, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	g = -1
	goto g
}
func Fn2197(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, d, c, l, n, o, p, q, r, s, t, e int32
	var u, v, f int32
	_, _ = g, k
	g = 11292988
	h = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	i = Fn2190(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[100])) = i
	k = 11292992
	d = *(*int32)(unsafe.Add(b, _consts[101]))
	if d != 0 {
		goto b
	}
	f = 0
c:
	*(*int32)(unsafe.Add(b, _consts[101])) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	m.StepsLeft = a - 1
	u = Fn2186(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
	goto c
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	n = Fn2190(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	q = Fn2192(m, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = q
	m.StepsLeft = a - 1
	s = Fn2186(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto e
}
func Fn2277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2381(m *base.Module, l0 int32, l1 int32) {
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
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn2184(m, f, g)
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
	o = Fn2186(m, n)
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
	e = Fn2183(m, g)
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
func Fn2390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, c, g, e, j, k, h, l, n, o, p, d int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = i - f
	g = c << 1
	if l2 == f {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn2184(m, f, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = Fn2186(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + c>>1<<2
	m.StepsLeft = a
	return d + c
c:
	m.StepsLeft = a - 1
	e = Fn2183(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if c == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, e, k, c)
	d = e
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, f, d, j, k, g, h, l, n, o, c, p int32
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	e = i - l0 + l4
	f = e << 2
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn2184(m, l0, f)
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
	m.StepsLeft = a - 1
	n = Fn2186(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c + (p - l0)
	*(*int32)(unsafe.Add(b, uint32(l3))) = c + e<<2
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	d = Fn2183(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = k - l0
	if g == 0 {
		c = d
		goto b
	}
	base.MemoryCopy(m, d, l0, g)
	c = d
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var c, b, i, g, j, h, f, k, l, n, d int32
	c = l0
	b = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(l0+l1<<2) {
		goto e
	}
	if uint32(b) <= uint32(c) {
		goto f
	}
b:
	m.StepsLeft = a - 1
	l = Fn2401(m, c, b, l2)
	e = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = l
a:
	m.StepsLeft = a
	return d
e:
	i = *(*int32)(unsafe.Add(e, uint32(b)))
	if i == 46 {
		goto g
	}
	h = c
h:
	c = h
	b = b + 4
	goto d
g:
	m.StepsLeft = a - 1
	g = Fn2401(m, c, b, l2)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if g != 0 {
		d = g
		goto a
	}
	h = b + 4
	goto h
c:
	m.StepsLeft = a
	return 0
f:
	f = 0
	if l1 == f {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(e, uint32(b-4)))
	if k != 46 {
		d = f
		goto a
	}
	goto b
	goto b
}
func Fn2413(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e, p, q int32
	_, _, _ = f, g, k
	f = 11293008
	c = *(*int32)(unsafe.Add(b, _consts[102]))
	if c != 0 {
		goto b
	}
	d = 0
c:
	*(*int32)(unsafe.Add(b, _consts[102])) = d
	k = 11293012
	l = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	n = Fn2394(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[103])) = n
	e = *(*int32)(unsafe.Add(b, _consts[104]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn2192(m, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2186(m, c)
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
	p = Fn2186(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[104])) = p
	goto e
}
func Fn2431(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, d, g, e, h, f, a int32
	b = 0
	d = l1 - l0
	if uint32(d) < 2 {
		a = b
	} else {
		g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
		if 25 < uint32((g&223-65)&255) {
			a = b
		} else {
			e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
			if base.B2i32(e != 124)&base.B2i32(e != 58) != 0 {
				a = b
			} else {
				if d == 2 {
					a = 1
				} else {
					h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
					f = h - 35
					if 57 < uint32(f&255) {
						a = 0
					} else {
						a = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(f)) % 64)))
					}
				}
			}
		}
	}
	return a & 1
}
func Fn2435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, d, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if e != 0 {
		goto a
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn2415(m, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	c = Fn2198(m, j, k+1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	if c == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = n + 1
	if d != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	goto d
f:
	m.StepsLeft = b
	return 2
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, c, o, d)
	goto h
}
func Fn2444(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn2475(m, 8523326, 1, l1)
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
	e = Fn2446(m, l0+4, l1)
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
	q = Fn2475(m, 8523303, 1, l1)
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
	l = Fn2445(m, k, l1)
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
	i = Fn2475(m, g, h, l1)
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
func Fn2447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn2407(m, d, i, c)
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
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = 10148112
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
	u = Fn2422(m, l0, 7)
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
	v = Fn2422(m, l0, 8)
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
	s = Fn2422(m, l0, 6)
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
	r = 10147856
	x = 10
	goto i
g:
	g = f
	w = 8
	o = 10152512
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
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn4878(m, c&-8+24)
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
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn4910(m, l2, f, 0)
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
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn4878(m, c&-8+24)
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
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn4878(m, c&-8+24)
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
func Fn2487(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4878(m, h&-8+24)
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
	w = Fn6327(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	y = Fn6327(m, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn800(m, c+1)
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
func Fn2499(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4553(m, c+8)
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
	n = *(*int32)(unsafe.Add(b, _consts[26]))
	if n != 0 {
		goto g
	}
	d = 0
h:
	e = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn4552(m, l1)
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
	i = Fn757(m, c, l1)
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
func Fn2577(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, j, k, e, l, n, f, o, p, q, r, s int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(d)+252))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0-4)))
	j = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c-4))) = e
	m.StepsLeft = a - 1
	Fn4270(m, c, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	f = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4535(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4906(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4275(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2578(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, e, c, C, h, D, i, E, o, j, F, k, d, p, q, r int32
	var s, l, t, u, v, n, w, x, G, f, y, H, g, I, J, K int32
	var L, N, z, A int32
	B = m.G0
	e = B - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&3 == 0 {
		d = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if C == 0 {
		goto e
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	o = 3
	j = c + o
	if j&o == 0 {
		d = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	p = d - 5
	q = d - 4
f:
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
		goto f
	}
	v = s
	n = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G != 0 {
		v = x
		n = n + w
		goto g
	}
	f = x
b:
	y = f - c
h:
	H = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	g = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(e))) = l0
	m.StepsLeft = a - 1
	J = Fn4441(m, 11293320, g, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if L&64 != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	z = N - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = z
	if z != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6435(m, g)
	b = m.M
	a = m.StepsLeft
d:
	m.G0 = e + 16
	if J != 0 {
		goto i
	}
	A = -1
j:
	m.StepsLeft = a
	return A
e:
	y = 0
	goto h
c:
	m.StepsLeft = a
	return 0
i:
	A = 0
	goto j
}
func Fn2580(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c int32
	var d int64
	_ = e
	m.StepsLeft = a - 1
	e = Fn2394(m, 11293280, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.MemoryFill(m, int32(11293280), int32(0), int32(40))
	m.StepsLeft = a - 1
	Fn2413(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, _consts[102])) = d
	*(*int64)(unsafe.Add(b, _consts[105])) = d
	*(*int32)(unsafe.Add(b, _consts[104])) = 0
	m.StepsLeft = a - 1
	Fn2197(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(b, _consts[100])) = 0
		c = 0
		*(*int32)(unsafe.Add(b, _consts[106])) = c
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2590(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn6431(m, d, l1)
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
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3043(m, l0, l1, 511, 0)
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
	k = Fn6407(m, l1, 0, 10)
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
func Fn2642(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d int32
	var j, k int64
	m.StepsLeft = b - 1
	c = Fn2910(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[107]))
	if f != -1 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
	d = 65534
	*(*int32)(unsafe.Add(a, _consts[107])) = d
	*(*int32)(unsafe.Add(a, _consts[108])) = d
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[108]))
	if g != -1 {
		goto e
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, _consts[107])) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*uint32)(unsafe.Add(a, _consts[109])) = uint32(j)
	k = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, _consts[110])) = k
	m.StepsLeft = b
	return
}
func Fn2660(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4574(m, e)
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
	Fn660(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, c, c, c, c)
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
func Fn2662(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, j, d, k, g, l, c, n, o, p, q, e, r, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 1 {
		goto c
	}
	g = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if l == 6 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn4575(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if r&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn660(m, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, d, d, d, d)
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
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	e = c
	goto b
e:
	h = 6
	goto f
}
func Fn2664(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn660(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, c, c, c, c)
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
	e = Fn4480(m, 11203380, l)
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
func Fn2674(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4558(m, d+16, i, c, c, c, c, c)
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
func Fn2678(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, q, c, r, s, g, t, u, h, v, i, j, k, d, e int32
	var l, w, x, n, o int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 1 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch s - 7 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	f = 1
	m.StepsLeft = a - 1
	Fn660(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	t = *(*int32)(unsafe.Add(b, uint32(g)+20))
	u = *(*int32)(unsafe.Add(b, uint32(t)+76))
	if u != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	v = *(*int32)(unsafe.Add(b, _consts[111]))
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(h)+272))
	if j == i {
		goto f
	}
	k = j + 1
	d = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = k - 1
	l = 0
	if e == l {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)+288))
	x = *(*int32)(unsafe.Add(b, uint32(w+d)))
	if x != v {
		k = e
		d = d + 4
		goto g
	}
h:
	n = base.B2i32(e != l)
i:
	if n != 0 {
		goto j
	}
	o = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
f:
	n = 0
	goto i
j:
	o = 3
	goto k
}
func Fn2688(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn6407(m, h, c+12, 10)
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
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, k, b, i, e, f, l, g, j, c, n int32
	h = 0
	k = m.G0
	b = k - 512
	m.G0 = b
	*(*uint8)(unsafe.Add(d, uint32(b)+499)) = uint8(h)
	i = -1
	e = l2
	f = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		l = int32(*(*uint8)(unsafe.Add(d, uint32(l7+e&int32(int64(i<<(uint(l6)%32))^int64(i))))))
		*(*uint8)(unsafe.Add(d, uint32(b+f+498))) = uint8(l)
		g = f - 1
		j = int32(uint32(e) >> (uint(l6) % 32))
		if j != 0 {
			e = j
			f = g
			continue
		}
		break
		break
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2693(m, l0, l1, b+g+499, l3, c, l4, l5, c-g, c, l8, c)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 512
	m.StepsLeft = a
	return
}
func Fn2708(m *base.Module, l0 int32, l1 int32) {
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
	c = *(*int32)(unsafe.Add(a, _consts[113]))
	h = *(*int32)(unsafe.Add(a, _consts[114]))
	d = *(*int32)(unsafe.Add(a, _consts[112]))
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
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn6376(m, l0)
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
	j = Fn2857(m, c+15, 1)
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
func Fn2712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn2857(m, c+15, 1)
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
func Fn2713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, f, c, g, d, e, h, i int32
	m.StepsLeft = a - 1
	b = Fn2711(m, l0, l1, l2, l3)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2711(m, l0, l1, l2, l3)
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
	h = Fn2711(m, l0, l1, l2, l3)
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
func Fn2725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn4564(m, l0, 0)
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
func Fn2748(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, f, l, n, d, o, g, h, i, p, q, c int32
	j = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	e = Fn84(m, l0, 0, j)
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
	l = *(*int32)(unsafe.Add(b, _consts[116]))
	n = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	d = Fn85(m, l0, f, l, n)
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
	i = Fn3070(m)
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
func Fn2783(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, o, x, y, O, P, e, z, A, p, B, Q, C, D, E int32
	var f, q, F, r, G, s, t, j, H, R, g, I, u, S, k, J int32
	var h, v, l, T, U, n, w, K, V, i, L, W, N, X, Y int32
	_ = P
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if c != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = R + 16
	m.StepsLeft = a - 1
	I = Fn6415(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g != I {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, _consts[33])) = 28
c:
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6435(m, V)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	L = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if L&64 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(i)))
	N = W - 1
	*(*int32)(unsafe.Add(b, uint32(i))) = N
	if N != 0 {
		goto a
	}
	if L&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4832(m, i)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4832(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	m.StepsLeft = a
	return
i:
	o = 0
	m.StepsLeft = a - 1
	x = Fn6415(m, c, 61)
	b = m.M
	a = m.StepsLeft
	if c != x {
		goto m
	}
n:
	m.StepsLeft = a - 1
	P = Fn6296(m, c)
	b = m.M
	a = m.StepsLeft
o:
	goto c
p:
	m.StepsLeft = a - 1
	Fn6275(m)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, _consts[118]))
	if e == 0 {
		f = o
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	if z == 0 {
		f = o
		goto e
	}
	A = z
	p = e
	B = o
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = Fn6425(m, c, A, y+1)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto r
	}
	C = B + 1
	D = p + 4
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		A = E
		p = D
		B = C
		goto q
	}
	f = C
e:
	q = f << 2
	F = q + 8
	r = *(*int32)(unsafe.Add(b, _consts[119]))
	if r == e {
		goto s
	}
	m.StepsLeft = a - 1
	s = Fn6434(m, F)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto f
	}
	t = 0
	if base.B2i32(f == t)|base.B2i32(q == t) == t {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn6435(m, r)
	b = m.M
	a = m.StepsLeft
	j = s
v:
	*(*int32)(unsafe.Add(b, _consts[119])) = j
	*(*int32)(unsafe.Add(b, _consts[118])) = j
	H = j + f<<2
	*(*int32)(unsafe.Add(b, uint32(H))) = c
	*(*int32)(unsafe.Add(b, uint32(H+4))) = 0
g:
	goto o
m:
	y = x - c
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c+y))))
	if O != 0 {
		goto p
	}
	goto n
r:
	*(*int32)(unsafe.Add(b, uint32(p))) = c
	goto g
f:
	m.StepsLeft = a - 1
	Fn6435(m, 0)
	b = m.M
	a = m.StepsLeft
	goto g
s:
	m.StepsLeft = a - 1
	G = Fn6437(m, r, F)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		j = G
		goto v
	}
	goto f
t:
	base.MemoryCopy(m, s, e, q)
	goto u
w:
	m.StepsLeft = a - 1
	Fn6275(m)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, _consts[118]))
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(k)))
	if J == 0 {
		goto b
	}
	h = k
	v = k
	l = J
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn6425(m, g, l, u)
	b = m.M
	a = m.StepsLeft
	if T != 0 {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l+u))))
	if U != 61 {
		goto h
	}
	n = h
y:
	w = v + 4
	K = *(*int32)(unsafe.Add(b, uint32(w)))
	if K != 0 {
		h = n
		v = w
		l = K
		goto x
	}
	if n == w {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
b:
	goto c
j:
	u = I - g
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g+u))))
	if S == 0 {
		goto w
	}
	goto k
h:
	if h != v {
		goto z
	}
A:
	n = h + 4
	goto y
z:
	*(*int32)(unsafe.Add(b, uint32(h))) = l
	goto A
l:
	m.StepsLeft = a - 1
	Fn6435(m, i)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn2785(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, d, f, g, l, n, o int32
	m.StepsLeft = a - 1
	Fn1041(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8490148
	*(*int32)(unsafe.Add(b, uint32(c))) = 8402039
	m.StepsLeft = a - 1
	Fn1044(m, 2, c)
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
	f = Fn321(m, 8468763, 13)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto b
	}
	g = 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = 8464342
	m.StepsLeft = a - 1
	Fn1044(m, 2, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn1043(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn995(m, l0)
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
func Fn2799(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[120]))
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
	Fn659(m)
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
	g = Fn2910(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[40]))
	c = i
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn2809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, h, k, d, l, n, e, o, p, f, q, r, g, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if k&4 == 0 {
		f = h
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4864(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, d, n, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	f = d
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	m.StepsLeft = b - 1
	Fn3112(m, f, q, r, g, j, i, g, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn2822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, l, e, n, g, o, p, q, r, f, s, t, h int32
	var c, u, v int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		m.StepsLeft = b - 1
		Fn659(m)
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
	k = m.G0
	d = k - 16
	m.G0 = d
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	e = d + 15
	n = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	g = Fn4407(m, n, 8468875, 12)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		if e != 0 {
			p = 1
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
		} else {
		}
		q = *(*int32)(unsafe.Add(a, uint32(o)+20))
		f = q
	} else {
		if e != 0 {
			r = 0
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
		} else {
		}
		f = 0
	}
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	m.G0 = d + 16
	if f != 0 {
		h = f
	} else {
		h = s
	}
	if t != 0 {
		c = h
	} else {
		c = 0
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn4910(m, d, g, 0)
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
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i int32
	m.StepsLeft = b - 1
	c = Fn4885(m, 1, 44)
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
	h = Fn4878(m, d)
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
func Fn2892(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn698(m, e, 8519592, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		h = 11294760
		i = *(*int32)(unsafe.Add(c, _consts[122]))
		j = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, _consts[122])) = i&-2 | base.B2i32(j != 0)
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn2907(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, C, D, E, o, p, F, e, G, q, c, H, g, I, h, J int32
	var r, i, K, j, d, s, t, u, v, k, w, x, y, l, z, A int32
	var L, f, B, N, O, P int32
	n = *(*int32)(unsafe.Add(b, _consts[123]))
	if n != 0 {
		goto e
	}
f:
	if l0 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = 58
	m.StepsLeft = a - 1
	p = Fn6415(m, E, o)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if F == o {
		goto g
	}
	e = 0
h:
	if e == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(q)
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&3 == q {
		d = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H == 0 {
		goto i
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if I == 0 {
		f = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	r = 3
	i = c + r
	if i&r == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		f = j
		goto b
	}
	d = j
a:
	s = d - 5
	t = d - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	k = t + u
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = k
		goto j
	}
	y = v
	l = k
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if L != 0 {
		y = A
		l = l + z
		goto k
	}
	f = A
b:
	B = f - c
l:
	m.StepsLeft = a - 1
	Fn2908(m, c, B, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(G)
d:
	m.StepsLeft = a - 1
	Fn70(m, 11295128, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	Fn389(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 11295128)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C&1 == 0 {
		goto m
	}
	goto f
c:
	m.StepsLeft = a
	return
g:
	e = p
	goto h
i:
	B = 0
	goto l
}
func Fn2911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, V, e, x, y, z, A, o, f, p, g, q, B, W, X, r int32
	var C, D, E, s, t, Y, Z, aa, F, G, ab, c, ac, H, I, ad int32
	var k, ae, l, af, J, n, ag, u, d, K, L, N, O, v, P, Q int32
	var R, w, S, T, ah, h, U, ai, aj, ak, i int32
	_ = ai
	j = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(b, _consts[124]))
	if x == j {
		i = j
		goto a
	}
	y = 8523331
	if l1 == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z != 0 {
		goto g
	}
	E = y
h:
	s = E
	t = 0
e:
	m.StepsLeft = a - 1
	Y = Fn6328(m, t)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	m.StepsLeft = a - 1
	aa = Fn6328(m, Z)
	b = m.M
	a = m.StepsLeft
	F = Y - aa
i:
	if F == 0 {
		i = j
		goto a
	}
	m.StepsLeft = a - 1
	G = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if G == 0 {
		i = j
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4886(m, G)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	H = *(*int32)(unsafe.Add(b, _consts[125]))
	if H == 0 {
		i = c
		goto a
	}
	I = 3
	if c&I == 0 {
		d = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ad == 0 {
		goto j
	}
	k = c + 1
	if k&3 == 0 {
		d = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ae == 0 {
		h = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		d = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if af == 0 {
		h = l
		goto c
	}
	J = 3
	n = c + J
	if n&J == 0 {
		d = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ag == 0 {
		h = n
		goto c
	}
	u = c + 4
	if u&3 != 0 {
		h = u
		goto c
	}
	d = u
b:
	K = d - 5
	L = d - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	O = K + N
	v = L + N
	P = *(*int32)(unsafe.Add(b, uint32(v)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = v
		goto k
	}
	R = O
	w = v
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ah != 0 {
		R = T
		w = w + S
		goto l
	}
	h = T
c:
	U = h - c
m:
	m.StepsLeft = a - 1
	ai = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, l0, e+12, U, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)+12))
	i = ak
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return i
f:
	F = 0
	goto i
g:
	A = 1
	o = l0 + A
	f = y
	p = l1 - A
	g = z
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	B = 0
	if base.B2i32(q == B)|base.B2i32(p == B) != 0 {
		s = f
		t = g
		goto e
	}
	if g != q {
		goto o
	}
p:
	r = 1
	C = f + r
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if D != 0 {
		o = o + r
		f = C
		p = p - r
		g = D
		goto n
	}
	E = C
	goto h
o:
	m.StepsLeft = a - 1
	W = Fn6328(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn6328(m, q)
	b = m.M
	a = m.StepsLeft
	if W != X {
		s = f
		t = g
		goto e
	}
	goto p
d:
	m.StepsLeft = a
	return 0
j:
	U = 0
	goto m
}
func Fn2918(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, B, C, h, D, i, E, p, j, F, k, d, q, r, s int32
	var t, l, u, v, w, n, x, y, G, f, e, g, H, z, I, J int32
	var A int32
	o = 0
	m.StepsLeft = a - 1
	c = Fn789(m, l0, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
	A = o
e:
	m.StepsLeft = a
	return A
c:
	m.StepsLeft = a
	return 0
d:
	if c&3 == 0 {
		d = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if C == 0 {
		goto f
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	p = 3
	j = c + p
	if j&p == 0 {
		d = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	q = d - 5
	r = d - 4
g:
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
		goto g
	}
	w = t
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G != 0 {
		w = y
		n = n + x
		goto h
	}
	f = y
b:
	e = f - c
i:
	m.StepsLeft = a - 1
	g = Fn4878(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e != 0 {
		goto j
	}
k:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(e+z))) = uint8(I)
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	A = g
	goto e
f:
	e = 0
	goto i
j:
	base.MemoryCopy(m, z, c, e)
	goto k
}
func Fn2933(m *base.Module, l0 int32, l1 int32) int32 {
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
				*(*int32)(unsafe.Add(a, _consts[33])) = 8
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
		j = Fn6253(m, i, l0+32)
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
func Fn2934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, f, g, h, d, j, k int32
	m.StepsLeft = b - 1
	c = Fn4865(m)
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
	d = Fn3026(m, 11201664, c, h, l1)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	g = -1
	goto c
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	E = Fn6535(m, k, l3, 0)
	b = m.M
	a = m.StepsLeft
	v = E
e:
	m.StepsLeft = a
	return v
b:
	l = 8567159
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
	y = Fn6328(m, j)
	b = m.M
	a = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	A = Fn6328(m, z)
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
	B = Fn2914(m, t, int32(uint32(l2^-1)>>(uint(u)%32))&u)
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
	w = Fn6328(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn6328(m, g)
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
	D = Fn6535(m, k, l3, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return D
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	g = Fn6274(m, l1, d+12, 28080340, 28080344, 1)
	b = m.M
	a = m.StepsLeft
	if g == -1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	e = Fn6270(m, g, t, 67117060)
	b = m.M
	a = m.StepsLeft
	if e == -1 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6271(m, e)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		f = h
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6262(m, e)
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
	i = Fn3026(m, 10192528, c, 0, l2)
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
	Fn6435(m, x)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn6435(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn6262(m, w)
	b = m.M
	a = m.StepsLeft
b:
	j = 0
i:
	m.StepsLeft = a
	return j
d:
	k = 9231232
	l = *(*int32)(unsafe.Add(b, _consts[126]))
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
	q = Fn2916(m, l1)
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
	*(*int32)(unsafe.Add(b, _consts[33])) = 44
	c = 0
	goto h
}
func Fn2952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, A, c, e, B, g, C, h, D, i, E, j, d, q, r, s int32
	var t, k, u, v, w, l, x, y, F, f, n, z, G, o int32
	p = -1
	if l2 != 4097 {
		o = p
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn6247(m, A)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto d
	}
	e = c + 9
	if e&3 == 0 {
		d = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == 0 {
		goto e
	}
	g = c + 10
	if g&3 == 0 {
		d = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		f = g
		goto b
	}
	h = c + 11
	if h&3 == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = c + 12
	if i&3 == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	j = c + 13
	if j&3 != 0 {
		f = j
		goto b
	}
	d = j
a:
	q = d - 5
	r = d - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto f
	}
	w = t
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if F != 0 {
		w = y
		l = l + x
		goto g
	}
	f = y
b:
	n = f - e
h:
	if 4095 < uint32(n) {
		o = p
		goto c
	}
	z = n + 1
	if z != 0 {
		goto i
	}
j:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[128]))) = uint8(G)
	o = 4097
c:
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a
	return 0
e:
	n = 0
	goto h
i:
	base.MemoryCopy(m, l1, e, z)
	goto j
}
func Fn2956(m *base.Module, l0 int32) {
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
	Fn4832(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4832(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4832(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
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
	Fn6435(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn2961(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, j, k, l, c, n, o, f, g, h, p, i, q int32
	_ = k
	e = *(*int32)(unsafe.Add(a, _consts[129]))
	if e != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[130]))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[129])) = e - 1
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = b - 1
	Fn2959(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	goto c
d:
	k = 11295544
	l = *(*int32)(unsafe.Add(a, _consts[131]))
	c = l - 1
	*(*int32)(unsafe.Add(a, _consts[131])) = c
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	if uint32(n) < uint32(c) {
		goto h
	}
	f = 0
i:
	g = f
j:
	*(*int32)(unsafe.Add(a, _consts[130])) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return
h:
	if !(uint32(c) <= 8) {
		o = *(*int32)(unsafe.Add(a, _consts[133]))
		f = o + c*12 - 108
		goto i
	}
	g = c*12 + 11295552
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = p
	goto f
g:
	m.StepsLeft = b
	return
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	i = Fn4352(m, 0, l5, l6)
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
	e = 8462089
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	Fn2963(m, e, g, l1, l2, l3, l4, i)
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
func Fn2969(m *base.Module, l0 int32) {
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
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn4832(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn4832(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4832(m, d)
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
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn2972(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[134]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn778(m, h, i, 8418510, 6, 1, 0)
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
	Fn659(m)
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
func Fn2973(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[135]))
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
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[135])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4552(m, c+8)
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
	Fn4552(m, c+8)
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
	Fn3069(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto i
}
func Fn3010(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6185(m, d, 8192, 8491741, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[26]))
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
	Fn668(m, l1, 8439554, 0)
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
func Fn3018(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, c, B, C, h, D, i, E, o, j, F, k, d, p, q int32
	var r, s, l, t, u, v, n, w, x, G, f, e, g, H, y, I int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn2923(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if C == 0 {
		goto e
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	o = 3
	j = c + o
	if j&o == 0 {
		d = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	p = d - 5
	q = d - 4
f:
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
		goto f
	}
	v = s
	n = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G != 0 {
		v = x
		n = n + w
		goto g
	}
	f = x
b:
	e = f - c
h:
	m.StepsLeft = a - 1
	g = Fn4878(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(e+y))) = uint8(I)
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
e:
	e = 0
	goto h
i:
	base.MemoryCopy(m, y, c, e)
	goto j
}
func Fn3029(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn3031(m, l0, e, e, f)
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
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn3039(m, l0, l1, l2)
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
	Fn2966(m, l0, d, 8, d, 13, 8489657, d)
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
	k = Fn3031(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
	goto e
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, b, f, g, i, j, k, l int32
	h = m.G0
	d = h - 16
	m.G0 = d
	if l2 == 1 {
		goto a
	}
	e = 36
b:
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b != 0 {
		goto d
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return base.B2i32(b == 0)
a:
	e = 32
	goto b
f:
	l = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = l
	goto c
d:
	f = *(*int32)(unsafe.Add(c, uint32(b+e)))
	if f != 0 {
		goto g
	}
	g = 8490365
h:
	i = *(*int32)(unsafe.Add(c, uint32(b)))
	j = *(*int32)(unsafe.Add(c, uint32(i)+12))
	*(*int32)(unsafe.Add(c, uint32(d))) = j
	m.StepsLeft = a - 1
	Fn6185(m, 0, 2, g, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto i
	}
	goto e
g:
	if l1|base.B2i32(f != 1) != 0 {
		goto f
	}
	g = 8450781
	goto h
i:
	m.StepsLeft = a
	return 0
}
func Fn3057(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, d, G, g, H, h, I, q, i, J, j, c, r, s, t, u int32
	var k, v, w, x, l, y, z, K, e, n, o, p, A, L, B, C int32
	var D, N, f, O, P, Q, R, S, E int32
	_ = P
	F = m.G0
	d = F - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if G == 0 {
		goto f
	}
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		e = h
		goto b
	}
	q = 3
	i = l0 + q
	if i&q == 0 {
		c = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		e = i
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
a:
	r = c - 5
	s = c - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto g
	}
	x = u
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if K != 0 {
		x = z
		l = l + y
		goto h
	}
	e = z
b:
	n = e - l0
i:
	o = l0
	p = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	L = Fn6316(m, A)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto l
	}
m:
	C = 1
	o = o + C
	p = p - C
	goto j
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
f:
	n = 0
	goto i
n:
	if D == -1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	f = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	P = Fn4441(m, 11295672, f, d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)))
	E = S - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	if E != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6435(m, f)
	b = m.M
	a = m.StepsLeft
	goto c
e:
	goto n
k:
	D = 0
	goto e
l:
	B = A - 43
	if base.B2i32(3 < uint32(B))|base.B2i32(B == 1) != 0 {
		D = -1
		goto e
	}
	goto m
d:
	m.StepsLeft = a
	return
}
func Fn3060(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn6316(m, g)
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
	k = *(*int32)(unsafe.Add(b, _consts[136]))
	if k == 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	u = Fn4441(m, l, l0, c)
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
	Fn3061(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, _consts[136]))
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
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn3063(m, l0, c+12, f)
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
func Fn3074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, ae, af, F, ag, ah, ai, j, G, aj, c, ak, o, p, H int32
	var e, d, i, I, al, am, an, ao, ap, aq, ar, as, f, J, g, at int32
	var K, q, au, L, r, av, N, s, aw, O, t, ax, P, u, ay, Q int32
	var R, az, v, S, aA, T, U, k, aB, w, aC, aD, x, aE, V, aF int32
	var aG, y, z, aH, W, A, X, l, n, aI, Y, aJ, aK, Z, B, aa int32
	var C, D, ab, aL, ac, ad int32
	_, _, _ = ak, aE, aF
	h = 0
	if l1 == h {
		c = h
		goto a
	}
	E = 8417357
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	af = Fn6423(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	F = Fn4407(m, ae, l0, af)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	ah = Fn6423(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn4407(m, ag, E, ah)
	a = m.M
	b = m.StepsLeft
	j = ai
o:
	if j == 0 {
		c = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 1 {
		c = h
		goto a
	}
	if G != 6 {
		ad = h
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	c = aj
a:
	if c == 0 {
		goto q
	}
	aE = 11293320
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto r
	}
	y = V
s:
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	aH = *(*int32)(unsafe.Add(a, _consts[138]))
	W = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if W == -1 {
		goto c
	}
	A = W + z
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X == c {
		C = A
		goto d
	}
	l = A
	n = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aI != y) != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != aJ {
		goto e
	}
	m.StepsLeft = b - 1
	aK = Fn6410(m, n+16, c+16, Y)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		C = l
		goto d
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == -1 {
		goto c
	}
	B = Z + z
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa != c {
		l = B
		n = aa
		goto t
	}
	C = B
d:
	D = C
u:
	if D == 0 {
		goto f
	}
	ab = D
v:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aL
w:
	ad = ac
p:
	m.StepsLeft = b
	return ad
n:
	j = 0
	goto o
f:
	ac = 0
	goto w
q:
	ak = 11293320
	o = 8462461
	p = 9
	H = 0
	e = 5381
	d = H
	i = H
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = p + i
	if 8 <= uint32(I) {
		goto y
	}
	g = o - i
	switch I - 1 {
	case 0:
		goto z
	case 1:
		P = e
		u = g
		goto g
	case 2:
		goto A
	case 3:
		N = e
		s = g
		goto h
	case 4:
		goto B
	case 5:
		K = e
		q = g
		goto i
	case 6:
		goto C
	default:
		v = e
	}
D:
	S = *(*int32)(unsafe.Add(a, _consts[137]))
	aA = *(*int32)(unsafe.Add(a, _consts[138]))
	T = S + (aA|v)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto F
	}
	k = U + S
	aB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aB != v|-2147483648 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aC != p {
		goto b
	}
	m.StepsLeft = b - 1
	aD = Fn6410(m, w+16, o, p)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		x = k
		goto j
	}
b:
	T = k + 12
	goto E
G:
	if x != 0 {
		ab = x
		goto v
	}
	goto f
y:
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	f = 33
	J = 8
	e = al + (am+(an+(ao+(ap+(aq+(ar+(as+e*f)*f)*f)*f)*f)*f)*f)*f
	d = d + J
	i = i - J
	goto x
k:
	az = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	v = az + Q*33
	goto D
g:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	Q = ay + P*33
	R = u + 1
	goto k
l:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	P = ax + O*33
	u = t + 1
	goto g
h:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	O = aw + N*33
	t = s + 1
	goto l
m:
	av = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	N = av + L*33
	s = r + 1
	goto h
i:
	au = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	L = au + K*33
	r = q + 1
	goto m
C:
	at = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	K = at + e*33
	q = o - i + 1
	goto i
z:
	Q = e
	R = g
	goto k
A:
	O = e
	t = g
	goto l
B:
	L = e
	r = g
	goto m
j:
	goto G
F:
	x = 0
	goto j
r:
	m.StepsLeft = b - 1
	aF = Fn4391(m, c)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aG
	goto s
c:
	D = 0
	goto u
}
func Fn3088(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, c, n, e, o, f, p, g, q, h, i, r int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 12 {
		goto b
	}
	d = l0
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if l == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 26 {
		goto e
	}
	h = c
	i = f
f:
	if i&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4535(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = k
	goto c
d:
	m.StepsLeft = b - 1
	Fn4551(m, c)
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
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if p&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = g
	i = q
	goto f
}
func Fn3098(m *base.Module) int32 {
	a := m.M
	var d, c, g, l, e, n, h, o, p, q, r, b, s, i, j, k int32
	var t, f int32
	d = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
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
	p = *(*int32)(unsafe.Add(a, _consts[147]))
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
	j = 8455490
f:
	return j
e:
	j = i + 16
	goto f
}
func Fn3100(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, d, l, n, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		f = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b - 1
	d = Fn4855(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1852399981
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d
	goto b
c:
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	h = Fn4658(m, g, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn3110(m, b, d)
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
func Fn3118(m *base.Module, l0 int32) int32 {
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
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j, k int32
	_ = f
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = 0
	m.StepsLeft = a - 1
	f = Fn4350(m, b+24, l1, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if l0&512 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	Fn4372(m, 1, 8432919, b)
	c = m.M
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
	return
b:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = d
	m.StepsLeft = a - 1
	Fn4376(m, 0, 8432919, b+16)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn4832(m, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return
}
func Fn3125(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(c, _consts[26]))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	d = l1 & 15
	if d == 6 {
		goto d
	}
	e = 8497776
e:
	if d == 5 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a - 1
	Fn3124(m, l1, f, b)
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
	Fn520(m, 8469674, 0)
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
	e = 8497722
	goto e
f:
	f = 8497798
	goto g
}
func Fn3129(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, l, c, d, h, i, n, o, p, q, r, j, k int32
	_, _ = o, q
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(b, uint32(e)+80))
	c = l0 + 56
	d = l
	h = f << 2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn4442(m, g, i, c-8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
f:
	j = 4
	k = h - j
	if k != 0 {
		c = c + 16
		d = d + j
		h = k
		goto c
	}
	goto b
d:
	m.StepsLeft = a - 1
	o = Fn4464(m, g, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto f
	}
e:
	m.StepsLeft = a
	return
}
func Fn3159(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3160(m, l1)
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
	l = *(*int32)(unsafe.Add(b, _consts[26]))
	if l != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn4455(m, l0, l1, 11299088)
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
	Fn4470(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn3179(m, l0, l1, l2, l3, d+12)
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
	Fn4535(m, c)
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
	Fn4551(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = *(*int32)(unsafe.Add(a, _consts[26]))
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
				*(*int32)(unsafe.Add(a, _consts[27])) = c
				*(*int32)(unsafe.Add(a, uint32(b))) = 11299776
			}
		}
	}
	return
}
func Fn3198(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, k, l, i, d, c, n, e, o, f, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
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
	k = Fn3199(m, l0, h)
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
	g = *(*int32)(unsafe.Add(b, _consts[4]))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
	if p != 1 {
		d = g
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3199(m, g, f)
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
func Fn3218(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4585(m, l0+f, g, l0+h)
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
	Fn4551(m, o)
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
func Fn3220(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4585(m, l0+f, l0+g, h)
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
	Fn4551(m, o)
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
func Fn3225(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4585(m, l0+n, e, h)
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
	Fn3176(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11299088
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3176(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11299088
	goto e
}
func Fn3234(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3233(m, l0, l1, d, c)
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
func Fn3235(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3233(m, l0, l1, d, c)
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
func Fn3236(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3233(m, l0, l1, d, c)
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
func Fn3239(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3238(m, l0, l1, d, c)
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
func Fn3240(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3238(m, l0, l1, d, c)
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
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3238(m, l0, l1, d, c)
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
func Fn3252(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3251(m, l0, l1, d, c)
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
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3251(m, l0, l1, d, c)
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
func Fn3256(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3255(m, l0, l1, d, c)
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
func Fn3257(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3255(m, l0, l1, d, c)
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
func Fn3260(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3259(m, l0, l1, d, c)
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
func Fn3261(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3259(m, l0, l1, d, c)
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
func Fn3263(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4582(m, l0+f, g, l0+h)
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
	Fn4551(m, o)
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
func Fn3265(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4582(m, l0+f, l0+g, h)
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
	Fn4551(m, o)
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
func Fn3270(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4582(m, l0+n, e, h)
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
	Fn3176(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11299088
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3176(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11299088
	goto e
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, n, c, o, e, p, f, q, r, s int32
	_ = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 0 {
		goto c
	}
	d = l2
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	j = Fn4592(m, l0+i, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if l&6 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
c:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = 11299088
		goto d
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3278(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4588(m, l0+f, l0+g, h)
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
	Fn4551(m, o)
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
func Fn3282(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4588(m, l0+n, e, h)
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
	Fn3176(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11299088
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3176(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11299088
	goto e
}
func Fn3364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn3462(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, e, l, n, d, o, f, p, g, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 12 {
		goto c
	}
	e = c
d:
	m.StepsLeft = b - 1
	Fn3475(m, l0+16, h, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if o == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 56
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = k
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, d, l, e, n, f, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3478(m, l0+16, l0+g, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 56
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3478(m, l0+16, f, c, l1, l0)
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
	Fn3176(m, d, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		f = 11299088
		goto b
	}
e:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	goto d
}
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, k, l, e, n, o, d, p, f, q, g, r, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 12 {
		goto c
	}
	e = c
d:
	m.StepsLeft = b - 1
	Fn3467(m, l0+h, i, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 56
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	e = l
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3487(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3470(m, l0+g, f, c, l1, l0)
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
	Fn3176(m, d, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 11299088
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
}
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3492(m, l0, l1)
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
func Fn3494(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3495(m, l0, l1)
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
func Fn3497(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3498(m, l0, l1)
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
func Fn3500(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3501(m, l0, l1)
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
func Fn3549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, c, i, d, j, k, l, n, o, p, q, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 6 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	o = Fn4575(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = q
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
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto g
b:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3564(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3565(m, l0, l1)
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
func Fn3567(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3565(m, l0, l1)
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
	Fn4551(m, j)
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
func Fn3573(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, e, p, f, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if g != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	m.StepsLeft = b - 1
	k = Fn4456(m, j, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3166(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3604(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4456(m, g, c)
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
	Fn3166(m)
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
	Fn4551(m, o)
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
func Fn3663(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3662(m, f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3673(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn654(m, f, l0+g)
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
	Fn4551(m, n)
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
func Fn3693(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3688(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3714(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3709(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3730(m, f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3733(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3730(m, l0+f, g, 1, l1, l0)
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
	Fn4551(m, l)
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
func Fn3735(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3730(m, l0+f, l0+g, 8, l1, l0)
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
	Fn4551(m, l)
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
func Fn3737(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3730(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4551(m, j)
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
func Fn3794(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3790(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3807(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3806(m, f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3810(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3806(m, l0+f, l0+g, 2, l1, l0)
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
	Fn4551(m, l)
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
func Fn3814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, c, e, h, f, i, j, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g - 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) <= uint32(d) {
		goto b
	}
	f = d
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+f*20)+11)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k | -2147483648
d:
	return l1 + 28
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l & 2147483647
	goto d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if h&64 == 0 {
		goto a
	}
	f = e
	goto c
}
func Fn3829(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3126(m, i, j, k)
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
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn3132(m, h, l2)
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
	Fn4551(m, o)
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
func Fn3889(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn3884(m, l0, l1, e, c)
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
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[149]))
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
	R = Fn6410(m, f+16, d+16, z)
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
	aa = Fn4662(m, o, i, u)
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
	C = *(*int32)(unsafe.Add(a, _consts[149]))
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
	X = Fn6410(m, h+16, c+16, G)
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
	Fn676(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto m
n:
	m.StepsLeft = b - 1
	S = Fn4391(m, c)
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
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, k, l, c, f, n, x, o, g, p, d, e, y, q int32
	var z, A, r, h, s, i, j, B, C, D, E, F, t, G, H, I int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(u+v)))
	if w == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return l1 + 28
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
d:
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f+(n|x)<<2)))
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
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(y != n) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != z {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn6410(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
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
	j = i
h:
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = Fn4662(m, j, l, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if F != 0 {
		goto f
	}
	t = D
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(G+H))) = t
	goto e
a:
	j = 0
	goto h
i:
	t = 0
	goto k
j:
	m.StepsLeft = b
	return 0
}
func Fn3996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, e, k, l, f, g, n, o int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + h
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d == 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 10 {
		f = c
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4370(m, 8, 8478957, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3806(m, c, e, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return o + 28
b:
	m.StepsLeft = a - 1
	Fn3688(m, f, g, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
c:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	f = j
	g = i
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, k, e, l, n, f, g, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + h
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d == 12 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = l0 + k
	if d == 10 {
		f = c
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4370(m, 8, 8478957, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3806(m, c, e, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p + 28
b:
	m.StepsLeft = a - 1
	Fn3688(m, f, g, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
c:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	f = j
	g = l0 + i
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn4027(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	m.StepsLeft = b - 1
	Fn196(m, c, 1)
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
func Fn4033(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[26])) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+68))
	q = base.I32_div_s(l1-p, int32(28))
	m.StepsLeft = b - 1
	r = Fn3986(m, l0, l1, n, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return r
a:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if g != 1 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)+68))
		e = 28
		m.StepsLeft = b
		return k + d*e + e
	}
	m.StepsLeft = b - 1
	h = Fn3199(m, l0, l1)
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
func Fn4039(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4042(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if k != 1 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn3199(m, l0, e)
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
func Fn4045(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4605(m, l0+f, g, l0+h)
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
	Fn4551(m, o)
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
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4605(m, l0+f, l0+g, h)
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
	Fn4551(m, o)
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
func Fn4052(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4605(m, l0+n, e, h)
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
	Fn3176(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11299088
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3176(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11299088
	goto e
}
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4376(m, e, 8398127, e)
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
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn6410(m, e+16, c+16, r)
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if G != 1 {
		k = v
		goto d
	}
	w = v
i:
	m.StepsLeft = b - 1
	H = Fn3199(m, l0, w)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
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
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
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
	k = Fn3199(m, l0, d)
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
func Fn4113(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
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
	k = Fn3199(m, l0, d)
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
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[150]))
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
	B = Fn6410(m, e+16, c+16, q)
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
func Fn4134(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3195(m, l0+4, h, c+12, i+j)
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
func Fn4138(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4470(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn4143(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4150(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4152(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4158(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4159(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4233(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4235(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4246(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4247(m *base.Module, l0 int32, l1 int32) int32 {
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
		i = Fn3583(m, l0, l1)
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
func Fn4250(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn3884(m, l0, l1, e, c)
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
func Fn4262(m *base.Module, l0 int32, l1 int32) {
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
	Fn4274(m, l0)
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
func Fn4268(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	b = Fn4878(m, (e-int32(uint32(f^-1)>>30)&1)<<4+48)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = c - 1
	Fn4274(m, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if j&64 != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b+l<<4+40))) = 0
	goto c
}
func Fn4269(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var e, f, i, b, d, j, k, g, l, h, n int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if i&32 == e {
	} else {
		b = l0 + 40
		d = e
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			j = *(*int32)(unsafe.Add(a, uint32(f)+24))
			if uint32(j) <= uint32(d) {
				break
			}
			if l1 != 0 {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				if k == 0 {
				} else {
					g = b + 4
					l = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(g))) = l | 2
				}
			} else {
				h = b + 4
				n = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = n & -3
			}
			b = b + 16
			d = d + 1
			continue
			break
		}
	}
	m.StepsLeft = c
	return
}
func Fn4273(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var e, f, g, c, h, d, k, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[151]))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[152]))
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
func Fn4276(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4292(m *base.Module, l0 int32) int32 {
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
	n = Fn4289(m, b)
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
	k = Fn4278(m, b)
	c = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(c, uint32(k)))
	e = l
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn6410(m, e+16, l2+16, v)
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
	y = Fn4391(m, l2)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = z
	goto j
b:
	n = 0
	goto l
}
func Fn4298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var e, f, b, g, h, c, i, d int32
	if l1 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = 1
	if l0 == l1 {
		d = e
	} else {
		f = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = *(*int32)(unsafe.Add(j, uint32(f)+8))
			if l1 != b {
				g = b
			} else {
				g = 0
			}
			if g != 0 {
				f = b
				continue
			}
			break
			break
		}
		if b != 0 {
			d = e
		} else {
			h = l1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = *(*int32)(unsafe.Add(j, uint32(h)+8))
				if c != 0 {
					i = base.B2i32(l0 != c)
				} else {
					i = 0
				}
				if i != 0 {
					h = c
					continue
				}
				break
				break
			}
			d = base.B2i32(c != 0)
		}
	}
	m.StepsLeft = a
	return d
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, e, f, j, k, g, l, h, n int32
	i = m.G0
	b = i - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&4 != 0 {
		e = 8480714
	} else {
		e = 8503795
	}
	if d&1 != 0 {
		f = 8518868
	} else {
		f = e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l2 != 0 {
		g = l2 + 4
	} else {
		g = 11297248
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	if l2 != 0 {
		h = 8581534
	} else {
		h = 8485077
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = c - 1
	Fn4376(m, 0, 8526344, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4361(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, c, g, h int32
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	if e == 0 {
		goto b
	}
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(d)
	c = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = c
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	Fn6237(m, g, -1)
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
	Fn6298(m, -1)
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
func Fn4386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn6400(m, l1+16)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(u != 0)
b:
	v = 11298556
	w = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(e)
	if base.B2i32(e == 0)|w&1 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[160]))
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4830(m, 65536)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	z = 11298552
	*(*int32)(unsafe.Add(a, _consts[160])) = n
	*(*int64)(unsafe.Add(a, _consts[161])) = 70368744187665
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[160]))
	if B != 0 {
		goto l
	}
m:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	C = Fn6255(m, c)
	a = m.M
	b = m.StepsLeft
	D = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[162])) = D + E*1000000000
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
	p = Fn4599(m, l1+16, i, 8477641, i)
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
	r = Fn4599(m, l1+16, j, 8423668, j)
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
	t = Fn4599(m, l1+16, l, 8454923, l)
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
	*(*int64)(unsafe.Add(a, _consts[163])) = d
	*(*int64)(unsafe.Add(a, _consts[164])) = d
	*(*int64)(unsafe.Add(a, _consts[165])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[166])) = d
	*(*int64)(unsafe.Add(a, _consts[167])) = d
	*(*int64)(unsafe.Add(a, _consts[168])) = d
	*(*int32)(unsafe.Add(a, _consts[169])) = 1
	g = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = g
	*(*int32)(unsafe.Add(a, _consts[171])) = g
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(g)
	goto m
}
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, e, g int32
	m.StepsLeft = a - 1
	b = Fn4881(m, 1, l1, l3&-8+24)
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
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, k, N, O, w, e, i, x, P, Q, R, y, c, l, h, d int32
	var z, S, T, U, V, W, X, Y, Z, f, A, g, aa, B, n, ab int32
	var C, o, ac, D, p, ad, E, q, ae, F, r, af, G, H, ag, s int32
	var I, ah, J, K, j, ai, t, aj, ak, u, al, L, am int32
	v = m.G0
	k = l2 + 1
	if 32769 <= uint32(k) {
		goto j
	}
	w = v - (l2+16)&-16
	m.G0 = w
	e = w
k:
	i = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l1 + i
	if uint32(x) < uint32(l1+l2) {
		goto m
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l2))) = uint8(R)
	y = 0
	c = 5381
	l = y
	h = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = e + l
	z = l2 + h
	if 8 <= uint32(z) {
		goto o
	}
	g = e - h
	switch z - 1 {
	case 0:
		goto p
	case 1:
		F = c
		r = g
		goto b
	case 2:
		goto q
	case 3:
		D = c
		p = g
		goto c
	case 4:
		goto r
	case 5:
		B = c
		n = g
		goto d
	case 6:
		goto s
	default:
		s = c
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = I + (ah|s)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto v
	}
	j = K + I
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ai != s|-2147483648 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aj != l2 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn6410(m, t+16, e, l2)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		u = j
		goto e
	}
a:
	J = j + 12
	goto u
j:
	m.StepsLeft = b - 1
	N = Fn4878(m, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		e = N
		goto k
	}
w:
	m.StepsLeft = b
	return 0
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(Q)
	i = i + 1
	goto l
x:
	if u != 0 {
		goto y
	}
	L = 0
z:
	if 32769 <= uint32(k) {
		goto A
	}
f:
	m.G0 = v
	m.StepsLeft = b
	return L
o:
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	f = 33
	A = 8
	c = S + (T+(U+(V+(W+(X+(Y+(Z+c*f)*f)*f)*f)*f)*f)*f)*f
	l = l + A
	h = h - A
	goto n
g:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	s = ag + G*33
	goto t
b:
	af = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	G = af + F*33
	H = r + 1
	goto g
h:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = ae + E*33
	r = q + 1
	goto b
c:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	E = ad + D*33
	q = p + 1
	goto h
i:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	D = ac + C*33
	p = o + 1
	goto c
d:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	C = ab + B*33
	o = n + 1
	goto i
s:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	B = aa + c*33
	n = e - h + 1
	goto d
p:
	G = c
	H = g
	goto g
q:
	E = c
	q = g
	goto h
r:
	C = c
	o = g
	goto i
e:
	goto x
v:
	u = 0
	goto e
y:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	L = al
	goto z
A:
	m.StepsLeft = b - 1
	Fn4832(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	goto f
	goto f
}
func Fn4408(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4631(m, l1, n)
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
	C = Fn6410(m, e+16, c+16, r)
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
	Fn4832(m, c)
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
	x = Fn4391(m, c)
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
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn4420(m *base.Module, l0 int32) {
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
	k = Fn4878(m, c<<4|8)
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
	g = Fn4830(m, c<<4|8)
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
	i = Fn4864(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto b
}
func Fn4421(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, c, n, o, e int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&128 != 0 {
		goto c
	}
	if d == 8 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn4889(m, d<<4|8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	if c == 0 {
		goto e
	}
	n = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = c - o<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(e-8))) = -1
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn4830(m, d<<4|8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	i = Fn4889(m, 136)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto b
e:
	m.StepsLeft = a
	return -1
}
func Fn4426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var k, l, n, a, d, e, o, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, _consts[173]))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(c, _consts[174]))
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
func Fn4427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var g, h, c, d, i, e, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[173]))
	h = *(*int32)(unsafe.Add(b, _consts[174]))
	c = h
	d = g * 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			i = *(*int32)(unsafe.Add(b, uint32(c)))
			if i != l0 {
			} else {
				e = c + 4
				j = *(*int32)(unsafe.Add(b, uint32(e)))
				if j != l1 {
				} else {
					*(*int32)(unsafe.Add(b, uint32(e))) = l2
				}
			}
			f = 12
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
func Fn4433(m *base.Module, l0 int32) int32 {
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
func Fn4439(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, l, f, n, g, h, o int32
	i = *(*int32)(unsafe.Add(b, _consts[173]))
	c = 4
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return
	}
	j = *(*int32)(unsafe.Add(b, _consts[174]))
	e = j + c
	k = *(*int32)(unsafe.Add(b, uint32(e-4)))
	if l0 == k {
		goto b
	}
c:
	c = c + 12
	d = d - 1
	goto a
b:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	f = Fn4434(m, l1, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = *(*int32)(unsafe.Add(b, _consts[174]))
		h = c + g + 4
		o = *(*int32)(unsafe.Add(b, uint32(h)))
		*(*int32)(unsafe.Add(b, uint32(g+f*12)+8)) = o
		*(*int32)(unsafe.Add(b, uint32(h))) = f
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn4481(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4490(m *base.Module, l0 int32, l1 int32) {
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
func Fn4495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, l, c, n, d, o, e, p, f, g, q int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if h&4 != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
	m.StepsLeft = a - 1
	Fn4494(m, l0, 152, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 26 {
		goto f
	}
	f = l0
	g = d
g:
	if g&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4535(m, f)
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
	Fn4428(m, l0)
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
	Fn4470(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if o&2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = e
	g = p
	goto g
}
func Fn4517(m *base.Module, l0 int32, l1 int32) {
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
	Fn4378(m, 8410488, 0)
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
	Fn4501(m, k, c|q, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn4521(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4411(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	l = Fn4442(m, e, k, c)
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
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn4861(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn96(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10218272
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
	k = Fn4434(m, f-48, 0)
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
func Fn4526(m *base.Module, l0 int32) {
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
	Fn4471(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4468(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4266(m, l0)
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
	Fn4501(m, k<<3, c|1, 0)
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
func Fn4527(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, h, i, r, s, t, c, f, u, v, w, x, y, d int32
	var j, g, z, k, A, l, n, o int32
	p = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	e = Fn4524(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 48
	i = e - h
	m.StepsLeft = b - 1
	Fn4476(m, i, l0-h, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-28)))
	t = *(*int32)(unsafe.Add(a, uint32(e-32)))
	c = t
	f = s * 24
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto d
	}
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u != 0 {
		goto e
	}
f:
	o = 24
	c = c + o
	f = f - o
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn4500(m, v<<3, i|1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(y != 10)|base.B2i32(j != 1) == 0 {
		goto g
	}
	l = j
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = l + 1
b:
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	l = A
	n = g
	goto h
}
func Fn4531(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[174]))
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
func Fn4546(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[176]))
	m.StepsLeft = a - 1
	g = Fn707(m, c, f)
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
	Fn4372(m, 1, 8442466, 0)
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
	*(*int32)(unsafe.Add(b, uint32(d)+160)) = 11202000
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 48
	*(*int32)(unsafe.Add(b, _consts[177])) = d
	m.StepsLeft = a - 1
	Fn4372(m, 1, 8499959, 0)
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
func Fn4552(m *base.Module, l0 int32) {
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
	Fn4535(m, g)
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
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[178])))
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
func Fn4553(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, e, o, f, p, g, h, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 26 {
		goto c
	}
	g = c
	h = e
d:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4535(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k&15<<2)+uint32(_consts[178])))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if o&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = p
	goto d
}
func Fn4555(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, d, c, j, e, k, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(i != 10)|base.B2i32(d != 1) == 0 {
		goto b
	}
	f = d
	g = b
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if e&65280 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k
	g = c
	goto c
}
func Fn4557(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, d, k, l, n, f, o, g, h, p, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto c
	}
	if d == 26 {
		goto d
	}
	g = c
	h = d
e:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4535(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn4874(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[178])))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = o
	goto e
}
func Fn4590(m *base.Module, l0 int32) int32 {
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
	Fn4370(m, 4096, 8462768, c)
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
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, g, c, d, e, f, k, l, h, i int32
	if l0 == l2 {
		goto a
	}
	j = base.B2i32(uint32(l1) < uint32(l3))
	if uint32(l1) < uint32(l3) {
		goto b
	}
	g = l3
c:
	c = l0
	d = l2
	e = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	f = 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[14]))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[14]))))
	if h == i {
		c = c + f
		d = d + f
		e = e - f
		goto d
	}
	m.StepsLeft = a
	return h - i
a:
	m.StepsLeft = a
	return 0
b:
	g = l1
	goto c
e:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - j
}
func Fn4613(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4612(m, c, g)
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
func Fn4621(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4622(m *base.Module, l0 int32) int32 {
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
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn4644(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[179]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[180]))
	if d != 0 {
		goto d
	}
e:
	base.MemoryCopy(m, int32(11298748), l0, int32(56))
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[179])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4468(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[180]))
	m.StepsLeft = a - 1
	Fn4875(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[180])) = 0
	goto e
}
func Fn4649(m *base.Module) {
	a := m.M
	var c, d, e, b int32
	_, _, _ = c, d, e
	c = 11298648
	*(*int32)(unsafe.Add(a, _consts[181])) = 0
	*(*int64)(unsafe.Add(a, _consts[182])) = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = 12
	d = 11298940
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	*(*int64)(unsafe.Add(a, _consts[185])) = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = 28
	e = 11299008
	*(*int32)(unsafe.Add(a, _consts[187])) = 0
	*(*int64)(unsafe.Add(a, _consts[188])) = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = 4
	*(*int64)(unsafe.Add(a, _consts[190])) = 0
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[191])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[192])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[157])) = b
	return
}
func Fn4651(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, _consts[193]))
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
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(b, _consts[193])) = l0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn4659(m *base.Module, l0 int32) {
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
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, f, i, j, k, l, n, o, d int32
	g = l1
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[194]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	f = Fn4441(m, e, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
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
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if j&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn4854(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
e:
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	*(*uint8)(unsafe.Add(b, uint32(d)+8)) = uint8(g)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	goto c
d:
	m.StepsLeft = a - 1
	k = Fn4830(m, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto e
}
func Fn4675(m *base.Module, l0 int32) int32 {
	f := m.M
	var c, a, d, e, b int32
	c = 1
	a = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+24)))
	if uint32(a-16) < 6 {
		b = c
		goto a
	}
	d = a - 122
	if int32(1)<<(uint(d)%32)&67174403 != 0 {
		goto b
	}
	e = 0
c:
	if base.B2i32(uint32(a-114) < 2)|e != 0 {
		b = c
		goto a
	}
	switch a - 194 {
	case 0, 2:
		b = c
		goto a
	case 1:
		goto d
	default:
	}
	if base.B2i32(a == 48)|base.B2i32(a == 154)|(base.B2i32(a == 180)|base.B2i32(a == 189)) != 0 {
		b = c
		goto a
	}
d:
	b = 0
a:
	return b
b:
	e = base.B2i32(uint32(d) <= 26)
	goto c
}
func Fn4690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn4684(m, l2)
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
func Fn4717(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[29]))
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
func Fn4723(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, f, h, n, i, d, o, g, p, q, j, r, s, c int32
	var t, u int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if 3 <= uint32(e-768) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4372(m, 64, 8398604, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	switch h - 512 {
	case 0, 1, 3:
		goto c
	case 2:
		goto d
	default:
	}
	switch h - 768 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	i = 0
h:
	if i == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4372(m, 64, 8398405, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.B2i32(e != 550)&base.B2i32(e != 516) != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4372(m, 64, 8398555, 0)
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
	return
j:
	m.StepsLeft = a - 1
	Fn4372(m, 64, 8395275, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = 1
	goto h
d:
	goto k
c:
	n = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = n
	goto g
i:
	d = 0
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if o != 256 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if p != 64 {
		c = d
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if q != 6 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+8))
	r = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if r != 7 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6410(m, j+16, 8532916, 7)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(s == 0)
b:
	if c != 0 {
		goto j
	}
	m.StepsLeft = a
	return
}
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, o, p, g, i, q, r, s, e, b, j, k, d, l, n int32
	var t, u int32
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(h)+64))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(o != 2) != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+68))
	g = p + f*28
	i = g - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 2 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g-16)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != s {
		goto a
	}
	e = 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(g-28)+24)))
	if uint32(b-16) < 6 {
		d = e
		goto b
	}
	j = b - 122
	if int32(1)<<(uint(j)%32)&67174403 != 0 {
		goto c
	}
	k = 0
d:
	if base.B2i32(uint32(b-114) < 2)|k != 0 {
		d = e
		goto b
	}
	switch b - 194 {
	case 0, 2:
		d = e
		goto b
	case 1:
		goto e
	default:
	}
	if base.B2i32(b == 48)|base.B2i32(b == 154)|(base.B2i32(b == 180)|base.B2i32(b == 189)) != 0 {
		d = e
		goto b
	}
e:
	d = 0
b:
	if d == 0 {
		goto a
	}
	if l0 == 43 {
		goto f
	}
	l = 34
g:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(l)
a:
	n = 0
	m.StepsLeft = c - 1
	t = Fn4678(m, n, l0, l1, n)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l2
	m.StepsLeft = c
	return f
c:
	k = base.B2i32(uint32(j) <= 26)
	goto d
f:
	l = 18
	goto g
h:
	m.StepsLeft = c
	return 0
}
func Fn4744(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, d, i, e, j, k, l, g, n int32
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 3
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(h)
	if l1 == f {
		goto b
	}
	c = l1 + 12
	d = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(i) <= uint32(d) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4745(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if k == 262 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4716(m, l0, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	c = c + 4
	d = d + 1
	goto c
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4754(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(g)
	goto e
}
func Fn4746(m *base.Module, l0 int32) int32 {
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
	l = Fn4736(m, b)
	c = m.M
	a = m.StepsLeft
	if l != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	n = Fn4735(m, b)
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
func Fn4747(m *base.Module, l0 int32) int32 {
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
									p = Fn4747(m, o)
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
func Fn4748(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn4678(m, f, 156, l0, f)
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
	Fn4372(m, 64, 8398450, 0)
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
func Fn4754(m *base.Module, l0 int32) {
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
	Fn4716(m, b+8, f)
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
	Fn4745(m, b+8)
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
	i = Fn4678(m, d, 70, b+8, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(i)+16)) = 4
	goto b
}
func Fn4755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, e, f, g, j, b int32
	h = *(*int32)(unsafe.Add(c, _consts[195]))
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
func Fn4782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[14]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[14]))))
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
	t = *(*int32)(unsafe.Add(b, uint32((l0-1)&65535<<2)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	m.StepsLeft = a - 1
	Fn4372(m, 64, 8481396, c)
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
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4716(m, d, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	l = Fn4733(m, l0, 123, d, e)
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
func Fn4814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4716(m, e, j)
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
	o = Fn4733(m, l0, 51, c+8, g)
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
	l = Fn4733(m, l0, 52, e, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn4816(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(b, _consts[157]))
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
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, c, f, g int32
	d = l1 + 4095
	m.StepsLeft = a - 1
	e = Fn4871(m, l0, int32(uint32(d)>>12))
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
func Fn4851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k int32
	e = l0 + 168
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4829(m, 8503311)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = a - 1
	Fn4829(m, 8503311)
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
	m.StepsLeft = a - 1
	Fn4829(m, 8503311)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 != f {
		e = c + 8
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[197]))
	if (g-1)&d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if uint32(h) < uint32(d) {
		goto e
	}
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn4870(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, e, f, o, p, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[198]))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j != 0 {
		goto a
	}
	e = l0 + 4095
	m.StepsLeft = a - 1
	f = Fn4871(m, c, int32(uint32(e)>>12))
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
func Fn4877(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, k, e, f, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[198]))
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto c
	}
	if l0&4095 != 0 {
		goto a
	}
	d = l0 & -2097152
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if j != c {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = l1 + 4095
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k - e&-4096
	f = 12
	m.StepsLeft = a - 1
	Fn4846(m, c, d, int32(uint32(l0)>>(uint(f)%32))&511, int32(uint32(e)>>(uint(f)%32)))
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn4829(m, 8503311)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn4878(m, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[198]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4827(m, h, 8569669, c)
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
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4879(m, l0, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[198]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4827(m, h, 8569669, c)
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
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4884(m, l0, base.I32_wrap_i64(e))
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
	g = *(*int32)(unsafe.Add(b, _consts[198]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4827(m, h, 8569669, c)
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
func Fn4885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, j, k, l, d, e, n, f int32
	var h int64
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	h = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.B2i32(int64(uint64(h)>>32) == 0) == g {
		goto b
	}
	d = base.I32_wrap_i64(h)
	m.StepsLeft = a - 1
	e = Fn4878(m, d)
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
	base.MemoryFill(m, e, int32(0), d)
	f = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	j = *(*int32)(unsafe.Add(b, _consts[198]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn4827(m, k, 8569669, c)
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
func Fn4886(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, B, e, C, f, D, g, E, r, h, F, j, c, s, t, u int32
	var v, k, w, x, y, l, z, A, G, d, n, i, H, I, J, o int32
	var K, p int32
	q = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	if l0&3 == q {
		c = l0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C == 0 {
		goto d
	}
	f = l0 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if D == 0 {
		d = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if E == 0 {
		d = g
		goto b
	}
	r = 3
	h = l0 + r
	if h&r == 0 {
		c = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		d = h
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		d = j
		goto b
	}
	c = j
a:
	s = c - 5
	t = c - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	k = t + u
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = k
		goto e
	}
	y = v
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if G != 0 {
		y = A
		l = l + z
		goto f
	}
	d = A
b:
	n = d - l0
g:
	i = n + 1
	if i == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	o = Fn4878(m, i)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	if i == 0 {
		p = o
		goto c
	}
	base.MemoryCopy(m, o, l0, i)
	p = o
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return p
d:
	n = 0
	goto g
h:
	H = *(*int32)(unsafe.Add(b, _consts[198]))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H)+164)))
	*(*int32)(unsafe.Add(b, uint32(e))) = n
	m.StepsLeft = a - 1
	Fn4827(m, I, 8573504, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		p = q
		goto c
	}
i:
	m.StepsLeft = a
	return 0
}
func Fn4887(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4878(m, e)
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
	h = *(*int32)(unsafe.Add(b, _consts[198]))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4827(m, i, 8573504, c)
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
func Fn4888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, d, k, f, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = l1 + 1
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn6434(m, e)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(k)
	f = d
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn4840(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[198]))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4827(m, i, 8573504, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 0
		goto e
	}
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn4920(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 2823
	*(*int32)(unsafe.Add(b, uint32(c))) = 2824
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	c = Fn6434(m, l0)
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
func Fn4945(m *base.Module, l0 int32) {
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
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			l = Fn4968(m, l0, l1, l2, l3, l4, k, i)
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
func Fn5019(m *base.Module, l0 int32, l1 int32) {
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
	Fn4832(m, l0)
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
	Fn4832(m, c)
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
func Fn5044(m *base.Module, l0 int32, l1 int32) {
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
	p = 10355424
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
		Fn5043(m, l1, G)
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
			Fn5043(m, l1, p+h)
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
		Fn5043(m, l1, L)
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
			Fn5043(m, l1, j+i)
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
func Fn5045(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5057(m *base.Module, l0 int32, l1 int32) {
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
func Fn5061(m *base.Module, l0 int32, l1 int32) {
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
func Fn5062(m *base.Module, l0 int32, l1 int32) {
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
func Fn5063(m *base.Module, l0 int32, l1 int32) {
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
func Fn5074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, S, T, A, B, j, C, U, d, D, V, e, k, l, n, E int32
	var f, o, p, F, q, G, H, I, W, r, X, c, J, K, Y, g int32
	var L, Z, h, s, t, u, N, i, v, w, O, x, P, Q, R, aa int32
	var y int32
	_, _ = V, Z
	z = 1
	if l1 == 0 {
		y = z
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+208))
		if S != 0 {
			y = z
		} else {
			T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			A = 3
			B = int32(uint32(T) >> (uint(A) % 32))
			j = *(*int32)(unsafe.Add(a, uint32(l0)+204))
			C = l0 + j&-8
			U = *(*int32)(unsafe.Add(a, uint32(C)))
			d = j & 7
			D = d << (uint(A) % 32)
			V = base.B2i32(uint32(d) < 4)
			if uint32(d) < 4 {
				e = l1 << (uint(D) % 32)
			} else {
				e = 0
			}
			k = (int32(uint32(e)>>1)^e)&572662306*3 ^ e
			l = (int32(uint32(k)>>2)^k)&202116108*5 ^ k
			n = (int32(uint32(l)>>4)^l)&15728880*17 ^ l
			E = (int32(uint32(n)>>8)^n)&65280*257 ^ n
			if uint32(d) < 4 {
				f = 0
			} else {
				f = l1 << (uint(D-32) % 32)
			}
			o = (int32(uint32(f)>>1)^f)&572662306*3 ^ f
			p = (int32(uint32(o)>>2)^o)&202116108*5 ^ o
			F = 4
			q = (int32(uint32(p)>>(uint(F)%32))^p)&15728880*17 ^ p
			G = (int32(uint32(q)>>8)^q)&65280*257 ^ q
			H = 16
			*(*int32)(unsafe.Add(a, uint32(C))) = U ^ (E&65535 | G<<(uint(H)%32))
			I = l0 + (j|F)&-4
			W = *(*int32)(unsafe.Add(a, uint32(I)))
			*(*int32)(unsafe.Add(a, uint32(I))) = W ^ (G&-65536 | int32(uint32(E)>>(uint(H)%32)))
			if 0 <= base.I32_extend8_s(l1) {
				c = B - 1
			} else {
				r = B - 1
				X = *(*int32)(unsafe.Add(a, uint32(l0)+204))
				if r != X {
					c = r
				} else {
					m.StepsLeft = b - 1
					Fn5072(m, l0)
					a = m.M
					b = m.StepsLeft
					c = r
				}
			}
			J = 128
			K = l0 + c&-8
			Y = *(*int32)(unsafe.Add(a, uint32(K)))
			g = c & 7
			L = g << 3
			Z = base.B2i32(uint32(g) < 4)
			if uint32(g) < 4 {
				h = J << (uint(L) % 32)
			} else {
				h = 0
			}
			s = (int32(uint32(h)>>1)^h)&572662306*3 ^ h
			t = (int32(uint32(s)>>2)^s)&202116108*5 ^ s
			u = (int32(uint32(t)>>4)^t)&15728880*17 ^ t
			N = (int32(uint32(u)>>8)^u)&65280*257 ^ u
			if uint32(g) < 4 {
				i = 0
			} else {
				i = J << (uint(L-32) % 32)
			}
			v = (int32(uint32(i)>>1)^i)&572662306*3 ^ i
			w = (int32(uint32(v)>>2)^v)&202116108*5 ^ v
			O = 4
			x = (int32(uint32(w)>>(uint(O)%32))^w)&15728880*17 ^ w
			P = (int32(uint32(x)>>8)^x)&65280*257 ^ x
			Q = 16
			*(*int32)(unsafe.Add(a, uint32(K))) = Y ^ (N&65535 | P<<(uint(Q)%32))
			R = l0 + (c|O)&-4
			aa = *(*int32)(unsafe.Add(a, uint32(R)))
			*(*int32)(unsafe.Add(a, uint32(R))) = aa ^ (P&-65536 | int32(uint32(N)>>(uint(Q)%32)))
			m.StepsLeft = b - 1
			Fn5072(m, l0)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967296
			y = 0
		}
	}
	m.StepsLeft = b
	return y
}
func Fn5075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5086(m *base.Module, l0 int32, l1 int32) {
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
	l = 10358544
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
		Fn5085(m, l1, B)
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
			Fn5085(m, l1, l+g)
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
		Fn5085(m, l1, G)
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
			Fn5085(m, l1, q+h)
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
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5090(m *base.Module, l0 int32, l1 int32) {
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
	l = 10358544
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
		Fn5089(m, l1, B)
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
			Fn5089(m, l1, l+g)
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
		Fn5089(m, l1, G)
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
			Fn5089(m, l1, q+h)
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
func Fn5094(m *base.Module, l0 int32, l1 int32) {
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
	l = 10358544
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
		Fn5093(m, l1, B)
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
			Fn5093(m, l1, l+g)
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
		Fn5093(m, l1, G)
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
			Fn5093(m, l1, q+h)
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
func Fn5095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4336155066020087143
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -8526495038839145832
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 8526495042105434608
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn5098(m *base.Module, l0 int32, l1 int32) {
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
	l = 10358544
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
		Fn5097(m, l1, B)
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
			Fn5097(m, l1, l+g)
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
		Fn5097(m, l1, G)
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
			Fn5097(m, l1, q+h)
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
func Fn5104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn5223(m, l0, l2, 8568882)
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
func Fn5116(m *base.Module, l0 int32, l1 int32) {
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
			f = ac + 10384752
			g = ac + 10383728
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
					d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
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
func Fn5123(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, d, b, e, g, h, i, o, f, j, k, l int32
	n = m.G0
	d = n - 32
	m.G0 = d
	b = -32
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != 0 {
			g = 32
			h = *(*int32)(unsafe.Add(c, uint32(l1+b+g)))
			*(*int32)(unsafe.Add(c, uint32(b+d+g))) = h
			i = l0 + b - -64
			o = *(*int32)(unsafe.Add(c, uint32(i)))
			f = o + e
			j = h + f
			*(*int32)(unsafe.Add(c, uint32(i))) = j
			if f != 0 {
				k = 0
			} else {
				k = e
			}
			if uint32(j) < uint32(f) {
				l = 1
			} else {
				l = k
			}
			b = b + 4
			e = l
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	Fn5124(m, l0, d)
	c = m.M
	a = m.StepsLeft
	m.G0 = d + 32
	m.StepsLeft = a
	return
}
func Fn5127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	h := m.M
	var i, b, c, d, e, p, f, g, j, q, r, k, l, n, o, s int32
	var t int32
	i = *(*int32)(unsafe.Add(h, uint32(l0)))
	b = l1
	c = l2
	d = i & 65535
	e = int32(uint32(i) >> 16)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			p = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
			f = d + p
			g = f + e
			if 2147483647 <= uint32(g) {
				j = 65521
				q = base.I32_rem_u_s(f, j)
				r = base.I32_rem_u_s(g, j)
				k = q
				l = r
			} else {
				k = f
				l = g
			}
			n = 1
			b = b + n
			c = c - n
			d = k
			e = l
			continue
		}
		break
		break
	}
	o = 65521
	s = base.I32_rem_u_s(d, o)
	t = base.I32_rem_u_s(e, o)
	*(*int32)(unsafe.Add(h, uint32(l0))) = s | t<<16
	m.StepsLeft = a
	return
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5143(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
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
func Fn5148(m *base.Module, l0 int32, l1 int32) {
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
func Fn5149(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, w, d, c, g, x, O, P, Q, R, S, T, U, V int32
	var e, y, f, W, z, o, X, A, p, Y, B, q, Z, C, r, aa int32
	var D, s, ab, E, F, ac, t, G, ad, H, I, i, ae, u, af, ag int32
	var h, J, K, ah, L, N, ai, v, aj, j int32
	k = 0
	if l1 == k {
		j = k
		goto a
	}
	l = 8511219
	n = 4
	w = 0
	d = 5381
	c = w
	g = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = n + g
	if 8 <= uint32(x) {
		goto k
	}
	f = l - g
	switch x - 1 {
	case 0:
		goto l
	case 1:
		D = d
		s = f
		goto c
	case 2:
		goto m
	case 3:
		B = d
		q = f
		goto d
	case 4:
		goto n
	case 5:
		z = d
		o = f
		goto e
	case 6:
		goto o
	default:
		t = d
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = G + (ad|t)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto r
	}
	i = I + G
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ae != t|-2147483648 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if af != n {
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn6410(m, u+16, l, n)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		h = i
		goto f
	}
b:
	H = i + 12
	goto q
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return
s:
	if h == 0 {
		j = k
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 10 {
		goto t
	}
	L = h
	N = J
u:
	if N&255 == 4 {
		goto v
	}
	v = 0
	m.StepsLeft = b - 1
	Fn6185(m, v, 8192, 8566735, v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto w
	}
	j = v
	goto a
k:
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[205]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[206]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[207]))))
	e = 33
	y = 8
	d = O + (P+(Q+(R+(S+(T+(U+(V+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + y
	g = g - y
	goto j
g:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	t = ac + E*33
	goto p
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	E = ab + D*33
	F = s + 1
	goto g
h:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	D = aa + C*33
	s = r + 1
	goto c
d:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	C = Z + B*33
	r = q + 1
	goto h
i:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	B = Y + A*33
	q = p + 1
	goto d
e:
	X = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	A = X + z*33
	p = o + 1
	goto i
o:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[207]))))
	z = W + d*33
	o = l - g + 1
	goto e
l:
	E = d
	F = f
	goto g
m:
	C = d
	r = f
	goto h
n:
	A = d
	p = f
	goto i
f:
	goto s
r:
	h = 0
	goto f
t:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ah
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	j = ai
	goto a
w:
	m.StepsLeft = b
	return
}
func Fn5190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, c, d, h, i, g int32
	var j, l, n, o, k int64
	e = l1
	f = l2
	c = l0
	d = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 8 {
			h = 1
			i = l0 + (d^h)<<3
			j = *(*int64)(unsafe.Add(a, uint32(e)))
			l = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = j + l
			n = *(*int64)(unsafe.Add(a, uint32(c)))
			o = *(*int64)(unsafe.Add(a, uint32(f)))
			k = j ^ o
			*(*int64)(unsafe.Add(a, uint32(c))) = n + k&4294967295*int64(uint64(k)>>32)
			g = 8
			e = e + g
			f = f + g
			c = c + g
			d = d + h
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) {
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
	Fn6452(m, c, g, f, h, f)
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
	Fn6452(m, d, j, i, k, i)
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
func Fn5219(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, d, z, f, A, g, B, n, h, C, i, c, o, p, q, r int32
	var j, s, t, u, k, v, w, D, e, l, x, E, F, G, H, I int32
	var J, K int32
	_ = I
	y = m.G0
	d = y - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z == 0 {
		goto d
	}
	f = l0 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		e = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		e = g
		goto b
	}
	n = 3
	h = l0 + n
	if h&n == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		e = h
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	c = i
a:
	o = c - 5
	p = c - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	j = p + q
	s = *(*int32)(unsafe.Add(b, uint32(j)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = j
		goto e
	}
	u = r
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if D != 0 {
		u = w
		k = k + v
		goto f
	}
	e = w
b:
	l = e - l0
g:
	m.StepsLeft = a - 1
	x = Fn4629(m, l0, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, x, l, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	I = Fn4441(m, 11300812, G, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4832(m, x)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	l = 0
	goto g
c:
	m.StepsLeft = a
	return
}
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn5250(m *base.Module, l0 int32) {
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
	Fn5229(m, i, f)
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
	Fn4832(m, l)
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
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn4910(m, l0, e, 0)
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
func Fn5273(m *base.Module, l0 int32, l1 int32) {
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
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b int32
	var c, d, e, f int64
	b = 0
	base.MemoryFill(m, l0, b, int32(128))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	c = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = f
	return
}
func Fn5305(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, l, e, n, o, p, f, g, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if j == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c-24))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c-32)))
	f = p + 48
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5295(m, g, l1)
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
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[208]))
	if k == l {
		goto a
	}
	goto c
	goto c
}
func Fn5311(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5314(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
b:
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8410204, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[208]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn5315(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
b:
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8410204, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[208]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn5324(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + int32(uint32(n)>>14)&1
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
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
c:
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8410204, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[208]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5325(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5328(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5329(m, l1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5334(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[208]))
	m.StepsLeft = b - 1
	j = Fn498(m, i, 8436308, 0)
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
func Fn5338(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[208]))
	m.StepsLeft = b - 1
	j = Fn498(m, i, 8436308, 0)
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
func Fn5346(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5351(m *base.Module, l0 int32, l1 int32) {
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
	Fn5295(m, f, l1)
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn5358(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	o = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, i, j, f, k, c, l, n, o, p, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 2 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	Fn5318(m, l0, l1, n, o+1, l, 32, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[26]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4376(m, f, 8410204, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[208]))
	if i == j {
		goto e
	}
	goto g
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = q
	goto d
}
func Fn5362(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5363(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 2
	goto d
}
func Fn5377(m *base.Module, l0 int32, l1 int32) {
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
	Fn5355(m, c+8, e, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn4456(m, h, e)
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
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5405(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, h, i, v, w, j, x, k, y, l, n, c, d, e int32
	var f, z, A, o, p, g, q, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(u-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)+8))
	y = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if y == 10 {
		goto d
	}
	r = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[26]))
	if i != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = a - 1
	Fn4376(m, j, 8410204, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	m.StepsLeft = a
	return
h:
	v = *(*int32)(unsafe.Add(b, uint32(i)+16))
	w = *(*int32)(unsafe.Add(b, _consts[208]))
	if v == w {
		goto f
	}
	goto i
d:
	l = k + 16
	n = 8409360
	if l == n {
		goto j
	}
	c = l
	d = n
	e = 10
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto l
	}
	f = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[14]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[14]))))
	if o == p {
		c = c + f
		d = d + f
		e = e - f
		goto k
	}
	g = o - p
a:
	if g != 0 {
		goto m
	}
	q = 3
n:
	r = q
	goto e
j:
	g = 0
	goto a
l:
	g = 0
	goto a
m:
	q = 2
	goto n
}
func Fn5406(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5407(m *base.Module, l0 int32, l1 int32) {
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
	Fn5295(m, l, l1)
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn5408(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5416(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5422(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5424(m *base.Module, l0 int32, l1 int32) {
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
	Fn5295(m, l, l1)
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn5426(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, g, l, n, d, o, p, h, q int32
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == e {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 2 {
		goto c
	}
	h = e
d:
	m.StepsLeft = b - 1
	Fn5318(m, l0, l1, n, 0, d, 16, h)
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
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	Fn4376(m, g, 8410204, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, _consts[208]))
	if j == k {
		goto e
	}
	goto g
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+320))
	h = p
	goto d
}
func Fn5434(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n, o, p, q, r int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn4411(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	m.StepsLeft = a - 1
	o = Fn703(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5435(m, c, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5435(m, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto b
	}
	goto c
	goto c
}
func Fn5436(m *base.Module, l0 int32) int32 {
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
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
b:
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8410204, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[208]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+324))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn5445(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
b:
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8410204, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[208]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn5447(m *base.Module, l0 int32, l1 int32) {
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
	Fn5318(m, l0, l1, k, 0, c, 1, f)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	i = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5448(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn5337(m, c, f, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5337(m, l1, l0, 0, b)
	d = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn4457(m, l2, b)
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
func Fn5471(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5490(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn5295(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5494(m *base.Module, l0 int32, l1 int32) {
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
	Fn5329(m, l1, f)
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn5496(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[26]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4376(m, f, 8410204, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5505(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5515(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5518(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto c
	}
	g = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8410204, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[208]))
	if k == l {
		goto e
	}
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = o & 7927
	goto d
}
func Fn5523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	f = 11299412
	g = *(*int32)(unsafe.Add(b, _consts[209]))
	*(*int32)(unsafe.Add(b, _consts[209])) = l3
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
	*(*int32)(unsafe.Add(b, _consts[209])) = g
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	l = Fn4329(m, l0, 1, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn3112(m, l, l4, o, c, 1, l5, c, c)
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
func Fn5530(m *base.Module, l0 int32, l1 int32) {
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
	Fn5295(m, o, l1)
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
	Fn659(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[26]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = a - 1
	Fn4376(m, f, 8410204, f)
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
	l = *(*int32)(unsafe.Add(b, _consts[208]))
	if k == l {
		goto f
	}
	goto h
d:
	h = g + 20
	goto e
}
func Fn5535(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, g, h, r, s, i, t, c, j, k, u, v, d, w int32
	var x, y, z, e, f, A, l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if g == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&16 != 0 {
		goto e
	}
	if k&512 != 0 {
		e = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+32))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	e = y + (z-32)&-16
a:
	f = e
f:
	if f != 0 {
		goto g
	}
	n = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
j:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	m.StepsLeft = b - 1
	Fn4376(m, i, 8410204, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	m.StepsLeft = b
	return
k:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, _consts[208]))
	if r == s {
		goto i
	}
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(j)+36))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = u + v<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 12 {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	f = x
	goto f
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 0 {
		goto m
	}
	l = 2
n:
	n = l
	goto h
m:
	l = 3
	goto n
}
func Fn5538(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5574(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[26]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4376(m, f, 8410204, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5577(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[208]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5578(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn6410(m, h+o, i+o, n)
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
	Fn659(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[26]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4376(m, k, 8410204, k)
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
	v = *(*int32)(unsafe.Add(a, _consts[208]))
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
func Fn5581(m *base.Module, l0 int32, l1 int32) {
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
	Fn5430(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[26]))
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
	n = *(*int32)(unsafe.Add(b, _consts[208]))
	m.StepsLeft = a - 1
	o = Fn519(m, n, -1, 8460306, c)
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
	Fn4376(m, e, 8410204, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5586(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5596(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, e, k, d, l, f, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-32)))
	if c != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8504267, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+120))
	l = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j != 3 {
		goto e
	}
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	goto g
}
func Fn5599(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[26]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4376(m, f, 8410204, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[208]))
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
func Fn5603(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5608(m *base.Module, l0 int32, l1 int32) {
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
	Fn5318(m, l0, l1, k, f, f, 64, l)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto d
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	i = *(*int32)(unsafe.Add(b, _consts[208]))
	if h == i {
		goto c
	}
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn5640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, c, k, l, n, o, d, p, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		m.StepsLeft = b - 1
		Fn659(m)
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
func Fn5660(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, g, a, e, h, i, f, j, k, l, n int32
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	m.StepsLeft = c - 1
	h = Fn698(m, e, 8465834, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(a)+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(a)+12))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn5638(m, l0+16, j-56, k, f, base.B2i32(l == 1))
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn5664(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(b, _consts[174]))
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
	Fn5633(m, l1, l0)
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
	ac = Fn5634(m, l0, l1)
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
func Fn5669(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5619(m, n)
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
	C = *(*int32)(unsafe.Add(b, _consts[174]))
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
	Fn659(m)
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
	Fn5633(m, c, n)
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
func Fn5676(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn4345(m, l0, l1)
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
	c = Fn5619(m, l0-56)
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
	h = Fn4438(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn5679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, l, d, n, o, e, p, f, q, g, r, s, t int32
	var u, v, h int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i != 8 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)+96))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+20))
	o = *(*int32)(unsafe.Add(b, uint32(n)+96))
	if l != o {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5619(m, c-56)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5619(m, d-56)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4611(m, e, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g != 0 {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if e != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f != t {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a - 1
	u = Fn4340(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		h = u
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn4342(m, l0, l1, 2, 0)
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
	Fn5673(m, l0, c)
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
	Fn4324(m, l0, l1, l2)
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
func Fn5681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn4342(m, l0, l1, 2, 0)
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
	k = Fn5623(m, l0, c, l2)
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
	n = Fn4342(m, l0, l1, l2, l3)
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
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn4342(m, l0, l1, 2, 0)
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
	Fn5629(m, l0, c, l2)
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
	l = Fn4314(m, l0, l1, l2, l3)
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
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn4342(m, l0, l1, 2, 0)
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
	k = Fn5674(m, l0, c, l2, l4)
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
	n = Fn4305(m, l0, l1, l2, l3, l4)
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
func Fn5685(m *base.Module, l0 int32) {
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
	Fn4470(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn4266(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4552(m, l0-56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[174]))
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
	p = *(*int32)(unsafe.Add(a, _consts[173]))
	if p-1 == c {
		goto i
	}
j:
	goto f
g:
	m.StepsLeft = b - 1
	Fn4436(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[174]))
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
	*(*int32)(unsafe.Add(a, _consts[173])) = e
	goto j
d:
	goto l
b:
	m.StepsLeft = b
	return
}
func Fn5687(m *base.Module, l0 int32) int32 {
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
	c = Fn5619(m, n)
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
	A = *(*int32)(unsafe.Add(b, _consts[174]))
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
	Fn5633(m, c, n)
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
func Fn5696(m *base.Module, l0 int32) {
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
	Fn97(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4552(m, j+k*40+8)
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
	Fn4832(m, d)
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
func Fn5702(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, e, 8509431, e)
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
func Fn5711(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn698(m, g, 8462224, c)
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
	Fn668(m, 1, 8565191, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5718(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5719(m, d)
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
	Fn659(m)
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
	Fn4376(m, e, 8509431, e)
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
func Fn5743(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn112(m, j, k, c, 8459095, 11, l1, c, c, c)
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
	Fn659(m)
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
	Fn4376(m, e, 8509431, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5750(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, e, 8509431, e)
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
func Fn5763(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, d, 8509431, d)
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
func Fn5764(m *base.Module, l0 int32, l1 int32) {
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
	Fn5737(m, e, 1)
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
	o = Fn5731(m, e, 1)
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
	Fn659(m)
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
	Fn4376(m, d, 8509431, d)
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
func Fn5772(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, e, 8509431, e)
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
func Fn5787(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, d, 8509431, d)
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
func Fn5799(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn5796(m, f)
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
	Fn659(m)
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
	Fn4376(m, d, 8509431, d)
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
	Fn5797(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5800(m *base.Module, l0 int32, l1 int32) {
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
	Fn5737(m, f, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn5797(m, f)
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
	Fn659(m)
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
	Fn4376(m, e, 8509431, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4861(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn96(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = n + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10434176
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8495126, e)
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
	Fn4376(m, f, 8500873, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5833(m *base.Module, l0 int32) {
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
	Fn4832(m, c)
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
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	i = Fn3066(m, f, l0 - -64)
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
func Fn5847(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5848(m, f-4168)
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
	j = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
func Fn5853(m *base.Module, l0 int32) int32 {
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
	c = Fn4878(m, (A-int32(uint32(B^-1)>>30)&1)<<4+4216)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(116))
	D = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	E = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	k = c + 4168
	m.StepsLeft = b - 1
	Fn4262(m, k, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212]))) = l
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
	H = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn5878(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn698(m, g, 8580623, c)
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
	Fn5852(m, j, d-4168, 0, k, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5883(m *base.Module, l0 int32, l1 int32) {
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
	Fn5833(m, c-4168)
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
	Fn659(m)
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
	n = Fn3047(m, f, g, g)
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
func Fn5885(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn698(m, g, 8465849, c)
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
func Fn5888(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
}
func Fn5892(m *base.Module, l0 int32, l1 int32) {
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
	if k != 9231152 {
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
	Fn659(m)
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
	Fn4376(m, g, 8500899, g)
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
func Fn5900(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn3036(m, f)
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
	Fn659(m)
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
func Fn5906(m *base.Module, l0 int32) int32 {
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
func Fn5911(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn698(m, g, 8465849, c)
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
	Fn668(m, 1, 8566284, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5934(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, c, n, g, o, p, h int32
	_, _ = k, o
	m.StepsLeft = a - 1
	Fn4267(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0-4148)))
	switch j - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = l0 - 4128
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+64)))
	if n&1 != 0 {
		goto e
	}
	g = 3
f:
	m.StepsLeft = a - 1
	o = Fn3028(m, c, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0-4072))) = h
	*(*int32)(unsafe.Add(b, uint32(f))) = h
	goto b
c:
	d = l0 - 4128
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn3028(m, e, 3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	m.StepsLeft = a
	return
e:
	g = 19
	goto f
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5939(m, g-4168)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10440704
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
	Fn4376(m, e, 8495126, e)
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
func Fn5943(m *base.Module, l0 int32) {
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
	Fn5833(m, d)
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
	Fn4832(m, c)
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
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn5949(m *base.Module, l0 int32) {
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
	Fn5833(m, c)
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
	k = Fn3047(m, f, g, g)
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
	Fn4552(m, l0+72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	goto j
}
func Fn5950(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, l, e, n, f, g, h, i, o, p, j, q, k, r, s int32
	_ = r
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(c-3) <= 4294967293 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto c
	}
	f = 9
	g = l0 + 48
	h = 1
	i = 18
d:
	m.StepsLeft = a - 1
	Fn661(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = -64
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c != 1 {
		goto e
	}
	k = 0
f:
	m.StepsLeft = a - 1
	r = Fn5951(m, p+j, q, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn660(m, d, 2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		f = d
		g = e
		h = 0
		i = e
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	k = l0 - j
	goto f
}
func Fn5958(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, h, g, 0, j, i)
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
	q = Fn6157(m, p)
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
	Fn660(m, d, d)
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
func Fn5970(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	y = *(*int32)(unsafe.Add(b, _consts[213]))
	m.StepsLeft = a - 1
	z = Fn498(m, y, 8434896, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	m.StepsLeft = a
	return
}
func Fn5971(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, p, d, i, c, j, v, q, e, k, w, x, f, l, y int32
	var z, g, r, h, n, o, A, s, B int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p + -64
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if uint32(c) < uint32(i) {
		goto e
	}
	j = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = v & 4
	if q != 0 {
		goto g
	}
	f = c
	l = c*24 + 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	if z != 0 {
		g = f
		goto c
	}
	f = f + 1
	l = l + 24
	goto h
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
b:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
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
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != 0 {
		goto l
	}
	h = r + g*24
	goto b
g:
	e = c
	k = c<<4 | 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == j {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+k))))
	if x != 0 {
		g = e
		goto c
	}
	e = e + 1
	k = k + 16
	goto m
l:
	h = r + g<<4
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
j:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	goto k
}
func Fn5985(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn698(m, g, 8536661, c)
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
	n = Fn5964(m, f+-64, l)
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
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(b, _consts[215]))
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
	Fn4321(m, l0, l1, l2)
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
	Fn4376(m, c, 8503619, c)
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
	j = Fn5952(m, l0+-64, i, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn6019(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn698(m, h, 8465849, c)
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
func Fn6030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4832(m, i)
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
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn6064(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[26]))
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
	l = Fn4589(m, d)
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
func Fn6066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, c, l, n, o, p, q, e int32
	_ = o
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if g == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn6064(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[26]))
	if k != 0 {
		e = 0
		goto d
	}
	c = i
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(l) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = q + c<<4
d:
	m.StepsLeft = a
	return e
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4376(m, d, 8394566, d)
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
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = h
	goto e
f:
	n = *(*int32)(unsafe.Add(b, _consts[216]))
	m.StepsLeft = a - 1
	o = Fn498(m, n, 8491612, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[217]))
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
	Fn3113(m, f, l0, g, l2)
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
	Fn6068(m, l0-16, l1, l2)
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
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[217]))
	if d == e {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+248))
	f = *(*int32)(unsafe.Add(b, uint32(j)+4))
	k = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if e == k {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn3112(m, f, l0, d, c, 1, l1, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4589(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	q = Fn6063(m, l0-16, l1, base.B2i32(l2 != 0))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		h = q
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6090(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn6091(m, e, 1)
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
	Fn660(m, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, c, c, c, c)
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
	Fn6092(m, q, f, l0+16)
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
func Fn6099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, d, q, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	i = Fn112(m, g, h, l1+8, 8483075, 7, c, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[26]))
	if k == 0 {
		goto b
	}
	e = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l == 4 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn4564(m, c, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
e:
	*(*int32)(unsafe.Add(b, uint32(l4))) = d
	m.StepsLeft = a - 1
	Fn4552(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	goto c
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	d = n
	goto e
}
func Fn6100(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, f, g, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = r
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = 16
	e = l0 + d
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = f - d
	m.StepsLeft = a - 1
	k = Fn6091(m, g, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	o = Fn6094(m, n, c, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(f-12)))
	m.StepsLeft = a - 1
	Fn6101(m, l1, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6102(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn659(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[213]))
	m.StepsLeft = a - 1
	r = Fn498(m, q, 8445795, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6103(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn6091(m, d, 0)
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
	Fn659(m)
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
	l = *(*int32)(unsafe.Add(b, _consts[213]))
	m.StepsLeft = a - 1
	n = Fn498(m, l, 8445767, 0)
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
	Fn6101(m, l1, f, p)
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
func Fn6107(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn698(m, e, 8388948, a)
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
	j = Fn6108(m, h, i, 0)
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
func Fn6108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, f, k, l, n, g, h, o, p, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[26]))
	if j != 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(f-8)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	l = Fn6099(m, l2, f-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = 0
	d = base.B2i32(h < g) - base.B2i32(g < h)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	o = Fn4606(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn6110(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn698(m, e, 8388948, a)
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
	j = Fn6111(m, h, i, 0)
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
func Fn6111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, f, k, l, n, g, h, o, p, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[26]))
	if j != 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(f-8)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	l = Fn6099(m, l2, f-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = 0
	d = base.B2i32(h < g) - base.B2i32(g < h)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	o = Fn4606(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn6130(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	Fn4266(m, l0)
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
	Fn4832(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6156(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, h, j, 0, g, i)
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
	q = Fn6157(m, p)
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
	Fn660(m, d, d)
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
func Fn6158(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, h, j, 0, g, i)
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
	Fn660(m, d, d)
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
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, d, e, o, f, g, h, i int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == c) == c {
		goto c
	}
	d = l2 + l3
	if l1 != 0 {
		e = d
		goto a
	}
	g = d
	h = 0
d:
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	i = 0
e:
	m.StepsLeft = a
	return i
a:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o != 0 {
		goto f
	}
	f = 0
g:
	g = e
	h = f
	goto d
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[218]))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn2916(m, l1+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if l != 0 {
		i = -1
		goto e
	}
b:
	e = l2 + l3
	goto a
h:
	m.StepsLeft = a
	return 0
f:
	f = l1 + 16
	goto g
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	d = 1073741824
c:
	m.StepsLeft = a - 1
	j = Fn4895(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[219])) = d
	*(*int32)(unsafe.Add(b, _consts[220])) = d
	e = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn327(m, l1, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, _consts[198]))
	n = *(*int32)(unsafe.Add(b, uint32(l+140)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4370(m, 1, 8570438, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = -1
	goto e
}
func Fn6230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var y, f, z, g, A, n, h, B, i, c, o, p, q, r, j, s int32
	var t, u, k, v, w, C, d, e, l, D, E, x, F int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y == 0 {
		goto c
	}
	f = l0 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z == 0 {
		d = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A == 0 {
		d = g
		goto b
	}
	n = 3
	h = l0 + n
	if h&n == 0 {
		c = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if B == 0 {
		d = h
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
a:
	o = c - 5
	p = c - 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 4
	r = o + q
	j = p + q
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = j
		goto d
	}
	u = r
	k = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 1
	w = u + v
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C != 0 {
		u = w
		k = k + v
		goto e
	}
	d = w
b:
	e = d - l0
f:
	l = *(*int32)(unsafe.Add(a, _consts[221]))
	D = *(*int32)(unsafe.Add(a, _consts[222]))
	if uint32(8388608-(l+D)) <= uint32(e) {
		goto g
	}
	if e != 0 {
		goto h
	}
i:
	x = e + l
	F = 10
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[223]))) = uint8(F)
	*(*int32)(unsafe.Add(a, _consts[221])) = x + 1
	m.StepsLeft = b
	return
c:
	e = 0
	goto f
g:
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(E)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, l+19691696, l0, e)
	goto i
}
func Fn6231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[222]))
	d = *(*int32)(unsafe.Add(b, _consts[221]))
	if uint32(l1) <= uint32(8388608-(c+d)) {
		if l1 != 0 {
			base.MemoryCopy(m, c+11303080, l0, l1)
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[222])) = l1 + c
		m.StepsLeft = a
		return l1
	}
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[224])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4361(m)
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
func Fn6232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, d, c int32
	b = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, _consts[225])) = b
	e = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	if e != 0 {
		d = 3
	} else {
		d = l0
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = d
	c = *(*int32)(unsafe.Add(a, _consts[221]))
	if c != 0 {
		base.MemoryCopy(m, b+11303080, int32(19691696), c)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + b + 8
	return
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, g, d, h, i int32
	b = l2
	if uint32(b) < 2147483639 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6238(m)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(b) <= 10 {
		goto c
	}
	e = b & 2147483640
	m.StepsLeft = a - 1
	f = Fn6245(m, e+8)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = e - 2147483640
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(c, uint32(l0))) = f
	d = f
d:
	if b != 0 {
		goto e
	}
f:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(d+b))) = uint8(h)
	m.StepsLeft = a
	return
c:
	*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(b)
	d = l0
	goto d
a:
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, d, l1, b)
	goto f
}
func Fn6254(m *base.Module, l0 int32) int32 {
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
		h = Fn6263(m, 0, 1000, b+8)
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
func Fn6255(m *base.Module, l0 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[227]))
	m.StepsLeft = b - 1
	d = Fn6263(m, k, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[33])) = d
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
func Fn6260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn6265(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[33])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn6267(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[33])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn6277(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, ak, r, h, al, i, am, j, an, D, k, ao, s, e, E int32
	var F, G, H, t, I, J, K, u, L, N, ap, g, O, aq, P, Q int32
	var R, v, S, T, U, w, V, x, W, y, X, Y, d, f, l, Z int32
	var aa, ab, z, ac, ad, A, n, ae, B, o, p, C, af, ag, ah, ai int32
	var aj int32
	c = *(*int32)(unsafe.Add(b, _consts[228]))
	if l0 == 0 {
		goto f
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if al == 0 {
		goto g
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if am == 0 {
		g = i
		goto c
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if an == 0 {
		g = j
		goto c
	}
	D = 3
	k = c + D
	if k&D == 0 {
		e = k
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ao == 0 {
		g = k
		goto c
	}
	s = c + 4
	if s&3 != 0 {
		g = s
		goto c
	}
	e = s
b:
	E = e - 5
	F = e - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 4
	H = E + G
	t = F + G
	I = *(*int32)(unsafe.Add(b, uint32(t)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = t
		goto h
	}
	K = H
	u = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 1
	N = K + L
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ap != 0 {
		K = N
		u = u + L
		goto i
	}
	g = N
c:
	O = g - c
j:
	if 4096 < uint32(O+1) {
		goto k
	}
	if (c^l0)&3 != 0 {
		goto l
	}
	if c&3 == 0 {
		d = c
		f = l0
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(P)
	if P == 0 {
		goto a
	}
	Q = 1
	R = l0 + Q
	v = c + Q
	if v&3 == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	if S == 0 {
		goto a
	}
	T = 2
	U = l0 + T
	w = c + T
	if w&3 == 0 {
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(V)
	if V == 0 {
		goto a
	}
	x = 3
	W = l0 + x
	y = c + x
	if y&x == 0 {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(X)
	if X == 0 {
		goto a
	}
	Y = 4
	d = c + Y
	f = l0 + Y
d:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	Z = -2139062144
	if (16843008-l|l)&Z != Z {
		B = d
		o = l
		p = f
		goto e
	}
	aa = d
	ab = l
	z = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(z))) = ab
	ac = 4
	ad = z + ac
	A = aa + ac
	n = *(*int32)(unsafe.Add(b, uint32(A)))
	ae = -2139062144
	if (16843008-n|n)&ae == ae {
		aa = A
		ab = n
		z = ad
		goto p
	}
	B = A
	o = n
	p = ad
e:
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(o)
	if o&255 == 0 {
		goto a
	}
	C = B + 1
	af = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 1
	ah = af + ag
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	*(*uint8)(unsafe.Add(b, uint32(ah))) = uint8(ai)
	if ai != 0 {
		C = C + ag
		af = ah
		goto q
	}
a:
	aj = l0
r:
	m.StepsLeft = a
	return aj
f:
	q = 0
	m.StepsLeft = a - 1
	ak = Fn6423(m, c)
	b = m.M
	a = m.StepsLeft
	r = ak + 1
	m.StepsLeft = a - 1
	h = Fn6434(m, r)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(h == q)|base.B2i32(r == q) == q {
		goto s
	}
t:
	if h != 0 {
		aj = h
		goto r
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = 48
	m.StepsLeft = a
	return 0
s:
	base.MemoryCopy(m, h, c, r)
	goto t
g:
	O = 0
	goto j
k:
	*(*int32)(unsafe.Add(b, _consts[33])) = 68
	m.StepsLeft = a
	return 0
l:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = c
	o = aq
	p = l0
	goto e
m:
	d = v
	f = R
	goto d
n:
	d = w
	f = U
	goto d
o:
	d = y
	f = W
	goto d
}
func Fn6279(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn6274(m, l0, c+12, 28080340, 28080344, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[33])) = 44
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[127]))
		m.StepsLeft = a - 1
		i = Fn6270(m, d, h, l1)
		b = m.M
		a = m.StepsLeft
		f = i
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn6285(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, i, n, o, c, E, f, F, g, G, p, h, H, j, d, q int32
	var r, s, t, k, u, v, w, l, x, y, I, e, z, J, A, B int32
	var C int32
	D = m.G0
	i = D - 16
	m.G0 = i
	m.StepsLeft = a - 1
	n = Fn6274(m, l0, i+12, 28080340, 28080344, 1)
	b = m.M
	a = m.StepsLeft
	o = -1
	if n == o {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[127]))
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E == 0 {
		goto d
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if F == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if G == 0 {
		e = g
		goto b
	}
	p = 3
	h = c + p
	if h&p == 0 {
		d = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if H == 0 {
		e = h
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	q = d - 5
	r = d - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto e
	}
	w = t
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I != 0 {
		w = y
		l = l + x
		goto f
	}
	e = y
b:
	z = e - c
g:
	m.StepsLeft = a - 1
	J = m.Wasi_snapshot_preview1.Path_unlink_file(m, n, c, z)
	b = m.M
	a = m.StepsLeft
	A = J & 65535
	if A != 0 {
		goto h
	}
	B = 0
i:
	C = B
j:
	m.G0 = i + 16
	m.StepsLeft = a
	return C
c:
	*(*int32)(unsafe.Add(b, _consts[33])) = 44
	C = o
	goto j
d:
	z = 0
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[33])) = A
	B = -1
	goto i
}
func Fn6286(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, i, n, o, c, E, f, F, g, G, p, h, H, j, d, q int32
	var r, s, t, k, u, v, w, l, x, y, I, e, z, J, A, B int32
	var C int32
	D = m.G0
	i = D - 16
	m.G0 = i
	m.StepsLeft = a - 1
	n = Fn6274(m, l0, i+12, 28080340, 28080344, 1)
	b = m.M
	a = m.StepsLeft
	o = -1
	if n == o {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[127]))
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E == 0 {
		goto d
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if F == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if G == 0 {
		e = g
		goto b
	}
	p = 3
	h = c + p
	if h&p == 0 {
		d = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if H == 0 {
		e = h
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	q = d - 5
	r = d - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto e
	}
	w = t
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I != 0 {
		w = y
		l = l + x
		goto f
	}
	e = y
b:
	z = e - c
g:
	m.StepsLeft = a - 1
	J = m.Wasi_snapshot_preview1.Path_create_directory(m, n, c, z)
	b = m.M
	a = m.StepsLeft
	A = J & 65535
	if A != 0 {
		goto h
	}
	B = 0
i:
	C = B
j:
	m.G0 = i + 16
	m.StepsLeft = a
	return C
c:
	*(*int32)(unsafe.Add(b, _consts[33])) = 44
	C = o
	goto j
d:
	z = 0
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[33])) = A
	B = -1
	goto i
}
func Fn6287(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, i, o, d, c, g, j, p, k, e, q, h, l int32
	_ = q
	n = m.G0
	f = n - 16
	m.G0 = f
	m.StepsLeft = a - 1
	i = Fn6274(m, l0, f+12, 28080340, 28080344, 1)
	b = m.M
	a = m.StepsLeft
	if i == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	d = Fn6270(m, i, o, 67117060)
	b = m.M
	a = m.StepsLeft
	if d == -1 {
		h = 0
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6434(m, 40)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto d
	}
	k = 0
e:
	e = k
b:
	if e != 0 {
		h = e
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6262(m, d)
	b = m.M
	a = m.StepsLeft
	h = 0
a:
	l = h
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return l
c:
	*(*int32)(unsafe.Add(b, _consts[33])) = 44
	l = 0
	goto f
d:
	m.StepsLeft = a - 1
	g = Fn6434(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn6266(m, d, g, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	k = c
	goto e
g:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	goto b
h:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn6435(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[33])) = j
	e = 0
	goto b
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[33])) = 58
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
			*(*int32)(unsafe.Add(c, _consts[33])) = e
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
func Fn6292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[33])) = 58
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
			*(*int32)(unsafe.Add(c, _consts[33])) = e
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
func Fn6308(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 61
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 10458582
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
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[229]))))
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
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[33])) = 28
		d = e
	} else {
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
		m.StepsLeft = a - 1
		f = Fn6267(m, l0, l1, l2, b+12)
		c = m.M
		a = m.StepsLeft
		if f != 0 {
			*(*int32)(unsafe.Add(c, _consts[33])) = f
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
func Fn6371(m *base.Module, l0 int32) int32 {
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
func Fn6374(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, d, k, l int32
	m.StepsLeft = a - 1
	e = Fn6375(m, l0)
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
	k = *(*int32)(unsafe.Add(b, _consts[230]))
	if l0 == k {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn6435(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6435(m, l0)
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
	*(*int32)(unsafe.Add(b, _consts[230])) = c
	goto i
}
func Fn6379(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, f, i, g, j int32
	var k, d int64
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l1
	if 3 <= uint32(l2) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, i, c+8, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if g < 0 {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	d = k
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	d = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[33])) = 58
	d = -1
	goto a
d:
	m.StepsLeft = b
	return 0
e:
	d = base.I64_extend_i32_s(g)
	goto a
}
func Fn6391(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, d, e, g, h int32
	f = m.G0
	a = f - 128
	m.G0 = a
	if l1 != 0 {
		d = l0
	} else {
		d = a + 126
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = l1 - base.B2i32(l1 != e)
	base.MemoryFill(m, a, e, int32(112))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3904
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	m.StepsLeft = c - 1
	g = Fn6241(m, a, l2, l3)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = a + 128
	m.StepsLeft = c
	return g
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6412(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	g := m.M
	var h, k, i, c, a, d, l, n, o, p, q, f, b, r, j, s int32
	h = 0
	k = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if k == h {
		f = l1
		b = h
		goto a
	}
	i = l0 + 1
	c = l1
	a = k
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d = int32(*(*uint8)(unsafe.Add(g, uint32(c))))
	if d == 0 {
		goto d
	}
	if a == d {
		goto b
	}
	if uint32(a-65) < 26 {
		goto e
	}
	l = a
f:
	if uint32(d-65) < 26 {
		goto g
	}
	n = d
h:
	if l == n {
		goto b
	}
	f = c
	b = a
a:
	if uint32(b-65) < 26 {
		goto i
	}
	r = b
j:
	j = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(j-65) < 26 {
		goto k
	}
	s = j
l:
	m.StepsLeft = e
	return r - s
m:
	f = p
	b = h
	goto a
d:
	f = c
	b = a
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if q != 0 {
		i = i + o
		c = p
		a = q
		goto c
	}
	goto m
e:
	l = a | 32
	goto f
g:
	n = d | 32
	goto h
i:
	r = b | 32
	goto j
k:
	s = j | 32
	goto l
}
func Fn6416(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, E, F, c, G, f, H, g, I, s, h, J, i int32
	var d, t, u, v, w, j, x, y, z, k, A, B, K, e, l, n int32
	var L, C, D int32
	o = *(*int32)(unsafe.Add(b, _consts[231]))
	if o == 0 {
		goto c
	}
	q = o
d:
	if uint32(l0) <= 76 {
		goto e
	}
	r = 0
f:
	E = int32(*(*uint16)(unsafe.Add(b, uint32(r<<1)+uint32(_consts[232]))))
	F = *(*int32)(unsafe.Add(b, uint32(q)+20))
	m.StepsLeft = a - 1
	c = Fn6330(m, E+10456860, F)
	b = m.M
	a = m.StepsLeft
	if c&3 == 0 {
		d = c
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if G == 0 {
		goto g
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if H == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if I == 0 {
		e = g
		goto b
	}
	s = 3
	h = c + s
	if h&s == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		e = h
		goto b
	}
	i = c + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	t = d - 5
	u = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	j = u + v
	x = *(*int32)(unsafe.Add(b, uint32(j)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = j
		goto h
	}
	z = w
	k = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K != 0 {
		z = B
		k = k + A
		goto i
	}
	e = B
b:
	l = e - c
j:
	if uint32(l2) <= uint32(l) {
		goto k
	}
	C = l + 1
	if C != 0 {
		goto l
	}
m:
	D = 0
n:
	m.StepsLeft = a
	return D
c:
	p = 28080380
	*(*int32)(unsafe.Add(b, _consts[231])) = p
	q = p
	goto d
e:
	r = l0
	goto f
g:
	l = 0
	goto j
k:
	if l2 == 0 {
		D = 68
		goto n
	}
	n = l2 - 1
	if n != 0 {
		goto o
	}
p:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+n))) = uint8(L)
	m.StepsLeft = a
	return 68
o:
	base.MemoryCopy(m, l1, c, n)
	goto p
l:
	base.MemoryCopy(m, l1, c, C)
	goto m
}
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, b, e, f, j, k, g, l, n, o, p, q, r, s int32
	if l2 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if h == 0 {
		goto b
	}
	i = 1
	d = l0 + i
	b = l1
	e = l2 - i
	f = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if base.B2i32(e == j)|(base.B2i32(f != k)|base.B2i32(k == j)) != 0 {
		o = b
		p = f
		goto d
	}
	g = 1
	l = b + g
	n = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if n != 0 {
		d = d + g
		b = l
		e = e - g
		f = n
		goto c
	}
	o = l
	p = 0
d:
	q = o
	r = p
e:
	s = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	m.StepsLeft = a
	return r - s
a:
	m.StepsLeft = a
	return 0
b:
	q = l1
	r = 0
	goto e
}
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn6415(m, c, base.I32_extend8_s(t))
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
func Fn6436(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn6434(m, b)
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
func Fn6442(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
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
func Fn6446(m *base.Module, l0 int32, l1 int32) {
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
func Fn6452(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = f*c + h&b
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l1*l4 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = g&b | i<<(uint(a)%64)
	return
}
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn678(m, c, g)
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
	Fn661(m, j, k, 0, l, i)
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
	Fn1355(m, n, l2, l1)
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
	Fn660(m, f, f)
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
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	Fn2536(m, e)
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
func Fn6502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, d, l int32
	var n, o int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4856(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(h)
	n = *(*int64)(unsafe.Add(a, _consts[233]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[234]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = o
	m.StepsLeft = b - 1
	Fn317(m, c, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4832(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn6503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, k, e, l, f, n int32
	_ = j
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	m.StepsLeft = a - 1
	c = Fn4352(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn519(m, i, 0, 8532388, d)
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
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn6505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = l2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[11]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+124))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = j + k<<4
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		o = *(*int64)(unsafe.Add(a, uint32(f)+4))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
		g = l
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	return
}
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		m.StepsLeft = b - 1
		Fn659(m)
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
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn6519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = l5
	goto d
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, k, l, e, n, o, p, q, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if o&32 != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, e, 8410204, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[208]))
	if k == l {
		goto e
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p-9))))
	if q&32 != 0 {
		goto i
	}
	f = l2
j:
	g = f
	goto d
i:
	f = l3
	goto j
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn659(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4376(m, e, 8410204, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn6523(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn698(m, e, 8462224, a)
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
	Fn5649(m, l1, i-56, l2, 5, a+8)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6528(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn698(m, g, 8465849, c)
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
	Fn4376(m, e, 8509431, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn5849(m, e-4168)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[213]))
	c = d + 8
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[235])) = k
	*(*int32)(unsafe.Add(a, _consts[236])) = 1
	o = *(*int32)(unsafe.Add(a, uint32(e-4152)))
	m.StepsLeft = b - 1
	Fn2620(m, o, l2, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[236])) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[235])) = r
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	goto e
}
func Fn6534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4862(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn96(m, c)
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
	Fn4376(m, e, 8495126, e)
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
func Fn6535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn6274(m, l0, g+12, 28080340, 28080344, 1)
	a = m.M
	d = m.StepsLeft
	j = -1
	if i == j {
		*(*int32)(unsafe.Add(a, _consts[33])) = 44
		o = j
	} else {
		w = *(*int32)(unsafe.Add(a, _consts[127]))
		x = m.G0
		b = x + -64
		m.G0 = b
		k = -1
		m.StepsLeft = d - 1
		l = Fn6268(m, i, (l2^k)&1, w, b)
		a = m.M
		d = m.StepsLeft
		if l != 0 {
			*(*int32)(unsafe.Add(a, _consts[33])) = l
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
				z = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[237])))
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
func Fn6536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	l = Fn6398(m, a, l2, 1, l3)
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
