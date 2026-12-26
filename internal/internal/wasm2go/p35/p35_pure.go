package p35

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p29"
	"unsafe"
)

func Fn41(m *base.Module, l0 int32) int64 {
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 0
}
func Fn43(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn46(m *base.Module, l0 int32, l1 int64) {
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
			h = Fn6158(m, e, g)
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
		o = Fn6155(m, i)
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
func Fn52(m *base.Module, l0 int32, l1 int32) {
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
			h = Fn6158(m, e, g)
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
		k = Fn6155(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
	}
	m.StepsLeft = a
	return
}
func Fn66(m *base.Module, l0 int32, l1 int32) {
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
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	goto e
}
func Fn78(m *base.Module, l0 int32) int32 {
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
	c = Fn75(m, d)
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
	l = Fn2533(m, c)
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
	g = Fn4430(m)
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
func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k int32
	m.StepsLeft = a - 1
	Fn82(m, l0, l1, l2, l4, l5)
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
func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	m.StepsLeft = a - 1
	Fn80(m, l0, l1, l2, l3, l5, l6)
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
func Fn85(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn4609(m, e)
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
	j = Fn4614(m, e)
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
func Fn87(m *base.Module, l0 int32) {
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	c = d
	goto a
}
func Fn93(m *base.Module, l0 int32) int32 {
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
	Fn4547(m, 1, 8390999, 0)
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
	c = Fn6155(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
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
func Fn102(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn103(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn112(m *base.Module, l0 int32) int32 {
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
	h = Fn93(m, b)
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
func Fn113(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn118(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))))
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
func Fn135(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, c, f, g, n, o, d, h, p, q, i, j, r, s, k int32
	var t, u, v, w, x, y int32
	_, _ = u, x
	if l1 == 1 {
		goto d
	}
e:
	e = 20
f:
	c = *(*int32)(unsafe.Add(b, uint32(e+l0)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f == 4 {
		goto g
	}
	d = f
h:
	if d == 3 {
		goto i
	}
	i = d
j:
	if i == 2 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	s = Fn6121(m, c+16)
	b = m.M
	a = m.StepsLeft
	k = base.B2i32(s != 0)
m:
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[3]))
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
	w = *(*int32)(unsafe.Add(b, _consts[3]))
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
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if l != 0 {
		e = 24
		goto f
	}
	goto e
a:
	k = 1
	goto m
g:
	g = 4
	m.StepsLeft = a - 1
	n = Fn4385(m, c+16, g, 8477836, g)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = o
	goto h
i:
	h = 3
	m.StepsLeft = a - 1
	p = Fn4385(m, c+16, h, 8421599, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = q
	goto j
k:
	j = 2
	m.StepsLeft = a - 1
	r = Fn4385(m, c+16, j, 8456007, j)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto a
	}
	goto l
c:
	m.StepsLeft = a
	return
}
func Fn147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = b - 1
		Fn2805(m)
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
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		d = 8429110
		goto a
	}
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
		goto b
	}
	d = 8429363
a:
	i = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	*(*int32)(unsafe.Add(e, uint32(b))) = i + 16
	m.StepsLeft = a - 1
	j = Fn4528(m, 0, d, b)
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
func Fn164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 8415985
a:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j + 16
	m.StepsLeft = a - 1
	k = Fn4528(m, 0, 8430168, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	f = k
	goto b
d:
	d = 8406502
	goto a
e:
	d = 8495726
	goto a
f:
	d = 8461071
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = *(*int32)(unsafe.Add(b, _consts[4]))
	if e != 0 {
		m.StepsLeft = a - 1
		c = Fn4593(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[5]))
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = h | 536870912
	m.StepsLeft = a
	return 0
}
func Fn168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = *(*int32)(unsafe.Add(c, _consts[6]))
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
	h = Fn171(m, b)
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
func Fn173(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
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
	f = *(*int32)(unsafe.Add(c, _consts[6]))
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
	i = Fn171(m, b)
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
func Fn176(m *base.Module, l0 int32, l1 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(b, _consts[7]))
	if aa == 0 {
		n = g
		goto c
	}
	o = l0
	p = 8582496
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
	F = Fn4103(m)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto k
	}
	c = 8519145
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
	d = Fn4172(m, 8582496, 24, c, R, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(b, _consts[8]))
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
	am = Fn6131(m, l+16, d+16, W)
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
	Fn4610(m, d)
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
	ah = Fn4509(m, d)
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
func Fn177(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, B, C, j, k, D, u, l, v, h, i, E, w, F, G int32
	var x, n, y, o, p, H, c, I, z, J, A, e, f, K, L, N int32
	var O, P, Q, R, S, g, T, U, V, W, X, d, q, r int32
	_ = B
	s = *(*int32)(unsafe.Add(a, _consts[8]))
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
	G = Fn6131(m, i+16, l0+16, w)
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
	z = Fn176(m, c, I)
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
	X = *(*int32)(unsafe.Add(a, _consts[9]))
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
	B = Fn4509(m, l0)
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
	O = *(*int32)(unsafe.Add(a, _consts[10]))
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
	S = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn180(m *base.Module) {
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
			f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[12])))
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if d != 0 {
					g = *(*int32)(unsafe.Add(b, uint32(d)+12))
					m.StepsLeft = a - 1
					Fn6156(m, d)
					b = m.M
					a = m.StepsLeft
					d = g
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[12]))) = 0
			c = c + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, _consts[13])) = 0
	m.StepsLeft = a
	return
}
func Fn210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, g, c, h, i, z, A, j, B, C, D, E, F, G, am int32
	var H, I, k, d, l, n, J, K, o, L, N, O, P, Q, R, an int32
	var S, T, p, e, q, r, U, V, s, W, X, Y, Z, aa, ab, ao int32
	var ac, ad, t, f, u, v, ae, af, w, ag, ah, ai, aj, ak, al, ap int32
	if uint32(l1) < 7 {
		goto a
	}
	x = 8558069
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
	S = 8558077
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
	ac = 8558077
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
	H = 8558069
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
func Fn222(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i int32
	_ = g
	d = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	if d == 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	g = Fn4453(m, 11252608, l0, 11257312)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[15]))
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	e = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, _consts[14])) = 775
		*(*int32)(unsafe.Add(b, _consts[15])) = e
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn4609(m, d&-8+24)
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
func Fn230(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, k, f, l, n, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[16]))
	if e != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, _consts[17]))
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
func Fn234(m *base.Module, l0 int32) int32 {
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
			*(*int32)(unsafe.Add(c, _consts[18])) = 8
			i = -1
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		k = Fn5973(m, i, a)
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
func Fn248(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, h, p, i, q, r, s, c, t, e, f, j, u, v int32
	var w, x, k, d, g, y int32
	m.StepsLeft = b - 1
	Fn4337(m, l0+48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0+80)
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
	Fn4336(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4337(m, l0+128)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = *(*int32)(unsafe.Add(a, _consts[19]))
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
	w = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn4447(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	goto h
d:
	goto j
}
func Fn272(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn270(m, l0+16)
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
	i = Fn271(m, c)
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
	Fn2805(m)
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
func Fn273(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn270(m, l0+16)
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
	i = Fn271(m, c)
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
	Fn2805(m)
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
func Fn275(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn270(m, l0+16)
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
	Fn2805(m)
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
	Fn4551(m, f, 8474189, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4594(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn240(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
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
b:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8494068, e)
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
func Fn285(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 1 {
		c = l0 + 28
	} else {
		c = b + 56
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	return l0 + f<<(uint(d)%32) + g<<(uint(d)%32) + 32
}
func Fn286(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, c, j, k, f, l, n, g, h, o, p int32
	e = *(*int32)(unsafe.Add(a, _consts[21]))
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
	l = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn284(m, l0, h)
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
	j = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn290(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, e, l, f, n, o int32
	_ = g
	g = 11252772
	h = *(*int32)(unsafe.Add(b, _consts[24]))
	*(*int32)(unsafe.Add(b, _consts[24])) = 0
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, _consts[7])) = i
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[7])) = c
	m.StepsLeft = a - 1
	Fn289(m, c, 0)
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
	e = d + 56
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
func Fn293(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g&d != 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i + e
	*(*int32)(unsafe.Add(b, uint32(c))) = h + e
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8433216, c)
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
}
func Fn309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, e, h, d, i int32
	f = l0
	m.StepsLeft = a - 1
	c = Fn304(m, 12)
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
		d = 11252084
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
func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g int32
	d = l0
	m.StepsLeft = c - 1
	b = Fn304(m, 44)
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
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	m.StepsLeft = c
	return b
}
func Fn318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, g, n, h int32
	i = l0
	m.StepsLeft = b - 1
	c = Fn304(m, 28)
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
		f = *(*int32)(unsafe.Add(a, _consts[25]))
		if uint32(e) < uint32(f) {
			g = e
		} else {
			g = f
		}
		h = g
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[25]))
		h = n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b
	return c
}
func Fn320(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn304(m, b<<3+12)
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
func Fn334(m *base.Module, l0 int32, l1 int32) {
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
	Fn4634(m, l0, f)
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
c:
	*(*int32)(unsafe.Add(b, uint32(i+k)+16)) = 538976288
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = j
	c = c - 1
	goto a
b:
	f = 4
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn379(m *base.Module, l0 int32, l1 int32) {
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
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn396(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	h = g | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(h)
	goto e
b:
	b = e - d
	goto c
f:
	base.MemoryCopy(m, l1, d+f+16, b)
	goto g
}
func Fn432(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn4610(m, d)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn438(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, f, g, d, j, k int32
	m.StepsLeft = a - 1
	c = Fn4586(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	i = *(*int32)(unsafe.Add(b, _consts[26]))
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
	d = Fn2377(m, 8643248, c, e, g)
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
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn2397(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+96))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+56)))
	n = j&65527 | l&8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(n)
	m.StepsLeft = b
	return f
}
func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn2388(m, e, l1, l2, l3)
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
	Fn4484(m, h, i, 117)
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
func Fn464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var c, f, g, h, d, i, j, k, l, n int32
	e = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	c = Fn480(m, e, l1)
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
	k = Fn4619(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
	m.StepsLeft = b - 1
	Fn496(m, c)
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
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn481(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = Fn472(m, l1, l0, 0)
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
	A = Fn472(m, l1, l0, e)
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
func Fn483(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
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
func Fn485(m *base.Module, l0 int32) int64 {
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
func Fn494(m *base.Module, l0 int32, l1 int32) {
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
	G = Fn4619(m, l1)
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
	Fn4610(m, y)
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
	l = int32(*(*int8)(unsafe.Add(b, uint32(l1+e))))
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
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn501(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[27]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[27]))))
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
func Fn503(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	m.StepsLeft = a - 1
	Fn64(m, 11164732)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[28]))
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn511(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, e int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if f == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[26]))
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
	c = Fn4614(m, 24)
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
func Fn517(m *base.Module, l0 int32, l1 int32) {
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
	Fn510(m, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn519(m *base.Module, l0 int32) int32 {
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
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto o
	}
	goto l
n:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
o:
	m.StepsLeft = a
	return 0
}
func Fn523(m *base.Module, l0 int32) {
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
	Fn6156(m, e)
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
	Fn4476(m, g)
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
func Fn527(m *base.Module, l0 int32) int32 {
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
	F = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	f = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, x, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = 1424
	m.StepsLeft = a - 1
	H = Fn4453(m, 11164880, f, d)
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
	Fn6156(m, f)
	b = m.M
	a = m.StepsLeft
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return 0
e:
	x = 0
	goto h
c:
	m.StepsLeft = a
	return 0
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn2388(m, l0, 8, 0, b+12)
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
	Fn5906(m, 8448229, 2, 8448189, 0)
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
func Fn530(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn2388(m, l0, d, 0, b+d)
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
	Fn5906(m, 8448229, 2, 8448189, 0)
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
func Fn534(m *base.Module, l0 int32) {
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
func Fn535(m *base.Module, l0 int32) {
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
	Fn4610(m, d)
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
	Fn4610(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6156(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn543(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, h, f, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn539(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
	Fn4129(m, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, e, j, f, g, k, h, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	c = Fn599(m, d, d+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto b
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	h = 0
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	m.StepsLeft = b - 1
	l = Fn4619(m, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = e - j
	goto c
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = k
	goto e
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, e, j, f, g, k, h, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	c = Fn599(m, d+4, d+12)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto b
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	h = 0
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	m.StepsLeft = b - 1
	l = Fn4619(m, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = e - j
	goto c
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = k
	goto e
}
func Fn599(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4611(m, e, f)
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
func Fn606(m *base.Module, l0 int32) {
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
func Fn610(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, S, l, d, e, n, T, o, p, q, r, av, aw, U, V, W int32
	var X, Y, Z, s, t, u, f, g, v, aa, w, x, y, z, ax, ay int32
	var ab, ac, ad, ae, af, ag, A, B, C, h, i, D, ah, E, F, G int32
	var H, az, aA, ai, aj, ak, al, am, an, I, J, K, j, k, L, ao int32
	var N, O, P, Q, aB, aC, ap, aq, ar, as, at, au, R, aD int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(S == 32)|base.B2i32(4294967290 < uint32(S-14)) != 0 {
		goto b
	}
	l = 8498593
	m.StepsLeft = a - 1
	d = Fn6144(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn6144(m, l)
	b = m.M
	a = m.StepsLeft
	if c == l {
		goto g
	}
	if uint32(d) < uint32(e) {
		goto h
	}
	n = e
i:
	if 2 < uint32(n) {
		goto j
	}
	T = n
k:
	o = c
	p = l
	q = T
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto m
	}
	r = 1
	av = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(aw)+uint32(_consts[27]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[27]))))
	if U == V {
		o = o + r
		p = p + r
		q = q - r
		goto l
	}
	s = U - V
c:
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = 8496205
	m.StepsLeft = a - 1
	f = Fn6144(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn6144(m, u)
	b = m.M
	a = m.StepsLeft
	if t == u {
		goto n
	}
	if uint32(f) < uint32(g) {
		goto o
	}
	v = g
p:
	if 2 < uint32(v) {
		goto q
	}
	aa = v
r:
	w = t
	x = u
	y = aa
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto t
	}
	z = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[27]))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[27]))))
	if ab == ac {
		w = w + z
		x = x + z
		y = y - z
		goto s
	}
	A = ab - ac
d:
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	C = 8400917
	m.StepsLeft = a - 1
	h = Fn6144(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn6144(m, C)
	b = m.M
	a = m.StepsLeft
	if B == C {
		goto u
	}
	if uint32(h) < uint32(i) {
		goto v
	}
	D = i
w:
	if 2 < uint32(D) {
		goto x
	}
	ah = D
y:
	E = B
	F = C
	G = ah
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto A
	}
	H = 1
	az = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[27]))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[27]))))
	if ai == aj {
		E = E + H
		F = F + H
		G = G - H
		goto z
	}
	I = ai - aj
e:
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = 8469661
	m.StepsLeft = a - 1
	j = Fn6144(m, J)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn6144(m, K)
	b = m.M
	a = m.StepsLeft
	if J == K {
		goto B
	}
	if uint32(j) < uint32(k) {
		goto C
	}
	L = k
D:
	if 2 < uint32(L) {
		goto E
	}
	ao = L
F:
	N = J
	O = K
	P = ao
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto H
	}
	Q = 1
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[27]))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[27]))))
	if ap == aq {
		N = N + Q
		O = O + Q
		P = P - Q
		goto G
	}
	R = ap - aq
f:
	if R != 0 {
		goto b
	}
a:
	aD = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = aD + 2
b:
	m.StepsLeft = a
	return
g:
	s = 0
	goto c
h:
	n = d
	goto i
j:
	T = 2
	goto k
m:
	W = 2
	if uint32(W) < uint32(d) {
		goto I
	}
	X = d
J:
	Y = 2
	if uint32(Y) < uint32(e) {
		goto K
	}
	Z = e
L:
	s = X - Z
	goto c
I:
	X = W
	goto J
K:
	Z = Y
	goto L
n:
	A = 0
	goto d
o:
	v = f
	goto p
q:
	aa = 2
	goto r
t:
	ad = 2
	if uint32(ad) < uint32(f) {
		goto M
	}
	ae = f
N:
	af = 2
	if uint32(af) < uint32(g) {
		goto O
	}
	ag = g
P:
	A = ae - ag
	goto d
M:
	ae = ad
	goto N
O:
	ag = af
	goto P
u:
	I = 0
	goto e
v:
	D = h
	goto w
x:
	ah = 2
	goto y
A:
	ak = 2
	if uint32(ak) < uint32(h) {
		goto Q
	}
	al = h
R:
	am = 2
	if uint32(am) < uint32(i) {
		goto S
	}
	an = i
T:
	I = al - an
	goto e
Q:
	al = ak
	goto R
S:
	an = am
	goto T
B:
	R = 0
	goto f
C:
	L = j
	goto D
E:
	ao = 2
	goto F
H:
	ar = 2
	if uint32(ar) < uint32(j) {
		goto U
	}
	as = j
V:
	at = 2
	if uint32(at) < uint32(k) {
		goto W
	}
	au = k
X:
	R = as - au
	goto f
U:
	as = ar
	goto V
W:
	au = at
	goto X
}
func Fn623(m *base.Module, l0 int32, l1 int32) {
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
func Fn638(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4547(m, 1, 8422765, 0)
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
	n = *(*int32)(unsafe.Add(b, uint32(l1)+268))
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
	D = *(*int32)(unsafe.Add(b, uint32(l1)+284))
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
	u = *(*int32)(unsafe.Add(b, uint32(l1)+268))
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
	G = *(*int32)(unsafe.Add(b, uint32(l1)+284))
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
func Fn645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, n, o, p, q, F, r, G, H, s, i int32
	var I, c, d, t, J, j, u, v, K, w, L, x, y, f, g, z int32
	var k, A int32
	var l, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4609(m, (B-int32(uint32(C^-1)>>30)&1)<<4+72)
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
	Fn2624(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == n {
		goto b
	}
	p = e + 56
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[23]))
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
	s = l0 + 28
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
func Fn650(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn2535(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn4449(m, f)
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
	j = Fn4459(m, d, 8483235, 13, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn768(m, l0-24, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4459(m, d, 8485030, 8, c)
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
func Fn654(m *base.Module, l0 int32) {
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
	Fn492(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2628(m, l0)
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn658(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2583(m, l0, l1)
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
	Fn4545(m, 2, 8414888, 0)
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
func Fn660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, i, E, n, o, p, q, F, r, G, H, s, j int32
	var I, d, e, t, J, k, u, v, K, w, L, x, y, f, g, z int32
	var l, A int32
	var h, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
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
	Fn2624(m, i, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == n {
		goto b
	}
	p = c + 64
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[23]))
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
	s = l0 + 28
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
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4594(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn240(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 9193312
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
	Fn4551(m, e, 8494068, e)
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
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	switch j - 3 {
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
	Fn2568(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	q = Fn6131(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(q == 0)
	goto c
i:
	g = 16
	m.StepsLeft = a - 1
	p = Fn6131(m, l1+g, 8481339, g)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(p == 0)
	goto a
h:
	m.StepsLeft = a - 1
	o = Fn6131(m, l1+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto b
	}
	c = d
	goto a
g:
	v = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if v == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
d:
	m.StepsLeft = a - 1
	n = Fn6131(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	l = Fn6131(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto b
	}
	c = d
	goto a
e:
	m.StepsLeft = a - 1
	k = Fn6131(m, l1+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		c = d
		goto a
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	h = 16
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1 + h
	*(*int32)(unsafe.Add(b, uint32(e))) = s + h
	m.StepsLeft = a - 1
	Fn4551(m, 0, 8428694, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto m
	}
l:
	m.StepsLeft = a
	return
}
func Fn670(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, o, e, c, p, i, q, r, s, t, f, j, k, l int32
	var n, u, v, w int32
	g = *(*int32)(unsafe.Add(a, _consts[32]))
	if g != 0 {
		goto e
	}
	h = 9004296
f:
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	if e == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		f = e
		goto b
	}
a:
	f = 8533576
b:
	j = f
j:
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	if k != 0 {
		goto k
	}
	l = 9004296
l:
	m.StepsLeft = b - 1
	n = Fn671(m, j, l)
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
	c = Fn4426(m, 11164772, 8485008, 14)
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
	r = Fn473(m, i+16, h)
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
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn4551(m, v, 8459997, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn694(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, _consts[36]))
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
	Fn497(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[36])) = 0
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
	*(*int32)(unsafe.Add(b, _consts[36])) = c
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn497(m, c)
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
func Fn711(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn712(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn713(m, d, c)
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
	Fn2805(m)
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
	Fn702(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn718(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn709(m, c+12, j)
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
	Fn4551(m, 0, 8408612, c)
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
	Fn2805(m)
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
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn486(m, s, 0)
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
	Fn460(m, c, f)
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
	Fn702(m, n)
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
	x = Fn481(m, f, w, e+12, g, g)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint32(c)+176))
	z = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn460(m, c, y+z)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	m.StepsLeft = b - 1
	Fn460(m, c, base.I64_extend_i32_s(j*3600)+(f+base.I64_extend_i32_s(k)))
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn764(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = 8483235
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
	aX = Fn6131(m, I+16, A, B)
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
	J = 8485030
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
	bg = Fn6131(m, S+16, J, K)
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
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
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
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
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
	br = Fn761(m, bq, j, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto R
	}
	k = br
	goto a
E:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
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
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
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
func Fn765(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn764(m, c+12, k)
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
	Fn4551(m, e, 8409303, e)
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
	Fn2805(m)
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
func Fn766(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn767(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn713(m, d, c)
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
	Fn2805(m)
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
	Fn702(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn778(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn779(m, c-16, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn713(m, d, c)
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
	Fn2805(m)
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
	Fn702(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k int32
	_ = e
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	e = Fn2846(m, l0, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn493(m, l1+72)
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
func Fn792(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	l = Fn2846(m, l1, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	p = Fn493(m, o)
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
	Fn2805(m)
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
	Fn702(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn794(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+252))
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
	Fn2805(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	e = Fn267(m, p)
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
func Fn806(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn807(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn713(m, d, c)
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
	Fn2805(m)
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
	Fn702(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn811(m *base.Module, l0 int32, l1 int32) {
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
	Fn715(m, y, c, e)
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
	x = Fn6131(m, c+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(x == 0)
	goto d
m:
	l = 16
	m.StepsLeft = a - 1
	w = Fn6131(m, c+l, 8481339, l)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(w == 0)
	goto a
l:
	m.StepsLeft = a - 1
	v = Fn6131(m, c+16, 8424945, 11)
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
	u = Fn6131(m, c+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	d = f
	goto a
j:
	m.StepsLeft = a - 1
	t = Fn6131(m, c+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	d = f
	goto a
i:
	m.StepsLeft = a - 1
	s = Fn6131(m, c+16, 8401593, 5)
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
func Fn817(m *base.Module, l0 int32) int32 {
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
func Fn822(m *base.Module, l0 int32) {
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
	l = Fn490(m, g)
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
	Fn816(m, l0)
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
	Fn488(m, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn702(m, j)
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
	Fn821(m, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn839(m *base.Module, l0 int32) {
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
	g = Fn4426(m, h, 8487764, 27)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8389367
	if b != 0 {
		goto d
	}
	i = 8449676
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn5906(m, 0, 2, 8452281, d)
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
	Fn4610(m, b)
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
	g = Fn4426(m, h, 8487764, 27)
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
	i = 8449676
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn4551(m, 0, 8452281, d)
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
	Fn4610(m, b)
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
func Fn841(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, n, o, p, x, d, c, g, y, K, L, N, O, P, Q, R int32
	var S, e, z, f, T, A, q, U, B, r, V, C, s, W, D, t int32
	var X, E, u, Y, F, G, Z, v, H, aa, I, J, k, ab, w, ac int32
	var ad, l, ae, h, af, ag, i int32
	j = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == j {
		i = j
		goto a
	}
	o = 8487764
	p = 27
	x = 0
	d = 5381
	c = x
	g = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = p + g
	if 8 <= uint32(y) {
		goto k
	}
	f = o - g
	switch y - 1 {
	case 0:
		goto l
	case 1:
		E = d
		u = f
		goto c
	case 2:
		goto m
	case 3:
		C = d
		s = f
		goto d
	case 4:
		goto n
	case 5:
		A = d
		q = f
		goto e
	case 6:
		goto o
	default:
		v = d
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	I = H + (aa|v)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto r
	}
	k = J + H
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ab != v|-2147483648 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ac != p {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn6131(m, w+16, o, p)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		l = k
		goto f
	}
b:
	I = k + 12
	goto q
a:
	m.StepsLeft = b
	return i
s:
	if l == 0 {
		i = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ae != 6 {
		i = j
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if af&64 != 0 {
		i = h
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
	i = h
	goto a
k:
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	e = 33
	z = 8
	d = K + (L+(N+(O+(P+(Q+(R+(S+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + z
	g = g - z
	goto j
g:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	v = Z + F*33
	goto p
c:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	F = Y + E*33
	G = u + 1
	goto g
h:
	X = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	E = X + D*33
	u = t + 1
	goto c
d:
	W = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	D = W + C*33
	t = s + 1
	goto h
i:
	V = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = V + B*33
	s = r + 1
	goto d
e:
	U = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = U + A*33
	r = q + 1
	goto i
o:
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	A = T + d*33
	q = o - g + 1
	goto e
l:
	F = d
	G = f
	goto g
m:
	D = d
	t = f
	goto h
n:
	B = d
	r = f
	goto i
f:
	goto s
r:
	l = 0
	goto f
}
func Fn842(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4459(m, k, 8487764, 27, c)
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
func Fn903(m *base.Module, l0 int32, l1 int32) {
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
func Fn905(m *base.Module, l0 int32, l1 int32) {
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
func Fn927(m *base.Module, l0 int32) int64 {
	d := m.M
	var e, a, b, c int64
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = e - 7046029254386353131
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	b = (int64(uint64(a)>>30) ^ a) * -4658895280553007687
	c = (int64(uint64(b)>>27) ^ b) * -7723592293110705685
	return int64(uint64(c)>>31) ^ c
}
func Fn929(m *base.Module, l0 int32) int64 {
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
func Fn931(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn1131(m, l0+d, 8)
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
	j = Fn4465(m, l1, b)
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
func Fn932(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = l0 - 8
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
	if D&4 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = p + (H|c)<<2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto b
	}
	h = r + p
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == I {
		goto h
	}
i:
	q = h + 12
	goto g
a:
	m.StepsLeft = b
	return d
j:
	d = e
	goto a
k:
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
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == u {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	v = k & 223
	w = v - 65 ^ (v - 71)
	x = 31
	if int32(uint32(w)>>(uint(x)%32))|(k^48-10)>>(uint(x)%32) == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	l = y & 223
	z = l - 65 ^ (l - 71)
	A = 31
	if int32(uint32(z)>>(uint(A)%32))|(y^48-10)>>(uint(A)%32) == 0 {
		goto c
	}
	B = 31
	O = l + z>>(uint(B)%32)&217 - 16 | (w>>(uint(B)%32)&9+k)<<4
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(O)
	g = g + 1
	i = i + 2
	goto l
d:
	goto k
b:
	f = 0
	goto d
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(E) <= uint32(c) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = F + c<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if G != 0 {
		f = o
		goto d
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if J == 0 {
		f = h
		goto d
	}
	goto i
m:
	if uint32(u) <= uint32(g) {
		c = c + s
		n = t
		goto e
	}
	goto j
c:
	goto m
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn4497(m, l1, f)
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
	w = Fn4493(m, l1, f)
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
	v = Fn4492(m, l1, f)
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
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn999(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, k, j, 0, n, l)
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
	x = Fn993(m, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn995(m, x, 1)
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
	Fn2806(m, g, g)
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
func Fn1053(m *base.Module, l0 int32, l1 int32) {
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
func Fn1090(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(b, _consts[64]))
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
func Fn1113(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn1126(m, 9194084)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9194084
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = N + 40
	j = 8481076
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
	ag = Fn6131(m, s+16, j, k)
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
func Fn1123(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a - 1
	j = Fn2535(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn4449(m, j)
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
	p = Fn4465(m, o, c)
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
	Fn2805(m)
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
func Fn1127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, k, D, l, n, o, p, E, q, F, G, r, h int32
	var H, d, e, s, I, i, t, u, J, v, K, w, x, f, g, y int32
	var j, z, L, N int32
	var O, P int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn2624(m, k, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == l {
		goto b
	}
	o = c + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[23]))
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
	L = Fn1126(m, l1)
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
	r = l0 + 28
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
func Fn1129(m *base.Module, l0 int32) int32 {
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
	e = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn2631(m, c, l0)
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
func Fn1272(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn1273(m, l0)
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
func Fn1283(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, uint32(E)+180))
	q = *(*int32)(unsafe.Add(a, uint32(F+(l1-l0-32)>>2)))
	if q != 0 {
		j = q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(r)+104))
	H = *(*int32)(unsafe.Add(a, uint32(r)+100))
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
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x <= g {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+180))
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
	D = Fn2637(m, p, l1)
	a = m.M
	b = m.StepsLeft
	e = D
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+180))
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
	d = Fn70(m, c)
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
func Fn1286(m *base.Module, l0 int32, l1 int32) {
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
	h = 11
d:
	d = 0
	m.StepsLeft = a - 1
	Fn2807(m, h, c, d, d, d)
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
	Fn1285(m, f, 1)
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
	Fn2806(m, g, -1)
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
func Fn1297(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, i, j, k, l, e, f, g int32
	h = *(*int32)(unsafe.Add(b, _consts[73]))
	if h == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	c = Fn4590(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4429(m, c, 16, 80, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 0
	k = *(*int32)(unsafe.Add(b, _consts[73]))
	if k != 0 {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[75])) = c
	e = c
	f = 1
e:
	*(*int32)(unsafe.Add(b, _consts[74])) = f
	g = e
d:
	m.StepsLeft = a
	return g
f:
	l = *(*int32)(unsafe.Add(b, _consts[75]))
	e = l
	f = d + 1
	goto e
b:
	d = *(*int32)(unsafe.Add(b, _consts[74]))
	if d != 0 {
		goto f
	}
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn1298(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, e int32
	f = *(*int32)(unsafe.Add(b, _consts[73]))
	if f == 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4476(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[73]))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[74]))
	d = j
e:
	e = d - 1
	*(*int32)(unsafe.Add(b, _consts[74])) = e
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[75])) = 0
b:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, _consts[74]))
	if c != 1 {
		d = c
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn1307(m *base.Module, l0 int32) {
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
			Fn6156(m, d)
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
				Fn6156(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn1308(m *base.Module, l0 int32) {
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
	Fn4610(m, d)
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
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4610(m, e)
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
func Fn1336(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8515541, a)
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
func Fn1351(m *base.Module, l0 int32, l1 int32) {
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
func Fn1367(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1372(m *base.Module, l0 int32, l1 int32) int32 {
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
	if d != 0 {
		goto b
	}
	f = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn6115(m, l1+16, 8564949, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8398918, 4, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn1374(m *base.Module, l0 int32) int32 {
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
	j = Fn6136(m, g, i)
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
	d = Fn4609(m, c&-8+24)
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
func Fn1375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, g, l, n, d, h, o, i, p, j, q, r, f int32
	m.StepsLeft = a - 1
	c = Fn1374(m, l0)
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
	g = Fn4428(m, 11246732, c)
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
	Fn4610(m, c)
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
	Fn6156(m, c)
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
func Fn1383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, h, i, j, k, g, l, n int32
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
d:
	c = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(c) < 65 {
		goto f
	}
	m.StepsLeft = a - 1
	h = m.T0[f].(func(*base.Module, int32, int32) int32)(m, e, 64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a
	return 2
f:
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32, int32) int32)(m, e, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	g = 2
i:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
g:
	c = c + -64
	goto e
h:
	g = 0
	goto i
}
func Fn1385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, g, x, e, f, h, y, z, A, B, n, C, o int32
	var D, E, F, G, i, p, q, H, j, I, J, K, L, N, O, P int32
	var k, r, s, Q, l, R, S, T, U, t, V, W, c int32
	d = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u == 0 {
		c = d
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	if v == 0 {
		c = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if w == 0 {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == x {
		goto g
	}
	n = l0 + 55 + e<<1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if g != C {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g != D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 0 {
		goto h
	}
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	i = l0 + 120
	p = G + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p - 1
	if q == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = i + 12
	if H != o {
		i = j
		p = q
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(j-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(j-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto c
	}
e:
	t = 0
k:
	if t != 0 {
		c = d
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if V != 0 {
		goto l
	}
m:
	c = 0
b:
	m.StepsLeft = b
	return c
g:
	f = l0 + 23
	h = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(y) <= uint32(h) {
		t = 1
		goto k
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z == g {
		goto o
	}
p:
	f = f + 2
	h = h + 1
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	m.StepsLeft = b - 1
	B = Fn1386(m, l0, A, 1)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto e
	}
	goto p
a:
	e = e + 1
	goto f
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	k = l0 + 217
	r = P + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r - 1
	if s == 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = k + 3
	if Q != o {
		k = l
		r = s
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto e
	}
	goto a
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto a
	}
	goto c
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		goto d
	}
	goto i
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W + 1
	goto m
}
func Fn1397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1420(m *base.Module, l0 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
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
	Fn5906(m, d, 8192, 8508632, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[76]))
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
	Fn4553(m, 8507857, 0)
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
	Fn2809(m, 1, 8493147, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f
	goto e
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn5970(m, a+8, 1, d)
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
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn5982(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if f&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn1472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, i, e, f, p, y, d, j, z, q, c, r, A, k, l, B int32
	var C, D, s, t, u, E, v, w, F, G, g, x, n, H, h int32
	_, _ = C, E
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
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	h = n
	goto a
d:
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	f = l0 + 58
	p = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	j = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	z = Fn6130(m, 8515888, j, 4)
	a = m.M
	b = m.StepsLeft
	if z == p {
		goto g
	}
	q = 0
	m.StepsLeft = b - 1
	c = Fn6155(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == q {
		g = q
		goto b
	}
	r = 0
	base.MemoryFill(m, c, r, int32(112))
	m.StepsLeft = b - 1
	A = Fn6135(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if A == r {
		goto h
	}
	l = p
i:
	m.StepsLeft = b - 1
	B = Fn6135(m, f, 101)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto j
	}
	s = j
k:
	if s&255 == 97 {
		goto l
	}
	w = l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if w&8 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5999(m, e)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3803
	m.StepsLeft = b - 1
	G = Fn6111(m, c)
	a = m.M
	b = m.StepsLeft
	g = G
b:
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if g != 0 {
		goto n
	}
	x = -1
o:
	m.StepsLeft = b
	return x
f:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	g = 0
	goto b
h:
	if j == 114 {
		goto p
	}
	k = 4
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = k
	goto i
p:
	k = 8
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	C = Fn5969(m, e, 2, d+16)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	s = D
	goto k
l:
	t = 0
	m.StepsLeft = b - 1
	u = Fn5969(m, e, 3, t)
	a = m.M
	b = m.StepsLeft
	if u&1 == t {
		goto r
	}
s:
	v = l | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = u | 1
	m.StepsLeft = b - 1
	E = Fn5969(m, e, 4, d)
	a = m.M
	b = m.StepsLeft
	goto s
n:
	x = 0
	goto o
}
func Fn1483(m *base.Module, l0 int32) int32 {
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
	l = Fn6018(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn6144(m, l)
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
	h = Fn4609(m, f&-8+24)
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
	c = 8439109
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
func Fn1484(m *base.Module, l0 int32, l1 int32) {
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
		j = Fn5983(m, 0, 1000, c+8)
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
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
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
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn6018(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn6144(m, t)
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
	v = 8439109
	if (l1^v)&3 != 0 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(W)
	if W == 0 {
		goto n
	}
	X = 1
	w = l1 + X
	j = l2 - X
	x = 0
	au = 8439110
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
	s = Fn6018(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	N = Fn6144(m, s)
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
	ar = Fn4619(m, R)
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
	R = 8439109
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
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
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
	av = 8439111
	if 0|base.B2i32(k == z) != z {
		c = k
		f = av
		d = y
		i = base.B2i32(k != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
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
	aw = 8439112
	if 1|base.B2i32(l == B) != B {
		c = l
		f = aw
		d = A
		i = base.B2i32(l != B)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(ac)
	if ac == 0 {
		e = l
		g = A
		goto a
	}
	ad = 4
	ae = l2 - ad
	c = ae
	f = 8439113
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
func Fn1496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, e, h, f, i, j int32
	m.StepsLeft = a - 1
	g = Fn6144(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn6132(m, l1, 47, g+1)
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
	i = Fn4620(m, l1, f)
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
	Fn4610(m, e)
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
func Fn1497(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4610(m, y)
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
		Fn6156(m, r)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6156(m, q)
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
		Fn6156(m, u)
		b = m.M
		a = m.StepsLeft
		f = f + 4
		g = g + 1
		goto l
	}
	m.StepsLeft = a - 1
	Fn6156(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4610(m, k)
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
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	_ = r
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d-4)))
	i = *(*int32)(unsafe.Add(a, uint32(d-8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+l2<<3+20)))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, l3, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	p = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[83])))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 16
	m.StepsLeft = b - 1
	r = Fn2795(m, n, 0, 8500694, c)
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
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn1512(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9206484, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, 9206484, c)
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
func Fn1513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, d, i, j int32
	e = 9206484
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f - g
	h = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	d = m.T0[h].(func(*base.Module, int32, int32) int32)(m, e, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l1)))
		base.MemoryCopy(m, d, j, c)
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
}
func Fn1522(m *base.Module, l0 int32) int32 {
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
	s = Fn1523(m, l0)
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
func Fn1525(m *base.Module, l0 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, 9206484, c)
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
func Fn1530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, u, E, F, n, G, f, H, o, d, c, g, v int32
	var p, q, h, I, r, w, x, J, K, y, z, A, B, L, C, N int32
	var D, O, P, s, t, e int32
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
	if j == k {
		e = 1
		goto a
	}
	l = 0
	u = k - j
	if u < l {
		e = l
		goto a
	}
	E = 9206484
	F = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	n = m.T0[F].(func(*base.Module, int32, int32) int32)(m, E, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if n == 0 {
		e = l
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = H - f
	d = 0
	c = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + 2
	if o <= g {
		goto e
	}
	w = f + d
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if x != 37 {
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(f+g))))
	K = int32(*(*int8)(unsafe.Add(b, uint32(w+1))))
	m.StepsLeft = a - 1
	y = Fn1518(m, K)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn1518(m, J)
	b = m.M
	a = m.StepsLeft
	A = y<<4 + z
	B = A - 45
	if uint32(B) <= 81 {
		goto g
	}
	C = 0
h:
	if C != 0 {
		goto i
	}
	N = 37
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(N)
	D = 1
	m.StepsLeft = a - 1
	O = Fn1519(m, y, D)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(O)
	m.StepsLeft = a - 1
	P = Fn1519(m, z, D)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(P)
	s = g
	t = c + 3
b:
	d = s + 1
	c = t
	goto d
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
k:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	goto j
e:
	if o < d {
		goto l
	}
	v = o
m:
	p = f + d
	q = v - d
	h = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(I)
	r = 1
	p = p + r
	q = q - r
	h = h + r
	goto n
l:
	v = d
	goto m
f:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(x)
	s = d
	t = c + 1
	goto b
g:
	L = *(*int32)(unsafe.Add(b, uint32(B<<2)+uint32(_consts[86])))
	C = L
	goto h
i:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(A)
	s = g
	t = c + 1
	goto b
}
func Fn1533(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	if h == c {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	if i == 0 {
		e = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	if j == 0 {
		e = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	if k == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[84]))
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
	o = Fn1532(m, l0, d+12)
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
	Fn1526(m, l0, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = 3
	goto b
}
func Fn1538(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1539(m *base.Module, l0 int32, l1 int32) {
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
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, f, g, d, k, l, n int32
	_ = j
	h = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, 9206484, 1, 16)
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
	e = *(*int32)(unsafe.Add(a, _consts[90]))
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
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, l, g, n, c, o, x, h, e, p, f int32
	var i, y, j, z, q, k, A, B, d, C, D, E, F, G int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l1
	s = 9206484
	t = *(*int32)(unsafe.Add(a, _consts[85]))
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
	i = Fn1542(m, f, n, c)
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
	Fn1539(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn1542(m, f, i+1, c)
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
	Fn1539(m, f, g+q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn1542(m, f, j+q, c)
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
	Fn1539(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn1542(m, f, k+1, c)
	a = m.M
	b = m.StepsLeft
	if B != c {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, g+3)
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
	E = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, 9206484, D)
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
func Fn1581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var i, b, c, d, e, j, f, g int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if uint32(l1) <= 11 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
a:
	if l1 != 0 {
		goto c
	}
d:
	c = b + 4
	d = 0
	*(*uint8)(unsafe.Add(h, uint32(c+l1))) = uint8(d)
	m.StepsLeft = a - 1
	e = Fn6127(m, c, d, 10)
	h = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if e < 0 {
		goto f
	}
	f = e
g:
	g = f
	goto b
c:
	base.MemoryCopy(m, b+4, l0, l1)
	goto d
e:
	m.StepsLeft = a
	return 0
f:
	f = -1
	goto g
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, l, e, f, n, o, p, c, g, h, q, r, i int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = e + 16
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	o = Fn1568(m, l0, f, f+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	switch c {
	case 0:
		i = c
		goto d
	case 1:
		g = 8506939
		h = 11247104
		goto e
	default:
	}
	g = 8486273
	h = 11247100
e:
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn2776(m, q, g, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = -1
d:
	m.StepsLeft = a
	return i
b:
	d = 0
	m.StepsLeft = a - 1
	k = Fn1568(m, l0, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, k, l, g, n, o, c, h, i, p, q, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e == 0 {
		goto b
	}
	g = d + 16
	m.StepsLeft = a - 1
	n = Fn1574(m, l0, g, g+e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
c:
	switch c {
	case 0:
		j = c
		goto d
	case 1:
		h = 8506907
		i = 11247104
		goto e
	default:
	}
	h = 8469498
	i = 11247100
e:
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn2776(m, p, h, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = -1
d:
	m.StepsLeft = a
	return j
b:
	f = 0
	m.StepsLeft = a - 1
	k = Fn1574(m, l0, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, l, e, f, n, o, p, c, g, h, q, r, i int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = e + 16
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	o = Fn1576(m, l0, f, f+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	switch c {
	case 0:
		i = c
		goto d
	case 1:
		g = 8506738
		h = 11247104
		goto e
	default:
	}
	g = 8391154
	h = 11247100
e:
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn2776(m, q, g, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = -1
d:
	m.StepsLeft = a
	return i
b:
	d = 0
	m.StepsLeft = a - 1
	k = Fn1576(m, l0, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, l, e, f, n, o, p, c, g, h, q, r, i int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = e + 16
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	o = Fn1577(m, l0, f, f+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	switch c {
	case 0:
		i = c
		goto d
	case 1:
		g = 8506835
		h = 11247104
		goto e
	default:
	}
	g = 8404274
	h = 11247100
e:
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn2776(m, q, g, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = -1
d:
	m.StepsLeft = a
	return i
b:
	d = 0
	m.StepsLeft = a - 1
	k = Fn1577(m, l0, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1621(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, d, c, l, n, o, p, q, r, s, t, e int32
	var u, v, f int32
	_, _ = g, k
	g = 11246956
	h = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	i = Fn1614(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = i
	k = 11246960
	d = *(*int32)(unsafe.Add(b, _consts[92]))
	if d != 0 {
		goto b
	}
	f = 0
c:
	*(*int32)(unsafe.Add(b, _consts[92])) = f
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
	u = Fn1610(m, d)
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
	n = Fn1614(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	q = Fn1616(m, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = q
	m.StepsLeft = a - 1
	s = Fn1610(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto e
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1804(m *base.Module, l0 int32, l1 int32) {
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
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn1608(m, f, g)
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
	o = Fn1610(m, n)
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
	e = Fn1607(m, g)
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
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn1608(m, f, g)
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
	o = Fn1610(m, n)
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
	e = Fn1607(m, g)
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
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, e, f, i, g, j, k, l, c, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	d = h - l0 + l4
	e = d << 2
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn1608(m, l0, e)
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
	k = Fn1610(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
b:
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c + (n - l0)
	*(*int32)(unsafe.Add(b, uint32(l3))) = c + d<<2
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	f = Fn1607(m, e)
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
a:
	m.StepsLeft = a
	return 0
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn1824(m, c, b, l2)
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
	g = Fn1824(m, c, b, l2)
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
func Fn1833(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e, p, q int32
	_, _, _ = f, g, k
	f = 11246976
	c = *(*int32)(unsafe.Add(b, _consts[93]))
	if c != 0 {
		goto b
	}
	d = 0
c:
	*(*int32)(unsafe.Add(b, _consts[93])) = d
	k = 11246980
	l = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	n = Fn1817(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[94])) = n
	e = *(*int32)(unsafe.Add(b, _consts[95]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn1616(m, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn1610(m, c)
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
	p = Fn1610(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[95])) = p
	goto e
}
func Fn1842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn1827(m, c, g, l2+1)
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
	k = Fn1831(m, c, j, l1, l2)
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
func Fn1847(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1851(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1838(m, l1)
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
	c = Fn1622(m, j, k+1)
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
func Fn1860(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn1870(m, 8519247, 1, l1)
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
	e = Fn1862(m, l0+4, l1)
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
	q = Fn1870(m, 8519224, 1, l1)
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
	l = Fn1861(m, k, l1)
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
	i = Fn1870(m, g, h, l1)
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
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn1830(m, d, i, c)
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
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = 10107264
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
	u = Fn1836(m, l0, 7)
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
	v = Fn1836(m, l0, 8)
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
	s = Fn1836(m, l0, 6)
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
	r = 10109728
	x = 10
	goto i
g:
	g = f
	w = 8
	o = 10110368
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
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, l, f, n, h, o, i, j, k, p int32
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
	Fn4634(m, l2, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = f
	j = h
	k = o
f:
	if l1 != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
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
func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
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
func Fn1885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn4609(m, c&-8+24)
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
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn4609(m, c&-8+24)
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
func Fn1892(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4609(m, h&-8+24)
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
	v = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	w = Fn6048(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	y = Fn6048(m, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn196(m, c+1)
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
func Fn1904(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4338(m, c+8)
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
	n = *(*int32)(unsafe.Add(b, _consts[96]))
	if n != 0 {
		goto g
	}
	d = 0
h:
	e = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn4337(m, l1)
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
	i = Fn2896(m, c, l1)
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
func Fn1959(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c int32
	var d int64
	_ = e
	m.StepsLeft = a - 1
	e = Fn1817(m, 11246988, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.MemoryFill(m, int32(11246988), int32(0), int32(40))
	m.StepsLeft = a - 1
	Fn1833(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, _consts[93])) = d
	*(*int64)(unsafe.Add(b, _consts[97])) = d
	*(*int32)(unsafe.Add(b, _consts[95])) = 0
	m.StepsLeft = a - 1
	Fn1621(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(b, _consts[91])) = 0
		c = 0
		*(*int32)(unsafe.Add(b, _consts[98])) = c
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1969(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn6152(m, d, l1)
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
func Fn1974(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn2394(m, l0, l1, 511, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
b:
	m.StepsLeft = a - 1
	j = Fn6128(m, l1, 0, 10)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
c:
	m.StepsLeft = a
	return 0
d:
	f = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 9 < uint32(f-48) {
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if 9 < uint32(g-48) {
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
	if 9 < uint32(h-48) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if i != 32 {
		goto a
	}
	goto b
	goto b
}
func Fn2033(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4360(m, e)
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
	Fn2806(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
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
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2806(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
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
	e = Fn4488(m, 11252012, l)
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
func Fn2047(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4343(m, d+16, i, c, c, c, c, c)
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
func Fn2052(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, g, u, c, v, h, i, w, j, x, y, k, z, l, n, o int32
	var d, e, p, A, B, q, f, r, s int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 1 {
		goto b
	}
	h = 1
	i = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	switch w - 7 {
	case 0:
		f = h
		goto a
	case 1:
		goto c
	default:
	}
	f = 0
a:
	r = f
d:
	if r != 0 {
		goto e
	}
	s = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	m.StepsLeft = a
	return
b:
	g = 1
	m.StepsLeft = a - 1
	Fn2806(m, g, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	x = *(*int32)(unsafe.Add(b, uint32(j)+20))
	y = *(*int32)(unsafe.Add(b, uint32(x)+76))
	if y != 0 {
		f = h
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+16))
	z = *(*int32)(unsafe.Add(b, _consts[99]))
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(k)+268))
	if n == l {
		goto h
	}
	o = n + 1
	d = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = o - 1
	p = 0
	if e == p {
		goto j
	}
	A = *(*int32)(unsafe.Add(b, uint32(k)+284))
	B = *(*int32)(unsafe.Add(b, uint32(A+d)))
	if B != z {
		o = e
		d = d + 4
		goto i
	}
j:
	q = base.B2i32(e != p)
k:
	r = q
	goto d
h:
	q = 0
	goto k
e:
	s = 3
	goto f
}
func Fn2062(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn6128(m, h, c+12, 10)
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
func Fn2068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn2067(m, l0, l1, b+g+499, l3, c, l4, l5, c-g, c, l8, c)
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
func Fn2083(m *base.Module, l0 int32, l1 int32) {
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	d = *(*int32)(unsafe.Add(a, _consts[100]))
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
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn6097(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == -1 {
		goto b
	}
	if 0 < l1 {
		goto d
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
d:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	m.StepsLeft = a - 1
	h = Fn2229(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2087(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if 0 < l0 {
		goto a
	}
	e = d
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	h = Fn2229(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
		e = j
		goto b
	}
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = f + 1
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(e)
	goto d
}
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, f, c, g, d, e, h, i int32
	m.StepsLeft = a - 1
	b = Fn2086(m, l0, l1, l2)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2086(m, l0, l1, l2)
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
	h = Fn2086(m, l0, l1, l2)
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
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn4350(m, l0, 0)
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
func Fn2121(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, f, l, n, d, o, g, h, i, p, q, c int32
	j = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	e = Fn4136(m, l0, 0, j)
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
	l = *(*int32)(unsafe.Add(b, _consts[104]))
	n = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	d = Fn4137(m, l0, f, l, n)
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
	g = *(*int32)(unsafe.Add(b, uint32(d)+92))
	if g != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	i = Fn2418(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(i)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+92)) = q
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
func Fn2155(m *base.Module, l0 int32) {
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
	I = Fn6136(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g != I {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, _consts[18])) = 28
c:
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6156(m, V)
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
	Fn4610(m, i)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4610(m, d)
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
	x = Fn6136(m, c, 61)
	b = m.M
	a = m.StepsLeft
	if c != x {
		goto m
	}
n:
	m.StepsLeft = a - 1
	P = Fn6017(m, c)
	b = m.M
	a = m.StepsLeft
o:
	goto c
p:
	m.StepsLeft = a - 1
	Fn5996(m)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, _consts[106]))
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
	Q = Fn6146(m, c, A, y+1)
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
	r = *(*int32)(unsafe.Add(b, _consts[107]))
	if r == e {
		goto s
	}
	m.StepsLeft = a - 1
	s = Fn6155(m, F)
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
	Fn6156(m, r)
	b = m.M
	a = m.StepsLeft
	j = s
v:
	*(*int32)(unsafe.Add(b, _consts[107])) = j
	*(*int32)(unsafe.Add(b, _consts[106])) = j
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
	Fn6156(m, 0)
	b = m.M
	a = m.StepsLeft
	goto g
s:
	m.StepsLeft = a - 1
	G = Fn6158(m, r, F)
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
	Fn5996(m)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, _consts[106]))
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
	T = Fn6146(m, g, l, u)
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
	Fn6156(m, i)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn2157(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, e, l, d, f, g, h, n, o, p int32
	m.StepsLeft = a - 1
	Fn566(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8489562
	*(*int32)(unsafe.Add(b, uint32(c))) = 8401164
	m.StepsLeft = a - 1
	Fn569(m, 2, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 16
	m.G0 = c + e
	l = m.G0
	d = l - e
	m.G0 = d
	f = 0
	m.StepsLeft = a - 1
	g = Fn127(m, 8469339, 13, f)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto b
	}
	h = f
c:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(d))) = 8464901
	m.StepsLeft = a - 1
	Fn569(m, 2, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn568(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn521(m, l0)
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
	h = g + e
	goto c
}
func Fn2181(m *base.Module, l0 int32) int32 {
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
	d = Fn4596(m)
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
	Fn4111(m, f, q, r, h, j, i, h)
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
func Fn2194(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, d, k, f, l, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		m.StepsLeft = b - 1
		Fn2805(m)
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
	f = Fn127(m, 8469451, 12, d+15)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, h, f, n, g, o, i, p, j, k, l, q int32
	d = l0 + 32
	c = l2 - l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto a
	}
	g = c
b:
	m.StepsLeft = b - 1
	Fn4634(m, d, g)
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
d:
	if c != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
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
func Fn2233(m *base.Module, l0 int32) {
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
	Fn4610(m, c)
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
	Fn4610(m, d)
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
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i int32
	m.StepsLeft = b - 1
	c = Fn4618(m, 1, 44)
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
	h = Fn4609(m, d)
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
func Fn2244(m *base.Module, l0 int32) {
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
func Fn2263(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8515538, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		h = 11248440
		i = *(*int32)(unsafe.Add(c, _consts[108]))
		j = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, _consts[108])) = i&-2 | base.B2i32(j != 0)
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn2269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	var h int64
	_ = f
	d = *(*int32)(unsafe.Add(b, _consts[109]))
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
		f = 11248856
		h = *(*int64)(unsafe.Add(b, _consts[110]))
		*(*int64)(unsafe.Add(b, _consts[110])) = h + base.I64_extend_i32_u(c)
	} else {
	}
	if uint32(c) < uint32(l1) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[111])) = uint8(g)
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn2278(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, C, D, E, o, p, F, e, G, q, c, H, g, I, h, J int32
	var r, i, K, j, d, s, t, u, v, k, w, x, y, l, z, A int32
	var L, f, B, N, O, P int32
	n = *(*int32)(unsafe.Add(b, _consts[112]))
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
	p = Fn6136(m, E, o)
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
	Fn2279(m, c, B, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(G)
d:
	m.StepsLeft = a - 1
	Fn85(m, 11248812, l1)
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
	Fn356(m, l1)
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
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 11248812)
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
func Fn2289(m *base.Module, l0 int32) int32 {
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
	c = Fn185(m, l0, o)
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
	g = Fn4609(m, e&-8+24)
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
	Fn4610(m, c)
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
func Fn2300(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, e, f, g, r, s, h, i, t, j, k, u, v, c, w int32
	var l, n, o, p int32
	_ = w
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < 0 {
	} else {
		d = 0
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if 1|e&16 != 0 {
			f = e & 4
		} else {
			f = d
		}
		if f == 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l0)))
			if g != 0 {
				m.StepsLeft = b - 1
				r = Fn6098(m, g)
				a = m.M
				b = m.StepsLeft
				h = r
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				h = s
			}
			m.StepsLeft = b - 1
			i = Fn5973(m, h, l0+32)
			a = m.M
			b = m.StepsLeft
			t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if i != 0 {
				j = 0
			} else {
				j = 4
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t&-5 | j
			k = i
		} else {
			k = d
		}
		if k != 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			c = v & 61440
			w = base.B2i32(c == 4096)
			if c == 4096 {
				l = 2
			} else {
				l = 0
			}
			n = 0
			if c != 8192 {
				o = 32
			} else {
				o = n
			}
			if c == 4096 {
				p = n
			} else {
				p = o
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u&-35 | l | p
		}
	}
	m.StepsLeft = b
	return
}
func Fn2301(m *base.Module, l0 int32, l1 int32) int32 {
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
				*(*int32)(unsafe.Add(a, _consts[18])) = 8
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
		j = Fn5973(m, i, l0+32)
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
func Fn2302(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, f, g, h, d, j, k int32
	m.StepsLeft = b - 1
	c = Fn4597(m)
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
	d = Fn2377(m, 11157628, c, h, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(d)+76))
		*(*int32)(unsafe.Add(a, uint32(d)+76)) = k | 1
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8
	g = -1
	goto c
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, e, f, g, k, l, n, o, p, q, h int32
	var r int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if i&32 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 <= e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	l = Fn6107(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	p = Fn6108(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = p
	h = l
d:
	m.StepsLeft = a
	return h
b:
	d = 0
	m.StepsLeft = a - 1
	Fn5906(m, d, 2, 8462360, d)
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
c:
	f = -1
	m.StepsLeft = a - 1
	r = Fn5979(m, e, base.I64_extend_i32_s(l1), l2)
	b = m.M
	a = m.StepsLeft
	g = base.I32_wrap_i64(r)
	if g == f {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	m.StepsLeft = a
	return 0
}
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	E = Fn6251(m, k, l3, 0)
	b = m.M
	a = m.StepsLeft
	v = E
e:
	m.StepsLeft = a
	return v
b:
	l = 8556296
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
	y = Fn6049(m, j)
	b = m.M
	a = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	A = Fn6049(m, z)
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
	B = Fn2285(m, t, int32(uint32(l2^-1)>>(uint(u)%32))&u)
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
	w = Fn6049(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn6049(m, g)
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
	D = Fn6251(m, k, l3, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return D
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	g = Fn5994(m, l1, d+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if g == -1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	e = Fn5990(m, g, t, 67117060)
	b = m.M
	a = m.StepsLeft
	if e == -1 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5991(m, e)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		f = h
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn5982(m, e)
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
	i = Fn2377(m, 10146768, c, 0, l2)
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
	Fn6156(m, x)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn6156(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn5982(m, w)
	b = m.M
	a = m.StepsLeft
b:
	j = 0
i:
	m.StepsLeft = a
	return j
d:
	k = 9206052
	l = *(*int32)(unsafe.Add(b, _consts[113]))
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
	q = Fn2287(m, l1)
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
	*(*int32)(unsafe.Add(b, _consts[18])) = 44
	c = 0
	goto h
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5968(m, A)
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
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[115]))) = uint8(G)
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
func Fn2323(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if e != 0 {
		goto b
	}
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if g != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4337(m, c+8)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4337(m, c+8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn2417(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto g
}
func Fn2360(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5906(m, d, 8192, 8491019, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[96]))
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
	Fn2810(m, l1, 8441812, 0)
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
func Fn2368(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn2294(m)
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
	g = Fn4609(m, e&-8+24)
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
	Fn2805(m)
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
func Fn2370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	m.StepsLeft = c - 1
	g = Fn2388(m, l0, 9, 1, a)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if g == 0 {
		if l3 != 0 {
			i = *(*int32)(unsafe.Add(b, uint32(a)+4))
			*(*int32)(unsafe.Add(b, uint32(l3))) = i
		} else {
		}
		j = *(*int32)(unsafe.Add(b, uint32(a)+12))
		e = j
	} else {
		e = d
	}
	m.G0 = a + 16
	m.StepsLeft = c
	return e
}
func Fn2380(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn2382(m, l0, e, e, f)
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
func Fn2387(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, g, c, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if i <= j {
		goto b
	}
	h = 0
c:
	m.StepsLeft = a
	return h
b:
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	if d&8 != 0 {
		c = d
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	k = Fn2388(m, l0, 12, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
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
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if h == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn2390(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
e:
	if d == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = p | -2147483648
	e = d
a:
	m.StepsLeft = a
	return e
c:
	f = 0
	m.StepsLeft = a - 1
	Fn5906(m, f, 8, 8489095, f)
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
	k = Fn2382(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
	goto e
}
func Fn2392(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2404(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = int32(*(*int8)(unsafe.Add(h, uint32(b))))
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
	e = d&255 - 43
	if base.B2i32(3 < uint32(e))|base.B2i32(e == 1) != 0 {
		g = -1
		goto b
	}
	goto a
	goto a
}
func Fn2406(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	r = Fn6037(m, g)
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
	h = g&255 - 43
	if base.B2i32(3 < uint32(h))|base.B2i32(h == 1) != 0 {
		j = -1
		goto a
	}
	goto e
g:
	k = *(*int32)(unsafe.Add(b, _consts[116]))
	if k == 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	u = Fn4452(m, l, l0, c)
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
	Fn2407(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, _consts[116]))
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
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn2409(m, l0, c+12, f)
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
func Fn2416(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, g, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if e != 0 {
		goto a
	}
	c = 0
b:
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn4129(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto f
	}
	m.StepsLeft = b
	return
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, g, h, f, i, j, k int32
	c = l1
	d = l0
	e = l2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[117]))))
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
			f = 1
			i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[117]))))
			*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(j)
			c = c + f
			d = d + 2
			e = e - f
			continue
		}
		break
		break
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+l2<<1))) = uint8(k)
	m.StepsLeft = b
	return
}
func Fn2442(m *base.Module, l0 int32) {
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
	if c&1 != 0 {
		goto b
	}
	e = c
c:
	m.StepsLeft = a - 1
	Fn4478(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, _consts[23]))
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
	i = *(*int32)(unsafe.Add(b, _consts[23]))
	*(*int32)(unsafe.Add(b, uint32(i+f))) = 0
	m.StepsLeft = a
	return
}
func Fn2444(m *base.Module, l0 int32, l1 int32) {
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
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, e, j, k, l, f, c, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	e = Fn4611(m, i, d*12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = 12
	c = e + l*f
	g = 4
	*(*int32)(unsafe.Add(a, uint32(c-g))) = l4
	*(*int32)(unsafe.Add(a, uint32(c-8))) = l3
	*(*int32)(unsafe.Add(a, uint32(c-f))) = (l1+k)<<(uint(g)%32) + l2 + 48
	m.StepsLeft = b
	return
}
func Fn2464(m *base.Module, l0 int32, l1 int32) {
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
	Fn4551(m, f, 8482433, f)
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
	Fn2805(m)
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
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, g, h, i, d, j, k, b int32
	c = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if f != 1 {
		e = l0 + 200
	} else {
		e = c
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
				j = *(*int32)(unsafe.Add(a, _consts[23]))
				k = *(*int32)(unsafe.Add(a, uint32(j+d)))
				b = k
			}
		}
	}
	return b
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, f, g, d, h, i int32
	_ = f
	e = m.G0
	a = e - 32
	m.G0 = a
	m.StepsLeft = b - 1
	f = Fn4173(m, l2, a+28, a+24, 0)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 16
	*(*int32)(unsafe.Add(c, uint32(a))) = l0 + d
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1 + d
	h = *(*int32)(unsafe.Add(c, uint32(a)+24))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = h
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483324, a)
	c = m.M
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
func Fn2492(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2478(m, g, c+8, g, c)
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
func Fn2507(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2478(m, h, c+8, g, c)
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
func Fn2519(m *base.Module, l0 int32, l1 int32) {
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
			g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h | 16384
			}
		}
	}
	return
}
func Fn2536(m *base.Module, l0 int32) int32 {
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
	if d != 86 {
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
	n = Fn2533(m, b)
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
	k = Fn69(m, b)
	c = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(c, uint32(k)))
	e = l
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn2541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, x, y, f, g, z, r, h, s, d, e, A int32
	var t, B, C, u, i, v, j, k, l, D, E, w int32
	_ = x
	if base.B2i32(l0 == 0)|base.B2i32(l0 == l1) != 0 {
		goto a
	}
	n = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l0 != c {
		goto f
	}
	o = 0
g:
	if o != 0 {
		n = c
		goto e
	}
	if c == 0 {
		goto a
	}
	p = l0 + 84
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto h
	}
	f = q
i:
	g = *(*int32)(unsafe.Add(a, uint32(p)+16))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(g+(z|f)<<2)))
	if r == -1 {
		goto b
	}
	h = r + g
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s == l2 {
		j = h
		goto c
	}
	d = h
	e = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(A != f) != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if t != B {
		goto d
	}
	m.StepsLeft = b - 1
	C = Fn6131(m, e+16, l2+16, t)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		j = d
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto b
	}
	i = u + g
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v != l2 {
		d = i
		e = v
		goto j
	}
	j = i
c:
	k = j
k:
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if D&4 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if E == l0 {
		w = l
		goto l
	}
a:
	w = 0
l:
	m.StepsLeft = b
	return w
f:
	o = c
	goto g
h:
	m.StepsLeft = b - 1
	x = Fn4509(m, l2)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = y
	goto i
b:
	k = 0
	goto k
}
func Fn2542(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2543(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4551(m, 0, 8428009, b)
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
func Fn2556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, l, n, e, j, o, c, p, q, r, s, k, f int32
	d = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == d {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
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
	o = *(*int32)(unsafe.Add(a, _consts[7]))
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
	r = Fn69(m, c)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	k = s
	goto f
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8388922, a)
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
	Fn2603(m, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2604(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn2837(m, f, 8389030, c)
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
	k = Fn2605(m, i, j, 0)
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
func Fn2607(m *base.Module, l0 int32, l1 int32) {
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
	Fn4553(m, 8409258, 0)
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
	Fn2591(m, k, c|q, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn2611(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4430(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	l = Fn4453(m, e, k, c)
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
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn4593(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn240(m, c)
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
	if e&65280 != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	k = Fn4445(m, f-48, 0)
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
func Fn2616(m *base.Module, l0 int32) {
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
	Fn4479(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2628(m, l0)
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
	Fn2591(m, k<<3, c|1, 0)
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
func Fn2621(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[19]))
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
func Fn2624(m *base.Module, l0 int32, l1 int32) {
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
	Fn2635(m, l0)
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
		h = *(*int32)(unsafe.Add(a, uint32(g)+20))
		*(*int64)(unsafe.Add(a, uint32(l0+h<<4+40))) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn2634(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var e, f, g, c, h, d, k, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[118]))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[119]))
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
func Fn2637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, i, j, c, d, k, f, l, g, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(e)+104))
	j = *(*int32)(unsafe.Add(a, uint32(e)+100))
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
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, e, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(f)+64))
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
	Fn2978(m, l1, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2979(m, l1, e, l2)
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
	Fn2638(m, l0)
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
func Fn2653(m *base.Module, l0 int32, l1 int32) {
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
	Fn2652(m, c)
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
	r = Fn2646(m, c)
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
	Fn2805(m)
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
func Fn2695(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4587(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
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
func Fn2716(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, i, 8415937, i)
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
func Fn2727(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8522092, a)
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
	Fn2728(m, l1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2746(m *base.Module, l0 int32, l1 int32) {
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if g != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[123]))
	if i == 0 {
		goto d
	}
	j = 11252976
	d = *(*int32)(unsafe.Add(a, _consts[123]))
	if d <= 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	l = *(*int32)(unsafe.Add(a, _consts[125]))
	c = k + l*(d-1)
f:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[122])) = n
	*(*int64)(unsafe.Add(a, _consts[126])) = q
	o = 11252976
	p = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = p - 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	Fn4337(m, 11252928)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	goto g
e:
	c = 0
	goto f
}
func Fn2755(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, i, k, 0, h, j)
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
	Fn2806(m, d, d)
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
func Fn2762(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8463613, a)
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
	Fn2761(m, l1, 1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, c, i, j int32
	var k int64
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d)+276))
	if f != 0 {
		goto b
	}
	c = l1 + l2<<4
	m.StepsLeft = a - 1
	Fn4338(m, c+32)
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
	Fn2907(m, e, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, l4)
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
func Fn2784(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[127]))
	if f != d {
		goto c
	}
	h = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[82]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	e = Fn2912(m, h, q, s, 0, c)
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
	w = Fn4350(m, e, 0)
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
	Fn2805(m)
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
	o = Fn4407(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto h
	}
	g = 11250216
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
	goto d
h:
	g = 11250092
	goto i
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	i = v
	goto f
}
func Fn2795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4527(m, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2777(m, l0, c, l1)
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2796(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, e, n int32
	f = m.G0
	c = f - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	m.StepsLeft = a - 1
	g = Fn4527(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn2774(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn4361(m, c+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c))) = g + e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k + e
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8429201, c)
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
func Fn2797(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[128]))
	if d != c {
		goto e
	}
	r = i
f:
	m.StepsLeft = a - 1
	Fn2770(m, r)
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
	Fn4551(m, s, 8488902, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, l0)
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
	Fn4547(m, 16, 8451550, 0)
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
	j = *(*int32)(unsafe.Add(b, uint32(c)+268))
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
	v = *(*int32)(unsafe.Add(b, uint32(c)+284))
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
func Fn2799(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, d, c, h, f, i, j, k, l int32
	_ = k
	e = *(*int32)(unsafe.Add(b, _consts[7]))
	g = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if uint32(g) < uint32(l0) {
		goto a
	}
	d = l0
	c = e + 48
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+9))))
	if h != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn4466(m, j, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	d = d - 1
	c = c + 16
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = i + 1
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn2801(m *base.Module, l0 int32) int32 {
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
		f = 8464064
		goto a
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[129])))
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
	f = 8477836
	goto a
d:
	return 8481809
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	return j + 16
}
func Fn2803(m *base.Module, l0 int32) int32 {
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
		return 8464064
	}
	if b == 8 {
		g = *(*int32)(unsafe.Add(a, uint32(e)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+16))
		i = *(*int32)(unsafe.Add(a, uint32(h)+4))
		return i + 16
	}
	j = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[129])))
	return j
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, g, o, h, e, p, q, r, s, i, d int32
	var t, u int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[96]))
	if k != 0 {
		goto b
	}
	if l1&-2 != 16 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l != 6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2810(m, l0, 8422045, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 10 {
		goto f
	}
	h = l2
	e = f
g:
	switch e {
	case 0:
		i = 8464064
		goto d
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn2802(m, e)
	a = m.M
	b = m.StepsLeft
	d = s
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn2809(m, l0, 8458152, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	e = o
	goto g
d:
	d = i
	goto a
i:
	i = 8477836
	goto d
h:
	d = 8481809
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = r + 16
	goto a
}
func Fn2815(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e int32
	a = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	if a&2 != 0 {
		if l1 != 0 {
			b = 8406510
		} else {
			b = 8406502
		}
		return b
	}
	if a&1 != 0 {
		if l1 != 0 {
			c = 8495796
		} else {
			c = 8495726
		}
		return c
	}
	if a&268435456 != 0 {
		if l1 != 0 {
			d = 8461127
		} else {
			d = 8461071
		}
		return d
	}
	if l1 != 0 {
		e = 8416206
	} else {
		e = 8415985
	}
	return e
}
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, d, e, j, k, l, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g == 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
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
		goto c
	}
a:
	m.StepsLeft = b - 1
	k = Fn2824(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	f = k
c:
	m.StepsLeft = b
	return f
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(h)
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, e, f, h, i, j, k, l, c int32
	g = *(*int32)(unsafe.Add(b, _consts[7]))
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
	i = Fn2821(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn2828(m, l0, l1, l3)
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
e:
	c = 1
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto e
}
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, d int32
	var j, e int64
	c = 0
	m.StepsLeft = b - 1
	f = Fn2891(m, l0, c, c, l3, l2, l4)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 48
		h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
		j = *(*int64)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+36)) = e
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = e
		d = 0
	} else {
		d = -1
	}
	m.StepsLeft = b
	return d
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = Fn4609(m, l3&-8+24)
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
	j = Fn4467(m, i, l1, c)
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
func Fn2863(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn4609(m, l2&-8+24)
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
	j = Fn4465(m, i, c)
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
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[131]))
	if h == i {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn2505(m, l0, h)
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+268))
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
	q = *(*int32)(unsafe.Add(b, uint32(l0)+284))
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
func Fn2901(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn4609(m, d&-8+24)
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
	H = Fn2896(m, l0, e)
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
func Fn2902(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn4609(m, l2&-8+24)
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
	i = Fn2896(m, l0, c)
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
func Fn2911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = Fn4609(m, l3&-8+24)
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
	Fn2908(m, l0, l1, 8516785, 4, c)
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
func Fn2929(m *base.Module, l0 int32) {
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
	h = Fn4173(m, g, b+12, b+8, 0)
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
	Fn4551(m, 0, 8427787, b)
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
func Fn2946(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2947(m, l1)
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
	l = *(*int32)(unsafe.Add(b, _consts[96]))
	if l != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn4464(m, l0, l1, 11252440)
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
	Fn4478(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn2963(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[96]))
	if f == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+76))
	d = 2
	i = *(*int32)(unsafe.Add(b, uint32(h+int32(uint32(l0)>>(uint(d)%32))&1073741820-12)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	Fn4545(m, d, 8523566, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn2966(m, l0, l1, l2, l3, d+12)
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
	Fn4321(m, c)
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
	Fn4336(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = *(*int32)(unsafe.Add(a, _consts[96]))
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
				*(*int32)(unsafe.Add(a, _consts[132])) = c
				*(*int32)(unsafe.Add(a, uint32(b))) = 11253092
			}
		}
	}
	return
}
func Fn2985(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, k, l, i, d, c, n, e, o, f, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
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
	k = Fn2986(m, l0, h)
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
	p = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if p != 1 {
		d = g
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn2986(m, g, f)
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
func Fn3005(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4371(m, l0+f, g, l0+h)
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
	Fn4336(m, o)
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
func Fn3007(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4371(m, l0+f, l0+g, h)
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
	Fn4336(m, o)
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
func Fn3012(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4371(m, l0+n, e, h)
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
	Fn2963(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11252440
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn2963(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
	goto e
}
func Fn3021(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3020(m, l0, l1, d, c)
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
func Fn3022(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3020(m, l0, l1, d, c)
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
func Fn3023(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3020(m, l0, l1, d, c)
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
func Fn3026(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3025(m, l0, l1, d, c)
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
func Fn3027(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3025(m, l0, l1, d, c)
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
func Fn3028(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3025(m, l0, l1, d, c)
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
func Fn3039(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3038(m, l0, l1, d, c)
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
func Fn3040(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3038(m, l0, l1, d, c)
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
func Fn3043(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3042(m, l0, l1, d, c)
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
func Fn3044(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3042(m, l0, l1, d, c)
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
func Fn3047(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3046(m, l0, l1, d, c)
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
func Fn3048(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3046(m, l0, l1, d, c)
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
func Fn3050(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4368(m, l0+f, g, l0+h)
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
	Fn4336(m, o)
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
func Fn3052(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4368(m, l0+f, l0+g, h)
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
	Fn4336(m, o)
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
func Fn3057(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4368(m, l0+n, e, h)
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
	Fn2963(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11252440
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn2963(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
	goto e
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn4378(m, l0+i, d)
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
	Fn4336(m, q)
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
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = 11252440
		goto d
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3065(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4374(m, l0+f, l0+g, h)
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
	Fn4336(m, o)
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
func Fn3069(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4374(m, l0+n, e, h)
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
	Fn2963(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11252440
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn2963(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
	goto e
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn3279(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3291(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3292(m, l0+16, h, e, l1, l0)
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
	Fn4336(m, q)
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
func Fn3298(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3295(m, l0+16, f, c, l1, l0)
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
	Fn2963(m, d, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		f = 11252440
		goto b
	}
e:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	goto d
}
func Fn3299(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3284(m, l0+h, i, e, l1, l0)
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
	Fn4336(m, r)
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
func Fn3304(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3287(m, l0+g, f, c, l1, l0)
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
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 11252440
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	f = Fn2969(m, l0, l2, int32(uint32(e)>>31))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	c = 11252440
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
	Fn3275(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn2964(m, l+24, l0)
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
	Fn2970(m, i+24, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3308(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3309(m, l0, l1)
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
func Fn3311(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3312(m, l0, l1)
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
func Fn3314(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3315(m, l0, l1)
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
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3318(m, l0, l1)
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
func Fn3382(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3383(m, l0, l1)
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
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn3383(m, l0, l1)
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
	Fn4336(m, j)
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
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3415(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn4465(m, j, c)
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
	Fn2953(m)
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
	Fn4336(m, q)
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
func Fn3423(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4465(m, g, c)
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
	Fn2953(m)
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
	Fn4336(m, o)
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
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3482(m, f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2800(m, f, l0+g)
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
	Fn4336(m, n)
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
func Fn3513(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3508(m, l0+f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3534(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3529(m, l0+f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3550(m, f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3553(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3550(m, l0+f, g, 1, l1, l0)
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
	Fn4336(m, l)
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
func Fn3555(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3550(m, l0+f, l0+g, 8, l1, l0)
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
	Fn4336(m, l)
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
func Fn3557(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3550(m, l0+f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3560(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4336(m, j)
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
func Fn3614(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3610(m, l0+f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3627(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3626(m, f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3630(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3626(m, l0+f, l0+g, 6, l1, l0)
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
	Fn4336(m, l)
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
func Fn3634(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+f<<4)+11)))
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
func Fn3649(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4125(m, i, j, k)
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
func Fn3708(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn3703(m, l0, l1, e, c)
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
func Fn3787(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2456(m, l0+p, h, q, c, d)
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
func Fn3789(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[134]))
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
	R = Fn6131(m, f+16, d+16, z)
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
	aa = Fn4166(m, o, i, u)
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
	C = *(*int32)(unsafe.Add(a, _consts[134]))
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
	X = Fn6131(m, h+16, c+16, G)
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
	Fn2816(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto m
n:
	m.StepsLeft = b - 1
	S = Fn4509(m, c)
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
func Fn3809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, d int32
	e = *(*int32)(unsafe.Add(b, _consts[135]))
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
	h = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if h != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn2986(m, l0, c)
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
func Fn3817(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4545(m, 8, 8479160, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3626(m, c, e, 1, l1, l0)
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
	Fn3508(m, f, g, 1, l1, l0)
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
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4605(m, d)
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
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2639(m, c, 1)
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
func Fn3854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, e, f, k, l, n, o, p, q, r, s, t int32
	var u, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + h
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[96])) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+64))
	s = base.I32_div_s(l1-r, int32(28))
	m.StepsLeft = b - 1
	t = Fn3806(m, l0, l1, p, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = t
c:
	m.StepsLeft = b
	return g
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	e = 28
	f = j + d*e + e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if k != 1 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn2986(m, l0, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3860(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if k != 1 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn2986(m, l0, e)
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
func Fn3867(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4391(m, l0+f, g, l0+h)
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
	Fn4336(m, o)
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
func Fn3869(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4391(m, l0+f, l0+g, h)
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
	Fn4336(m, o)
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
func Fn3874(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4391(m, l0+n, e, h)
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
	Fn2963(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 11252440
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn2963(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 11252440
	goto e
}
func Fn3894(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4551(m, e, 8397539, e)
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
func Fn3900(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn6131(m, e+16, c+16, r)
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if G != 1 {
		k = v
		goto d
	}
	w = v
i:
	m.StepsLeft = b - 1
	H = Fn2986(m, l0, w)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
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
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	if p == 0 {
		goto h
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2957(m, l2)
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
	Fn2956(m, l2)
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
		i = 8464064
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
	u = Fn2802(m, e)
	a = m.M
	b = m.StepsLeft
	d = u
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4553(m, 8457128, c)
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
	i = 8477836
	goto c
l:
	d = 8481809
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = t + 16
	goto a
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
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
	k = Fn2986(m, l0, d)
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
func Fn3942(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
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
	k = Fn2986(m, l0, d)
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
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[136]))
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
	B = Fn6131(m, e+16, c+16, q)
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
func Fn3963(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[96]))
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
func Fn3968(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3975(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3976(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3977(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3983(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3984(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4058(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4071(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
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
		i = Fn3402(m, l0, l1)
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
func Fn4075(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn3703(m, l0, l1, e, c)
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
func Fn4088(m *base.Module, l0 int32) {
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
	Fn4321(m, h)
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
	Fn4336(m, c)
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
func Fn4097(m *base.Module) int32 {
	a := m.M
	var d, c, g, l, e, n, h, o, p, q, r, b, s, i, j, k int32
	var t, f int32
	d = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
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
	p = *(*int32)(unsafe.Add(a, _consts[137]))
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
	j = 8456567
f:
	return j
e:
	j = i + 16
	goto f
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, d, i, j, k, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(l1) {
		c = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f != 2 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = 16
	i = *(*int32)(unsafe.Add(a, uint32(h+l1<<4-d)))
	return i + d
a:
	return c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j+l1<<4-16)))
	c = k
	goto a
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if g&4 == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn4103(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, c, d, h, i, g int32
	e = *(*int32)(unsafe.Add(b, _consts[138]))
	if e != 0 {
		goto b
	}
	f = 11252760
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
	i = *(*int32)(unsafe.Add(b, uint32(d)+100))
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
func Fn4108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, e, f, i, j, k int32
	var l int64
	g = m.G0
	d = 48
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l0 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = h
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	m.StepsLeft = c - 1
	j = Fn4109(m, b, f)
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
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4111(m, l0, l1, h, d, 2, b, d)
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
func Fn4124(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(c, _consts[96]))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0 + 16
	d = l1 & 15
	if d == 6 {
		goto d
	}
	e = 8496753
e:
	if d == 5 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a - 1
	Fn4123(m, l1, f, b)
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
	Fn2796(m, 8470219, 0)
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
	e = 8496701
	goto e
f:
	f = 8496774
	goto g
}
func Fn4132(m *base.Module, l0 int32) {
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
	o = 11252012
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if p&4 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[140]))
	t = *(*int32)(unsafe.Add(a, _consts[141]))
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
	q = *(*int32)(unsafe.Add(a, _consts[142]))
	if uint32(q) <= uint32(d) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[140]))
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
func Fn4135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[7]))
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
	j = *(*int32)(unsafe.Add(a, _consts[7]))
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
	k = Fn4095(m, j)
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
	Fn4553(m, 8493237, c)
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
	h = 8581403
	goto c
f:
	t = 8581403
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
	p = Fn4095(m, f)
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
	s = 8581403
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto l
q:
	s = 8550478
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
	w = 8456567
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
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn6155(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	h = Fn4465(m, 11252012, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if h == 0 {
		m.StepsLeft = b - 1
		Fn6156(m, c)
		a = m.M
		b = m.StepsLeft
		e = -1
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[143]))
		e = j - 1
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return e
}
func Fn4144(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, h, c, k, l, n, f, e, g, o, p, q, r, s int32
	var t int32
	_ = l
	i = m.G0
	d = i - 32
	m.G0 = d
	j = m.G0
	h = 16
	c = j - h
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + h
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	l = Fn4146(m, l0, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = 10169616
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if o == f {
		goto e
	}
f:
	e = e + 8
	goto d
g:
	if base.B2i32(g != 0) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(d))) = l0 + 16
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8500585, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = c + 16
	goto g
a:
	goto i
e:
	m.StepsLeft = a - 1
	p = Fn4385(m, n, f, g, f)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto a
	}
	goto f
h:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 1 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if r != 95 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l1
	m.StepsLeft = a - 1
	Fn4545(m, 8192, 8552935, d+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4148(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[144]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[145]))
	if d != 0 {
		goto d
	}
e:
	base.MemoryCopy(m, int32(11252160), l0, int32(56))
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[144])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4476(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[145]))
	m.StepsLeft = a - 1
	Fn4606(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[145])) = 0
	goto e
}
func Fn4151(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	e = 0
	*(*uint8)(unsafe.Add(b, _consts[146])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4152(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[147]))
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
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, _consts[147])) = 0
	goto d
}
func Fn4153(m *base.Module) {
	a := m.M
	var c, d, e, b int32
	_, _, _ = c, d, e
	c = 11252060
	*(*int32)(unsafe.Add(a, _consts[148])) = 0
	*(*int64)(unsafe.Add(a, _consts[149])) = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = 12
	d = 11252352
	*(*int32)(unsafe.Add(a, _consts[151])) = 0
	*(*int64)(unsafe.Add(a, _consts[152])) = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = 28
	e = 11252420
	*(*int32)(unsafe.Add(a, _consts[154])) = 0
	*(*int64)(unsafe.Add(a, _consts[155])) = 0
	*(*int32)(unsafe.Add(a, _consts[156])) = 4
	*(*int64)(unsafe.Add(a, _consts[157])) = 0
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[161])) = b
	return
}
func Fn4155(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, _consts[162]))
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
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(b, _consts[162])) = l0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	if l1&64 != 0 {
		b = 8415660
		goto a
	}
	if l1&32 != 0 {
		b = 8415715
		goto a
	}
	if l0&l1&65536 == 0 {
		goto b
	}
	b = 8500357
a:
	d = *(*int32)(unsafe.Add(c, _consts[163]))
	m.StepsLeft = a - 1
	Fn2776(m, d, b, 0)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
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
func Fn4163(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, b, g, h int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 2 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		if c != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		} else {
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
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
func Fn4176(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[164]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	f = Fn4452(m, e, l0, c)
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
	n = Fn4586(m)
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
	k = Fn4614(m, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto e
}
func Fn4179(m *base.Module, l0 int32) int32 {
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
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn4188(m, l2)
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
	g = 1436
	goto i
j:
	h = 1435
	goto k
}
func Fn4211(m *base.Module, l0 int32, l1 int32) {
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
	t = 11252240
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto d
	}
	g = l
e:
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	w = *(*int32)(unsafe.Add(a, _consts[166]))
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
	z = Fn6131(m, e+16, l0+16, p)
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
	B = Fn4455(m, 11252240, l0, c)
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
	u = Fn4509(m, l0)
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
func Fn4212(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4174(m, h)
	b = m.M
	a = m.StepsLeft
	e = i
c:
	if e != 0 {
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	m.StepsLeft = a - 1
	l = Fn4264(m, d, k)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = d + 16
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8500625, c)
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
func Fn4218(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = int32(*(*uint8)(unsafe.Add(b, _consts[167])))
	if e&1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4183(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 101
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(g)
	if l0 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*uint8)(unsafe.Add(b, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	h = Fn4184(m, l0+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	m.StepsLeft = a
	return
}
func Fn4220(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	g = *(*int32)(unsafe.Add(a, uint32(w)+84))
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
func Fn4226(m *base.Module, l0 int32) {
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
	Fn4547(m, 64, 8397979, 0)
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
	Fn4547(m, 64, 8397780, 0)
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
	if base.B2i32(e != 551)&base.B2i32(e != 516) != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8397930, 0)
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
	Fn4547(m, 64, 8394923, 0)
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
	s = Fn6131(m, j+16, 8522611, 7)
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
func Fn4248(m *base.Module, l0 int32) int32 {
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
									p = Fn4248(m, o)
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
func Fn4249(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if base.B2i32(uint32(c-768) < 3)|base.B2i32(c == 516)|base.B2i32(c == 551) == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g != 4 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	d = Fn4182(m, f, 156, l0, f)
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
	Fn4547(m, 64, 8397825, 0)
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
func Fn4253(m *base.Module, l0 int32) {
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
	Fn4219(m, b+8, f)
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
	Fn4246(m, b+8)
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
	i = Fn4182(m, d, 70, b+8, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(i)+16)) = 4
	goto b
}
func Fn4254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, e, f, g, j, b int32
	h = *(*int32)(unsafe.Add(c, _consts[168]))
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
func Fn4258(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn4212(m, d, 8487072)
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
func Fn4280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, d, r, j, k, l, e, f, g, h, s, t, n, o, i int32
	var p, u, v int32
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if d != r {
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
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[2]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[2]))))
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
	p = 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2 + p
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1 + p
	u = *(*int32)(unsafe.Add(b, uint32((l0-1)&65535<<2)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8481598, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
func Fn4289(m *base.Module, l0 int32) int32 {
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
	g = 8522611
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
func Fn4296(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4263(m, e)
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
	i = Fn4184(m, l1+8)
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
func Fn4306(m *base.Module) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, f, g, h, i, c int32
	e = 0
	b = 11252160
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
func Fn4311(m *base.Module, l0 int32) int32 {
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
func Fn4314(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, f, e, g, b int32
	d = 1
	a = *(*int32)(unsafe.Add(c, _consts[167]))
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
			g = *(*int32)(unsafe.Add(c, uint32(l0)+100))
			b = base.B2i32(g != l1)
		}
	}
	return b
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4219(m, d, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	l = Fn4235(m, l0, 123, d, e)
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
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4219(m, e, j)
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
	o = Fn4235(m, l0, 51, c+8, g)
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
	l = Fn4235(m, l0, 52, e, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn4331(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	g = Fn2846(m, c, f)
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
	Fn4547(m, 1, 8444543, 0)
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
	*(*int32)(unsafe.Add(b, uint32(d)+160)) = 11158048
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 48
	*(*int32)(unsafe.Add(b, _consts[171])) = d
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8498672, 0)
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
func Fn4337(m *base.Module, l0 int32) {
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
	Fn4321(m, g)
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
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[172])))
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
func Fn4342(m *base.Module, l0 int32) {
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
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn4605(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[172])))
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
func Fn4376(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c))) = n + 16
	m.StepsLeft = a - 1
	Fn4545(m, 4096, 8463391, c)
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
func Fn4385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[2]))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[2]))))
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
func Fn4399(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn4398(m, c, g)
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
func Fn4406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, c, h, i, j int32
	e = 0
	f = *(*int32)(unsafe.Add(d, uint32(l0)+268))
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
	i = *(*int32)(unsafe.Add(d, uint32(l0)+284))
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
func Fn4407(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(b, uint32(l0)+268))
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
	o = *(*int32)(unsafe.Add(b, uint32(l0)+284))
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
func Fn4408(m *base.Module, l0 int32) int32 {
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
func Fn4419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var l, j, b, c, d, e, f, g, h, i int32
	if l0 == l2 {
		goto a
	}
	l = base.B2i32(uint32(l1) < uint32(l3))
	if uint32(l1) < uint32(l3) {
		goto b
	}
	j = l3
c:
	b = l0
	c = l2
	d = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto e
	}
	e = 1
	f = int32(*(*uint8)(unsafe.Add(k, uint32(b))))
	g = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
	if uint32(f-65) < 26 {
		goto f
	}
	h = f
g:
	if uint32(g-65) < 26 {
		goto h
	}
	i = g
i:
	if h == i {
		b = b + e
		c = c + e
		d = d - e
		goto d
	}
	m.StepsLeft = a
	return h - i
a:
	m.StepsLeft = a
	return 0
b:
	j = l1
	goto c
e:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - l
f:
	h = f | 32
	goto g
h:
	i = g | 32
	goto i
}
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = Fn6131(m, t+16, e, l2)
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
	N = Fn4609(m, k)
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))))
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
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	goto f
	goto f
}
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4417(m, l1, n)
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
	C = Fn6131(m, e+16, c+16, r)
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
	Fn4610(m, c)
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
	x = Fn4509(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn4430(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d int32
	m.StepsLeft = c - 1
	a = Fn4590(m)
	b = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 80
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10170688
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	m.StepsLeft = c
	return a
}
func Fn4434(m *base.Module, l0 int32) {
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
	k = Fn4609(m, c<<4|8)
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
	g = Fn4614(m, c<<4|8)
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
	i = Fn4596(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto b
}
func Fn4438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var k, l, n, a, d, e, o, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, _consts[20]))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(c, _consts[19]))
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
func Fn4439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var g, h, c, d, i, e, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[20]))
	h = *(*int32)(unsafe.Add(b, _consts[19]))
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
func Fn4443(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, p, q, r, c, e, g, s, t, u, h, l, v, w, x, y int32
	var z, d, f, i, A, B, C, j, n, D, o int32
	_ = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&32 != 0 {
		goto c
	}
	if l0 == 11252608 {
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
	w = 11252608
	x = *(*int32)(unsafe.Add(a, _consts[173]))
	y = *(*int32)(unsafe.Add(a, _consts[174]))
	z = *(*int32)(unsafe.Add(a, _consts[175]))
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
func Fn4444(m *base.Module, l0 int32) int32 {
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
func Fn4489(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4498(m *base.Module, l0 int32, l1 int32) {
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
func Fn4500(m *base.Module, l0 int32, l1 int32) {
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
func Fn4520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, e, g int32
	d = l1 + l3
	m.StepsLeft = a - 1
	b = Fn4609(m, d&-8+24)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	e = b + 16
	if l1 != 0 {
		base.MemoryCopy(m, e, l0, l1)
	} else {
	}
	if l3 != 0 {
		base.MemoryCopy(m, l1+e, l2, l3)
	} else {
	}
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(e+d))) = uint8(g)
	m.StepsLeft = a
	return b
}
func Fn4536(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, c, g, h int32
	e = *(*int32)(unsafe.Add(a, _consts[176]))
	if e == 0 {
		goto b
	}
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(d)
	c = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = c
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[161])) = c
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	g = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	Fn5958(m, g, -1)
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
	Fn6019(m, -1)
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
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i int32
	m.StepsLeft = a - 1
	c = Fn4527(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4540(m, l0, l1, l2, c)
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h int32
	d = l2 + l3
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn133(m, l1, f)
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
	Fn4545(m, 2, 8468072, 0)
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
func Fn4561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, q, r, e, k, s, t, l, n, u, v, f, w, x, y int32
	var o, z, A, B, c, C, g, D int32
	var d, h, E, F, p int64
	_, _ = w, A
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == 4 {
		goto c
	}
	e = i
d:
	if e == 3 {
		goto e
	}
	l = e
f:
	if l == 2 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	v = Fn6121(m, l1+16)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(v != 0)
i:
	w = 11253748
	x = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(f)
	if base.B2i32(f == 0)|x&1 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[181]))
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn4614(m, 65536)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	A = 11253744
	*(*int32)(unsafe.Add(a, _consts[181])) = o
	*(*int64)(unsafe.Add(a, _consts[182])) = 70368744187665
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[181]))
	if C != 0 {
		goto k
	}
l:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	D = Fn5975(m, c)
	a = m.M
	b = m.StepsLeft
	E = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	if D != 0 {
		goto m
	}
	p = E + F*1000000000
n:
	*(*int64)(unsafe.Add(a, _consts[183])) = p
	m.G0 = c + 16
b:
	m.StepsLeft = b
	return 0
a:
	f = 1
	goto i
c:
	j = 4
	m.StepsLeft = b - 1
	q = Fn4385(m, l1+16, j, 8477836, j)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = r
	goto d
e:
	k = 3
	m.StepsLeft = b - 1
	s = Fn4385(m, l1+16, k, 8421599, k)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = t
	goto f
g:
	n = 2
	m.StepsLeft = b - 1
	u = Fn4385(m, l1+16, n, 8456007, n)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto a
	}
	goto h
j:
	m.StepsLeft = b
	return 0
k:
	d = 0
	*(*int64)(unsafe.Add(a, _consts[184])) = d
	*(*int64)(unsafe.Add(a, _consts[185])) = d
	*(*int64)(unsafe.Add(a, _consts[186])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[187])) = d
	*(*int64)(unsafe.Add(a, _consts[188])) = d
	*(*int64)(unsafe.Add(a, _consts[189])) = d
	*(*int32)(unsafe.Add(a, _consts[190])) = 1
	g = 0
	*(*int32)(unsafe.Add(a, _consts[191])) = g
	*(*int32)(unsafe.Add(a, _consts[192])) = g
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(g)
	goto l
m:
	p = h
	goto n
}
func Fn4582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, e, h, c, i, j int32
	d = l1 & 2097151
	if d == 0 {
		goto a
	}
	e = l1 & -2097152
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if l0 == h {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4566(m, 8501855)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a - 1
	f = Fn4583(m, l0, l1)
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
	c = *(*int32)(unsafe.Add(b, uint32(e|int32(uint32(d)>>10)&2044)+416))
	if !(c < 0) {
		m.StepsLeft = a
		return c << 12 & 4190208
	}
	i = *(*int32)(unsafe.Add(b, uint32(c&31<<2)+uint32(_consts[194])))
	m.StepsLeft = a
	return i
}
func Fn4601(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, e, l, n, o, d, f, g int32
	c = *(*int32)(unsafe.Add(b, _consts[195]))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h != 0 {
		goto a
	}
	e = l0 + 4095
	m.StepsLeft = a - 1
	l = Fn4602(m, c, int32(uint32(e)>>12))
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = o + e&-4096
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) < uint32(f) {
		goto c
	}
	g = d
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a
	return l
a:
	i = *(*int32)(unsafe.Add(b, uint32(c)+200))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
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
c:
	g = f
	goto d
}
func Fn4608(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, k, e, f, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[195]))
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
	Fn4578(m, c, d, int32(uint32(l0)>>(uint(f)%32))&511, int32(uint32(e)>>(uint(f)%32)))
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)+204))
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
	Fn4566(m, 8501855)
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
func Fn4613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = base.I64_extend_i32_u(l2) + base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
	if 4294967296 <= uint64(d) {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4609(m, base.I32_wrap_i64(d))
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return g
b:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
	if 4294967296 <= uint64(d) {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4611(m, l0, base.I32_wrap_i64(d))
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return g
b:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(l1)
	if 4294967296 <= uint64(d) {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4617(m, l0, base.I32_wrap_i64(d))
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return g
b:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8558745, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4618(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int64(uint64(f)>>32) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8558745, b)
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
	d = base.I32_wrap_i64(f)
	m.StepsLeft = a - 1
	e = Fn4609(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryFill(m, e, int32(0), d)
	goto d
}
func Fn4619(m *base.Module, l0 int32) int32 {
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
	if A == 0 {
		goto d
	}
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
	k = q + r
	t = *(*int32)(unsafe.Add(b, uint32(k)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = k
		goto e
	}
	v = s
	l = k
f:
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
		goto f
	}
	d = x
b:
	n = d - l0
g:
	i = n + 1
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = n
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8562411, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = 0
	goto g
h:
	m.StepsLeft = a - 1
	y = Fn4609(m, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if i != 0 {
		goto i
	}
j:
	m.G0 = e + 16
	m.StepsLeft = a
	return y
c:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, y, l0, i)
	goto j
}
func Fn4620(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8562411, b)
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
	m.StepsLeft = a - 1
	d = Fn4609(m, e)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+d))) = uint8(h)
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn4621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, g, h, i int32
	f = m.G0
	c = f - 16
	m.G0 = c
	e = l1 + 1
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8562411, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a - 1
	Fn4572(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	d = Fn6155(m, e)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
e:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(g)
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	base.MemoryCopy(m, d, l0, l1)
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn4629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, h, i, j, k, f, d, l int32
	c = *(*int32)(unsafe.Add(b, _consts[195]))
	m.StepsLeft = a - 1
	e = Fn4581(m, l1)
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
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+224)))
	m.StepsLeft = a - 1
	i = Fn4582(m, c, l0-h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+224)))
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
	Fn4630(m, l0)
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
func Fn4634(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, e, i, j, k, l int32
	f = (l1 + 4112) & -4096
	g = f - 17
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn4612(m, c, f, j+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
b:
	h = 239
	if uint32(l1) <= uint32(h) {
		goto c
	}
	d = g
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	m.StepsLeft = a - 1
	e = Fn4609(m, d&-24+24)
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
c:
	d = h
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn4644(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 2735
	*(*int32)(unsafe.Add(b, uint32(c))) = 2736
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	c = Fn6155(m, l0)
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
func Fn4669(m *base.Module, l0 int32) {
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
func Fn4685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			l = Fn4692(m, l0, l1, l2, l3, l4, k, i)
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
func Fn4696(m *base.Module, l0 int32) {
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
func Fn4711(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[26]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	m.StepsLeft = c - 1
	f = Fn4432(m, a+16, a)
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
func Fn4743(m *base.Module, l0 int32, l1 int32) {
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
	Fn4610(m, l0)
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
	Fn4610(m, c)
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
func Fn4768(m *base.Module, l0 int32, l1 int32) {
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
	p = 10315808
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
		Fn4767(m, l1, G)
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
			Fn4767(m, l1, p+h)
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
		Fn4767(m, l1, L)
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
			Fn4767(m, l1, j+i)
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
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4781(m *base.Module, l0 int32, l1 int32) {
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
func Fn4785(m *base.Module, l0 int32, l1 int32) {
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
func Fn4786(m *base.Module, l0 int32, l1 int32) {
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
func Fn4787(m *base.Module, l0 int32, l1 int32) {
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
func Fn4799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4810(m *base.Module, l0 int32, l1 int32) {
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
	l = 10318864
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
		Fn4809(m, l1, B)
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
			Fn4809(m, l1, l+g)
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
		Fn4809(m, l1, G)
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
			Fn4809(m, l1, q+h)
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
func Fn4811(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4814(m *base.Module, l0 int32, l1 int32) {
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
	l = 10318864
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
		Fn4813(m, l1, B)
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
			Fn4813(m, l1, l+g)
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
		Fn4813(m, l1, G)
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
			Fn4813(m, l1, q+h)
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
func Fn4818(m *base.Module, l0 int32, l1 int32) {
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
	l = 10318864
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
		Fn4817(m, l1, B)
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
			Fn4817(m, l1, l+g)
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
		Fn4817(m, l1, G)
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
			Fn4817(m, l1, q+h)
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
func Fn4819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4336155066020087143
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -8526495038839145832
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 8526495042105434608
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn4822(m *base.Module, l0 int32, l1 int32) {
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
	l = 10318864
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
		Fn4821(m, l1, B)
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
			Fn4821(m, l1, l+g)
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
		Fn4821(m, l1, G)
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
			Fn4821(m, l1, q+h)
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
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn4948(m, l0, l2, 8558011)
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
func Fn4840(m *base.Module, l0 int32, l1 int32) {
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
			f = ac + 10345024
			g = ac + 10344000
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
					d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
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
func Fn4847(m *base.Module, l0 int32, l1 int32) {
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
	Fn4848(m, l0, d)
	c = m.M
	a = m.StepsLeft
	m.G0 = d + 32
	m.StepsLeft = a
	return
}
func Fn4851(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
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
func Fn4872(m *base.Module, l0 int32, l1 int32) {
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
func Fn4873(m *base.Module, l0 int32, l1 int32) {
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
	l = 8508175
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
	ag = Fn6131(m, u+16, l, n)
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
	Fn5906(m, v, 8192, 8555872, v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto w
	}
	j = v
	goto a
k:
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))))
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
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))))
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
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, p, q, i, j, k, l, n, o, r int32
	var t, s int64
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = l2 - d
	if uint32(e) <= uint32(l4) {
		f = l3
		g = l5 + d<<3
		h = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if h != 0 {
				m.StepsLeft = a - 1
				Fn4915(m, l0, f, g)
				b = m.M
				a = m.StepsLeft
				f = f - -64
				g = g + 8
				h = h - 1
				continue
			}
			break
			break
		}
		c = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c != 64 {
				p = l0 + c
				t = *(*int64)(unsafe.Add(b, uint32(l5+l6+c)))
				s = *(*int64)(unsafe.Add(b, uint32(p)))
				*(*int64)(unsafe.Add(b, uint32(p))) = (t ^ int64(uint64(s)>>47) ^ s) * 2654435761
				c = c + 8
				continue
			}
			break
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
			if k != 0 {
				m.StepsLeft = a - 1
				Fn4915(m, l0, i, j)
				b = m.M
				a = m.StepsLeft
				i = i - -64
				j = j + 8
				k = k - 1
				continue
			}
			break
			break
		}
		r = q
	} else {
		l = l3
		n = l5 + d<<3
		o = l4
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if o != 0 {
				m.StepsLeft = a - 1
				Fn4915(m, l0, l, n)
				b = m.M
				a = m.StepsLeft
				l = l - -64
				n = n + 8
				o = o - 1
				continue
			}
			break
			break
		}
		r = d + l4
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) {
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
	Fn6173(m, c, g, f, h, f)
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
	Fn6173(m, d, j, i, k, i)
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
func Fn4943(m *base.Module, l0 int32) int32 {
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
	c = Fn4417(m, l0, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o == 0 {
		goto f
	}
	f = o
g:
	g = *(*int32)(unsafe.Add(b, _consts[205]))
	A = *(*int32)(unsafe.Add(b, _consts[206]))
	p = *(*int32)(unsafe.Add(b, uint32(g+(A|f)<<2)))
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
	B = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(B != f) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != C {
		goto d
	}
	m.StepsLeft = a - 1
	D = Fn6131(m, e+16, c+16, r)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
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
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	v = F - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto e
	}
	if u&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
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
	y = Fn4509(m, c)
	b = m.M
	a = m.StepsLeft
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = z
	goto g
b:
	k = 0
	goto i
j:
	E = *(*int32)(unsafe.Add(b, uint32(k)))
	l = E
	goto k
l:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn4944(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn4415(m, l0, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, _consts[6]))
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
	I = Fn4452(m, 11255252, G, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, x)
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
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[207]))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
			f = 1
			i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[207]))))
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
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn4975(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, f, i, g, j, k int32
	d = l0 - 12
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto a
	}
b:
	c = l0 - 4
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = 0
		goto b
	}
e:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	g = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if g != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4610(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto d
f:
	base.MemoryFill(m, f, int32(0), g)
	goto g
}
func Fn4978(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4609(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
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
	Fn2624(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[23]))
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
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 11255300
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 28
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
func Fn4987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, e, k, l, f, g, n int32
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
	Fn4634(m, l0, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = e
	g = l
d:
	*(*uint8)(unsafe.Add(a, uint32(f+g+15))) = uint8(h)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	goto b
c:
	e = 1
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b int32
	var c, d, e, f int64
	b = 0
	base.MemoryFill(m, l0, b, int32(120))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	c = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = f
	return
}
func Fn5011(m *base.Module, l0 int32, l1 int32) {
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
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[208]))
	if uint32(o) <= 11 {
		goto d
	}
	c = 8439109
e:
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D == 0 {
		goto f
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
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		w = y
		n = n + x
		goto h
	}
	f = y
b:
	e = f - c
i:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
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
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
d:
	C = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[209])))
	c = C
	goto e
f:
	e = 0
	goto i
k:
	base.MemoryCopy(m, z, c, e)
	goto l
}
func Fn5034(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5037(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[210]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn5038(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[210]))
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
func Fn5047(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[210]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5048(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5050(m *base.Module, l0 int32) int32 {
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
	d = Fn4596(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	base.MemoryCopy(m, d, l0, int32(152))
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
func Fn5052(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, S, g, T, h, U, y, i, V, n, d, z, A, B, C, o int32
	var D, E, F, p, G, H, W, e, f, c, X, I, J, j, K, Y int32
	var Z, aa, ab, L, ac, ad, q, r, ae, N, s, O, k, l, af, P int32
	var ag, ah, Q, t, R, u, v, ai, w, aj, ak int32
	_, _ = ab, ac
	x = 0
	if l1&3 == x {
		d = l1
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if S == 0 {
		goto h
	}
	g = l1 + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if T == 0 {
		e = g
		goto b
	}
	h = l1 + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if U == 0 {
		e = h
		goto b
	}
	y = 3
	i = l1 + y
	if i&y == 0 {
		d = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		e = i
		goto b
	}
	n = l1 + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	z = d - 5
	A = d - 4
i:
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
		goto i
	}
	F = C
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W != 0 {
		F = H
		p = p + G
		goto j
	}
	e = H
b:
	f = e - l1
k:
	m.StepsLeft = a - 1
	c = Fn4609(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	I = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	J = c + 16
	j = I
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = l1 + j
	if uint32(K) < uint32(l1+f) {
		goto m
	}
	aa = 0
	*(*uint8)(unsafe.Add(b, uint32(J+f))) = uint8(aa)
	ab = 11250896
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if L == 0 {
		goto n
	}
	q = L
o:
	r = *(*int32)(unsafe.Add(b, _consts[211]))
	ae = *(*int32)(unsafe.Add(b, _consts[212]))
	N = *(*int32)(unsafe.Add(b, uint32(r+(ae|q)<<2)))
	if N == -1 {
		goto d
	}
	s = N + r
	O = *(*int32)(unsafe.Add(b, uint32(s)+20))
	if O == c {
		u = s
		goto e
	}
	k = s
	l = O
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(af != q) != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(b, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if P != ag {
		goto f
	}
	m.StepsLeft = a - 1
	ah = Fn6131(m, l+16, c+16, P)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		u = k
		goto e
	}
f:
	Q = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if Q == -1 {
		goto d
	}
	t = Q + r
	R = *(*int32)(unsafe.Add(b, uint32(t)+20))
	if R != c {
		k = t
		l = R
		goto p
	}
	u = t
e:
	v = u
q:
	if v != 0 {
		goto r
	}
	w = x
s:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if w != 0 {
		goto t
	}
g:
	m.StepsLeft = a
	return
h:
	f = 0
	goto k
c:
	m.StepsLeft = a
	return
m:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(b, uint32(J+j))) = uint8(Z)
	j = j + 1
	goto l
n:
	m.StepsLeft = a - 1
	ac = Fn4509(m, c)
	b = m.M
	a = m.StepsLeft
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	q = ad
	goto o
d:
	v = 0
	goto q
r:
	ai = *(*int32)(unsafe.Add(b, uint32(v)))
	w = ai
	goto s
t:
	m.StepsLeft = a - 1
	Fn5053(m, l0, w)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn5057(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k int32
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
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	h = *(*int32)(unsafe.Add(b, _consts[210]))
	m.StepsLeft = a - 1
	Fn2776(m, h, 8438707, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn5058(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, d, i, j, k, c, l, n int32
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
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(k)+100))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[210]))
	m.StepsLeft = b - 1
	Fn2776(m, i, 8438707, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5062(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, k, d, l int32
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if k == 8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[210]))
	m.StepsLeft = b - 1
	Fn2776(m, i, 8438707, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn5068(m *base.Module, l0 int32) {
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
	d = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	if l0 == 11253396 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4610(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[213])) = e
	*(*int32)(unsafe.Add(b, _consts[214])) = e
	m.StepsLeft = a
	return
}
func Fn5070(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5074(m *base.Module, l0 int32, l1 int32) {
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
	Fn5018(m, f, l1)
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn5081(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	o = *(*int32)(unsafe.Add(b, _consts[210]))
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
func Fn5085(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5086(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 2
	goto d
}
func Fn5096(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, f, h, d, i, j, k, l, n, e int32
	var o int64
	g = m.G0
	c = g - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f&2097152 != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = o
	m.StepsLeft = a - 1
	l = Fn4171(m, c+8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = l
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	h = *(*int32)(unsafe.Add(b, _consts[82]))
	d = *(*int32)(unsafe.Add(b, uint32(h)+224))
	if f&2 == 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	j = Fn4520(m, 8534644, 1, d+16, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn5100(m *base.Module, l0 int32, l1 int32) {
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
	Fn5078(m, c+8, e, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn4465(m, h, e)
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
func Fn5111(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5128(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5129(m *base.Module, l0 int32, l1 int32) {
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
	Fn5018(m, l, l1)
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn5130(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5138(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5144(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5146(m *base.Module, l0 int32, l1 int32) {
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
	Fn5018(m, l, l1)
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn5148(m *base.Module, l0 int32, l1 int32) {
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
	Fn5041(m, l0, l1, n, 0, d, 16, h)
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
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8408976, g)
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
	k = *(*int32)(unsafe.Add(a, _consts[210]))
	if j == k {
		goto e
	}
	goto g
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+316))
	h = p
	goto d
}
func Fn5149(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-16)))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k&64 != 0 {
		goto b
	}
	f = 2
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
d:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto e
	}
f:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[210]))
	if h == i {
		goto d
	}
	goto f
g:
	m.StepsLeft = a
	return
b:
	f = 3
	goto c
}
func Fn5158(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j + (k-32)&-16
a:
	return c
b:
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
}
func Fn5163(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5165(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[210]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn5166(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[210]))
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
func Fn5168(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, uint32(c)+300))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l == 2 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a - 1
	Fn5041(m, l0, l1, k, 0, c, 1, f)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	i = *(*int32)(unsafe.Add(b, _consts[210]))
	if h == i {
		goto e
	}
	goto g
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+316))
	f = n
	goto d
}
func Fn5169(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, uint32(c)+184))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn5061(m, c, f, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5061(m, l1, l0, 0, b)
	d = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn4466(m, l2, b)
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
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5193(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5212(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn5018(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5216(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o, p int32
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
	f = *(*int32)(unsafe.Add(b, uint32(c)+320))
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	Fn5052(m, l1, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn5218(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[96]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8408976, f)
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
	q = *(*int32)(unsafe.Add(b, _consts[210]))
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
func Fn5227(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[210]))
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
func Fn5237(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5240(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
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
	l = *(*int32)(unsafe.Add(a, _consts[210]))
	if k == l {
		goto e
	}
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = o & 7927
	goto d
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p, d, q int32
	_, _ = f, k
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e != 0 {
		goto c
	}
a:
	f = 11252764
	g = *(*int32)(unsafe.Add(b, _consts[215]))
	h = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	*(*int32)(unsafe.Add(b, _consts[215])) = h
	i = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+24))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l1, l5, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[215])) = g
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	n = Fn2572(m, l0, 1, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn4111(m, n, l4, p, d, 1, l5, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn5252(m *base.Module, l0 int32, l1 int32) {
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
	h = c - 32
e:
	o = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	Fn5018(m, o, l1)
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
	Fn2805(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[96]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8408976, f)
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
	l = *(*int32)(unsafe.Add(b, _consts[210]))
	if k == l {
		goto f
	}
	goto h
d:
	h = g
	goto e
}
func Fn5257(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[210]))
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
func Fn5260(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	n = *(*int32)(unsafe.Add(b, _consts[210]))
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
func Fn5276(m *base.Module, l0 int32, l1 int32) {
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
	Fn564(m, c)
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn5292(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[210]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn5293(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn6131(m, h+o, i+o, n)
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
	Fn2805(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4551(m, k, 8408976, k)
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
	v = *(*int32)(unsafe.Add(a, _consts[210]))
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
func Fn5296(m *base.Module, l0 int32, l1 int32) {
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
	Fn5152(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[96]))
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
	*(*int32)(unsafe.Add(b, uint32(c))) = l + 16
	n = *(*int32)(unsafe.Add(b, _consts[210]))
	m.StepsLeft = a - 1
	o = Fn2795(m, n, -1, 8461050, c)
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
	Fn4551(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5301(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(b, uint32(c)+304))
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn5321(m *base.Module, l0 int32, l1 int32) {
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
	Fn5041(m, l0, l1, k, f, f, 64, l)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto d
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	i = *(*int32)(unsafe.Add(b, _consts[210]))
	if h == i {
		goto c
	}
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn5332(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, g, 8389030, c)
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
	l = Fn5333(m, 0, j, k, d)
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
func Fn5341(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8388922, a)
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
	Fn5342(m, 0, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5343(m *base.Module, l0 int32, l1 int32) {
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
	Fn5345(m, e, 0, l1)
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
	d = i + -64
	goto a
c:
	g = 1
	goto d
e:
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l + 16
	m.StepsLeft = a - 1
	Fn4551(m, 0, 8511256, c)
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
func Fn5356(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, c, k, l, n, o, d, p, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		m.StepsLeft = b - 1
		Fn2805(m)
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
	e = i - 8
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
func Fn5358(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn2837(m, f, 8466404, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*uint16)(unsafe.Add(c, uint32(e-40))) = uint16(i)
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn5380(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(b, _consts[19]))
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
	Fn5349(m, l1, l0)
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
	i = aa + -64
	goto p
r:
	G = 1
	goto s
t:
	m.StepsLeft = a - 1
	ac = Fn5350(m, l0, l1)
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
func Fn5382(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, y, q, r, z, A, s, B, j, d, k, C, t, u int32
	var g, l, D, E, v, h, n, F, G, i, w, H, x, f, I, J int32
	var K, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = o + -64
	m.StepsLeft = b - 1
	c = Fn5335(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = o - 44
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto d
	}
	s = r
e:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn5349(m, c, p)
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
func Fn5385(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, c, x, y, z, o, p, A, B, q, C, e, d, i, D int32
	var r, f, j, E, F, g, k, G, H, h, I, s, J, K, t, u int32
	var v, w int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = l + -64
	m.StepsLeft = a - 1
	c = Fn5335(m, n)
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
	o = l - 44
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p == -1 {
		goto f
	}
	q = p
g:
	C = *(*int32)(unsafe.Add(b, _consts[19]))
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
	Fn2805(m)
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
	Fn5349(m, c, n)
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
func Fn5392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, c, g, h, i, j, k, l int32
	d = 1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0-40))))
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
	k = Fn2588(m, l0, l1)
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
	c = Fn5335(m, l0+-64)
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
	h = Fn4449(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0-40))))
	if f&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn2585(m, l0, l1, 2, 0)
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
	Fn5389(m, l0, c)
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
	Fn2568(m, l0, l1, l2)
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
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2585(m, l0, l1, 2, 0)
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
	k = Fn5339(m, l0, c, l2)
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
	n = Fn2585(m, l0, l1, l2, l3)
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
func Fn5399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2585(m, l0, l1, 2, 0)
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
	Fn5345(m, l0, c, l2)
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
	l = Fn2558(m, l0, l1, l2, l3)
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
func Fn5400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2585(m, l0, l1, 2, 0)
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
	k = Fn5390(m, l0, c, l2, l4)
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
	n = Fn2549(m, l0, l1, l2, l3, l4)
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
func Fn5401(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, f, g, i, n, o, p, q, j, e, h, r, d, s, t int32
	var k, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if c != -1 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0-48)))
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
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn2628(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0+-64)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[19]))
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
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	if p-1 == c {
		goto i
	}
j:
	goto f
g:
	m.StepsLeft = b - 1
	Fn4447(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, _consts[20])) = e
	goto j
d:
	goto l
b:
	m.StepsLeft = b
	return
}
func Fn5403(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, c, x, o, p, y, z, q, A, e, d, i, B, r, f int32
	var j, C, D, g, k, E, F, h, G, s, H, I, t, u, v, w int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	n = l + -64
	m.StepsLeft = a - 1
	c = Fn5335(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = l - 44
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p == -1 {
		goto e
	}
	q = p
f:
	A = *(*int32)(unsafe.Add(b, _consts[19]))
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
	Fn5349(m, c, n)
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
func Fn5405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, y, q, r, z, A, s, B, j, d, k, C, t, u int32
	var g, l, D, E, v, h, n, F, G, i, w, H, x, f, I, J int32
	var K, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = o + -64
	m.StepsLeft = b - 1
	c = Fn5335(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = o - 44
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto d
	}
	s = r
e:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn5349(m, c, p)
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
func Fn5412(m *base.Module, l0 int32) {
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
	Fn241(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4337(m, j+k*40+8)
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
	Fn4610(m, d)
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
func Fn5418(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, e, 8507004, e)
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
func Fn5426(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, g, 8462900, c)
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
	Fn2810(m, 1, 8554492, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5430(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn5431(m, c)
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
	Fn2805(m)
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
	Fn4551(m, d, 8507004, d)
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
func Fn5433(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5434(m, d)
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
	Fn2805(m)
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
	Fn4551(m, e, 8507004, e)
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
func Fn5435(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, e, 8507004, e)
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
func Fn5458(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn256(m, j, k, c, 8459877, 11, l1, c, c, c)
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
	Fn2805(m)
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
	Fn4551(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5465(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, e, 8507004, e)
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
func Fn5478(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, d, 8507004, d)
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
func Fn5479(m *base.Module, l0 int32, l1 int32) {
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
	Fn5452(m, e, 1)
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
	o = Fn5446(m, e, 1)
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
	Fn2805(m)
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
	Fn4551(m, d, 8507004, d)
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
func Fn5487(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, e, 8507004, e)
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
func Fn5501(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, d, 8507004, d)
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
func Fn5502(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, d, 8507004, d)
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
func Fn5514(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn5511(m, f)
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
	Fn2805(m)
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
	Fn4551(m, d, 8507004, d)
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
	Fn5512(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5515(m *base.Module, l0 int32, l1 int32) {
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
	Fn5452(m, f, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn5512(m, f)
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
	Fn2805(m)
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
	Fn4551(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5521(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[96]))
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
	n = Fn4465(m, l, c)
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
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4593(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn240(m, c)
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
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8494068, e)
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
	Fn4551(m, f, 8499538, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5540(m *base.Module, l0 int32, l1 int32) {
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
func Fn5547(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn2397(m, e, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5548(m, c-4168)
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
	Fn2805(m)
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
	Fn4551(m, f, 8499515, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5548(m *base.Module, l0 int32) {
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	i = Fn2414(m, f, l0 - -64)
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
func Fn5555(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5543(m, g-4168)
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
	j = *(*int32)(unsafe.Add(b, _consts[26]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn2805(m)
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
func Fn5562(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5563(m, f-4168)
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
	j = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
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
func Fn5568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, D, E, k, F, l, n, o, p, G, q, H, I int32
	var r, h, J, d, e, s, K, i, t, u, L, v, N, w, x, f int32
	var g, y, j, z int32
	var O, P int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (A-int32(uint32(B^-1)>>30)&1)<<4+4216)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(116))
	D = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	E = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	k = c + 4168
	m.StepsLeft = b - 1
	Fn2624(m, k, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == l {
		goto b
	}
	o = c + 4200
	p = n << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[23]))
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
	r = l0 + 28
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
func Fn5593(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, g, 8568861, c)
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
	Fn5567(m, j, d-4168, 0, k, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5598(m *base.Module, l0 int32, l1 int32) {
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
	Fn5548(m, c-4168)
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
	Fn2805(m)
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
	n = Fn2397(m, f, g, g)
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
func Fn5600(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, g, 8466404, c)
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
func Fn5603(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn2805(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
}
func Fn5607(m *base.Module, l0 int32, l1 int32) {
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
	if k != 9205972 {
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
	Fn2805(m)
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
	Fn4551(m, g, 8499564, g)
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
func Fn5612(m *base.Module, l0 int32) {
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
	Fn4610(m, c)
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
	Fn4337(m, l0+56)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = 0
	goto f
}
func Fn5615(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn2387(m, f)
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
	Fn2805(m)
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
func Fn5621(m *base.Module, l0 int32) int32 {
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
func Fn5623(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, k, e, l int32
	_ = j
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c - 4168
	m.StepsLeft = a - 1
	Fn5612(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c-4144))))
	if i&2 != 0 {
		goto d
	}
b:
	e = c - 4088
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = l + 1
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	j = Fn5613(m, l0+16, d, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5626(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, g, 8466404, c)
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
	Fn2810(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5637(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if e == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	Fn4551(m, d, 8499515, d)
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
func Fn5651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5654(m, g-4168)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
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
a:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8494068, e)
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
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5654(m, g-4168)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10398976
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8494068, e)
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
func Fn5658(m *base.Module, l0 int32) {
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
	Fn5548(m, d)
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn5664(m *base.Module, l0 int32) {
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
	Fn5548(m, c)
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
	k = Fn2397(m, f, g, g)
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
	Fn4337(m, l0+72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	goto j
}
func Fn5665(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, f, h, 0, i, g)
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
	r = Fn5666(m, p+j, q, k)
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
	Fn2806(m, d, 2)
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
func Fn5672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, n, e, o, p, q, r, s, f, t int32
	var d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if h&4 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn5668(m, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		d = -1
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	r = Fn4475(m, l0, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
e:
	m.StepsLeft = a - 1
	Fn5670(m, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4475(m, l0, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn4472(m, l0, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto e
}
func Fn5673(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, h, g, 0, j, i)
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
	q = Fn5877(m, p)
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
	Fn2806(m, d, d)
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
func Fn5675(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[219]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn2837(m, g, 8526769, c)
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
	e = -64
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5676(m, d+e, l+e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto c
}
func Fn5676(m *base.Module, l0 int32, l1 int32) {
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
		*(*int32)(unsafe.Add(b, uint32(l0)+44)) = 0
		m.StepsLeft = a
		return
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if i != 0 {
		goto b
	}
c:
	d = d - 1
	c = c + (f<<1&8 ^ 24)
	goto a
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	k = Fn5666(m, l0, j, e+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn5680(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, o, g, h, i, j, p, q, r, s, t int32
	var k int32
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != c {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 8 {
		goto c
	}
	g = 1
	h = 9
	i = f
	j = 18
d:
	m.StepsLeft = a - 1
	Fn2807(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	s = Fn5679(m, q+-64, r)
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
	d = 1
	m.StepsLeft = a - 1
	Fn2806(m, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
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
e:
	k = 3
	goto f
}
func Fn5681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	h = Fn2837(m, g, 8462900, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-40)))
	e = n
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto c
d:
	m.StepsLeft = b - 1
	k = Fn959(m, d+-64)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
	goto e
}
func Fn5685(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, o, d, i, c, j, t, p, e, k, u, v, f, l, w int32
	var x, g, q, h, y, z, A, n, B int32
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
	Fn2805(m)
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
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	n = *(*int32)(unsafe.Add(b, uint32(A)))
	B = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = B + 1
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
	y = *(*int32)(unsafe.Add(b, _consts[220]))
	m.StepsLeft = a - 1
	Fn2776(m, y, 8437388, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	m.StepsLeft = a
	return
}
func Fn5686(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
func Fn5699(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, i, o, p, q, r, d, s, t, u, v, l, e, w, j int32
	var f, x, y, k, g, z, A, h int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(b, _consts[221]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	q = Fn2837(m, o, 8526769, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != -1 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	d = i + -64
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	u = Fn5672(m, d, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	l = 0
	e = *(*int32)(unsafe.Add(b, uint32(d)+20))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if w&4 != 0 {
		goto f
	}
	k = 8
	g = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == e {
		h = e
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z+k))))
	if A != 0 {
		goto c
	}
	k = k + 24
	g = g + 1
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(i-20))) = 0
	goto e
a:
	*(*int32)(unsafe.Add(b, uint32(i-16))) = h
	goto h
f:
	j = 8
	f = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == e {
		h = e
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+16))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x+j))))
	if y == 0 {
		j = j + 16
		f = f + 1
		goto i
	}
	h = f
	goto a
c:
	h = g
	goto a
	goto c
}
func Fn5700(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn2837(m, g, 8526769, c)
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
	n = Fn5679(m, f+-64, l)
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
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0-12))))
	if f&2 == 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn2565(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = *(*int32)(unsafe.Add(b, uint32(h)+240))
	if d != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn4553(m, 8495551, 0)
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
f:
	m.StepsLeft = a - 1
	k = Fn5667(m, l0+-64, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn5720(m *base.Module, l0 int32) {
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
	Fn4321(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4337(m, d+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn2636(m, c)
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
func Fn5735(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn2837(m, h, 8466404, c)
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
			l = *(*int32)(unsafe.Add(a, uint32(k-40)))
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
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4610(m, i)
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
func Fn5767(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn2837(m, g, 8462900, c)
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
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e-12)))
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5768(m, e-16, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5779(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn2837(m, f, 8389030, c)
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
	k = Fn5780(m, i-16, j, 0)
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
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn5781(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[96]))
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
	l = Fn4375(m, d)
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
func Fn5783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, c, l, n, o, p, e int32
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if g == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn5781(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[96]))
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
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = p + c<<4
d:
	m.StepsLeft = a
	return e
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4551(m, d, 8394234, d)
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
	n = *(*int32)(unsafe.Add(b, _consts[222]))
	m.StepsLeft = a - 1
	Fn2776(m, n, 8490948, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5784(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8388922, a)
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
	Fn5785(m, h-16, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5791(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[223]))
	if d == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+244))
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
	Fn4112(m, f, l0, g, l2)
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
	Fn5785(m, l0-16, l1, l2)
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
func Fn5796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, k, l, n, o, p, q, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[223]))
	if d == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+244))
	f = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if e == j {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4111(m, f, l0, d, c, 1, l1, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn4375(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = l
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	p = Fn5780(m, l0-16, l1, base.B2i32(l2 != 0))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = p
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5807(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn5808(m, e, 1)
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
	Fn2806(m, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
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
	Fn5809(m, q, f, l0+16)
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
func Fn5810(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, e, i, j, k, l, n, o, p int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	c = 16
	d = l0 + c
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - c
	m.StepsLeft = a - 1
	i = Fn5808(m, e, 1)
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
	l = Fn5811(m, k, l1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[220]))
	m.StepsLeft = a - 1
	Fn2776(m, o, 8447770, 0)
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
	m.StepsLeft = a - 1
	Fn2805(m)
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
func Fn5816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn256(m, g, h, l1+8, 8482896, 7, c, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[96]))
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
	o = Fn4350(m, c, 0)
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
	Fn4337(m, c)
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
func Fn5817(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, f, g, k, l, n, o, p, q, r, s int32
	var t, u int32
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
	k = Fn5808(m, g, 1)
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
	o = Fn5811(m, n, c, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(f-12)))
	m.StepsLeft = a - 1
	Fn5818(m, l1, c, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5819(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[220]))
	m.StepsLeft = a - 1
	Fn2776(m, q, 8447770, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5820(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, j, e, k, f, l, n, o, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c - 16
	m.StepsLeft = a - 1
	i = Fn5808(m, d, 0)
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
	Fn2805(m)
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
	l = *(*int32)(unsafe.Add(b, _consts[220]))
	m.StepsLeft = a - 1
	Fn2776(m, l, 8447742, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	o = *(*int32)(unsafe.Add(b, uint32(c-12)))
	m.StepsLeft = a - 1
	Fn5818(m, l1, f, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
func Fn5824(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8388922, a)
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
	j = Fn5825(m, h, i, 0)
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
func Fn5827(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn2837(m, e, 8388922, a)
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
	j = Fn5828(m, h, i, 0)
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
func Fn5847(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	Fn2628(m, l0)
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
	Fn4610(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, e, l, f int32
	m.StepsLeft = b - 1
	c = Fn4586(m)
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
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	} else {
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if k == 8 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		f = e
	} else {
		f = 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	m.StepsLeft = b
	return c
}
func Fn5876(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, h, j, 0, g, i)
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
	q = Fn5877(m, p)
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
	Fn2806(m, d, d)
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
func Fn5878(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, h, j, 0, g, i)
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
	Fn2806(m, d, d)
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
func Fn5880(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4526(m, c+12, 8435115, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn4610(m, j)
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
func Fn5883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j, k int32
	c = *(*int32)(unsafe.Add(b, _consts[224]))
	if c != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, _consts[225]))
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return 0
c:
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
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, _consts[224])) = 0
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn4476(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[225]))
	m.StepsLeft = a - 1
	Fn4606(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[225])) = 0
	goto f
}
func Fn5908(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	m.StepsLeft = a - 1
	h = Fn4526(m, b+12, 8427446, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d != 0 {
		goto c
	}
	e = 8558065
d:
	m.StepsLeft = a - 1
	Fn5904(m, 0, e, 2, 8435481, l2)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if f != 0 {
		goto e
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = d
	goto d
e:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aa = Fn6139(m, f, 8581307)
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
	S = *(*int32)(unsafe.Add(b, _consts[226]))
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
func Fn5940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = Fn4622(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[227])) = d
	*(*int32)(unsafe.Add(b, _consts[228])) = d
	e = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn134(m, l1, g)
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
	l = *(*int32)(unsafe.Add(b, _consts[195]))
	n = *(*int32)(unsafe.Add(b, uint32(l+140)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4545(m, 1, 8559438, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = -1
	goto e
}
func Fn5948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, c, b, f, g, d, i, j int32
	h = *(*int32)(unsafe.Add(e, _consts[229]))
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
	d = Fn6110(m, c, 1, g, h)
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
	Fn5927(m)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5952(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[230]))
	D = *(*int32)(unsafe.Add(a, _consts[231]))
	if uint32(8388608-(l+D)) <= uint32(e) {
		goto g
	}
	if e != 0 {
		goto h
	}
i:
	x = e + l
	F = 10
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[232]))) = uint8(F)
	*(*int32)(unsafe.Add(a, _consts[230])) = x + 1
	m.StepsLeft = b
	return
c:
	e = 0
	goto f
g:
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[233])) = uint8(E)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, l+19646080, l0, e)
	goto i
}
func Fn5953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[231]))
	d = *(*int32)(unsafe.Add(b, _consts[230]))
	if uint32(l1) <= uint32(8388608-(c+d)) {
		if l1 != 0 {
			base.MemoryCopy(m, c+11257464, l0, l1)
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[231])) = l1 + c
		m.StepsLeft = a
		return l1
	}
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[233])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4536(m)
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
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5959(m)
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
	f = Fn5966(m, e+8)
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
func Fn5974(m *base.Module, l0 int32) int32 {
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
		h = Fn5983(m, 0, 1000, b+8)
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
func Fn5975(m *base.Module, l0 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[234]))
	m.StepsLeft = b - 1
	d = Fn5983(m, k, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[18])) = d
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
func Fn5979(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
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
		*(*int32)(unsafe.Add(d, _consts[18])) = e
		f = -1
	} else {
		i = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = i
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn5985(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[18])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn5981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn5987(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[18])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn5998(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(b, _consts[235]))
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
	ak = Fn6144(m, c)
	b = m.M
	a = m.StepsLeft
	r = ak + 1
	m.StepsLeft = a - 1
	h = Fn6155(m, r)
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
	*(*int32)(unsafe.Add(b, _consts[18])) = 48
	m.StepsLeft = a
	return 0
s:
	base.MemoryCopy(m, h, c, r)
	goto t
g:
	O = 0
	goto j
k:
	*(*int32)(unsafe.Add(b, _consts[18])) = 68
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
func Fn5999(m *base.Module, l0 int32) int32 {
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
	e = Fn5984(m, l0, b+8)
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
	*(*int32)(unsafe.Add(c, _consts[18])) = d
	g = 0
	goto b
}
func Fn6000(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn5994(m, l0, c+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[18])) = 44
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[114]))
		m.StepsLeft = a - 1
		i = Fn5990(m, d, h, l1)
		b = m.M
		a = m.StepsLeft
		f = i
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[18])) = 58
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
			*(*int32)(unsafe.Add(c, _consts[18])) = e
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
func Fn6013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[18])) = 58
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
			*(*int32)(unsafe.Add(c, _consts[18])) = e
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
func Fn6029(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[18])) = 61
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 10415750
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
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[236]))))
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
func Fn6079(m *base.Module, l0 int64) int32 {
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
func Fn6090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		*(*int32)(unsafe.Add(c, _consts[18])) = 28
		d = e
	} else {
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
		m.StepsLeft = a - 1
		f = Fn5987(m, l0, l1, l2, b+12)
		c = m.M
		a = m.StepsLeft
		if f != 0 {
			*(*int32)(unsafe.Add(c, _consts[18])) = f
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
func Fn6095(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, d, k, l int32
	m.StepsLeft = a - 1
	e = Fn6096(m, l0)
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
	k = *(*int32)(unsafe.Add(b, _consts[237]))
	if l0 == k {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn6156(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6156(m, l0)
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
	*(*int32)(unsafe.Add(b, _consts[237])) = c
	goto i
}
func Fn6100(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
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
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	d = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = 58
	d = -1
	goto a
d:
	m.StepsLeft = b
	return 0
e:
	d = base.I64_extend_i32_s(g)
	goto a
}
func Fn6112(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3809
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	m.StepsLeft = c - 1
	g = Fn5962(m, a, l2, l3)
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
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6133(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6137(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, E, F, c, G, f, H, g, I, s, h, J, i int32
	var d, t, u, v, w, j, x, y, z, k, A, B, K, e, l, n int32
	var L, C, D int32
	o = *(*int32)(unsafe.Add(b, _consts[238]))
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
	E = int32(*(*uint16)(unsafe.Add(b, uint32(r<<1)+uint32(_consts[239]))))
	F = *(*int32)(unsafe.Add(b, uint32(q)+20))
	m.StepsLeft = a - 1
	c = Fn6051(m, E+10414028, F)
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
	p = 28034768
	*(*int32)(unsafe.Add(b, _consts[238])) = p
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
func Fn6146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn6136(m, c, base.I32_extend8_s(t))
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
func Fn6157(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn6155(m, b)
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
func Fn6163(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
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
func Fn6167(m *base.Module, l0 int32, l1 int32) {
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
func Fn6171(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn6172(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn6173(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0&-9 - 1 {
	case 0:
		if l1 != 0 {
			a = l15
		} else {
			a = l14
		}
		return a
	case 1:
		if l0&8 != 0 {
			if l1 != 0 {
				b = l13
			} else {
				b = l12
			}
			return b
		}
		if l1 != 0 {
			c = l11
		} else {
			c = l10
		}
		return c
	default:
		if l1 != 0 {
			g = l3
		} else {
			g = l2
		}
		return g
	case 4:
		if l1 != 0 {
			f = l5
		} else {
			f = l4
		}
		return f
	case 5:
		if l0&8 != 0 {
			if l1 != 0 {
				d = l9
			} else {
				d = l8
			}
			return d
		}
		if l1 != 0 {
			e = l7
		} else {
			e = l6
		}
		return e
	}
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, i, c, d, j, s, t, l, n, o, e, f, u, v, w int32
	var x, p, q, y, z, A, g, B, C, r int32
	h = 0
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if k == h {
		e = l4
		f = h
		goto a
	}
	i = l0 + 1
	c = l4
	d = k
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if j == 0 {
		goto e
	}
	if d == j {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6049(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn6049(m, j)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto b
	}
	e = c
	f = d
a:
	m.StepsLeft = a - 1
	u = Fn6049(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn6049(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	z = Fn4618(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = z
h:
	*(*int64)(unsafe.Add(b, uint32(g))) = l3
	*(*uint8)(unsafe.Add(b, uint32(g)+8)) = uint8(base.B2i32(l1 != 0))
	m.StepsLeft = a - 1
	B = Fn538(m, l2, g, l1)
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
	e = n
	f = h
	goto a
e:
	e = c
	f = d
	goto a
b:
	l = 1
	n = c + l
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if o != 0 {
		i = i + l
		c = n
		d = o
		goto d
	}
	goto j
f:
	r = 0
	goto i
g:
	x = m.G0
	p = x - 16
	m.G0 = p
	m.StepsLeft = a - 1
	q = Fn4614(m, 12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		base.MemoryFill(m, q, int32(0), int32(12))
		m.G0 = p + 16
		g = q
		goto h
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn6192(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	Fn1939(m, e)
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
func Fn6205(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4588(m)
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
	n = *(*int64)(unsafe.Add(a, _consts[240]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[241]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = o
	m.StepsLeft = b - 1
	Fn123(m, c, l1)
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
	Fn4610(m, c)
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
	Fn2805(m)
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
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		m.StepsLeft = b - 1
		Fn2805(m)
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
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = l2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[5]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+120))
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
func Fn6235(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = l5
	goto d
}
func Fn6238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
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
	l = *(*int32)(unsafe.Add(a, _consts[210]))
	if k == l {
		goto e
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p-5))))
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
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[96]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[210]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn6244(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, g, 8466404, c)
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
	Fn4551(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6245(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn5564(m, e-4168)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[220]))
	c = d + 8
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[242])) = k
	*(*int32)(unsafe.Add(a, _consts[243])) = 1
	o = *(*int32)(unsafe.Add(a, uint32(e-4152)))
	m.StepsLeft = b - 1
	Fn1993(m, o, l2, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[243])) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[242])) = r
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, _consts[242]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	goto e
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn2837(m, g, 8533499, b)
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
func Fn6250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn4594(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn240(m, c)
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
	Fn4551(m, e, 8494068, e)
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
func Fn6251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn5994(m, l0, g+12, 28034728, 28034732, 1)
	a = m.M
	d = m.StepsLeft
	j = -1
	if i == j {
		*(*int32)(unsafe.Add(a, _consts[18])) = 44
		o = j
	} else {
		w = *(*int32)(unsafe.Add(a, _consts[114]))
		x = m.G0
		b = x + -64
		m.G0 = b
		k = -1
		m.StepsLeft = d - 1
		l = Fn5988(m, i, (l2^k)&1, w, b)
		a = m.M
		d = m.StepsLeft
		if l != 0 {
			*(*int32)(unsafe.Add(a, _consts[18])) = l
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
				z = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[244])))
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
func Fn6252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	l = Fn6119(m, a, l2, 1, l3)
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
