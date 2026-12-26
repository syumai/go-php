package p40

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p39"
	"unsafe"
)

func Fn40(m *base.Module, l0 int32) int32 {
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
	i = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	q = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(i&127)<<(uint(e)%64) | q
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
func Fn42(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, d, i, j, k, l, n, e int32
	var f, o, p int64
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if -1 < h {
	} else {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
		f = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
		if -1 < i {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)))
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			m.StepsLeft = c - 1
			Fn6919(m, j, k&2147483647)
			a = m.M
			c = m.StepsLeft
		}
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
		o = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn45(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, g, p, h, i, j, k, q, r, l, s, t, d, u, n int32
	var v, c, w, x, y int32
	var e int64
	_ = u
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if f < 0 {
		g = o
	} else {
		g = f
	}
	if g == 0 {
	} else {
		m.StepsLeft = b - 1
		Fn52(m, l0, base.I64_extend_i32_u(l1)<<3|base.I64_extend_i32_u(int32(2)))
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		h = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
		if h < 0 {
			i = p
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		Fn60(m, l0, 10)
		a = m.M
		b = m.StepsLeft
		e = base.I64_extend_i32_u(i)
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = base.I32_wrap_i64(e)
			if uint64(e) < 128 {
				break
			}
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
			q = *(*int32)(unsafe.Add(a, uint32(l0)))
			r = j | 128
			*(*uint8)(unsafe.Add(a, uint32(k+q))) = uint8(r)
			e = int64(uint64(e) >> 7)
			continue
			break
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(j)
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		d = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
		u = base.B2i32(d < 0)
		if d < 0 {
			n = t
		} else {
			n = l2
		}
		v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		if d < 0 {
			c = v
		} else {
			c = d
		}
		m.StepsLeft = b - 1
		Fn60(m, l0, c)
		a = m.M
		b = m.StepsLeft
		if c == 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)))
			x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			base.MemoryCopy(m, w+x, n, c)
		}
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + c
	}
	m.StepsLeft = b
	return
}
func Fn52(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, n, f, g, h, i, o, j, k, p, q, l, r int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		i = 128
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		m.StepsLeft = b - 1
		o = Fn7235(m, i)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0))) = o
	} else {
		e = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if n+10 <= f {
				break
			}
			g = f << 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
			m.StepsLeft = b - 1
			h = Fn7241(m, e, g)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = h
			e = h
			continue
			break
		}
	}
	c = l1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		j = base.I32_wrap_i64(c)
		if uint64(c) < 128 {
			break
		}
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		q = j | 128
		*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(q)
		c = int64(uint64(c) >> 7)
		continue
		break
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l+r))) = uint8(j)
	m.StepsLeft = b
	return
}
func Fn60(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, f, g, h, i, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		i = 128
		if i < l1 {
			c = l1
		} else {
			c = i
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
		m.StepsLeft = a - 1
		k = Fn7236(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
	} else {
		e = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			if j+l1 <= f {
				break
			}
			g = f << 1
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
			m.StepsLeft = a - 1
			h = Fn7241(m, e, g)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0))) = h
			e = h
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i int32
	if l1 == 0 {
		goto a
	}
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e <= c {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, f+g*c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = c + 1
	goto c
a:
	if l2 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn134(m *base.Module, l0 int32) {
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
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c+8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn144(m *base.Module, l0 int32) int32 {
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
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[0])))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))) = g
	e = d
b:
	*(*int64)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8390999, 0)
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
	c = Fn7236(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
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
func Fn153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var j, d, e, b, f, g, h, i int32
	j = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	e = j - d
	if e != 0 {
		i = e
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
	if f == g {
		goto c
	}
	if uint32(f) < uint32(g) {
		goto d
	}
	h = 1
e:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return i
f:
	i = 0
	goto a
c:
	if 24 < b+4 {
		b = b + -4
		goto b
	}
	goto f
d:
	h = -1
	goto e
}
func Fn163(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, c, b, g, h, j, i int32
	e = 536870927
	if uint32(l0) < uint32(e) {
		f = l0
	} else {
		f = e
	}
	c = 4
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(f) < uint32(c+16) {
			break
		}
		g = 1
		c = c << (uint(g) % 32)
		b = b + g
		continue
		break
	}
	m.StepsLeft = a - 1
	h = Fn144(m, b)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(d, uint32(h))) = b
	i = h + 4
	*(*int32)(unsafe.Add(d, _consts[1])) = i
	m.StepsLeft = a
	return i
}
func Fn165(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	h := m.M
	var i, b, c, d, e, j, n, k int32
	var f, g, l float64
	i = int32(*(*uint8)(unsafe.Add(h, uint32(l0))))
	if i == 0 {
		k = l0
		l = float64(0)
	} else {
		c = l0
		e = i
		g = float64(0)
		b = c
		d = e
		f = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32((d+-56)&255) < 248 {
				k = b
				l = f
				break
			}
			j = b + 1
			n = int32(*(*uint8)(unsafe.Add(h, uint32(j))))
			c = j
			e = n
			g = base.F64_add(base.F64_add(base.F64_mul(f, float64(8)), base.F64_convert_i32_u(d&255)), float64(-48))
			b = c
			d = e
			f = g
			continue
			break
		}
	}
	if l1 == 0 {
	} else {
		*(*int32)(unsafe.Add(h, uint32(l1))) = k
	}
	m.StepsLeft = a
	return l
}
func Fn175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, l, n, o, p, q, d, r, e, w, s, g, h, i, x int32
	var y, t, u, v, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto c
	}
	l = -1
	if c != 0 {
		k = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(o) < uint32(n) {
		k = l
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(uint32(n) < uint32(o))
a:
	m.StepsLeft = b
	return k
c:
	if c == 0 {
		m.StepsLeft = b
		return 1
	}
	p = 16
	q = f + p
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = c + p
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != r {
		goto d
	}
	j = 0
b:
	k = j
	goto a
d:
	w = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto e
	}
	s = e
f:
	g = q
	h = r
	i = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))))
	if u == v {
		g = g + t
		h = h + t
		i = i + -1
		goto g
	}
	j = u - v
	goto b
e:
	s = d
	goto f
h:
	j = base.B2i32(uint32(e) < uint32(d)) - w
	goto b
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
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
		d = 11253008
	} else {
		d = 11159428
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)))
	*(*int32)(unsafe.Add(c, _consts[3])) = e
	m.StepsLeft = a - 1
	Fn5258(m, e, 7, b+12)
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
func Fn181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, v, w, g, h, x, p, i, q, c, d, y, r, z int32
	var A, s, j, t, k, l, u, B, C, D, E, F, G, H, e int32
	_, _ = v, G
	f = -1
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		g = o
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = w
f:
	h = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+(x|g)<<2)))
	if p == -1 {
		goto c
	}
	i = h + p
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == l0 {
		k = i
		goto d
	}
	c = i
	d = q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != g {
		goto a
	}
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != z {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn7207(m, d+16, l0+16, r)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		k = c
		goto d
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == -1 {
		goto c
	}
	j = h + s
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != l0 {
		c = j
		d = t
		goto g
	}
	k = j
d:
	l = k
h:
	if l == 0 {
		e = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if l1 != 16 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(u)+36)))
	if B&1 == 0 {
		e = f
		goto b
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if C == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	D = Fn173(m, u, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if D != 0 {
		e = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	G = Fn5247(m, F, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
j:
	e = 0
b:
	m.StepsLeft = b
	return e
c:
	l = 0
	goto h
e:
	m.StepsLeft = b
	return 0
}
func Fn182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, k, h, d, w, e, L, N, O, P, Q, R, S, T int32
	var f, U, x, l, V, y, n, W, z, o, X, A, p, Y, B, q int32
	var Z, C, D, aa, r, E, ab, F, G, i, ac, s, ad, ae, t, u int32
	var af, H, I, J, K, ag, ah, j int32
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	c = 5381
	k = g
	h = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + k
	w = l1 + h
	if uint32(w) < 8 {
		goto l
	}
	e = 33
	L = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+L)*e+N)*e+O)*e+P)*e+Q)*e+R)*e+S)*e + T
	k = k + 8
	h = h + -8
	goto k
a:
	m.StepsLeft = b
	return j
m:
	if t == 0 {
		j = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+38)))
	if af == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if H != 0 {
		J = H
		goto d
	}
	j = g
	goto a
l:
	f = l0 - h
	switch w {
	default:
		r = c
	case 1:
		goto n
	case 2:
		B = c
		q = f
		goto e
	case 3:
		goto o
	case 4:
		z = c
		o = f
		goto f
	case 5:
		goto p
	case 6:
		x = c
		l = f
		goto g
	case 7:
		goto q
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = E + (ab|r)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != -1 {
		goto t
	}
	t = 0
u:
	goto m
h:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	r = C*33 + aa
	goto r
e:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	C = B*33 + Z
	D = q + 1
	goto h
i:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	B = A*33 + Y
	q = p + 1
	goto e
f:
	X = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	A = z*33 + X
	p = o + 1
	goto i
j:
	W = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	z = y*33 + W
	o = n + 1
	goto f
g:
	V = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	y = x*33 + V
	n = l + 1
	goto j
q:
	U = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	x = c*33 + U
	l = l0 - h + 1
	goto g
n:
	C = c
	D = f
	goto h
o:
	A = c
	p = f
	goto i
p:
	y = c
	n = f
	goto j
t:
	i = E + G
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ac != r|-2147483648 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ad != l1 {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn7207(m, s+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		t = i
		goto u
	}
b:
	F = i + 12
	goto s
d:
	K = 0
	m.StepsLeft = b - 1
	ag = Fn7204(m, J+16, K, K)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto v
	}
	j = ag
	goto a
c:
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == 0 {
		j = g
		goto a
	}
	J = I
	goto d
v:
	m.StepsLeft = b
	return 0
}
func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, h float64
	var v, w, c, k, g, d, x, e, N, O, P, Q, R, S, T, U int32
	var f, V, y, l, W, z, n, X, A, o, Y, B, p, Z, C, q int32
	var aa, D, E, ab, r, F, ac, G, H, i, ad, s, ae, af, t, u int32
	var ag, I, J, K, ah int32
	j = float64(0)
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = 0
	c = 5381
	k = w
	g = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + k
	x = l1 + g
	if uint32(x) < 8 {
		goto l
	}
	e = 33
	N = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+N)*e+O)*e+P)*e+Q)*e+R)*e+S)*e+T)*e + U
	k = k + 8
	g = g + -8
	goto k
a:
	m.StepsLeft = b
	return h
m:
	if t == 0 {
		h = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u)+38)))
	if ag == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if I != 0 {
		K = I
		goto d
	}
	h = j
	goto a
l:
	f = l0 - g
	switch x {
	default:
		r = c
	case 1:
		goto n
	case 2:
		C = c
		q = f
		goto e
	case 3:
		goto o
	case 4:
		A = c
		o = f
		goto f
	case 5:
		goto p
	case 6:
		y = c
		l = f
		goto g
	case 7:
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	G = F + (ac|r)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != -1 {
		goto t
	}
	t = 0
u:
	goto m
h:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	r = D*33 + ab
	goto r
e:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	D = C*33 + aa
	E = q + 1
	goto h
i:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	C = B*33 + Z
	q = p + 1
	goto e
f:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = A*33 + Y
	p = o + 1
	goto i
j:
	X = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = z*33 + X
	o = n + 1
	goto f
g:
	W = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	z = y*33 + W
	n = l + 1
	goto j
q:
	V = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	y = c*33 + V
	l = l0 - g + 1
	goto g
n:
	D = c
	E = f
	goto h
o:
	B = c
	p = f
	goto i
p:
	z = c
	n = f
	goto j
t:
	i = F + H
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ad != r|-2147483648 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ae != l1 {
		goto b
	}
	m.StepsLeft = b - 1
	af = Fn7207(m, s+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		t = i
		goto u
	}
b:
	G = i + 12
	goto s
d:
	m.StepsLeft = b - 1
	L = Fn143(m, K+16, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto v
	}
	h = L
	goto a
c:
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if J == 0 {
		h = j
		goto a
	}
	K = J
	goto d
v:
	m.StepsLeft = b
	return float64(0)
}
func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, c, i, g, d, v, e, G, H, I, J, K, L, N, O int32
	var f, P, w, j, Q, x, k, R, y, l, S, z, n, T, A, o int32
	var U, B, C, V, p, D, W, E, F, h, X, q, Y, Z, r, s int32
	var aa, ab, ac, ad, ae int32
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = 0
	c = 5381
	i = u
	g = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	v = l1 + g
	if uint32(v) < 8 {
		goto j
	}
	e = 33
	G = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+G)*e+H)*e+I)*e+J)*e+K)*e+L)*e+N)*e + O
	i = i + 8
	g = g + -8
	goto i
k:
	if l3 == 0 {
		goto l
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ae)
l:
	m.StepsLeft = b
	return 0
m:
	if r == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if l3 == 0 {
		goto n
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aa)
n:
	if l2 == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+38)))
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b
	return ac
j:
	f = l0 - g
	switch v {
	default:
		p = c
	case 1:
		goto o
	case 2:
		A = c
		o = f
		goto c
	case 3:
		goto p
	case 4:
		y = c
		l = f
		goto d
	case 5:
		goto q
	case 6:
		w = c
		j = f
		goto e
	case 7:
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(t)+16))
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = D + (W|p)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != -1 {
		goto u
	}
	r = 0
v:
	goto m
f:
	V = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	p = B*33 + V
	goto s
c:
	U = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = A*33 + U
	C = o + 1
	goto f
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = z*33 + T
	o = n + 1
	goto c
d:
	S = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	z = y*33 + S
	n = l + 1
	goto g
h:
	R = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	y = x*33 + R
	l = k + 1
	goto d
e:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	x = w*33 + Q
	k = j + 1
	goto h
r:
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	w = c*33 + P
	j = l0 - g + 1
	goto e
o:
	B = c
	C = f
	goto f
p:
	z = c
	n = f
	goto g
q:
	x = c
	k = f
	goto h
u:
	h = D + F
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if X != p|-2147483648 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if Y != l1 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn7207(m, q+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		r = h
		goto v
	}
a:
	E = h + 12
	goto t
b:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b
	return ad
}
func Fn195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, c, f, g, n, o, d, h, p, q, i, j, r, s, k int32
	var t, u, v, w, x, y int32
	_, _ = u, x
	if l1 != 1 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if l != 0 {
		e = 24
		goto e
	}
d:
	e = 20
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 4 {
		d = f
		goto f
	}
	g = 4
	m.StepsLeft = a - 1
	n = Fn5150(m, c+16, g, 8477836, g)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = o
f:
	if d != 3 {
		i = d
		goto g
	}
	h = 3
	m.StepsLeft = a - 1
	p = Fn5150(m, c+16, h, 8421599, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = q
g:
	if i != 2 {
		goto h
	}
	j = 2
	m.StepsLeft = a - 1
	r = Fn5150(m, c+16, j, 8456007, j)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	s = Fn7195(m, c+16)
	b = m.M
	a = m.StepsLeft
	k = base.B2i32(s != 0)
i:
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 8460955, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 8476154, 3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	m.StepsLeft = a
	return
a:
	k = 1
	goto i
c:
	m.StepsLeft = a
	return
}
func Fn211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		d = *(*int32)(unsafe.Add(a, uint32(c)+32))
		h = *(*int32)(unsafe.Add(a, uint32(c)+36))
		e = *(*int32)(unsafe.Add(a, uint32(c)+40))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		if e&65280 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
		}
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn3419(m)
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
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var r, s, c, d, t, e, u, j, v, f, g, h, k, l, n, o int32
	var p, i, q int32
	if l0 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = s
	d = r << 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if t == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if u != l3 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	v = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if v != l2 {
		goto a
	}
	f = 0
	if l2 == f {
		i = f
		goto c
	}
	g = j + 16
	h = l1
	k = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if l != n {
		goto g
	}
	o = 1
	p = k + -1
	if p != 0 {
		g = g + o
		h = h + o
		k = p
		goto f
	}
	i = f
c:
	if i == 0 {
		q = e
		goto d
	}
a:
	c = c + 16
	d = d + -16
	goto e
d:
	m.StepsLeft = a
	return q
b:
	q = 0
	goto d
g:
	i = l - n
	goto c
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = *(*int32)(unsafe.Add(b, _consts[7]))
	if e == 0 {
		d = *(*int32)(unsafe.Add(b, _consts[8]))
		h = *(*int32)(unsafe.Add(b, uint32(d)+4))
		*(*int32)(unsafe.Add(b, uint32(d)+4)) = h | 536870912
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	c = Fn5396(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 210453397504
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	base.MemoryCopy(m, c+16, int32(8420370), int32(49))
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+65)) = uint8(g)
	m.StepsLeft = a
	return c
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l4<<8 | l3&255
	e = *(*int32)(unsafe.Add(c, _consts[9]))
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
	h = Fn242(m, b)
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
func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h, i, j int32
	e = m.G0
	b = e - 32
	m.G0 = b
	if l2 != 0 {
		goto b
	}
	d = 2
c:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l4<<8 | l3&255
	f = *(*int32)(unsafe.Add(c, _consts[9]))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3&1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = g
	m.StepsLeft = a - 1
	i = Fn242(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return i
b:
	d = 3
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h, i, j int32
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3<<8 | l2&255
	d = 1
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	f = *(*int32)(unsafe.Add(c, _consts[9]))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2&d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = g
	m.StepsLeft = a - 1
	i = Fn242(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(c, uint32(b))) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l4<<8 | l3&255
	e = *(*int32)(unsafe.Add(c, _consts[9]))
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
	h = Fn242(m, b)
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
func Fn249(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, B, C, j, k, D, u, l, v, h, i, E, w, F, G int32
	var x, n, y, o, p, H, c, I, z, J, A, e, f, K, L, N int32
	var O, P, Q, R, S, g, T, U, V, W, X, d, q, r int32
	_ = B
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		j = t
		goto i
	}
	m.StepsLeft = b - 1
	B = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = C
i:
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	D = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(D|j)<<2)))
	if u == -1 {
		goto e
	}
	l = k + u
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == l0 {
		o = l
		goto f
	}
	h = l
	i = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if E != j {
		goto c
	}
	if i == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != F {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn7207(m, i+16, l0+16, w)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		o = h
		goto f
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == -1 {
		goto e
	}
	n = k + x
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != l0 {
		h = n
		i = y
		goto j
	}
	o = n
f:
	p = o
k:
	if p != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(p)))
		m.StepsLeft = b
		return H
	}
	c = l0 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	z = Fn248(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto l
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
	if A != 4 {
		goto m
	}
	f = 0
	if e == 78 {
		goto n
	}
	if e == 84 {
		goto b
	}
	if e == 116 {
		goto b
	}
	if e != 110 {
		d = f
		goto a
	}
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if K|32 != 117 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if L|32 != 108 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if N|32 != 108 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	q = O
h:
	r = q
g:
	m.StepsLeft = b
	return r
e:
	p = 0
	goto k
l:
	m.StepsLeft = b
	return 0
a:
	q = d
	goto h
m:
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
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	d = X
	goto a
b:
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
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	q = S
	goto h
d:
	if e != 84 {
		d = f
		goto a
	}
	goto b
	goto b
}
func Fn254(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, E, i, q, F, G, H, I, r, j, J, K, L, f, N int32
	var g, O, s, h, P, k, d, t, u, v, w, l, x, y, z, n int32
	var A, B, Q, e, C, R, S, o, p int32
	D = m.G0
	c = D - 4096
	m.G0 = c
	if l0 != 0 {
		E = *(*int32)(unsafe.Add(b, _consts[14]))
		m.StepsLeft = a - 1
		Fn7239(m, E)
		b = m.M
		a = m.StepsLeft
	}
	i = *(*int32)(unsafe.Add(b, _consts[15]))
	if c != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn7217(m, i)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		r = q
		goto c
	}
	F = 0
	*(*int32)(unsafe.Add(b, _consts[16])) = 48
	j = F
d:
	if j != 0 {
		goto g
	}
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(J)
g:
	K = 0
	if c&3 == K {
		d = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if L != 0 {
		goto h
	}
	C = c - c
i:
	*(*int32)(unsafe.Add(b, _consts[17])) = C
	R = 0
	m.StepsLeft = a - 1
	S = Fn7221(m, c)
	b = m.M
	a = m.StepsLeft
	o = S + 1
	m.StepsLeft = a - 1
	p = Fn7235(m, o)
	b = m.M
	a = m.StepsLeft
	if p == R {
		goto e
	}
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, p, c, o)
e:
	*(*int32)(unsafe.Add(b, _consts[14])) = p
	m.G0 = c + 4096
	m.StepsLeft = a
	return
c:
	j = r
	goto d
f:
	m.StepsLeft = a - 1
	G = Fn7221(m, i)
	b = m.M
	a = m.StepsLeft
	if !(uint32(G+1) <= 4096) {
		H = 0
		*(*int32)(unsafe.Add(b, _consts[16])) = 68
		j = H
		goto d
	}
	m.StepsLeft = a - 1
	I = Fn7215(m, c, i)
	b = m.M
	a = m.StepsLeft
	r = I
	goto c
b:
	C = e - c
	goto i
a:
	t = d + -5
	u = d + -4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	l = u + v
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = l
		goto j
	}
	z = w
	n = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if Q != 0 {
		z = B
		n = n + A
		goto k
	}
	e = B
	goto b
h:
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if N == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if O == 0 {
		e = g
		goto b
	}
	s = 3
	h = c + s
	if h&s == 0 {
		d = h
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if P == 0 {
		e = h
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
	goto a
}
func Fn258(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, e, k int32
	_ = g
	f = *(*int32)(unsafe.Add(b, _consts[18]))
	if f != 0 {
		goto a
	}
	g = 0
	c = *(*int32)(unsafe.Add(b, _consts[17]))
	*(*int32)(unsafe.Add(b, _consts[19])) = c
	m.StepsLeft = a - 1
	d = Fn5415(m, c+1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[18])) = d
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[17]))
	e = j + 1
	if e == i {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[14]))
	base.MemoryCopy(m, d, k, e)
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var B, C, t, c, u, g, D, E, F, G, k, l, H, I, ai, J int32
	var K, v, d, w, h, L, N, O, P, n, o, Q, R, aj, S, T int32
	var x, e, y, i, U, V, W, X, p, q, Y, Z, ak, aa, ab, z int32
	var f, A, j, ac, ad, ae, af, r, s, ag, ah, al int32
	if uint32(l1) < 7 {
		goto a
	}
	B = 8558069
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C != 0 {
		goto g
	}
	H = B
	I = 0
h:
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if I-ai != 0 {
		goto i
	}
	J = 8558069
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if K != 0 {
		goto j
	}
	Q = J
	R = 0
k:
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if R-aj != 0 {
		goto f
	}
i:
	if uint32(l1) < 9 {
		goto a
	}
	S = 8558077
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if T != 0 {
		goto l
	}
	Y = S
	Z = 0
m:
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if Z-ak != 0 {
		goto a
	}
	aa = 8558077
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ab != 0 {
		goto n
	}
	ag = aa
	ah = 0
o:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if ah-al != 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 1
g:
	t = l0 + 1
	c = B
	u = 6
	g = C
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g&255 != D {
		k = c
		l = g
		goto b
	}
	if D == 0 {
		k = c
		l = g
		goto b
	}
	if u == 0 {
		k = c
		l = g
		goto b
	}
	E = 1
	F = c + E
	G = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if G != 0 {
		t = t + E
		c = F
		u = u + -1
		g = G
		goto p
	}
	k = F
	l = 0
b:
	H = k
	I = l & 255
	goto h
j:
	v = l2 + 1
	d = J
	w = 6
	h = K
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h&255 != L {
		n = d
		o = h
		goto c
	}
	if L == 0 {
		n = d
		o = h
		goto c
	}
	if w == 0 {
		n = d
		o = h
		goto c
	}
	N = 1
	O = d + N
	P = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if P != 0 {
		v = v + N
		d = O
		w = w + -1
		h = P
		goto q
	}
	n = O
	o = 0
c:
	Q = n
	R = o & 255
	goto k
l:
	x = l0 + 1
	e = S
	y = 8
	i = T
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i&255 != U {
		p = e
		q = i
		goto d
	}
	if U == 0 {
		p = e
		q = i
		goto d
	}
	if y == 0 {
		p = e
		q = i
		goto d
	}
	V = 1
	W = e + V
	X = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if X != 0 {
		x = x + V
		e = W
		y = y + -1
		i = X
		goto r
	}
	p = W
	q = 0
d:
	Y = p
	Z = q & 255
	goto m
n:
	z = l2 + 1
	f = aa
	A = 8
	j = ab
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if j&255 != ac {
		r = f
		s = j
		goto e
	}
	if ac == 0 {
		r = f
		s = j
		goto e
	}
	if A == 0 {
		r = f
		s = j
		goto e
	}
	ad = 1
	ae = f + ad
	af = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if af != 0 {
		z = z + ad
		f = ae
		A = A + -1
		j = af
		goto s
	}
	r = ae
	s = 0
e:
	ag = r
	ah = s & 255
	goto o
}
func Fn309(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i int32
	_ = g
	d = int32(*(*uint8)(unsafe.Add(b, _consts[20])))
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[20])) = 775
	*(*int32)(unsafe.Add(b, _consts[21])) = e
a:
	m.StepsLeft = a - 1
	g = Fn5226(m, 11252608, l0, 11257312)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = *(*int32)(unsafe.Add(b, _consts[21]))
		i = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn318(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, g, C, h, D, o, i, E, k, c, p, q, r, s, l int32
	var t, u, v, n, w, x, F, e, d, f, G, y, z, H, A int32
	j = 0
	base.MemoryFill(m, l0, j, int32(40))
	if l1 == j {
		A = j
		goto c
	}
	if l1&3 == 0 {
		c = l1
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 0 {
		goto d
	}
	d = l1 - l1
e:
	m.StepsLeft = a - 1
	f = Fn5415(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = d
	y = 0
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	z = f + 16
	if d == y {
		goto g
	}
	base.MemoryCopy(m, z, l1, d)
g:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(z+d))) = uint8(H)
	A = f
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = A
	m.StepsLeft = a
	return
b:
	d = e - l1
	goto e
a:
	p = c + -5
	q = c + -4
h:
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
		goto h
	}
	v = s
	n = l
i:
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
		goto i
	}
	e = x
	goto b
d:
	g = l1 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		e = g
		goto b
	}
	h = l1 + 2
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
	i = l1 + o
	if i&o == 0 {
		c = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		e = i
		goto b
	}
	k = l1 + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	c = k
	goto a
f:
	m.StepsLeft = a
	return
}
func Fn324(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var j, x, k, b, l, n, o, y, c, p, g, z, q, A, i, B int32
	var C, h int32
	var d, D, E, F, G, r, e, s, t, u, v, w, H, I, J int64
	j = 0
	x = m.G0
	k = 144
	b = x - k
	m.G0 = b
	base.MemoryFill(m, b, j, k)
	l = -1
	if l0 == j {
		h = l
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if -1 < n {
			o = n
		} else {
			*(*int32)(unsafe.Add(a, _consts[16])) = 8
			o = -1
		}
		y = m.G0
		c = y - 64
		m.G0 = c
		m.StepsLeft = f - 1
		p = Fn6954(m, o, c)
		a = m.M
		f = m.StepsLeft
		if p == 0 {
			d = 0
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
			D = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
			E = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
			F = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(b))) = F
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
			G = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
			g = 0
			*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
			r = *(*int64)(unsafe.Add(a, uint32(c)+56))
			e = 1000000000
			s = base.I64_div_u_s(r, e)
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
			t = *(*int64)(unsafe.Add(a, uint32(c)+48))
			u = base.I64_div_u_s(t, e)
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
			v = *(*int64)(unsafe.Add(a, uint32(c)+40))
			w = base.I64_div_u_s(v, e)
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
			H = v - w*e
			*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(H)
			I = t - u*e
			*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(I)
			J = r - s*e
			*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(J)
			*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
			q = (z + -2) & 255
			if 5 < uint32(q) {
				i = g
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[22])))
				*(*int32)(unsafe.Add(a, uint32(b+24))) = A
				i = g
			}
		} else {
			*(*int32)(unsafe.Add(a, _consts[16])) = p
			i = -1
		}
		m.G0 = c + 64
		if i != 0 {
			h = l
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(b)+24))
			if B&61440 != 32768 {
				h = 0
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b)+48))
				h = C
			}
		}
	}
	m.G0 = b + 144
	m.StepsLeft = f
	return h
}
func Fn341(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, h, o, i, p, q, r, c, s, e, f, j, t, u int32
	var v, w, d, g, x int32
	m.StepsLeft = b - 1
	Fn5095(m, l0+48)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+80)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if n == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5095(m, l0+128)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	e = s + c*12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f+-1) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if j == 255 {
		goto c
	}
	t = j + -1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(t)
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == c {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5219(m, c)
	a = m.M
	b = m.StepsLeft
f:
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	if c != v+-1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	d = c
	g = c*12 + w + -12
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		goto e
	}
	d = d + -1
	g = g + -12
	goto g
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b
	return
d:
	goto h
e:
	*(*int32)(unsafe.Add(a, _consts[24])) = d
	goto d
}
func Fn361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, n, d, o, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+252))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		m.StepsLeft = b
		return -1
	}
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	d = Fn362(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn367(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, e, l, n int32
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
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn365(m, l0+16)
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
	i = Fn366(m, c)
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
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, d, l1)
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
	n = *(*int32)(unsafe.Add(b, uint32(d)+68))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	goto b
}
func Fn368(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, e, l, n, o int32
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
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn365(m, l0+16)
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
	i = Fn366(m, c)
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
a:
	m.StepsLeft = a
	return
}
func Fn370(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, e, l, f, n, o, p int32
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
	m.StepsLeft = a - 1
	c = Fn365(m, l0+16)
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
	if e != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if l == 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8474189, f)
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
b:
	m.StepsLeft = a
	return
d:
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
	goto b
}
func Fn378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, d, i, j, k int32
	if l2 == 0 {
		goto b
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8494068, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	c = Fn5397(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn332(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8582992
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn387(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, c, j, k, f, l, n, g, h, o, p int32
	e = *(*int32)(unsafe.Add(a, _consts[27]))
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
	if c&1 == 0 {
		f = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	k = *(*int32)(unsafe.Add(a, uint32(j+c)))
	f = k
b:
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 1 {
		goto c
	}
	g = e
d:
	h = f + g<<2
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 3 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn384(m, l0, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	g = l
	goto d
e:
	m.StepsLeft = b
	return
}
func Fn391(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, e, l, f, n, o int32
	_ = g
	g = 332
	h = *(*int32)(unsafe.Add(b, _consts[30]))
	*(*int32)(unsafe.Add(b, _consts[30])) = 0
	i = *(*int32)(unsafe.Add(b, _consts[25]))
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[25])) = c
	m.StepsLeft = a - 1
	Fn390(m, c, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if k == 1 {
		goto d
	}
	e = d + 56
e:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = 4
	n = *(*int32)(unsafe.Add(b, uint32(d)+44))
	o = *(*int32)(unsafe.Add(b, uint32(c+l<<(uint(f)%32)+n<<(uint(f)%32)+32)))
	c = o
	goto a
b:
	*(*int32)(unsafe.Add(b, _consts[25])) = i
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	e = c + 28
	goto e
}
func Fn395(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g, h, i, j, k int32
	_ = i
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 3 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn391(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	d = 11164360
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = c
		goto c
	}
b:
	m.StepsLeft = a
	return
d:
	i = 332
	j = *(*int32)(unsafe.Add(b, _consts[30]))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = j
	k = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, _consts[30])) = k
	m.StepsLeft = a
	return
}
func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, e, j int32
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+19)))
	if g&d == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		e = 16
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = i + e
		*(*int32)(unsafe.Add(b, uint32(c))) = h + e
		m.StepsLeft = a - 1
		Fn5345(m, 1, 8433216, c)
		b = m.M
		a = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = a
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = c + 16
		m.StepsLeft = a
		return 0
	}
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, f, A, g, B, l, h, C, i, c, n, o, p, q, j, r int32
	var s, t, k, u, v, D, e, w, E, d, F, G, x, H, y, I int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z != 0 {
		goto e
	}
	w = l1 - l1
f:
	E = *(*int32)(unsafe.Add(b, _consts[9]))
	m.StepsLeft = a - 1
	d = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l1, w, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn412(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if x&64 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	y = H + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = y
	if y != 0 {
		goto c
	}
	if x&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
b:
	w = e - l1
	goto f
a:
	n = c + -5
	o = c + -4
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if D != 0 {
		t = v
		k = k + u
		goto i
	}
	e = v
	goto b
e:
	f = l1 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		e = f
		goto b
	}
	g = l1 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		e = g
		goto b
	}
	l = 3
	h = l1 + l
	if h&l == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		e = h
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	c = i
	goto a
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i int32
	e = l0
	m.StepsLeft = a - 1
	c = Fn417(m, 12)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
		switch h + -64 {
		case 0:
			d = l1 + 20
		case 1:
			d = l1 + 20
		default:
			d = l1 + 4
		}
	} else {
		d = 11252084
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	m.StepsLeft = a
	return c
}
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g int32
	d = l0
	m.StepsLeft = c - 1
	b = Fn417(m, 44)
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
	g = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	m.StepsLeft = c
	return b
}
func Fn437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, l, e, f, g, h, n, i int32
	j = l0
	m.StepsLeft = b - 1
	c = Fn417(m, 28)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	if l1 == d {
		n = *(*int32)(unsafe.Add(a, _consts[31]))
		i = n
	} else {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		if l&65534 == 64 {
			e = 20
		} else {
			e = 4
		}
		f = *(*int32)(unsafe.Add(a, uint32(l1+e)))
		g = *(*int32)(unsafe.Add(a, _consts[31]))
		if uint32(f) < uint32(g) {
			h = f
		} else {
			h = g
		}
		i = h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	m.StepsLeft = b
	return c
}
func Fn440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, h, g, i, f, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if uint32(b) < 4 {
		goto a
	}
	if 1 < uint32(base.I32_popcnt(b)) {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn417(m, b<<3+12)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	g = b<<2 + 12
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, e, l0, g)
c:
	i = *(*int32)(unsafe.Add(c, uint32(e)+8))
	f = i
	d = e
d:
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = f + 1
	*(*int32)(unsafe.Add(c, uint32(d+f<<2)+12)) = l1
	m.StepsLeft = a
	return d
a:
	f = b
	d = l0
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn456(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, l, f, n, h, o, i, j, k, p int32
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c < 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto c
	}
	f = 4
d:
	m.StepsLeft = a - 1
	Fn5447(m, l0, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	i = h
	j = f
	k = o
f:
	*(*int32)(unsafe.Add(b, uint32(i+k)+16)) = 538976288
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = j
	c = c + -1
	goto a
b:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g + 4
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(l) {
		i = d
		j = e
		k = g
		goto f
	}
	f = e
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var a, f, j, g, h, k, i, c, d int32
	a = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a) < uint32(l1) {
		goto c
	}
	f = 0
	c = f
	d = f
a:
	*(*int32)(unsafe.Add(e, uint32(l2))) = d
	m.StepsLeft = b
	return c
d:
	c = a
	d = 1
	goto a
c:
	j = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch j + -10 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	}
	a = a + 1
	goto b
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
func Fn530(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, c, h, n int32
	var i, j, k, b, l int64
	e = 0
	if l1 == e {
		i = 63
		j = l0 >> (uint(i) % 64)
		f = base.I32_wrap_i64(int64(uint64(l0) >> (uint(i) % 64)))
		k = l0 ^ j - j
	} else {
		f = 0
		k = l0
	}
	*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(f)
	g = e
	b = k
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = g + -1
		h = c + l3
		l = base.I64_div_u_s(b, int64(10))
		n = base.I32_wrap_i64(l*246+b) + 48
		*(*uint8)(unsafe.Add(d, uint32(h))) = uint8(n)
		if 9 < uint64(b) {
			g = c
			b = l
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(d, uint32(l4))) = 0 - c
	m.StepsLeft = a
	return h
}
func Fn533(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, h, j int32
	var c, i int64
	if l2 == 88 {
		e = 8642560
	} else {
		e = 8642528
	}
	f = -1
	c = l0
	g = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		b = g + -1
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
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, e, f, E, Y, l, F, G, n, Z, o, H, I, p, aa, q int32
	var J, K, L, r, ab, N, g, b, c, ac, s, w, ad, O, P, Q int32
	var x, y, t, i, j, u, R, ae, S, k, v, z, A, B, C, T int32
	var U, V, W, X, D int32
	h = int32(*(*int8)(unsafe.Add(d, uint32(l2))))
	e = l0
	f = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 0
	if e&3 == E {
		goto d
	}
	if f == 0 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if Y != h&255 {
		goto i
	}
	i = e
	j = f
b:
	u = i
	R = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(d, uint32(u))))
	if ae != h&255 {
		goto k
	}
	k = u
l:
	if k == 0 {
		goto e
	}
	v = l0 - k + l1
	if l3 < v {
		goto m
	}
	z = v
n:
	A = 0
	if z == A {
		D = A
		goto f
	}
	B = l2
	C = k
	T = z
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(d, uint32(B))))
	V = int32(*(*uint8)(unsafe.Add(d, uint32(C))))
	if U != V {
		goto p
	}
	W = 1
	X = T + -1
	if X != 0 {
		B = B + W
		C = C + W
		T = X
		goto o
	}
	D = A
f:
	if D != 0 {
		goto q
	}
	if base.B2i32(l4 == 0)&base.B2i32(v < l3) == 0 {
		goto e
	}
q:
	e = k + 1
	f = v + -1
	goto h
e:
	m.StepsLeft = a
	return k
c:
	k = 0
	goto l
a:
	if g == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if ac == h&255 {
		y = b
		t = c
		goto g
	}
	if uint32(c) < 4 {
		y = b
		t = c
		goto g
	}
	s = b
	w = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = *(*int32)(unsafe.Add(d, uint32(s)))
	O = ad ^ h&255*16843009
	P = -2139062144
	if (16843008-O|O)&P != P {
		i = s
		j = w
		goto b
	}
	Q = s + 4
	x = w + -4
	if 3 < uint32(x) {
		s = Q
		w = x
		goto r
	}
	y = Q
	t = x
g:
	if t == 0 {
		goto c
	}
	i = y
	j = t
	goto b
d:
	g = base.B2i32(f != E)
	b = e
	c = f
	goto a
i:
	l = f + -1
	F = 0
	G = base.B2i32(l != F)
	n = e + 1
	if n&3 == F {
		g = G
		b = n
		c = l
		goto a
	}
	if l == 0 {
		g = G
		b = n
		c = l
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if Z == h&255 {
		i = n
		j = l
		goto b
	}
	o = f + -2
	H = 0
	I = base.B2i32(o != H)
	p = e + 2
	if p&3 == H {
		g = I
		b = p
		c = o
		goto a
	}
	if o == 0 {
		g = I
		b = p
		c = o
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if aa == h&255 {
		i = p
		j = o
		goto b
	}
	q = f + -3
	J = 0
	K = base.B2i32(q != J)
	L = 3
	r = e + L
	if r&L == J {
		g = K
		b = r
		c = q
		goto a
	}
	if q == 0 {
		g = K
		b = r
		c = q
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(d, uint32(r))))
	if ab == h&255 {
		i = r
		j = q
		goto b
	}
	N = f + -4
	g = base.B2i32(N != 0)
	b = e + 4
	c = N
	goto a
k:
	S = R + -1
	if S != 0 {
		u = u + 1
		R = S
		goto j
	}
	goto c
m:
	z = l3
	goto n
p:
	D = U - V
	goto f
}
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, d, g, h, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d) < uint32(e) {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	h = g | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(h)
b:
	return 0
c:
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, f+d+16, b)
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + b
	return b
a:
	if uint32(e) < uint32(d+l2) {
		goto e
	}
	b = l2
f:
	if b != 0 {
		goto c
	}
	goto b
e:
	b = e - d
	goto f
}
func Fn582(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, f, g, d, j, k int32
	m.StepsLeft = a - 1
	c = Fn5389(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	i = *(*int32)(unsafe.Add(b, _consts[32]))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if l0 == 4 {
		goto b
	}
	f = 8515800
c:
	if l0 == 1 {
		goto d
	}
	g = f
e:
	m.StepsLeft = a - 1
	d = Fn2922(m, 8643248, c, e, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(b, uint32(d)+76))
		*(*int32)(unsafe.Add(b, uint32(d)+76)) = k | 2
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
b:
	f = 8515808
	goto c
d:
	g = 8515694
	goto e
}
func Fn611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, g, h, d, i, j, k, l, n int32
	e = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	c = Fn634(m, e, l1)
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
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	k = Fn5425(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
	m.StepsLeft = b - 1
	Fn652(m, c)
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
}
func Fn612(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, f, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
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
func Fn635(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, u, g, d, f, v, w, x, y, n, e, h, k, z, o, p int32
	var A, B, C, D, E, F, G, H, I, q, c, J, K, r, i int32
	var s, L, N, t, l, O, P int64
	_ = z
	j = 0
	u = m.G0
	g = u - 16
	m.G0 = g
	if l1 == j {
		i = j
		goto b
	}
	d = g + 8
	s = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if s == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if f != 0 {
		goto e
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if v == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(-9223372036854775807 - 1)
	m.StepsLeft = b - 1
	w = Fn622(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	c = w
a:
	if c == 0 {
		i = j
		goto b
	}
	if l2 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
g:
	if l4 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = K
h:
	r = 1
	if l3 == 0 {
		i = r
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
	i = r
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return i
c:
	c = q
	goto a
e:
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	if N <= l0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(-9223372036854775807 - 1)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = y
	goto a
f:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if L != 1 {
		q = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(-9223372036854775807 - 1)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = x
	goto a
i:
	n = base.I32_wrap_i64(s) + -1
	t = *(*int64)(unsafe.Add(a, uint32(f+n<<3)))
	if t <= l0 {
		goto j
	}
	e = 0
	h = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h-e) < 2 {
		goto l
	}
	k = int32(uint32(h+e) >> 1)
	l = *(*int64)(unsafe.Add(a, uint32(f+k<<3)))
	z = base.B2i32(l0 < l)
	if l0 < l {
		goto m
	}
	o = h
n:
	if l0 < l {
		goto o
	}
	p = k
p:
	e = p
	h = o
	goto k
l:
	O = *(*int64)(unsafe.Add(a, uint32(f+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	G = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+e))))
	q = G + I*20
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if A == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	B = Fn622(m, l1, l0, d)
	a = m.M
	b = m.StepsLeft
	c = B
	goto a
m:
	o = k
	goto n
o:
	p = e
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D+E+-1))))
	c = C + F*20
	goto a
}
func Fn636(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, g, h, o, d, i, p int32
	var q, r, e int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch k + -1 {
	case 0, 1:
		l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		e = base.I64_extend_i32_s(l*3600 + n)
	case 2:
		f = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		q = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		h = c + 12
		o = m.G0
		d = o - 16
		m.G0 = d
		if g == f {
		} else {
			m.StepsLeft = b - 1
			i = Fn633(m, g, q, d+8)
			a = m.M
			b = m.StepsLeft
			if i == 0 {
			} else {
				if h == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(h))) = p
				}
			}
		}
		m.G0 = d + 16
		r = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
		e = r
	default:
		e = 0
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, n, t, u, o, v, w, x, y, p, z, q, i, c, r, j int32
	var k, l, d, s, e, f, g int32
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if n != t {
		g = h
		goto a
	}
	switch n + -1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		g = h
	}
a:
	m.StepsLeft = b
	return g
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if c == 0 {
		e = i
		f = c
		goto b
	}
	if c != i&255 {
		e = i
		f = c
		goto b
	}
	r = 1
	j = p + r
	k = q + r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d == 0 {
		e = l
		f = d
		goto b
	}
	s = 1
	if d == l&255 {
		j = j + s
		k = k + s
		goto e
	}
	e = l
	f = d
b:
	if f-e&255 != 0 {
		g = h
		goto a
	}
	g = 1
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = 3600
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b
	return base.B2i32(u*o+v == w*o+x)
}
func Fn639(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var b, g, d, e, h, f, c, i, j, k, l int64
	b = *(*int64)(unsafe.Add(a, uint32(l3)))
	if l0 <= b {
		c = b
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(l4)))
		d = -1
		e = base.I64_div_s(l0+(b^d), l2)
		*(*int64)(unsafe.Add(a, uint32(l4))) = g + (e ^ d)
		h = *(*int64)(unsafe.Add(a, uint32(l3)))
		f = (e+1)*l2 + h
		*(*int64)(unsafe.Add(a, uint32(l3))) = f
		c = f
	}
	if c < l1 {
	} else {
		i = *(*int64)(unsafe.Add(a, uint32(l4)))
		j = base.I64_div_u_s(c, l2)
		*(*int64)(unsafe.Add(a, uint32(l4))) = i + j
		k = *(*int64)(unsafe.Add(a, uint32(l3)))
		l = base.I64_rem_s(k, l2)
		*(*int64)(unsafe.Add(a, uint32(l3))) = l
	}
	return
}
func Fn641(m *base.Module, l0 int32) int64 {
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
		f = a + -399
	} else {
		f = a
	}
	g = base.I64_div_s(f, int64(400))
	c = g*-400 + a
	k = base.I64_div_s(c, int64(4))
	l = base.I64_div_s(c, int64(-100))
	return h + i + g*146097 + k + c*365 + l + -719469
}
func Fn650(m *base.Module, l0 int32, l1 int32) {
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
	if A != 0 {
		goto d
	}
	x = l1 - l1
e:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if y == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5416(m, y)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = 0
f:
	m.StepsLeft = a - 1
	G = Fn5425(m, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = G
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == e {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	l = int32(*(*int8)(unsafe.Add(b, uint32(l1+e))))
	if uint32(l+-97) < 26 {
		goto i
	}
	z = l
j:
	*(*uint8)(unsafe.Add(b, uint32(I+e))) = uint8(z)
	e = e + 1
	goto g
b:
	x = d - l1
	goto e
a:
	o = c + -5
	p = c + -4
k:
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
		goto k
	}
	u = r
	k = j
l:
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
		goto l
	}
	d = w
	goto b
d:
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
	goto a
c:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a
	return
i:
	z = l & 95
	goto j
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	e := m.M
	var a, b, c, d float64
	a = base.F64_div(base.F64_convert_i32_s(l3), float64(3.6e+09))
	b = base.F64_div(base.F64_convert_i32_s(l2), float64(3600))
	c = base.F64_div(base.F64_convert_i32_s(l1), float64(60))
	if l0 < 0 {
		d = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(l0), c), b), a)
	} else {
		d = base.F64_add(base.F64_add(base.F64_add(c, base.F64_convert_i32_u(l0)), b), a)
	}
	*(*float64)(unsafe.Add(e, uint32(l4))) = d
	return
}
func Fn659(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	m.StepsLeft = a - 1
	Fn97(m, 11164732)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[33]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = g + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 == 0 {
		goto c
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
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, d, l, e int32
	f = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, _consts[34])) = c + 8
	m.StepsLeft = a - 1
	h = Fn662(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		e = -1
		goto b
	}
	*(*uint8)(unsafe.Add(b, _consts[35])) = uint8(f)
	m.StepsLeft = a - 1
	j = Fn670(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	d = -1
	goto d
}
func Fn672(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, e int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if f != 1 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	d = c
	e = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	d = i
	e = 6
	goto c
b:
	m.StepsLeft = b
	return
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, d, l, e int32
	f = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, _consts[34])) = c + 8
	m.StepsLeft = a - 1
	h = Fn664(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		e = -1
		goto b
	}
	*(*uint8)(unsafe.Add(b, _consts[35])) = uint8(f)
	m.StepsLeft = a - 1
	j = Fn670(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	d = -1
	goto d
}
func Fn680(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, d, c, e, f, j, k, y, l, n, o, p, g, q, r int32
	var s, t, z, u, h, i, v, A int32
	var B float64
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch w + -4 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return x
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = d + 16
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = c + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	j = f & 255
	if j == 32 {
		c = e
		goto a
	}
	if 4294967290 < uint32(f+-14) {
		c = e
		goto a
	}
	switch j + -43 {
	case 0:
		k = 1
		goto b
	default:
	case 2:
		goto f
	}
	l = c + 0
	n = f
	o = 1
g:
	p = n + -48
	if 9 < uint32(p) {
		h = 0
		goto h
	}
	g = l + 1
	q = p
	r = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 10
	t = r*s - q
	z = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	u = z + -48
	if uint32(u) < uint32(s) {
		g = g + 1
		q = u
		r = t
		goto i
	}
	h = t
h:
	if o != 0 {
		goto j
	}
	i = h
k:
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if v&64 != 0 {
		goto c
	}
	if v&128 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
d:
	B = *(*float64)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return base.I32_trunc_sat_f64_s(B)
b:
	y = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	l = e
	n = y
	o = k
	goto g
f:
	k = 0
	goto b
j:
	i = 0 - h
	goto k
c:
	m.StepsLeft = a
	return i
l:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, k, ad, l, ae, D, n, af, q, f, E, F, G, H, r int32
	var I, J, K, s, L, N, ag, h, o, O, c, t, i, d, P, e int32
	var ah, ai, aj, ak, al, am, an, ao, g, ap, Q, u, aq, R, v, ar int32
	var S, w, as, T, x, at, U, y, au, V, W, av, z, X, aw, Y int32
	var Z, p, ax, A, ay, az, j, aA, aB, aa, aC, aD, B, C int32
	_ = ab
	ab = 11164772
	if l0&3 == 0 {
		f = l0
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac != 0 {
		goto k
	}
	o = l0 - l0
l:
	O = 0
	c = 5381
	t = O
	i = O
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + t
	P = o + i
	if uint32(P) < 8 {
		goto n
	}
	e = 33
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+ah)*e+ai)*e+aj)*e+ak)*e+al)*e+am)*e+an)*e + ao
	t = t + 8
	i = i + -8
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return C
o:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aA != 4 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	B = aB
	C = 0
	goto c
b:
	o = h - l0
	goto l
a:
	E = f + -5
	F = f + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	r = F + G
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = r
		goto q
	}
	K = H
	s = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		K = N
		s = s + L
		goto r
	}
	h = N
	goto b
k:
	k = l0 + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		h = k
		goto b
	}
	l = l0 + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		h = l
		goto b
	}
	D = 3
	n = l0 + D
	if n&D == 0 {
		f = n
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		h = n
		goto b
	}
	q = l0 + 4
	if q&3 != 0 {
		h = q
		goto b
	}
	f = q
	goto a
s:
	if j != 0 {
		goto o
	}
	B = 0
	C = -1
	goto c
n:
	g = l0 - i
	switch P {
	default:
		z = c
	case 1:
		goto t
	case 2:
		U = c
		y = g
		goto e
	case 3:
		goto u
	case 4:
		S = c
		w = g
		goto f
	case 5:
		goto v
	case 6:
		Q = c
		u = g
		goto g
	case 7:
		goto w
	}
x:
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	Y = X + (aw|z)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != -1 {
		goto z
	}
	j = 0
A:
	goto s
h:
	av = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	z = V*33 + av
	goto x
e:
	au = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	V = U*33 + au
	W = y + 1
	goto h
i:
	at = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	U = T*33 + at
	y = x + 1
	goto e
f:
	as = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	T = S*33 + as
	x = w + 1
	goto i
j:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	S = R*33 + ar
	w = v + 1
	goto f
g:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	R = Q*33 + aq
	v = u + 1
	goto j
w:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	Q = c*33 + ap
	u = l0 - i + 1
	goto g
t:
	V = c
	W = g
	goto h
u:
	T = c
	x = g
	goto i
v:
	R = c
	v = g
	goto j
z:
	p = X + Z
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != z|-2147483648 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ay != o {
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn7207(m, A+16, l0, o)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		j = p
		goto A
	}
d:
	Y = p + 12
	goto y
p:
	aa = 0
	m.StepsLeft = b - 1
	aC = Fn5109(m, j, aa)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		B = aC
		C = aa
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, h, a, e, f, i, j, k, g int32
	d = 0
	h = m.G0
	a = h - 80
	m.G0 = a
	base.MemoryFill(m, a+8, d, int32(72))
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = l1
	if l3 != 0 {
		e = 4
	} else {
		e = d
	}
	*(*uint8)(unsafe.Add(c, uint32(a)+12)) = uint8(e)
	m.StepsLeft = b - 1
	f = Fn2933(m, l0, 7, 0, a+8)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if f != 0 {
		g = f
	} else {
		if l3 == 0 {
		} else {
			j = *(*int32)(unsafe.Add(c, uint32(a)+68))
			*(*int32)(unsafe.Add(c, uint32(l3))) = j
		}
		k = *(*int32)(unsafe.Add(c, uint32(a)+72))
		g = k
	}
	m.G0 = a + 80
	m.StepsLeft = b
	return g
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn2933(m, l0, 8, 0, b+12)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	e = i
c:
	m.G0 = b + 32
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	Fn6840(m, 8448229, 2, 8448189, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn705(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn2933(m, l0, d, 0, b+d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+20))
	f = j
c:
	m.G0 = b + 32
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn6840(m, 8448229, 2, 8448189, 0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, f, a, g, h, i, j, e int32
	d = 0
	f = m.G0
	a = f - 80
	m.G0 = a
	base.MemoryFill(m, a+12, d, int32(68))
	g = l1 << 3 & 24
	*(*uint8)(unsafe.Add(c, uint32(a)+12)) = uint8(g)
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 9
	m.StepsLeft = b - 1
	h = Fn2933(m, l0, 7, d, a+8)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	j = *(*int32)(unsafe.Add(c, uint32(a)+72))
	m.G0 = a + 80
	if h != 0 {
		e = -1
	} else {
		e = j
	}
	m.StepsLeft = b
	return e
}
func Fn716(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, b, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	b = e
a:
	if b != 0 {
		h = b
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto d
	}
	h = g
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	b = c
	goto a
}
func Fn717(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = e + -1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c
	if c != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if f != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+21)))
	if g != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
b:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+21)))
	if i != 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
e:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h + -4
	b = g
d:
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
		goto c
	}
	if uint32(l1) <= uint32(j) {
		goto b
	}
	b = c + 4
	goto d
a:
	m.StepsLeft = a
	return e & 255
b:
	n = int32(*(*uint8)(unsafe.Add(k, uint32(c)+2)))
	e = n
	goto a
	goto b
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, j, d, f, k, g, h, l, i, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	c = Fn790(m, e, e+8)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == d {
		g = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = f - k
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		i = d
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = l
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	m.StepsLeft = b - 1
	n = Fn5425(m, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, j, d, f, k, g, h, l, i, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	c = Fn790(m, e+4, e+12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == d {
		g = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = f - k
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		i = d
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = l
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	m.StepsLeft = b - 1
	n = Fn5425(m, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn797(m *base.Module, l0 int32) {
	c := m.StepsLeft
	b := m.M
	var h, a, f, d, i, j, k, e, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = h
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if d == 9 {
		e = f
		goto b
	}
	if d == 32 {
		e = f
		goto b
	}
	if d == 194 {
		goto d
	}
	if d != 226 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if i != 128 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if j != 175 {
		goto a
	}
	e = 3
b:
	g = a + e
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	a = g
	goto c
a:
	m.StepsLeft = c
	return
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if k != 160 {
		goto a
	}
	e = 2
	goto b
}
func Fn820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, c, e, i, j, k, f, d, l, g, n, o, p int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if -1 < b {
		d = b
	} else {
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
	}
	if uint64(d) < 1000000 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		g = 1000000
		n = base.I64_div_u_s(d, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = l + n
		o = *(*int64)(unsafe.Add(a, uint32(l0)))
		p = base.I64_rem_s(o, g)
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
	}
	return
}
func Fn837(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, d, k, l int32
	e = 0
	c = *(*int32)(unsafe.Add(b, _consts[38]))
	if c == e {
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
	g = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	Fn5411(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, _consts[38])) = i
b:
	j = 0
	d = *(*int32)(unsafe.Add(b, _consts[39]))
	if d == j {
		goto c
	}
	m.StepsLeft = a - 1
	Fn653(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, _consts[39])) = l
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn855(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, g, f, h, i, j, k int32
	d = l0 + -4
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	f = g + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0+-16)))
	m.StepsLeft = a - 1
	Fn648(m, i)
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
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j int32
	if l2 == 0 {
		goto b
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8494068, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn5397(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn332(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 9193312
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		*(*int32)(unsafe.Add(b, uint32(c)+80)) = 0
		j = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(c)+88)) = j + -32
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn866(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+-32)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn644(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0+-24)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn644(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0+-20)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn644(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0+-16)))
	m.StepsLeft = a - 1
	Fn648(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, k, l, n, o, g, p, c, q, f, r, s, h int32
	var t, u int32
	var v int64
	d = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch j + -3 {
	case 0:
		goto e
	default:
		c = d
	case 2:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 8:
		goto i
	case 13:
		goto j
	case 15:
		goto k
	}
a:
	f = c
c:
	if f == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	h = 16
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1 + h
	*(*int32)(unsafe.Add(b, uint32(e))) = s + h
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8428694, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
m:
	m.G0 = e + 16
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn3148(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	goto m
b:
	f = 1
	goto c
k:
	m.StepsLeft = a - 1
	q = Fn7207(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(q == 0)
	goto c
j:
	g = 16
	m.StepsLeft = a - 1
	p = Fn7207(m, l1+g, 8481339, g)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(p == 0)
	goto a
i:
	m.StepsLeft = a - 1
	o = Fn7207(m, l1+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto b
	}
	c = d
	goto a
h:
	v = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if v == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
e:
	m.StepsLeft = a - 1
	n = Fn7207(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	c = d
	goto a
g:
	m.StepsLeft = a - 1
	l = Fn7207(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	k = Fn7207(m, l1+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		c = d
		goto a
	}
	goto b
d:
	m.StepsLeft = a
	return
}
func Fn873(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, o, d, p, e, c, q, i, r, s, t, u, f, j, k int32
	var l, n, v, w, x, y int32
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	if g != 0 {
		h = g
		goto d
	}
	h = 9004296
d:
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if d == o {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p != 0 {
		f = d
		goto b
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	if e != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn693(m, 8485008, 14)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 6 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn625(m, i+16, h)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = t + 16
g:
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k != 0 {
		l = k
		goto h
	}
	l = 9004296
h:
	m.StepsLeft = b - 1
	n = Fn874(m, j, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if n != 0 {
		goto i
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	Fn5351(m, x, 8459997, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
i:
	m.StepsLeft = b
	return n
b:
	j = f
	goto g
a:
	f = 8533576
	goto b
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u != 0 {
		f = e
		goto b
	}
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, k, l, n, o, d, e, f, p, q, r, s, t, u int32
	var g, h, i, j int64
	m.StepsLeft = a - 1
	b = Fn643(m)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn873(m)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(c, uint32(b)+64)) = l
	m.StepsLeft = a - 1
	Fn608(m, b, l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	s = Fn876(m, l0, l1, b, l3)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn644(m, b)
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
	d = 0
	m.StepsLeft = a - 1
	Fn605(m, l2, b, b+8, b+16)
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
	goto b
	goto b
}
func Fn898(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, c, h, i, j int32
	e = 0
	d = *(*int32)(unsafe.Add(b, _consts[39]))
	if d == e {
		goto c
	}
	m.StepsLeft = a - 1
	Fn653(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, _consts[39])) = g
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if i == 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(b, _consts[39])) = c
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
	Fn653(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto b
}
func Fn917(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c + -8
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, i)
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
	m.StepsLeft = a - 1
	d = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn918(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn919(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn920(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c + -8
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, i)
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
	m.StepsLeft = a - 1
	d = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn918(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn919(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn926(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + -8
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
	l = Fn915(m, c+12, j)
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
	Fn5351(m, 0, 8408612, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = h + -8
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	Fn908(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_s(l1)
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_s(l2)
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_s(l3)
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = base.I64_extend_i32_s(l4)
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn642(m, s, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	u = m.G0
	e = u - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(c)+176))
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch v + -1 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	m.StepsLeft = b - 1
	Fn606(m, c, f)
	a = m.M
	b = m.StepsLeft
b:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	x = Fn635(m, f, w, e+12, g, g)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(c)+176))
	z = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn606(m, c, y+z)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	m.StepsLeft = b - 1
	Fn606(m, c, f+base.I64_extend_i32_s(k)+base.I64_extend_i32_s(j*3600))
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn973(m *base.Module, l0 int32, l1 int32) {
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
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + -24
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
	n = Fn972(m, c+12, k)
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
	Fn5351(m, e, 8409303, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn974(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c + -24
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, i)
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
	m.StepsLeft = a - 1
	d = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn975(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn919(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn975(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn5232(m, l1, 8483235, 13, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn976(m, l0, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5232(m, l1, 8485030, 8, b)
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
func Fn986(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c+-8))))
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, h)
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
	m.StepsLeft = a - 1
	d = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn987(m, c+-16, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn919(m, d, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn989(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + -16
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
	Fn985(m, c+12, j)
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
func Fn991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k int32
	_ = e
	d = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	e = Fn3473(m, l0, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn649(m, l1+72)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = g
	i = 257
	*(*uint16)(unsafe.Add(a, uint32(c+-8))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c+-12))) = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = l2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn1000(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, k, l, n, e, o, p, q, r int32
	_ = l
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c + -16
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, i)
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
	k = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	l = Fn3473(m, l1, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	p = Fn649(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(b, uint32(e+-8))) = uint8(r)
	*(*int32)(unsafe.Add(b, uint32(e+-16))) = p
	m.StepsLeft = a
	return
}
func Fn1014(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c + -32
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, i)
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
	m.StepsLeft = a - 1
	d = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1015(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn919(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1021(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, c, i, j, e, k, l, n, f, o, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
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
b:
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
	l = Fn1013(m, c+-32, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8409563, f)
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
	m.StepsLeft = a - 1
	Fn1019(m, d, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1053(m *base.Module, l0 int32, l1 int32) {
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
		d = 6
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = 262
a:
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
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn5232(m, k, 8487764, 27, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn1069(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, f, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	e = int32(*(*int8)(unsafe.Add(b, uint32(c)+20)))
	f = int32(*(*int8)(unsafe.Add(b, uint32(c)+16)))
	a = e + f
	switch a + -135 {
	case 0:
		goto c
	case 1, 3, 4, 5:
		goto a
	case 2:
		d = 1
		goto b
	case 6:
		goto d
	default:
	}
	switch a + -194 {
	case 0:
		goto e
	case 1, 3:
		goto a
	case 2:
		goto f
	case 4:
		goto g
	default:
	}
	if a == 151 {
		goto h
	}
	return 2
b:
	return d
d:
	d = 3
	goto b
a:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 5
e:
	return 6
c:
	return 8
g:
	return 7
h:
	return 4
}
func Fn1125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, q, H, g, h, c, k, r, I, s, t, u, v, w, l int32
	var x, y, J, z, K, i, j, A, B, C, L, N, d, n, D, o int32
	var E, F, G, O, p, P int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	e = 1
	f = l0 + 12
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 624 {
			break
		}
		q = *(*int32)(unsafe.Add(a, uint32(f+-4)))
		*(*int32)(unsafe.Add(a, uint32(f))) = e + (int32(uint32(q)>>30)^q)*1812433253
		e = e + 1
		f = f + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 624
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == 0 {
		g = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = l0 + g
			if g != 908 {
				x = h + 8
				y = *(*int32)(unsafe.Add(a, uint32(h+12)))
				J = *(*int32)(unsafe.Add(a, uint32(x)))
				z = 1
				K = *(*int32)(unsafe.Add(a, uint32(h+1596)))
				*(*int32)(unsafe.Add(a, uint32(x))) = int32(uint32(y&2147483646|J&-2147483648)>>(uint(z)%32)) ^ K ^ (0-y&z)&-1727483681
				g = g + 4
				continue
			}
			break
			break
		}
		c = h + 12
		k = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			r = c + -4
			I = *(*int32)(unsafe.Add(a, uint32(r)))
			s = I & -2147483648
			t = *(*int32)(unsafe.Add(a, uint32(c+-912)))
			if k != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				l = 1
				*(*int32)(unsafe.Add(a, uint32(r))) = int32(uint32(w&2147483646|s)>>(uint(l)%32)) ^ (0-w&l)&-1727483681 ^ t
				c = c + 4
				k = k + l
				continue
			}
			break
			break
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		v = 1
		*(*int32)(unsafe.Add(a, uint32(c+-4))) = int32(uint32(u&2147483646|s)>>(uint(v)%32)) ^ (0-u&v)&-1727483681 ^ t
	} else {
		i = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = l0 + i
			if i == 908 {
				break
			}
			A = j + 8
			B = *(*int32)(unsafe.Add(a, uint32(A)))
			C = 1
			L = *(*int32)(unsafe.Add(a, uint32(j+1596)))
			N = *(*int32)(unsafe.Add(a, uint32(j+12)))
			*(*int32)(unsafe.Add(a, uint32(A))) = (0-B&C)&-1727483681 ^ L ^ int32(uint32(N&2147483646|B&-2147483648)>>(uint(C)%32))
			i = i + 4
			continue
			break
		}
		d = j + 12
		n = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = d + -4
			o = *(*int32)(unsafe.Add(a, uint32(D)))
			E = o & -2147483648
			F = *(*int32)(unsafe.Add(a, uint32(d+-912)))
			if n != 0 {
				p = 1
				P = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(D))) = (0-o&p)&-1727483681 ^ int32(uint32(P&2147483646|E)>>(uint(p)%32)) ^ F
				d = d + 4
				n = n + p
				continue
			}
			break
			break
		}
		G = 1
		O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(d+-4))) = (0-o&G)&-1727483681 ^ int32(uint32(O&2147483646|E)>>(uint(G)%32)) ^ F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
}
func Fn1127(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var p, K, e, f, c, i, q, L, r, s, t, u, v, j, w, x int32
	var N, y, O, g, h, z, A, B, P, Q, d, k, C, l, D, E int32
	var F, R, n, S, T, o, G, H, I, J int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) < 624 {
		o = p
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if K == 0 {
			e = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = l1 + e
				if e != 908 {
					w = f + 8
					x = *(*int32)(unsafe.Add(a, uint32(f+12)))
					N = *(*int32)(unsafe.Add(a, uint32(w)))
					y = 1
					O = *(*int32)(unsafe.Add(a, uint32(f+1596)))
					*(*int32)(unsafe.Add(a, uint32(w))) = int32(uint32(x&2147483646|N&-2147483648)>>(uint(y)%32)) ^ O ^ (0-x&y)&-1727483681
					e = e + 4
					continue
				}
				break
				break
			}
			c = f + 12
			i = -396
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				q = c + -4
				L = *(*int32)(unsafe.Add(a, uint32(q)))
				r = L & -2147483648
				s = *(*int32)(unsafe.Add(a, uint32(c+-912)))
				if i != 0 {
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					j = 1
					*(*int32)(unsafe.Add(a, uint32(q))) = int32(uint32(v&2147483646|r)>>(uint(j)%32)) ^ (0-v&j)&-1727483681 ^ s
					c = c + 4
					i = i + j
					continue
				}
				break
				break
			}
			t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			u = 1
			*(*int32)(unsafe.Add(a, uint32(c+-4))) = int32(uint32(t&2147483646|r)>>(uint(u)%32)) ^ (0-t&u)&-1727483681 ^ s
		} else {
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = l1 + g
				if g == 908 {
					break
				}
				z = h + 8
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = 1
				P = *(*int32)(unsafe.Add(a, uint32(h+1596)))
				Q = *(*int32)(unsafe.Add(a, uint32(h+12)))
				*(*int32)(unsafe.Add(a, uint32(z))) = (0-A&B)&-1727483681 ^ P ^ int32(uint32(Q&2147483646|A&-2147483648)>>(uint(B)%32))
				g = g + 4
				continue
				break
			}
			d = h + 12
			k = -396
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				C = d + -4
				l = *(*int32)(unsafe.Add(a, uint32(C)))
				D = l & -2147483648
				E = *(*int32)(unsafe.Add(a, uint32(d+-912)))
				if k != 0 {
					n = 1
					S = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(C))) = (0-l&n)&-1727483681 ^ int32(uint32(S&2147483646|D)>>(uint(n)%32)) ^ E
					d = d + 4
					k = k + n
					continue
				}
				break
				break
			}
			F = 1
			R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(d+-4))) = (0-l&F)&-1727483681 ^ int32(uint32(R&2147483646|D)>>(uint(F)%32)) ^ E
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = T
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	G = *(*int32)(unsafe.Add(a, uint32(l1+o<<2)+8))
	H = int32(uint32(G)>>11) ^ G
	I = H<<7&-1658038656 ^ H
	J = I<<15&-272236544 ^ I
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(uint32(J)>>18) ^ J)
	m.StepsLeft = b
	return
}
func Fn1131(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, j, k, l, n, g, d, e, h int32
	var o int64
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	j = Fn1122(m, c+12, 4, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = l
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	d = 1
	e = l0 + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 624 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(e+-4)))
	*(*int32)(unsafe.Add(b, uint32(e))) = d + (int32(uint32(h)>>30)^h)*1812433253
	d = d + 1
	e = e + 4
	goto d
b:
	m.StepsLeft = a - 1
	o = Fn1383(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = base.I32_wrap_i64(o)
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 624
	m.StepsLeft = a - 1
	Fn1126(m, l0)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn1151(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var t, b, g, h, i, j int32
	var u, c, k, l, v, d, n, o, w, e, p, q, x, f, r, s int64
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1
	g = b + 8
	u = *(*int64)(unsafe.Add(a, uint32(g)))
	c = u + -7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(g))) = c
	k = (int64(uint64(c)>>30) ^ c) * -4658895280553007687
	l = (int64(uint64(k)>>27) ^ k) * -7723592293110705685
	h = b + 8
	v = *(*int64)(unsafe.Add(a, uint32(h)))
	d = v + -7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(h))) = d
	n = (int64(uint64(d)>>30) ^ d) * -4658895280553007687
	o = (int64(uint64(n)>>27) ^ n) * -7723592293110705685
	i = b + 8
	w = *(*int64)(unsafe.Add(a, uint32(i)))
	e = w + -7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(i))) = e
	p = (int64(uint64(e)>>30) ^ e) * -4658895280553007687
	q = (int64(uint64(p)>>27) ^ p) * -7723592293110705685
	j = b + 8
	x = *(*int64)(unsafe.Add(a, uint32(j)))
	f = x + -7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(j))) = f
	r = (int64(uint64(f)>>30) ^ f) * -4658895280553007687
	s = (int64(uint64(r)>>27) ^ r) * -7723592293110705685
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = int64(uint64(s)>>31) ^ s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = int64(uint64(q)>>31) ^ q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(o)>>31) ^ o
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(l)>>31) ^ l
	m.G0 = b + 16
	return
}
func Fn1156(m *base.Module, l0 int32, l1 int32) int32 {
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
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 32 {
		m.G0 = b + 16
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	e = Fn1379(m, l0+d, 8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	i = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if i&64 != 0 {
		goto c
	}
	f = 262
d:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = f
	m.StepsLeft = a - 1
	j = Fn5240(m, l1, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = d + 8
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	f = 6
	goto d
}
func Fn1157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, c, n, e, D, E, F, o, G, p, H, q, r, h, I, J int32
	var f, K, j, L, s, t, N, u, g, i, k, v, w, x, y, l int32
	var z, A, B, O, d int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 4 {
		d = 0
		goto a
	}
	c = 0
	n = l0 + -8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = base.B2i32(c == 4)
	if c == 4 {
		d = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D&4 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(E) <= uint32(c) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = F + c<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if G != 0 {
		f = o
		goto d
	}
c:
	f = 0
d:
	if f == 0 {
		d = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K != 6 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L != 16 {
		d = e
		goto a
	}
	s = 1
	t = n + 8
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = int32(uint32(N) >> (uint(s) % 32))
	g = 0
	i = j + 17
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == g {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	v = k & 223
	w = v + -65 ^ (v + -71)
	x = 31
	if int32(uint32(w)>>(uint(x)%32))|(k^48+-10)>>(uint(x)%32) == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	l = y & 223
	z = l + -65 ^ (l + -71)
	A = 31
	if int32(uint32(z)>>(uint(A)%32))|(y^48+-10)>>(uint(A)%32) == 0 {
		goto b
	}
	B = 31
	O = l + z>>(uint(B)%32)&217 + -16 | (w>>(uint(B)%32)&9+k)<<4
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(O)
	g = g + 1
	i = i + 2
	goto g
a:
	m.StepsLeft = b
	return d
h:
	d = e
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = p + (H|c)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto c
	}
	h = p + r
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if I != c {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if J == 0 {
		f = h
		goto d
	}
j:
	q = h + 12
	goto i
k:
	if uint32(u) <= uint32(g) {
		c = c + s
		n = t
		goto e
	}
	goto h
b:
	goto k
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn5273(m, l1, f)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto c
	}
	c = 0
d:
	if c != 0 {
		goto e
	}
	t = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p&65280 == 0 {
		e = c
		goto a
	}
	if p&255 != 10 {
		g = c
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if x == 0 {
		e = r
		goto a
	}
	g = r
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
	e = g
a:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	t = z
	goto f
h:
	c = o
	goto d
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h != 12 {
		j = d
		k = h
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	j = i
	k = u
i:
	if k&255 != 0 {
		o = j
		goto j
	}
	if l2 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	v = Fn5268(m, l1, f)
	a = m.M
	b = m.StepsLeft
	l = v
l:
	n = 0
	if l == n {
		goto b
	}
	o = n
j:
	goto h
k:
	m.StepsLeft = b - 1
	w = Fn5269(m, l1, f)
	a = m.M
	b = m.StepsLeft
	l = w
	goto l
}
func Fn1229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, p, c, q, Y, G, j, r, Z, aa, k, s, ab, ac, l, H int32
	var d, I, J, ad, K, L, e, f, t, ae, N, n, u, af, ag, o int32
	var v, ah, ai, g, w, x, O, aj, ak, y, z, P, al, am, A, Q int32
	var i, R, an, B, C, S, ao, ap, D, E, T, aq, ar, F, U, V int32
	var W, X int32
	h = l0 + 32
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(c) < uint32(p) {
		goto n
	}
	q = c
o:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	G = Y & 4
	if G == 0 {
		goto p
	}
	j = c
	r = c<<4 | 8
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == j {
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
	goto q
r:
	m.StepsLeft = a
	return X
s:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if I != 12 {
		K = d
		L = I
		goto t
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(J)+8)))
	K = J
	L = ad
t:
	if L&255 != 0 {
		X = K
		goto e
	}
	if l1 == 0 {
		goto u
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(f) < uint32(e) {
		goto v
	}
	t = f
w:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	N = ae & 4
	if N == 0 {
		goto x
	}
	n = f
	u = f<<4 | 8
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == n {
		goto b
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af+u))))
	if ag != 0 {
		g = n
		goto f
	}
	n = n + 1
	u = u + 16
	goto y
c:
	if d != 0 {
		goto s
	}
	m.StepsLeft = a
	return 0
n:
	q = p
	goto o
a:
	d = 0
	goto c
d:
	if uint32(p) <= uint32(l) {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if G == 0 {
		goto z
	}
	d = H + l<<4
	goto c
p:
	k = c
	s = c*24 + 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == k {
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
	goto A
z:
	d = H + l*24
	goto c
e:
	goto r
g:
	W = 0
	if V == W {
		goto m
	}
	X = W
	goto e
u:
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(R) <= uint32(i) {
		U = -1
		goto B
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if an&4 == 0 {
		goto C
	}
	B = i<<4 + -8
	C = i
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		goto h
	}
	S = C + -1
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao+B))))
	if ap == 0 {
		B = B + -16
		C = S
		goto D
	}
	F = S
i:
	*(*int32)(unsafe.Add(b, uint32(h))) = F
	U = 0
B:
	V = U
	goto g
j:
	V = Q
	goto g
v:
	t = e
	goto w
b:
	Q = -1
	goto j
f:
	if uint32(e) <= uint32(g) {
		goto b
	}
	if N == 0 {
		goto E
	}
	w = g
	x = g<<4 + 24
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == w {
		goto k
	}
	O = w + 1
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj+x))))
	if ak == 0 {
		w = O
		x = x + 16
		goto F
	}
	A = O
l:
	*(*int32)(unsafe.Add(b, uint32(h))) = A
	Q = 0
	goto j
x:
	o = f
	v = f*24 + 8
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == o {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+v))))
	if ai != 0 {
		g = o
		goto f
	}
	o = o + 1
	v = v + 24
	goto G
k:
	A = e
	goto l
E:
	y = g
	z = g*24 + 32
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == y {
		goto k
	}
	P = y + 1
	al = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al+z))))
	if am == 0 {
		y = P
		z = z + 24
		goto H
	}
	A = P
	goto l
h:
	F = R
	goto i
C:
	D = i*24 + -16
	E = i
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto h
	}
	T = E + -1
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aq+D))))
	if ar == 0 {
		D = D + -24
		E = T
		goto I
	}
	F = T
	goto i
}
func Fn1233(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, h, u, e, i, v, j, k, l, n, w, x, y, c, o int32
	var p, q, z, f, r, A, d, B, s int32
	var C int64
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == g {
		goto c
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	j = e
	k = e
	l = g
	n = e
d:
	m.StepsLeft = b - 1
	Fn3421(m, l, k, 0, j, n)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	x = Fn1227(m, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1229(m, x, 1)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto f
	}
	s = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
c:
	i = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((v+-7)&255) < 2 {
		goto e
	}
	j = 6
	k = 1
	l = 9
	n = i
	goto d
a:
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&65280 == 0 {
		d = c
		goto b
	}
	if o&255 != 10 {
		f = c
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if z == 0 {
		d = q
		goto b
	}
	f = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	d = f
b:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	s = B
	goto g
}
func Fn1288(m *base.Module, l0 int32, l1 int32) {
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
func Fn1326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, d, c, e, q, r, f, s, g, h, i, j, k, t, l int32
	var n int32
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 0
	c = p
	e = o
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, _consts[45]))
	r = *(*int32)(unsafe.Add(b, uint32(q+d)))
	m.StepsLeft = a - 1
	f = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	g = 1
	if f < g {
		goto d
	}
	h = g
e:
	m.StepsLeft = a
	return h
f:
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	n = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a
	return base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
c:
	i = 24
	j = e + i
	k = c + i
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+32))))
	if t != 0 {
		d = d + 4
		c = k
		e = j
		goto a
	}
	goto f
b:
	m.StepsLeft = a
	return 0
d:
	h = -1
	goto e
}
func Fn1375(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, c, l, e, f, g, h, i, j, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+248))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = -8
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	*(*int32)(unsafe.Add(a, uint32(c+e))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	if g == 0 {
		goto b
	}
	h = c + -4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, i, g, j)
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
b:
	m.StepsLeft = b - 1
	Fn3222(m, c, l0)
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
}
func Fn1427(m *base.Module, l0 int32, l1 int32) {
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
	if o == 7 {
		goto d
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if e == d {
		g = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == 1 {
		k = h
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn4802(m, e)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q + -1 {
	case 0:
		k = f
		goto b
	case 1:
		goto e
	default:
		g = d
	}
a:
	l = g
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn5353(m, 8458913, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1425(m, t, u, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	goto g
b:
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = r + 16
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != 0 {
		goto h
	}
	j = 8456567
i:
	l = j
	goto f
h:
	j = i + 16
	goto i
c:
	m.StepsLeft = b
	return
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	c := m.M
	var f, b, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = f + 28
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == 0 {
			break
		}
		g = *(*int32)(unsafe.Add(c, uint32(b)))
		d = b + 8
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if g <= e {
				break
			}
			h = *(*int32)(unsafe.Add(c, uint32(d)))
			if h != l1 {
			} else {
				*(*int32)(unsafe.Add(c, uint32(d))) = l2
			}
			d = d + 4
			e = e + 1
			continue
			break
		}
		i = *(*int32)(unsafe.Add(c, uint32(b)+4))
		b = i
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn1548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, g, k, w, x, l, n, y, d, z, A, B, o, p, C int32
	var e, D, E, q, r, F, G, f, h, H, s, I, t, i, j, J int32
	var u int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if v&64 == 0 {
		goto d
	}
	c = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = (l1 - c + -32) >> 4
	if g < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w <= g {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+180))
	l = *(*int32)(unsafe.Add(a, uint32(x+g<<2)))
	if l == 0 {
		p = c
		goto c
	}
	e = l
a:
	i = e
f:
	if i == 0 {
		goto g
	}
	j = i
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if J&33554431 != 0 {
		u = j
		goto i
	}
g:
	u = 0
i:
	m.StepsLeft = b
	return u
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+180))
	q = *(*int32)(unsafe.Add(a, uint32(E+(l1-l0+-32)>>2)))
	if q != 0 {
		j = q
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(r)+104))
	G = *(*int32)(unsafe.Add(a, uint32(r)+100))
	f = G
	h = F * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto k
	}
	t = 0
l:
	i = t
	goto f
c:
	m.StepsLeft = b - 1
	C = Fn3233(m, p, l1)
	a = m.M
	b = m.StepsLeft
	e = C
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+180))
	o = *(*int32)(unsafe.Add(a, uint32(B+(l1-d+-32)>>2)))
	if o != 0 {
		e = o
		goto a
	}
	p = d
	goto c
b:
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y < n {
		e = n
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn109(m, c)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if z&64 != 0 {
		c = d
		goto e
	}
	goto m
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if H == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I == l1-l0 {
		t = s
		goto l
	}
n:
	f = f + 24
	h = h + -24
	goto j
}
func Fn1549(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, k, l, h, d, n, i, j, e, f, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = g
c:
	d = 0
	m.StepsLeft = a - 1
	Fn3421(m, h, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
e:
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
		goto d
	}
	m.StepsLeft = a - 1
	Fn1547(m, f, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = e + -1
	f = f + 16
	goto h
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto e
	}
	h = 11
	goto c
a:
	m.StepsLeft = a
	return
f:
	j = c
	goto g
}
func Fn1551(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, k, l, h, d, n, i, j, e, f, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	g = 1
	m.StepsLeft = a - 1
	Fn3420(m, g, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = g
c:
	d = 0
	m.StepsLeft = a - 1
	Fn3421(m, h, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
e:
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
		goto d
	}
	m.StepsLeft = a - 1
	Fn1550(m, f, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = e + -1
	f = f + 16
	goto h
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto e
	}
	h = 11
	goto c
a:
	m.StepsLeft = a
	return
f:
	j = c
	goto g
}
func Fn1563(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, e int32
	f = *(*int32)(unsafe.Add(b, _consts[46]))
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[47]))
	if c != 1 {
		d = c
		goto d
	}
c:
	m.StepsLeft = a - 1
	Fn5251(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[46]))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[47]))
	d = j
d:
	e = d + -1
	*(*int32)(unsafe.Add(b, _consts[47])) = e
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[48])) = 0
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn1575(m *base.Module, l0 int32) {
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
		f = i + -1
		*(*int32)(unsafe.Add(a, uint32(d))) = f
		if f != 0 {
		} else {
			m.StepsLeft = b - 1
			Fn7239(m, d)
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
			g = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.StepsLeft = b - 1
				Fn7239(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn1576(m *base.Module, l0 int32) {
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
	f = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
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
	g = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn5416(m, e)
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
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, x, o, p, y, z, q, A, d, B, C, h, e, D int32
	var i, j, k, l, f, r, E, F, s, G, H, t, I, u, v, w int32
	g = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn715(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	y = 9196528
	z = 9196592
	q = 52
	A = m.G0
	d = A - 256
	m.G0 = d
	switch q {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, d, int32(0), int32(256))
	i = y
	j = z
	k = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto g
	}
	l = p
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d+r))))
	F = E + r
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(F)
	l = l + -1
	f = f + 1
	goto h
c:
	if l4 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = g
i:
	m.StepsLeft = a
	return 2
d:
	m.StepsLeft = a
	return 0
j:
	I = *(*int32)(unsafe.Add(b, uint32(c)+16))
	u = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if u == c {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v != 0 {
		goto l
	}
	w = l3
m:
	*(*int32)(unsafe.Add(b, uint32(w))) = c
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
k:
	g = I + g
	goto b
a:
	m.G0 = d + 256
	goto j
e:
	B = int32(*(*uint8)(unsafe.Add(b, _consts[49])))
	C = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	h = p
	e = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if D != C&255 {
		goto o
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(B)
o:
	h = h + -1
	e = e + 1
	goto n
g:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	H = G - s
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(H)
	t = 1
	i = i + t
	j = j + t
	k = k + -1
	goto f
l:
	w = v
	goto m
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, x, o, p, y, z, q, A, d, B, C, h, e, D int32
	var i, j, k, l, f, r, E, F, s, G, H, t, I, u, v, w int32
	g = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn715(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	y = 9196656
	z = 9196688
	q = 26
	A = m.G0
	d = A - 256
	m.G0 = d
	switch q {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, d, int32(0), int32(256))
	i = y
	j = z
	k = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto g
	}
	l = p
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d+r))))
	F = E + r
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(F)
	l = l + -1
	f = f + 1
	goto h
c:
	if l4 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = g
i:
	m.StepsLeft = a
	return 2
d:
	m.StepsLeft = a
	return 0
j:
	I = *(*int32)(unsafe.Add(b, uint32(c)+16))
	u = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if u == c {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v != 0 {
		goto l
	}
	w = l3
m:
	*(*int32)(unsafe.Add(b, uint32(w))) = c
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
k:
	g = I + g
	goto b
a:
	m.G0 = d + 256
	goto j
e:
	B = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	C = int32(*(*uint8)(unsafe.Add(b, _consts[52])))
	h = p
	e = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if D != C&255 {
		goto o
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(B)
o:
	h = h + -1
	e = e + 1
	goto n
g:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	H = G - s
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(H)
	t = 1
	i = i + t
	j = j + t
	k = k + -1
	goto f
l:
	w = v
	goto m
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, x, o, p, y, z, q, A, d, B, C, h, e, D int32
	var i, j, k, l, f, r, E, F, s, G, H, t, I, u, v, w int32
	g = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn715(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	y = 9196688
	z = 9196656
	q = 26
	A = m.G0
	d = A - 256
	m.G0 = d
	switch q {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, d, int32(0), int32(256))
	i = y
	j = z
	k = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto g
	}
	l = p
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d+r))))
	F = E + r
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(F)
	l = l + -1
	f = f + 1
	goto h
c:
	if l4 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = g
i:
	m.StepsLeft = a
	return 2
d:
	m.StepsLeft = a
	return 0
j:
	I = *(*int32)(unsafe.Add(b, uint32(c)+16))
	u = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if u == c {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v != 0 {
		goto l
	}
	w = l3
m:
	*(*int32)(unsafe.Add(b, uint32(w))) = c
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
k:
	g = I + g
	goto b
a:
	m.G0 = d + 256
	goto j
e:
	B = int32(*(*uint8)(unsafe.Add(b, _consts[52])))
	C = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	h = p
	e = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if D != C&255 {
		goto o
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(B)
o:
	h = h + -1
	e = e + 1
	goto n
g:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	H = G - s
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(H)
	t = 1
	i = i + t
	j = j + t
	k = k + -1
	goto f
l:
	w = v
	goto m
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, h, c, i, j, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	d = 0
	l = 8506729
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == d {
		e = l
		f = d
		goto a
	}
	h = l0 + 1
	c = l
	i = n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i & 255
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k != 0 {
		goto d
	}
	e = c
	f = j
a:
	m.StepsLeft = a - 1
	u = Fn7086(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn7086(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		r = d
		goto e
	}
	if l2 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn5444(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = x
g:
	*(*int64)(unsafe.Add(b, uint32(g))) = -4294967296
	*(*uint8)(unsafe.Add(b, uint32(g)+8)) = uint8(base.B2i32(l2 != 0))
	m.StepsLeft = a - 1
	B = Fn721(m, 9196488, g, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	r = B
e:
	m.StepsLeft = a
	return r
h:
	e = p
	f = d
	goto a
d:
	if i&255 == k {
		goto i
	}
	m.StepsLeft = a - 1
	s = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn7086(m, k)
	b = m.M
	a = m.StepsLeft
	if s != t {
		e = c
		f = j
		goto a
	}
i:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q != 0 {
		h = h + o
		c = p
		i = q
		goto c
	}
	goto h
f:
	m.StepsLeft = a - 1
	z = Fn5424(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		g = z
		goto g
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, h, c, i, j, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	d = 0
	l = 8466985
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == d {
		e = l
		f = d
		goto a
	}
	h = l0 + 1
	c = l
	i = n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i & 255
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k != 0 {
		goto d
	}
	e = c
	f = j
a:
	m.StepsLeft = a - 1
	u = Fn7086(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn7086(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		r = d
		goto e
	}
	if l2 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn5444(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = x
g:
	*(*int64)(unsafe.Add(b, uint32(g))) = 0
	*(*uint8)(unsafe.Add(b, uint32(g)+8)) = uint8(base.B2i32(l2 != 0))
	m.StepsLeft = a - 1
	B = Fn721(m, 9196504, g, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	r = B
e:
	m.StepsLeft = a
	return r
h:
	e = p
	f = d
	goto a
d:
	if i&255 == k {
		goto i
	}
	m.StepsLeft = a - 1
	s = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn7086(m, k)
	b = m.M
	a = m.StepsLeft
	if s != t {
		e = c
		f = j
		goto a
	}
i:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q != 0 {
		h = h + o
		c = p
		i = q
		goto c
	}
	goto h
f:
	m.StepsLeft = a - 1
	z = Fn5424(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		g = z
		goto g
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn1613(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8515541, a)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return
	}
	if f == -1 {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn1633(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	f := m.M
	var i, b, c, d, e, g, h int32
	i = *(*int32)(unsafe.Add(f, uint32(l1)+8))
	if l0 == i {
	} else {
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
			if c == 0 {
				break
			}
			if d&l0 != 0 {
				g = b
			} else {
				g = 0
			}
			h = 1
			b = int32(uint32(b) >> (uint(h) % 32))
			c = c + -1
			d = d << (uint(h) % 32)
			e = g | e
			continue
			break
		}
		*(*int32)(unsafe.Add(f, uint32(l1)+4)) = e
	}
	m.StepsLeft = a
	return
}
func Fn1658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, k, h, c, d, e, f, l, n, i, j int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g != k {
		j = -1
	} else {
		h = 16
		c = l0 + h
		d = l1 + h
		e = 0
		f = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if f == 0 {
				j = e
				break
			}
			l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			i = 1
			c = c + i
			d = d + i
			e = e | (l^n)&255
			f = f + -1
			continue
			break
		}
	}
	m.StepsLeft = a
	return j
}
func Fn1659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, d, z, f, A, g, B, l, h, C, i, c, n, o, p, q int32
	var j, r, s, t, k, u, v, D, e, w, E, F, G, H, I, x int32
	y = m.G0
	d = y - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z != 0 {
		goto d
	}
	w = l0 - l0
e:
	E = *(*int32)(unsafe.Add(b, _consts[9]))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, w, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	H = Fn5225(m, 11246732, F, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	m.G0 = d + 16
	if H != 0 {
		goto f
	}
	x = -1
g:
	m.StepsLeft = a
	return x
b:
	w = e - l0
	goto e
a:
	n = c + -5
	o = c + -4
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if D != 0 {
		t = v
		k = k + u
		goto i
	}
	e = v
	goto b
d:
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
	l = 3
	h = l0 + l
	if h&l == 0 {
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
	goto a
c:
	m.StepsLeft = a
	return 0
f:
	x = 0
	goto g
}
func Fn1664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, i, j, k, d, l, n, o, p, f int32
	_ = l
	e = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 12
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h != 60 {
		d = e
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if i != 36 {
		d = e
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+17)))
	if j != 50 {
		d = e
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+18)))
	d = base.B2i32(k == 121)
a:
	if d == 0 {
		f = -1
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn7184(m, l1+16, 8564949, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8398918, 4, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn1665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, f, g, h, i, j, k, b int32
	_, _, _ = d, f, h
	m.StepsLeft = a - 1
	Fn5199(m, 11246732, 4, 80, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn240(m, 8521470, 16, 8394553, 1, l1)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn240(m, 8520673, 15, 8394553, 1, l1)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn238(m, 8520347, 28, 12, 1, l1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn1659(m, 8394553, 9205040)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	b = 0
c:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
b:
	b = -1
	goto c
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	n := m.M
	var h, i, a, c, d, e, f, g, l, j, k int32
	h = l2 + l1
	if uint32(h) < uint32(l1) {
		i = l1
	} else {
		i = h
	}
	c = l1
	e = l2 + -1
	g = 0
	a = c
	d = e
	f = g
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i == a {
			break
		}
		l = int32(*(*uint8)(unsafe.Add(n, uint32(l0+int32(uint32(a)>>3)))))
		j = -1
		k = 1
		c = a + k
		e = d + j
		g = int32(int64(int32(uint32(l)>>(uint((a^j)&7)%32))&k<<(uint(d)%32)) + int64(f))
		a = c
		d = e
		f = g
		continue
		break
	}
	m.StepsLeft = b
	return f
}
func Fn1699(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, h, d, i, e int32
	var j, k int64
	f = m.G0
	b = f - 96
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	g = Fn1679(m, b+12, 462, 463, b+80)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = 0
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5424(m, 1, 24)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(c, uint32(b)+80))
	*(*int64)(unsafe.Add(c, uint32(d))) = j
	k = *(*int64)(unsafe.Add(c, uint32(b)+88))
	*(*int64)(unsafe.Add(c, uint32(d)+16)) = k
	e = d
b:
	m.G0 = b + 96
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn1716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, d, e, f, i, j, q, r, s, t, u, g, k int32
	var v, w, x, l, h int32
	n = m.G0
	c = n - 4096
	m.G0 = c
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if o != 0 {
		goto b
	}
	p = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(p)
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+12)))
	if q&64 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	h = s
a:
	m.G0 = c + 4096
	m.StepsLeft = a
	return h
b:
	d = l0
	e = c
	f = 4096
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		j = 1
		goto g
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(i)
	if i != 0 {
		d = d + 2
		e = e + 1
		f = f + -1
		goto f
	}
	j = 0
g:
	if j != 0 {
		h = 0
		goto a
	}
	goto c
d:
	u = m.G0
	g = u - 16
	m.G0 = g
	m.StepsLeft = a - 1
	k = Fn7001(m, c, g+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if k != -1 {
		goto h
	}
	v = 0
	*(*int32)(unsafe.Add(b, _consts[16])) = 44
	l = v
i:
	m.G0 = g + 16
	h = l
	goto a
e:
	m.StepsLeft = a
	return 0
h:
	w = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	x = Fn6989(m, k, w)
	b = m.M
	a = m.StepsLeft
	l = x
	goto i
}
func Fn1725(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, c, k, f, l, g int32
	if l0 != 0 {
		c = l0
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	Fn6840(m, d, 8192, 8508632, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[54]))
	if e != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5353(m, 8507857, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if k&64 != 0 {
		g = c
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8493147, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	c = j
	goto b
}
func Fn1739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	g := m.M
	var c, a, d, h, e, i, f int32
	c = l0 + l1
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l1 + a
		if d == 0 {
			break
		}
		h = int32(*(*uint8)(unsafe.Add(g, uint32(c+a+-1))))
		e = h + -9
		if 23 < uint32(e) {
			break
		}
		if int32(1)<<(uint(e)%32)&8388639 == 0 {
			break
		}
		a = a + -1
		continue
		break
	}
	if a == 0 {
		f = l1
	} else {
		i = 0
		*(*uint8)(unsafe.Add(g, uint32(c+a))) = uint8(i)
		f = d
	}
	m.StepsLeft = b
	return f
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, i, e, f, v, d, j, w, x, c, p, y, k, l, z, A int32
	var B, q, r, C, s, t, D, E, g, u, n, F, h int32
	_, _ = A, C
	o = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		h = o
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3:
		goto e
	default:
		h = o
	}
a:
	m.StepsLeft = b
	return h
e:
	n = 0
	if l2 == n {
		h = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	h = n
	goto a
d:
	if l2 == 0 {
		m.StepsLeft = b
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	f = l0 + 58
	v = m.G0
	d = v - 32
	m.G0 = d
	j = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	w = Fn7206(m, 8515888, j, 4)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto f
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	g = x
b:
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if g != 0 {
		goto g
	}
	u = -1
h:
	m.StepsLeft = b
	return u
f:
	m.StepsLeft = b - 1
	c = Fn7235(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		g = 0
		goto b
	}
	p = 0
	base.MemoryFill(m, c, p, int32(112))
	m.StepsLeft = b - 1
	y = Fn7211(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		l = p
		goto i
	}
	if j == 114 {
		goto j
	}
	k = 4
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = k
i:
	m.StepsLeft = b - 1
	z = Fn7211(m, f, 101)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		q = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	A = Fn6924(m, e, 2, d+16)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = B
l:
	if q&255 != 97 {
		t = l
		goto m
	}
	m.StepsLeft = b - 1
	r = Fn6924(m, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	if r&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 1
	m.StepsLeft = b - 1
	C = Fn6924(m, e, 4, d)
	a = m.M
	b = m.StepsLeft
n:
	s = l | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if t&8 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn7007(m, e)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3803
	m.StepsLeft = b - 1
	E = Fn7180(m, c)
	a = m.M
	b = m.StepsLeft
	g = E
	goto b
j:
	k = 8
	goto k
g:
	u = 0
	goto h
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, e, a, b int32
	d = 0
	e = m.G0
	a = e - 64
	m.G0 = a
	b = 48
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	base.MemoryFill(m, a+16, d, b)
	*(*int32)(unsafe.Add(c, _consts[16])) = 52
	m.G0 = a + 64
	return -1
}
func Fn1800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, e, a, b int32
	d = 0
	e = m.G0
	a = e - 64
	m.G0 = a
	b = 48
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	base.MemoryFill(m, a+16, d, b)
	*(*int32)(unsafe.Add(c, _consts[16])) = 52
	m.G0 = a + 64
	return -1
}
func Fn1803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, d, h, i, t, j, k, l, u, v, e, n, f, w, o int32
	var p, q, x, r, g int32
	_ = x
	s = m.G0
	c = s - 1024
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7043(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn7221(m, d)
	b = m.M
	a = m.StepsLeft
	if uint32(h) < 1024 {
		goto d
	}
	i = 1023
	base.MemoryCopy(m, c, d, i)
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(t)
	k = 68
e:
	if k != 0 {
		goto f
	}
	l = c
g:
	m.StepsLeft = a - 1
	u = Fn5425(m, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	g = u
a:
	m.G0 = c + 1024
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	e = Fn7043(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	n = Fn7221(m, e)
	b = m.M
	a = m.StepsLeft
	if uint32(n) < uint32(l2) {
		goto i
	}
	if l2 == 0 {
		p = 68
		goto b
	}
	f = l2 + -1
	if f == 0 {
		goto j
	}
	base.MemoryCopy(m, l1, e, f)
j:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(w)
	q = 68
k:
	if q == 0 {
		g = l1
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn7224(m, l1, 8439109, l2)
	b = m.M
	a = m.StepsLeft
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+(l2-base.B2i32(l2 != r))))) = uint8(r)
	g = l1
	goto a
l:
	k = 0
	goto e
d:
	j = h + 1
	if j == 0 {
		goto m
	}
	base.MemoryCopy(m, c, d, j)
m:
	goto l
f:
	l = 8439109
	goto g
h:
	m.StepsLeft = a
	return 0
b:
	q = p
	goto k
i:
	o = n + 1
	if o == 0 {
		goto n
	}
	base.MemoryCopy(m, l1, e, o)
n:
	p = 0
	goto b
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, d, i, j, k, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	m.StepsLeft = a - 1
	f = Fn5312(m, b+12, 0, 8512707, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	d = 0
	m.StepsLeft = a - 1
	i = Fn698(m, h, f, 8, 2, l4, l3, d, d, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn5416(m, k)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, e, h, f, i, j int32
	m.StepsLeft = a - 1
	g = Fn7221(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn7208(m, l1, 47, g+1)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto b
	}
	c = l1
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	if l2 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	f = c - base.B2i32(1 < c-l1) - l1
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = f
	m.StepsLeft = a - 1
	i = Fn5426(m, l1, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = i
d:
	m.StepsLeft = a
	return
b:
	c = d + 1
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn1822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, p, q, d, e, r, s, t, j, f, g, k, u, v int32
	var l, w, n, x, o, y, z, A int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if i == h {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	d = q
	e = i + p<<2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn7238(m, r)
	b = m.M
	a = m.StepsLeft
	d = d + -1
	e = e + 4
	goto e
b:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5416(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	l = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if l == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if n == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	t = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if t == 0 {
		goto d
	}
	j = 0
	f = j
	g = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(u) <= uint32(f) {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(k+g)))
	m.StepsLeft = a - 1
	Fn7238(m, v)
	b = m.M
	a = m.StepsLeft
	f = f + 1
	g = g + 4
	goto j
f:
	s = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn7238(m, s)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	goto c
d:
	goto g
k:
	m.StepsLeft = a - 1
	Fn7238(m, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, f, k, h, l, n, o, g, i, p, q, e, r, s, t int32
	var c int32
	d = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if j == d {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		c = d
		goto a
	}
	if l0 != 0 {
		goto c
	}
	i = 0
d:
	if i != 0 {
		c = d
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
		c = 1
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r != 58 {
		e = e + 1
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn1851(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	c = s
a:
	m.StepsLeft = a
	return c
c:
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
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, t, C, n, D, f, E, o, d, c, g, u, p int32
	var h, q, F, v, w, x, G, H, y, z, A, I, J, B, K, L int32
	var r, s, e int32
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == i {
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		e = i
		goto a
	}
	if k == j {
		e = 1
		goto a
	}
	l = 0
	t = k - j
	if t < l {
		e = l
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l2, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if n == 0 {
		e = l
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = E - f
	d = 0
	c = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + 2
	if g < o {
		goto e
	}
	if o < d {
		goto f
	}
	u = o
g:
	p = u - d
	h = c
	q = f + d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(F)
	v = 1
	p = p + -1
	h = h + v
	q = q + v
	goto h
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	e = 1
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	goto j
e:
	w = f + d
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if x == 37 {
		goto k
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(x)
	r = d
	s = c + 1
b:
	d = r + 1
	c = s
	goto d
f:
	u = d
	goto g
k:
	G = int32(*(*int8)(unsafe.Add(b, uint32(f+g))))
	H = int32(*(*int8)(unsafe.Add(b, uint32(w+1))))
	m.StepsLeft = a - 1
	y = Fn1845(m, H)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn1845(m, G)
	b = m.M
	a = m.StepsLeft
	A = y<<4 + z
	m.StepsLeft = a - 1
	I = Fn1854(m, A)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(A)
		r = g
		s = c + 1
		goto b
	}
	J = 37
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(J)
	B = 1
	m.StepsLeft = a - 1
	K = Fn1846(m, y, B)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(K)
	m.StepsLeft = a - 1
	L = Fn1846(m, z, B)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(L)
	r = g
	s = c + 3
	goto b
}
func Fn1873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, b, j int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch c + -1 {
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
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	b = g*10 + h*100 + i
	goto a
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = e*10 + f
	goto a
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = d
	goto a
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, f, g, d, k, l, n int32
	_ = j
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, _consts[55]))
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
		if k != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(d)+52))
			*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = c
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, e, c, h, d, i, j, f int32
	if uint32(l2) <= uint32(l1) {
		f = l2
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if g == 58 {
		goto b
	}
	m.StepsLeft = a
	return l1
a:
	m.StepsLeft = a
	return f
b:
	e = l1 + 1
	c = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		d = l2
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32((h+-48)&255) <= 9 {
		goto e
	}
	d = c
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(i)+40)) = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(j)+44)) = d
	f = d
	goto a
e:
	c = c + 1
	goto c
}
func Fn1932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i := m.M
	var j, b, c, d, e, k, f, g, h int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if 11 < uint32(l1) {
		h = -1
		goto a
	}
	if l1 == 0 {
		goto b
	}
	base.MemoryCopy(m, b+4, l0, l1)
b:
	c = b + 4
	d = 0
	*(*uint8)(unsafe.Add(i, uint32(c+l1))) = uint8(d)
	m.StepsLeft = a - 1
	e = Fn7203(m, c, d, 10)
	i = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	f = -1
	if f < e {
		goto d
	}
	g = f
e:
	h = g
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return h
c:
	m.StepsLeft = a
	return 0
d:
	g = e
	goto e
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, g, k, l, n, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 3
	}
	d = 9
	if l1 == 0 {
		c = d
		goto b
	}
	if l2 == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	e = Fn1963(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	f = Fn1964(m, e, (i*l1+3)&-4)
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
	g = Fn1970(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	m.StepsLeft = a - 1
	l = Fn1971(m, g, l1)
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
a:
	m.StepsLeft = a
	return 0
}
func Fn1991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, f, k, g, l, h, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 3
	}
	if l1 == 0 {
		m.StepsLeft = a
		return 9
	}
	m.StepsLeft = a - 1
	d = Fn1963(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a - 1
	e = Fn1964(m, d, l1+4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn1984(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	m.StepsLeft = a - 1
	g = Fn1985(m, f, 512)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h
	c = h
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn2001(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, j, c, k, d, f int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(g) {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2000(m, l0, 128)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c + 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = k + d*c
	if d == 0 {
		goto d
	}
	base.MemoryFill(m, f, int32(0), d)
d:
	m.StepsLeft = a
	return f
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = j
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, b, f, g, h, i, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		d = 3
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		if uint32(b+d) <= uint32(l2) {
			f = 0
			g = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(g)
			h = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(h)
			i = *(*int32)(unsafe.Add(a, uint32(l1)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = i + 3
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
			c = d
		} else {
			c = 254
		}
	} else {
		c = 0
	}
	return base.I32_extend8_s(c)
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, q, h, i, j, b, k, l, r, n, o, p, d int32
	e = 254
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		d = e
		goto a
	}
	if 65536 <= uint32(l3) {
		goto b
	}
	b = l3
	k = 2
c:
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	r = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(r)
	o = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	d = k
a:
	return base.I32_extend8_s(d)
b:
	if uint32(l2) < uint32(f+4) {
		d = e
		goto a
	}
	c = int32(uint32(l3+-65536)>>10) | 55296
	if l0 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	q = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(q)
	i = c
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	b = l3&1023 | 56320
	k = 4
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	i = int32(uint32(c) >> 8)
	goto g
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b)
	o = int32(uint32(b) >> 8)
	goto e
}
func Fn2196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, e, j, k, f, d, c, l, n, g int32
	_ = h
	if l0 == 0 {
		m.StepsLeft = b
		return 3
	}
	h = base.B2i32(3 < uint32(l1))
	if 3 < uint32(l1) {
		f = 9
		goto b
	}
	i = int32(base.Ui32(int32(538444803)) >> (uint(l1<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(i)
	e = l1 << 2
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = 0
b:
	if 3 < uint32(l1) {
		g = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(d)
	m.StepsLeft = b - 1
	c = Fn1958(m, 32768)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c != 0 {
		goto d
	}
	m.StepsLeft = b
	return 2
a:
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1024
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 32768
	g = d
	goto a
}
func Fn2204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, p, q, h, r, s, i, c, b, t, j, u, d, e, v int32
	var k, w, l, x, n, f int32
	g = 0
	if 1114110 < uint32(l0) {
		c = 9370640
		goto b
	}
	if 205743 < uint32(l0) {
		goto e
	}
	if 83526 < uint32(l0) {
		goto f
	}
	if 57344 < uint32(l0) {
		goto g
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[60]))))
	b = o<<2 + 9370640
c:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	j = 3
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(j)%32))+uint32(_consts[61]))))
	d = u << (uint(j) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if uint32(l1) < uint32(e) {
		f = g
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))))
	if uint32(e+v) <= uint32(l1) {
		f = g
		goto d
	}
	k = 3
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))))
	l = (l1-e)<<(uint(k)%32) + w<<(uint(k)%32)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	if x != 0 {
		goto h
	}
	n = 0
i:
	f = n
d:
	return f
b:
	b = c
	goto c
a:
	c = 9370640
	goto b
e:
	if uint32(l0) < 917505 {
		goto a
	}
	if 983040 < uint32(l0) {
		goto j
	}
	if 917999 < uint32(l0) {
		goto k
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[66]))))
	b = s<<2 + 9370640
	goto c
f:
	if uint32(l0) < 90368 {
		goto a
	}
	if 101640 < uint32(l0) {
		goto l
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[67]))))
	b = q<<2 + 9370640
	goto c
g:
	if uint32(l0) < 63743 {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[68]))))
	b = p<<2 + 9370640
	goto c
l:
	if uint32(l0) < 110576 {
		goto a
	}
	h = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0<<(uint(h)%32))+uint32(_consts[69])))
	b = r<<(uint(h)%32) + 9370640
	goto c
j:
	if uint32(l0) < 1048573 {
		goto a
	}
	i = 9370864
	if uint32(l0) < 1048577 {
		c = i
		goto b
	}
	if uint32(l0) < 1114109 {
		goto a
	}
	if l0 != 1114110 {
		c = i
		goto b
	}
	goto a
k:
	if l0 != 983040 {
		goto a
	}
	c = 9370864
	goto b
h:
	n = l + 10063440
	goto i
}
func Fn2216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e int32
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if -1 < f {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		if d == 0 {
			e = 0
			*(*int32)(unsafe.Add(a, uint32(l1))) = e
			return e
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
		return j<<2 + 9994544
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	b = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	c = g<<(uint(b)%32) + h<<(uint(b)%32)
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return c + 9994548
}
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if f != l2 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1958(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + g
	m.StepsLeft = a
	return c + d
c:
	m.StepsLeft = a - 1
	h = Fn1959(m, f, g)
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
	o = Fn1961(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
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
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	var e, c, f, a, d, g, h int32
	if l2 == 0 {
		c = int32(uint32(l0) >> 1)
	} else {
		e = base.I32_div_u_s(l0, int32(700))
		c = e
	}
	f = base.I32_div_u_s(c, l1)
	a = f + c
	d = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(a) < 456 {
			break
		}
		g = base.I32_div_u_s(a, int32(35))
		a = g
		d = d + 36
		continue
		break
	}
	h = base.I32_div_u_s(a*36&65532, (a+38)&65535)
	m.StepsLeft = b
	return d + h
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, e, f, i, g, j, k, l, c, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	d = h - l0 + l4
	e = d << 2
	if l0 != l1 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn1958(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	m.StepsLeft = a
	return 0
b:
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c + (n - l0)
	*(*int32)(unsafe.Add(b, uint32(l3))) = c + d<<2
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	g = Fn1959(m, l0, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn1961(m, l0)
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
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var c, b, i, g, j, h, f, k, l, n, d int32
	c = l0
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l0+l1<<2) <= uint32(b) {
		goto c
	}
	i = *(*int32)(unsafe.Add(e, uint32(b)))
	if i != 46 {
		h = c
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn2244(m, c, b, l2)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if g != 0 {
		d = g
		goto a
	}
	h = b + 4
d:
	c = h
	b = b + 4
	goto b
a:
	m.StepsLeft = a
	return d
c:
	if uint32(c) < uint32(b) {
		goto f
	}
	f = 0
	if l1 == f {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(e, uint32(b+-4)))
	if k != 46 {
		d = f
		goto a
	}
f:
	m.StepsLeft = a - 1
	l = Fn2244(m, c, b, l2)
	e = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		d = l
		goto a
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn2257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, k, l, n, o, d int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	f = Fn2004(m, e, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	i = Fn2230(m, h, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn1961(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = k
b:
	if l1 == 0 {
		d = l0
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, f, l, g, h, c, n, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		h = d
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1960(m, 1, 16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	m.StepsLeft = a - 1
	f = Fn2003(m, e, 5, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		j = f
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == 0 {
		goto b
	}
	h = g
c:
	m.StepsLeft = a - 1
	c = Fn2001(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = i
d:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a
	return 2
a:
	m.StepsLeft = a
	return 0
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, j, k, l, n, o, e int32
	c = l0 + 52
	f = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	h = Fn2247(m, c, g, l2+1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		m.StepsLeft = a
		return 2
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = d + 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	k = Fn2251(m, c, j, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	o = 47
	*(*uint8)(unsafe.Add(b, uint32(d+n))) = uint8(o)
	if k != 0 {
		goto c
	}
	e = 2
d:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	goto d
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, c, g, h, k, l, n, o, p, q, i int32
	_ = l
	d = 0
	e = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == d {
		c = e
		goto a
	}
	if f == 5 {
		c = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = base.B2i32(j == 7)
a:
	if c != 0 {
		i = d
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = g
	h = l0 + 32
	if l1 == g {
		goto c
	}
	if l2 != 0 {
		goto d
	}
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	l = Fn2249(m, h, k, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	p = Fn2266(m, l1, l1+l2, h, o, 32)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = p
		goto b
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, c, g, h, k, l, n, o, p, q, i int32
	_ = l
	d = 0
	e = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == d {
		c = e
		goto a
	}
	if f == 5 {
		c = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = base.B2i32(j == 7)
a:
	if c != 0 {
		i = d
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = g
	h = l0 + 40
	if l1 == g {
		goto c
	}
	if l2 != 0 {
		goto d
	}
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	l = Fn2249(m, h, k, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	p = Fn2266(m, l1, l1+l2, h, o, 32)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = p
		goto b
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, i, j, k, l, n, f, o, p, q, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	e = l1 + 1
	if uint32(e) <= uint32(h) {
		f = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	j = Fn2250(m, c, i, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto c
	}
	m.StepsLeft = b
	return 2
a:
	if l1 == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l0, l1)
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(g)
	m.StepsLeft = b
	return g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = n
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn2308(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, l, e int32
	var f int64
	_, _, _ = g, i, k
	m.StepsLeft = a - 1
	g = Fn2230(m, 11246988, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	base.MemoryFill(m, int32(11246988), c, int32(40))
	m.StepsLeft = a - 1
	i = Fn2257(m, 11246968, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	f = 0
	*(*int64)(unsafe.Add(b, _consts[71])) = f
	*(*int64)(unsafe.Add(b, _consts[72])) = f
	*(*int32)(unsafe.Add(b, _consts[73])) = d
	m.StepsLeft = a - 1
	k = Fn1992(m, 11246956, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		*(*int64)(unsafe.Add(b, _consts[74])) = 0
		*(*int32)(unsafe.Add(b, _consts[75])) = e
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, k, e, l, g, n, h, i, j, o int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		e = l1
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = f + l1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(d) < uint32(k) {
		h = d
		i = c
		j = f
		goto c
	}
	e = d
b:
	m.StepsLeft = b - 1
	Fn5447(m, l2, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = e
	i = g
	j = n
c:
	if l1 == 0 {
		goto e
	}
	base.MemoryCopy(m, i+j+16, l0, l1)
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, e, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c == e {
	} else {
		base.MemoryCopy(m, f, h, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(g)
	m.StepsLeft = b
	return g
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, f, g, h, k, l, n, i int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 6 {
		g = 8581403
		h = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto c
	}
	f = 8581403
d:
	g = f
	h = e
b:
	m.StepsLeft = a - 1
	k = Fn2285(m, l0, 11246968, g, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		i = c
		goto e
	}
	m.StepsLeft = a - 1
	Fn2318(m, l2, 8486294)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = -1
e:
	m.StepsLeft = a
	return i
c:
	f = d + 16
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, f, g, h, k, l, n, i int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 6 {
		g = 8581403
		h = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto c
	}
	f = 8581403
d:
	g = f
	h = e
b:
	m.StepsLeft = a - 1
	k = Fn2286(m, l0, g, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		i = c
		goto e
	}
	m.StepsLeft = a - 1
	Fn2318(m, l2, 8486441)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = -1
e:
	m.StepsLeft = a
	return i
c:
	f = d + 16
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, f, g, h, k, l, n, i int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 6 {
		g = 8581403
		h = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto c
	}
	f = 8581403
d:
	g = f
	h = e
b:
	m.StepsLeft = a - 1
	k = Fn2288(m, l0, g, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		i = c
		goto e
	}
	m.StepsLeft = a - 1
	Fn2318(m, l2, 8496110)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = -1
e:
	m.StepsLeft = a
	return i
c:
	f = d + 16
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn2324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, f, g, h, k, l, n, i int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 6 {
		g = 8581403
		h = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto c
	}
	f = 8581403
d:
	g = f
	h = e
b:
	m.StepsLeft = a - 1
	k = Fn2291(m, l0, 11246968, g, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		i = c
		goto e
	}
	m.StepsLeft = a - 1
	Fn2318(m, l2, 8398867)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = -1
e:
	m.StepsLeft = a
	return i
c:
	f = d + 16
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, f, g, h, k, l, n, i int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 6 {
		g = 8581403
		h = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto c
	}
	f = 8581403
d:
	g = f
	h = e
b:
	m.StepsLeft = a - 1
	k = Fn2293(m, l0, 11246968, g, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		i = c
		goto e
	}
	m.StepsLeft = a - 1
	Fn2318(m, l2, 8469532)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = -1
e:
	m.StepsLeft = a
	return i
c:
	f = d + 16
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, i, f, g, j, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e != 0 {
		goto a
	}
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	m.StepsLeft = b
	return 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c == f {
		goto d
	}
	base.MemoryCopy(m, g, e, c)
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(j)
	h = 262
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn2330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, f, g, h, k, l, n, i int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 6 {
		g = 8581403
		h = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto c
	}
	f = 8581403
d:
	g = f
	h = e
b:
	m.StepsLeft = a - 1
	k = Fn2294(m, l0, 11246968, g, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		i = c
		goto e
	}
	m.StepsLeft = a - 1
	Fn2318(m, l2, 8471942)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = -1
e:
	m.StepsLeft = a
	return i
c:
	f = d + 16
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn2331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, i, f, g, j, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e != 0 {
		goto a
	}
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	m.StepsLeft = b
	return 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c == f {
		goto d
	}
	base.MemoryCopy(m, g, e, c)
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(j)
	h = 262
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, f, g, h, k, l, n, i int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 6 {
		g = 8581403
		h = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto c
	}
	f = 8581403
d:
	g = f
	h = e
b:
	m.StepsLeft = a - 1
	k = Fn2295(m, l0, 11246968, g, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		i = c
		goto e
	}
	m.StepsLeft = a - 1
	Fn2318(m, l2, 8404295)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = -1
e:
	m.StepsLeft = a
	return i
c:
	f = d + 16
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn2336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, h, d, t, i, j, u, c, e, f, g, k, l, v, w int32
	var x, y, z, n, o, p, A, q int32
	if l1 != 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&64 != 0 {
		q = l0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	m.StepsLeft = b
	return l0
b:
	m.StepsLeft = b
	return q
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	d = Fn5415(m, h&-8+24)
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
	l = e + -1
	if uint32(l) < 2 {
		goto a
	}
	if k&255 != 37 {
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	w = Fn7085(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	y = Fn7085(m, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn280(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	n = c + 2
	o = e + -3
g:
	p = 1
	c = n + p
	e = o
	f = f + p
	goto e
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
func Fn2350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, i, j, k, l, n, o, e, f int32
	var p int64
	_ = j
	d = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if g == d {
		f = d
		goto b
	}
	if l0 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5095(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return f
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn3543(m, c, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[76]))
	if o != 0 {
		goto f
	}
	e = 0
g:
	f = e
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn5096(m, c+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = p
	goto e
f:
	e = -1
	goto g
}
func Fn2387(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, e, f, k, l, c, n, o, p, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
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
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d+-4)))
	e = 0
	f = d + -8
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	c = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2386(m, f)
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
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
d:
	g = 6
	goto e
}
func Fn2388(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, e, j, k, c, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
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
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(d+-4)))
	e = d + -8
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, 2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2386(m, e)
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
d:
	f = 6
	goto e
}
func Fn2418(m *base.Module, l0 int32) {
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
	Fn751(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = 8477477
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 8401126
	m.StepsLeft = a - 1
	Fn754(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8550589
	*(*int32)(unsafe.Add(c, uint32(b))) = 8455403
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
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
func Fn2429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	c = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(c)
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn2939(m, l0, l1, 511, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 9 < uint32(f+-48) {
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if 9 < uint32(g+-48) {
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
	if 9 < uint32(h+-48) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if i != 32 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	j = Fn7204(m, l1, 0, 10)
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
func Fn2504(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, e, j, k int32
	var l, n, f float64
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if j != 5 {
		goto c
	}
	l = *(*float64)(unsafe.Add(b, uint32(e)))
	f = l
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	n = Fn5122(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = n
	goto d
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, j, k, l, e, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 1 {
		goto c
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if l2 != j {
		goto d
	}
	if l2 != 9 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	e = Fn5264(m, 11252012, l)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto e
	}
	f = 0
f:
	if f != 0 {
		goto b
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
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	f = o
	goto f
}
func Fn2534(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn7204(m, h, c+12, 10)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
	} else {
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		k = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = j - d + k
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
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
func Fn2555(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if g == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	h = *(*int32)(unsafe.Add(a, _consts[79]))
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, e int32
	_ = h
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn7177(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == -1 {
		goto b
	}
	if l1 < 1 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	m.StepsLeft = a - 1
	h = Fn2725(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = e + 1
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(d)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, j, e, f int32
	_ = h
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	if l0 < 1 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2725(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	e = j
a:
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = f + 1
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(e)
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, f, c, g, d, e, h, i int32
	m.StepsLeft = a - 1
	b = Fn2558(m, l0, l1, l2)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2558(m, l0, l1, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == -1 {
		goto b
	}
	d = b<<8&65280 | c&255 + -1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + -1
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn2558(m, l0, l1, l2)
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
func Fn2594(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, l, f, n, o, d, p, g, h, i, q, r, c int32
	j = 0
	k = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	e = Fn4848(m, l0, j, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	f = 0
	n = *(*int32)(unsafe.Add(b, _consts[81]))
	o = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	d = Fn4849(m, l0, f, n, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+92))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if h != 0 {
		c = h
		goto b
	}
c:
	m.StepsLeft = a - 1
	i = Fn2973(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+92)) = r
	c = i
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn2639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, i, n, K, L, o, v, p, q, N, w, O, x, f, c, P int32
	var j, Q, k, R, y, l, S, r, d, z, A, B, C, s, D, E int32
	var F, t, G, H, T, g, e, h, U, I, J, V int32
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn7212(m, l0, 61)
	b = m.M
	a = m.StepsLeft
	if u != l0 {
		goto d
	}
	c = 0
e:
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if P != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	h = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = e
	I = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	J = h + 16
	if e == I {
		goto i
	}
	base.MemoryCopy(m, J, c, e)
i:
	V = 0
	*(*uint8)(unsafe.Add(b, uint32(J+e))) = uint8(V)
	m.StepsLeft = a
	return h
d:
	i = 0
	n = u - l0
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0+n))))
	if K != 0 {
		f = i
		goto c
	}
	L = 0
	o = *(*int32)(unsafe.Add(b, _consts[83]))
	if o == L {
		f = i
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(o)))
	if v == 0 {
		f = i
		goto c
	}
	p = v
	q = o + 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	N = Fn7223(m, l0, p, n)
	b = m.M
	a = m.StepsLeft
	if N != 0 {
		goto k
	}
	w = p + n
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if O == 61 {
		goto l
	}
k:
	x = *(*int32)(unsafe.Add(b, uint32(q)))
	if x != 0 {
		p = x
		q = q + 4
		goto j
	}
	f = i
c:
	c = f
	goto e
l:
	f = w + 1
	goto c
b:
	e = g - c
	goto g
a:
	z = d + -5
	A = d + -4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	s = A + B
	D = *(*int32)(unsafe.Add(b, uint32(s)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = s
		goto m
	}
	F = C
	t = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	T = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if T != 0 {
		F = H
		t = t + G
		goto n
	}
	g = H
	goto b
f:
	j = c + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Q == 0 {
		g = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if R == 0 {
		g = k
		goto b
	}
	y = 3
	l = c + y
	if l&y == 0 {
		d = l
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if S == 0 {
		g = l
		goto b
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto b
	}
	d = r
	goto a
h:
	m.StepsLeft = a
	return 0
}
func Fn2648(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, c, C, D, h, E, i, F, o, j, G, k, d, p, q int32
	var r, s, l, t, u, v, n, w, x, H, f, e, g, I, y, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	c = Fn6845(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D != 0 {
		goto e
	}
	e = c - c
f:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e == y {
		goto g
	}
	base.MemoryCopy(m, z, c, e)
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(z+e))) = uint8(J)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	e = f - c
	goto f
a:
	p = d + -5
	q = d + -4
h:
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
		goto h
	}
	v = s
	n = l
i:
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
		goto i
	}
	f = x
	goto b
e:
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
	o = 3
	j = c + o
	if j&o == 0 {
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
	goto a
}
func Fn2660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, g, k, d, l, n, e, o, p, f, q, r, h, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if k&4 == 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, d, n, int32(152))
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
	h = 0
	m.StepsLeft = b - 1
	Fn4818(m, f, q, r, h, j, i, h)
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
func Fn2665(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	c = 0
	m.StepsLeft = a - 1
	d = Fn185(m, 8404242, 17, 0, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		e = d + 16
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	f = 0
	m.StepsLeft = a - 1
	g = Fn185(m, 8405736, 17, 0, f)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		h = g + 16
	} else {
		h = f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h
	i = 0
	m.StepsLeft = a - 1
	j = Fn185(m, 8463579, 14, 0, i)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		k = j + 16
	} else {
		k = i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	l = 0
	m.StepsLeft = a - 1
	n = Fn185(m, 8496088, 17, 0, l)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		o = n + 16
	} else {
		o = l
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = o
	p = 16
	q = 0
	m.StepsLeft = a - 1
	r = Fn185(m, 8471801, p, 0, q)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		s = r + p
	} else {
		s = q
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = s
	m.StepsLeft = a
	return
}
func Fn2675(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, e, d, l, f, n, o, g, c, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		j = 0
		k = m.G0
		e = 16
		d = k - e
		m.G0 = d
		l = 1
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
		m.StepsLeft = b - 1
		f = Fn185(m, 8469451, 12, j, d+15)
		a = m.M
		b = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, _consts[32]))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
		m.G0 = d + e
		if f != 0 {
			g = f
		} else {
			g = n
		}
		if o != 0 {
			c = g
		} else {
			c = 0
		}
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
			if p&64 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
				m.StepsLeft = b
				return
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
			m.StepsLeft = b
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn3419(m)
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
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, h, f, n, g, o, i, p, j, k, l, q int32
	d = l0 + 32
	c = l2 - l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		g = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = h + c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(f) < uint32(n) {
		j = f
		k = e
		l = h
		goto b
	}
	g = f
a:
	m.StepsLeft = b - 1
	Fn5447(m, d, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = g
	k = i
	l = p
b:
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, k+l+16, l1, c)
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn2728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, l, f, n, o, p, g, h, q, e, r, i, s, d int32
	var t int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if j&32 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn2729(m, c, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	switch k + -1 {
	case 0:
		goto d
	case 1:
		d = 1
		goto a
	default:
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == e {
		d = e
		goto a
	}
	i = e
e:
	m.StepsLeft = b - 1
	Fn2774(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = i
a:
	m.StepsLeft = b
	return d
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		d = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g & h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q&h | g&1
	m.StepsLeft = b
	return 0
d:
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		i = f
		goto e
	}
	d = f
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn2741(m *base.Module) int32 {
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
	e = Fn2743(m, 10146656, 22, 1391, d, 112)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	m.StepsLeft = a - 1
	i = Fn2744(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn2722(m, b+12)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i int32
	m.StepsLeft = b - 1
	c = Fn5424(m, 1, 44)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	if l1 != 0 {
		goto c
	}
	d = 16384
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	m.StepsLeft = b - 1
	h = Fn5415(m, d)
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
c:
	d = (l1 + 4095) & -4096
	goto d
}
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, k, l, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn2743(m, l0, l1, 1392, l3, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = 0
	m.StepsLeft = a - 1
	Fn2752(m, d, l2, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn2744(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn2722(m, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn2771(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8515538, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f == -1 {
	} else {
		h = 32
		i = *(*int32)(unsafe.Add(c, _consts[84]))
		j = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, _consts[84])) = i&-2 | base.B2i32(j != 0)
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn2774(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, i, d, j, f, g int32
	var k int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&1 == 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f & g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d&g | f&1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn2782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	var h int64
	_ = f
	d = *(*int32)(unsafe.Add(b, _consts[85]))
	if d != 0 {
		m.StepsLeft = a - 1
		c = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return 0
		}
		if c == 0 {
		} else {
			f = 128
			h = *(*int64)(unsafe.Add(b, _consts[86]))
			*(*int64)(unsafe.Add(b, _consts[86])) = h + base.I64_extend_i32_u(c)
		}
		if uint32(l1) <= uint32(c) {
		} else {
			g = 1
			*(*uint8)(unsafe.Add(b, _consts[87])) = uint8(g)
		}
		m.StepsLeft = a
		return c
	}
	m.StepsLeft = a
	return 0
}
func Fn2789(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, h, c int32
	e = *(*int32)(unsafe.Add(b, _consts[88]))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn537(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[89]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 0
c:
	m.StepsLeft = a - 1
	Fn2790(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*uint8)(unsafe.Add(b, _consts[90])) = uint8(c)
		*(*uint8)(unsafe.Add(b, _consts[91])) = uint8(c)
		*(*int64)(unsafe.Add(b, _consts[92])) = 0
		*(*uint8)(unsafe.Add(b, _consts[93])) = uint8(c)
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2815(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var o, b, C, D, h, E, i, F, p, j, G, k, d, q, r, s int32
	var t, l, u, v, w, n, x, y, H, f, e, g, I, z, A, J int32
	var K, B int32
	o = 0
	m.StepsLeft = a - 1
	b = Fn269(m, l0, o)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if b == 0 {
		B = o
		goto d
	}
	if b&3 == 0 {
		d = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if D != 0 {
		goto e
	}
	e = b - b
f:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	c = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(g)+12)) = e
	z = 0
	*(*int32)(unsafe.Add(c, uint32(g)+8)) = z
	*(*int64)(unsafe.Add(c, uint32(g))) = 94489280513
	A = g + 16
	if e == z {
		goto g
	}
	base.MemoryCopy(m, A, b, e)
g:
	J = 0
	*(*uint8)(unsafe.Add(c, uint32(A+e))) = uint8(J)
	m.StepsLeft = a - 1
	Fn5416(m, b)
	c = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	B = g
d:
	m.StepsLeft = a
	return B
c:
	m.StepsLeft = a
	return 0
b:
	e = f - b
	goto f
a:
	q = d + -5
	r = d + -4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	l = r + s
	u = *(*int32)(unsafe.Add(c, uint32(l)))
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
	H = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if H != 0 {
		w = y
		n = n + x
		goto i
	}
	f = y
	goto b
e:
	h = b + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if E == 0 {
		f = h
		goto b
	}
	i = b + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if F == 0 {
		f = i
		goto b
	}
	p = 3
	j = b + p
	if j&p == 0 {
		d = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if G == 0 {
		f = j
		goto b
	}
	k = b + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn2831(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var k, i, l, n, o, z, p, b, A, c, q, g, B, r, C, h int32
	var D, s, j int32
	var d, E, F, G, H, t, e, u, v, w, x, y, I, J, K int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 == 0 {
		goto c
	}
	i = 0
	if l1 == i {
		j = i
		goto a
	}
	if k&16 != 0 {
		j = i
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if -1 < n {
		o = n
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8
	o = -1
e:
	p = o
f:
	b = l0 + 32
	A = m.G0
	c = A - 64
	m.G0 = c
	m.StepsLeft = f - 1
	q = Fn6954(m, p, c)
	a = m.M
	f = m.StepsLeft
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = q
	h = -1
b:
	m.G0 = c + 64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto h
	}
	s = 4
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D&-5 | s
	j = h
a:
	m.StepsLeft = f
	return j
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = z
	goto f
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	t = *(*int64)(unsafe.Add(a, uint32(c)+56))
	e = 1000000000
	u = base.I64_div_u_s(t, e)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+48))
	w = base.I64_div_u_s(v, e)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	y = base.I64_div_u_s(x, e)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	I = x - y*e
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(I)
	J = v - w*e
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(J)
	K = t - u*e
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(K)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	r = (B + -2) & 255
	if 5 < uint32(r) {
		h = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = C
	h = g
	goto b
h:
	s = 0
	goto i
}
func Fn2833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, f, g, d, i, j int32
	m.StepsLeft = b - 1
	c = Fn5400(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.MemoryFill(m, c+16, int32(0), int32(160))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738371
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if -1 < e {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8
	f = -1
b:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b - 1
	d = Fn2922(m, 11157628, c, g, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)+76))
		*(*int32)(unsafe.Add(a, uint32(d)+76)) = j | 1
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, g, c, h, i, d, j, E, F, q, r, s, t, e, f int32
	var G, H, I, u, v, w, J, K, k, L, l, x, y, N, O, z int32
	var P, n, A, B, Q, R, S, C, D int32
	if l2&4 != 0 {
		k = l1
		goto c
	}
	o = 8556296
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if p == 0 {
		t = o
		goto d
	}
	g = l1 + 1
	c = o
	h = 6
	i = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = i & 255
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if j == 0 {
		e = c
		f = d
		goto a
	}
	if h == 0 {
		e = c
		f = d
		goto a
	}
	if i&255 == j {
		goto f
	}
	m.StepsLeft = a - 1
	E = Fn7086(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	F = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	if E != F {
		e = c
		f = d
		goto a
	}
f:
	q = 1
	r = c + q
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s != 0 {
		g = g + q
		c = r
		h = h + -1
		i = s
		goto e
	}
	t = r
d:
	e = t
	f = 0
a:
	m.StepsLeft = a - 1
	G = Fn7086(m, f)
	b = m.M
	a = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	I = Fn7086(m, H)
	b = m.M
	a = m.StepsLeft
	if G-I != 0 {
		goto g
	}
	u = 7
h:
	v = l1 + u
	w = 1
	m.StepsLeft = a - 1
	J = Fn2810(m, v, int32(uint32(l2^-1)>>(uint(w)%32))&w)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	if J != 0 {
		D = -1
		goto b
	}
	k = v
c:
	if l2&1 == 0 {
		goto j
	}
	L = m.G0
	l = L - 16
	m.G0 = l
	m.StepsLeft = a - 1
	x = Fn7001(m, k, l+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	y = -1
	if x != y {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[16])) = 44
	z = y
l:
	m.G0 = l + 16
	m.StepsLeft = a
	return z
b:
	m.StepsLeft = a
	return D
g:
	u = 0
	goto h
i:
	m.StepsLeft = a
	return 0
j:
	P = m.G0
	n = P - 16
	m.G0 = n
	m.StepsLeft = a - 1
	A = Fn7001(m, k, n+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	B = -1
	if A != B {
		goto m
	}
	*(*int32)(unsafe.Add(b, _consts[16])) = 44
	C = B
n:
	m.G0 = n + 16
	D = C
	goto b
k:
	N = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	O = Fn6992(m, x, N, l3, 1)
	b = m.M
	a = m.StepsLeft
	z = O
	goto l
m:
	Q = 0
	R = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	S = Fn6992(m, A, R, l3, Q)
	b = m.M
	a = m.StepsLeft
	C = S
	goto n
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, A, c, d, B, g, C, h, D, i, E, j, e, q, r, s int32
	var t, k, u, v, w, l, x, y, F, f, n, z, G, o int32
	p = -1
	if l2 != 4097 {
		o = p
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn6922(m, A)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return o
d:
	d = c + 9
	if d&3 == 0 {
		e = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if B != 0 {
		goto e
	}
	n = d - d
f:
	if 4095 < uint32(n) {
		o = p
		goto c
	}
	z = n + 1
	if z == 0 {
		goto g
	}
	base.MemoryCopy(m, l1, d, z)
g:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[94]))) = uint8(G)
	o = 4097
	goto c
b:
	n = f - d
	goto f
a:
	q = e + -5
	r = e + -4
h:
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
		goto h
	}
	w = t
	l = k
i:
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
		goto i
	}
	f = y
	goto b
e:
	g = c + 10
	if g&3 == 0 {
		e = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		f = g
		goto b
	}
	h = c + 11
	if h&3 == 0 {
		e = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = c + 12
	if i&3 == 0 {
		e = i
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
	e = j
	goto a
}
func Fn2898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(c) < 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3433(m, l1, 8441812, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -500
b:
	d = 0
	m.StepsLeft = a - 1
	Fn6840(m, d, 8192, 8491019, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[76]))
	if i != 0 {
		goto d
	}
	e = 92
e:
	m.StepsLeft = a
	return e
c:
	if c != 0 {
		goto f
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return 0
f:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a
	return g
d:
	e = -500
	goto e
}
func Fn2906(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, c, C, D, h, E, i, F, o, j, G, k, d, p, q int32
	var r, s, l, t, u, v, n, w, x, H, f, e, g, I, y, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	c = Fn2820(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D != 0 {
		goto e
	}
	e = c - c
f:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e == y {
		goto g
	}
	base.MemoryCopy(m, z, c, e)
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(z+e))) = uint8(J)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	e = f - c
	goto f
a:
	p = d + -5
	q = d + -4
h:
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
		goto h
	}
	v = s
	n = l
i:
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
		goto i
	}
	f = x
	goto b
e:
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
	o = 3
	j = c + o
	if j&o == 0 {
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
	goto a
}
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, f, a, g, h, i, j, e int32
	d = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	m.StepsLeft = c - 1
	g = Fn2933(m, l0, 9, 1, a)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if g != 0 {
		e = d
	} else {
		if l4 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(a)+4))
			*(*int32)(unsafe.Add(b, uint32(l4))) = i
		}
		j = *(*int32)(unsafe.Add(b, uint32(a)+12))
		e = j
	}
	m.G0 = a + 16
	m.StepsLeft = c
	return e
}
func Fn2925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, e, f, j, k, l, d, n, g, o, p int32
	_ = j
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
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
	j = Fn2927(m, l0, e, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = l
a:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = n & 2147483647
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
c:
	f = 2
	goto d
b:
	m.StepsLeft = a
	return 0
e:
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
}
func Fn2932(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, g, c, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if j < i {
		h = 0
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	if d&8 != 0 {
		c = d
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	k = Fn2933(m, l0, 12, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	if k != -1 {
		c = f
		goto a
	}
	g = f | 8
	*(*uint16)(unsafe.Add(b, uint32(l0)+56)) = uint16(g)
	c = g
a:
	h = int32(uint32(c&8) >> 3)
b:
	m.StepsLeft = a
	return h
c:
	m.StepsLeft = a
	return 0
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, i, j, k, l, n, o, d, p, e int32
	c = 0
	if l2 == c {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn6840(m, f, 8, 8489095, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return e
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn2927(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
e:
	if d == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = p | -2147483648
	e = d
	goto a
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	n = Fn2935(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
	goto e
}
func Fn2937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, e, h, i, j, f, k, l int32
	d = 0
	base.MemoryFill(m, l1, d, int32(144))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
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
	if f != 0 {
		goto c
	}
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	k = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return k
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, h, d, i, j, k, l, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	m.StepsLeft = a - 1
	g = Fn5311(m, b+12, 0, l1, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d != 0 {
		goto b
	}
	e = -1
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn2934(m, l0, d, g)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn5416(m, k)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = i
	goto c
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn2961(m, l0, c+12, f)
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
func Fn2970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, g, h, i, j int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if e != 0 {
		goto a
	}
	c = 0
b:
	if l1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
d:
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	i = Fn4841(m, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
e:
	m.StepsLeft = b
	return c
a:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = f
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, e, d, g, h, i, f, j, k int32
	c = l1
	e = l2
	d = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[95]))))
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
			f = 1
			j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			k = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[95]))))
			*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(k)
			c = c + f
			e = e + -1
			d = d + 2
			continue
		}
		break
		break
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+l2<<1))) = uint8(g)
	m.StepsLeft = b
	return
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ay, O, az, p, aA, q, aB, P, r, aC, v, e, Q, R, S, T int32
	var w, U, V, W, x, X, Y, aD, g, c, y, Z, aE, z, aa, ab int32
	var h, aF, A, i, aG, ac, B, ad, aH, s, aI, t, aJ, ae, u, aK int32
	var C, f, af, ag, ah, ai, D, aj, ak, al, E, am, an, aL, j, d int32
	var F, ao, aM, G, ap, aq, k, aN, H, l, aO, ar, I, as, J, at int32
	var aP, K, au, av, n, aQ, L, o, aR, aw, N, ax int32
	_, _, _ = aF, aN, aQ
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[96])))
	if ay != 0 {
		ax = -1
		goto l
	}
	O = 11249272
	if l0&3 == 0 {
		e = l0
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if az != 0 {
		goto m
	}
	c = l0 - l0
n:
	y = *(*int32)(unsafe.Add(b, _consts[97]))
	Z = (y + c) & 536870911
	*(*int32)(unsafe.Add(b, _consts[97])) = Z
	aE = *(*int32)(unsafe.Add(b, _consts[98]))
	*(*int32)(unsafe.Add(b, _consts[98])) = aE + base.B2i32(uint32(Z) < uint32(y)) + int32(uint32(c)>>29)
	z = y & 63
	if z == 0 {
		A = l0
		i = c
		goto h
	}
	aa = 11249296
	ab = aa + z
	h = 64 - z
	if uint32(h) <= uint32(c) {
		goto o
	}
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, ab, l0, c)
p:
	ad = 11249272
	if l1&3 == 0 {
		f = l1
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aH != 0 {
		goto q
	}
	d = l1 - l1
r:
	F = *(*int32)(unsafe.Add(b, _consts[97]))
	ao = (F + d) & 536870911
	*(*int32)(unsafe.Add(b, _consts[97])) = ao
	aM = *(*int32)(unsafe.Add(b, _consts[98]))
	*(*int32)(unsafe.Add(b, _consts[98])) = aM + base.B2i32(uint32(ao) < uint32(F)) + int32(uint32(d)>>29)
	G = F & 63
	if G == 0 {
		H = l1
		l = d
		goto i
	}
	ap = 11249296
	aq = ap + G
	k = 64 - G
	if uint32(k) <= uint32(d) {
		goto s
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, aq, l1, d)
t:
	if l3 == 0 {
		goto j
	}
	as = 11249272
	J = *(*int32)(unsafe.Add(b, _consts[97]))
	at = (J + l3) & 536870911
	*(*int32)(unsafe.Add(b, _consts[97])) = at
	aP = *(*int32)(unsafe.Add(b, _consts[98]))
	*(*int32)(unsafe.Add(b, _consts[98])) = aP + base.B2i32(uint32(at) < uint32(J)) + int32(uint32(l3)>>29)
	K = J & 63
	if K == 0 {
		L = l2
		o = l3
		goto k
	}
	au = 11249296
	av = au + K
	n = 64 - K
	if uint32(n) <= uint32(l3) {
		goto u
	}
	if l3 == 0 {
		goto g
	}
	base.MemoryCopy(m, av, l2, l3)
j:
	ax = 0
l:
	m.StepsLeft = a
	return ax
c:
	c = g - l0
	goto n
a:
	Q = e + -5
	R = e + -4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 4
	T = Q + S
	w = R + S
	U = *(*int32)(unsafe.Add(b, uint32(w)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = w
		goto v
	}
	W = T
	x = w
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	Y = W + X
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aD != 0 {
		W = Y
		x = x + X
		goto w
	}
	g = Y
	goto c
m:
	p = l0 + 1
	if p&3 == 0 {
		e = p
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aA == 0 {
		g = p
		goto c
	}
	q = l0 + 2
	if q&3 == 0 {
		e = q
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aB == 0 {
		g = q
		goto c
	}
	P = 3
	r = l0 + P
	if r&P == 0 {
		e = r
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aC == 0 {
		g = r
		goto c
	}
	v = l0 + 4
	if v&3 != 0 {
		g = v
		goto c
	}
	e = v
	goto a
e:
	goto p
h:
	if 64 <= uint32(i) {
		goto x
	}
	ac = A
	B = i
y:
	if B == 0 {
		goto e
	}
	base.MemoryCopy(m, int32(11249296), ac, B)
	goto e
o:
	if h == 0 {
		goto z
	}
	base.MemoryCopy(m, ab, l0, h)
z:
	m.StepsLeft = a - 1
	aF = Fn2987(m, O, aa, 64)
	b = m.M
	a = m.StepsLeft
	A = l0 + h
	i = c - h
	goto h
x:
	m.StepsLeft = a - 1
	aG = Fn2987(m, O, A, i&-64)
	b = m.M
	a = m.StepsLeft
	ac = aG
	B = i & 63
	goto y
d:
	d = j - l1
	goto r
b:
	af = f + -5
	ag = f + -4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = 4
	ai = af + ah
	D = ag + ah
	aj = *(*int32)(unsafe.Add(b, uint32(D)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = D
		goto A
	}
	al = ai
	E = D
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 1
	an = al + am
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if aL != 0 {
		al = an
		E = E + am
		goto B
	}
	j = an
	goto d
q:
	s = l1 + 1
	if s&3 == 0 {
		f = s
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aI == 0 {
		j = s
		goto d
	}
	t = l1 + 2
	if t&3 == 0 {
		f = t
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aJ == 0 {
		j = t
		goto d
	}
	ae = 3
	u = l1 + ae
	if u&ae == 0 {
		f = u
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aK == 0 {
		j = u
		goto d
	}
	C = l1 + 4
	if C&3 != 0 {
		j = C
		goto d
	}
	f = C
	goto b
f:
	goto t
i:
	if 64 <= uint32(l) {
		goto C
	}
	ar = H
	I = l
D:
	if I == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(11249296), ar, I)
	goto f
s:
	if k == 0 {
		goto E
	}
	base.MemoryCopy(m, aq, l1, k)
E:
	m.StepsLeft = a - 1
	aN = Fn2987(m, ad, ap, 64)
	b = m.M
	a = m.StepsLeft
	H = l1 + k
	l = d - k
	goto i
C:
	m.StepsLeft = a - 1
	aO = Fn2987(m, ad, H, l&-64)
	b = m.M
	a = m.StepsLeft
	ar = aO
	I = l & 63
	goto D
g:
	goto j
k:
	if 64 <= uint32(o) {
		goto F
	}
	aw = L
	N = o
G:
	if N == 0 {
		goto g
	}
	base.MemoryCopy(m, int32(11249296), aw, N)
	goto g
u:
	if n == 0 {
		goto H
	}
	base.MemoryCopy(m, av, l2, n)
H:
	m.StepsLeft = a - 1
	aQ = Fn2987(m, as, au, 64)
	b = m.M
	a = m.StepsLeft
	L = l2 + n
	o = l3 - n
	goto k
F:
	m.StepsLeft = a - 1
	aR = Fn2987(m, as, L, o&-64)
	b = m.M
	a = m.StepsLeft
	aw = aR
	N = o & 63
	goto G
}
func Fn3015(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, f, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c == 0 {
		goto a
	}
	if c&1 == 0 {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[28]))
	d = *(*int32)(unsafe.Add(b, uint32(g+c)))
	if d == 0 {
		goto a
	}
	e = d
b:
	m.StepsLeft = a - 1
	Fn5253(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if f&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, uint32(i+f))) = 0
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
	goto a
}
func Fn3025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, e, h, i, j, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	e = Fn5417(m, g, d*12)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = e + j*12
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+-8))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+-12))) = (i+l1)<<4 + l2 + 48
	m.StepsLeft = b
	return
}
func Fn3038(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, f, j, d, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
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
		goto d
	}
a:
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8482433, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
d:
	d = c + -48
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = k + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, g, h, i, d, j, k, b int32
	c = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if f == 1 {
		e = c
	} else {
		e = l0 + 200
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(g != 1)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if h != 2 {
		b = c
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
		if i&128 != 0 {
			b = c
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
			if d&1 == 0 {
				b = d
			} else {
				j = *(*int32)(unsafe.Add(a, _consts[28]))
				k = *(*int32)(unsafe.Add(a, uint32(j+d)))
				b = k
			}
		}
	}
	return b
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3056(m, h, c+8, g, c)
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
func Fn3094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, f, d, g, i, k, l, h, n, o, p, q, e, r int32
	j = m.G0
	c = j - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f != l0 {
		h = f
		goto a
	}
	d = l4
	g = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		h = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn5198(m, i+128, l3)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto d
	}
c:
	d = d + 4
	g = g + -1
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3 + e
	*(*int32)(unsafe.Add(a, uint32(c))) = n + e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + e
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8504673, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	h = l
	goto a
f:
	m.StepsLeft = b
	return
}
func Fn3116(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, d, i, j, k, l, e, f, n, o, p, q, r, g int32
	_ = n
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+20))
	d = *(*int32)(unsafe.Add(c, uint32(h)+56))
	if d != 86 {
		goto c
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if i&-1073741824 != 1073741824 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
	if j&64 == 0 {
		e = b
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn108(m, b)
	c = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(c, uint32(k)))
	e = l
e:
	b = e
	goto b
a:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	q = m.T0[d].(func(*base.Module, int32) int32)(m, b)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	g = q
	goto a
d:
	f = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if f != 0 {
		g = f
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn3113(m, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(c, uint32(b)+24))
		m.StepsLeft = a
		return p
	}
f:
	m.StepsLeft = a
	return 0
}
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, w, x, f, g, y, q, h, r, d, e, z, s int32
	var A, B, t, i, u, j, k, l, C, D, v int32
	_ = w
	if l0 == 0 {
		goto a
	}
	if l0 == l1 {
		goto a
	}
	n = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c == 0 {
		goto f
	}
	if c != l0 {
		n = c
		goto e
	}
f:
	if c == 0 {
		goto a
	}
	o = l0 + 84
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		f = p
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5285(m, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = x
g:
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(g+(y|f)<<2)))
	if q == -1 {
		goto c
	}
	h = g + q
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r == l2 {
		j = h
		goto d
	}
	d = h
	e = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z != f {
		goto b
	}
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if s != A {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn7207(m, e+16, l2+16, s)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		j = d
		goto d
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == -1 {
		goto c
	}
	i = g + t
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u != l2 {
		d = i
		e = u
		goto h
	}
	j = i
d:
	k = j
i:
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if C&4 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if D == l0 {
		v = l
		goto j
	}
a:
	v = 0
j:
	m.StepsLeft = b
	return v
c:
	k = 0
	goto i
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, d, e, f, i, g, j int32
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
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
	i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	g = 16
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2 + g
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = i + g
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8428009, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, w, x, f, g, y, q, h, r, d, e, z, s int32
	var A, B, t, i, u, j, k, l, C, D, v int32
	_ = w
	if l0 == 0 {
		goto a
	}
	if l0 == l1 {
		goto a
	}
	n = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c == 0 {
		goto f
	}
	if c != l0 {
		n = c
		goto e
	}
f:
	if c == 0 {
		goto a
	}
	o = l0 + 40
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		f = p
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5285(m, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = x
g:
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(g+(y|f)<<2)))
	if q == -1 {
		goto c
	}
	h = g + q
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r == l2 {
		j = h
		goto d
	}
	d = h
	e = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z != f {
		goto b
	}
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if s != A {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn7207(m, e+16, l2+16, s)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		j = d
		goto d
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == -1 {
		goto c
	}
	i = g + t
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u != l2 {
		d = i
		e = u
		goto h
	}
	j = i
d:
	k = j
i:
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if C&4 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D == l0 {
		v = l
		goto j
	}
a:
	v = 0
j:
	m.StepsLeft = b
	return v
c:
	k = 0
	goto i
}
func Fn3177(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, c, d, e, i, j, k, g, l int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = h * 24
	d = f
	e = f + 16
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn3175(m, j<<3, l1|l0, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	g = 24
	c = c + -24
	d = d + g
	e = e + g
	goto a
b:
	m.StepsLeft = a - 1
	Fn5254(m, l0)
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
}
func Fn3191(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8388922, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn3192(m, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3193(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn3462(m, f, 8389030, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn3194(m, i, j, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 3
	goto d
}
func Fn3196(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, r, i, j, s, c, k, d, t, u, v, l, w, n, x int32
	var o, p, e, y, z, f, q, A int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 10 {
		i = l1
		j = g
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = r
d:
	if j&255 == 8 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5353(m, 8409258, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	c = l0 + -48
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	d = int32(uint32(k) >> 3)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t&4 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(u) <= uint32(d) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = v + d<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if w != 0 {
		f = l
		goto c
	}
b:
	f = 0
c:
	if f == 0 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3175(m, k, c|q, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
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
		goto b
	}
	e = n + p
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y != d {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z == 0 {
		f = e
		goto c
	}
i:
	o = e + 12
	goto h
}
func Fn3202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, f, i, d, j, g, k, l, n, o int32
	_ = n
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	f = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	if d == 0 {
		g = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	g = 776
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	n = Fn5226(m, f, l, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn5396(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn332(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10148272
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	if e&65280 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
b:
	m.StepsLeft = b - 1
	k = Fn5217(m, f+-48, 0)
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
}
func Fn3215(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	m.StepsLeft = b - 1
	Fn3230(m, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if f&64 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(g)+20))
		*(*int64)(unsafe.Add(a, uint32(l0+h<<4+40))) = 0
	}
	m.StepsLeft = b
	return
}
func Fn3228(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var e, f, c, g, d, i, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if uint32(f) < 2 {
		} else {
			c = e + 4
			g = f<<2 + -4
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = *(*int32)(unsafe.Add(b, uint32(c)))
				if d&1 != 0 {
				} else {
					i = *(*int32)(unsafe.Add(b, uint32(d)+4))
					*(*int32)(unsafe.Add(b, uint32(d)+4)) = i | 256
				}
				h = g + -4
				if h != 0 {
					c = c + 4
					g = h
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
func Fn3231(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, h, e, i, j, c, k int32
	_, _ = i, j
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	d = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	g = Fn5417(m, f, d<<3)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	e = 1
	*(*int32)(unsafe.Add(a, _consts[101])) = d << (uint(e) % 32)
	i = 580
	*(*int32)(unsafe.Add(a, _consts[100])) = g
	j = 584
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = c + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	k = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(k+c<<2))) = l0
	m.StepsLeft = b
	return
}
func Fn3233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, h, i, c, d, j, f, k, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e)+104))
	i = *(*int32)(unsafe.Add(a, uint32(e)+100))
	c = i
	d = h * 24
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = b
	return g
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if j == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == l1-l0 {
		g = f
		goto c
	}
d:
	c = c + 24
	d = d + -24
	goto a
}
func Fn3240(m *base.Module, l0 int32) int32 {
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
			n = *(*int32)(unsafe.Add(a, _consts[103]))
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
					if p == 0 {
						break
					}
					q = *(*int32)(unsafe.Add(a, uint32(b)+48))
					*(*int32)(unsafe.Add(a, uint32(q)+32)) = i
					r = *(*int32)(unsafe.Add(a, uint32(b)+128))
					e = b + 48
					f = r
					h = e
					b = f
					continue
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
func Fn3250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, e, p, d, f, g, h, i, q, r, s, t int32
	var j int32
	_ = r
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3249(m, c)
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
		i = e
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
	if g == 0 {
		goto f
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
f:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	i = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if t != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	j = 3
	goto h
}
func Fn3296(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	m.StepsLeft = a - 1
	c = Fn5424(m, 1, 52)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5390(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+20)) = 1
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
		e = 0
		*(*int32)(unsafe.Add(b, _consts[104])) = e
		*(*int32)(unsafe.Add(b, _consts[105])) = c
		*(*int32)(unsafe.Add(b, _consts[106])) = c
		*(*int32)(unsafe.Add(b, uint32(c))) = d + 8
		*(*int32)(unsafe.Add(b, _consts[107])) = e
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3303(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		h = *(*int32)(unsafe.Add(a, _consts[108]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
		i = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
		*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn3324(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, n, f, o, p, q, g, h, i, r, d, s int32
	var t int32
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
		goto d
	}
	m.StepsLeft = b
	return
c:
	c = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l != 8 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = n
b:
	h = g
g:
	if h != 0 {
		goto h
	}
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8415937, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
a:
	h = 0
	goto g
f:
	if e != 0 {
		g = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p != 0 {
		g = 0
		goto b
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c = q
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn3335(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8522092, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn3336(m, l1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3352(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		g = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
		if g == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, _consts[111]))
			h = *(*int32)(unsafe.Add(a, _consts[112]))
			d = *(*int32)(unsafe.Add(a, _consts[110]))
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
	m.StepsLeft = b - 1
	Fn3419(m)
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
func Fn3355(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		g = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
		if g == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, _consts[114]))
			h = *(*int32)(unsafe.Add(a, _consts[115]))
			d = *(*int32)(unsafe.Add(a, _consts[113]))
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
	m.StepsLeft = b - 1
	Fn3419(m)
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
func Fn3363(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, e, n, c, f, g, o, h, i, j, k, p, q, r int32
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
	h = c
	i = c
	j = d
	k = c
c:
	m.StepsLeft = a - 1
	Fn3421(m, j, h, 0, i, k)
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
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	g = 9
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == g {
		goto d
	}
	h = 1
	i = 14
	j = g
	k = f
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn3370(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8463613, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn3369(m, l1, 1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, c, i, j int32
	var k int64
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d)+276))
	if f == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	e = d
d:
	m.StepsLeft = a - 1
	Fn3555(m, e, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = l1 + l2<<4
	m.StepsLeft = a - 1
	Fn5096(m, c+32)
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
c:
	e = l0
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn3412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, d, c, h, f, i, j, k, l int32
	_ = k
	e = *(*int32)(unsafe.Add(b, _consts[25]))
	g = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if !(uint32(l0) <= uint32(g)) {
		m.StepsLeft = a
		return -1
	}
	d = l0
	c = e + 48
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+9))))
	if h == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = i + 1
b:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn5241(m, j, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = d + -1
		c = c + 16
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn3415(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, i, j, k, l, g int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b != 10 {
		d = l0
		e = b
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d = c + 8
	e = h
b:
	f = e & 255
	switch f {
	case 0:
		g = 8464064
		goto a
	default:
	case 2:
		goto c
	case 3:
		goto d
	case 8:
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[116])))
	return l
a:
	return g
d:
	g = 8477836
	goto a
c:
	return 8481809
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	return k + 16
}
func Fn3417(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, b, f, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c != 10 {
		e = l0
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		e = d + 8
		b = g
	}
	f = b & 255
	if f != 0 {
		if f != 8 {
			k = *(*int32)(unsafe.Add(a, uint32(b&255<<2)+uint32(_consts[116])))
			return k
		}
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+16))
		j = *(*int32)(unsafe.Add(a, uint32(i)+4))
		return j + 16
	}
	return 8464064
}
func Fn3438(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e int32
	a = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	if a&2 == 0 {
		if a&1 == 0 {
			if a&268435456 == 0 {
				if l1 != 0 {
					e = 8416206
				} else {
					e = 8415985
				}
				return e
			}
			if l1 != 0 {
				d = 8461127
			} else {
				d = 8461071
			}
			return d
		}
		if l1 != 0 {
			c = 8495796
		} else {
			c = 8495726
		}
		return c
	}
	if l1 != 0 {
		b = 8406510
	} else {
		b = 8406502
	}
	return b
}
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, d, e, j, k, l, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(h)
a:
	m.StepsLeft = b - 1
	k = Fn3448(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = k
d:
	m.StepsLeft = b
	return f
b:
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	c = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j < e {
		f = e
		goto d
	}
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, e, f, h, i, j, k, l, c int32
	g = *(*int32)(unsafe.Add(b, _consts[25]))
	d = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e == 0 {
		goto a
	}
	f = 0
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if h < f {
		c = f
		goto b
	}
a:
	m.StepsLeft = a - 1
	i = Fn3445(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
e:
	c = 1
b:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	k = Fn3452(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto e
c:
	m.StepsLeft = a
	return 0
}
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c int32
	var i, d int64
	m.StepsLeft = b - 1
	e = Fn3537(m, l0, 0, l1, l4, l3, l5)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	if e == 0 {
		c = -1
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 48
		g = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l2)+32)) = g
		i = *(*int64)(unsafe.Add(a, uint32(l0)))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l2)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = i
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+36)) = d
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = d
		c = 0
	}
	m.StepsLeft = b
	return c
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, e, j int32
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if g&d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i + e
	*(*int32)(unsafe.Add(b, uint32(c))) = h + e
	m.StepsLeft = a - 1
	Fn5342(m, l2, 8514579, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, d, g, h, i, j, k, e, f, l, p, q, n, r int32
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	d = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g + 4
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	i = *(*int32)(unsafe.Add(b, _consts[117]))
	if h != i {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if j != 0 {
		goto d
	}
	n = 0
e:
	if n != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn3083(m, l0, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
f:
	d = d + -1
	goto a
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	k = j + 1
	e = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = k + -1
	l = 0
	if f == l {
		goto i
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	q = *(*int32)(unsafe.Add(b, uint32(p+e)))
	if q != i {
		k = f
		e = e + 4
		goto h
	}
i:
	n = base.B2i32(f != l)
	goto e
g:
	m.StepsLeft = a
	return
}
func Fn3537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	d = 11252760
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e == 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if f != 1 {
		goto a
	}
d:
	d = c + 32
	goto c
a:
	m.StepsLeft = a - 1
	g = Fn3535(m, l0, l1, c, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	i = Fn3534(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
e:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn3572(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, g, e, f int32
	d = 262144
	*(*int32)(unsafe.Add(a, _consts[118])) = d
	m.StepsLeft = b - 1
	c = Fn5405(m, d)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = c
	e = c + 262144
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	f = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, _consts[120])) = e
	*(*int32)(unsafe.Add(a, _consts[121])) = f
	m.StepsLeft = b
	return
}
func Fn3586(m *base.Module, l0 int32) {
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
	h = Fn4906(m, g, b+12, b+8, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = f + 16
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = j
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8427787, b)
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
func Fn3588(m *base.Module, l0 int32) {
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
	h = Fn4906(m, g, b+12, b+8, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = f + 16
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = j
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8428043, b)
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
func Fn3627(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[76]))
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+76))
	d = 2
	i = *(*int32)(unsafe.Add(b, uint32(h+int32(uint32(l0)>>(uint(d)%32))&1073741820+-12)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	Fn5343(m, d, 8523566, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3629(m *base.Module, l0 int32) {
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
	h = Fn4906(m, g, b+12, b+8, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = f + 16
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = j
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8493920, b)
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
func Fn3636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, c, i, e, j, k, l int32
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	g = Fn3635(m, l0, l1, l2, l3, d+12)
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
	e = i + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5094(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5072(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = *(*int32)(unsafe.Add(a, _consts[76]))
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
				*(*int32)(unsafe.Add(a, _consts[122])) = c
				*(*int32)(unsafe.Add(a, uint32(b))) = 11253092
			}
		}
	}
	return
}
func Fn3679(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5136(m, l0+f, g, l0+h)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn3681(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5136(m, l0+f, l0+g, h)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn3686(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 11252440
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k != 0 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn3627(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
c:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn5136(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return q + 28
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3695(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3694(m, l0, l1, d, c)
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
func Fn3696(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3694(m, l0, l1, d, c)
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
func Fn3697(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3694(m, l0, l1, d, c)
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
func Fn3700(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3699(m, l0, l1, d, c)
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
func Fn3701(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3699(m, l0, l1, d, c)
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
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3699(m, l0, l1, d, c)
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
func Fn3713(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3712(m, l0, l1, d, c)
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
func Fn3714(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3712(m, l0, l1, d, c)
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
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3716(m, l0, l1, d, c)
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
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3716(m, l0, l1, d, c)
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
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3720(m, l0, l1, d, c)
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
func Fn3722(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3720(m, l0, l1, d, c)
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
func Fn3724(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5133(m, l0+f, g, l0+h)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5133(m, l0+f, l0+g, h)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 11252440
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k != 0 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn3627(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
c:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn5133(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return q + 28
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, n, c, o, e, p, f, q, r, s int32
	_ = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g != 0 {
		d = l2
		goto c
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 11252440
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	j = Fn5143(m, l0+i, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if l&6 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, q)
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
a:
	m.StepsLeft = b
	return 0
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5139(m, l0+f, l0+g, h)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn3743(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 11252440
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k != 0 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn3627(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
c:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn5139(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return q + 28
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn3972(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g != 0 {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, d, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = 11252440
a:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
c:
	m.StepsLeft = a - 1
	Fn3969(m, l0+16, f, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 56
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn3978(m *base.Module, l0 int32, l1 int32) int32 {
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
	if h != 0 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	f = 11252440
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	m.StepsLeft = b - 1
	Fn3961(m, l0+g, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return n + 56
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	f = Fn3638(m, l0, l2, int32(uint32(e)>>31))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = 11252440
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h != 10 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn3639(m, i+24, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn3949(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn3630(m, l+24, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn3982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, f, k, c, g, h, i, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 12 {
		c = d
		g = e
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = k
	}
	if g&255 != 4 {
		m.StepsLeft = b - 1
		l = Fn3983(m, l0, l1)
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 1
	if h <= i {
		*(*int32)(unsafe.Add(a, uint32(c))) = i
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn3985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g != 4 {
		m.StepsLeft = a - 1
		h = Fn3986(m, l0, l1)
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
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + 1
	if d <= e {
		*(*int32)(unsafe.Add(b, uint32(c))) = e
	} else {
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(b, uint32(c))) = 4746794007248502784
	}
	m.StepsLeft = a
	return l1 + 28
}
func Fn3988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, f, k, c, g, h, i, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 12 {
		c = d
		g = e
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = k
	}
	if g&255 != 4 {
		m.StepsLeft = b - 1
		l = Fn3989(m, l0, l1)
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + -1
	if i < h {
		*(*int32)(unsafe.Add(a, uint32(c))) = i
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn3991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g != 4 {
		m.StepsLeft = a - 1
		h = Fn3992(m, l0, l1)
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
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + -1
	if e < d {
		*(*int32)(unsafe.Add(b, uint32(c))) = e
	} else {
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(b, uint32(c))) = -4476578029604175872
	}
	m.StepsLeft = a
	return l1 + 28
}
func Fn3996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, f, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 4 {
		m.StepsLeft = b - 1
		k = Fn3997(m, l0, l1)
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
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + 1
	if e <= f {
		*(*int32)(unsafe.Add(a, uint32(c))) = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn4000(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, f, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 4 {
		m.StepsLeft = b - 1
		k = Fn4001(m, l0, l1)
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
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + -1
	if f < e {
		*(*int32)(unsafe.Add(a, uint32(c))) = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4061(m, l0, l1)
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
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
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
	if d != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if h == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	f = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	n = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = b
	return n
c:
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, e, p, f, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if g == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	m.StepsLeft = b - 1
	k = Fn5240(m, j, c)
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
	Fn3615(m)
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
	f = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, q)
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
a:
	m.StepsLeft = b
	return 0
}
func Fn4102(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5240(m, g, c)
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
	Fn3615(m)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn4132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k, l, n int32
	_, _ = h, k
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if f&10 == 0 {
		goto b
	}
	c = 11252608
c:
	m.StepsLeft = a - 1
	k = Fn5248(m, c, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return n + 28
b:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+26)))
	if g&16 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn4836(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	c = j
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn4166(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4165(m, f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3414(m, f, l0+g)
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
	e = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, n)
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
func Fn4196(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4191(m, l0+f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4217(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4212(m, l0+f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4234(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4233(m, f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4236(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4233(m, l0+f, g, 1, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4238(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4233(m, l0+f, l0+g, 8, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4240(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4233(m, l0+f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4298(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4294(m, l0+f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4311(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4310(m, f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4314(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4310(m, l0+f, l0+g, 6, l1, l0)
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
	e = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return o + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, c, e, h, f, i, j, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g + -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(e) {
		f = d
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if h&64 == 0 {
		goto a
	}
	f = e
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+f<<4)+11)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k | -2147483648
c:
	return l1 + 28
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l & 2147483647
	goto c
}
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, e, i, j, k, l, n, o, p, q, r, c int32
	_, _, _ = f, j, p
	f = 336
	g = *(*int32)(unsafe.Add(a, _consts[123]))
	d = g + 1
	*(*int32)(unsafe.Add(a, _consts[123])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(d) < uint32(h) {
		c = l1
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = e
	i = *(*int32)(unsafe.Add(a, _consts[124]))
	if i == e {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = q + -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = r
a:
	m.StepsLeft = b
	return c + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4335(m *base.Module, l0 int32, l1 int32) int32 {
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
	if c != 0 {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	e = Fn4835(m, i, j, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(n+o))) = e
	f = e
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p))) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, e, n, f, g, o, h, i, j, p, q, r, s, k, d int32
	var t, u int32
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+n)+8)) = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if f != 10 {
		h = e
		i = f
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = o
c:
	j = i & 255
	switch j {
	case 0:
		k = 8464064
		goto b
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn3416(m, j)
	a = m.M
	b = m.StepsLeft
	d = s
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn5353(m, 8457689, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return u
b:
	d = k
	goto a
e:
	k = 8477836
	goto b
d:
	d = 8481809
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = r + 16
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn4389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, i, d, j, e, k, l, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3575(m, l2)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if i == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
b:
	m.StepsLeft = b
	return 0
}
func Fn4394(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(uint32(j)>>(uint(e<<(uint(f)%32)+6)%32))&f == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = l0 + n
		p = *(*int64)(unsafe.Add(a, uint32(g)))
		o = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(c))) = p
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	k = Fn4389(m, l0, l1, e, c)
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
func Fn4474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, j, k, h, i, l, g, n, o, c, d, p, q, r int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)+124))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(j+k<<2)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if l != 8 {
		c = i
		d = e
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(i)+16))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
		if n&16 != 0 {
			c = g
			d = e
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(f)+4))
			if o&16 != 0 {
				c = g
				d = e
			} else {
				c = g
				d = l0 + 16
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn3030(m, l0+p, h, q, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn4535(m *base.Module, l0 int32, l1 int32) int32 {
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
	if f&65280 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[25])) = i
	m.StepsLeft = b - 1
	Fn3236(m, c, 1)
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
func Fn4550(m *base.Module, l0 int32, l1 int32) int32 {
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
	if uint32(h) < 2 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if k != 1 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn3659(m, l0, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return f
b:
	f = l1 + 28
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn4554(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5156(m, l0+f, g, l0+h)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn4556(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5156(m, l0+f, l0+g, h)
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
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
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
func Fn4561(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 11252440
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k != 0 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn3627(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
c:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn5156(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return q + 28
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, x, y, n, c, f, z, o, p, g, q, d, e, A, r, B int32
	var C, s, h, t, i, j, D, u, E, F, v, G, w, H, I, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 6 {
		m.StepsLeft = b
		return l1 + 28
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f+(z|o)<<2)))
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
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A != o {
		goto a
	}
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != B {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn7207(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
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
		goto f
	}
	i = h
c:
	j = i
g:
	if j == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	u = l1 + D
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if E == 1 {
		w = u
		goto d
	}
	k = u
e:
	m.StepsLeft = b
	return k
d:
	m.StepsLeft = b - 1
	H = Fn3659(m, l0, w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto i
	}
	k = H
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = l1 + F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if G != 1 {
		k = v
		goto e
	}
	w = v
	goto d
b:
	j = 0
	goto g
i:
	m.StepsLeft = b
	return 0
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, r, g, h, i, s, t, u int32
	var v, j, d, w int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3619(m, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	if q != 0 {
		goto f
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e != 10 {
		g = l0
		h = e
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = r
g:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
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
	v = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = v
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn5353(m, 8457128, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = j
	goto b
i:
	j = 8477836
	goto c
h:
	d = 8481809
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = u + 16
	goto b
}
func Fn4629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if !(uint32(g) < 2) {
		m.StepsLeft = a
		return l1 + 28
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	switch i & 3 {
	case 0:
		c = 1
		goto a
	case 1:
		goto b
	default:
	}
	c = 3
a:
	*(*int32)(unsafe.Add(b, uint32(l0+h)+8)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if j != 1 {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn3659(m, l0, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	e = k
c:
	m.StepsLeft = a
	return e
b:
	c = 2
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn4630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f)+8)))
	if !(uint32(g) < 2) {
		m.StepsLeft = a
		return l1 + 28
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	switch i & 3 {
	case 0:
		c = 1
		goto a
	case 1:
		goto b
	default:
	}
	c = 3
a:
	*(*int32)(unsafe.Add(b, uint32(l0+h)+8)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if j != 1 {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn3659(m, l0, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	e = k
c:
	m.StepsLeft = a
	return e
b:
	c = 2
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn4646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, k, l, x, c, f, y, n, o, g, p, d, e, z int32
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
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	l = *(*int32)(unsafe.Add(a, _consts[126]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f+(y|n)<<2)))
	if o == -1 {
		goto b
	}
	g = f + o
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == c {
		i = g
		goto c
	}
	d = g
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z != n {
		goto a
	}
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != A {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn7207(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		i = d
		goto c
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == -1 {
		goto b
	}
	h = f + r
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != c {
		d = h
		e = s
		goto g
	}
	i = h
c:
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
b:
	t = 0
	goto h
i:
	j = 1
	goto j
}
func Fn4651(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn4656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d + c
	if base.B2i32(c < 0) == base.B2i32(e < d) {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	} else {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d + c
	if base.B2i32(c < 0) == base.B2i32(e < d) {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	} else {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	e = d - c
	if base.B2i32(0 < c) == base.B2i32(e < d) {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	} else {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d - c
	if base.B2i32(0 < c) == base.B2i32(e < d) {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	} else {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d - c
	if base.B2i32(0 < c) == base.B2i32(e < d) {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	} else {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4671(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.I32_wrap_i64(int64(uint64(g)>>32)) == e>>31 {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	} else {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d))
		f = 5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4672(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.I32_wrap_i64(int64(uint64(g)>>32)) == e>>31 {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	} else {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d))
		f = 5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4754(m *base.Module, l0 int32, l1 int32) int32 {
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
	if d <= e {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	}
	return l1 + 28
}
func Fn4756(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = d + -1
	if e < d {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	}
	return l1 + 28
}
func Fn4769(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e&65280 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	}
	return l1 + 28
}
func Fn4770(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(uint32(g)>>(uint(h<<1+6)%32))&3 == 0 {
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
	m.StepsLeft = b - 1
	i = Fn4081(m, l0, l1)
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
func Fn4773(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(uint32(j)>>(uint(e<<(uint(f)%32)+6)%32))&f == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = *(*int64)(unsafe.Add(a, uint32(g)))
		n = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(c))) = o
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	k = Fn4389(m, l0, l1, e, c)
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
func Fn4777(m *base.Module, l0 int32) {
	a := m.M
	var p, h, q, i, r, s, t, u, v, j, w, b, x, y, e, z int32
	var A, d, B, C, f, D, k, l, E, F, G, H, n, g, o, I int32
	var c, J int32
	var K int64
	p = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[127]))))
	i = *(*int32)(unsafe.Add(a, _consts[128]))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i+h<<2)+2)))
	if r&128 == p {
	} else {
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		if uint32(t) <= uint32(s) {
		} else {
			u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
			*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(v)
			*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(u)
			K = *(*int64)(unsafe.Add(a, uint32(l0)+4))
			*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(K, int64(32))
		}
	}
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[129]))
	b = *(*int32)(unsafe.Add(a, uint32(i+q<<2)))
	if b&65536 == j {
		e = j
	} else {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[130])))
		e = y
	}
	if b&131072 == 0 {
		d = e
	} else {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		A = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[130])))
		d = A + e*5
	}
	if uint32(b) < 262144 {
		c = d
	} else {
		if b&524288 == 0 {
			if b&1048576 == 0 {
				if b&262144 == 0 {
					if b&16777216 == 0 {
						if b&2097152 == 0 {
							if b&33554432 == 0 {
								c = d
							} else {
								I = *(*int32)(unsafe.Add(a, _consts[27]))
								c = d<<1 | base.B2i32(I != -1)
							}
						} else {
							g = d * 3
							o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
							if o == 34 {
								c = g + 2
							} else {
								if o != 18 {
									c = g
								} else {
									c = g + 1
								}
							}
						}
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						n = 1
						c = H&n | d<<(uint(n)%32)
					}
				} else {
					F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
					G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[130])))
					c = G + d*5
				}
			} else {
				E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				c = d<<1 | base.B2i32(uint32(E) < 13)
			}
		} else {
			B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
			C = 0
			f = d<<1 | base.B2i32(B != C)
			D = *(*int32)(unsafe.Add(a, _consts[27]))
			if D != -1 {
				k = f + 2
			} else {
				k = f
			}
			if int32(uint32(b&33554432)>>25) != 0 {
				l = k
			} else {
				l = f
			}
			c = l
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+(c+b&65535)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	return
}
func Fn4793(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, c, n, e, o, f, p, g, q, h, i, r int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 12 {
		d = l0
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = k
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if l == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 26 {
		h = c
		i = f
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if p&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = g
	i = q
e:
	if i&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, h)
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
func Fn4804(m *base.Module) int32 {
	a := m.M
	var d, c, g, l, e, n, h, o, p, q, r, b, s, i, j, k int32
	var t, f int32
	d = 0
	c = *(*int32)(unsafe.Add(a, _consts[25]))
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
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	b = r
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s + -1 {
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
	j = 8456567
f:
	return j
e:
	j = i + 16
	goto f
}
func Fn4808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(l1) {
		c = b
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 2 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if f&4 == 0 {
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(g+l1<<4+-16)))
	return h + 16
a:
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, uint32(i+l1<<4+-16)))
	c = j
	goto a
}
func Fn4810(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, c, d, h, i, g int32
	e = *(*int32)(unsafe.Add(b, _consts[132]))
	if e != 0 {
		g = e
		goto a
	}
	f = 11252760
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return g
b:
	i = *(*int32)(unsafe.Add(b, uint32(d)+100))
	g = i
	goto a
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h != 1 {
		goto b
	}
e:
	f = c + 32
	goto c
	goto b
}
func Fn4819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h int32
	var i, j int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = c - 1
	Fn4818(m, l0, l1, g, l2, 2, b, 0)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4824(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, g, h, e, i, j, k, f int32
	b = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if g != 8 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = h
b:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
d:
	if d != 0 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		f = 0
		goto b
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b = k
	goto c
}
func Fn4860(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, t, u, h, c, v, o, i, j, d, p, k, l, n, e, q int32
	var f, g, w, r int32
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	u = *(*int32)(unsafe.Add(a, _consts[134]))
	h = t << 4
	c = u
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		r = s
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if v == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if i == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 0 {
		f = j
		g = d
		goto b
	}
	if d != j&255 {
		f = j
		g = d
		goto b
	}
	p = 1
	k = l0 + p
	l = i + p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if e == 0 {
		f = n
		g = e
		goto b
	}
	q = 1
	if e == n&255 {
		k = k + q
		l = l + q
		goto e
	}
	f = n
	g = e
b:
	if g-f&255 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+16))
	r = w
d:
	m.StepsLeft = b
	return r
a:
	h = h + -16
	c = c + 16
	goto c
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h int32
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn7236(m, 20)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = -1
	*(*int64)(unsafe.Add(b, uint32(d))) = 657129996289
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	f = Fn5226(m, 11252860, l0, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	m.G0 = c + 16
	m.StepsLeft = a
	return h
}
func Fn4871(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[135]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[135])) = 0
b:
	d = *(*int32)(unsafe.Add(b, _consts[136]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5251(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	Fn5411(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[136])) = 0
c:
	base.MemoryCopy(m, int32(11252160), l0, int32(56))
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4874(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	e = 0
	*(*uint8)(unsafe.Add(b, _consts[137])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4875(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[138]))
	if c == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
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
	*(*int32)(unsafe.Add(b, _consts[138])) = 0
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4876(m *base.Module) {
	a := m.M
	var c, d, e, b int32
	_, _, _ = c, d, e
	c = 11252060
	*(*int32)(unsafe.Add(a, _consts[139])) = 0
	*(*int64)(unsafe.Add(a, _consts[140])) = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = 12
	d = 11252352
	*(*int32)(unsafe.Add(a, _consts[142])) = 0
	*(*int64)(unsafe.Add(a, _consts[143])) = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = 28
	e = 11252420
	*(*int32)(unsafe.Add(a, _consts[145])) = 0
	*(*int64)(unsafe.Add(a, _consts[146])) = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = 4
	*(*int64)(unsafe.Add(a, _consts[148])) = 0
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	return
}
func Fn4879(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, _consts[153]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	*(*int32)(unsafe.Add(b, _consts[153])) = l0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn4891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f, g int32
	_ = f
	if l1&64 == 0 {
		goto b
	}
	b = 8415660
a:
	d = 0
	e = *(*int32)(unsafe.Add(c, _consts[154]))
	m.StepsLeft = a - 1
	f = Fn3385(m, e, b, d)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	if l1&32 != 0 {
		b = 8415715
		goto a
	}
	if l0&l1&65536 == 0 {
		m.StepsLeft = a
		return l1 | l0
	}
	b = 8500357
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn4893(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, b, g, h int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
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
func Fn4911(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_ = g
	d = m.G0
	c = d - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(b, _consts[155])))
	if e != 1 {
	} else {
		f = 0
		*(*uint8)(unsafe.Add(b, _consts[155])) = uint8(f)
		g = 24
		h = *(*int32)(unsafe.Add(b, _consts[31]))
		*(*int32)(unsafe.Add(b, _consts[31])) = h + 1
	}
	m.StepsLeft = a - 1
	i = Fn501(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return i
}
func Fn4915(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = 1
	c = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+24)))
	if uint32(c+-16) < 6 {
		a = b
		goto a
	}
	d = c + -122
	if 26 < uint32(d) {
		goto b
	}
	if int32(1)<<(uint(d)%32)&67174403 != 0 {
		a = b
		goto a
	}
b:
	if uint32(c+-114) < 2 {
		a = b
		goto a
	}
	switch c + -194 {
	case 0, 2:
		a = b
		goto a
	case 1:
		goto c
	default:
	}
	if c == 48 {
		a = b
		goto a
	}
	if c == 154 {
		a = b
		goto a
	}
	if c == 180 {
		a = b
		goto a
	}
	if c == 189 {
		a = b
		goto a
	}
c:
	a = 0
a:
	return a
}
func Fn4919(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, i, j, g, k, h, d, l int32
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e + 1
	f = *(*int32)(unsafe.Add(a, _consts[156]))
	if uint32(f) <= uint32(e) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = i
b:
	d = h + e*28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967295
	l = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	m.StepsLeft = b
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[156])) = f << 2
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	g = Fn5417(m, j, f*112)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
		h = g
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn4921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e != d {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[8]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+120))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = j + k<<4
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		o = *(*int64)(unsafe.Add(a, uint32(f)+4))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
		g = l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	return
}
func Fn4952(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, l, u, v, g, h, w, n, i, o, d, e, x, p int32
	var y, z, q, j, r, k, f, A, B, C int32
	_, _ = u, B
	s = m.G0
	c = s - 16
	m.G0 = c
	t = 11252240
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		g = l
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = v
d:
	h = *(*int32)(unsafe.Add(a, _consts[157]))
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	n = *(*int32)(unsafe.Add(a, uint32(h+(w|g)<<2)))
	if n == -1 {
		goto b
	}
	i = h + n
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if o == l0 {
		k = i
		goto c
	}
	d = i
	e = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x != g {
		goto a
	}
	if e == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != y {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn7207(m, e+16, l0+16, p)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		k = d
		goto c
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == -1 {
		goto b
	}
	j = h + q
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r != l0 {
		d = j
		e = r
		goto e
	}
	k = j
c:
	f = k
f:
	if f == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A | l1
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	B = Fn5228(m, t, l0, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	goto h
b:
	f = 0
	goto f
i:
	m.StepsLeft = b
	return
}
func Fn4953(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g != 0 {
		goto b
	}
	e = 0
c:
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = d + 16
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8500625, c)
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
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	m.StepsLeft = a - 1
	l = Fn5006(m, d, k)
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
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn4907(m, h)
	b = m.M
	a = m.StepsLeft
	e = i
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn4961(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, t, e, u, v, w, f, x, g, h, y, n, i, j, k, o int32
	var p, q, r, s, l, c int32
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
	w = 0
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	g = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if f != g {
		goto c
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != y {
		c = w
		goto a
	}
	n = 16
	i = 0
	if h == i {
		l = i
		goto b
	}
	j = f + n
	k = g + n
	o = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p != q {
		goto e
	}
	r = 1
	s = o + -1
	if s != 0 {
		j = j + r
		k = k + r
		o = s
		goto d
	}
	l = i
b:
	c = base.B2i32(l == 0)
	goto a
e:
	l = p - q
	goto b
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, h, g, f, i, j, k, l int32
	if l2 == 3 {
		goto a
	}
	if l2&3 == 0 {
		goto a
	}
	d = 1
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if uint32(e+-768) < 3 {
		c = d
		goto b
	}
	if e == 516 {
		c = d
		goto b
	}
	if e == 551 {
		c = d
		goto b
	}
	c = 0
b:
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if h != 4 {
		goto d
	}
	g = 0
	m.StepsLeft = a - 1
	f = Fn4918(m, g, 156, l0, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = 4
	*(*uint8)(unsafe.Add(b, uint32(f)+27)) = uint8(j)
	k = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = k
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8397825, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return
}
func Fn4993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e != d {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[8]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+120))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = j + k<<4
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		o = *(*int64)(unsafe.Add(a, uint32(f)+4))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
		g = l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	return
}
func Fn4994(m *base.Module, l0 int32) {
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
	Fn4960(m, b+8, f)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	switch h + -1 {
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
	Fn4987(m, b+8)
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
	i = Fn4918(m, d, 70, b+8, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(i)+16)) = 4
	goto b
}
func Fn4995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, e, f, g, j, b int32
	h = *(*int32)(unsafe.Add(c, _consts[159]))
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
	if g != l0 {
		goto d
	}
	b = 0
a:
	m.StepsLeft = a
	return b
d:
	if g != 0 {
		goto e
	}
	if l1 == 0 {
		b = d
		goto a
	}
b:
	e = e + -1
	f = f + 4
	goto c
e:
	j = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
	if j != 538 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, d, r, i, j, k, e, f, g, s, t, l, n, o, h int32
	var p, u, v int32
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if d != r {
		goto b
	}
	i = 16
	j = l1 + i
	k = l3 + i
	if j != k {
		goto c
	}
	h = 0
a:
	if h == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
b:
	p = 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2 + p
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1 + p
	u = *(*int32)(unsafe.Add(b, uint32((l0+-1)&65535<<2)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8481598, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = j
	f = k
	g = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	l = 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[2]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[2]))))
	if n == o {
		e = e + l
		f = f + l
		g = g + -1
		goto e
	}
	h = n - o
	goto a
f:
	h = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, l, e, f int32
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if h != 1 {
		f = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn4960(m, c+8, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	k = Fn4976(m, l0, 123, c+8, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l2 == 18 {
		goto c
	}
	e = int32(1) << (uint(l2) % 32)
d:
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = e
	f = d
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	e = 12
	goto d
}
func Fn5069(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, i, n, e, o, j, p, c, f, q int32
	var d, g, r, s, k int64
	h = l0
	l = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(h)
	if h == l {
		goto a
	}
	if i&1 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[162]))
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn5420(m, 65536)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, _consts[162])) = e
	*(*int64)(unsafe.Add(a, _consts[163])) = 70368744187665
	p = m.G0
	c = p - 16
	m.G0 = c
	if e == j {
		goto c
	}
	f = 0
	d = 0
	*(*int64)(unsafe.Add(a, _consts[164])) = d
	*(*int64)(unsafe.Add(a, _consts[165])) = d
	*(*int64)(unsafe.Add(a, _consts[166])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[167])) = d
	*(*int64)(unsafe.Add(a, _consts[168])) = d
	*(*int64)(unsafe.Add(a, _consts[169])) = d
	*(*int32)(unsafe.Add(a, _consts[170])) = 1
	*(*int32)(unsafe.Add(a, _consts[171])) = f
	*(*int32)(unsafe.Add(a, _consts[172])) = f
	*(*uint8)(unsafe.Add(a, _consts[173])) = uint8(f)
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	q = Fn6932(m, 10413948, c)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	s = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	if q != 0 {
		goto d
	}
	k = r*1000000000 + s
e:
	*(*int64)(unsafe.Add(a, _consts[174])) = k
	m.G0 = c + 16
a:
	m.StepsLeft = b
	return i & 1
b:
	m.StepsLeft = b
	return 0
d:
	k = g
	goto e
}
func Fn5076(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var h, c, i, d, f, j, e, k, l, g, n, o int32
	_ = k
	h = *(*int32)(unsafe.Add(a, _consts[162]))
	c = h + l1<<2
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == i&-4 {
		e = c
	} else {
		d = c
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = d + 2097152
			j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
			if l0 != j&-4 {
				d = f
				continue
			}
			break
			break
		}
		e = f
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[166]))
	g = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = l<<(uint(g)%32) | 1
	n = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = n + -1
	o = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[166])) = (e - o) >> (uint(g) % 32)
	m.StepsLeft = b
	return
}
func Fn5085(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, h, c, i, j, k, l, n int32
	e = m.G0
	d = e - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(b, _consts[176]))
	m.StepsLeft = a - 1
	g = Fn3473(m, d, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = 11158048
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = 48
	i = 0
	*(*int32)(unsafe.Add(b, _consts[177])) = c
	m.StepsLeft = a - 1
	j = Fn3276(m, c, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		m.G0 = d + 16
		m.StepsLeft = a
		return c
	}
	m.StepsLeft = a - 1
	Fn5092(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	Fn5091(m)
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
	return 0
}
func Fn5098(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, c, j, e, k, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 10 {
		goto b
	}
	if d != 1 {
		goto b
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
a:
	return
b:
	f = d
	g = b
	goto c
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, h, i, s, j, d, k, t, u, v, w, e, l, n int32
	var x, o, f, p, y, z, A, B, g, C int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	if r != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 10 {
		j = l1
		d = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	d = s
d:
	k = d & 255
	if k != 0 {
		goto e
	}
	e = 8464064
a:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l != 10 {
		o = l2
		f = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	f = x
f:
	p = f & 255
	if p != 0 {
		goto g
	}
	g = 8464064
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5353(m, 8430132, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	if k == 8 {
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+16))
		v = *(*int32)(unsafe.Add(a, uint32(u)+4))
		e = v + 16
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn3416(m, d&255)
	a = m.M
	b = m.StepsLeft
	e = w
	goto a
g:
	if p == 8 {
		y = *(*int32)(unsafe.Add(a, uint32(o)))
		z = *(*int32)(unsafe.Add(a, uint32(y)+16))
		A = *(*int32)(unsafe.Add(a, uint32(z)+4))
		g = A + 16
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn3416(m, f&255)
	a = m.M
	b = m.StepsLeft
	g = B
	goto b
h:
	m.StepsLeft = b
	return
}
func Fn5141(m *base.Module, l0 int32) int32 {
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
	if i != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	e = base.B2i32(k == 3)
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
b:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n + 16
	m.StepsLeft = a - 1
	Fn5342(m, 4096, 8463391, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, f, c, d, e, k, l, g, h, i int32
	if l0 == l2 {
		m.StepsLeft = a
		return 0
	}
	j = base.B2i32(uint32(l1) < uint32(l3))
	if uint32(l1) < uint32(l3) {
		goto a
	}
	f = l3
b:
	c = l0
	d = l2
	e = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[2]))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[2]))))
	if h == i {
		c = c + g
		d = d + g
		e = e + -1
		goto c
	}
	m.StepsLeft = a
	return h - i
a:
	f = l1
	goto b
d:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - j
}
func Fn5165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, e, k, f, g, l, h, n, o int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i != 10 {
		c = l0
	} else {
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = j + 8
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if d != 10 {
		f = l1
		g = d
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l1)))
		k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		f = e + 8
		g = k
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	h = g & 255
	if l == h {
		if 4 <= uint32(h) {
			m.StepsLeft = a - 1
			n = Fn5164(m, c, f)
			b = m.M
			a = m.StepsLeft
			o = m.ExcPending
			if o != 0 {
				m.StepsLeft = a
				return 0
			}
			m.StepsLeft = a
			return n ^ 1
		}
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn5173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, g, h, e, f, i, j, o, p, k, c, l, d int32
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if n&1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
b:
	k = l0
d:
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
		goto d
	}
	d = l
	goto a
c:
	h = g + 1
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h + -1
	i = 0
	j = base.B2i32(f != i)
	if f == i {
		d = j
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	p = *(*int32)(unsafe.Add(b, uint32(o+e)))
	if p != l1 {
		h = f
		e = e + 4
		goto e
	}
	d = j
	goto a
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	s := m.M
	var c, d, e, f, g, i, j, k, l, n, b, h, o, p, q, r int32
	if l0 == l2 {
		m.StepsLeft = a
		return 0
	}
	if uint32(l1) < uint32(l3) {
		goto b
	}
	c = l3
c:
	if uint32(l4) < uint32(c) {
		goto d
	}
	d = c
e:
	e = 0
	if d == e {
		b = e
		goto a
	}
	f = l0
	g = l2
	i = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(s, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(s, uint32(g))))
	if j != k {
		goto g
	}
	l = 1
	n = i + -1
	if n != 0 {
		f = f + l
		g = g + l
		i = n
		goto f
	}
	b = e
a:
	if b != 0 {
		r = b
		goto h
	}
	if uint32(l4) < uint32(l3) {
		goto i
	}
	h = l3
j:
	if uint32(l1) < uint32(h) {
		goto k
	}
	o = 1
l:
	if uint32(l4) < uint32(l1) {
		goto m
	}
	p = l1
n:
	if p == h {
		goto o
	}
	q = o
p:
	r = q
h:
	m.StepsLeft = a
	return r
b:
	c = l1
	goto c
d:
	d = l4
	goto e
g:
	b = j - k
	goto a
i:
	h = l4
	goto j
k:
	o = -1
	goto l
m:
	p = l4
	goto n
o:
	q = 0
	goto p
}
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var l, i, b, c, d, e, f, j, g, h int32
	if l0 == l2 {
		m.StepsLeft = a
		return 0
	}
	l = base.B2i32(uint32(l1) < uint32(l3))
	if uint32(l1) < uint32(l3) {
		goto a
	}
	i = l3
b:
	b = l0
	c = l2
	d = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(k, uint32(b))))
	f = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
	j = 1
	if uint32(e+-65) < 26 {
		goto e
	}
	g = e
f:
	if uint32(f+-65) < 26 {
		goto g
	}
	h = f
h:
	if g == h {
		b = b + j
		c = c + j
		d = d + -1
		goto c
	}
	m.StepsLeft = a
	return g - h
a:
	i = l1
	goto b
d:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - l
e:
	g = e | 32
	goto f
g:
	h = f | 32
	goto h
}
func Fn5197(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5184(m, l1, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o != 0 {
		f = o
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn5285(m, c)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = y
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(b, uint32(g+(z|f)<<2)))
	if p == -1 {
		goto d
	}
	h = g + p
	q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if q == c {
		j = h
		goto e
	}
	d = h
	e = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if A != f {
		goto b
	}
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != B {
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn7207(m, e+16, c+16, r)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		j = d
		goto e
	}
b:
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if s == -1 {
		goto d
	}
	i = g + s
	t = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if t != c {
		d = i
		e = t
		goto g
	}
	j = i
e:
	k = j
h:
	if k == 0 {
		l = n
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(k)))
	l = D
i:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	v = E + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto a
	}
	if u&128 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
c:
	m.StepsLeft = a
	return 0
d:
	k = 0
	goto h
a:
	m.StepsLeft = a
	return l
j:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn5205(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, k, l, d, n, o, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn5420(m, c<<4|8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
b:
	n = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = d - o<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(e+-8))) = -1
	m.StepsLeft = a
	return
c:
	if c != 8 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5399(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	k = Fn5415(m, c<<4|8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn5209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var j, k, l, e, a, d, n, f, g, h, i int32
	j = *(*int32)(unsafe.Add(c, _consts[24]))
	k = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(c, _consts[23]))
	e = j * 12
	a = k
	d = l
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 0 {
			break
		}
		n = *(*int32)(unsafe.Add(c, uint32(d)))
		if n != l0 {
			i = a
		} else {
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
		}
		e = e + -12
		a = i
		d = d + 12
		continue
		break
	}
	m.StepsLeft = b
	return a
}
func Fn5210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var f, g, d, c, h, e, i int32
	f = *(*int32)(unsafe.Add(b, _consts[24]))
	g = *(*int32)(unsafe.Add(b, _consts[23]))
	d = f * 12
	c = g
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		if h != l0 {
		} else {
			e = c + 4
			i = *(*int32)(unsafe.Add(b, uint32(e)))
			if i != l1 {
			} else {
				*(*int32)(unsafe.Add(b, uint32(e))) = l2
			}
		}
		d = d + -12
		c = c + 12
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5274(m *base.Module, l0 int32, l1 int32) {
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
func Fn5300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, g, f, e, h int32
	d = l3 + l1
	m.StepsLeft = a - 1
	b = Fn5415(m, d&-8+24)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	e = b + 16
	if l1 == f {
	} else {
		base.MemoryCopy(m, e, l0, l1)
	}
	if l3 == 0 {
	} else {
		base.MemoryCopy(m, e+l1, l2, l3)
	}
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(e+d))) = uint8(h)
	m.StepsLeft = a
	return b
}
func Fn5305(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, e, c, l, n, o, d int32
	_, _, _ = h, j, k
	f = 0
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	if g != -1 {
		d = f
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[179]))
	if 5 < i {
		c = -1
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn2989(m, 8440465, 8488618, 11249496, 4)
	b = m.M
	a = m.StepsLeft
	k = 0
	e = *(*int32)(unsafe.Add(b, _consts[179]))
	*(*int32)(unsafe.Add(b, _consts[179])) = e + 1
	c = e
c:
	*(*int32)(unsafe.Add(b, _consts[178])) = c
	if c < 0 {
		d = -1
		goto b
	}
	m.StepsLeft = a - 1
	Fn5199(m, 11254932, 524, 0, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5306(m, 10171104, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5306(m, 10171120, 523)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
func Fn5316(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5317(m, b+8, l0, l1)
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
func Fn5326(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, d int32
	e = 0
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[180])) = uint8(f)
	c = *(*int32)(unsafe.Add(b, _consts[181]))
	if c == e {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, _consts[181])) = g
	m.StepsLeft = a - 1
	h = m.T0[c].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		d = -1
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[182]))
	*(*int32)(unsafe.Add(b, _consts[183])) = j
	m.StepsLeft = a - 1
	Fn5089(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn5330(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, _consts[184]))
	if d != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7045(m, -1)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[185])) = uint8(f)
	c = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = c
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[152])) = c
	g = 1
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(g)
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	h = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	Fn6904(m, h, -1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
}
func Fn5332(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, e, q, r, s, t, g, h, i, u, v, w, j int32
	var k int32
	var d, f, x, y, l int64
	_ = t
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[162]))
	if p == n {
		goto d
	}
	e = 0
	d = 0
	*(*int64)(unsafe.Add(a, _consts[164])) = d
	*(*int64)(unsafe.Add(a, _consts[165])) = d
	*(*int64)(unsafe.Add(a, _consts[166])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[167])) = d
	*(*int64)(unsafe.Add(a, _consts[168])) = d
	*(*int64)(unsafe.Add(a, _consts[169])) = d
	*(*int32)(unsafe.Add(a, _consts[170])) = 1
	*(*int32)(unsafe.Add(a, _consts[171])) = e
	*(*int32)(unsafe.Add(a, _consts[172])) = e
	*(*uint8)(unsafe.Add(a, _consts[173])) = uint8(e)
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	q = Fn6932(m, 10413948, c)
	a = m.M
	b = m.StepsLeft
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	y = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	if q != 0 {
		goto e
	}
	l = x*1000000000 + y
f:
	*(*int64)(unsafe.Add(a, _consts[174])) = l
	m.G0 = c + 16
	m.StepsLeft = b - 1
	Fn4877(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4790(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 88
	*(*int64)(unsafe.Add(a, _consts[188])) = 0
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[189])) = uint8(g)
	m.StepsLeft = b - 1
	Fn91(m, 11164580, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn91(m, 11164616, 8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn312(m, 11164596)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, _consts[190])) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[182]))
	if h == 0 {
		goto b
	}
	i = h << 2
	if i == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[191]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[192]))
	base.MemoryFill(m, u+w<<2, v, i)
b:
	j = *(*int32)(unsafe.Add(a, _consts[193]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[194]))
	if k == 0 {
		goto c
	}
	base.MemoryFill(m, j, int32(0), k)
c:
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	m.StepsLeft = b
	return
e:
	l = f
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn5353(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k, l, n int32
	_, _ = g, k
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	g = Fn5311(m, c+8, d, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[195]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	k = Fn3385(m, j, e, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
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
func Fn5354(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k, l, n int32
	_, _ = g, k
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	g = Fn5311(m, c+8, d, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[196]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	k = Fn3385(m, j, e, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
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
func Fn5355(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k, l, n int32
	_, _ = g, k
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	g = Fn5311(m, c+8, d, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[197]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	k = Fn3385(m, j, e, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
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
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, e, f, i int32
	d = l3 + l2
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn193(m, l1, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = -3
	if uint32(e) < uint32(l5+e) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f == c {
		goto a
	}
	if f < 0 {
		goto c
	}
	if -1 < c {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8468072, 0)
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
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a
	return 0
}
func Fn5385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, e, h, c, i, j int32
	d = l1 & 2097151
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5386(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
b:
	e = l1 & -2097152
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h != l0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(e|int32(uint32(d)>>10)&2044)+416))
	if -1 < c {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c&31<<2)+uint32(_consts[198])))
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5368(m, 8501855)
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
	m.StepsLeft = a
	return c << 12 & 4190208
}
func Fn5405(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, e, n, o, p, d, f, g int32
	h = 0
	c = *(*int32)(unsafe.Add(b, _consts[199]))
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i == h {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+200))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
b:
	e = l0 + 4095
	m.StepsLeft = a - 1
	n = Fn5406(m, c, int32(uint32(e)>>12))
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = p + e&-4096
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) < uint32(f) {
		goto c
	}
	g = d
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	g = f
	goto d
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h int32
	var d int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0) + base.I64_extend_i32_u(l2)
	if uint64(d) < 4294967296 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a - 1
	g = Fn5415(m, base.I32_wrap_i64(d))
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return g
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h int32
	var d int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(l3)
	if uint64(d) < 4294967296 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a - 1
	g = Fn5417(m, l0, base.I32_wrap_i64(d))
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return g
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h int32
	var d int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(l3)
	if uint64(d) < 4294967296 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a - 1
	g = Fn5423(m, l0, base.I32_wrap_i64(d))
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return g
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, e, h, i int32
	var f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	f = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(f)>>32)) != 0 {
		goto b
	}
	d = base.I32_wrap_i64(f)
	m.StepsLeft = a - 1
	e = Fn5415(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), d)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5425(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, A, f, B, g, C, o, h, D, j, c, p, q, r, s int32
	var k, t, u, v, l, w, x, E, d, n, i, y, F, G int32
	z = m.G0
	e = z - 16
	m.G0 = e
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A != 0 {
		goto d
	}
	n = l0 - l0
e:
	i = n + 1
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	y = Fn5415(m, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if i == 0 {
		goto g
	}
	base.MemoryCopy(m, y, l0, i)
g:
	m.G0 = e + 16
	m.StepsLeft = a
	return y
f:
	*(*int32)(unsafe.Add(b, uint32(e))) = n
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8562411, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = d - l0
	goto e
a:
	p = c + -5
	q = c + -4
h:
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
		goto h
	}
	v = s
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if E != 0 {
		v = x
		l = l + w
		goto i
	}
	d = x
	goto b
d:
	f = l0 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if B == 0 {
		d = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		d = g
		goto b
	}
	o = 3
	h = l0 + o
	if h&o == 0 {
		c = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		d = h
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		d = j
		goto b
	}
	c = j
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn5426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, d, g, h, i int32
	f = m.G0
	b = f - 16
	m.G0 = b
	e = l1 + 1
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5415(m, e)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, l1)
c:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(d+l1))) = uint8(h)
	m.G0 = b + 16
	m.StepsLeft = a
	return d
b:
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8562411, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, h, i, j, k, f, d, l int32
	c = *(*int32)(unsafe.Add(b, _consts[199]))
	m.StepsLeft = a - 1
	e = Fn5384(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+224)))
	m.StepsLeft = a - 1
	i = Fn5385(m, c, l0-h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+224)))
	f = i - k<<1
	if uint32(f) < uint32(l1) {
		goto c
	}
	d = l1
d:
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, e, l0, d)
e:
	m.StepsLeft = a - 1
	Fn5441(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	d = f
	goto d
}
func Fn5444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, e, h, i int32
	var f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	f = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(f)>>32)) != 0 {
		goto b
	}
	d = base.I32_wrap_i64(f)
	m.StepsLeft = a - 1
	e = Fn5420(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), d)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5447(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, e, i, j, k, l int32
	f = (l1 + 4112) & -4096
	g = f + -17
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto b
	}
	h = 239
	if uint32(h) < uint32(l1) {
		goto c
	}
	d = h
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	m.StepsLeft = a - 1
	e = Fn5415(m, d&-24+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn5418(m, c, f, j+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
c:
	d = g
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn5460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	var i int64
	if l1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn7236(m, l0)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 2735
	*(*int32)(unsafe.Add(b, uint32(c))) = 2736
	m.StepsLeft = a
	return c
a:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(d))) = i
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a
	return 0
}
func Fn5496(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, e, g, h, i, j, k, l, n int32
	if l0 == 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	if f&4 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+1088))
	if d == 0 {
		goto a
	}
	e = d + -1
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
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn5514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, h, f, j, i, k, l int32
	_ = l
	c = l5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		if d == -1 {
			break
		}
		g = d
		e = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = g + 1
			f = e + 4
			j = *(*int32)(unsafe.Add(b, uint32(f)))
			if h == j {
				g = h
				e = f
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(b, uint32(l4)+148)) = d
		i = *(*int32)(unsafe.Add(b, uint32(e+0)))
		*(*int32)(unsafe.Add(b, uint32(l4)+152)) = i
		k = *(*int32)(unsafe.Add(b, uint32(c)))
		m.StepsLeft = a - 1
		l = Fn5521(m, l0, l1, l2, l3, l4, k, i)
		b = m.M
		a = m.StepsLeft
		c = f
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5526(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if g&1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, h, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn5547(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[32]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	m.StepsLeft = c - 1
	f = Fn5202(m, a+16, a)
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
func Fn5580(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, g, h, f, i, j int32
	d = l1
	e = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	f = h + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
a:
	d = d + -1
	e = e + 4
	goto b
c:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
}
func Fn5611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, y, j, c, d, o, Q, R, S, T, U, z, p, A, V, B int32
	var C, g, q, D, E, W, r, k, F, h, s, G, H, l, t, u int32
	var I, J, X, v, n, K, i, w, L, N, e, f, x, Y, Z, aa int32
	var ab, ac, O int32
	P = m.G0
	y = 16
	j = P - y
	m.G0 = j
	c = j + 8
	d = l1 + y
	o = 2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o == 0 {
			break
		}
		Q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Q)
		R = *(*int32)(unsafe.Add(a, uint32(d)))
		S = int32(uint32(R) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(S)
		T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
		*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(T)
		U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
		*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(U)
		z = 4
		c = c + z
		d = d + z
		o = o + -1
		continue
		break
	}
	p = 10315808
	A = 56
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = int32(uint32(V)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	g = C - B
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = 3
	E = q + g<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = W + base.B2i32(uint32(E) < uint32(q)) + int32(uint32(g)>>29)
	r = int32(uint32(q)>>(uint(D)%32)) & 63
	k = 64 - r
	if uint32(k) <= uint32(g) {
		F = l1 + 24
		if k == 0 {
		} else {
			base.MemoryCopy(m, F+r, p, k)
		}
		m.StepsLeft = b - 1
		Fn5610(m, l1, F)
		a = m.M
		b = m.StepsLeft
		h = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(h+63) < uint32(g) {
				m.StepsLeft = b - 1
				Fn5610(m, l1, p+h)
				a = m.M
				b = m.StepsLeft
				h = h + 64
				continue
			}
			break
			break
		}
		s = h
		G = 0
	} else {
		s = 0
		G = r
	}
	H = g - s
	if H == 0 {
	} else {
		base.MemoryCopy(m, l1+G+24, p+s, H)
	}
	l = 8
	t = j + l
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 64
	J = u + I
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = X + base.B2i32(uint32(J) < uint32(u)) + 0
	v = int32(uint32(u)>>3) & 63
	n = I - v
	if uint32(n) <= uint32(l) {
		K = l1 + 24
		if n == 0 {
		} else {
			base.MemoryCopy(m, K+v, t, n)
		}
		m.StepsLeft = b - 1
		Fn5610(m, l1, K)
		a = m.M
		b = m.StepsLeft
		i = n
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(i+63) < uint32(l) {
				m.StepsLeft = b - 1
				Fn5610(m, l1, t+i)
				a = m.M
				b = m.StepsLeft
				i = i + 64
				continue
			}
			break
			break
		}
		w = i
		L = 0
	} else {
		w = 0
		L = v
	}
	N = l - w
	if N == 0 {
	} else {
		base.MemoryCopy(m, l1+L+24, t+w, N)
	}
	e = l0
	f = l1
	x = 4
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if x == 0 {
			break
		}
		Y = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Y)
		Z = *(*int32)(unsafe.Add(a, uint32(f)))
		aa = int32(uint32(Z) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(aa)
		ab = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(ab)
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ac)
		O = 4
		e = e + O
		f = f + O
		x = x + -1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = j + 16
	m.StepsLeft = b
	return
}
func Fn5612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, e, g, h, i, j, k, f int32
	b = l0
	c = l1
	e = int32(uint32(l2+3) >> 2)
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if e == 0 {
			break
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = int32(uint32(h) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(i)
		j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(j)
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(k)
		f = 4
		b = b + f
		c = c + f
		e = e + -1
		continue
		break
	}
	m.StepsLeft = d
	return
}
func Fn5622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, e, g, h, i, j, k, f int32
	b = l0
	c = l1
	e = int32(uint32(l2+3) >> 2)
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if e == 0 {
			break
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(h)
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = int32(uint32(i) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(j)
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(k)
		f = 4
		b = b + f
		c = c + f
		e = e + -1
		continue
		break
	}
	m.StepsLeft = d
	return
}
func Fn5673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, e, g, h, i, j, k, f int32
	b = l0
	c = l1
	e = int32(uint32(l2+3) >> 2)
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if e == 0 {
			break
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(g)
		h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(h)
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = int32(uint32(i) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(j)
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
		f = 4
		b = b + f
		c = c + f
		e = e + -1
		continue
		break
	}
	m.StepsLeft = d
	return
}
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l1 != 2 {
		m.StepsLeft = a
		return -1
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	d = Fn5826(m, l0, l2, 8558011)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		j = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if uint32(e) <= 63 {
		goto b
	}
	m.StepsLeft = a
	return -2000
a:
	m.StepsLeft = a
	return j
b:
	f = *(*int32)(unsafe.Add(b, uint32(c)+100))
	g = e << 3
	if f < g+8 {
		goto c
	}
	h = -2000
d:
	if g <= f {
		goto e
	}
	i = -2000
f:
	j = i
	goto a
c:
	h = 0
	goto d
e:
	i = h
	goto f
}
func Fn5703(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var h, J, K, aJ, aK, aL, aM, aN, aO, aP, aQ, L, N, O, P, Q int32
	var R, S, T, l, n, o, p, q, r, s, t, i, U, V, W, X int32
	var Y, Z, aa, ab, ac, f, g, u, v, w, x, y, z, A, B, j int32
	var C, D, E, F, G, H, I, k, b, c, ad, ae, af, ag, ah, d int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	h = -32
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if h == 0 {
			break
		}
		J = *(*int32)(unsafe.Add(a, uint32(l1+h+32)))
		K = 16711935
		*(*int32)(unsafe.Add(a, uint32(l0+h+64))) = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
		h = h + 4
		continue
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
	l = aJ
	n = aK
	o = aL
	p = aM
	q = aN
	r = aO
	s = aP
	t = aQ
	i = 0
	U = L
	V = N
	W = O
	X = P
	Y = Q
	Z = R
	aa = S
	ab = T
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if i == 8 {
			break
		}
		ac = i << 11
		f = ac + 10345024
		g = ac + 10344000
		u = l
		v = n
		w = o
		x = p
		y = q
		z = r
		A = s
		B = t
		j = U
		C = V
		D = W
		E = X
		F = Y
		G = Z
		H = aa
		I = ab
		k = -16
		for {
			e--
			if e < 0 {
				e = base.StepsOut(m, e)
			}
			if k == 0 {
				break
			}
			b = 255
			c = 2
			ad = *(*int32)(unsafe.Add(a, uint32(g+j&b<<(uint(c)%32))))
			ae = ad ^ C
			af = *(*int32)(unsafe.Add(a, uint32(g+ae&b<<(uint(c)%32))))
			ag = af ^ D
			ah = *(*int32)(unsafe.Add(a, uint32(f+ag&b<<(uint(c)%32))))
			d = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
			ai = ah ^ E
			aj = *(*int32)(unsafe.Add(a, uint32(f+ai&b<<(uint(c)%32))))
			ak = aj ^ F
			al = *(*int32)(unsafe.Add(a, uint32(g+ak&b<<(uint(c)%32))))
			am = al ^ G
			an = *(*int32)(unsafe.Add(a, uint32(g+am&b<<(uint(c)%32))))
			ao = an ^ H
			ap = *(*int32)(unsafe.Add(a, uint32(f+ao&b<<(uint(c)%32))))
			aq = ap ^ I
			ar = *(*int32)(unsafe.Add(a, uint32(f+aq&b<<(uint(c)%32))))
			as = ar ^ B
			at = *(*int32)(unsafe.Add(a, uint32(g+as&b<<(uint(c)%32))))
			au = at ^ A
			av = *(*int32)(unsafe.Add(a, uint32(g+au&b<<(uint(c)%32))))
			aw = av ^ z
			ax = *(*int32)(unsafe.Add(a, uint32(f+aw&b<<(uint(c)%32))))
			ay = ax ^ y
			az = *(*int32)(unsafe.Add(a, uint32(f+ay&b<<(uint(c)%32))))
			aA = az ^ x
			aB = *(*int32)(unsafe.Add(a, uint32(g+aA&b<<(uint(c)%32))))
			aC = aB ^ w
			aD = *(*int32)(unsafe.Add(a, uint32(g+aC&b<<(uint(c)%32))))
			aE = aD ^ v
			aF = *(*int32)(unsafe.Add(a, uint32(f+aE&b<<(uint(c)%32))))
			aG = ad ^ u ^ aF
			aH = *(*int32)(unsafe.Add(a, uint32(f+aG&b<<(uint(c)%32))))
			u = base.I32_rotr(aG, d)
			v = base.I32_rotr(aH^aE, d)
			w = base.I32_rotr(aF^aC, d)
			x = base.I32_rotr(aD^aA, d)
			y = base.I32_rotr(aB^ay, d)
			z = base.I32_rotr(az^aw, d)
			A = base.I32_rotr(ax^au, d)
			B = base.I32_rotr(av^as, d)
			j = base.I32_rotr(af^j^aH, d)
			C = base.I32_rotr(ah^ae, d)
			D = base.I32_rotr(aj^ag, d)
			E = base.I32_rotr(al^ai, d)
			F = base.I32_rotr(an^ak, d)
			G = base.I32_rotr(ap^am, d)
			H = base.I32_rotr(ar^ao, d)
			I = base.I32_rotr(at^aq, d)
			k = k + 4
			continue
			break
		}
		l = u
		n = v
		o = w
		p = x
		q = y
		r = z
		s = A
		t = B
		i = i + 1
		U = j
		V = C
		W = D
		X = E
		Y = F
		Z = G
		aa = H
		ab = I
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t ^ T
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s ^ S
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r ^ R
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o ^ O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n ^ N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l ^ L
	aI = 32
	base.MemoryFill(m, l0+aI, int32(0), aI)
	m.StepsLeft = e
	return
}
func Fn5715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	h := m.M
	var i, b, c, d, e, o, f, g, j, p, q, k, l, n, r, s int32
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
		if c == 0 {
			break
		}
		o = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
		f = d + o
		g = f + e
		if uint32(g) < 2147483647 {
			k = f
			l = g
		} else {
			j = 65521
			p = base.I32_rem_u_s(g, j)
			q = base.I32_rem_u_s(f, j)
			k = q
			l = p
		}
		b = b + 1
		c = c + -1
		d = k
		e = l
		continue
		break
	}
	n = 65521
	r = base.I32_rem_u_s(d, n)
	s = base.I32_rem_u_s(e, n)
	*(*int32)(unsafe.Add(h, uint32(l0))) = r | s<<16
	m.StepsLeft = a
	return
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.StepsLeft
	h := m.M
	var f, b, c int32
	var d, i, e, j, g int64
	f = l0 + l1
	if l3 == 0 {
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
			e = e*1099511628211 ^ j
			continue
			break
		}
	} else {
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
	}
	m.StepsLeft = a
	return g
}
func Fn5737(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var g, e, h, f, d, c, i int32
	g = m.G0
	e = g - 16
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = h * 9
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = (int32(uint32(f)>>11) ^ f) * 32769
	d = l0
	c = 3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == -1 {
			break
		}
		i = int32(*(*uint8)(unsafe.Add(b, uint32(e+12+c))))
		*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(i)
		d = d + 1
		c = c + -1
		continue
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return
}
func Fn5739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, d, e, f, g int32
	a = l1 & 3
	if a == 0 {
		c = l0
	} else {
		b = int32(uint32(l1) >> (uint(32-a<<3) % 32))
		c = (int32(uint32(b*-862048943)>>17)|b*380141568)*461845907 ^ l0
	}
	d = c ^ l2
	e = 16
	f = (int32(uint32(d)>>(uint(e)%32)) ^ d) * -2048144789
	g = (int32(uint32(f)>>13) ^ f) * -1028477387
	return int32(uint32(g)>>(uint(e)%32)) ^ g
}
func Fn5770(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var d, g, h, i, e int64
	var j, c, f int32
	if l0 == 0 {
		m.StepsLeft = b
		return 1
	}
	if l1 == 0 {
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
		*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 10372544
		*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 128
		*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 16
		m.StepsLeft = b
		return 0
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if l1 != g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if j == 0 {
		goto a
	}
b:
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 192 {
		f = l0 + 64 + c
		h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
		*(*int64)(unsafe.Add(a, uint32(f+8))) = h - l1
		i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
		*(*int64)(unsafe.Add(a, uint32(f))) = i + l1
		c = c + 16
		goto c
	}
a:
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
	goto a
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, p, q, i, j, k, l, n, o, r int32
	var t, s int64
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = l2 - d
	if uint32(l4) < uint32(e) {
		l = l3
		n = l5 + d<<3
		o = l4
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if o == 0 {
				break
			}
			m.StepsLeft = a - 1
			Fn5792(m, l0, l, n)
			b = m.M
			a = m.StepsLeft
			l = l + 64
			n = n + 8
			o = o + -1
			continue
			break
		}
		r = d + l4
	} else {
		f = l3
		g = l5 + d<<3
		h = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if h == 0 {
				break
			}
			m.StepsLeft = a - 1
			Fn5792(m, l0, f, g)
			b = m.M
			a = m.StepsLeft
			f = f + 64
			g = g + 8
			h = h + -1
			continue
			break
		}
		c = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c == 64 {
				break
			}
			p = l0 + c
			t = *(*int64)(unsafe.Add(b, uint32(l5+l6+c)))
			s = *(*int64)(unsafe.Add(b, uint32(p)))
			*(*int64)(unsafe.Add(b, uint32(p))) = (t ^ int64(uint64(s)>>47) ^ s) * 2654435761
			c = c + 8
			continue
			break
		}
		q = l4 - e
		i = l3 + e<<6
		j = l5
		k = q
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k == 0 {
				break
			}
			m.StepsLeft = a - 1
			Fn5792(m, l0, i, j)
			b = m.M
			a = m.StepsLeft
			i = i + 64
			j = j + 8
			k = k + -1
			continue
			break
		}
		r = q
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return
}
func Fn5792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, c, d, h, i, g int32
	var l, j, n, o, k int64
	e = l1
	f = l2
	c = 0
	d = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if c == 8 {
			break
		}
		h = 1
		i = l0 + (c^h)<<3
		l = *(*int64)(unsafe.Add(a, uint32(i)))
		j = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(i))) = l + j
		n = *(*int64)(unsafe.Add(a, uint32(d)))
		o = *(*int64)(unsafe.Add(a, uint32(f)))
		k = j ^ o
		*(*int64)(unsafe.Add(a, uint32(d))) = n + k&4294967295*int64(uint64(k)>>32)
		g = 8
		e = e + g
		f = f + g
		c = c + h
		d = d + g
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var g, p, q, d, r, s, e, b, h, i, f, j, k, l, n, o int64
	var t int64
	var u, c int32
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = p - l2 ^ q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = r + l2 ^ s
	b = 32
	h = int64(uint64(e) >> (uint(b) % 64))
	i = int64(uint64(d) >> (uint(b) % 64))
	f = 4294967295
	j = e & f
	k = d & f
	l = j * k
	n = int64(uint64(l)>>(uint(b)%64)) + j*i
	o = n&f + h*k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g*d + g*e + h*i + int64(uint64(n)>>(uint(b)%64)) + int64(uint64(o)>>(uint(b)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = o<<(uint(b)%64) | l&f
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	return t ^ d*e
}
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) {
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
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = s - l5 ^ t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	h = u + l5 ^ v
	m.StepsLeft = b - 1
	Fn7264(m, c, g, f, h, f)
	a = m.M
	b = m.StepsLeft
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + n
	*(*int64)(unsafe.Add(a, uint32(l1))) = p + q ^ (r + (w ^ g*h))
	e = 16
	o = l4 + e
	i = 0
	H = m.G0
	d = H - e
	m.G0 = d
	x = *(*int64)(unsafe.Add(a, uint32(o)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = x - l5 ^ y
	z = *(*int64)(unsafe.Add(a, uint32(o)))
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	k = z + l5 ^ A
	m.StepsLeft = b - 1
	Fn7264(m, d, j, i, k, i)
	a = m.M
	b = m.StepsLeft
	B = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + e
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = D + E ^ (B ^ j*k + F)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	m.StepsLeft = b
	return
}
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, e, g, h, i, j, k, f int32
	b = l0
	c = l1
	e = int32(uint32(l2+3) >> 2)
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if e == 0 {
			break
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = int32(uint32(h) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(i)
		j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(j)
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(k)
		f = 4
		b = b + f
		c = c + f
		e = e + -1
		continue
		break
	}
	m.StepsLeft = d
	return
}
func Fn5821(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, w, c, x, o, y, z, f, g, A, p, h, q, d, e, B int32
	var r, C, D, s, i, t, j, k, E, l, u, F, v, G int32
	_, _ = w, y
	n = 0
	w = 11255252
	m.StepsLeft = a - 1
	c = Fn5184(m, l0, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o != 0 {
		f = o
		goto f
	}
	m.StepsLeft = a - 1
	y = Fn5285(m, c)
	b = m.M
	a = m.StepsLeft
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = z
f:
	g = *(*int32)(unsafe.Add(b, _consts[203]))
	A = *(*int32)(unsafe.Add(b, _consts[204]))
	p = *(*int32)(unsafe.Add(b, uint32(g+(A|f)<<2)))
	if p == -1 {
		goto d
	}
	h = g + p
	q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if q == c {
		j = h
		goto e
	}
	d = h
	e = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if B != f {
		goto b
	}
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != C {
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn7207(m, e+16, c+16, r)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		j = d
		goto e
	}
b:
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if s == -1 {
		goto d
	}
	i = g + s
	t = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if t != c {
		d = i
		e = t
		goto g
	}
	j = i
e:
	k = j
h:
	if k == 0 {
		l = n
		goto i
	}
	E = *(*int32)(unsafe.Add(b, uint32(k)))
	l = E
i:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	v = F + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto a
	}
	if u&128 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
c:
	m.StepsLeft = a
	return 0
d:
	k = 0
	goto h
a:
	m.StepsLeft = a
	return l
j:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn5822(m *base.Module, l0 int32, l1 int32) {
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
	if z != 0 {
		goto d
	}
	l = l0 - l0
e:
	m.StepsLeft = a - 1
	x = Fn5181(m, l0, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, _consts[9]))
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
	I = Fn5225(m, 11255252, G, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, x)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	l = e - l0
	goto e
a:
	o = c + -5
	p = c + -4
f:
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
		goto f
	}
	u = r
	k = j
g:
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
		goto g
	}
	e = w
	goto b
d:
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
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn5866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, e, k, l, f, g, n int32
	h = l2
	if l1&128 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
	e = 1
c:
	m.StepsLeft = b - 1
	Fn5447(m, l0, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = e
	g = l
e:
	*(*uint8)(unsafe.Add(a, uint32(g+f+15))) = uint8(h)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
a:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(j) {
		f = d
		g = c
		goto e
	}
	e = d
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, g, e, h, i int32
	var j, k, l, n int64
	_ = g
	f = m.G0
	d = f - 144
	m.G0 = d
	b = d + 24
	g = 10377432
	base.MemoryFill(m, b, int32(0), int32(120))
	m.StepsLeft = c - 1
	Fn5868(m, b, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d + 8
	j = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = j
	k = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = k
	l = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = l
	n = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = n
	m.StepsLeft = c - 1
	e = Fn5873(m, d+24)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(d+24)+60))
		*(*int32)(unsafe.Add(a, _consts[209])) = i
	}
	m.G0 = d + 144
	m.StepsLeft = c
	return base.B2i32(e == 0)
}
func Fn5905(m *base.Module, l0 int32) {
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
	Fn751(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = 8477477
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 8401039
	m.StepsLeft = a - 1
	Fn754(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8555311
	*(*int32)(unsafe.Add(c, uint32(b))) = 8455388
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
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
func Fn5914(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&4194304 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5920(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n == 1 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5921(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[210]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o == f {
		goto f
	}
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto a
f:
	g = 3
	goto g
}
func Fn5922(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&12582912 == 4194304 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5934(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&4096 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5936(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	goto a
}
func Fn5940(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, g, S, h, T, y, i, U, n, d, z, A, B, C, o, D int32
	var E, F, p, G, H, V, e, f, c, W, q, I, j, J, X, Y int32
	var Z, aa, K, ab, ac, r, s, ad, L, t, N, k, l, ae, O, af int32
	var ag, P, u, Q, v, w, ah, x, ai, aj int32
	_, _ = aa, ab
	if l1&3 == 0 {
		d = l1
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if R != 0 {
		goto g
	}
	f = l1 - l1
h:
	m.StepsLeft = a - 1
	c = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	q = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	I = c + 16
	j = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = l1 + j
	if uint32(l1+f) <= uint32(J) {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(b, uint32(I+j))) = uint8(Y)
	j = j + 1
	goto i
b:
	f = e - l1
	goto h
a:
	z = d + -5
	A = d + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto k
	}
	F = C
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 0 {
		F = H
		p = p + G
		goto l
	}
	e = H
	goto b
g:
	g = l1 + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S == 0 {
		e = g
		goto b
	}
	h = l1 + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		e = h
		goto b
	}
	y = 3
	i = l1 + y
	if i&y == 0 {
		d = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		e = i
		goto b
	}
	n = l1 + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
	goto a
c:
	m.StepsLeft = a
	return
m:
	aa = 11250896
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if K != 0 {
		r = K
		goto n
	}
	m.StepsLeft = a - 1
	ab = Fn5285(m, c)
	b = m.M
	a = m.StepsLeft
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = ac
n:
	s = *(*int32)(unsafe.Add(b, _consts[211]))
	ad = *(*int32)(unsafe.Add(b, _consts[212]))
	L = *(*int32)(unsafe.Add(b, uint32(s+(ad|r)<<2)))
	if L == -1 {
		goto e
	}
	t = s + L
	N = *(*int32)(unsafe.Add(b, uint32(t)+20))
	if N == c {
		v = t
		goto f
	}
	k = t
	l = N
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if ae != r {
		goto d
	}
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+12))
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if O != af {
		goto d
	}
	m.StepsLeft = a - 1
	ag = Fn7207(m, l+16, c+16, O)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		v = k
		goto f
	}
d:
	P = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if P == -1 {
		goto e
	}
	u = s + P
	Q = *(*int32)(unsafe.Add(b, uint32(u)+20))
	if Q != c {
		k = u
		l = Q
		goto o
	}
	v = u
f:
	w = v
p:
	if w == 0 {
		x = q
		goto q
	}
	ah = *(*int32)(unsafe.Add(b, uint32(w)))
	x = ah
q:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if x == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn5941(m, l0, x)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
r:
	m.StepsLeft = a
	return
j:
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(I+f))) = uint8(Z)
	goto m
e:
	w = 0
	goto p
}
func Fn5946(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, d, i, j, k, l, n, c, o, p int32
	_ = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g+-32)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if d != 0 {
		goto c
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[210]))
	m.StepsLeft = b - 1
	k = Fn3385(m, j, 8438707, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(n)+100))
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
func Fn5950(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, k, l, n, d, o int32
	_ = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g+-32)))
	c = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if c != 0 {
		goto c
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[210]))
	m.StepsLeft = b - 1
	k = Fn3385(m, j, 8438707, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if n == 8 {
		d = *(*int32)(unsafe.Add(a, uint32(c)+16))
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn5956(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, e, j int32
	if l0 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
	if f&4 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	if l0 != 11253396 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[213])) = e
	*(*int32)(unsafe.Add(b, _consts[214])) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn5958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var f, a, d, g, h, e int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)+64))
	a = f
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(a+24))))
	if uint32(d+-63) < 2 {
		goto b
	}
	if d != 164 {
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(c, uint32(a+4)))
	if g == l1+1 {
		goto d
	}
c:
	a = a + 28
	goto a
d:
	if d != 64 {
		e = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(c, uint32(a+8)))
	e = h
e:
	m.StepsLeft = b
	return e
}
func Fn5962(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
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
		goto b
	}
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5906(m, f, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5964(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&33554431 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5968(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&262141 == 4096 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5969(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, d, n, o, e, p, f, q, g, h, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	o = *(*int32)(unsafe.Add(b, _consts[210]))
	if n == o {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = 2
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if g&f != 0 {
		goto f
	}
	h = f
g:
	if g&33554431 != 0 {
		goto h
	}
	i = 3
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	goto a
f:
	h = 3
	goto g
h:
	i = h
	goto i
}
func Fn5970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&100663296 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5971(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&100663296 == 33554432 {
		goto f
	}
	f = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 2
	goto g
}
func Fn5973(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	goto a
}
func Fn5974(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n != 0 {
		goto f
	}
	f = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 2
	goto g
}
func Fn5980(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&134217728 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5981(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&268435456 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn5982(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[210]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = 2
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o&f != 0 {
		goto f
	}
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto a
f:
	g = 3
	goto g
}
func Fn5988(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	var j int64
	_ = h
	e = m.G0
	c = e - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d&2097152 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d & -2097153
a:
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = j
	m.StepsLeft = a - 1
	Fn5966(m, c+8, c+16, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn5240(m, g, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&l2 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6018(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 119
	goto a
}
func Fn6019(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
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
		goto b
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5906(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6020(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if n != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6028(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if n&33554431 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n&l2 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6034(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 39
	goto a
}
func Fn6036(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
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
		goto b
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn5906(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6039(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g+-16)))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[210]))
	if h == i {
		goto a
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k&64 != 0 {
		goto e
	}
	f = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
d:
	m.StepsLeft = a
	return
e:
	f = 3
	goto f
}
func Fn6040(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n&2048 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6048(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&16 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f + g<<4
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 12 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	return i
a:
	return c
b:
	if e&512 != 0 {
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j + (k+-32)&-16
	goto a
}
func Fn6053(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n == 1 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6054(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[210]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o == f {
		goto f
	}
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto a
f:
	g = 3
	goto g
}
func Fn6055(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if n&4 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, e, f, h, i, j, k, c int32
	_ = j
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if e&4 == 0 {
		goto c
	}
	f = 0
	if e&l3 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	if h != l1 {
		c = f
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn5949(m, l1, l0, 0, b)
	d = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn5241(m, l2, b)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return c
c:
	if e&l3 != 0 {
		goto d
	}
	c = 0
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if n&l2 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6085(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 65632
	goto a
}
func Fn6104(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, f, n int32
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
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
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
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5906(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn6108(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o, p int32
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
		goto b
	}
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+320))
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	Fn5940(m, l1, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6110(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, d, e, p, q, f, r, g, s, c, h, i, t, j int32
	var k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(o+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, _consts[76]))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[210]))
	if p == q {
		goto a
	}
e:
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8408976, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	c = s
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto g
	}
	j = 0
h:
	if j != 0 {
		goto i
	}
	k = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
	goto a
k:
	j = i
	goto h
g:
	h = c + -1
	i = h + (g + 16)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != 92 {
		c = h
		goto f
	}
	goto k
i:
	k = 3
	goto j
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if l2^base.B2i32(n != 0) != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6145(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, e, k, l, f, n, g, h, o, p int32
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
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, _consts[76]))
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = *(*int32)(unsafe.Add(b, _consts[210]))
	if k == l {
		goto b
	}
e:
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8408976, f)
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
b:
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g != 0 {
		goto f
	}
	h = c + -32
g:
	o = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	Fn5906(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	h = g
	goto g
}
func Fn6171(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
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
		goto b
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn749(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6172(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if n == 1 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6173(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[210]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if o == f {
		goto f
	}
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto a
f:
	g = 3
	goto g
}
func Fn6188(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	goto a
}
func Fn6189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, e, j, t, u, k, v, l, f, w, x, c, d, y int32
	var g, z, A, h, i, n, B, o, C, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(s+-16)))
	if e != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if j == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = *(*int32)(unsafe.Add(a, _consts[210]))
	if t == u {
		goto c
	}
g:
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8408976, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = x
	d = w << 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if y == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if z != A {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if h == i {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != B {
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	C = Fn7207(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto b
	}
a:
	c = c + 16
	d = d + -16
	goto h
i:
	if d != 0 {
		goto j
	}
	p = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto c
b:
	goto i
j:
	p = 3
	goto k
}
func Fn6197(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+304))
	if n != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6200(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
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
		goto b
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn5906(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6214(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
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
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n&4 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	goto a
f:
	f = 3
	goto g
}
func Fn6219(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, f, l, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g+-16)))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[76]))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[210]))
	if h == i {
		goto a
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn5929(m, l0, l1, k, f, f, 64, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
}
func Fn6233(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn3462(m, g, 8389030, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = 2
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	l = Fn6234(m, 0, j, k, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	e = d
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = 3
	goto d
}
func Fn6242(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8388922, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn6243(m, 0, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6244(m *base.Module, l0 int32, l1 int32) {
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
	d = e + -64
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f&33554432 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	d = i + -64
	goto c
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6246(m, e, 0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l + 16
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8511256, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
d:
	if f&16777216 != 0 {
		g = 1
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	g = base.B2i32(j == 8)
g:
	goto f
b:
	m.StepsLeft = a
	return
}
func Fn6257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, c, k, l, n, o, d, p, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		e = i + -8
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		c = *(*int32)(unsafe.Add(a, uint32(j)+4))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if k&64 != 0 {
			d = c
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
			n = *(*int32)(unsafe.Add(a, uint32(e)))
			o = *(*int32)(unsafe.Add(a, uint32(n)+4))
			d = o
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
	m.StepsLeft = b - 1
	Fn3419(m)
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
func Fn6259(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn3462(m, f, 8466404, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	if g == -1 {
	} else {
		i = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*uint16)(unsafe.Add(c, uint32(e+-40))) = uint16(i)
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn6281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, O, P, D, Q, o, c, d, p, R, E, i, q, S, T, j int32
	var r, U, V, e, s, t, F, W, X, u, v, G, Y, Z, w, k int32
	var H, aa, ab, I, ac, ad, g, f, x, ae, J, l, y, af, ag, n int32
	var z, ah, ai, h, aj, A, ak, al, K, B, L, N int32
	_ = aj
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if C != -1 {
		D = C
		goto k
	}
	m.StepsLeft = a - 1
	Fn6250(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	D = P
k:
	Q = *(*int32)(unsafe.Add(b, _consts[23]))
	o = Q + D*12 + 4
	c = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(d) < uint32(c) {
		goto l
	}
	p = d
m:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	E = R & 4
	if E == 0 {
		goto n
	}
	i = d
	q = d<<4 | 8
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == i {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+q))))
	if T != 0 {
		e = i
		goto c
	}
	i = i + 1
	q = q + 16
	goto o
b:
	m.StepsLeft = a
	return 0
d:
	k = l0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(k)+24))
	if H&33554432 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(b, uint32(k)))
	k = aa + -64
	goto p
l:
	p = c
	goto m
a:
	goto d
c:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if E == 0 {
		goto r
	}
	s = e
	t = e<<4 + 24
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+-1 == s {
		goto e
	}
	F = s + 1
	W = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+t))))
	if X == 0 {
		s = F
		t = t + 16
		goto s
	}
	w = F
f:
	*(*int32)(unsafe.Add(b, uint32(o))) = w
	goto d
n:
	j = d
	r = d*24 + 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == j {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U+r))))
	if V != 0 {
		e = j
		goto c
	}
	j = j + 1
	r = r + 24
	goto t
e:
	w = c
	goto f
r:
	u = e
	v = e*24 + 32
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+-1 == u {
		goto e
	}
	G = u + 1
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+v))))
	if Z == 0 {
		u = G
		v = v + 24
		goto u
	}
	w = G
	goto f
v:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(f) < uint32(g) {
		goto w
	}
	x = f
x:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	J = ae & 4
	if J != 0 {
		goto y
	}
	l = f
	y = f*24 + 8
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == l {
		goto g
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af+y))))
	if ag != 0 {
		h = l
		goto h
	}
	l = l + 1
	y = y + 24
	goto z
A:
	if I == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	ac = Fn6251(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.StepsLeft = a
	return ac
q:
	if H&16777216 != 0 {
		I = 1
		goto B
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	I = base.B2i32(ab == 8)
B:
	goto A
i:
	if L == 3 {
		goto C
	}
	N = 0
D:
	m.StepsLeft = a
	return N
w:
	x = g
	goto x
g:
	L = 3
	goto i
h:
	aj = base.B2i32(uint32(g) <= uint32(h))
	if uint32(g) <= uint32(h) {
		goto E
	}
	A = 2
F:
	if J != 0 {
		B = A
		goto j
	}
	if uint32(g) <= uint32(h) {
		B = A
		goto j
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(b, uint32(ak+h*24)+20))
	if al != 0 {
		goto G
	}
	K = 2
H:
	B = K
j:
	L = B
	goto i
y:
	n = f
	z = f<<4 | 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == n {
		goto g
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+z))))
	if ai != 0 {
		h = n
		goto h
	}
	n = n + 1
	z = z + 16
	goto I
E:
	A = 3
	goto F
G:
	K = 1
	goto H
C:
	N = -1
	goto D
}
func Fn6286(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, c, x, y, z, q, r, A, B, s, C, e, d, i, D int32
	var t, g, j, E, F, h, k, G, H, f, I, l, J, K, u, n int32
	var v, w int32
	_ = I
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = o + -64
	m.StepsLeft = a - 1
	c = Fn6236(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
f:
	q = o + -44
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != -1 {
		s = r
		goto g
	}
	m.StepsLeft = a - 1
	Fn6250(m, c, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(q)))
	s = B
g:
	C = *(*int32)(unsafe.Add(b, _consts[23]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(C+s*12+4)))
	if uint32(d) < uint32(e) {
		goto h
	}
	i = d
i:
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = D & 4
	if t != 0 {
		goto j
	}
	g = d
	j = d*24 + 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+j))))
	if F != 0 {
		f = g
		goto c
	}
	g = g + 1
	j = j + 24
	goto k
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
	I = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		goto n
	}
	l = 2
o:
	if t != 0 {
		n = l
		goto e
	}
	if uint32(e) <= uint32(f) {
		n = l
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	K = *(*int32)(unsafe.Add(b, uint32(J+f*24)+20))
	if K != 0 {
		goto p
	}
	u = 2
q:
	n = u
e:
	v = n
	goto d
j:
	h = d
	k = d<<4 | 8
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G+k))))
	if H != 0 {
		f = h
		goto c
	}
	h = h + 1
	k = k + 16
	goto r
n:
	l = 3
	goto o
p:
	u = 1
	goto q
l:
	w = 2
	goto m
}
func Fn6294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, c, g, h, i, j, k, l int32
	d = 1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-40))))
	if f&d != 0 {
		goto c
	}
	switch l1 + -1 {
	case 0:
		e = d
		goto b
	default:
	case 2, 3:
		goto d
	}
c:
	m.StepsLeft = a - 1
	k = Fn3172(m, l0, l1)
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
	c = Fn6236(m, l0+-64)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn5221(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
d:
	e = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = j + 1
	m.StepsLeft = a
	return c
}
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-40))))
	if f&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn3169(m, l0, l1, 2, 0)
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
	Fn6291(m, l0, c)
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
	Fn3148(m, l0, l1, l2)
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
func Fn6301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3169(m, l0, l1, 2, 0)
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
	Fn6246(m, l0, c, l2)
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
	l = Fn3138(m, l0, l1, l2, l3)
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
func Fn6303(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, f, g, i, l, n, o, p, e, h, q, d, r, s, j int32
	var t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+-44)))
	if c == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	f = k + c*12
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g+-1) {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if i == 255 {
		goto d
	}
	l = i + -1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(l)
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n == c {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5219(m, c)
	a = m.M
	b = m.StepsLeft
g:
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	if c != o+-1 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	e = c
	h = c*12 + p + -12
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		goto f
	}
	e = e + -1
	h = h + -12
	goto h
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+-48)))
	if d == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn3219(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+-64)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[24])) = e
	goto e
b:
	m.StepsLeft = b
	return
}
func Fn6306(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, c, x, q, r, y, z, s, A, e, d, i, B, t, g int32
	var j, C, D, h, k, E, F, f, G, l, H, I, u, n, v, w int32
	_ = G
	o = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	p = o + -64
	m.StepsLeft = a - 1
	c = Fn6236(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = o + -44
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != -1 {
		s = r
		goto f
	}
	m.StepsLeft = a - 1
	Fn6250(m, c, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(q)))
	s = z
f:
	A = *(*int32)(unsafe.Add(b, _consts[23]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(A+s*12+4)))
	if uint32(d) < uint32(e) {
		goto g
	}
	i = d
h:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = B & 4
	if t != 0 {
		goto i
	}
	g = d
	j = d*24 + 8
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+j))))
	if D != 0 {
		f = g
		goto c
	}
	g = g + 1
	j = j + 24
	goto j
a:
	m.StepsLeft = a
	return 0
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
	G = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		goto m
	}
	l = 2
n:
	if t != 0 {
		n = l
		goto e
	}
	if uint32(e) <= uint32(f) {
		n = l
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+16))
	I = *(*int32)(unsafe.Add(b, uint32(H+f*24)+20))
	if I != 0 {
		goto o
	}
	u = 2
p:
	n = u
e:
	v = n
	goto d
i:
	h = d
	k = d<<4 | 8
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+k))))
	if F != 0 {
		f = h
		goto c
	}
	h = h + 1
	k = k + 16
	goto q
m:
	l = 3
	goto n
o:
	u = 1
	goto p
k:
	w = -1
	goto l
}
func Fn6315(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, k, l, n, e, o int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(d+c*40)))
	m.StepsLeft = a - 1
	Fn333(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5095(m, j+k*40+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = n + -1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	c = e
	goto c
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn6321(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, e, j, k, f, l, g, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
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
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c+-88)))
	if d != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
	k = *(*int32)(unsafe.Add(b, uint32(c+-84)))
	f = *(*int32)(unsafe.Add(b, uint32(d+k*40)))
	l = *(*int32)(unsafe.Add(b, uint32(f)+64))
	g = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if g == 0 {
		goto d
	}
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
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn6341(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, e, k, c, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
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
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = i + -88
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if j != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
c:
	m.StepsLeft = a - 1
	c = Fn6342(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
d:
	f = 6
	goto e
}
func Fn6366(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, e, i, j, k, c, l, n int32
	_ = l
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if h != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
	j = *(*int32)(unsafe.Add(b, uint32(d+-120)))
	k = *(*int32)(unsafe.Add(b, uint32(d+-104)))
	c = 0
	m.StepsLeft = a - 1
	l = Fn349(m, j, k, c, 8459877, 11, l1, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6373(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, e, i, c, j, k int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if h != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
c:
	c = *(*int32)(unsafe.Add(b, uint32(d+-28)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
		m.StepsLeft = a
		return
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = k + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	m.StepsLeft = a
	return
}
func Fn6377(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn3462(m, g, 8466404, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if j != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d+-40))) = l
	goto b
}
func Fn6379(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn3462(m, g, 8466404, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if j != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d+-36))) = l
	goto b
}
func Fn6391(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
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
	e = c + -120
	m.StepsLeft = a - 1
	Fn6353(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	m.StepsLeft = a - 1
	Fn5254(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6392(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6395(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, e, k, c, l, n, o, p, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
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
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if j != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
c:
	c = *(*int32)(unsafe.Add(b, uint32(d+-96)))
	if c != 0 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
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
func Fn6411(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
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
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if i != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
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
	e = *(*int32)(unsafe.Add(b, uint32(c+-96)))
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
d:
	f = 2
	goto e
}
func Fn6412(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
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
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if i != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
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
	e = *(*int32)(unsafe.Add(b, uint32(c+-96)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+64))
	f = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if f == 0 {
		goto d
	}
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
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn6425(m *base.Module, l0 int32) {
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
	if c == 0 {
		goto c
	}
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
		goto d
	}
c:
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
	l = Fn6424(m, l0)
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
d:
	m.StepsLeft = a - 1
	o = Fn6354(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn6427(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, l, n, f, o, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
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
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if i != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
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
	e = *(*int32)(unsafe.Add(b, uint32(c+-24)))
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
	f = c + -120
	m.StepsLeft = a - 1
	o = Fn6424(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6425(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
}
func Fn6429(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, e, j, f, d, k, l, n, o, p, q int32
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
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if i != -1 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
d:
	f = c + -120
	d = *(*int32)(unsafe.Add(b, uint32(c+-96)))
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
	Fn6360(m, f, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn6425(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, e, j, k, f, l, n, o, p, d int32
	_ = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 2
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if j != 0 {
		d = e
		goto b
	}
	if c == 0 {
		d = e
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if k == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn5240(m, n, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
}
func Fn6442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, f, j, c, k, l, d, n int32
	if l2 == 0 {
		goto b
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8494068, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h+-88)))
	if i != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8499538, f)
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
c:
	m.StepsLeft = a - 1
	c = Fn5396(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn332(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = n + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10392592
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
}
func Fn6462(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, f, i, d, j, k, l int32
	_ = j
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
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
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[215])))
	if e != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8499515, f)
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
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[216]))) = d
	m.StepsLeft = a - 1
	j = Fn2944(m, e, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6463(m, c+-4168)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6477(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn6478(m, f+-4168)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h&64 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn6483(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, D, E, F, j, G, k, l, H, n, I, J, o int32
	var p, q, h, K, d, e, r, L, i, s, t, N, u, O, v, w int32
	var f, x, g, y, z int32
	var P, Q int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (A-int32(uint32(B^-1)>>30)&1)<<4+4216)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = 0
	base.MemoryFill(m, c, D, int32(116))
	E = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	F = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	j = c + 4168
	m.StepsLeft = b - 1
	Fn3215(m, j, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == k {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if H&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[28]))
	J = *(*int32)(unsafe.Add(a, uint32(I+n)))
	o = J
d:
	p = c + 4200
	q = l << 4
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K == 1 {
		goto e
	}
	d = h
	e = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4
	L = *(*int32)(unsafe.Add(a, uint32(d+r)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(d+s)))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = t
	*(*int32)(unsafe.Add(a, uint32(e+r))) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if t&65280 == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
g:
	u = 12
	O = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = O
	v = 16
	w = d + v
	if w != h+q {
		d = w
		e = e + v
		goto f
	}
a:
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b
	return 0
c:
	o = l0 + 28
	goto d
e:
	f = h
	x = q
	g = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	y = 16
	z = x + -16
	if z != 0 {
		f = f + y
		x = z
		g = g + y
		goto h
	}
	goto a
	goto a
}
func Fn6486(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8526395, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6487(m, h+-4168, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6506(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	h = Fn3462(m, g, 8533499, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	if h == -1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = j
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn6507(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[218]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	h = Fn3462(m, g, 8533499, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	if h == -1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = j
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn6508(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn3462(m, g, 8568861, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6482(m, j, d+-4168, 0, k, l1)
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
}
func Fn6515(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn3462(m, f, 8466404, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	if g == -1 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(c)+12))
		j = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[222])))
		*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[222]))) = i&32752 | j&-32753
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn6518(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
		if c == 0 {
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
			i = *(*int32)(unsafe.Add(a, _consts[32]))
			*(*int32)(unsafe.Add(a, uint32(l1))) = i
			m.StepsLeft = b
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if g&64 == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
			m.StepsLeft = b
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn3419(m)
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
func Fn6522(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, k, d, l, e, n, f, g, o int32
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
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[215])))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 9205972 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	if l != 0 {
		goto e
	}
	e = 0
f:
	n = *(*int32)(unsafe.Add(b, uint32(d+e)))
	f = n
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8499564, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 0
	goto g
e:
	e = 76
	goto f
}
func Fn6527(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 0
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+56)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = 0
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6538(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, k, e, l int32
	_ = j
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c + -4168
	m.StepsLeft = a - 1
	Fn6527(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[222]))))
	if i&2 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn6528(m, l0+16, d, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = c + -4088
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = l + 1
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6541(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn3462(m, g, 8466404, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if -1 < d {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8555421, 0)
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
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(f+-4092))) = d
	goto b
}
func Fn6554(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[215])))
	if c != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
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
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if e == -1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return
}
func Fn6569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	var j, k int64
	if l2 == 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8494068, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn6572(m, g+-4168)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10398624
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
		j = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+80)) = k
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn6577(m *base.Module, l0 int32) {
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
	Fn6463(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	f = i + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6583(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, g, h, l, n, d, o, i, p, q, r, s, e, j int32
	var t, u int32
	_ = l
	f = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = f
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	g = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if g == f {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	l = Fn2944(m, g, h, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = c + 64
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6463(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if k&4096 == 0 {
		goto e
	}
	i = 0
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if p != 46 {
		e = i
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if q != 0 {
		goto f
	}
	j = 1
g:
	if j != 0 {
		goto d
	}
e:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if t == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+72)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	j = e
	goto g
f:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if r != 46 {
		e = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	e = base.B2i32(s == 0)
	goto b
}
func Fn6592(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, e, l, c, f, n, g, h, i, j, o, p, q, r int32
	d = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == d {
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
	g = c
	h = c
	i = d
	j = c
c:
	m.StepsLeft = a - 1
	Fn3421(m, i, h, 0, g, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn6809(m, p)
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
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto d
	}
	g = 18
	h = 1
	i = 9
	j = f
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn6595(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, c, i, e, j, k, l int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	d = h
	c = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if i == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	k = Fn6585(m, l0, j, e+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	d = d + -1
	c = c + (f<<1&8 ^ 24)
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = 0
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
}
func Fn6599(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, e, n, c, f, o, g, h, i, j, p, q, r, s, t int32
	var k int32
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
	Fn3421(m, i, h, 0, g, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	s = Fn6598(m, q+-64, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	k = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 8 {
		goto d
	}
	g = 18
	h = 1
	i = 9
	j = f
	goto c
a:
	m.StepsLeft = a
	return
e:
	k = 3
	goto f
}
func Fn6604(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, o, d, i, c, j, t, p, e, k, u, v, f, l, w int32
	var x, g, q, h, y, z, A, B, C, n, D int32
	_ = A
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = o + -64
	i = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = *(*int32)(unsafe.Add(b, uint32(o+-16)))
	if uint32(c) < uint32(i) {
		goto f
	}
	j = c
g:
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	p = t & 4
	if p == 0 {
		goto h
	}
	e = c
	k = c<<4 | 8
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == e {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+k))))
	if v != 0 {
		g = e
		goto d
	}
	e = e + 1
	k = k + 16
	goto i
c:
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(h)))
	n = *(*int32)(unsafe.Add(b, uint32(C)))
	D = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = D + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
b:
	if h != 0 {
		goto j
	}
	y = 0
	z = *(*int32)(unsafe.Add(b, _consts[224]))
	m.StepsLeft = a - 1
	A = Fn3385(m, z, 8437388, y)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = a
	return
f:
	j = i
	goto g
a:
	h = 0
	goto b
d:
	if uint32(i) <= uint32(g) {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if p == 0 {
		goto k
	}
	h = q + g<<4
	goto b
h:
	f = c
	l = c*24 + 8
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == f {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+l))))
	if x != 0 {
		g = f
		goto d
	}
	f = f + 1
	l = l + 24
	goto l
k:
	h = q + g*24
	goto b
}
func Fn6614(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8462900, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f == -1 {
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
		i = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, uint32(h+-12))) = i
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn6619(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn3462(m, g, 8526769, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn6598(m, f+-64, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 3
	goto d
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, d, i, j, k, l int32
	_ = k
	if l1 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if e != 8 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-12))))
	if f&2 == 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	Fn3145(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = *(*int32)(unsafe.Add(b, uint32(h)+240))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i != 0 {
		goto e
	}
d:
	m.StepsLeft = a - 1
	Fn5353(m, 8495551, 0)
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
e:
	m.StepsLeft = a - 1
	k = Fn6586(m, l0+-64, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn6640(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3232(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn5095(m, d+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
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
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5072(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn6641(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8389030, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h+-40)))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6642(m, i, j)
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
a:
	m.StepsLeft = a
	return
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	e = h + -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, i)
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
	if c == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l + 1
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = l2 + 4
	g = k + -1
	goto d
}
func Fn6701(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn3462(m, f, 8389030, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn6702(m, i+-16, j, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 3
	goto d
}
func Fn6702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, d, l, n, o int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if e != 4 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(j) <= uint32(c) {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = k + c<<4
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn5140(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return l
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	m.StepsLeft = a
	return base.B2i32(o != 1)
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn6703(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[76]))
	if i != 0 {
		goto a
	}
	c = g
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn6706(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8388922, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn6707(m, h+-16, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6735(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k, l, n, o, p, q int32
	_ = p
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	c = l0 + 16
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g + -16
	m.StepsLeft = a - 1
	h = Fn6733(m, d, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	k = Fn6736(m, j, l1, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[224]))
	m.StepsLeft = a - 1
	p = Fn3385(m, o, 8447770, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6745(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, j, e, k, f, l, n, o, p, q, r int32
	_ = o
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
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c + -16
	m.StepsLeft = a - 1
	i = Fn6733(m, d, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if k == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto e
	}
d:
	l = 0
	n = *(*int32)(unsafe.Add(b, _consts[224]))
	m.StepsLeft = a - 1
	o = Fn3385(m, n, 8447742, l)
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
e:
	q = *(*int32)(unsafe.Add(b, uint32(c+-12)))
	m.StepsLeft = a - 1
	Fn6743(m, l1, f, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6750(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8388922, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	j = Fn6751(m, h, i, 0)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(l1))) = j
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6753(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8388922, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	j = Fn6754(m, h, i, 0)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(l1))) = j
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6755(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn3462(m, e, 8388922, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	j = Fn6751(m, h, i, 0)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(l1))) = j
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	if l2 == 0 {
		goto b
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8494068, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn5397(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn332(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
		*(*int32)(unsafe.Add(b, uint32(c)+88)) = 0
		*(*int32)(unsafe.Add(b, uint32(c)+72)) = l0
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10406112
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	if l2 == 0 {
		goto b
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8494068, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn5397(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn332(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
		*(*int32)(unsafe.Add(b, uint32(c)+88)) = 0
		*(*int32)(unsafe.Add(b, uint32(c)+72)) = l0
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10406944
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, e, l, f int32
	m.StepsLeft = b - 1
	c = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if k != 8 {
		f = 0
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		f = e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	m.StepsLeft = b
	return c
}
func Fn6808(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, e, l, c, f, n, g, h, i, j, o, p, q, r int32
	d = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == d {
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
	g = c
	h = c
	i = d
	j = c
c:
	m.StepsLeft = a - 1
	Fn3421(m, i, g, 0, h, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn6809(m, p)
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
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto d
	}
	g = 1
	h = 18
	i = 9
	j = f
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn6810(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, e, l, c, f, n, g, h, i, j, o, p, q int32
	d = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == d {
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
	g = c
	h = c
	i = d
	j = c
c:
	m.StepsLeft = a - 1
	Fn3421(m, i, g, 0, h, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto d
	}
	g = 1
	h = 18
	i = 9
	j = f
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn6812(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l int32
	_ = h
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f + d
	m.StepsLeft = a - 1
	h = Fn5312(m, c+12, 0, 8435115, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l1))) = l
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	_, _, _, _, _, _, _, _ = c, e, g, i, k, n, p, r
	*(*int32)(unsafe.Add(b, _consts[226])) = 3711
	m.StepsLeft = a - 1
	c = Fn6232(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6440(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6289(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6565(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6674(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6771(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6711(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6627(m, l0, l1)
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
}
func Fn6815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, e, l, n, o, p int32
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[227]))
	if c == f {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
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
	j = 0
	*(*int32)(unsafe.Add(b, _consts[227])) = j
c:
	k = 0
	e = *(*int32)(unsafe.Add(b, _consts[228]))
	if e == k {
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
	n = *(*int32)(unsafe.Add(b, _consts[228]))
	m.StepsLeft = a - 1
	Fn5411(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, _consts[228])) = p
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, d, e, j, f, k int32
	_ = h
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l2
	m.StepsLeft = a - 1
	h = Fn5312(m, b+12, 0, 8427446, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l5
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d != 0 {
		goto b
	}
	e = 8558065
c:
	m.StepsLeft = a - 1
	Fn6838(m, l0, e, l3, l4, l5)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	e = d
	goto c
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, z, g, e, S, j, A, B, k, T, l, C, D, n, U, o int32
	var E, F, p, V, G, f, c, d, W, q, u, X, H, I, J, v int32
	var w, r, h, i, s, K, Y, L, N, Z, O, aa, P, Q, x, R int32
	var ab, t int32
	y = 0
	z = -1
	g = l1 + 16
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g&3 == y {
		goto e
	}
	if e == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S != 0 {
		goto g
	}
	h = g
	i = e
b:
	s = h
	K = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if Y != 0 {
		goto i
	}
	N = s
j:
	if N != 0 {
		t = z
		goto c
	}
	m.StepsLeft = a - 1
	Z = Fn7216(m, g, 8581307)
	b = m.M
	a = m.StepsLeft
	O = g + Z
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aa != 0 {
		goto k
	}
	P = 0
l:
	if P != 0 {
		t = z
		goto c
	}
	if l1 != 0 {
		goto m
	}
	Q = 0
n:
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = Q
	x = 0
	R = *(*int32)(unsafe.Add(b, _consts[229]))
	if R == x {
		t = x
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[R].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	t = x
c:
	m.StepsLeft = a
	return t
d:
	N = 0
	goto j
a:
	if f == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W == 0 {
		w = c
		r = d
		goto f
	}
	if uint32(d) < 4 {
		w = c
		r = d
		goto f
	}
	q = c
	u = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = *(*int32)(unsafe.Add(b, uint32(q)))
	H = X ^ 0
	I = -2139062144
	if (16843008-H|H)&I != I {
		h = q
		i = u
		goto b
	}
	J = q + 4
	v = u + -4
	if 3 < uint32(v) {
		q = J
		u = v
		goto p
	}
	w = J
	r = v
f:
	if r == 0 {
		goto d
	}
	h = w
	i = r
	goto b
e:
	f = base.B2i32(e != y)
	c = g
	d = e
	goto a
g:
	j = e + -1
	A = 0
	B = base.B2i32(j != A)
	k = l1 + 17
	if k&3 == A {
		f = B
		c = k
		d = j
		goto a
	}
	if j == 0 {
		f = B
		c = k
		d = j
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if T == 0 {
		h = k
		i = j
		goto b
	}
	l = e + -2
	C = 0
	D = base.B2i32(l != C)
	n = l1 + 18
	if n&3 == C {
		f = D
		c = n
		d = l
		goto a
	}
	if l == 0 {
		f = D
		c = n
		d = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		h = n
		i = l
		goto b
	}
	o = e + -3
	E = 0
	F = base.B2i32(o != E)
	p = l1 + 19
	if p&3 == E {
		f = F
		c = p
		d = o
		goto a
	}
	if o == 0 {
		f = F
		c = p
		d = o
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V == 0 {
		h = p
		i = o
		goto b
	}
	G = e + -4
	f = base.B2i32(G != 0)
	c = l1 + 20
	d = G
	goto a
i:
	L = K + -1
	if L != 0 {
		s = s + 1
		K = L
		goto h
	}
	goto d
k:
	P = O
	goto l
m:
	Q = l1 + 16
	goto n
o:
	m.StepsLeft = a
	return 0
}
func Fn6879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, c, d, n, e, f, g, h int32
	if l1 == 0 {
		goto a
	}
	if base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[230]))
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn2813(m, l1+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		h = -1
		goto d
	}
b:
	d = l3 + l2
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n != 0 {
		goto f
	}
	e = 0
g:
	f = e
	g = d
h:
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	h = 0
d:
	m.StepsLeft = a
	return h
a:
	c = l3 + l2
	if l1 != 0 {
		d = c
		goto e
	}
	f = 0
	g = c
	goto h
c:
	m.StepsLeft = a
	return 0
f:
	e = l1 + 16
	goto g
}
func Fn6897(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var y, f, z, g, A, n, h, B, i, c, o, p, q, r, j, s int32
	var t, u, k, v, w, C, d, e, D, E, l, F, x, G int32
	_ = D
	if l0&3 == 0 {
		c = l0
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 0 {
		goto c
	}
	e = l0 - l0
d:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[231]))
	l = *(*int32)(unsafe.Add(a, _consts[232]))
	if !(uint32(e) < uint32(8388608-(E+l))) {
		F = 1
		*(*uint8)(unsafe.Add(a, _consts[233])) = uint8(F)
		m.StepsLeft = b
		return
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, l+19646080, l0, e)
e:
	x = l + e
	G = 10
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[234]))) = uint8(G)
	*(*int32)(unsafe.Add(a, _consts[232])) = x + 1
	m.StepsLeft = b
	return
b:
	e = d - l0
	goto d
a:
	o = c + -5
	p = c + -4
f:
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
		goto f
	}
	u = r
	k = j
g:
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
		goto g
	}
	d = w
	goto b
c:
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
	goto a
}
func Fn6898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	_ = d
	d = 0
	c = *(*int32)(unsafe.Add(b, _consts[231]))
	e = *(*int32)(unsafe.Add(b, _consts[232]))
	if uint32(8388608-(c+e)) < uint32(l1) {
		f = 1
		*(*uint8)(unsafe.Add(b, _consts[233])) = uint8(f)
		m.StepsLeft = a - 1
		Fn5330(m, 8515279, 12)
		b = m.M
		a = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = a
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l1 == 0 {
		} else {
			base.MemoryCopy(m, c+11257464, l0, l1)
		}
		*(*int32)(unsafe.Add(b, _consts[231])) = c + l1
		m.StepsLeft = a
		return l1
	}
}
func Fn6909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, h, f, g, i int32
	b = l2
	if 2147483639 <= uint32(b) {
		goto a
	}
	if 10 < uint32(b) {
		goto b
	}
	*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(b)
	f = l0
c:
	g = b + 1
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l1, g)
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6905(m)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = b & 2147483640
	m.StepsLeft = a - 1
	e = Fn6917(m, d+8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(c, uint32(l0)+8)) = d + -2147483640
		*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(c, uint32(l0))) = e
		f = e
		goto c
	}
e:
	m.StepsLeft = a
	return
}
func Fn6915(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, c, h, i, j, k, l, n int32
	_, _, _ = h, j, l
	e = m.G0
	d = e - 16
	m.G0 = d
	f = m.G1
	g = m.G2
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	h = Fn7176(m, f+8570235, 11, 1, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	m.StepsLeft = a - 1
	j = Fn6910(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn7170(m, 10, c)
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
	return
}
func Fn6931(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l0 == 0 {
	} else {
		*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
		m.StepsLeft = a - 1
		h = Fn6949(m, 0, 1000, b+8)
		c = m.M
		a = m.StepsLeft
		d = *(*int64)(unsafe.Add(c, uint32(b)+8))
		e = 1000000000
		f = base.I64_div_u_s(d, e)
		*(*int64)(unsafe.Add(c, uint32(l0))) = f
		i = base.I32_div_u_s(base.I32_wrap_i64(d-f*e), int32(1000))
		*(*int64)(unsafe.Add(c, uint32(l0)+8)) = base.I64_extend_i32_u(i)
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return 0
}
func Fn6939(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, c, e int32
	var h, f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	c = Fn6961(m, l0, l1, l2&255, b+8)
	d = m.M
	a = m.StepsLeft
	if c == 0 {
		h = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = h
	} else {
		if c == 76 {
			e = 70
		} else {
			e = c
		}
		*(*int32)(unsafe.Add(d, _consts[16])) = e
		f = -1
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn6959(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d == 0 {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	} else {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[16])) = e
		f = -1
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn6943(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, C, d, k, l, D, b, E, n, o, F, G, H, p, i, q int32
	var e, r, f, s, t, j, u, v, w, x, y, z, A, B, g int64
	h = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	k = 1000000
	l = base.I32_div_u_s(l0, k)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (l0 - l*k) * 1000
	D = m.G0
	b = D - 112
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(h)
	E = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 999999999 < uint32(n) {
		i = 28
	} else {
		r = *(*int64)(unsafe.Add(a, uint32(d)))
		if r < 0 {
			g = e
		} else {
			o = 0
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
			f = 0
			m.StepsLeft = c - 1
			Fn6927(m, b, r, f, 1000000000, f, b+20)
			a = m.M
			c = m.StepsLeft
			s = -1
			t = *(*int64)(unsafe.Add(a, uint32(b)+8))
			j = f - t&1
			F = *(*int32)(unsafe.Add(a, uint32(b)+20))
			if base.B2i32(j^t != f)|base.B2i32(F != o) != 0 {
				g = s
			} else {
				if j < 0 {
					g = s
				} else {
					u = -1
					v = *(*int64)(unsafe.Add(a, uint32(b)))
					w = v + base.I64_extend_i32_u(n)
					x = 0
					y = base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(v))) + j
					z = x - y&1
					if z < x {
						A = u
					} else {
						A = w
					}
					if z^y != 0 {
						B = u
					} else {
						B = A
					}
					g = B
				}
			}
		}
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
		m.StepsLeft = c - 1
		G = Fn6975(m, b+64, b+24, 1, b+60)
		a = m.M
		c = m.StepsLeft
		H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
		if (G|H)&65535 != 0 {
			p = 58
		} else {
			p = 0
		}
		i = p
	}
	m.G0 = b + 112
	if i == 0 {
		q = h
	} else {
		*(*int32)(unsafe.Add(a, _consts[16])) = i
		q = -1
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return q
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn6964(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d == 0 {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	} else {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[16])) = e
		f = -1
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn6982(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, c, e int32
	var h, f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	c = Fn6963(m, l0, b+8)
	d = m.M
	a = m.StepsLeft
	if c == 0 {
		h = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = h
	} else {
		if c == 76 {
			e = 70
		} else {
			e = c
		}
		*(*int32)(unsafe.Add(d, _consts[16])) = e
		f = -1
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn7006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, A, j, f, B, C, g, D, h, E, o, i, F, k, d, p int32
	var q, r, s, l, t, u, v, n, w, x, G, e, y, H, I, z int32
	_ = I
	b = *(*int32)(unsafe.Add(c, _consts[15]))
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn7221(m, b)
	c = m.M
	a = m.StepsLeft
	j = A + 1
	m.StepsLeft = a - 1
	f = Fn7235(m, j)
	c = m.M
	a = m.StepsLeft
	if f == 0 {
		goto c
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, f, b, j)
c:
	if f != 0 {
		z = f
		goto d
	}
	B = 0
	*(*int32)(unsafe.Add(c, _consts[16])) = 48
	m.StepsLeft = a
	return B
d:
	m.StepsLeft = a
	return z
e:
	if b&3 == 0 {
		d = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if C != 0 {
		goto f
	}
	y = b - b
g:
	if !(uint32(y+1) <= uint32(l1)) {
		H = 0
		*(*int32)(unsafe.Add(c, _consts[16])) = 68
		m.StepsLeft = a
		return H
	}
	m.StepsLeft = a - 1
	I = Fn7214(m, l0, b)
	c = m.M
	a = m.StepsLeft
	z = l0
	goto d
b:
	y = e - b
	goto g
a:
	p = d + -5
	q = d + -4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(c, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto h
	}
	v = s
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	G = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if G != 0 {
		v = x
		n = n + w
		goto i
	}
	e = x
	goto b
f:
	g = b + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if D == 0 {
		e = g
		goto b
	}
	h = b + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if E == 0 {
		e = h
		goto b
	}
	o = 3
	i = b + o
	if i&o == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if F == 0 {
		e = i
		goto b
	}
	k = b + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
	goto a
}
func Fn7007(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, f, i, j, d, k, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn6952(m, l0, b+8)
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
	k = 0
	*(*int32)(unsafe.Add(c, _consts[16])) = d
	g = k
	goto b
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, d, n, o, A, p, q, g, B, r, h, e, C, s int32
	var t, i, D, j, E, F, u, v, k, G, H, l, w, I, x, J int32
	var K, L, f int32
	_, _, _, _ = B, E, H, L
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	z = m.G0
	d = z - 16
	m.G0 = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch n + -46 {
	case 0:
		goto e
	case 1:
		l = l0
		goto a
	default:
	}
	if n != 0 {
		g = l0
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	if q != 0 {
		l = q
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[16])) = 48
	f = -1
b:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return f
g:
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	J = Fn7221(m, x)
	a = m.M
	b = m.StepsLeft
	if uint32(I) < uint32(J+1) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	L = Fn7215(m, K, x)
	a = m.M
	b = m.StepsLeft
	f = w
	goto b
a:
	m.StepsLeft = b - 1
	w = Fn7029(m, l, l1, d+12)
	a = m.M
	b = m.StepsLeft
	if w != -1 {
		goto g
	}
	f = -1
	goto b
c:
	B = 0
	r = *(*int32)(unsafe.Add(a, _consts[236]))
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	e = Fn7221(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C = Fn7221(m, g)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	t = base.B2i32(s != 47)
	i = e + C + t + 1
	D = *(*int32)(unsafe.Add(a, _consts[237]))
	if uint32(i) <= uint32(D) {
		u = r
		v = h
		goto i
	}
	m.StepsLeft = b - 1
	j = Fn7241(m, r, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto f
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[237])) = i
	*(*int32)(unsafe.Add(a, _consts[236])) = j
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	u = j
	v = F
i:
	m.StepsLeft = b - 1
	k = Fn7215(m, u, v)
	a = m.M
	b = m.StepsLeft
	if s == 47 {
		goto j
	}
	G = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(G)
j:
	m.StepsLeft = b - 1
	H = Fn7215(m, k+e+t, g)
	a = m.M
	b = m.StepsLeft
	l = k
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o == 0 {
		goto d
	}
	if o == 47 {
		goto k
	}
	p = 0
l:
	g = l0 + p
	goto c
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if A == 0 {
		goto d
	}
	p = 2
	goto l
h:
	*(*int32)(unsafe.Add(a, _consts[16])) = 68
	f = -1
	goto b
}
func Fn7035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, e, f, g, j, k, h int32
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	e = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	f = Fn6978(m, l0, d, c+12)
	a = m.M
	b = m.StepsLeft
	if f == d {
		g = *(*int32)(unsafe.Add(a, uint32(l2)))
		if g == 0 {
		} else {
			base.MemoryFill(m, l1, int32(0), g)
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = 16
		j = 0
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(j)
		k = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = k
	} else {
		*(*int32)(unsafe.Add(a, _consts[16])) = f
		h = e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return h
}
func Fn7061(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, aa, u, v, w, x, j, y, k, z, A, l, B, C int64
	var D, E, F, G, H, d, I, ab, e, n, J, ac, f, o, K, ad int32
	var g, L, b, p, N, O, P, q, Q, h, R, ae, r, S, T, U int32
	var V, i, af, W, X, ag, Y, s, ah, Z int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(t+-67908586878892801) < 18310926899920143615 {
		goto b
	}
	D = l1 + 32
	E = l1 + 36
	F = l1 + 40
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
c:
	if E == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
d:
	if F == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 10415750
e:
	aa = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	u = t + aa
	G = -1
	if uint64(u+-67908586878892801) < 18310926899920143615 {
		s = G
		goto a
	}
	v = u + -951868800
	w = 86400
	x = base.I64_div_s(v, w)
	j = v - x*w
	y = 63
	k = j>>(uint(y)%64) + x
	z = 146097
	A = base.I64_div_s(k, z)
	l = k - A*z
	H = base.I32_wrap_i64(l)
	if l < 0 {
		goto f
	}
	d = H
g:
	I = 36524
	ab = base.I32_div_u_s(d, I)
	if uint32(d+-146096) < uint32(I) {
		goto h
	}
	e = ab
i:
	n = e*-36524 + d
	J = 1461
	ac = base.I32_div_s(n, J)
	if uint32(n+-36525) < uint32(J) {
		goto j
	}
	f = ac
k:
	o = f*-1461 + n
	K = 365
	ad = base.I32_div_s(o, K)
	if uint32(o+-1460) < uint32(K) {
		goto l
	}
	g = ad
m:
	L = 31
	B = base.I64_rem_s(k+3, int64(7))
	b = g*-365 + o
	if b < L {
		h = 0
		R = b
		goto n
	}
	p = 0
	N = L
	O = b
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = p + 1
	q = O - N
	Q = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[238]))))
	if Q <= q {
		p = P
		N = Q
		O = q
		goto o
	}
	h = P
	R = q
n:
	ae = base.B2i32(9 < uint32(h))
	C = (l>>(uint(y)%64)+A)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ae)
	if uint64(C+-2147483548) < 18446744069414584320 {
		s = G
		goto a
	}
	r = 0
	if b < 306 {
		goto p
	}
	S = b + -306
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = S
	T = base.I32_wrap_i64(B)
	if B < 0 {
		goto r
	}
	U = T
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R + 1
	V = base.I32_wrap_i64(j)
	if j < 0 {
		goto t
	}
	i = V
u:
	af = base.I32_div_u_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(C) + 100
	W = 60
	X = base.I32_div_u_s(i, W)
	ag = base.I32_rem_u_s(X, W)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ag
	if 9 < uint32(h) {
		goto v
	}
	Y = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Y + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - X*60
	s = 0
a:
	if -1 < s {
		Z = l1
		goto x
	}
b:
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = 61
	Z = ah
x:
	m.StepsLeft = c
	return Z
f:
	d = H + 146097
	goto g
h:
	e = 3
	goto i
j:
	f = 24
	goto k
l:
	g = 3
	goto m
p:
	S = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
	goto q
r:
	U = T + 7
	goto s
t:
	i = V + 86400
	goto u
v:
	Y = -10
	goto w
}
func Fn7146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if e < l2 {
		m.StepsLeft = a - 1
		f = Fn6959(m, l0, l1, l2, b+12)
		c = m.M
		a = m.StepsLeft
		if f == 0 {
			h = *(*int32)(unsafe.Add(c, uint32(b)+12))
			d = h
		} else {
			*(*int32)(unsafe.Add(c, _consts[16])) = f
			d = -1
		}
	} else {
		*(*int32)(unsafe.Add(c, _consts[16])) = 28
		d = e
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn7149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, f, g, i, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	e = -1
	if e < l2 {
		f = 0
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = f
		m.StepsLeft = a - 1
		g = Fn6964(m, l0, l1, l2, b+12)
		c = m.M
		a = m.StepsLeft
		if g == f {
			i = *(*int32)(unsafe.Add(c, uint32(b)+12))
			d = i
		} else {
			*(*int32)(unsafe.Add(c, _consts[16])) = g
			d = -1
		}
	} else {
		*(*int32)(unsafe.Add(c, _consts[16])) = 28
		d = e
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn7152(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c + -1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
		b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
	return -1
}
func Fn7161(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, p, g, h, i, q, j, d, k, l, r, n, e, f, o int32
	_ = p
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	p = base.B2i32(b == 114)
	if b == 114 {
		g = 67108864
	} else {
		g = 268435456
	}
	h = 43
	m.StepsLeft = a - 1
	i = Fn7212(m, l0, h)
	c = m.M
	a = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if q == h {
		j = i
	} else {
		j = 0
	}
	if j != 0 {
		d = 335544320
	} else {
		d = g
	}
	k = 120
	m.StepsLeft = a - 1
	l = Fn7212(m, l0, k)
	c = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if r == k {
		n = l
	} else {
		n = 0
	}
	if n != 0 {
		e = d | 16384
	} else {
		e = d
	}
	if b == 114 {
		f = e
	} else {
		f = e | 4096
	}
	if b == 119 {
		o = f | 32768
	} else {
		o = f
	}
	m.StepsLeft = a
	return o | base.B2i32(b == 97)
}
func Fn7162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, j, x, S, g, k, T, y, z, A, l, B, n, C, D, h int32
	var E, U, F, G, V, f, W, H, X, o, Y, p, q, I, Z, r int32
	var J, K, aa, ab, d, ac, e, s, ad, ae, c, L, af, t, u, ag int32
	var ah, ai, N, O, aj, P, Q, ak, al, i, R, v int32
	_, _, _ = W, ah, aj
	w = 8515888
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	x = 4
	S = int32(*(*uint8)(unsafe.Add(b, _consts[239])))
	if S == j&255 {
		B = w
		n = x
		goto e
	}
	g = w
	k = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)))
	y = T ^ j&255*16843009
	z = -2139062144
	if (16843008-y|y)&z != z {
		C = g
		D = k
		goto g
	}
	A = g + 4
	l = k + -4
	if 3 < uint32(l) {
		g = A
		k = l
		goto f
	}
	B = A
	n = l
e:
	if n == 0 {
		goto a
	}
	C = B
	D = n
g:
	h = C
	E = D
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if U != j&255 {
		goto i
	}
	G = h
j:
	if G == 0 {
		V = 0
		*(*int32)(unsafe.Add(b, _consts[16])) = 28
		m.StepsLeft = a
		return V
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	W = base.B2i32(f == 114)
	if f == 114 {
		goto k
	}
	H = 268435456
l:
	m.StepsLeft = a - 1
	X = Fn7211(m, l1, 43)
	b = m.M
	a = m.StepsLeft
	if X != 0 {
		goto m
	}
	o = H
n:
	m.StepsLeft = a - 1
	Y = Fn7211(m, l1, 120)
	b = m.M
	a = m.StepsLeft
	if Y != 0 {
		goto o
	}
	p = o
p:
	if f == 114 {
		goto q
	}
	q = p | 4096
r:
	if f == 119 {
		goto s
	}
	I = q
t:
	Z = m.G0
	r = Z - 16
	m.G0 = r
	m.StepsLeft = a - 1
	J = Fn7001(m, l0, r+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	K = -1
	if J != K {
		goto u
	}
	*(*int32)(unsafe.Add(b, _consts[16])) = 44
	d = K
v:
	m.G0 = r + 16
	if d < 0 {
		v = 0
		goto b
	}
	ac = m.G0
	e = ac - 32
	m.G0 = e
	s = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a - 1
	ad = Fn7206(m, 8515888, s, 4)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		goto w
	}
	ae = 0
	*(*int32)(unsafe.Add(b, _consts[16])) = 28
	i = ae
c:
	m.G0 = e + 32
	if i != 0 {
		v = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	R = Fn6950(m, d)
	b = m.M
	a = m.StepsLeft
	if R != 0 {
		goto x
	}
y:
	v = 0
b:
	m.StepsLeft = a
	return v
a:
	G = 0
	goto j
i:
	F = E + -1
	if F != 0 {
		h = h + 1
		E = F
		goto h
	}
	goto a
k:
	H = 67108864
	goto l
m:
	o = 335544320
	goto n
o:
	p = o | 16384
	goto p
q:
	q = p
	goto r
s:
	I = q | 32768
	goto t
u:
	aa = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	ab = Fn6984(m, J, aa, I|base.B2i32(f == 97))
	b = m.M
	a = m.StepsLeft
	d = ab
	goto v
w:
	m.StepsLeft = a - 1
	c = Fn7235(m, 1144)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		i = 0
		goto c
	}
	L = 0
	base.MemoryFill(m, c, L, int32(112))
	m.StepsLeft = a - 1
	af = Fn7211(m, l1, 43)
	b = m.M
	a = m.StepsLeft
	if af != 0 {
		u = L
		goto z
	}
	if s == 114 {
		goto A
	}
	t = 4
B:
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	u = t
z:
	m.StepsLeft = a - 1
	ag = Fn7211(m, l1, 101)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		N = s
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 1
	m.StepsLeft = a - 1
	ah = Fn6924(m, d, 2, e+16)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	N = ai
C:
	if N&255 != 97 {
		Q = u
		goto D
	}
	m.StepsLeft = a - 1
	O = Fn6924(m, d, 3, 0)
	b = m.M
	a = m.StepsLeft
	if O&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = O | 1
	m.StepsLeft = a - 1
	aj = Fn6924(m, d, 4, e)
	b = m.M
	a = m.StepsLeft
E:
	P = u | 128
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	Q = P
D:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c + 120
	if Q&8 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ak = Fn7007(m, d)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 3803
	m.StepsLeft = a - 1
	al = Fn7180(m, c)
	b = m.M
	a = m.StepsLeft
	i = al
	goto c
A:
	t = 8
	goto B
x:
	*(*int32)(unsafe.Add(b, _consts[16])) = R
	goto y
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if l2 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e | 64
	c = 0
d:
	return c
c:
	if 1 < uint32(l2) {
		c = b
		goto d
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l3) < 8 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3 + -8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + 8
b:
	if l2 != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10
	goto a
}
func Fn7194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	d := m.M
	var z, a, i, P, j, A, B, k, Q, l, C, D, n, R, o, E int32
	var F, G, p, S, H, f, b, c, T, r, v, U, I, J, K, w int32
	var x, s, g, h, t, L, V, N, y, u, q, O int32
	z = 0
	a = *(*int32)(unsafe.Add(d, uint32(l0)+68))
	i = l2 + 256
	if a&3 == z {
		goto d
	}
	if i == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if P != 0 {
		goto f
	}
	g = a
	h = i
b:
	t = g
	L = h
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	V = int32(*(*uint8)(unsafe.Add(d, uint32(t))))
	if V != 0 {
		goto h
	}
	y = t
i:
	if y != 0 {
		goto j
	}
	u = i
k:
	if uint32(u) < uint32(l2) {
		goto l
	}
	q = l2
m:
	if q == 0 {
		goto n
	}
	base.MemoryCopy(m, l1, a, q)
n:
	O = a + u
	*(*int32)(unsafe.Add(d, uint32(l0)+68)) = O
	*(*int32)(unsafe.Add(d, uint32(l0)+8)) = O
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = a + q
	m.StepsLeft = e
	return q
c:
	y = 0
	goto i
a:
	if f == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if T == 0 {
		x = b
		s = c
		goto e
	}
	if uint32(c) < 4 {
		x = b
		s = c
		goto e
	}
	r = b
	v = c
o:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	U = *(*int32)(unsafe.Add(d, uint32(r)))
	I = U ^ 0
	J = -2139062144
	if (16843008-I|I)&J != J {
		g = r
		h = v
		goto b
	}
	K = r + 4
	w = v + -4
	if 3 < uint32(w) {
		r = K
		v = w
		goto o
	}
	x = K
	s = w
e:
	if s == 0 {
		goto c
	}
	g = x
	h = s
	goto b
d:
	f = base.B2i32(i != z)
	b = a
	c = i
	goto a
f:
	j = l2 + 255
	A = 0
	B = base.B2i32(j != A)
	k = a + 1
	if k&3 == A {
		f = B
		b = k
		c = j
		goto a
	}
	if j == 0 {
		f = B
		b = k
		c = j
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(k))))
	if Q == 0 {
		g = k
		h = j
		goto b
	}
	l = l2 + 254
	C = 0
	D = base.B2i32(l != C)
	n = a + 2
	if n&3 == C {
		f = D
		b = n
		c = l
		goto a
	}
	if l == 0 {
		f = D
		b = n
		c = l
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if R == 0 {
		g = n
		h = l
		goto b
	}
	o = l2 + 253
	E = 0
	F = base.B2i32(o != E)
	G = 3
	p = a + G
	if p&G == E {
		f = F
		b = p
		c = o
		goto a
	}
	if o == 0 {
		f = F
		b = p
		c = o
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if S == 0 {
		g = p
		h = o
		goto b
	}
	H = l2 + 252
	f = base.B2i32(H != 0)
	b = a + 4
	c = H
	goto a
h:
	N = L + -1
	if N != 0 {
		t = t + 1
		L = N
		goto g
	}
	goto c
j:
	u = y - a
	goto k
l:
	q = u
	goto m
}
func Fn7203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, d, f, g, h, i int32
	var j int64
	e = m.G0
	a = e - 112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = d
	m.StepsLeft = c - 1
	j = Fn7189(m, a, l2, 1, 4294967295)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if l1 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+40))
		i = *(*int32)(unsafe.Add(b, uint32(a)+96))
		*(*int32)(unsafe.Add(b, uint32(l1))) = l0 + (g - h) + i
	}
	m.G0 = a + 112
	m.StepsLeft = c
	return base.I32_wrap_i64(j)
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, d, f, g, h, i int32
	var j int64
	e = m.G0
	a = e - 112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = d
	m.StepsLeft = c - 1
	j = Fn7189(m, a, l2, 1, 2147483648)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if l1 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+40))
		i = *(*int32)(unsafe.Add(b, uint32(a)+96))
		*(*int32)(unsafe.Add(b, uint32(l1))) = l0 + (g - h) + i
	}
	m.G0 = a + 112
	m.StepsLeft = c
	return base.I32_wrap_i64(j)
}
func Fn7213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, b, k, h, i, j, c, l, d, e int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if b == 0 {
		d = g
		e = b
		goto a
	}
	if b != g&255 {
		d = g
		e = b
		goto a
	}
	k = 1
	h = l0 + k
	i = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if c == 0 {
		d = j
		e = c
		goto a
	}
	l = 1
	if c == j&255 {
		h = h + l
		i = i + l
		goto b
	}
	d = j
	e = c
a:
	m.StepsLeft = a
	return e - d&255
}
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var o, p, q, r, E, F, b, G, f, H, g, I, s, h, J, i int32
	var d, t, u, v, w, j, x, y, z, k, A, B, K, e, l, n int32
	var L, C, D int32
	o = *(*int32)(unsafe.Add(c, _consts[240]))
	if o != 0 {
		q = o
		goto d
	}
	p = 28034768
	*(*int32)(unsafe.Add(c, _consts[240])) = p
	q = p
d:
	if 76 < uint32(l0) {
		goto e
	}
	r = l0
f:
	E = int32(*(*uint16)(unsafe.Add(c, uint32(r<<1)+uint32(_consts[241]))))
	F = *(*int32)(unsafe.Add(c, uint32(q)+20))
	m.StepsLeft = a - 1
	b = Fn7088(m, E+10414028, F)
	c = m.M
	a = m.StepsLeft
	if b&3 == 0 {
		d = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if G != 0 {
		goto g
	}
	l = b - b
h:
	if uint32(l) < uint32(l2) {
		goto i
	}
	if l2 == 0 {
		D = 68
		goto c
	}
	n = l2 + -1
	if n == 0 {
		goto j
	}
	base.MemoryCopy(m, l1, b, n)
j:
	L = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+n))) = uint8(L)
	m.StepsLeft = a
	return 68
c:
	m.StepsLeft = a
	return D
i:
	C = l + 1
	if C == 0 {
		goto k
	}
	base.MemoryCopy(m, l1, b, C)
k:
	D = 0
	goto c
e:
	r = 0
	goto f
b:
	l = e - b
	goto h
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
	j = u + v
	x = *(*int32)(unsafe.Add(c, uint32(j)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = j
		goto l
	}
	z = w
	k = j
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	K = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if K != 0 {
		z = B
		k = k + A
		goto m
	}
	e = B
	goto b
g:
	f = b + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if H == 0 {
		e = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if I == 0 {
		e = g
		goto b
	}
	s = 3
	h = b + s
	if h&s == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if J == 0 {
		e = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
	goto a
}
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, N, f, k, O, l, n, B, P, C, D, E, o, p, Q int32
	var q, F, r, g, R, s, c, S, G, T, d, t, U, V, u, v int32
	var H, W, I, J, K, w, x, X, y, L, h, z, Y, Z int32
	var i, j int64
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
	N = m.G0
	f = N - 32
	i = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 0 {
		goto e
	}
	s = 0
c:
	c = e + s
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S == 0 {
		G = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = G
		m.StepsLeft = b
		return G
	}
	T = m.G0
	d = T - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 0 {
		goto g
	}
f:
	m.StepsLeft = b - 1
	V = Fn7212(m, c, base.I32_extend8_s(t))
	a = m.M
	b = m.StepsLeft
	h = V
a:
	m.G0 = d + 32
	z = c + (h - c)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Y == 0 {
		goto h
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + 1
	m.StepsLeft = b
	return c
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if O == 0 {
		goto i
	}
	l = l1 + 1
	n = k
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = f + int32(uint32(n)>>3)&28
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(P) | int64(C<<(uint(n)%32)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if D != 0 {
		l = l + C
		n = D
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == 0 {
		r = e
		goto d
	}
	o = e
	p = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(p)>>3)&28)))
	if int32(uint32(Q)>>(uint(p)%32))&1 == 0 {
		r = o
		goto d
	}
	q = o + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F != 0 {
		o = q
		p = F
		goto k
	}
	r = q
d:
	s = r - e
	goto c
i:
	g = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	if R == k {
		g = g + 1
		goto l
	}
	s = g + 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return c
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	u = l1 + 1
	v = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = d + int32(uint32(v)>>3)&28
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(W) | int64(I<<(uint(v)%32)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J != 0 {
		u = u + I
		v = J
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		h = c
		goto a
	}
	w = c
	x = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(x)>>3)&28)))
	if int32(uint32(X)>>(uint(x)%32))&1 != 0 {
		h = w
		goto a
	}
	y = w + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if L != 0 {
		w = y
		x = L
		goto n
	}
	h = y
	goto a
}
func Fn7234(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		return base.MemorySize(m) * 65536
	}
	a = 65536
	b = base.I32_div_u_s(l0, a)
	if l0-b*a != 0 {
		goto a
	}
	if l0 <= -1 {
		goto a
	}
	c = base.MemoryGrow(m, b)
	d = m.M
	if c != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(d, _consts[16])) = 48
	return -1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return c * 65536
}
func Fn7240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var d int64
	var e, f, b, c, h int32
	if l0 != 0 {
		d = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		e = base.I32_wrap_i64(d)
		if uint32(l1|l0) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(d)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	} else {
		b = 0
	}
	m.StepsLeft = a - 1
	c = Fn7236(m, b)
	g = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(g, uint32(c+-4))))
		if h&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, o, w, x, p, y, h, k, d, N, f, i, g, q, z, A int32
	var B, C, D, c, j, r, O, P, l, E, F, Q, R, G, S, e int32
	var s, t, H, I, J, K, T, u, v, n int32
	if l1 != 16 {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn7236(m, l2)
	a = m.M
	b = m.StepsLeft
	v = L
f:
	if v != 0 {
		goto g
	}
	m.StepsLeft = b
	return 48
a:
	m.StepsLeft = b
	return n
e:
	o = 28
	if l1&3 != 0 {
		n = o
		goto a
	}
	w = int32(uint32(l1) >> 2)
	if w == 0 {
		n = o
		goto a
	}
	if 1 < uint32(base.I32_popcnt(w)) {
		n = o
		goto a
	}
	if !(uint32(l2) <= uint32(-64-l1)) {
		m.StepsLeft = b
		return 48
	}
	x = 16
	if uint32(x) < uint32(l1) {
		goto h
	}
	p = x
i:
	y = 16
	if uint32(y) < uint32(p) {
		goto j
	}
	h = y
k:
	if h&(h+-1) != 0 {
		goto l
	}
	d = h
m:
	if uint32(l2) < uint32(-64-d) {
		goto n
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = 48
	u = N
b:
	v = u
	goto f
h:
	p = l1
	goto i
l:
	k = 32
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(h) {
		k = k << 1
		goto o
	}
	d = k
	goto m
j:
	h = p
	goto k
n:
	if uint32(l2) < 11 {
		goto p
	}
	f = (l2 + 19) & -16
q:
	m.StepsLeft = b - 1
	i = Fn7236(m, d+f+12)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		u = 0
		goto b
	}
	g = i + -8
	if (d+-1)&i != 0 {
		goto r
	}
	e = g
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&3 == 0 {
		goto d
	}
	t = s & -8
	if uint32(t) <= uint32(f+16) {
		goto d
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f | s&H | 2
	I = e + f
	J = t - f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = J | 3
	K = e + t
	T = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = T | H
	m.StepsLeft = b - 1
	Fn7242(m, I, J)
	a = m.M
	b = m.StepsLeft
d:
	u = e + 8
	goto b
p:
	f = 16
	goto q
r:
	q = i + -4
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = -8
	B = 0
	C = (i+d+-1)&(B-d) + A
	if 15 < uint32(C-g) {
		goto s
	}
	D = d
t:
	c = C + D
	j = c - g
	r = z&A - j
	if z&3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + j
	e = c
	goto c
s:
	D = B
	goto t
u:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = 1
	E = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r | P&l | E
	F = c + r
	Q = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q | l
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j | R&l | E
	G = g + j
	S = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = S | l
	m.StepsLeft = b - 1
	Fn7242(m, g, j)
	a = m.M
	b = m.StepsLeft
	e = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	n = 0
	goto a
}
func Fn7248(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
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
func Fn7260(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64)) | l2<<(uint(c)%64)
		}
	} else {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn7264(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
	i = h&b + c*f
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l4*l1 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = i<<(uint(a)%64) | g&b
	return
}
