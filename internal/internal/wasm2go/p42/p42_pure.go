package p42

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p41"
	"math"
	"unsafe"
)

func Fn35(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7004(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn37(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7236(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn38(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn47(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
	} else {
		m.StepsLeft = a - 1
		Fn7239(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	}
	m.StepsLeft = a
	return l0
}
func Fn50(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	v = l1 - l1
d:
	m.StepsLeft = a - 1
	Fn6906(m, l0, l1, v)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.StepsLeft = a
	return l0
b:
	v = d - l1
	goto d
a:
	l = c + -5
	n = c + -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto f
	}
	s = p
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto g
	}
	d = u
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d, e, g, h, f, i int32
	m.StepsLeft = a - 1
	Fn60(m, l0, 10)
	b = m.M
	a = m.StepsLeft
	c = base.I64_extend_i32_u(l1)<<3 | base.I64_extend_i32_u(l2)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = base.I32_wrap_i64(c)
		if uint64(c) < 128 {
			break
		}
		e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e + 1
		g = *(*int32)(unsafe.Add(b, uint32(l0)))
		h = d | 128
		*(*uint8)(unsafe.Add(b, uint32(e+g))) = uint8(h)
		c = int64(uint64(c) >> 7)
		continue
		break
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f + 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*uint8)(unsafe.Add(b, uint32(f+i))) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn53(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, j, f, g, h, i, c, k, l, n, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		i = 128
		if i < l2 {
			c = l2
		} else {
			c = i
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		m.StepsLeft = b - 1
		k = Fn7235(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
	} else {
		e = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if j+l2 <= f {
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
	if l2 == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		base.MemoryCopy(m, l+n, l1, l2)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + l2
	m.StepsLeft = b
	return
}
func Fn55(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, l, g, z, i, c, n, o, p, q, j, r int32
	var s, t, k, u, v, A, d, h int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	h = l1 - l1
d:
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn51(m, l0, 15, 2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn52(m, l0, base.I64_extend_i32_u(h))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn53(m, l0, l1, h)
	b = m.M
	a = m.StepsLeft
e:
	m.StepsLeft = a
	return
b:
	h = d - l1
	goto d
a:
	n = c + -5
	o = c + -4
f:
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
		goto f
	}
	t = q
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if A != 0 {
		t = v
		k = k + u
		goto g
	}
	d = v
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	l = 3
	g = l1 + l
	if g&l == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
	goto a
}
func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var d, e, g, h, f, i, j, k, l int32
	if l3 == 0 {
	} else {
		m.StepsLeft = b - 1
		Fn52(m, l0, base.I64_extend_i32_u(l1)<<3|base.I64_extend_i32_u(int32(2)))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn60(m, l0, 10)
		a = m.M
		b = m.StepsLeft
		c = base.I64_extend_i32_u(l3)
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = base.I32_wrap_i64(c)
			if uint64(c) < 128 {
				break
			}
			e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 1
			g = *(*int32)(unsafe.Add(a, uint32(l0)))
			h = d | 128
			*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(h)
			c = int64(uint64(c) >> 7)
			continue
			break
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(f+i))) = uint8(d)
		m.StepsLeft = b - 1
		Fn60(m, l0, l3)
		a = m.M
		b = m.StepsLeft
		if l3 == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)))
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			base.MemoryCopy(m, j+k, l2, l3)
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + l3
	}
	m.StepsLeft = b
	return
}
func Fn57(m *base.Module) int32 {
	return 0
}
func Fn58(m *base.Module) {
	return
}
func Fn62(m *base.Module) int32 {
	return 1
}
func Fn63(m *base.Module) int32 {
	return 0
}
func Fn65(m *base.Module) int32 {
	return 65534
}
func Fn66(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn67(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	return 44
}
func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	return 44
}
func Fn69(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[0])) = 52
	return a
}
func Fn70(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn71(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn72(m *base.Module) int32 {
	return 3
}
func Fn73(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[0])) = 52
	return a
}
func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	return -4
}
func Fn75(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn76(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn77(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn78(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn79(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn81(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn85(m *base.Module, l0 int32) int32 {
	return 63
}
func Fn86(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn87(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn88(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn89(m *base.Module, l0 int32) int32 {
	return -1
}
func Fn90(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[0])) = 52
	return a
}
func Fn91(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn94(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
	return
}
func Fn95(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 <= c {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = d + e*(c+-1)
	} else {
		b = 0
	}
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		return f
	}
	return -1
}
func Fn96(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return base.B2i32(a == 0)
}
func Fn97(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn98(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return a
}
func Fn99(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a
}
func Fn102(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	return
}
func Fn103(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	return
}
func Fn104(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5199(m, l0, 8, 1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn106(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn107(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn5264(m, 11253036, e)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		d = f
	} else {
		d = 0
	}
	m.StepsLeft = a
	return d + 24
}
func Fn108(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, l, n, f, o, g, p, h, i, d, q, r, e, s int32
	_ = j
	j = 11253036
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if k&4 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(l) <= uint32(c) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	f = n + c<<4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 0 {
		e = f
		goto b
	}
a:
	e = 0
b:
	if e == 0 {
		m.StepsLeft = b
		return 0
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b
	return s
c:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	h = g + (p|c)<<2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == -1 {
		goto a
	}
	d = g + i
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != c {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		e = d
		goto b
	}
e:
	h = d + 12
	goto d
}
func Fn109(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+15)))
	if f&64 == 0 {
		e = l0
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		m.StepsLeft = a - 1
		c = Fn5264(m, 11253036, g)
		b = m.M
		a = m.StepsLeft
		if c != 0 {
			h = *(*int32)(unsafe.Add(b, uint32(c)))
			d = h
		} else {
			d = 0
		}
		i = *(*int32)(unsafe.Add(b, uint32(d)))
		e = i
	}
	m.StepsLeft = a
	return e
}
func Fn110(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn5264(m, 11253036, e)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		d = f
	} else {
		d = 0
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+40)))
	m.StepsLeft = a
	return g
}
func Fn111(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	d = Fn5250(m, 11253036, c)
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
func Fn112(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, c, h, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	d = Fn5264(m, 11253036, f)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		c = g
	} else {
		c = 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+44))
	e = h + -1
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = e
	m.StepsLeft = a
	return base.B2i32(e == 0)
}
func Fn115(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+8)))
	if b == 12 {
		a = 2
	} else {
		a = 1
	}
	return a
}
func Fn120(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	Fn111(m, l0)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = d & 1073741823
	m.StepsLeft = a
	return
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b int32
	b = l3
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn135(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn134(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn137(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, b, e int32
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(d, uint32(c)))
	if b == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, b+8)
	d = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	c = b
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, b, e int32
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(d, uint32(c)))
	if b == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, b+8, l2)
	d = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	c = b
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn139(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	return a
}
func Fn140(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, c int32
	if l1 != 0 {
		b = l1
	} else {
		b = l0 + 24
	}
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	*(*int32)(unsafe.Add(d, uint32(b))) = a
	if a != 0 {
		c = a + 8
	} else {
		c = 0
	}
	return c
}
func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, b, e int32
	if l1 != 0 {
		a = l1
	} else {
		a = l0 + 24
	}
	d = *(*int32)(unsafe.Add(c, uint32(a)))
	if d != 0 {
		b = *(*int32)(unsafe.Add(c, uint32(d)))
		*(*int32)(unsafe.Add(c, uint32(a))) = b
		if b != 0 {
			e = b + 8
		} else {
			e = 0
		}
		return e
	}
	return 0
}
func Fn147(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn144(m, 1)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l0
	m.StepsLeft = a
	return b
}
func Fn156(m *base.Module, l0 int32, l1 int32) int32 {
	p := m.M
	var j, q, d, r, e, a, s, f, b, t, g, c, u, h, i, k int32
	var l, n, o int32
	_, _, _, _ = r, s, t, u
	j = 16
	q = *(*int32)(unsafe.Add(p, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(p, uint32(l0+j+q<<2)))
	r = base.B2i32(uint32(d) < 65536)
	if uint32(d) < 65536 {
		e = j
	} else {
		e = 0
	}
	if uint32(d) < 65536 {
		a = d << 16
	} else {
		a = d
	}
	s = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		f = e | 8
	} else {
		f = e
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	t = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		g = f | 4
	} else {
		g = f
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	u = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		h = g | 2
	} else {
		h = g
	}
	if uint32(c) < 1073741824 {
		i = c << 2
	} else {
		i = c
	}
	if uint32(i) < 1073741824 {
		k = 32
	} else {
		k = h + 1
	}
	if i < 0 {
		l = h
	} else {
		l = k
	}
	n = 0
	if n < l1 {
		o = l1
	} else {
		o = n
	}
	return (l - o + 28) & 31
}
func Fn170(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	Fn171(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn171(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn174(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	Fn5277(m, c, 5, 6, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(c == d)
}
func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, f, d, i, j, k, l, n, c, g int32
	e = 0
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	f = Fn5196(m, h, l0, l1)
	a = m.M
	b = m.StepsLeft
	if f == e {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if l3 == 0 {
		goto d
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(i)
d:
	if base.B2i32(l2 != e) == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = k
b:
	if c != 0 {
		goto e
	}
	g = 0
f:
	m.StepsLeft = b
	return g
c:
	if l3 == 0 {
		goto g
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(n)
g:
	c = 0
	goto b
a:
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = l
	goto b
e:
	g = c + 16
	goto f
}
func Fn186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, j, e, b, k, f, l, n, g, d, h int32
	i = 0
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = 1
	*(*uint8)(unsafe.Add(c, uint32(b)+15)) = uint8(k)
	m.StepsLeft = a - 1
	f = Fn185(m, l0, l1, base.B2i32(l2 != i), b+15)
	c = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(c, _consts[7]))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
	m.G0 = b + e
	if f != 0 {
		g = f
	} else {
		g = l
	}
	if n != 0 {
		d = g
	} else {
		d = 0
	}
	if d != 0 {
		h = d + 16
	} else {
		h = 0
	}
	m.StepsLeft = a
	return h
}
func Fn188(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, v, e, f, w, n, g, o, c, d, x, p, y, z int32
	var q, h, r, i, j, A, s, B, t int32
	_ = u
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		e = l
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = v
d:
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f+(w|e)<<2)))
	if n == -1 {
		goto b
	}
	g = f + n
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o == l0 {
		i = g
		goto c
	}
	c = g
	d = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != e {
		goto a
	}
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != y {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn7207(m, d+16, l0+16, p)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		i = c
		goto c
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == -1 {
		goto b
	}
	h = f + q
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != l0 {
		c = h
		d = r
		goto e
	}
	i = h
c:
	j = i
f:
	if j == 0 {
		m.StepsLeft = b
		return 0
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(A)+20))
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if s != 0 {
		goto g
	}
	t = B
h:
	m.StepsLeft = b
	return t
b:
	j = 0
	goto f
g:
	t = s
	goto h
}
func Fn190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn191(m, l0, 0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn191(m, l0, 1, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, k, c, f, l, n, g, h, o, p, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 4 {
		c = d
		goto b
	}
	e = 4
	m.StepsLeft = a - 1
	j = Fn5150(m, l1+16, e, 8477836, e)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = k
b:
	if c != 3 {
		g = c
		goto c
	}
	f = 3
	m.StepsLeft = a - 1
	l = Fn5150(m, l1+16, f, 8421599, f)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	g = n
c:
	if g != 2 {
		goto d
	}
	h = 2
	m.StepsLeft = a - 1
	o = Fn5150(m, l1+16, h, 8456007, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	p = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	i = base.B2i32(p != 0)
e:
	*(*uint8)(unsafe.Add(b, uint32(l3+l2))) = uint8(i)
	m.StepsLeft = a
	return 0
a:
	i = 1
	goto e
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn193(m, l1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = d
	m.StepsLeft = a
	return 0
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn193(m, l1, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if 0 <= c {
		*(*int32)(unsafe.Add(b, uint32(l3+l2))) = c
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return -1
}
func Fn200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var a int32
	if l1 != 0 {
		a = l1 + 16
	} else {
		a = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = a
	return 0
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, a int32
	if l1 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if c == 0 {
		return -1
	}
a:
	if l1 != 0 {
		goto b
	}
	a = 0
c:
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = a
	return 0
b:
	a = l1 + 16
	goto c
}
func Fn202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l3+l2))) = l1
	return 0
}
func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b int32
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		return -1
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3+l2))) = l1
	return 0
}
func Fn207(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn208(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn209(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn212(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
		*(*int32)(unsafe.Add(b, uint32(l1))) = 10170688
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn213(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, j, c, d, k, e, l, g, n, o, h int32
	f = 0
	if l0 == f {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = j
	d = i << 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if k == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if l != f {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	n = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if n != l2 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn7207(m, g+16, l1, l2)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		h = e
		goto c
	}
a:
	c = c + 16
	d = d + -16
	goto d
e:
	m.StepsLeft = a
	return h
c:
	goto e
b:
	h = 0
	goto c
}
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, j, e, k, f, l, n, g int32
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = i
	d = h << 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if j == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if k != l3+1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	l = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if l != l2 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn7207(m, f+16, l1, l2)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		g = e
		goto c
	}
a:
	c = c + 16
	d = d + -16
	goto d
e:
	m.StepsLeft = a
	return g
c:
	goto e
b:
	g = 0
	goto c
}
func Fn225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, k, s, t, e, f, u, l, g, n, c, d, v, o, w, x int32
	var p, h, q, i, j, y int32
	_, _ = r, s
	r = 11159452
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		e = k
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = t
d:
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(f+(u|e)<<2)))
	if l == -1 {
		goto b
	}
	g = f + l
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n == l0 {
		i = g
		goto c
	}
	c = g
	d = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != e {
		goto a
	}
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != w {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn7207(m, d+16, l0+16, o)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		i = c
		goto c
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == -1 {
		goto b
	}
	h = f + p
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q != l0 {
		c = h
		d = q
		goto e
	}
	i = h
c:
	j = i
f:
	if j == 0 {
		m.StepsLeft = b
		return 0
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b
	return y
b:
	j = 0
	goto f
}
func Fn227(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn230(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn233(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11159452)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(int32(uint32(c)>>8) == d)
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B, C int32
	if l2&3 == 0 {
		c = l2
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if w != 0 {
		goto c
	}
	v = l2 - l2
d:
	m.StepsLeft = a - 1
	B = Fn245(m, l0, l1, l2, v, l3, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = a
	return B
b:
	v = d - l2
	goto d
a:
	l = c + -5
	n = c + -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto f
	}
	s = p
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto g
	}
	d = u
	goto b
c:
	e = l2 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l2 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l2 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l2 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn250(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn249(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn256(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 1024 {
			break
		}
		e = c << 2
		f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[10])))
		d = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(d)+12))
			m.StepsLeft = a - 1
			Fn7238(m, d)
			b = m.M
			a = m.StepsLeft
			d = g
			continue
			break
		}
		*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[10]))) = 0
		c = c + 1
		continue
		break
	}
	*(*int32)(unsafe.Add(b, _consts[11])) = 0
	h = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	Fn7239(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn259(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = 0
	c = *(*int32)(unsafe.Add(b, _consts[13]))
	if c == d {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, _consts[13])) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn260(m *base.Module) {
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
		if c == 1024 {
			break
		}
		e = c << 2
		f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[10])))
		d = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(d)+12))
			m.StepsLeft = a - 1
			Fn7238(m, d)
			b = m.M
			a = m.StepsLeft
			d = g
			continue
			break
		}
		*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[10]))) = 0
		c = c + 1
		continue
		break
	}
	*(*int32)(unsafe.Add(b, _consts[11])) = 0
	m.StepsLeft = a
	return
}
func Fn264(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[11]))
	return a
}
func Fn265(m *base.Module) int32 {
	return 1024
}
func Fn266(m *base.Module) int32 {
	return 11159660
}
func Fn271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d, e int32
	c = m.G0
	b = c - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn272(m, l0, l1, b+15)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn280(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	return int32(uint32(b)>>6)*9 + b&15 + (int32(uint32(a)>>6)*9+a&15)<<4
}
func Fn281(m *base.Module, l0 int32) int32 {
	return int32(uint32(l0)>>6)*9 + l0&15
}
func Fn282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, l, n, o, p, q, r, i, j, k, s int32
	c = l0
	d = l1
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
	l = 32
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(l)
	i = c
	j = g
b:
	k = 1
	c = i + k
	d = j
	e = e + k
	goto c
f:
	m.StepsLeft = a
	return e
d:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(s)
	goto f
e:
	if uint32(g) < 2 {
		goto a
	}
	if h != 37 {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	o = Fn7085(m, n)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	q = Fn7085(m, p)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		m.StepsLeft = a - 1
		r = Fn280(m, c+1)
		b = m.M
		a = m.StepsLeft
		*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(r)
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
func Fn288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, l, n, o, p, q, i, j, k, r int32
	c = l0
	d = l1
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
	l = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	n = Fn7085(m, l)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	p = Fn7085(m, o)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn280(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(q)
	i = c + 2
	j = d + -3
d:
	k = 1
	c = i + k
	d = j
	e = e + k
	goto b
e:
	m.StepsLeft = a
	return e
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(r)
	goto e
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(g)
	i = c
	j = h
	goto d
}
func Fn291(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	v = l1 - l1
d:
	m.StepsLeft = a - 1
	Fn293(m, l0, l1, v, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	v = d - l1
	goto d
a:
	l = c + -5
	n = c + -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto f
	}
	s = p
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto g
	}
	d = u
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	if l4 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	}
	return 1
}
func Fn301(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	base.MemoryFill(m, int32(11257232), b, int32(96))
	m.StepsLeft = a - 1
	Fn300(m, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4910(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn312(m *base.Module, l0 int32) {
	a := m.M
	var c int32
	var b int64
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn313(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if d != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	base.MemoryFill(m, l0, int32(0), int32(40))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b&64 != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn322(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[15]))
	if l0 == c {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn7156(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn7172(m, l1, 1, l2, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn329(m *base.Module) {
	a := m.M
	var c, b int32
	_ = c
	c = 11252112
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[17])) = 39
	*(*int32)(unsafe.Add(a, _consts[18])) = 40
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	*(*int64)(unsafe.Add(a, _consts[20])) = 0
	return
}
func Fn330(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn134(m, 11252112)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn332(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3215(m, l0, 11163756)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn333(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = d + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3232(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn334(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	d = *(*int32)(unsafe.Add(c, uint32(a)+20))
	if d == 8582548 {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn335(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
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
func Fn336(m *base.Module, l0 int32) {
	return
}
func Fn338(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(f) < 1073741824 {
		d = l0
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn118(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 10170688
a:
	e = 0
	m.StepsLeft = a - 1
	h = Fn339(m, d, e, e, 1)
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
func Fn342(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int32
	m.StepsLeft = a - 1
	Fn343(m, l0)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+136)))
	if e != 0 {
		b = 0
	} else {
		b = -1
	}
	m.StepsLeft = a
	return b
}
func Fn344(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn343(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l0 + 128
}
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, c, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+240))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn4818(m, f, d, g, l2, c, c, c)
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
func Fn351(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+80)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn355(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, d, i, c, j int32
	m.StepsLeft = a - 1
	Fn351(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(b, uint32(f)+240))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn4818(m, h, d, i, c, c, c, c)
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
func Fn356(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, d, i, c, j int32
	m.StepsLeft = a - 1
	Fn351(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(b, uint32(f)+240))
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn4818(m, h, d, i, c, c, c, c)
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
func Fn362(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d int32
	m.StepsLeft = a - 1
	b = Fn5394(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3215(m, b, l0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		d = 0
		*(*uint8)(unsafe.Add(c, uint32(b)+52)) = uint8(d)
		*(*int32)(unsafe.Add(c, uint32(b)+48)) = d
		m.StepsLeft = a
		return b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn363(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8437916, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn365(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, e int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	f = *(*int32)(unsafe.Add(c, uint32(d)+48))
	if f != 0 {
		e = d
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8499413, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = b
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn377(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn333(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
}
func Fn379(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn351(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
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
func Fn382(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	return
}
func Fn385(m *base.Module, l0 int32) int32 {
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
func Fn386(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn387(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn388(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if d&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn387(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn389(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j int32
	m.StepsLeft = a - 1
	Fn390(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g == 1 {
		d = l0 + 28
	} else {
		d = c + 56
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = 4
	i = *(*int32)(unsafe.Add(b, uint32(c)+44))
	j = *(*int32)(unsafe.Add(b, uint32(l0+h<<(uint(e)%32)+i<<(uint(e)%32)+32)))
	*(*int32)(unsafe.Add(b, _consts[21])) = j
	m.StepsLeft = a
	return
}
func Fn407(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn409(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn408(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn409(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn414(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = e
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if c != 11 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	e = Fn4814(m, l0, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn418(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	c = Fn417(m, 12)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 3
	e = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	m.StepsLeft = a
	return c
}
func Fn425(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	c = Fn417(m, 12)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 66
	e = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	m.StepsLeft = a
	return c
}
func Fn430(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = l0
	m.StepsLeft = a - 1
	c = Fn417(m, 8)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(f)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(d)
	g = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	m.StepsLeft = a
	return c
}
func Fn436(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g int32
	e = l0
	m.StepsLeft = a - 1
	c = Fn417(m, 28)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	d = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(b, _consts[22]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	m.StepsLeft = a
	return c
}
func Fn443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	m.StepsLeft = a - 1
	e = Fn4834(m, c, int32(uint32(d)>>2)|512, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn444(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, o, g, d, h, p, u, q, i, r, j, e, k, s, v int32
	var t, f, l, w, x int32
	_ = x
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch c + -64 {
	case 0, 1:
		f = 24
		goto a
	case 2:
		goto b
	default:
	}
	if c != 3 {
		goto c
	}
b:
	f = 12
a:
	m.StepsLeft = a - 1
	l = Fn5415(m, f+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn446(m, l0, l+8)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(l))) = 115964116993
	m.StepsLeft = a
	return l
c:
	if c&128 == 0 {
		goto e
	}
	n = 12
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = o
	d = o<<2 + n
	h = l0 + n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	if p == 0 {
		q = d
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn445(m, p)
	b = m.M
	a = m.StepsLeft
	q = u + d
g:
	g = g + -1
	d = q
	h = h + 4
	goto f
e:
	i = 8
	r = int32(uint32(c) >> (uint(i) % 32))
	j = r
	e = r<<2 + i
	k = l0 + i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		f = e
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	if s == 0 {
		t = e
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn445(m, s)
	b = m.M
	a = m.StepsLeft
	t = v + e
i:
	j = j + -1
	e = t
	k = k + 4
	goto h
d:
	m.StepsLeft = a
	return 0
}
func Fn448(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn447(m, l0+8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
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
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn461(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn474(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	f := m.M
	var b, c, d, e int32
	b = l0
	c = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
		*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(d)
		e = 1
		if d != 0 {
			b = b + e
			c = c + e
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn481(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[23]))
	d = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	e = Fn520(m, l0, l1, l2, l3, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[24]))
	d = *(*int32)(unsafe.Add(b, _consts[23]))
	m.StepsLeft = a - 1
	e = Fn520(m, l0, l1, l2, l3, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	m.StepsLeft = a - 1
	c = Fn521(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[23]))
	m.StepsLeft = a - 1
	f = Fn520(m, l0, l1, l2, l3, c, e)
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
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	m.StepsLeft = a - 1
	c = Fn521(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	f = Fn520(m, l0, l1, l2, l3, c, e)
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
func Fn504(m *base.Module) {
	a := m.M
	var d, b, e, f, c, g, h int32
	_ = d
	d = 11164580
	b = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1 <= b {
		e = *(*int32)(unsafe.Add(a, _consts[26]))
		f = *(*int32)(unsafe.Add(a, _consts[27]))
		c = e + f*(b+-1)
	} else {
		c = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = h + -1
	return
}
func Fn505(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	_ = c
	m.StepsLeft = a - 1
	c = Fn92(m, 11164580, 11164576)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[28])) = l0
	m.StepsLeft = a
	return
}
func Fn514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[30])) = l1
	*(*int32)(unsafe.Add(b, _consts[29])) = l0
	m.StepsLeft = a
	return 0
}
func Fn515(m *base.Module) int32 {
	d := m.M
	var b, c, a int32
	b = 0
	c = *(*int32)(unsafe.Add(d, _consts[31]))
	if c != 0 {
		a = 10433196
	} else {
		a = b
	}
	return a
}
func Fn516(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn517(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn518(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn521(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn522(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn523(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn524(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 0
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return -1
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, d int32
	if l4 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5420(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = e
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	g = Fn5388(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn528(m *base.Module) int32 {
	return 0
}
func Fn529(m *base.Module, l0 int32) int32 {
	return -1
}
func Fn539(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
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
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn540(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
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
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn545(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, i, w, x, y, j, z, k, l, n, g, A, B, e int32
	var o, f, p, C, D, E, q, F, r, s, t, u, v int32
	_ = A
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	d = Fn7206(m, c, 10, h)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto c
	}
	if d-c < 1 {
		goto a
	}
	i = d + -1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w != 13 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
d:
	j = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = c - j + z
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	g = c
f:
	if g != 0 {
		v = g
		goto g
	}
	m.StepsLeft = b - 1
	A = Fn544(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = Fn7206(m, e, 10, o)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto i
	}
	if f-e < 1 {
		goto b
	}
	p = f + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != 13 {
		goto b
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(D)
j:
	q = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = e - q + F
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = e
l:
	v = u
g:
	m.StepsLeft = b
	return v
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < k {
		g = 0
		goto f
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(l)
	n = l
	goto e
a:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(y)
	goto d
h:
	m.StepsLeft = b
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o < r {
		u = 0
		goto l
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(s)
	t = s
	goto k
b:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	goto j
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	Fn555(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b = Fn7221(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5196(m, 11257152, l0, b)
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn293(m, l0, l1, l2, l3)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn549(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	v = l1 - l1
d:
	m.StepsLeft = a - 1
	Fn548(m, l0, l1, v, 11257312)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	v = d - l1
	goto d
a:
	l = c + -5
	n = c + -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto f
	}
	s = p
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto g
	}
	d = u
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn550(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, T, w, U, x, g, h, y, z, i, e, c, q, V, A int32
	var B, C, W, r, X, D, j, E, s, Y, F, G, Z, aa, ab, k int32
	var ac, l, ad, H, n, ae, t, d, I, J, K, L, u, N, O, P int32
	var v, Q, R, af, f, S, ag, ah int32
	_, _ = Y, ag
	o = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o + 1
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0+o))))
	if T == 32 {
		o = p
		goto h
	}
	if p == 1 {
		goto c
	}
	w = l0 + p + -1
	m.StepsLeft = a - 1
	U = Fn7221(m, w)
	b = m.M
	a = m.StepsLeft
	x = U + 1
	if x == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, w, x)
c:
	g = l0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if h == 32 {
		goto d
	}
	if h == 46 {
		goto d
	}
	if h == 0 {
		goto j
	}
	if h != 91 {
		goto e
	}
j:
	m.StepsLeft = a - 1
	y = Fn7211(m, l0, 91)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto f
	}
	z = y + 1
	i = z
	e = z
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto l
	}
	c = i
	q = i
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	A = V + -9
	if 23 < uint32(A) {
		goto g
	}
	if int32(1)<<(uint(A)%32)&8388627 == 0 {
		goto g
	}
	B = 1
	c = c + B
	q = q + B
	goto m
n:
	if l0&3 == 0 {
		d = l0
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ab != 0 {
		goto o
	}
	S = l0 - l0
p:
	m.StepsLeft = a - 1
	ag = Fn5238(m, 11257152, l0, S)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto q
	}
	m.StepsLeft = a
	return
e:
	g = g + 1
	goto i
d:
	aa = 95
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(aa)
	goto e
f:
	goto n
l:
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(Z)
	goto f
g:
	m.StepsLeft = a - 1
	C = Fn7211(m, c, 93)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto r
	}
	r = C + 1
s:
	if c == e {
		j = r
		goto t
	}
	m.StepsLeft = a - 1
	X = Fn7221(m, c)
	b = m.M
	a = m.StepsLeft
	D = X + 1
	if D == 0 {
		goto u
	}
	base.MemoryCopy(m, e, c, D)
u:
	j = e + r - q
t:
	E = j + 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	Y = base.B2i32(s == 91)
	if s == 91 {
		goto v
	}
	F = 0
w:
	if s == 91 {
		goto x
	}
	G = j
y:
	i = F
	e = G
	goto k
r:
	m.StepsLeft = a - 1
	W = Fn7221(m, c)
	b = m.M
	a = m.StepsLeft
	r = c + W
	goto s
v:
	F = E
	goto w
x:
	G = E
	goto y
b:
	S = f - l0
	goto p
a:
	I = d + -5
	J = d + -4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 4
	L = I + K
	u = J + K
	N = *(*int32)(unsafe.Add(b, uint32(u)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = u
		goto z
	}
	P = L
	v = u
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 1
	R = P + Q
	af = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if af != 0 {
		P = R
		v = v + Q
		goto A
	}
	f = R
	goto b
o:
	k = l0 + 1
	if k&3 == 0 {
		d = k
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ac == 0 {
		f = k
		goto b
	}
	l = l0 + 2
	if l&3 == 0 {
		d = l
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ad == 0 {
		f = l
		goto b
	}
	H = 3
	n = l0 + H
	if n&H == 0 {
		d = n
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ae == 0 {
		f = n
		goto b
	}
	t = l0 + 4
	if t&3 != 0 {
		f = t
		goto b
	}
	d = t
	goto a
q:
	m.StepsLeft = a
	return
}
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	if l2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn555(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b = Fn7221(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5196(m, 11257152, l0, b)
	a = m.StepsLeft
	if c != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn294(m, l0, l1, 11257312)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn553(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, au, L, av, N, l, n, O, P, o, i, d, x, aw, Q int32
	var R, S, ax, y, ay, T, p, U, z, az, V, W, aA, aB, aC, aD int32
	var q, aE, r, aF, X, s, aG, A, g, Y, Z, aa, ab, B, ac, ad int32
	var ae, C, af, ag, aH, j, t, ah, c, D, k, e, ai, f, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, h, aQ, aj, E, aR, ak, F, aS, al, G int32
	var aT, am, H, aU, an, I, aV, ao, ap, aW, J, aq, aX, ar, as, u int32
	var aY, K, aZ, a0, at int32
	_, _ = az, aC
	v = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v + 1
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v))))
	if au == 32 {
		v = w
		goto o
	}
	if w == 1 {
		goto d
	}
	L = l0 + w + -1
	m.StepsLeft = a - 1
	av = Fn7221(m, L)
	b = m.M
	a = m.StepsLeft
	N = av + 1
	if N == 0 {
		goto d
	}
	base.MemoryCopy(m, l0, L, N)
d:
	l = l0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if n == 32 {
		goto e
	}
	if n == 46 {
		goto e
	}
	if n == 0 {
		goto q
	}
	if n != 91 {
		goto f
	}
q:
	m.StepsLeft = a - 1
	O = Fn7211(m, l0, 91)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		goto g
	}
	P = O + 1
	o = P
	i = P
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto s
	}
	d = o
	x = o
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	Q = aw + -9
	if 23 < uint32(Q) {
		goto h
	}
	if int32(1)<<(uint(Q)%32)&8388627 == 0 {
		goto h
	}
	R = 1
	d = d + R
	x = x + R
	goto t
u:
	aC = 11257152
	if l0&3 == 0 {
		g = l0
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aD != 0 {
		goto v
	}
	t = l0 - l0
w:
	ah = 0
	c = 5381
	D = ah
	k = ah
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l0 + D
	ai = t + k
	if uint32(ai) < 8 {
		goto y
	}
	f = 33
	aI = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	aJ = int32(*(*int8)(unsafe.Add(b, uint32(e+1))))
	aK = int32(*(*int8)(unsafe.Add(b, uint32(e+2))))
	aL = int32(*(*int8)(unsafe.Add(b, uint32(e+3))))
	aM = int32(*(*int8)(unsafe.Add(b, uint32(e+4))))
	aN = int32(*(*int8)(unsafe.Add(b, uint32(e+5))))
	aO = int32(*(*int8)(unsafe.Add(b, uint32(e+6))))
	aP = int32(*(*int8)(unsafe.Add(b, uint32(e+7))))
	c = (((((((c*f+aI)*f+aJ)*f+aK)*f+aL)*f+aM)*f+aN)*f+aO)*f + aP
	D = D + 8
	k = k + -8
	goto x
f:
	l = l + 1
	goto p
e:
	aB = 95
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(aB)
	goto f
g:
	goto u
s:
	aA = 0
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(aA)
	goto g
h:
	m.StepsLeft = a - 1
	S = Fn7211(m, d, 93)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto z
	}
	y = S + 1
A:
	if d == i {
		p = y
		goto B
	}
	m.StepsLeft = a - 1
	ay = Fn7221(m, d)
	b = m.M
	a = m.StepsLeft
	T = ay + 1
	if T == 0 {
		goto C
	}
	base.MemoryCopy(m, i, d, T)
C:
	p = i + y - x
B:
	U = p + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	az = base.B2i32(z == 91)
	if z == 91 {
		goto D
	}
	V = 0
E:
	if z == 91 {
		goto F
	}
	W = p
G:
	o = V
	i = W
	goto r
z:
	m.StepsLeft = a - 1
	ax = Fn7221(m, d)
	b = m.M
	a = m.StepsLeft
	y = d + ax
	goto A
D:
	V = U
	goto E
F:
	W = U
	goto G
b:
	t = j - l0
	goto w
a:
	Y = g + -5
	Z = g + -4
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	B = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(B)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = B
		goto H
	}
	ae = ab
	C = B
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aH != 0 {
		ae = ag
		C = C + af
		goto I
	}
	j = ag
	goto b
v:
	q = l0 + 1
	if q&3 == 0 {
		g = q
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aE == 0 {
		j = q
		goto b
	}
	r = l0 + 2
	if r&3 == 0 {
		g = r
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aF == 0 {
		j = r
		goto b
	}
	X = 3
	s = l0 + X
	if s&X == 0 {
		g = s
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aG == 0 {
		j = s
		goto b
	}
	A = l0 + 4
	if A&3 != 0 {
		j = A
		goto b
	}
	g = A
	goto a
J:
	m.StepsLeft = a
	return base.B2i32(at != 0)
y:
	h = l0 - k
	switch ai {
	default:
		J = c
	case 1:
		goto K
	case 2:
		an = c
		I = h
		goto i
	case 3:
		goto L
	case 4:
		al = c
		G = h
		goto j
	case 5:
		goto M
	case 6:
		aj = c
		E = h
		goto k
	case 7:
		goto N
	}
O:
	aq = *(*int32)(unsafe.Add(b, _consts[38]))
	aX = *(*int32)(unsafe.Add(b, _consts[39]))
	ar = aq + (aX|J)<<2
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(ar)))
	if as != -1 {
		goto Q
	}
	at = 0
R:
	goto J
l:
	aW = int32(*(*int8)(unsafe.Add(b, uint32(ap))))
	J = ao*33 + aW
	goto O
i:
	aV = int32(*(*int8)(unsafe.Add(b, uint32(I))))
	ao = an*33 + aV
	ap = I + 1
	goto l
m:
	aU = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	an = am*33 + aU
	I = H + 1
	goto i
j:
	aT = int32(*(*int8)(unsafe.Add(b, uint32(G))))
	am = al*33 + aT
	H = G + 1
	goto m
n:
	aS = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	al = ak*33 + aS
	G = F + 1
	goto j
k:
	aR = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	ak = aj*33 + aR
	F = E + 1
	goto n
N:
	aQ = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	aj = c*33 + aQ
	E = l0 - k + 1
	goto k
K:
	ao = c
	ap = h
	goto l
L:
	am = c
	H = h
	goto m
M:
	ak = c
	F = h
	goto n
Q:
	u = aq + as
	aY = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if aY != J|-2147483648 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(u)+20))
	if K == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(K)+12))
	if aZ != t {
		goto c
	}
	m.StepsLeft = a - 1
	a0 = Fn7207(m, K+16, l0, t)
	b = m.M
	a = m.StepsLeft
	if a0 == 0 {
		at = u
		goto R
	}
c:
	ar = u + 12
	goto P
}
func Fn556(m *base.Module) int32 {
	return 0
}
func Fn558(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, c, h, i, j, d, l, e, f, n, o int32
	k = *(*int32)(unsafe.Add(b, _consts[40]))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if c == 0 {
		e = g
		f = c
		goto a
	}
	if c != g&255 {
		e = g
		f = c
		goto a
	}
	h = k + 1
	i = 8520320
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if d == 0 {
		e = j
		f = d
		goto a
	}
	l = 1
	if d == j&255 {
		h = h + l
		i = i + l
		goto c
	}
	e = j
	f = d
a:
	if f-e&255 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[42]))
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2783(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
}
func Fn559(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if b != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[45]))
	if c != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[44])) = 107
b:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if d != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	if e != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, _consts[46])) = 108
d:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if f != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if g != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 109
f:
	return 0
}
func Fn560(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2799(m, 8642592)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2930(m, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2934(m, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn2944(m, l0, f, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int64)(unsafe.Add(b, uint32(l1))) = base.I64_extend_i32_s(c)
	d = -1
	if c == d {
		e = d
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn568(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	d = c & 65439
	*(*uint16)(unsafe.Add(b, uint32(l0)+56)) = uint16(d)
	m.StepsLeft = a - 1
	e = Fn2924(m, l0, 75)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn576(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return -1
}
func Fn581(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, e, j, f, k, g, h int32
	c = 97
	m.StepsLeft = a - 1
	d = Fn7212(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if i == c {
		e = d
	} else {
		e = 0
	}
	if e != 0 {
		h = 4
	} else {
		m.StepsLeft = a - 1
		j = Fn7216(m, l0, 8558098)
		b = m.M
		a = m.StepsLeft
		f = l0 + j
		k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
		if k != 0 {
			g = f
		} else {
			g = 0
		}
		h = base.B2i32(g == 0)
	}
	m.StepsLeft = a
	return h
}
func Fn587(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		m.StepsLeft = a - 1
		e = Fn2925(m, c, 0)
		b = m.M
		a = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return e
	}
	m.StepsLeft = a
	return -1
}
func Fn590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = -1
	e = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(e)))
	if f == 0 {
		b = d
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn2937(m, f, l1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn592(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn595(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	k := m.M
	var a, b, e, c, f, i, g int64
	var h, d, j int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 != 0 {
		goto b
	}
	h = 8643680
	if a != 0 {
		d = h
		goto a
	}
	if b == 0 {
		d = h
		goto a
	}
b:
	d = 8643744
a:
	e = 7
	c = 63
	f = a>>(uint(c)%64)&100 + a
	j = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535, int32(100))
	i = int64(*(*int32)(unsafe.Add(k, uint32(d+base.I32_wrap_i64(l1)<<2))))
	g = base.I64_rem_s(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(j<<1)+i+6, e)
	return g>>(uint(c)%64)&e + g
}
func Fn597(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	n := m.M
	var a, b, c, d, f, k, g, h, i int64
	var j, e, l int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 != 0 {
		goto b
	}
	j = 8643680
	if a != 0 {
		e = j
		goto a
	}
	if b == 0 {
		e = j
		goto a
	}
b:
	e = 8643744
a:
	c = 7
	d = 63
	f = a>>(uint(d)%64)&100 + a
	l = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(d)%64)&400+b)&65535, int32(100))
	k = int64(*(*int32)(unsafe.Add(n, uint32(e+base.I32_wrap_i64(l1)<<2))))
	g = base.I64_rem_s(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(l<<1)+k+6, c)
	h = g>>(uint(d)%64)&c + g
	if h == 0 {
		goto c
	}
	i = h
d:
	return i
c:
	i = c
	goto d
}
func Fn601(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d int64
	c = 1
	m.StepsLeft = a - 1
	b = Fn596(m, l0, c, c, 0)
	a = m.StepsLeft
	if 4 < b {
		d = b + -7
	} else {
		d = b
	}
	m.StepsLeft = a
	return l1*7 + l2 - d + -7
}
func Fn603(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var a int64
	a = 60
	return base.B2i32(uint64(l0) < 24) & base.B2i32(uint64(l1) < uint64(a)) & base.B2i32(uint64(l2) < uint64(a))
}
func Fn604(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	h := m.M
	var c, d, a, b int32
	var e, f, g int64
	c = 0
	if uint64(l1+-13) < 18446744073709551604 {
		b = c
		goto a
	}
	if l2 < 1 {
		b = c
		goto a
	}
	if l0&3 != 0 {
		goto c
	}
	e = base.I64_rem_s(l0, int64(400))
	d = 8643552
	f = base.I64_rem_s(l0, int64(100))
	if f != 0 {
		a = d
		goto b
	}
	if e == 0 {
		a = d
		goto b
	}
c:
	a = 8643616
b:
	g = int64(*(*int32)(unsafe.Add(h, uint32(a+base.I32_wrap_i64(l1)<<2))))
	b = base.B2i32(l2 <= g)
a:
	return b
}
func Fn618(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn5424(m, 1, 20)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 7200
	*(*int32)(unsafe.Add(c, uint32(b))) = 2
	m.StepsLeft = a
	return b
}
func Fn619(m *base.Module, l0 int64) int64 {
	var a, b, c, d int64
	a = l0 + -1
	b = base.I64_div_s(a, int64(4))
	c = base.I64_div_s(a, int64(-100))
	d = base.I64_div_s(a, int64(400))
	return (l0*365+b+c+d)*86400 + -62167132800
}
func Fn623(m *base.Module) int32 {
	return 9004296
}
func Fn624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return c
}
func Fn625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, i, e, f, n, c, o, j, g, h, p, q, r, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	e = 0
	f = i + -1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = int32(uint32(e+f) >> 1)
	o = *(*int32)(unsafe.Add(b, uint32(n+c<<3)))
	m.StepsLeft = a - 1
	j = Fn657(m, l0, o)
	b = m.M
	a = m.StepsLeft
	if -1 < j {
		goto c
	}
	g = e
	h = c + -1
d:
	if g <= h {
		e = g
		f = h
		goto b
	}
a:
	k = 0
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
f:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(b, uint32(q+c<<3)+4))
	*(*int32)(unsafe.Add(b, uint32(d+12))) = p + r
	k = 1
	goto e
c:
	if j == 0 {
		goto f
	}
	g = c + 1
	h = f
	goto d
}
func Fn628(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn5424(m, 1, 144)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5425(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c))) = e
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn643(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5424(m, 1, 224)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn644(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = 0
a:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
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
}
func Fn647(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5424(m, 1, 104)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn648(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn649(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn647(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	base.MemoryCopy(m, b, l0, int32(104))
	m.StepsLeft = a
	return b
}
func Fn651(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5424(m, 1, 24)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn652(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
a:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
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
}
func Fn656(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return l1*60 + l0*3600 + l2
}
func Fn660(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[49]))
	return a
}
func Fn661(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[50]))
	if a != 0 {
		b = a + 16
	} else {
		b = 8449684
	}
	return b
}
func Fn666(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	_ = c
	m.StepsLeft = a - 1
	c = Fn92(m, 11164732, 11164728)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[51])) = l0
	m.StepsLeft = a
	return
}
func Fn668(m *base.Module) {
	a := m.M
	var d, b, e, f, c, g, h int32
	_ = d
	d = 11164732
	b = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1 <= b {
		e = *(*int32)(unsafe.Add(a, _consts[53]))
		f = *(*int32)(unsafe.Add(a, _consts[54]))
		c = e + f*(b+-1)
	} else {
		c = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[51])) = g
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = h + -1
	return
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, c, g, h, d, i, j int32
	_, _, _, _ = g, h, i, j
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if f == 0 {
	} else {
		e = 9007200
		m.StepsLeft = a - 1
		c = Fn7226(m, l0, l1)
		b = m.M
		a = m.StepsLeft
		if l1 != c {
			m.StepsLeft = a - 1
			h = Fn7220(m, l0+c, e, l1-c)
			b = m.M
			a = m.StepsLeft
		} else {
			m.StepsLeft = a - 1
			g = Fn7221(m, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a - 1
	d = Fn7226(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	if l1 != d {
		m.StepsLeft = a - 1
		j = Fn7220(m, l0+d, l2, l1-d)
		b = m.M
		a = m.StepsLeft
	} else {
		m.StepsLeft = a - 1
		i = Fn7221(m, l2)
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn690(m *base.Module, l0 int32) {
	return
}
func Fn691(m *base.Module, l0 int32) {
	return
}
func Fn692(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, s, t, e, f, u, k, g, l, c, d, v, n, w, x int32
	var o, h, p, i, q int32
	_, _ = r, s
	r = 11164772
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		e = j
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = t
d:
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	k = *(*int32)(unsafe.Add(a, uint32(f+(u|e)<<2)))
	if k == -1 {
		goto b
	}
	g = f + k
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l == l0 {
		i = g
		goto c
	}
	c = g
	d = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != e {
		goto a
	}
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != w {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn7207(m, d+16, l0+16, n)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		i = c
		goto c
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == -1 {
		goto b
	}
	h = f + o
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if p != l0 {
		c = h
		d = p
		goto e
	}
	i = h
c:
	q = i
f:
	m.StepsLeft = b
	return q
b:
	q = 0
	goto f
}
func Fn693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, r, c, i, g, d, s, e, F, G, H, I, J, K, L, N int32
	var f, O, t, j, P, u, k, Q, v, l, R, w, n, S, x, o int32
	var T, y, z, U, p, A, V, B, C, h, W, q, X, Y, D int32
	_ = E
	E = 11164772
	r = 0
	c = 5381
	i = r
	g = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	s = l1 + g
	if uint32(s) < 8 {
		goto i
	}
	e = 33
	F = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+F)*e+G)*e+H)*e+I)*e+J)*e+K)*e+L)*e + N
	i = i + 8
	g = g + -8
	goto h
j:
	m.StepsLeft = b
	return D
i:
	f = l0 - g
	switch s {
	default:
		p = c
	case 1:
		goto k
	case 2:
		x = c
		o = f
		goto b
	case 3:
		goto l
	case 4:
		v = c
		l = f
		goto c
	case 5:
		goto m
	case 6:
		t = c
		j = f
		goto d
	case 7:
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	V = *(*int32)(unsafe.Add(a, _consts[56]))
	B = A + (V|p)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != -1 {
		goto q
	}
	D = 0
r:
	goto j
e:
	U = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	p = y*33 + U
	goto o
b:
	T = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = x*33 + T
	z = o + 1
	goto e
f:
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	x = w*33 + S
	o = n + 1
	goto b
c:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	w = v*33 + R
	n = l + 1
	goto f
g:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	v = u*33 + Q
	l = k + 1
	goto c
d:
	P = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	u = t*33 + P
	k = j + 1
	goto g
n:
	O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	t = c*33 + O
	j = l0 - g + 1
	goto d
k:
	y = c
	z = f
	goto e
l:
	w = c
	n = f
	goto f
m:
	u = c
	k = f
	goto g
q:
	h = A + C
	W = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if W != p|-2147483648 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X != l1 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn7207(m, q+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		D = h
		goto r
	}
a:
	B = h + 12
	goto p
}
func Fn696(m *base.Module) int32 {
	return 11164880
}
func Fn709(m *base.Module) int32 {
	return 11164924
}
func Fn710(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[57]))
	if a != 0 {
		b = a
	} else {
		b = 11164924
	}
	return b
}
func Fn712(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B, C int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if w != 0 {
		goto c
	}
	v = l0 - l0
d:
	m.StepsLeft = a - 1
	B = Fn5249(m, 11164924, l0, v)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = a
	return B
b:
	v = d - l0
	goto d
a:
	l = c + -5
	n = c + -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto f
	}
	s = p
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto g
	}
	d = u
	goto b
c:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, f, g, i, r, l, N, z, O, s, P, Q, A, ap, t int32
	var R, B, S, n, T, U, V, aq, o, W, X, Y, C, Z, D, E int32
	var F, aa, G, p, q, ab, H, u, ac, ad, ae, j, af, I, v, J int32
	var ag, h, k, w, ah, ai, x, aj, ak, al, y, am, ar, K, an, ao int32
	var as, d, e, c int32
	L = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	if l1 != b {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l1 + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
a:
	return c
t:
	f = l1 - b
	switch L {
	case 0:
		goto u
	default:
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	d = b + 1
	e = as
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	c = e
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
i:
	if u == 255 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
k:
	if q != 255 {
		d = ad
		e = q
		goto b
	}
	goto j
z:
	h = l0 + b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 93 < uint32((k+95)&255) {
		goto A
	}
	if 1 < uint32(f) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
y:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if uint32((j+127)&255) < 31 {
		goto C
	}
	if 28 < uint32((j+32)&255) {
		goto D
	}
C:
	af = 1
	I = b + af
	if uint32(af) < uint32(f) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
w:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if 93 < uint32((q+95)&255) {
		goto F
	}
	ab = 1
	H = b + ab
	if uint32(ab) < uint32(f) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
x:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if 125 < uint32((F+127)&255) {
		goto H
	}
	aa = 1
	G = b + aa
	if uint32(aa) < uint32(f) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
v:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if 125 < uint32((C+127)&255) {
		goto J
	}
	Z = 1
	D = b + Z
	if uint32(Z) < uint32(f) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
u:
	g = l0 + b
	i = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = i & 255
	if !(i < 0) {
		d = b + 1
		e = r
		goto b
	}
	if !(4294967233 < uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
		*(*int32)(unsafe.Add(a, uint32(l3))) = -1
		c = 0
		goto a
	}
	if 4294967263 < uint32(i) {
		goto L
	}
	if 1 < uint32(f) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
L:
	if 4294967279 < uint32(i) {
		goto N
	}
	if uint32(f) < 3 {
		goto O
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	if -65 < s {
		t = s
		goto d
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -64 <= P {
		t = s
		goto d
	}
	Q = r << 12 & 61440
	A = s&63<<6 | Q
	if 2047 < uint32(A) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
M:
	l = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	if l < -64 {
		goto Q
	}
	if l <= -1 {
		goto R
	}
	z = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + b
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
Q:
	O = r << 6 & 1984
	if 127 < uint32(O) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
R:
	if !(4294967234 <= uint32(l)) {
		z = 2
		goto l
	}
	if uint32(l) < 4294967285 {
		goto T
	}
	N = 2
U:
	z = N
	goto l
T:
	N = 1
	goto U
S:
	d = b + 2
	e = O | l&63
	goto b
N:
	if 4294967284 < uint32(i) {
		goto V
	}
	if uint32(f) < 4 {
		goto W
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	if -65 < n {
		o = n
		goto c
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -65 < T {
		o = n
		goto c
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	if -64 <= U {
		o = n
		goto c
	}
	V = n&63<<12 | r<<18&1835008
	if 4293918719 < uint32(V+-1114112) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
P:
	B = b + 3
	S = A | P&63
	if uint32(A) < 55296 {
		d = B
		e = S
		goto b
	}
	if 57343 < uint32(Q) {
		d = B
		e = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
Y:
	if uint32(f) < 3 {
		goto m
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -1 < R {
		goto m
	}
	if 50 < uint32((R+62)&255) {
		goto Z
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
d:
	if -1 < base.I32_extend8_s(t) {
		goto e
	}
	if 50 < uint32((t+62)&255) {
		goto Y
	}
	goto e
O:
	if f != 2 {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	t = ap
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
X:
	Y = 63
	d = b + 4
	e = T&Y<<6 | U&Y | V
	goto b
aa:
	if f == 2 {
		goto n
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -1 < W {
		goto n
	}
	if 50 < uint32((W+62)&255) {
		goto ab
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
c:
	if -1 < base.I32_extend8_s(o) {
		goto f
	}
	if 50 < uint32((o+62)&255) {
		goto aa
	}
	goto f
W:
	if uint32(f) < 2 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	o = aq
	goto c
ab:
	if uint32(f) < 4 {
		goto o
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	if -1 < X {
		goto o
	}
	if 50 < uint32((X+62)&255) {
		goto ac
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
J:
	d = b + 1
	e = C
	goto b
K:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D))))
	if uint32((E+-64)&255) < 63 {
		goto ad
	}
	if 93 < uint32((E+95)&255) {
		goto ae
	}
ad:
	d = b + 2
	e = C<<8 | E
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
H:
	d = b + 1
	e = F
	goto b
I:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G))))
	if uint32((p+-64)&255) < 63 {
		goto af
	}
	if 93 < uint32((p+95)&255) {
		goto ag
	}
af:
	d = b + 2
	e = F<<8 | p
	goto b
ag:
	if p == 128 {
		goto ah
	}
	if p != 255 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = G
		*(*int32)(unsafe.Add(a, uint32(l3))) = -1
		c = 0
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
F:
	ad = b + 1
	ae = q + -142
	if 18 < uint32(ae) {
		goto k
	}
	if int32(1)<<(uint(ae)%32)&262147 == 0 {
		goto k
	}
	goto j
G:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+H))))
	if !(93 < uint32((u+95)&255)) {
		d = b + 2
		e = q<<8 | u
		goto b
	}
	ac = u + -142
	if 18 < uint32(ac) {
		goto i
	}
	if int32(1)<<(uint(ac)%32)&262147 == 0 {
		goto i
	}
	goto h
D:
	J = b + 1
	ag = base.I32_extend8_s(j)
	if -1 < ag {
		d = J
		e = j
		goto b
	}
	if uint32((ag+95)&255) < 63 {
		d = J
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
E:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I))))
	if v == 127 {
		goto ai
	}
	if !(188 < uint32((v+-64)&255)) {
		d = b + 2
		e = j<<8 | v
		goto b
	}
ai:
	if !(252 < uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = I
		*(*int32)(unsafe.Add(a, uint32(l3))) = -1
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
A:
	switch k + -142 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	if k == 160 {
		goto p
	}
	if k == 255 {
		goto p
	}
	d = b + 1
	e = k
	goto b
B:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if uint32((w+95)&255) < 94 {
		goto al
	}
	if w != 255 {
		goto am
	}
	ah = 2
an:
	if w != 160 {
		goto ao
	}
	ai = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + b
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
al:
	d = b + 2
	e = k<<8 | w
	goto b
am:
	ah = 1
	goto an
ao:
	ai = ah
	goto ap
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
ak:
	if uint32(f) < 3 {
		goto aq
	}
	al = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+al))))
	if uint32((y+al)&255) < 162 {
		K = y
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if uint32((am+1)&255) < 162 {
		K = y
		goto g
	}
	d = b + 3
	e = y<<8 | am | 9371648
	goto b
aj:
	if !(1 < uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
		*(*int32)(unsafe.Add(a, uint32(l3))) = -1
		c = 0
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if uint32((x+95)&255) < 63 {
		goto ar
	}
	if x != 255 {
		goto as
	}
	aj = 2
at:
	if x != 160 {
		goto au
	}
	ak = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + b
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
ar:
	d = b + 2
	e = x | 36352
	goto b
as:
	aj = 1
	goto at
au:
	ak = aj
	goto av
q:
	if uint32(f) < 3 {
		goto aw
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if ao == 160 {
		goto r
	}
	if ao == 255 {
		goto r
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
g:
	an = K & 255
	if an == 160 {
		goto q
	}
	if an == 255 {
		goto q
	}
	goto s
aq:
	if f != 2 {
		goto s
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	K = ar
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = 0
	goto a
}
func Fn733(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l1 & 48
	if l0 == 0 {
		if a != 0 {
			b = 9008716
		} else {
			b = 9008724
		}
		return b
	}
	c = *(*int32)(unsafe.Add(d, uint32(int32(uint32(a)>>2))+uint32(_consts[58])))
	return c
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn740(m, l0, l1, l2, l3, l4, 1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn742(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn745(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn742(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn751(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_, _ = d, f
	c = *(*int32)(unsafe.Add(b, _consts[59]))
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2725(m, 8573481, 8)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	f = Fn2725(m, 8581385, 1)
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
func Fn753(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[59]))
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2725(m, 8573490, 9)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn756(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	Fn750(m, 8579950, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn695(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn750(m, 8573471, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn761(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[59]))
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2725(m, 8573426, 11)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn753(m)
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
}
func Fn763(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_, _ = d, f
	c = *(*int32)(unsafe.Add(b, _consts[59]))
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2725(m, 8579934, 7)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	f = Fn2725(m, 8581310, 76)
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
func Fn764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, k, s, l, f, n, g, c, h, i, j, t, u, o, p, q int32
	var d, e, v, w, x int32
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(r)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(s)+20))
	f = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if n == f {
		d = l
		e = f
		goto a
	}
	g = k + 1
	c = l
	h = n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h & 255
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if j != 0 {
		goto d
	}
	d = c
	e = i
a:
	m.StepsLeft = a - 1
	v = Fn7086(m, e)
	b = m.M
	a = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	x = Fn7086(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return v - x
b:
	d = p
	e = f
	goto a
d:
	if h&255 == j {
		goto e
	}
	m.StepsLeft = a - 1
	t = Fn7086(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn7086(m, j)
	b = m.M
	a = m.StepsLeft
	if t != u {
		d = c
		e = i
		goto a
	}
e:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q != 0 {
		g = g + o
		c = p
		h = q
		goto c
	}
	goto b
	goto b
}
func Fn793(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	var c int32
	m.StepsLeft = a - 1
	b = Fn794(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn805(m, l0, l1, l5, l3, l4, l5, 9182744)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, r, j, g, c, e, k, s, l, n, o, d, t, u, f int32
	var h, v int32
	var p, w, x float32
	i = 9184304
	m.StepsLeft = a - 1
	q = Fn657(m, 8513777, l0)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		f = i
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn657(m, 8405533, l0)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		f = i
		goto a
	}
	p = base.F32_convert_i32_s(l1)
	j = 0
	g = j
	c = 9164224
	e = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn657(m, l0, k)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		n = g
		o = e
		goto f
	}
	if e != 0 {
		goto g
	}
	if l1 == -1 {
		goto b
	}
g:
	w = *(*float32)(unsafe.Add(b, uint32(c+8)))
	if base.F32_eq(w, p) != 0 {
		goto b
	}
	if e != 0 {
		goto h
	}
	l = c
i:
	n = l
	o = 1
f:
	g = n
	c = c + 16
	e = o
	goto d
j:
	v = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a
	return v
c:
	if h != 0 {
		goto j
	}
	m.StepsLeft = a
	return 0
b:
	h = c
	goto c
a:
	h = f
	goto c
e:
	if e != 0 {
		f = g
		goto a
	}
	d = 9184320
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	if t != 0 {
		goto l
	}
	f = 0
	goto a
h:
	l = g
	goto i
l:
	x = *(*float32)(unsafe.Add(b, uint32(d+8)))
	if base.F32_ne(x, p) != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if u == l2 {
		f = d
		goto a
	}
m:
	d = d + 16
	goto k
}
func Fn812(m *base.Module) int32 {
	return 9164224
}
func Fn831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d int32
	m.StepsLeft = a - 1
	Fn177(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[60]))
	if c == f {
		goto b
	}
	m.StepsLeft = a - 1
	Fn653(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	d = 0
	*(*int32)(unsafe.Add(b, _consts[61])) = d
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	e = 0
	c = *(*int32)(unsafe.Add(b, _consts[62]))
	if c == e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	d = 0
	*(*int64)(unsafe.Add(b, _consts[62])) = 0
	*(*int32)(unsafe.Add(b, _consts[60])) = d
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	e = 0
	c = *(*int32)(unsafe.Add(b, _consts[62]))
	if c == e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	d = 0
	*(*int32)(unsafe.Add(b, _consts[62])) = d
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn836(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn843(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+-8)))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn644(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	m.StepsLeft = a - 1
	d = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn848(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+-20)))
	if c != 2 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+-8)))
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	m.StepsLeft = a - 1
	d = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn856(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-8))))
	if e != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn987(m, l0+-16, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	m.StepsLeft = a - 1
	d = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	m.StepsLeft = a - 1
	d = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	m.StepsLeft = a - 1
	d = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5221(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-8))))
	if g != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1015(m, l0+-32, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, f, l, c, n, e, o, p, q int32
	var r int64
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch g + -3 {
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
	e = c
c:
	if e == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn3585(m, 8496298, l1+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = a
	return l2
l:
	m.StepsLeft = a - 1
	p = Fn3138(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	m.StepsLeft = a
	return p
b:
	e = 1
	goto c
k:
	m.StepsLeft = a - 1
	n = Fn7207(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	e = base.B2i32(n == 0)
	goto c
j:
	f = 16
	m.StepsLeft = a - 1
	l = Fn7207(m, l1+f, 8481339, f)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(l == 0)
	goto a
i:
	m.StepsLeft = a - 1
	k = Fn7207(m, l1+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	c = d
	goto a
h:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if r == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
e:
	m.StepsLeft = a - 1
	j = Fn7207(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto b
	}
	c = d
	goto a
g:
	m.StepsLeft = a - 1
	i = Fn7207(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	h = Fn7207(m, l1+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		c = d
		goto a
	}
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn875(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn631(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn877(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d int32
	m.StepsLeft = a - 1
	b = Fn596(m, l0, l1, l2, 0)
	c = m.M
	a = m.StepsLeft
	if 0 <= b {
		d = *(*int32)(unsafe.Add(c, uint32(base.I32_wrap_i64(b)<<2)+uint32(_consts[63])))
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a
	return 8449684
}
func Fn878(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d int32
	m.StepsLeft = a - 1
	b = Fn596(m, l0, l1, l2, 0)
	c = m.M
	a = m.StepsLeft
	if 0 <= b {
		d = *(*int32)(unsafe.Add(c, uint32(base.I32_wrap_i64(b)<<2)+uint32(_consts[64])))
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a
	return 8449684
}
func Fn881(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn882(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn883(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn882(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn874(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn888(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn887(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn889(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn887(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn892(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn891(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn893(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn891(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn894(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, c, i int32
	var j, k, e int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		d = 0
		h = m.G0
		c = h - 16
		m.G0 = c
		m.StepsLeft = a - 1
		i = Fn6931(m, c, d)
		b = m.M
		a = m.StepsLeft
		if i == d {
			k = *(*int64)(unsafe.Add(b, uint32(c)))
			e = k
		} else {
			m.StepsLeft = a - 1
			j = Fn6935(m, 0)
			b = m.M
			a = m.StepsLeft
			e = j
		}
		m.G0 = c + 16
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(e)
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn925(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn926(m, l0, 8486237)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn927(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn926(m, l0, 8488997)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1002(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	e = Fn361(m, l1, l0+16)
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
}
func Fn1008(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1009(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1010(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1009(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = c
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn3473(m, l2, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	f = Fn646(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e+-8))) = f
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn1023(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn1024(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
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
func Fn1024(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+72)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn1029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, k, c, g, h, l, e, n, o, i int32
	var d, p, q int64
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 1
	base.MemoryCopy(m, l0+72, l1, int32(104))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = f
	m.StepsLeft = b - 1
	Fn642(m, l0, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch l + -1 {
	case 0, 1:
		m.StepsLeft = b - 1
		Fn606(m, l0, d+base.I64_extend_i32_s(h)+base.I64_extend_i32_s(g*3600))
		a = m.M
		b = m.StepsLeft
	case 2:
		e = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		m.StepsLeft = b - 1
		o = Fn635(m, d, n, c+12, e, e)
		a = m.M
		b = m.StepsLeft
		p = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		q = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
		m.StepsLeft = b - 1
		Fn606(m, l0, p+q)
		a = m.M
		b = m.StepsLeft
	default:
		m.StepsLeft = b - 1
		Fn606(m, l0, d)
		a = m.M
		b = m.StepsLeft
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn1033(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	c = Fn2798(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
	m.StepsLeft = a
	return base.B2i32(c != -1) & (e ^ 1)
}
func Fn1035(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1036(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1037(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1036(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1040(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn3493(m, l1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1051(m, l0, 8389349)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1050(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b int32
	m.StepsLeft = a - 1
	Fn1050(m, l0)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	if 1 < uint32(l2+-1) {
		b = 11252440
	} else {
		*(*int32)(unsafe.Add(c, uint32(l4)+8)) = 15
		b = l4
	}
	m.StepsLeft = a
	return b
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn1051(m, c, 8496494)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1051(m, l0, 8389349)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 11252456
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1051(m, l0, 8389349)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l2
}
func Fn1049(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, z, j, k, A, l, B, C, n, o, p, h, D, c, d, q int32
	var E, i, r, s, F, t, G, u, v, f, w, g, x, y int32
	var H, I int64
	m.StepsLeft = b - 1
	e = Fn3221(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 11165468
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == j {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if A&2 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[66]))
	C = *(*int32)(unsafe.Add(a, uint32(B+l)))
	n = C
d:
	o = e + 32
	p = k << 4
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D == 1 {
		goto e
	}
	c = h
	d = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 4
	E = *(*int32)(unsafe.Add(a, uint32(c+q)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(d+r))) = s
	*(*int32)(unsafe.Add(a, uint32(d+q))) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if s&65280 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
g:
	t = 12
	G = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = G
	u = 16
	v = c + u
	if v != h+p {
		c = v
		d = d + u
		goto f
	}
a:
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return 0
b:
	n = l0 + 28
	goto d
e:
	f = h
	w = p
	g = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	x = 16
	y = w + -16
	if y != 0 {
		f = f + x
		w = y
		g = g + x
		goto h
	}
	goto a
	goto a
}
func Fn1054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = 0
	*(*int32)(unsafe.Add(b, _consts[67])) = c
	*(*int32)(unsafe.Add(b, _consts[68])) = c
	m.StepsLeft = a - 1
	d = Fn176(m, 9193360, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = 0
	c = *(*int32)(unsafe.Add(b, _consts[67]))
	if c == d {
	} else {
		m.StepsLeft = a - 1
		Fn7239(m, c)
		b = m.M
		a = m.StepsLeft
		e = 0
		*(*int32)(unsafe.Add(b, _consts[67])) = e
	}
	m.StepsLeft = a
	return 0
}
func Fn1056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	if d == c {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, 11165576)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(b, _consts[68])) = f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn1057(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn682(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1084(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
		*(*int64)(unsafe.Add(b, uint32(l1))) = 4614256656552045848
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1119(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 == 0 {
		m.StepsLeft = a - 1
		Fn5111(m, l1)
		b = m.M
		a = m.StepsLeft
		c = m.ExcPending
		if c != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	m.StepsLeft = a
	return
}
func Fn1120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return b
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	_ = c
	m.StepsLeft = a - 1
	b = Fn6977(m, l0, l1)
	a = m.StepsLeft
	if b != 0 {
		m.StepsLeft = a - 1
		c = Fn536(m, l2, l3, 8507107, 0)
		a = m.StepsLeft
		d = m.ExcPending
		if d != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn1124(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d int32
	_ = e
	e = 10433352
	c = *(*int32)(unsafe.Add(b, _consts[69]))
	*(*int32)(unsafe.Add(b, _consts[69])) = -1
	if c == -1 {
	} else {
		m.StepsLeft = a - 1
		Fn7026(m)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		d = Fn6950(m, c)
		b = m.M
		a = m.StepsLeft
		if d != 0 {
			*(*int32)(unsafe.Add(b, _consts[0])) = d
		} else {
		}
	}
	m.StepsLeft = a
	return
}
func Fn1140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn1150(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn1153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, b, g, e int64
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = f ^ c
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d ^ b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	e = b ^ g
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(e, int64(45))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = d ^ b<<17
	*(*int64)(unsafe.Add(a, uint32(l1))) = e ^ c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_rotl(b*5, int64(7)) * 9
	return
}
func Fn1158(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, d, e, f, g, h, s, t, u, v, w, o int64
	var p, q, r, x int64
	var i int32
	_ = x
	c = 0
	i = 0
	j = c
	k = c
	l = c
	n = c
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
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
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if h != 64 {
				s = *(*int64)(unsafe.Add(b, uint32(i<<3)+uint32(_consts[70])))
				if int64(uint64(s)>>(uint(h)%64))&1 == 0 {
					o = d
					p = e
					q = f
					r = g
				} else {
					t = *(*int64)(unsafe.Add(b, uint32(l0)+24))
					u = *(*int64)(unsafe.Add(b, uint32(l0)+16))
					v = *(*int64)(unsafe.Add(b, uint32(l0)+8))
					w = *(*int64)(unsafe.Add(b, uint32(l0)))
					o = w ^ d
					p = v ^ e
					q = u ^ f
					r = t ^ g
				}
				m.StepsLeft = a - 1
				x = Fn1154(m, l0)
				b = m.M
				a = m.StepsLeft
				d = o
				e = p
				f = q
				g = r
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
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a
	return
}
func Fn1160(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, d, e, f, g, h, s, t, u, v, w, o int64
	var p, q, r, x int64
	var i int32
	_ = x
	c = 0
	i = 0
	j = c
	k = c
	l = c
	n = c
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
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
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if h != 64 {
				s = *(*int64)(unsafe.Add(b, uint32(i<<3)+uint32(_consts[71])))
				if int64(uint64(s)>>(uint(h)%64))&1 == 0 {
					o = d
					p = e
					q = f
					r = g
				} else {
					t = *(*int64)(unsafe.Add(b, uint32(l0)+24))
					u = *(*int64)(unsafe.Add(b, uint32(l0)+16))
					v = *(*int64)(unsafe.Add(b, uint32(l0)+8))
					w = *(*int64)(unsafe.Add(b, uint32(l0)))
					o = w ^ d
					p = v ^ e
					q = u ^ f
					r = t ^ g
				}
				m.StepsLeft = a - 1
				x = Fn1154(m, l0)
				b = m.M
				a = m.StepsLeft
				d = o
				e = p
				f = q
				g = r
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
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a
	return
}
func Fn1161(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-4)))
		m.StepsLeft = a - 1
		Fn1159(m, f, 9194000)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1162(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-4)))
		m.StepsLeft = a - 1
		Fn1159(m, f, 9194032)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int64)(unsafe.Add(b, _consts[72])) = 0
	return a
}
func Fn1175(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn1178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1346(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, f int32
	m.StepsLeft = a - 1
	g = Fn1353(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	c = 0 - g
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, f int32
	m.StepsLeft = a - 1
	g = Fn1309(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	c = 0 - g
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, h, S, u, i, v, j, d, w, x, T, k, U, V, y int32
	var e, l, z, A, W, n, B, C, o, X, D, p, E, q, f, F int32
	var G, Y, r, Z, aa, H, g, s, I, J, ab, t, K, L, N, O int32
	var P, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if h == 0 {
		u = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < i {
			V = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(V)
			y = u
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = y + -1
				z = 10
				A = base.I32_div_u_s(e, z)
				W = e - A*z | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(W)
				if 9 < uint32(e) {
					y = l
					e = A
					continue
				}
				break
				break
			}
			n = l
		} else {
			v = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(v)
			j = c + 30
			d = v - i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				w = 10
				x = base.I32_div_u_s(d, w)
				T = d - x*w | 48
				*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(T)
				k = j + -1
				if 9 < uint32(d) {
					j = k
					d = x
					continue
				}
				break
				break
			}
			U = 45
			*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(U)
			n = k
		}
		B = n
		C = u - n
	} else {
		S = *(*int32)(unsafe.Add(b, uint32(h)+12))
		B = h + 16
		C = S
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o == 0 {
		D = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < p {
			aa = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(aa)
			H = D
			g = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = H + -1
				I = 10
				J = base.I32_div_u_s(g, I)
				ab = g - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ab)
				if 9 < uint32(g) {
					H = s
					g = J
					continue
				}
				break
				break
			}
			t = s
		} else {
			E = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(E)
			q = c + 18
			f = E - p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = 10
				G = base.I32_div_u_s(f, F)
				Y = f - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(Y)
				r = q + -1
				if 9 < uint32(f) {
					q = r
					f = G
					continue
				}
				break
				break
			}
			Z = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(Z)
			t = r
		}
		K = t
		L = D - t
	} else {
		X = *(*int32)(unsafe.Add(b, uint32(o)+12))
		K = o + 16
		L = X
	}
	m.StepsLeft = a - 1
	N = Fn1116(m, B, C, K, L, 1)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	if N != 0 {
		Q = N
	} else {
		O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		Q = base.B2i32(uint32(P) < uint32(O)) - base.B2i32(uint32(O) < uint32(P))
	}
	m.StepsLeft = a
	return Q
}
func Fn1185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, h, S, u, i, v, j, d, w, x, T, k, U, V, y int32
	var e, l, z, A, W, n, B, C, o, X, D, p, E, q, f, F int32
	var G, Y, r, Z, aa, H, g, s, I, J, ab, t, K, L, N, O int32
	var P, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		u = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < i {
			V = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(V)
			y = u
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = y + -1
				z = 10
				A = base.I32_div_u_s(e, z)
				W = e - A*z | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(W)
				if 9 < uint32(e) {
					y = l
					e = A
					continue
				}
				break
				break
			}
			n = l
		} else {
			v = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(v)
			j = c + 30
			d = v - i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				w = 10
				x = base.I32_div_u_s(d, w)
				T = d - x*w | 48
				*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(T)
				k = j + -1
				if 9 < uint32(d) {
					j = k
					d = x
					continue
				}
				break
				break
			}
			U = 45
			*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(U)
			n = k
		}
		B = n
		C = u - n
	} else {
		S = *(*int32)(unsafe.Add(b, uint32(h)+12))
		B = h + 16
		C = S
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if o == 0 {
		D = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < p {
			aa = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(aa)
			H = D
			g = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = H + -1
				I = 10
				J = base.I32_div_u_s(g, I)
				ab = g - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ab)
				if 9 < uint32(g) {
					H = s
					g = J
					continue
				}
				break
				break
			}
			t = s
		} else {
			E = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(E)
			q = c + 18
			f = E - p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = 10
				G = base.I32_div_u_s(f, F)
				Y = f - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(Y)
				r = q + -1
				if 9 < uint32(f) {
					q = r
					f = G
					continue
				}
				break
				break
			}
			Z = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(Z)
			t = r
		}
		K = t
		L = D - t
	} else {
		X = *(*int32)(unsafe.Add(b, uint32(o)+12))
		K = o + 16
		L = X
	}
	m.StepsLeft = a - 1
	N = Fn1116(m, B, C, K, L, 1)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	if N != 0 {
		Q = N
	} else {
		O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		Q = base.B2i32(uint32(P) < uint32(O)) - base.B2i32(uint32(O) < uint32(P))
	}
	m.StepsLeft = a
	return Q
}
func Fn1186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, h, S, u, i, v, j, d, w, x, T, k, U, V, y int32
	var e, l, z, A, W, n, B, C, o, X, D, p, E, q, f, F int32
	var G, Y, r, Z, aa, H, g, s, I, J, ab, t, K, L, N, O int32
	var P, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if h == 0 {
		u = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < i {
			V = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(V)
			y = u
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = y + -1
				z = 10
				A = base.I32_div_u_s(e, z)
				W = e - A*z | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(W)
				if 9 < uint32(e) {
					y = l
					e = A
					continue
				}
				break
				break
			}
			n = l
		} else {
			v = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(v)
			j = c + 30
			d = v - i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				w = 10
				x = base.I32_div_u_s(d, w)
				T = d - x*w | 48
				*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(T)
				k = j + -1
				if 9 < uint32(d) {
					j = k
					d = x
					continue
				}
				break
				break
			}
			U = 45
			*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(U)
			n = k
		}
		B = n
		C = u - n
	} else {
		S = *(*int32)(unsafe.Add(b, uint32(h)+12))
		B = h + 16
		C = S
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o == 0 {
		D = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < p {
			aa = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(aa)
			H = D
			g = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = H + -1
				I = 10
				J = base.I32_div_u_s(g, I)
				ab = g - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ab)
				if 9 < uint32(g) {
					H = s
					g = J
					continue
				}
				break
				break
			}
			t = s
		} else {
			E = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(E)
			q = c + 18
			f = E - p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = 10
				G = base.I32_div_u_s(f, F)
				Y = f - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(Y)
				r = q + -1
				if 9 < uint32(f) {
					q = r
					f = G
					continue
				}
				break
				break
			}
			Z = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(Z)
			t = r
		}
		K = t
		L = D - t
	} else {
		X = *(*int32)(unsafe.Add(b, uint32(o)+12))
		K = o + 16
		L = X
	}
	m.StepsLeft = a - 1
	N = Fn1116(m, B, C, K, L, 0)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	if N != 0 {
		Q = N
	} else {
		O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		Q = base.B2i32(uint32(P) < uint32(O)) - base.B2i32(uint32(O) < uint32(P))
	}
	m.StepsLeft = a
	return Q
}
func Fn1187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, h, S, u, i, v, j, d, w, x, T, k, U, V, y int32
	var e, l, z, A, W, n, B, C, o, X, D, p, E, q, f, F int32
	var G, Y, r, Z, aa, H, g, s, I, J, ab, t, K, L, N, O int32
	var P, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		u = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < i {
			V = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(V)
			y = u
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = y + -1
				z = 10
				A = base.I32_div_u_s(e, z)
				W = e - A*z | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(W)
				if 9 < uint32(e) {
					y = l
					e = A
					continue
				}
				break
				break
			}
			n = l
		} else {
			v = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(v)
			j = c + 30
			d = v - i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				w = 10
				x = base.I32_div_u_s(d, w)
				T = d - x*w | 48
				*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(T)
				k = j + -1
				if 9 < uint32(d) {
					j = k
					d = x
					continue
				}
				break
				break
			}
			U = 45
			*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(U)
			n = k
		}
		B = n
		C = u - n
	} else {
		S = *(*int32)(unsafe.Add(b, uint32(h)+12))
		B = h + 16
		C = S
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if o == 0 {
		D = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < p {
			aa = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(aa)
			H = D
			g = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = H + -1
				I = 10
				J = base.I32_div_u_s(g, I)
				ab = g - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ab)
				if 9 < uint32(g) {
					H = s
					g = J
					continue
				}
				break
				break
			}
			t = s
		} else {
			E = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(E)
			q = c + 18
			f = E - p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = 10
				G = base.I32_div_u_s(f, F)
				Y = f - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(Y)
				r = q + -1
				if 9 < uint32(f) {
					q = r
					f = G
					continue
				}
				break
				break
			}
			Z = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(Z)
			t = r
		}
		K = t
		L = D - t
	} else {
		X = *(*int32)(unsafe.Add(b, uint32(o)+12))
		K = o + 16
		L = X
	}
	m.StepsLeft = a - 1
	N = Fn1116(m, B, C, K, L, 0)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	if N != 0 {
		Q = N
	} else {
		O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		Q = base.B2i32(uint32(P) < uint32(O)) - base.B2i32(uint32(O) < uint32(P))
	}
	m.StepsLeft = a
	return Q
}
func Fn1188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, f int32
	m.StepsLeft = a - 1
	g = Fn1354(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	c = 0 - g
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1351(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1196(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1356(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1356(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1199(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1196(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1289(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn5155(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1291(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn5153(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1293(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn5152(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1295(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1297(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1299(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn5154(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1301(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1217(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1219(m, l0, l1, 353, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1220(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1221(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	return base.B2i32(uint32(b) < uint32(a)) - base.B2i32(uint32(a) < uint32(b))
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1219(m, l0, l1, 353, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1223(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1219(m, l0, l1, 354, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn1225(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		f = base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	m.StepsLeft = a
	return f
}
func Fn1236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5157(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1243(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1244(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if d == 7 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3429(m, 2, 6, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = 0
	m.StepsLeft = a - 1
	Fn1245(m, l0, l1, l2, c, c)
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
}
func Fn1248(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1244(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1259(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 9193864
	m.StepsLeft = a - 1
	c = Fn1378(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	m.StepsLeft = a
	return
}
func Fn1289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1290(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5155(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1292(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5153(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1294(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5152(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1296(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1356(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1298(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1356(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1300(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5154(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1302(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1303(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1304(m, l0, l1, -1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5152(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1307(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1308(m, l0, l1, 2, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1310(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn1308(m, l0, l1, 1, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1311(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1308(m, l0, l1, b, b, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1312(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1304(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1313(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1308(m, l0, l1, 6, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1314(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1304(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1315(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1308(m, l0, l1, 6, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1316(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1317(m, l0, l1, -1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1318(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1319(m, l0, l1, 2, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1321(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1319(m, l0, l1, b, b, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1322(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1317(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1323(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1319(m, l0, l1, 6, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1324(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1317(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1325(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1319(m, l0, l1, 6, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn1331(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1332(m, l0, l1, 8452517, 379, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1333(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1332(m, l0, l1, 8454411, 380, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1336(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch d + -2 {
	case 0:
		goto b
	case 1:
		c = 1
		goto c
	default:
	}
	m.StepsLeft = a - 1
	e = Fn5140(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = e
c:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn1346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1352(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, O, c, h, P, v, i, w, j, d, x, y, Q, k, R, S int32
	var z, e, l, A, B, T, n, C, D, o, U, E, p, F, q, f int32
	var G, H, V, r, W, X, I, g, s, J, K, Y, t, L, N, Z int32
	u = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == u {
		v = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < i {
			S = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(S)
			z = v
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = z + -1
				A = 10
				B = base.I32_div_u_s(e, A)
				T = e - B*A | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(T)
				if 9 < uint32(e) {
					z = l
					e = B
					continue
				}
				break
				break
			}
			n = l
		} else {
			w = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(w)
			j = c + 30
			d = w - i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				x = 10
				y = base.I32_div_u_s(d, x)
				Q = d - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(Q)
				k = j + -1
				if 9 < uint32(d) {
					j = k
					d = y
					continue
				}
				break
				break
			}
			R = 45
			*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(R)
			n = k
		}
		C = n
		D = v - n
	} else {
		P = *(*int32)(unsafe.Add(b, uint32(h)+12))
		C = h + 16
		D = P
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if o == 0 {
		E = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < p {
			X = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(X)
			I = E
			g = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = I + -1
				J = 10
				K = base.I32_div_u_s(g, J)
				Y = g - K*J | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(Y)
				if 9 < uint32(g) {
					I = s
					g = K
					continue
				}
				break
				break
			}
			t = s
		} else {
			F = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(F)
			q = c + 18
			f = F - p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				G = 10
				H = base.I32_div_u_s(f, G)
				V = f - H*G | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(V)
				r = q + -1
				if 9 < uint32(f) {
					q = r
					f = H
					continue
				}
				break
				break
			}
			W = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(W)
			t = r
		}
		L = t
		N = E - t
	} else {
		U = *(*int32)(unsafe.Add(b, uint32(o)+12))
		L = o + 16
		N = U
	}
	m.StepsLeft = a - 1
	Z = Fn5188(m, C, D, L, N)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return u - Z
}
func Fn1348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, O, c, h, P, v, i, w, j, d, x, y, Q, k, R, S int32
	var z, e, l, A, B, T, n, C, D, o, U, E, p, F, q, f int32
	var G, H, V, r, W, X, I, g, s, J, K, Y, t, L, N, Z int32
	u = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == u {
		v = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < i {
			S = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(S)
			z = v
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = z + -1
				A = 10
				B = base.I32_div_u_s(e, A)
				T = e - B*A | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(T)
				if 9 < uint32(e) {
					z = l
					e = B
					continue
				}
				break
				break
			}
			n = l
		} else {
			w = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(w)
			j = c + 30
			d = w - i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				x = 10
				y = base.I32_div_u_s(d, x)
				Q = d - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(Q)
				k = j + -1
				if 9 < uint32(d) {
					j = k
					d = y
					continue
				}
				break
				break
			}
			R = 45
			*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(R)
			n = k
		}
		C = n
		D = v - n
	} else {
		P = *(*int32)(unsafe.Add(b, uint32(h)+12))
		C = h + 16
		D = P
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if o == 0 {
		E = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < p {
			X = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(X)
			I = E
			g = p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = I + -1
				J = 10
				K = base.I32_div_u_s(g, J)
				Y = g - K*J | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(Y)
				if 9 < uint32(g) {
					I = s
					g = K
					continue
				}
				break
				break
			}
			t = s
		} else {
			F = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(F)
			q = c + 18
			f = F - p
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				G = 10
				H = base.I32_div_u_s(f, G)
				V = f - H*G | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(V)
				r = q + -1
				if 9 < uint32(f) {
					q = r
					f = H
					continue
				}
				break
				break
			}
			W = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(W)
			t = r
		}
		L = t
		N = E - t
	} else {
		U = *(*int32)(unsafe.Add(b, uint32(o)+12))
		L = o + 16
		N = U
	}
	m.StepsLeft = a - 1
	Z = Fn5151(m, C, D, L, N)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return u - Z
}
func Fn1350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, H, c, t, h, u, i, d, v, w, I, j, J, K, x, e int32
	var k, y, z, L, l, A, n, B, o, f, C, D, N, p, O, P int32
	var E, g, q, F, G, Q, r, R int32
	s = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t == s {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < h {
			K = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(K)
			x = c + 31
			e = h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = x + -1
				y = 10
				z = base.I32_div_u_s(e, y)
				L = e - z*y | 48
				*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(L)
				if 9 < uint32(e) {
					x = k
					e = z
					continue
				}
				break
				break
			}
			l = k
		} else {
			u = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(u)
			i = c + 30
			d = u - h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = 10
				w = base.I32_div_u_s(d, v)
				I = d - w*v | 48
				*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(I)
				j = i + -1
				if 9 < uint32(d) {
					i = j
					d = w
					continue
				}
				break
				break
			}
			J = 45
			*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(J)
			l = j
		}
	} else {
		l = t + 16
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if A == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < n {
			P = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(P)
			E = c + 19
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = E + -1
				F = 10
				G = base.I32_div_u_s(g, F)
				Q = g - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(Q)
				if 9 < uint32(g) {
					E = q
					g = G
					continue
				}
				break
				break
			}
			r = q
		} else {
			B = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(B)
			o = c + 18
			f = B - n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				C = 10
				D = base.I32_div_u_s(f, C)
				N = f - D*C | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(N)
				p = o + -1
				if 9 < uint32(f) {
					o = p
					f = D
					continue
				}
				break
				break
			}
			O = 45
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(O)
			r = p
		}
	} else {
		r = A + 16
	}
	m.StepsLeft = a - 1
	R = Fn7097(m, l, r)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return s - R
}
func Fn1351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1355(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f, g int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b == 0 {
		m.StepsLeft = a
		return 0
	}
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5444(m, 1, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	f = Fn5424(m, 1, b)
	c = m.M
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
func Fn1374(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+-4)))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
func Fn1377(m *base.Module) int32 {
	return 9193864
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1122(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1383(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	var c int32
	m.StepsLeft = a - 1
	b = Fn1384(m, 11165622)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = c
	m.StepsLeft = a - 1
	c = Fn1378(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[73]))
	m.StepsLeft = a - 1
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, 11165652, l0, l1)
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
func Fn1388(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	var f float64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	f = Fn1381(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
		*(*float64)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn1391(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = 2147483647
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1396(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1373(m, l0, 9193864)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1397(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1373(m, l0, 9193952)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1398(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1373(m, l0, 9193972)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1399(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1373(m, l0, 9194064)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1401(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-8))))
	if c != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+-12)))
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
}
func Fn1402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	_ = d
	b = -1
	m.StepsLeft = a - 1
	c = Fn1120(m, 10433352, b)
	a = m.StepsLeft
	if c == b {
	} else {
		m.StepsLeft = a - 1
		d = Fn6946(m, c)
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return 0
}
func Fn1403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, _consts[74])) = uint16(a)
	return a
}
func Fn1404(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(a)
	return
}
func Fn1407(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1408(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, l, c, d, i, n, o, f, e, j, p, q, r, k, g int32
	h = 1
	l = m.G0
	c = l - 256
	m.G0 = c
	if l3-l1 != h {
		base.MemoryFill(m, c, int32(0), int32(256))
		f = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) < uint32(l3) {
				r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
				k = 1
				*(*uint8)(unsafe.Add(b, uint32(c+r))) = uint8(k)
				f = f + k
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
			j = l0 + e
			if uint32(l2) <= uint32(j) {
				g = e
				break
			}
			p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
			q = int32(*(*uint8)(unsafe.Add(b, uint32(c+p))))
			if q != h {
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
			i = l0 + d
			if uint32(l2) <= uint32(i) {
				g = d
				break
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
			o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
			if h == base.B2i32(n != o) {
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
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, l, c, d, i, n, o, f, e, j, p, q, r, k, g int32
	h = 0
	l = m.G0
	c = l - 256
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
				r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
				k = 1
				*(*uint8)(unsafe.Add(b, uint32(c+r))) = uint8(k)
				f = f + k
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
			j = l0 + e
			if uint32(l2) <= uint32(j) {
				g = e
				break
			}
			p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
			q = int32(*(*uint8)(unsafe.Add(b, uint32(c+p))))
			if q != h {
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
			i = l0 + d
			if uint32(l2) <= uint32(i) {
				g = d
				break
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
			o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
			if h == base.B2i32(n != o) {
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
func Fn1411(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1408(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn1486(m, l0+16, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn1494(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1495(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1499(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1495(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1510(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1511(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1512(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1511(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1530(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return a
}
func Fn1531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return
}
func Fn1532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
}
func Fn1533(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	return a
}
func Fn1534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn1535(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	return a
}
func Fn1543(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1545(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1544(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	var g int64
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn1537(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(c))) = g
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn1555(m, l0, l1, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(c)+12))
		g = 0
		*(*uint8)(unsafe.Add(b, uint32(c+f)+16)) = uint8(g)
	}
	m.StepsLeft = a
	return
}
func Fn1569(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		c = *(*int32)(unsafe.Add(b, _consts[75]))
		f = *(*int32)(unsafe.Add(b, uint32(c)+140))
		*(*int32)(unsafe.Add(b, uint32(c)+144)) = f
		g = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn1570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn176(m, 9196288, l1, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	if d == c {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1572(m, 11168716, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn1579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1572(m, 11172828, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f, g int32
	_ = f
	b = -48
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[77])))
	e = *(*int32)(unsafe.Add(c, uint32(d)+8))
	m.StepsLeft = a - 1
	f = Fn712(m, e)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = b + 8
	goto a
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn721(m, 9196424, 0, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn721(m, 9196440, 0, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn721(m, 9196456, 0, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1600(m *base.Module, l0 int32) {
	return
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, c, j, g, d, u, e, G, H, I, J, K, L, N, O int32
	var f, P, v, k, Q, w, l, R, x, n, S, y, o, T, z, p int32
	var U, A, B, V, q, C, W, D, E, h, X, r, Y, Z, s, aa int32
	var ab, F int32
	i = l3 + -1
	t = 0
	c = 5381
	j = t
	g = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l2 + j
	u = i + g
	if uint32(u) < 8 {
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
	j = j + 8
	g = g + -8
	goto i
b:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	aa = Fn5140(m, s)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	F = aa
	goto b
m:
	if s != 0 {
		goto k
	}
	F = 0
	goto b
j:
	f = l2 - g
	switch u {
	default:
		q = c
	case 1:
		goto n
	case 2:
		z = c
		p = f
		goto c
	case 3:
		goto o
	case 4:
		x = c
		n = f
		goto d
	case 5:
		goto p
	case 6:
		v = c
		k = f
		goto e
	case 7:
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = C + (W|q)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != -1 {
		goto t
	}
	s = 0
u:
	goto m
f:
	V = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	q = A*33 + V
	goto r
c:
	U = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = z*33 + U
	B = p + 1
	goto f
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	z = y*33 + T
	p = o + 1
	goto c
d:
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = x*33 + S
	o = n + 1
	goto g
h:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	x = w*33 + R
	n = l + 1
	goto d
e:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	w = v*33 + Q
	l = k + 1
	goto h
q:
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	v = c*33 + P
	k = l2 - g + 1
	goto e
n:
	A = c
	B = f
	goto f
o:
	y = c
	o = f
	goto g
p:
	w = c
	l = f
	goto h
t:
	h = C + E
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if X != q|-2147483648 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Y != i {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn7207(m, r+16, l2, i)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		s = h
		goto u
	}
a:
	D = h + 12
	goto s
l:
	m.StepsLeft = b
	return
}
func Fn1608(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	if d != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1611(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	if d != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1614(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1615(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1617(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn717(m, b)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1620(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1621(m, 0, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1622(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1621(m, 1, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1635(m *base.Module) {
	return
}
func Fn1636(m *base.Module) {
	return
}
func Fn1637(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var aN, aO, aP, aQ, c, x, J, af, K, f, ag, ah, aR, L, y, N int32
	var z, O, aS, o, aT, aU, e, ai, aV, aj, g, p, q, P, Q, R int32
	var S, A, r, B, d, C, ak, al, am, an, D, E, F, h, G, aW int32
	var ao, ap, aX, aq, aY, ar, T, U, as, at, aZ, au, a0, av, V, W int32
	var X, Y, i, s, H, aw, ax, ay, az, j, k, a1, Z, aA, a2, aB int32
	var a3, aC, t, aD, aE, aF, aG, l, n, a4, aa, aH, a5, aI, a6, aJ int32
	var ab, a7, a8, a9, u, ba, ac, I, v, ad, aK, ae, w, bb, bc, bd int32
	var aL, aM int32
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	if aN != 0 {
	} else {
		aO = 0
		aP = 1
		*(*uint8)(unsafe.Add(b, _consts[78])) = uint8(aP)
		aQ = m.G0
		c = aQ - 800
		m.G0 = c
		x = aO
		J = c + 32
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if x != 8 {
				af = 0
				K = af
				f = af
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f == 64 {
						break
					}
					ag = 16
					ah = 1
					aR = int32(*(*uint8)(unsafe.Add(b, uint32(x<<6+9198400+f&32+K&ag+int32(uint32(f)>>(uint(ah)%32))&15))))
					*(*uint8)(unsafe.Add(b, uint32(J+f))) = uint8(aR)
					K = K + ag
					f = f + ah
					continue
					break
				}
				x = x + 1
				J = J + 64
				continue
			}
			break
			break
		}
		L = c + 96
		y = 0
		N = 11176960
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if y != 4 {
				z = 0
				O = N
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if z == 64 {
						break
					}
					aS = int32(*(*uint8)(unsafe.Add(b, uint32(c+32+y<<7+z))))
					o = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if o == 64 {
							break
						}
						aT = int32(*(*uint8)(unsafe.Add(b, uint32(L+o))))
						aU = aS<<4 | aT
						*(*uint8)(unsafe.Add(b, uint32(O+o))) = uint8(aU)
						o = o + 1
						continue
						break
					}
					z = z + 1
					O = O + 64
					continue
					break
				}
				L = L + 128
				y = y + 1
				N = N + 4096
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
			if e == 64 {
				break
			}
			ai = 255
			*(*uint8)(unsafe.Add(b, uint32(c+736+e))) = uint8(ai)
			aV = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[79]))))
			aj = aV + -1
			*(*uint8)(unsafe.Add(b, uint32(c+544+e))) = uint8(aj)
			*(*uint8)(unsafe.Add(b, uint32(c+608+aj&ai))) = uint8(e)
			e = e + 1
			continue
			break
		}
		g = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if g != 56 {
				a8 = 255
				*(*uint8)(unsafe.Add(b, uint32(c+672+g))) = uint8(a8)
				a9 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[80]))))
				*(*uint8)(unsafe.Add(b, uint32(c+736+a9+-1))) = uint8(g)
				g = g + 1
				continue
			}
			break
			break
		}
		p = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if p != 48 {
				a7 = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[81]))))
				*(*uint8)(unsafe.Add(b, uint32(c+672+a7+-1))) = uint8(p)
				p = p + 1
				continue
			}
			break
			break
		}
		q = 0
		P = c + 544
		Q = c + 608
		R = c + 736
		S = c + 672
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if q != 8 {
				A = q << 10
				r = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if r != 256 {
						d = 0
						C = r << 2
						ak = A + 11201536 + C
						*(*int32)(unsafe.Add(b, uint32(ak))) = d
						al = A + 11193344 + C
						*(*int32)(unsafe.Add(b, uint32(al))) = d
						am = A + 11209728 + C
						*(*int32)(unsafe.Add(b, uint32(am))) = d
						an = A + 11217920 + C
						*(*int32)(unsafe.Add(b, uint32(an))) = d
						D = d
						E = d
						F = d
						h = d
						G = d
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if h == 8 {
								break
							}
							aW = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[82]))))
							if r&aW == 0 {
								V = D
								W = E
								X = F
								Y = G
							} else {
								ao = int32(*(*uint8)(unsafe.Add(b, uint32(Q+h))))
								ap = ao << 2
								if 31 < uint32(ao) {
									aY = *(*int32)(unsafe.Add(b, uint32(ap)+uint32(_consts[83])))
									ar = F | aY
									*(*int32)(unsafe.Add(b, uint32(ak))) = ar
									T = E
									U = ar
								} else {
									aX = *(*int32)(unsafe.Add(b, uint32(ap)+uint32(_consts[84])))
									aq = E | aX
									*(*int32)(unsafe.Add(b, uint32(al))) = aq
									T = aq
									U = F
								}
								as = int32(*(*uint8)(unsafe.Add(b, uint32(P+h))))
								at = as << 2
								if 31 < uint32(as) {
									a0 = *(*int32)(unsafe.Add(b, uint32(at)+uint32(_consts[83])))
									av = G | a0
									*(*int32)(unsafe.Add(b, uint32(an))) = av
									V = D
									W = T
									X = U
									Y = av
								} else {
									aZ = *(*int32)(unsafe.Add(b, uint32(at)+uint32(_consts[84])))
									au = D | aZ
									*(*int32)(unsafe.Add(b, uint32(am))) = au
									V = au
									W = T
									X = U
									Y = G
								}
							}
							D = V
							E = W
							F = X
							h = h + 1
							G = Y
							continue
							break
						}
						r = r + 1
						continue
					}
					break
					break
				}
				B = q << 9
				i = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if i == 128 {
						break
					}
					s = 0
					H = i << 2
					aw = B + 11230208 + H
					*(*int32)(unsafe.Add(b, uint32(aw))) = s
					ax = B + 11226112 + H
					*(*int32)(unsafe.Add(b, uint32(ax))) = s
					ay = s
					az = s
					j = s
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						k = j + 1
						if k == 8 {
							break
						}
						a1 = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[85]))))
						if i&a1 == 0 {
							j = k
							continue
						}
						Z = int32(*(*uint8)(unsafe.Add(b, uint32(R+k+-1))))
						if Z == 255 {
							j = k
							continue
						}
						aA = Z << 2
						if 27 < uint32(Z) {
							a3 = *(*int32)(unsafe.Add(b, uint32(aA)+uint32(_consts[86])))
							aC = ay | a3
							*(*int32)(unsafe.Add(b, uint32(aw))) = aC
							ay = aC
							j = k
							continue
						}
						a2 = *(*int32)(unsafe.Add(b, uint32(aA)+uint32(_consts[87])))
						aB = az | a2
						*(*int32)(unsafe.Add(b, uint32(ax))) = aB
						az = aB
						j = k
						continue
						break
					}
					t = 0
					aD = B + 11238400 + H
					*(*int32)(unsafe.Add(b, uint32(aD))) = t
					aE = B + 11234304 + H
					*(*int32)(unsafe.Add(b, uint32(aE))) = t
					aF = t
					aG = t
					l = t
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						n = l + 1
						if n == 8 {
							break
						}
						a4 = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[85]))))
						if i&a4 == 0 {
							l = n
							continue
						}
						aa = int32(*(*uint8)(unsafe.Add(b, uint32(S+n+-1))))
						if aa == 255 {
							l = n
							continue
						}
						aH = aa << 2
						if 23 < uint32(aa) {
							a6 = *(*int32)(unsafe.Add(b, uint32(aH)+uint32(_consts[88])))
							aJ = aF | a6
							*(*int32)(unsafe.Add(b, uint32(aD))) = aJ
							aF = aJ
							l = n
							continue
						}
						a5 = *(*int32)(unsafe.Add(b, uint32(aH)+uint32(_consts[89])))
						aI = aG | a5
						*(*int32)(unsafe.Add(b, uint32(aE))) = aI
						aG = aI
						l = n
						continue
						break
					}
					i = i + 1
					continue
					break
				}
				ab = 8
				q = q + 1
				P = P + ab
				Q = Q + ab
				R = R + ab
				S = S + 7
				continue
			}
			break
			break
		}
		u = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if u == 32 {
				break
			}
			ba = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[90]))))
			*(*uint8)(unsafe.Add(b, uint32(c+ba+-1))) = uint8(u)
			u = u + 1
			continue
			break
		}
		ac = c
		I = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if I == 4 {
				break
			}
			v = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if v == 256 {
					break
				}
				ad = 0
				aK = I<<10 + 11242496 + v<<2
				*(*int32)(unsafe.Add(b, uint32(aK))) = ad
				ae = ad
				w = ad
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if w == 8 {
						break
					}
					bb = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[82]))))
					if v&bb == 0 {
						aM = ae
					} else {
						bc = int32(*(*uint8)(unsafe.Add(b, uint32(ac+w))))
						bd = *(*int32)(unsafe.Add(b, uint32(bc<<2)+uint32(_consts[84])))
						aL = ae | bd
						*(*int32)(unsafe.Add(b, uint32(aK))) = aL
						aM = aL
					}
					ae = aM
					w = w + 1
					continue
					break
				}
				v = v + 1
				continue
				break
			}
			ac = ac + 8
			I = I + 1
			continue
			break
		}
		m.G0 = c + 800
	}
	m.StepsLeft = a
	return
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, e, y, f, z, l, g, A, h, c, n, o, p, q, i, r int32
	var s, t, j, u, v, B, d, k, C, w int32
	_ = C
	if l1&3 == 0 {
		c = l1
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if x != 0 {
		goto c
	}
	k = l1 - l1
d:
	m.StepsLeft = a - 1
	C = Fn7224(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	if uint32(k) < uint32(l2) {
		goto e
	}
	w = l2
f:
	m.StepsLeft = a
	return l0 + w
b:
	k = d - l1
	goto d
a:
	n = c + -5
	o = c + -4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	i = o + p
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto g
	}
	t = q
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if B != 0 {
		t = v
		j = j + u
		goto h
	}
	d = v
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if y == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if z == 0 {
		d = f
		goto b
	}
	l = 3
	g = l1 + l
	if g&l == 0 {
		c = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	w = k
	goto f
}
func Fn1654(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn1655(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn1666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11246732)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, e int32
	b = l0
	c = l1
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			e = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
			b = b + 1
			c = c + -1
			d = d<<8 | e
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return d
}
func Fn1685(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2944(m, c, l1, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1692(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1693(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1700(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1693(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5199(m, 11246776, 4, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11246776)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1703(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, c, f, g, d int32
	_ = f
	m.StepsLeft = a - 1
	b = Fn1704(m, l0)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if uint32(b) < 2 {
		d = 0
		goto b
	}
	c = 1
	m.StepsLeft = a - 1
	f = Fn2944(m, l0, b+-2, c)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = c
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn1705(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b, d int32
	if l1 == 0 {
		d = *(*int32)(unsafe.Add(c, uint32(l0)))
		return d
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 16711935
	return base.I32_rotr(a&b, int32(8)) | base.I32_rotr(a, int32(24))&b
}
func Fn1709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, d int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint16)(unsafe.Add(e, uint32(b))))
	if l1 == c {
		d = b
		goto b
	}
	if c != 0 {
		b = b + 2
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
}
func Fn1712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, l, g, c, n, h, i, j, d, o, e, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c == 0 {
		e = g
		f = c
		goto a
	}
	if c != g&255 {
		e = g
		f = c
		goto a
	}
	n = 1
	h = k + n
	i = l + n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		e = j
		f = d
		goto a
	}
	o = 1
	if d == j&255 {
		h = h + o
		i = i + o
		goto b
	}
	e = j
	f = d
a:
	m.StepsLeft = b
	return f - e&255
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, l, g, c, n, h, i, j, d, o, e, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c == 0 {
		e = g
		f = c
		goto a
	}
	if c != g&255 {
		e = g
		f = c
		goto a
	}
	n = 1
	h = k + n
	i = l + n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		e = j
		f = d
		goto a
	}
	o = 1
	if d == j&255 {
		h = h + o
		i = i + o
		goto b
	}
	e = j
	f = d
a:
	m.StepsLeft = b
	return f - e&255
}
func Fn1717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[91])) = a
	return a
}
func Fn1719(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8511736, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1720(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1721(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1723(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1721(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1729(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	_ = h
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
	m.StepsLeft = a - 1
	c = Fn1727(m, l0+16)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	h = Fn2944(m, c, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn1736(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, d, a, e int32
	b = int32(*(*int16)(unsafe.Add(c, _consts[92])))
	if b != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, _consts[0])) = 28
	a = -1
a:
	if a == -1 {
		goto c
	}
	e = a
d:
	*(*int32)(unsafe.Add(c, _consts[93])) = e
	return 0
b:
	if -2 < b {
		goto e
	}
	switch b&255 + -1 {
	case 0:
		d = 200809
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	case 5, 6:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	}
e:
	d = b
f:
	a = d
	goto a
j:
	a = 0
	goto a
i:
	a = 1
	goto a
k:
	a = 2147483647
	goto a
h:
	a = 65536
	goto a
g:
	a = 131072
	goto a
c:
	e = 4096
	goto d
}
func Fn1740(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1741(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1742(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1741(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1743(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1741(m, l0, l1, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1750(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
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
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	e = Fn4841(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1780(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn1782(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, r, s, b, h, f, t, i, u, g int32
	var c, v, w, x, y, j, d, k, l, n, o, p, z, A, B int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.G0
	b = s - 64
	m.G0 = b
	m.StepsLeft = e - 1
	h = Fn6954(m, r, b)
	a = m.M
	e = m.StepsLeft
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		v = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = x
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
		y = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = y
		*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = p
		z = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(z)
		A = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(A)
		B = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(B)
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
		t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (t + -2) & 255
		if 5 < uint32(i) {
			g = f
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[94])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = u
			g = f
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[0])) = h
		g = -1
	}
	m.G0 = b + 64
	m.StepsLeft = e
	return g
}
func Fn1786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	m.StepsLeft = a - 1
	f = Fn1787(m, c, d, l1, int32(uint32(e)>>2)&1, l0+60)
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
func Fn1791(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[0])) = 52
	return a
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2725(m, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l2
}
func Fn1811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	c = b | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(c)
	return -1
}
func Fn1812(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return -1
}
func Fn1815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	m.StepsLeft = a
	return c
}
func Fn1816(m *base.Module, l0 int32) int32 {
	return -1
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if e == d {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn1826(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[95]))
	c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[96])))
	d = *(*int32)(unsafe.Add(a, uint32(b+c)))
	return d
}
func Fn1832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7236(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var d int64
	var e, f, b, c, h int32
	if l1 != 0 {
		d = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
		e = base.I32_wrap_i64(d)
		if uint32(l2|l1) < 65536 {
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
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7241(m, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1836(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7239(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1837(m *base.Module, l0 int32) {
	if l0 == 0 {
	} else {
		base.MemoryFill(m, l0, int32(0), int32(84))
	}
	return
}
func Fn1843(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	if l0 != 0 {
		c = 1
		d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if d != 0 {
			a = c
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
			if e != 0 {
				a = c
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
				a = base.B2i32(f != 0)
			}
		}
		return a
	}
	return 0
}
func Fn1844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+76))
		m.StepsLeft = a - 1
		d = Fn1842(m, l0, 0, c, l1)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a
	return 1
}
func Fn1845(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = (l0 + -48) & 255
	if 54 < uint32(a) {
		b = 0
	} else {
		c = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[97]))))
		b = c
	}
	return b & 255
}
func Fn1854(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l0 + -45
	if 81 < uint32(a) {
		b = 0
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[98])))
		b = c
	}
	return b
}
func Fn1861(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, d, c, e, n, h, f, i, v, o, p, q, w, x, r int32
	var s, t, y, z, u, A, B, j, k int32
	if l0 == 0 {
	} else {
		l = *(*int32)(unsafe.Add(b, uint32(l1)))
		if l == 0 {
		} else {
			g = l - l0
			d = 0
			c = l0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				e = d + 2
				if e < g {
					p = l0 + d
					q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
					if q == 37 {
						w = int32(*(*int8)(unsafe.Add(b, uint32(l0+e))))
						x = int32(*(*int8)(unsafe.Add(b, uint32(p+1))))
						m.StepsLeft = a - 1
						r = Fn1845(m, x)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						s = Fn1845(m, w)
						b = m.M
						a = m.StepsLeft
						t = r<<4 + s
						m.StepsLeft = a - 1
						y = Fn1854(m, t)
						b = m.M
						a = m.StepsLeft
						if y == 0 {
							z = 37
							*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(z)
							u = 1
							m.StepsLeft = a - 1
							A = Fn1846(m, r, u)
							b = m.M
							a = m.StepsLeft
							*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(A)
							m.StepsLeft = a - 1
							B = Fn1846(m, s, u)
							b = m.M
							a = m.StepsLeft
							*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(B)
							j = e
							k = c + 3
						} else {
							*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(t)
							j = e
							k = c + 1
						}
					} else {
						*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(q)
						j = d
						k = c + 1
					}
					d = j + 1
					c = k
					continue
				}
				break
				break
			}
			if g < d {
				n = d
			} else {
				n = g
			}
			h = n - d
			f = c
			i = l0 + d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if h == 0 {
					break
				}
				v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
				*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(v)
				o = 1
				h = h + -1
				f = f + o
				i = i + o
				continue
				break
			}
			*(*int32)(unsafe.Add(b, uint32(l1))) = f
		}
	}
	m.StepsLeft = a
	return
}
func Fn1863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, c int32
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
		if c != 48 {
			break
		}
		a = a + 1
		continue
		break
	}
	m.StepsLeft = b
	return a - base.B2i32(a == l1)
}
func Fn1874(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	c = l1
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 2 < uint32(a) {
	} else {
		d = a + 1
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(d)
		*(*uint8)(unsafe.Add(b, uint32(l0+a)+1)) = uint8(c)
	}
	return
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = Fn1883(m, l0, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if e != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(g))) = 0
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a
	return 0
}
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	m.StepsLeft = a - 1
	b = Fn1901(m, l0, l1, l2, l3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	d = Fn1882(m, l0, b, l2, l3)
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1887(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn1891(m, c, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 3
	m.StepsLeft = a
	return
}
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn1891(m, c, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	m.StepsLeft = a
	return
}
func Fn1904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn1905(m, b, l0, 2147483647, b, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1905(m, l0, l1, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1911(m, 0, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1913(m, l0, 3, l1, l2, l3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b int32
	if l1 == 0 {
		b = l0
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn1929(m, l0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = c
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn1933(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	m.StepsLeft = a - 1
	b = Fn5424(m, 1, 172)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = 0
	*(*uint8)(unsafe.Add(c, uint32(b)+168)) = uint8(e)
	m.StepsLeft = a
	return b
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1931(m, l0, l1, l2, l4)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1935(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	b = Fn1933(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1936(m, b, l0)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1936(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1925(m, l0, l1, 9206484)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1938(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f int32
	_, _ = b, d
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn1891(m, l0, 9206484)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn1891(m, l0+84, 9206484)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn1953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5415(m, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5424(m, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5417(m, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5421(m, l1, l2, l3, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1957(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5416(m, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1958(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn1959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn1960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn1961(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1963(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1960(m, 1, 16)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, e, f, g, h, c int32
	m.StepsLeft = a - 1
	b = Fn1960(m, 1, 20)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	e = Fn1966(m, l0, b, l1)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = b
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn1961(m, b)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn1970(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1960(m, 1, 12)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1975(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = b + -1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d+c<<2)))
		return e
	}
	return 0
}
func Fn1976(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1960(m, 1, 16)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1980(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, c int32
	m.StepsLeft = a - 1
	b = Fn1979(m, l0)
	d = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(l0)+12))
		if c == 0 {
		} else {
			base.MemoryFill(m, b, int32(0), c)
		}
	}
	m.StepsLeft = a
	return b
}
func Fn1981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c int32
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn1974(m, d, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		c = l1
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g + -1
a:
	c = 0
c:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn1984(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1960(m, 1, 12)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn1978(m, d, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if l1 == 0 {
		c = l0
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn1990(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1960(m, 1, 12)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, c int32
	m.StepsLeft = a - 1
	b = Fn1993(m, l0, l1)
	d = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(b+-4)))
		if c == 0 {
		} else {
			base.MemoryFill(m, b, int32(0), c)
		}
	}
	m.StepsLeft = a
	return b
}
func Fn1996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1+-4)))
	m.StepsLeft = a - 1
	e = Fn1987(m, c, c+4, d, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g + -1
	m.StepsLeft = a
	return 0
}
func Fn1998(m *base.Module, l0 int32) {
	a := m.M
	if l0 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	}
	return
}
func Fn2002(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = b + -1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		return d + e*c
	}
	return 0
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	if l0 != 0 {
		b = 12
		if uint32(b) < uint32(l2) {
			c = l2
		} else {
			c = b
		}
		m.StepsLeft = a - 1
		d = Fn1997(m, l0, l1, c)
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a
	return 3
}
func Fn2004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, f, b int32
	_ = c
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	c = Fn1999(m, l0, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l1 == 0 {
		b = l0
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1961(m, l0)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = e
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var C, c, b, o, p, D, E, f, F, q, G, H, r, I, J, g int32
	var K, h, L, N, s, O, t, u, P, v, Q, R, i, S, e, T int32
	var U, w, V, j, k, W, x, X, Y, y, Z, aa, z, l, A, ab int32
	var ac, ad, ae, B, n int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = C
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	B = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = B
c:
	m.StepsLeft = d
	return n
g:
	B = 15
	goto f
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(b) {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(D) < uint32(p) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(E+o))) = uint8(b)
b:
	c = c + 4
	goto d
a:
	goto g
h:
	if 2047 < uint32(b) {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(F) < uint32(f+2) {
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + q
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(H)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(r+I))) = uint8(J)
	goto b
i:
	if 65535 < uint32(b) {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(K) < uint32(g+3) {
		goto a
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + h
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(L+g))) = uint8(N)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + h
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 63
	u = 128
	P = int32(uint32(b)>>6)&t | u
	*(*uint8)(unsafe.Add(a, uint32(s+O))) = uint8(P)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + h
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = b&t | u
	*(*uint8)(unsafe.Add(a, uint32(v+Q))) = uint8(R)
	goto b
j:
	if 1114111 < uint32(b) {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(S) < uint32(i+4) {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + e
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(T+i))) = uint8(U)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 63
	k = 128
	W = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(a, uint32(w+V))) = uint8(W)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(a, uint32(x+X))) = uint8(Y)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + e
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = b&j | k
	*(*uint8)(unsafe.Add(a, uint32(y+Z))) = uint8(aa)
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		n = 1
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(l+A) <= uint32(ab)) {
		n = 15
		goto c
	}
	if l == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ac+A, z, l)
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + ae
	goto b
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 1
}
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 1
}
func Fn2036(m *base.Module, l0 int32) int32 {
	g := m.M
	var b, c, f, a, d, e int32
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
	f = int32(*(*uint16)(unsafe.Add(g, uint32(c+l0<<1+b))))
	a = f
a:
	d = a & 65535
	if 8835 < uint32(d) {
		goto e
	}
	e = d
f:
	return e & 65535
c:
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if 40865 <= uint32(l0) {
		goto g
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
g:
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
e:
	e = -1
	goto f
}
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, d, f, g, c, h, l, i, j int32
	e = 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto c
	}
	j = 0
d:
	m.StepsLeft = a
	return j
e:
	j = 15
	goto d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if 65535 < uint32(c) {
		goto f
	}
	if uint32(g+2) <= uint32(f) {
		h = c
		goto a
	}
g:
	goto e
a:
	m.StepsLeft = a - 1
	Fn2039(m, l0, e, h)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = l + 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	d = i
	goto b
f:
	if uint32(f) < uint32(g+4) {
		goto g
	}
	m.StepsLeft = a - 1
	Fn2039(m, l0, e, int32(uint32(c+-65536)>>10)|55296)
	b = m.M
	a = m.StepsLeft
	h = c&1023 | 56320
	goto a
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, d, f, g, c, h, l, i, j int32
	e = 0
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto c
	}
	j = 0
d:
	m.StepsLeft = a
	return j
e:
	j = 15
	goto d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if 65535 < uint32(c) {
		goto f
	}
	if uint32(g+2) <= uint32(f) {
		h = c
		goto a
	}
g:
	goto e
a:
	m.StepsLeft = a - 1
	Fn2039(m, l0, e, h)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = l + 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	d = i
	goto b
f:
	if uint32(f) < uint32(g+4) {
		goto g
	}
	m.StepsLeft = a - 1
	Fn2039(m, l0, e, int32(uint32(c+-65536)>>10)|55296)
	b = m.M
	a = m.StepsLeft
	h = c&1023 | 56320
	goto a
}
func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 1
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, u, k, e, l, v, n, o, w, p, f, g, x, q, h int32
	var r, y, s, z, b, c, t, i int32
	if 127 < uint32(l3) {
		goto d
	}
	b = l3
	c = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b)
	i = c
c:
	return base.I32_extend8_s(i)
b:
	i = 254
	goto c
d:
	if 2047 < uint32(l3) {
		goto e
	}
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(d+j) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	u = int32(uint32(l3)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
	b = l3&63 | -128
	c = j
	goto a
e:
	if 65535 < uint32(l3) {
		goto f
	}
	k = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(e+k) {
		goto b
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + l
	v = int32(uint32(l3)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + l
	o = 63
	w = int32(uint32(l3)>>6)&o | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	b = l3&o | -128
	c = k
	goto a
f:
	if !(uint32(l3) <= 1114111) {
		i = 255
		goto c
	}
	p = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+p) {
		goto b
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + g
	x = int32(uint32(l3)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + g
	h = 63
	r = 128
	y = int32(uint32(l3)>>12)&h | r
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + g
	z = int32(uint32(l3)>>6)&h | r
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(z)
	b = l3&h | -128
	c = p
	goto a
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -1
}
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -1
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = 1
	e = 254
	f = *(*int32)(unsafe.Add(c, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		b = e
		goto a
	}
	if 65536 <= uint32(l3) {
		goto b
	}
	g = l3
	h = 2
c:
	m.StepsLeft = a - 1
	Fn2086(m, d, l1, g)
	c = m.M
	a = m.StepsLeft
	b = h
a:
	m.StepsLeft = a
	return base.I32_extend8_s(b)
b:
	if uint32(l2) < uint32(f+4) {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn2086(m, d, l1, int32(uint32(l3+-65536)>>10)|55296)
	c = m.M
	a = m.StepsLeft
	g = l3&1023 | 56320
	h = 4
	goto c
}
func Fn2087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = 0
	e = 254
	f = *(*int32)(unsafe.Add(c, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		b = e
		goto a
	}
	if 65536 <= uint32(l3) {
		goto b
	}
	g = l3
	h = 2
c:
	m.StepsLeft = a - 1
	Fn2086(m, d, l1, g)
	c = m.M
	a = m.StepsLeft
	b = h
a:
	m.StepsLeft = a
	return base.I32_extend8_s(b)
b:
	if uint32(l2) < uint32(f+4) {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn2086(m, d, l1, int32(uint32(l3+-65536)>>10)|55296)
	c = m.M
	a = m.StepsLeft
	g = l3&1023 | 56320
	h = 4
	goto c
}
func Fn2091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	return -1
}
func Fn2104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var u, j, F, aT, G, H, I, J, aU, aV, K, aW, aX, aY, q, L int32
	var l, r, N, O, v, aZ, w, P, Q, a0, R, a1, a2, a3, S, T int32
	var a4, a5, U, V, W, X, Y, Z, aa, s, x, y, n, ab, b, c int32
	var h, e, k, g, a6, ac, ad, ae, a7, a8, a9, af, ag, ah, ai, z int32
	var aj, ak, al, am, ba, bb, bc, an, A, ao, ap, aq, ar, bd, be, bf int32
	var as, at, au, B, av, aw, ax, ay, bg, bh, bi, az, C, aA, aB, aC int32
	var aD, bj, bk, bl, aE, aF, aG, aH, bm, bn, bo, i, t, aI, aJ, aK int32
	var aL, aM, bp, aN, bq, br, bs, bt, aO, aP, D, bu, aQ, aR, aS, o int32
	var p, E, d int32
	u = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	F = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aT != F {
		goto g
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == G {
		E = F
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(I+J) <= uint32(aU) {
		goto p
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aV)
	d = 15
a:
	m.StepsLeft = f
	return d
b:
	d = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = 15
	goto a
e:
	d = E
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q == 0 {
		S = u
		T = u
		goto h
	}
	if uint32(j) < uint32(l2) {
		goto q
	}
	L = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	d = L
	goto a
p:
	K = I << 2
	if K == 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aW+J<<2, H, K)
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + aY
	goto g
i:
	s = W
	x = X
	y = Y
	n = Z
	ab = aa
j:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	switch x {
	case 0:
		goto s
	default:
	}
	i = s
	t = y
t:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint32(i) < uint32(l2) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aI = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	d = aI
	goto a
k:
	W = U
	X = 1
	Y = V
	Z = l
	aa = r
	goto i
v:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a5<<6 | v&63
	U = j + 1
	V = q + -1
	goto k
h:
	W = j
	X = 0
	Y = q
	Z = S
	aa = T
	goto i
q:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(l) {
		E = 15
		goto e
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if O == N {
		U = j
		V = q
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(v) < uint32(O) {
		goto w
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(v) <= uint32(aZ) {
		goto v
	}
w:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(w)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == w {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if !(uint32(Q+l) <= uint32(r)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = j
		a0 = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a0)
		d = 15
		goto a
	}
	R = Q << 2
	if R == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a1+l<<2, P, R)
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2 + a3
	S = l
	T = r
	goto h
d:
	s = o
	x = 1
	y = p
	n = c
	ab = h
	goto j
l:
	o = b + 1
	p = aS
	goto d
s:
	b = s
c:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint32(l2) <= uint32(b) {
		goto y
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) <= uint32(c) {
		goto f
	}
	e = b + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	g = k & 255
	if k < 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a6+c<<2))) = g
	b = e
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	E = 0
	goto e
z:
	if 4294967263 < uint32(k) {
		goto A
	}
	if 4294967233 < uint32(k) {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(h) < uint32(ad+c) {
		goto f
	}
	ae = ad << 2
	if ae == 0 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a7+c<<2, ac, ae)
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8 + a9
	b = e
	goto c
A:
	if 4294967279 < uint32(k) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g & 15
	if e != l2 {
		goto E
	}
	if g != 224 {
		goto F
	}
	ag = 160
	ah = 191
G:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ag)
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934606
	d = 14
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g & 31
	af = 1
	o = b + af
	p = af
	goto d
D:
	if 4294967284 < uint32(k) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g & 7
	if e != l2 {
		goto J
	}
	switch g + -240 {
	case 0:
		as = 191
		at = 144
		goto m
	default:
	case 4:
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 12884901902
	d = 14
	goto a
E:
	if g == 237 {
		goto M
	}
	if g == 224 {
		goto N
	}
	aS = 2
	goto l
F:
	if g != 237 {
		goto H
	}
	ag = 128
	ah = 159
	goto G
M:
	an = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if an < -96 {
		goto O
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == A {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ap+c) <= uint32(h) {
		goto P
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + aq
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aq)
	d = 15
	goto a
N:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 223 < uint32((ai+64)&255) {
		goto Q
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == z {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ak+c) <= uint32(h) {
		goto R
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + al
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(al)
	d = 15
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai & 63
	o = b + 2
	p = 1
	goto d
R:
	am = ak << 2
	if am == 0 {
		goto S
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ba+c<<2, aj, am)
S:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb + bc
	b = e
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an&31 | 832
	o = b + 2
	p = 1
	goto d
P:
	ar = ap << 2
	if ar == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bd+c<<2, ao, ar)
T:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be + bf
	b = e
	goto c
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(h) < uint32(aG+c) {
		goto f
	}
	aH = aG << 2
	if aH == 0 {
		goto U
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bm+c<<2, aF, aH)
U:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bn + bo
	b = e
	goto c
J:
	switch g + -240 {
	case 0:
		goto V
	default:
		aS = 3
		goto l
	case 4:
		goto W
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(at)
	goto L
K:
	as = 143
	at = 128
	goto m
n:
	aE = 2
	o = b + aE
	p = aE
	goto d
W:
	az = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if az < -112 {
		goto X
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(C)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == C {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aB+c) <= uint32(h) {
		goto Y
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + aC
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aC)
	d = 15
	goto a
V:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 207 < uint32((au+64)&255) {
		goto Z
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == B {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aw+c) <= uint32(h) {
		goto aa
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + ax
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ax)
	d = 15
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au & 63
	goto n
aa:
	ay = aw << 2
	if ay == 0 {
		goto ab
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bg+c<<2, av, ay)
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh + bi
	b = e
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az&15 | 256
	goto n
Y:
	aD = aB << 2
	if aD == 0 {
		goto ac
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bj+c<<2, aA, aD)
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bk + bl
	b = e
	goto c
o:
	s = aQ
	x = 0
	y = aR
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bu+n<<2))) = aO
	aQ = aP
	aR = D
	goto o
u:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if aJ < -64 {
		goto ae
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == aK {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aM+n) <= uint32(ab) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bp)
	d = 15
	goto a
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aO = bt<<6 | aJ&63
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aO
	aP = i + 1
	D = t + -1
	if D != 0 {
		i = aP
		t = D
		goto t
	}
	goto ad
af:
	aN = aM << 2
	if aN == 0 {
		goto ag
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bq+n<<2, aL, aN)
ag:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = br + bs
	aQ = i
	aR = t
	goto o
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 1
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 1
}
func Fn2111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn2112(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, R, k, l, n, o, S, T, p, U, V, W, q, X, Y int32
	var Z, r, s, e, f, t, aa, ab, g, ac, c, u, v, w, x, ad int32
	var y, z, A, B, ae, C, D, af, ag, ah, E, ai, F, G, H, I int32
	var aj, ak, J, al, am, an, K, h, L, N, O, P, Q, d int32
	i = 1
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if R != i {
		goto c
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == k {
		P = i
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n+o) <= uint32(S) {
		goto k
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(T)
a:
	d = 15
b:
	m.StepsLeft = b
	return d
e:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	d = Q
	goto b
f:
	d = 1
	goto b
d:
	d = P
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(X) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Z) <= uint32(Y) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	r = 1
	s = q + -1
m:
	e = r
	f = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch e {
	case 0:
		goto n
	default:
	}
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = f<<8 | ac
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto p
	}
	v = c + -56320
	if 1023 < uint32(v) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = u<<10 + v + -56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ad+w<<2))) = x
h:
	e = 0
	goto g
k:
	p = n << 2
	if p == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, U+o<<2, l, p)
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + W
	goto c
l:
	r = 0
	s = j
	goto m
i:
	O = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N + 1
	P = O
	goto d
j:
	L = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l2) <= uint32(L) {
		goto i
	}
	e = 1
	f = N
	goto g
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(t) < uint32(l2)) {
		d = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) <= uint32(aa) {
		goto a
	}
	h = t
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(K) {
		goto e
	}
	h = K
	goto j
p:
	if c&-2048 == 55296 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ai+E<<2))) = c
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == y {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(A+B) <= uint32(ae)) {
		C = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f + C
		goto a
	}
	D = A << 2
	if D == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, af+B<<2, z, D)
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag + ah
	goto o
t:
	F = 56320
	if c&F != F {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(H+I) <= uint32(aj)) {
		ak = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ak)
		goto a
	}
	J = H << 2
	if J == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, al+I<<2, G, J)
v:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am + an
	goto h
	goto i
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, R, k, l, n, o, S, T, p, U, V, W, q, X, Y int32
	var Z, r, s, e, f, t, aa, ab, g, ac, c, u, v, w, x, ad int32
	var y, z, A, B, ae, C, D, af, ag, ah, E, ai, F, G, H, I int32
	var aj, ak, J, al, am, an, K, h, L, N, O, P, Q, d int32
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if R != j {
		goto c
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == k {
		P = j
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n+o) <= uint32(S) {
		goto k
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(T)
a:
	d = 15
b:
	m.StepsLeft = b
	return d
e:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	d = Q
	goto b
f:
	d = 1
	goto b
d:
	d = P
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(X) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Z) <= uint32(Y) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	r = 1
	s = q + -1
m:
	e = r
	f = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch e {
	case 0:
		goto n
	default:
	}
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = ac<<8 + f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto p
	}
	v = c + -56320
	if 1023 < uint32(v) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = u<<10 + v + -56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ad+w<<2))) = x
h:
	e = 0
	goto g
k:
	p = n << 2
	if p == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, U+o<<2, l, p)
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + W
	goto c
l:
	r = 0
	s = i
	goto m
i:
	O = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N + 1
	P = O
	goto d
j:
	L = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l2) <= uint32(L) {
		goto i
	}
	e = 1
	f = N
	goto g
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(t) < uint32(l2)) {
		d = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) <= uint32(aa) {
		goto a
	}
	h = t
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(K) {
		goto e
	}
	h = K
	goto j
p:
	if c&-2048 == 55296 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ai+E<<2))) = c
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == y {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(A+B) <= uint32(ae)) {
		C = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f + C
		goto a
	}
	D = A << 2
	if D == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, af+B<<2, z, D)
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag + ah
	goto o
t:
	F = 56320
	if c&F != F {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(H+I) <= uint32(aj)) {
		ak = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ak)
		goto a
	}
	J = H << 2
	if J == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, al+I<<2, G, J)
v:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am + an
	goto h
	goto i
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 1
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	i := m.StepsLeft
	a := m.M
	var j, q, r, s, k, F, G, H, t, e, b, g, l, I, J, u int32
	var v, K, w, x, L, h, n, N, O, y, P, z, Q, c, R, o int32
	var f, A, S, B, C, T, d, D, E, p int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto i
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if r == q {
		c = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(k) < uint32(r) {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(F) < uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H<<6 | k&63
	c = j + -1
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = c
	f = R
j:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(l2) <= uint32(f) {
		goto k
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if A < -64 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
c:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(E)
e:
	p = 2097151
f:
	m.StepsLeft = i
	return p
g:
	p = D
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	D = 3145727
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	b = e & 255
	if -1 < e {
		D = b
		goto g
	}
	if 4294967263 < uint32(e) {
		goto m
	}
	if uint32(e) < 4294967234 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 31
	c = 1
	goto b
m:
	if 4294967279 < uint32(e) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 15
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != l2 {
		goto o
	}
	l = 2
	if b == 237 {
		goto p
	}
	if b != 224 {
		d = l
		goto a
	}
	I = 49056
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(I)
	d = l
	goto a
d:
	c = 2
	goto b
n:
	if 4294967284 < uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 7
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != l2 {
		goto q
	}
	n = 3
	switch b + -240 {
	case 0:
		goto r
	default:
		d = n
		goto a
	case 4:
		goto s
	}
o:
	if b == 237 {
		goto t
	}
	if b != 224 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((u+64)&255) < 224 {
		goto c
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + v
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K<<6 | u&63
	c = v
	goto b
p:
	J = 40832
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(J)
	d = l
	goto a
t:
	w = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if -97 < w {
		goto c
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + x
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L<<6 | w&31
	c = x
	goto b
q:
	switch b + -240 {
	case 0:
		goto u
	default:
		c = 3
		goto b
	case 4:
		goto v
	}
s:
	O = 36736
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(O)
	d = n
	goto a
r:
	N = 49040
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(N)
	d = n
	goto a
v:
	z = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -113 < z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q<<6 | z&15
	goto d
u:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((y+64)&255) < 208 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = P<<6 | y&63
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	d = o
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = T
	goto f
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S<<6 | A&63
	B = f + 1
	C = o + -1
	if C != 0 {
		o = C
		f = B
		goto j
	}
	goto h
	goto h
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2097151
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2097151
}
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn2157(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var i, j, w, k, l, n, d, e, f, o, p, g, x, b, q, r int32
	var s, t, u, v, h int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 0
	l = w
	n = i
g:
	d = k
	e = l
	f = n
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch d {
	case 0:
		goto h
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b = f<<8 | x
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto i
	}
	r = b + -56320
	if 1023 < uint32(r) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	s = q<<10 + r + -56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	h = s
b:
	m.StepsLeft = c
	return h
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = i
	n = j + -1
	goto g
k:
	d = 1
	f = p
	goto a
l:
	d = 0
	e = u
	goto a
c:
	h = v
	goto b
d:
	v = 3145727
	goto c
h:
	o = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(o) < uint32(l2) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p + 1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(u) < uint32(l2) {
		goto l
	}
	goto d
e:
	h = 2097151
	goto b
i:
	if b&-2048 != 55296 {
		v = b
		goto c
	}
	t = 56320
	if b&t != t {
		goto m
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f + 1
	goto e
}
func Fn2178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var i, j, w, k, l, n, d, e, f, o, p, g, x, b, q, r int32
	var s, t, u, v, h int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 0
	l = w
	n = i
g:
	d = k
	e = l
	f = n
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch d {
	case 0:
		goto h
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b = x<<8 + f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto i
	}
	r = b + -56320
	if 1023 < uint32(r) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	s = q<<10 + r + -56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	h = s
b:
	m.StepsLeft = c
	return h
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = i
	n = j + -1
	goto g
k:
	d = 1
	f = p
	goto a
l:
	d = 0
	e = u
	goto a
c:
	h = v
	goto b
d:
	v = 3145727
	goto c
h:
	o = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(o) < uint32(l2) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p + 1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(u) < uint32(l2) {
		goto l
	}
	goto d
e:
	h = 2097151
	goto b
i:
	if b&-2048 != 55296 {
		v = b
		goto c
	}
	t = 56320
	if b&t != t {
		goto m
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f + 1
	goto e
}
func Fn2183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2097151
}
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		d = c | 63232
	} else {
		d = c
	}
	return d
}
func Fn2198(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	return
}
func Fn2200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2201(m, l0, l1, l2, l3, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2205(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, g, h, d, i, j, e, c, a, k int32
	if 1114110 < uint32(l0) {
		c = 9370640
		goto b
	}
	if 205743 < uint32(l0) {
		goto d
	}
	if 83526 < uint32(l0) {
		goto e
	}
	if 57344 < uint32(l0) {
		goto f
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[103]))))
	a = f<<2 + 9370640
c:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	return k<<3 + 9953488
b:
	a = c
	goto c
a:
	c = 9370640
	goto b
d:
	if uint32(l0) < 917505 {
		goto a
	}
	if 983040 < uint32(l0) {
		goto g
	}
	if 917999 < uint32(l0) {
		goto h
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[104]))))
	a = j<<2 + 9370640
	goto c
e:
	if uint32(l0) < 90368 {
		goto a
	}
	if 101640 < uint32(l0) {
		goto i
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[105]))))
	a = h<<2 + 9370640
	goto c
f:
	if uint32(l0) < 63743 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[106]))))
	a = g<<2 + 9370640
	goto c
i:
	if uint32(l0) < 110576 {
		goto a
	}
	d = 2
	i = *(*int32)(unsafe.Add(b, uint32(l0<<(uint(d)%32))+uint32(_consts[107])))
	a = i<<(uint(d)%32) + 9370640
	goto c
g:
	if uint32(l0) < 1048573 {
		goto a
	}
	e = 9370864
	if uint32(l0) < 1048577 {
		c = e
		goto b
	}
	if uint32(l0) < 1114109 {
		goto a
	}
	if l0 != 1114110 {
		c = e
		goto b
	}
	goto a
h:
	if l0 != 983040 {
		goto a
	}
	c = 9370864
	goto b
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	b := m.M
	var a, d, f, g, e int32
	var h, i int64
	a = l1
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(a) <= uint32(l0) {
			break
		}
		d = a + -8
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a+-4))))
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
		if uint32(f) <= uint32(g) {
			a = d
			continue
		}
		h = *(*int64)(unsafe.Add(b, uint32(a)))
		i = *(*int64)(unsafe.Add(b, uint32(d)))
		*(*int64)(unsafe.Add(b, uint32(a))) = i
		*(*int64)(unsafe.Add(b, uint32(d))) = h
		if uint32(a) < uint32(l1) {
			e = a + 8
		} else {
			e = d
		}
		a = e
		continue
		break
	}
	m.StepsLeft = c
	return
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2201(m, l0, l1, l2, l3, 17)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2215(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, d, k, l, e, c, b, f, n, g int32
	if 1114110 < uint32(l0) {
		c = 9370640
		goto b
	}
	if 205743 < uint32(l0) {
		goto d
	}
	if 83526 < uint32(l0) {
		goto e
	}
	if 57344 < uint32(l0) {
		goto f
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[103]))))
	b = h<<2 + 9370640
c:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if f != 0 {
		goto g
	}
	g = 2
h:
	return g & 255
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108]))))
	g = n
	goto h
b:
	b = c
	goto c
a:
	c = 9370640
	goto b
d:
	if uint32(l0) < 917505 {
		goto a
	}
	if 983040 < uint32(l0) {
		goto i
	}
	if 917999 < uint32(l0) {
		goto j
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[104]))))
	b = l<<2 + 9370640
	goto c
e:
	if uint32(l0) < 90368 {
		goto a
	}
	if 101640 < uint32(l0) {
		goto k
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[105]))))
	b = j<<2 + 9370640
	goto c
f:
	if uint32(l0) < 63743 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[106]))))
	b = i<<2 + 9370640
	goto c
k:
	if uint32(l0) < 110576 {
		goto a
	}
	d = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0<<(uint(d)%32))+uint32(_consts[107])))
	b = k<<(uint(d)%32) + 9370640
	goto c
i:
	if uint32(l0) < 1048573 {
		goto a
	}
	e = 9370864
	if uint32(l0) < 1048577 {
		c = e
		goto b
	}
	if uint32(l0) < 1114109 {
		goto a
	}
	if l0 != 1114110 {
		c = e
		goto b
	}
	goto a
j:
	if l0 != 983040 {
		goto a
	}
	c = 9370864
	goto b
}
func Fn2217(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, g, h, d, i, j, e, c, a, k int32
	if 1114110 < uint32(l0) {
		c = 9370640
		goto b
	}
	if 205743 < uint32(l0) {
		goto d
	}
	if 83526 < uint32(l0) {
		goto e
	}
	if 57344 < uint32(l0) {
		goto f
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[103]))))
	a = f<<2 + 9370640
c:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(a)+2)))
	return k<<2 + 10022480
b:
	a = c
	goto c
a:
	c = 9370640
	goto b
d:
	if uint32(l0) < 917505 {
		goto a
	}
	if 983040 < uint32(l0) {
		goto g
	}
	if 917999 < uint32(l0) {
		goto h
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[104]))))
	a = j<<2 + 9370640
	goto c
e:
	if uint32(l0) < 90368 {
		goto a
	}
	if 101640 < uint32(l0) {
		goto i
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[105]))))
	a = h<<2 + 9370640
	goto c
f:
	if uint32(l0) < 63743 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[106]))))
	a = g<<2 + 9370640
	goto c
i:
	if uint32(l0) < 110576 {
		goto a
	}
	d = 2
	i = *(*int32)(unsafe.Add(b, uint32(l0<<(uint(d)%32))+uint32(_consts[107])))
	a = i<<(uint(d)%32) + 9370640
	goto c
g:
	if uint32(l0) < 1048573 {
		goto a
	}
	e = 9370864
	if uint32(l0) < 1048577 {
		c = e
		goto b
	}
	if uint32(l0) < 1114109 {
		goto a
	}
	if l0 != 1114110 {
		c = e
		goto b
	}
	goto a
h:
	if l0 != 983040 {
		goto a
	}
	c = 9370864
	goto b
}
func Fn2218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b == 0 {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		return c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	return d<<2 + 10038176
}
func Fn2227(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1958(m, 40)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2228(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	if l0 != 0 {
		m.StepsLeft = a - 1
		b = Fn2196(m, l0, 0)
		a = m.StepsLeft
		c = m.ExcPending
		if c != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return b
	}
	m.StepsLeft = a
	return 3
}
func Fn2229(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	return
}
func Fn2230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, f, b int32
	_ = c
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	c = Fn2199(m, l0, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l1 == 0 {
		b = l0
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1961(m, l0)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = e
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn2232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2233(m, l0, l1, l2, l3, l4, l5, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2233(m, l0, l1, l2, l3, l4, l5, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2237(m, l0, l1, l2, l3, l4, l5, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b int32
	if l3 != 0 {
		b = l3
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn2223(m, l0, l1, 565, l2)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = c
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, g, k, l, h, n, o, p, q, r, s, e, f, i, t int32
	var u, c int32
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	if l2&4 == 0 {
		goto e
	}
	if uint32(l1) < 5 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 45 {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 45 {
		goto d
	}
	c = g
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 0
	goto a
b:
	e = l0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = base.B2i32(uint32(l0+l1<<2) <= uint32(e))
	if uint32(l0+l1<<2) <= uint32(e) {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + 4
	if i == 46 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn2215(m, i)
	a = m.M
	b = m.StepsLeft
	switch t + -1 {
	case 0:
		goto i
	default:
		c = f
		goto a
	case 4:
		goto c
	}
e:
	if uint32(l1) < 4 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p|32 != 120 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q|32 != 110 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 45 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != 45 {
		goto b
	}
	goto g
d:
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 45 {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+-4)))
	if o == 45 {
		c = h
		goto a
	}
	goto b
f:
	if l1 == 0 {
		goto b
	}
	goto d
c:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = u
	goto h
i:
	if l2&32 != 0 {
		c = f
		goto a
	}
	goto c
	goto c
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2242(m, l0, l1, l2, l3, l4, l5, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	b = Fn1995(m, l1, d, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(c, uint32(l0))) = b
	}
	m.StepsLeft = a
	return b
}
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f int32
	_ = d
	b = 0
	m.StepsLeft = a - 1
	d = Fn2259(m, l0, b, l1, l2, l3, b, 1)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a
	return f
}
func Fn2261(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	Fn2282(m, l0)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	e = Fn1996(m, d, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2264(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	e = Fn2249(m, l0+52, d, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+64)) = uint8(g)
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	e = Fn2277(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn2272(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	m.StepsLeft = a - 1
	Fn2290(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 5
	m.StepsLeft = a
	return
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a - 1
	d = Fn2278(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn2287(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, a int32
	b = 1
	c = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	if c == 0 {
		a = b
	} else {
		if c == 5 {
			a = b
		} else {
			e = *(*int32)(unsafe.Add(d, uint32(l0)+8))
			a = base.B2i32(e == 7)
		}
	}
	return a
}
func Fn2290(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1 < uint32(c+-1) {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2249(m, l0+4, l1, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2289(m, l0, l1, l2, l3, 12)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2297(m, 0, l0, l1, l2, l3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2297(m, l0, l1, l2, l3, l4)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2309(m, l0, l1, l2, l3, l4)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2312(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a - 1
	d = Fn2303(m, c, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn2315(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2261(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if d != b {
		c = b
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		c = 4
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	return 0
}
func Fn2334(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn270(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		c = 4
	} else {
		c = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	return 0
}
func Fn2346(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a - 1
	Fn5416(m, l0)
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
func Fn2351(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2352(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2353(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2352(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2356(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2357(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2358(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2357(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2359(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2360(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2361(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1829(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2362(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2363(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2363(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2366(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2367(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2368(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 2, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 2, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2370(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 3, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2371(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 3, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2372(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1829(m, l0, l1, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2373(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 4, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2374(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1830(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2375(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 5, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2376(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 5, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2377(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1827(m, l0, l1, 5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2378(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 6, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2379(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 6, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2380(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1829(m, l0, l1, 6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2381(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 7, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2382(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 7, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2383(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1829(m, l0, l1, 7)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2391(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2392(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2393(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	f = Fn2394(m, e+-8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn2395(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2396(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1827(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2397(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1829(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2398(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1829(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2399(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 3, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2400(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1825(m, l0, l1, 3, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2406(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2392(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2407(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	f = Fn2394(m, e+-8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn2409(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+-4)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+-8)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
func Fn2412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b int32
	m.StepsLeft = a - 1
	c = Fn2307(m, l0, l1)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == -1 {
		b = -1
	} else {
		b = 0
	}
	m.StepsLeft = a
	return b
}
func Fn2413(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b int32
	m.StepsLeft = a - 1
	c = Fn2308(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == -1 {
		b = -1
	} else {
		b = 0
	}
	m.StepsLeft = a
	return b
}
func Fn2415(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2408(m, l0, 9206508)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn2416(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2408(m, l0, 10110928)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn2417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11247028)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return -1
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return -1
}
func Fn2441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int64)(unsafe.Add(a, _consts[110])) = 0
	return 0
}
func Fn2445(m *base.Module, l0 int32, l1 int32) int32 {
	return -1
}
func Fn2448(m *base.Module, l0 int32, l1 int32) int32 {
	return -1
}
func Fn2472(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[11]))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = e
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2478(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	Fn2477(m)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a
	return d
}
func Fn2479(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	Fn2477(m)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a
	return d
}
func Fn2484(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	var d int64
	m.StepsLeft = a - 1
	Fn2477(m)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int64)(unsafe.Add(b, _consts[113]))
	m.StepsLeft = a
	return d
}
func Fn2494(m *base.Module) {
	a := m.M
	var c, b, d int32
	_ = c
	c = 11257200
	b = 0
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = 8
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	*(*int64)(unsafe.Add(a, _consts[118])) = 0
	return
}
func Fn2495(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn135(m, 11257200)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2496(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn134(m, l0+168)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2499(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, c, d)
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
func Fn2507(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2508(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2509(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2508(m, l0, l1, 9)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2511(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2508(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2512(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2508(m, l0, l1, 5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2513(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2508(m, l0, l1, 6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2514(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2508(m, l0, l1, 7)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2516(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2508(m, l0, l1, 8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2519(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2518(m, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2547(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2548(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2550(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2548(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2556(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn5095(m, 11247760)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[119])) = 0
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b = Fn2558(m, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if b != -1 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2568(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2569(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2570(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2569(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2576(m *base.Module, l0 int32) int32 {
	var b, a int32
	b = l0 + -48
	if uint32(b) <= 9 {
		a = b
	} else {
		if 5 < uint32(l0+-65) {
			a = l0 + -87
		} else {
			a = l0 + -55
		}
	}
	return base.I32_extend8_s(a)
}
func Fn2606(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2607(m, 0, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2608(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2607(m, 1, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2633(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f int32
	m.StepsLeft = a - 1
	Fn751(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2476(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2491(m, l0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1057(m, l0)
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
func Fn2643(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	e = Fn2804(m)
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
}
func Fn2677(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = int32(*(*uint16)(unsafe.Add(b, _consts[120])))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = e & 1
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2678(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = int32(*(*int16)(unsafe.Add(b, _consts[120])))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = e
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2682(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[121]))
	m.StepsLeft = a - 1
	Fn137(m, c, 852)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2704(m, l0, l1, l2, l3, l4, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2704(m, l0, l1, l2, l3, l4, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2693(m, l0, l1, l2, l3, l4, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2698(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[122]))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	}
	c = *(*int32)(unsafe.Add(a, _consts[123]))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	}
	return 0
}
func Fn2699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn176(m, 10146464, l1, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn177(m, l1, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c int64
	var b int32
	c = 0
	*(*int64)(unsafe.Add(a, _consts[124])) = c
	b = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	*(*int64)(unsafe.Add(a, _consts[126])) = c
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	return b
}
func Fn2709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6840(m, 8453840, 8192, 8503723, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn2710(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2708(m, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2710(m, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2713(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2715(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5251(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	d = Fn7176(m, l0, 1, l1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l1
}
func Fn2717(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, _consts[129])) = 1389
	m.StepsLeft = a - 1
	Fn5251(m, 11248444)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, 11248488)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, 11248532)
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
func Fn2718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	d = Fn7176(m, l0, 1, l1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l1
}
func Fn2722(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2723(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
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
func Fn2724(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	_ = b
	b = 32
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = c&-16 | l0&15
	return
}
func Fn2732(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[132]))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, _consts[133]))
		return c
	}
	return 0
}
func Fn2735(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2736(m, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + -1
}
func Fn2737(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[132]))
	if c == 0 {
		goto a
	}
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn2736(m, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[132]))
	if f != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn2738(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2736(m, 16)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + -1
}
func Fn2739(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, _consts[132]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn2736(m, 17)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn2742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e int32
	var f int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b & c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e&c | b&1
	return 0
}
func Fn2749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, s, c, i, g, d, t, e, F, G, H, I, J, K, L, N int32
	var f, O, u, j, P, v, k, Q, w, l, R, x, n, S, y, o int32
	var T, z, A, U, p, B, V, C, D, h, W, q, X, Y, r, Z int32
	_ = E
	E = 11248444
	s = 0
	c = 5381
	i = s
	g = s
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	t = l1 + g
	if uint32(t) < 8 {
		goto i
	}
	e = 33
	F = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+F)*e+G)*e+H)*e+I)*e+J)*e+K)*e+L)*e + N
	i = i + 8
	g = g + -8
	goto h
j:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return Z
k:
	if r != 0 {
		goto j
	}
	m.StepsLeft = b
	return 0
i:
	f = l0 - g
	switch t {
	default:
		p = c
	case 1:
		goto l
	case 2:
		y = c
		o = f
		goto b
	case 3:
		goto m
	case 4:
		w = c
		l = f
		goto c
	case 5:
		goto n
	case 6:
		u = c
		j = f
		goto d
	case 7:
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, _consts[134]))
	V = *(*int32)(unsafe.Add(a, _consts[135]))
	C = B + (V|p)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != -1 {
		goto r
	}
	r = 0
s:
	goto k
e:
	U = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	p = z*33 + U
	goto p
b:
	T = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	z = y*33 + T
	A = o + 1
	goto e
f:
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = x*33 + S
	o = n + 1
	goto b
c:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	x = w*33 + R
	n = l + 1
	goto f
g:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	w = v*33 + Q
	l = k + 1
	goto c
d:
	P = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	v = u*33 + P
	k = j + 1
	goto g
o:
	O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	u = c*33 + O
	j = l0 - g + 1
	goto d
l:
	z = c
	A = f
	goto e
m:
	x = c
	n = f
	goto f
n:
	v = c
	k = f
	goto g
r:
	h = B + D
	W = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if W != p|-2147483648 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X != l1 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn7207(m, q+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		r = h
		goto s
	}
a:
	C = h + 12
	goto q
}
func Fn2753(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	_ = b
	b = 32
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = c&-2 | base.B2i32(l0 != 0)
	return
}
func Fn2754(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[136]))
	if a != 0 {
		b = a + 16
	} else {
		b = 0
	}
	return b
}
func Fn2755(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[137]))
	return a
}
func Fn2763(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	e = Fn2740(m, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn2764(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, _consts[132]))
		if f != 0 {
			m.StepsLeft = a - 1
			g = Fn99(m, 11248408)
			b = m.M
			a = m.StepsLeft
			c = g
		} else {
			c = 0
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn2767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	_ = g
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = f + 1
	}
	m.StepsLeft = a - 1
	g = Fn3492(m, l1, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2772(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		m.StepsLeft = a - 1
		Fn2697(m, 0)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2776(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2777(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11249048)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2778(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2790(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[138]))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[138])) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2791(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn2788(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2789(m)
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
func Fn2792(m *base.Module) {
	b := m.M
	var a int64
	a = 0
	*(*int64)(unsafe.Add(b, _consts[139])) = a
	*(*int64)(unsafe.Add(b, _consts[140])) = a
	*(*int64)(unsafe.Add(b, _consts[141])) = a
	return
}
func Fn2799(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)))
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a - 1
	e = Fn2800(m, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if e != -1 {
		b = b + 16
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn2804(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[142]))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, _consts[140]))
		m.StepsLeft = a - 1
		m.T0[c].(func(*base.Module, int32))(m, d)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return -1
}
func Fn2809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn2811(m, l0, l1, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2818(m, l0, l1, l2, l3, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2813(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2810(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2821(m, l0, l1, l2, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	return a
}
func Fn2828(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn2826(m, b, 8447549, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn2840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, j, k, g, h, l, i, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e&4 == 0 {
		goto a
	}
	if e&16 != 0 {
		d = 0
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn7160(m, f)
	b = m.M
	a = m.StepsLeft
	g = j
d:
	m.StepsLeft = a - 1
	h = Fn6930(m, g, c+32)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h != 0 {
		goto e
	}
	i = 4
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l&-5 | i
	d = h
b:
	if d != 0 {
		goto g
	}
	base.MemoryCopy(m, l1, c+32, int32(144))
g:
	m.StepsLeft = a
	return d
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = k
	goto d
e:
	i = 0
	goto f
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, f, b int32
	if l3&1024 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2813(m, l1)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		b = 0
		goto c
	}
b:
	m.StepsLeft = a - 1
	e = Fn2843(m, l1, l2, l4, l3)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = e
c:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn2853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	d = Fn6921(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn6946(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	return 0
}
func Fn2855(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[143]))
	return a
}
func Fn2857(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, c+8)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
a:
	m.StepsLeft = a - 1
	Fn2971(m, c)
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
}
func Fn2858(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn2894(m, l0, l1, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2894(m, l0, l1, l2, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, k, c, f, l, n, g, h, o, p, i, q, r int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 4 {
		c = d
		goto b
	}
	e = 4
	m.StepsLeft = a - 1
	j = Fn5150(m, l1+16, e, 8477836, e)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = k
b:
	if c != 3 {
		g = c
		goto c
	}
	f = 3
	m.StepsLeft = a - 1
	l = Fn5150(m, l1+16, f, 8421599, f)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	g = n
c:
	if g != 2 {
		goto d
	}
	h = 2
	m.StepsLeft = a - 1
	o = Fn5150(m, l1+16, h, 8456007, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	p = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	i = base.B2i32(p != 0)
e:
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5342(m, 8192, 8503316, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
f:
	m.StepsLeft = a - 1
	r = Fn189(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l3+l2))) = uint8(r)
	m.StepsLeft = a
	return 0
a:
	i = 1
	goto e
g:
	m.StepsLeft = a
	return 0
}
func Fn2909(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2933(m, l0, 9, 2, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return base.B2i32(b == 0)
}
func Fn2910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	m.StepsLeft = a - 1
	b = Fn2944(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2909(m, l0)
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return d & base.B2i32(b == 0)
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2911(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[144]))
	return a
}
func Fn2912(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[145]))
	return a
}
func Fn2913(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[146]))
	return a
}
func Fn2914(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[147]))
	if a != 0 {
		b = a
	} else {
		b = 11249224
	}
	return b
}
func Fn2915(m *base.Module) int32 {
	return 11249224
}
func Fn2917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = l0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+56)))
	d = c | 16
	*(*uint16)(unsafe.Add(a, uint32(l1)+56)) = uint16(d)
	return b
}
func Fn2920(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn134(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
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
func Fn2921(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2924(m, l0, l1|32)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return base.B2i32(c == l1)
}
func Fn2943(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	return a
}
func Fn2945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	if l1 != 0 {
		b = 2
	} else {
		b = 1
	}
	m.StepsLeft = a - 1
	c = Fn2933(m, l0, 14, b, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn2952(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	d = Fn2924(m, c, 11)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[148])) = d
	m.StepsLeft = a
	return
}
func Fn2953(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	d = Fn2924(m, c, 11)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[148])) = d
	m.StepsLeft = a
	return
}
func Fn2954(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	Fn5251(m, 11249224)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, 11164924)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, 11164880)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2957(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B, C int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if w != 0 {
		goto c
	}
	v = l0 - l0
d:
	m.StepsLeft = a - 1
	B = Fn5249(m, 11249224, l0, v)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = a
	return B
b:
	v = d - l0
	goto d
a:
	l = c + -5
	n = c + -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto f
	}
	s = p
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto g
	}
	d = u
	goto b
c:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn2960(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[147]))
	if c != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn2959(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[147]))
	d = f
a:
	m.StepsLeft = a - 1
	g = Fn5247(m, d, l0)
	b = m.M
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
func Fn2968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b int32
	m.StepsLeft = a - 1
	c = Fn2930(m, l0, l1, 4097)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 4097 {
		b = l1
	} else {
		b = 0
	}
	m.StepsLeft = a
	return b
}
func Fn2972(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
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
}
func Fn2974(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5424(m, 1, 24)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 16
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, _consts[149]))
	if f != 0 {
	} else {
		*(*int32)(unsafe.Add(b, _consts[149])) = 28034768
	}
	m.StepsLeft = a - 1
	g = Fn7213(m, d+c, e+c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
}
func Fn2980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = 16
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, _consts[149]))
	if f != 0 {
	} else {
		*(*int32)(unsafe.Add(b, _consts[149])) = 28034768
	}
	m.StepsLeft = a - 1
	g = Fn7213(m, d+c, e+c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
}
func Fn2986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn2993(m *base.Module, l0 int32) {
	return
}
func Fn2994(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn136(m, 11249468, 1428)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2995(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2996(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn137(m, 11249468, 1429)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11249468)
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
func Fn2997(m *base.Module, l0 int32) {
	return
}
func Fn2999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i int32
	_ = f
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[150]))
	*(*int32)(unsafe.Add(b, _consts[150])) = c + l1
	d = 8488539
	g = int32(*(*uint8)(unsafe.Add(b, _consts[151])))
	if g != 0 {
	} else {
		e = 11249272
		m.StepsLeft = a - 1
		h = Fn7221(m, l0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2984(m, e, l0, h)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		i = Fn7221(m, d)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2984(m, e, d, i)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2984(m, 11249272, 11249460, 4)
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return c
}
func Fn3000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i int32
	_ = f
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[152]))
	*(*int32)(unsafe.Add(b, _consts[152])) = c + l1
	d = 8488574
	g = int32(*(*uint8)(unsafe.Add(b, _consts[151])))
	if g != 0 {
	} else {
		e = 11249272
		m.StepsLeft = a - 1
		h = Fn7221(m, l0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2984(m, e, l0, h)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		i = Fn7221(m, d)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2984(m, e, d, i)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2984(m, 11249272, 11249464, 4)
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return c
}
func Fn3001(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[152]))
	return a << 2
}
func Fn3003(m *base.Module) {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[153]))
	if a == 0 {
	} else {
		b = *(*int32)(unsafe.Add(c, _consts[154]))
		if b == 0 {
		} else {
			base.MemoryFill(m, a, int32(0), b)
		}
	}
	return
}
func Fn3004(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, c, n, h, d, o, i, j, k, e, p, f, g int32
	l = 11249468
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return c + 8
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if d == 0 {
		f = h
		g = d
		goto a
	}
	if d != h&255 {
		f = h
		g = d
		goto a
	}
	o = 1
	i = n + o
	j = l0 + o
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if e == 0 {
		f = k
		g = e
		goto a
	}
	p = 1
	if e == k&255 {
		i = i + p
		j = j + p
		goto e
	}
	f = k
	g = e
a:
	if g-f&255 != 0 {
		l = c
		goto c
	}
	goto b
	goto b
}
func Fn3006(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module, int32))(m, l1)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3011(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+60))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module, int32))(m, l1)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	return b - c
}
func Fn3021(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module, int32))(m, l1)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3023(m *base.Module, l0 int32) int32 {
	var a, b int32
	if l0 == 14 {
		a = 1436
	} else {
		a = 0
	}
	if l0 == 13 {
		b = 1435
	} else {
		b = a
	}
	return b
}
func Fn3030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn3031(m, l0, l1, l2, l3, l4, int32(uint32(c&8388608)>>23))
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3041(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a + 200
}
func Fn3042(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8500235, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3044(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	b = Fn5401(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(224))
	m.StepsLeft = a - 1
	Fn3215(m, b, l0)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3045(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8500235, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn3055(m *base.Module, l0 int32) int32 {
	var a, b int32
	if l0&4 != 0 {
		a = 8480924
	} else {
		a = 8502116
	}
	if l0&1 != 0 {
		b = 8514846
	} else {
		b = a
	}
	return b
}
func Fn3058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3065(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, e, q, i, r, j, s, f, t, g, u, k, v, l int32
	var w, n, x, d, o int32
	h = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if p&1 == h {
		o = h
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	i = *(*int32)(unsafe.Add(a, uint32(q)+260))
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e != r {
		goto a
	}
	j = 16
	m.StepsLeft = b - 1
	s = Fn5150(m, c+j, e, i+j, e)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if t&2 != 0 {
		n = f
		goto c
	}
	d = f
b:
	o = d
d:
	m.StepsLeft = b
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = x
	goto b
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	k = *(*int32)(unsafe.Add(a, uint32(u)+256))
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if g != v {
		d = c
		goto b
	}
	l = 16
	m.StepsLeft = b - 1
	w = Fn5150(m, c+l, g, k+l, g)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		d = c
		goto b
	}
	n = l0
	goto c
}
func Fn3069(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn3068(m, f, h, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3079(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if c&2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto a
	}
	return 2
}
func Fn3105(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[155])))
	if c != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn393(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3107(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5251(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5411(m, e)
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
func Fn3108(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3120(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8566649, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3127(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5408(m, b)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3128(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if e&64 == b {
		d = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)+20))
		d = l0 + f<<4 + 44
	}
	return d
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d, e int32
	c = m.G0
	b = c - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn3162(m, l0, l1, l2, b+12)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn3168(m *base.Module, l0 int32, l1 int32) int32 {
	return 1
}
func Fn3170(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d&64 != 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	return b
}
func Fn3173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(e)+100))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[d].(func(*base.Module, int32, int32) int32)(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	h = Fn3172(m, c, l1)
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
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	_ = c
	if l1 != 0 {
		m.StepsLeft = a - 1
		c = Fn5250(m, l0, int32(uint32(l2)>>3))
		b = m.M
		a = m.StepsLeft
		d = m.ExcPending
		if d != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
}
func Fn3178(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5199(m, 11253576, 8, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3180(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11253576)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3181(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8510210, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3197(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-24)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+-24)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn3199(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	e = Fn361(m, l1, l0+16)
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
}
func Fn3203(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = l0 + -8
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3175(m, d, c, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
}
func Fn3207(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	b = l0 + -48
	m.StepsLeft = a - 1
	Fn3177(m, b, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
func Fn3209(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, e, f, h, j, k, l, n, d, g, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(b, _consts[156]))
	e = i + c*12
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if 4294967293 < uint32(f+-1) {
	} else {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(f)+10)))
		if h == 255 {
		} else {
			j = h + -1
			*(*uint8)(unsafe.Add(b, uint32(f)+10)) = uint8(j)
		}
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if k == c {
	} else {
		m.StepsLeft = a - 1
		Fn5219(m, c)
		b = m.M
		a = m.StepsLeft
	}
	l = *(*int32)(unsafe.Add(b, _consts[157]))
	if c != l+-1 {
	} else {
		n = *(*int32)(unsafe.Add(b, _consts[156]))
		d = c
		g = c*12 + n + -12
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				break
			}
			o = *(*int32)(unsafe.Add(b, uint32(g)))
			if o != 0 {
				break
			}
			d = d + -1
			g = g + -12
			continue
			break
		}
		*(*int32)(unsafe.Add(b, _consts[157])) = d
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3210(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, d, t, u, e, c, i, v, o, g, j, w, x, h, k, y int32
	var z, f, A, l, B, C, p, n, q, r int32
	_ = A
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = s + -48
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = *(*int32)(unsafe.Add(a, uint32(t+u*12+4)))
	if uint32(c) < uint32(e) {
		goto e
	}
	i = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = v & 4
	if o != 0 {
		goto g
	}
	g = c
	j = c*24 + 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == g {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+j))))
	if x != 0 {
		f = g
		goto b
	}
	g = g + 1
	j = j + 24
	goto h
c:
	if q == 3 {
		goto i
	}
	r = 0
j:
	m.StepsLeft = b
	return r
e:
	i = e
	goto f
a:
	q = 3
	goto c
b:
	A = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		goto k
	}
	l = 2
l:
	if o != 0 {
		n = l
		goto d
	}
	if uint32(e) <= uint32(f) {
		n = l
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B+f*24)+20))
	if C != 0 {
		goto m
	}
	p = 2
n:
	n = p
d:
	q = n
	goto c
g:
	h = c
	k = c<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == h {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+k))))
	if z != 0 {
		f = h
		goto b
	}
	h = h + 1
	k = k + 16
	goto o
k:
	l = 3
	goto l
m:
	p = 1
	goto n
i:
	r = -1
	goto j
}
func Fn3211(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, d, q, r, h, c, i, s, n, e, j, t, u, f, k, v int32
	var w, g, o, l int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = p + -48
	q = *(*int32)(unsafe.Add(a, _consts[156]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = *(*int32)(unsafe.Add(a, uint32(q+r*12+4)))
	if uint32(c) < uint32(h) {
		goto d
	}
	i = c
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = s & 4
	if n == 0 {
		goto f
	}
	e = c
	j = c<<4 | 8
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == e {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+j))))
	if u != 0 {
		g = e
		goto c
	}
	e = e + 1
	j = j + 16
	goto g
b:
	m.StepsLeft = b
	return l
d:
	i = h
	goto e
a:
	l = 0
	goto b
c:
	if uint32(h) <= uint32(g) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n == 0 {
		goto h
	}
	l = o + g<<4
	goto b
f:
	f = c
	k = c*24 + 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == f {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+k))))
	if w != 0 {
		g = f
		goto c
	}
	f = f + 1
	k = k + 24
	goto i
h:
	l = o + g*24
	goto b
}
func Fn3213(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var v, c, w, x, r, d, e, i, y, s, g, j, z, A, h, k int32
	var B, C, f, l, n, t, D, E, o, p, u, F, G, q int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	c = v + -48
	w = *(*int32)(unsafe.Add(b, _consts[156]))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	r = w + x*12 + 4
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(e) < uint32(d) {
		goto f
	}
	i = e
g:
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	s = y & 4
	if s == 0 {
		goto h
	}
	g = e
	j = e<<4 | 8
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z+j))))
	if A != 0 {
		f = g
		goto b
	}
	g = g + 1
	j = j + 16
	goto i
c:
	m.StepsLeft = a
	return
f:
	i = d
	goto g
a:
	goto c
b:
	if uint32(d) <= uint32(f) {
		goto a
	}
	if s == 0 {
		goto j
	}
	l = f
	n = f<<4 + 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d+-1 == l {
		goto d
	}
	t = l + 1
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D+n))))
	if E == 0 {
		l = t
		n = n + 16
		goto k
	}
	q = t
e:
	*(*int32)(unsafe.Add(b, uint32(r))) = q
	goto c
h:
	h = e
	k = e*24 + 8
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B+k))))
	if C != 0 {
		f = h
		goto b
	}
	h = h + 1
	k = k + 24
	goto l
d:
	q = d
	goto e
j:
	o = f
	p = f*24 + 32
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d+-1 == o {
		goto d
	}
	u = o + 1
	F = *(*int32)(unsafe.Add(b, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F+p))))
	if G == 0 {
		o = u
		p = p + 24
		goto m
	}
	q = u
	goto e
}
func Fn3214(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var k, c, l, n, j, d, o, e, h, p, q, f, i, r, s, g int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = k + -48
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o&j == 0 {
		goto b
	}
	e = 0
	h = 8
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == e {
		g = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+h))))
	if q == 0 {
		goto d
	}
	g = e
a:
	*(*int32)(unsafe.Add(a, uint32(l+n*12+j))) = g
	m.StepsLeft = b
	return
b:
	f = 0
	i = 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == f {
		g = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	if s == 0 {
		goto f
	}
	g = f
	goto a
d:
	e = e + 1
	h = h + 16
	goto c
f:
	f = f + 1
	i = i + 24
	goto e
}
func Fn3218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, e, f, l, n, c, d, o, g, p, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+180))
	e = *(*int32)(unsafe.Add(a, uint32(k+(l1-l0+-32)>>2)))
	if e != 0 {
		i = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+104))
	n = *(*int32)(unsafe.Add(a, uint32(f)+100))
	c = n
	d = l * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto c
	}
	h = 0
d:
	i = h
a:
	m.StepsLeft = b
	return i
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if o == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == l1-l0 {
		h = g
		goto d
	}
e:
	c = c + 24
	d = d + -24
	goto b
}
func Fn3225(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	c = Fn5415(m, l1<<2)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a
	return
}
func Fn3226(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
}
func Fn3239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	g := m.M
	var a, c, e, d, f int32
	c = l0
	d = 0
	a = c
	e = d
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		f = *(*int32)(unsafe.Add(g, uint32(a)+32))
		*(*int32)(unsafe.Add(g, uint32(a)+32)) = e
		if f != 0 {
			c = f
			d = a
			a = c
			e = d
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return a
}
func Fn3247(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn3248(m, e)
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
}
func Fn3248(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	_ = f
	m.StepsLeft = a - 1
	Fn3249(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+196)))
	if e&4 != 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	f = Fn3385(m, c, 8450011, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn3249(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3245(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+196)))
	h = g | 4
	*(*uint8)(unsafe.Add(b, uint32(l0)+196)) = uint8(h)
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3253(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn3249(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3245(m, c)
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
func Fn3264(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8502676, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn3266(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3270(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn3249(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3245(m, c)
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
func Fn3271(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn3248(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
}
func Fn3273(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = c + 1
	return
}
func Fn3274(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = c + -1
	return
}
func Fn3276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8498672, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3284(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(b, uint32(f)+72))
		if g != 0 {
			c = 3
		} else {
			c = 2
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn3287(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		c = 3
		g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(b, uint32(g)+72))
		if h == c {
			d = c
		} else {
			d = 2
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn3292(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	b = Fn5401(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(208))
	m.StepsLeft = a - 1
	Fn3215(m, b, l0)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3294(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	Fn5095(m, l0+120)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+192)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3300(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, c int32
	m.StepsLeft = a - 1
	b = Fn3507(m, 11157696, 1)
	d = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(d, _consts[159])) = b
	if b != 0 {
		c = 0
	} else {
		c = -1
	}
	m.StepsLeft = a
	return c
}
func Fn3304(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	f = Fn5369(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn3306(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = int32(*(*uint8)(unsafe.Add(b, _consts[160])))
		if f != 0 {
			c = 3
		} else {
			c = 2
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn3326(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3327(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3328(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3327(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3338(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3339(m, l0, l1, 8, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3343(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3339(m, l0, l1, 9, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3344(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3339(m, l0, l1, 2, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3345(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3339(m, l0, l1, 268435456, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3356(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3357(m, l0, l1, 10)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3358(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3357(m, l0, l1, 8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3359(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3357(m, l0, l1, 9)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3366(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn3493(m, l1, c)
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
func Fn3375(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a == 11250240)
}
func Fn3376(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a == 11250568)
}
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[161])))
	if c != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn394(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3384(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	_ = c
	b = 0
	m.StepsLeft = a - 1
	c = Fn3385(m, b, 8563670, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3409(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3221(m, 11250240)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3410(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3221(m, 11250568)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3416(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[162])))
	return a
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	Fn3434(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3436(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3433(m, l0, 8389594, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3439(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn3437(m, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3475(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	d = Fn3221(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return
}
func Fn3498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	m.StepsLeft = a - 1
	Fn3497(m, l0, l1, l2, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3503(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	Fn5277(m, 11250896, 1642, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5257(m, 11250896, 1643)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3505(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn3501(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return base.B2i32(d != 0)
}
func Fn3512(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3507(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e != b {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if f == l1 {
		d = b
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn3524(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	d = 0
	*(*int32)(unsafe.Add(b, _consts[164])) = d
	m.StepsLeft = a
	return
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	m.StepsLeft = a - 1
	b = Fn3527(m, l0, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3071(m, b, l1, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3066(m, b)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn3529(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3527(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3530(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3527(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn3537(m, l0, b, l1, l2, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn3544(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	m.StepsLeft = a - 1
	e = Fn3543(m, l0, b)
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
func Fn3567(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[166])) = c
	return
}
func Fn3571(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3573(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = *(*int32)(unsafe.Add(c, _consts[167]))
	b = d
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	Fn5416(m, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	b = e
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn3598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a int32
	b = 0
	if base.I32_popcnt(l1) != 1 {
		a = b
		goto a
	}
	switch base.I32_ctz(l1) {
	case 0:
		goto b
	case 1, 2, 3:
		goto c
	default:
		a = b
	}
a:
	return a
c:
	e = *(*int32)(unsafe.Add(c, uint32(l2)))
	a = l3 + e
	goto a
b:
	d = *(*int32)(unsafe.Add(c, uint32(l2)))
	return d
}
func Fn3607(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5342(m, 8192, 8502889, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3615(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8507751, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3618(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[95]))
	d = *(*int32)(unsafe.Add(b, uint32(c)+116))
	m.StepsLeft = a - 1
	Fn5352(m, d, l0, l1)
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
func Fn3619(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn3627(m, d, l0)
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
func Fn3620(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn3627(m, d, l0)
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
func Fn3638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3637(m, l0, l1, l2, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn3651(m, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3652(m, l0, l1, l2)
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
func Fn3653(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if d&64 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = e + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5253(m, l0)
	b = m.M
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
func Fn3661(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = 10154464
	c = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[170])) = 10168448
	return
}
func Fn3662(m *base.Module, l0 int32, l1 int32) int32 {
	return l1 + 28
}
func Fn3663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3664(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3670(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3675(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn5136(m, l0+c, d, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + 28
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3688(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[171]))
	m.StepsLeft = a - 1
	e = Fn3405(m, d, c, 8448408, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+g)+8)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h
}
func Fn3693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3694(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3699(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3712(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3716(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3720(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn5133(m, l0+c, d, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + 28
}
func Fn3738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn5139(m, l0+c, d, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + 28
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3765(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3782(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3799(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	e = Fn3810(m, l0, l1, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn3839(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8394027, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3850(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn5351(m, b, 8421205, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	return l1 + 28
}
func Fn4006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(b, _consts[172])))
	if e != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = f
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0+d)+8))
	if e != 0 {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	Fn3620(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = g
a:
	m.StepsLeft = a
	return c + 28
b:
	m.StepsLeft = a
	return 0
}
func Fn4067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	Fn3593(m, l0)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return d
}
func Fn4113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	c = l0 + d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a
	return l1 + 28
}
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	c = l0 + d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a
	return l1 + 28
}
func Fn4115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	c = l0 + d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a
	return l1 + 28
}
func Fn4116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	c = l0 + d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a
	return l1 + 28
}
func Fn4125(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[95]))
	d = *(*int32)(unsafe.Add(b, uint32(c)+180))
	m.StepsLeft = a - 1
	Fn5352(m, d, l0, 2)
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
func Fn4129(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3627(m, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4136(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[95]))
	d = *(*int32)(unsafe.Add(b, uint32(c)+180))
	m.StepsLeft = a - 1
	Fn5352(m, d, l0, 5)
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
func Fn4158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4159(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4161(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4163(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4165(m, c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4165(m, c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn3414(m, c, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+f)+8)) = 1
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return g + 28
}
func Fn4187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4159(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4161(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4163(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4191(m, l0+c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = 0
	m.StepsLeft = a - 1
	Fn4191(m, l0+d, c, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4191(m, l0+c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4159(m, l0, l1, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4161(m, l0, l1, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4163(m, l0, l1, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4212(m, l0+c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = 0
	m.StepsLeft = a - 1
	Fn4212(m, l0+d, c, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4212(m, l0+c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4159(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4161(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4163(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4233(m, c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4233(m, c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4233(m, l0+c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4233(m, l0+c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+b)+8)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return c + 28
}
func Fn4254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	e = Fn4159(m, l0, l1, int32(uint32(d)>>31))
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn4255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	e = Fn4161(m, l0, l1, int32(uint32(d)>>31))
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn4256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	e = Fn4163(m, l0, l1, int32(uint32(d)>>31))
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn4257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4164(m, l0, l1)
	b = m.M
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
func Fn4259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4166(m, l0, l1)
	b = m.M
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
func Fn4260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4261(m, l0, l1)
	b = m.M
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
func Fn4262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4167(m, l0, l1)
	b = m.M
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
func Fn4263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4168(m, l0, l1)
	b = m.M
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
func Fn4264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4170(m, l0, l1)
	b = m.M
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
func Fn4265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4261(m, l0, l1)
	b = m.M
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
func Fn4266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4171(m, l0, l1)
	b = m.M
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
func Fn4267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4190(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4168(m, l0, l1)
	b = m.M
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
func Fn4268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4192(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4170(m, l0, l1)
	b = m.M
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
func Fn4269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4193(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4261(m, l0, l1)
	b = m.M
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
func Fn4270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4194(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4171(m, l0, l1)
	b = m.M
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
func Fn4271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4195(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4172(m, l0, l1)
	b = m.M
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
func Fn4272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4196(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4173(m, l0, l1)
	b = m.M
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
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4197(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4261(m, l0, l1)
	b = m.M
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
func Fn4274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4198(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4174(m, l0, l1)
	b = m.M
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
func Fn4275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4175(m, l0, l1)
	b = m.M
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
func Fn4276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4176(m, l0, l1)
	b = m.M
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
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4177(m, l0, l1)
	b = m.M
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
func Fn4278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4178(m, l0, l1)
	b = m.M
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
func Fn4279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4179(m, l0, l1)
	b = m.M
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
func Fn4280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4258(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4180(m, l0, l1)
	b = m.M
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
func Fn4281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4199(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4178(m, l0, l1)
	b = m.M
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
func Fn4282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4200(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4179(m, l0, l1)
	b = m.M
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
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4201(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4180(m, l0, l1)
	b = m.M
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
func Fn4284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4202(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4181(m, l0, l1)
	b = m.M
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
func Fn4285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4203(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4182(m, l0, l1)
	b = m.M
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
func Fn4286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4204(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4183(m, l0, l1)
	b = m.M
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
func Fn4287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4205(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4184(m, l0, l1)
	b = m.M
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
func Fn4288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4206(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4185(m, l0, l1)
	b = m.M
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
func Fn4289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4207(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4186(m, l0, l1)
	b = m.M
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
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4159(m, l0, l1, 5)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4161(m, l0, l1, 5)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4163(m, l0, l1, 5)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4294(m, l0+c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4294(m, l0+c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4310(m, c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4310(m, c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4310(m, l0+c, d, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4310(m, l0+c, l0+d, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f + 28
}
func Fn4322(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module, int32))(m, l1)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4324(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module, int32))(m, l1)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4326(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+52))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module, int32))(m, l1)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	return l1 + 28
}
func Fn4332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = 0
	m.StepsLeft = a - 1
	Fn5351(m, c, 8414865, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return e
}
func Fn4337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	d = Fn4831(m, 0, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+f))) = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return g + 28
}
func Fn4348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4349(m, c, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return f
}
func Fn4418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn3594(m, c, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return e
}
func Fn4473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	_ = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+124))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	h = Fn4894(m, f, g)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return j + 28
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, o, b, p, q, e, r, s, d, t, u, f, v, i, j int32
	var w, x, y, z, k, g, l, A, c, B int32
	h = 0
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	b = *(*int32)(unsafe.Add(a, uint32(o+l0<<2)))
	if b&65536 == h {
		e = h
	} else {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[173])))
		e = q
	}
	if b&131072 == 0 {
		d = e
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[173])))
		d = s + e*5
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
								A = *(*int32)(unsafe.Add(a, _consts[174]))
								c = d<<1 | base.B2i32(A != -1)
							}
						} else {
							g = d * 3
							l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
							if l == 34 {
								c = g + 2
							} else {
								if l != 18 {
									c = g
								} else {
									c = g + 1
								}
							}
						}
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
						k = 1
						c = z&k | d<<(uint(k)%32)
					}
				} else {
					x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
					y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[173])))
					c = y + d*5
				}
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				c = d<<1 | base.B2i32(uint32(w) < 13)
			}
		} else {
			t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
			u = 0
			f = d<<1 | base.B2i32(t != u)
			v = *(*int32)(unsafe.Add(a, _consts[174]))
			if v != -1 {
				i = f + 2
			} else {
				i = f
			}
			if int32(uint32(b&33554432)>>25) != 0 {
				j = i
			} else {
				j = f
			}
			c = j
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+(c+b&65535)<<2)))
	return B
}
func Fn4553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn5156(m, l0+c, d, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + 28
}
func Fn4562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	return l1 + 28
}
func Fn4569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if -1 < d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4566(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	g = Fn4565(m, l0, l1)
	b = m.M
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
func Fn4585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if (base.B2i32(d != 8)^e)&1 != 0 {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn3583(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return e
}
func Fn4628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn3583(m, l0+c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return e
}
func Fn4633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	_ = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+27)))
	if e&4 == 0 {
		d = l1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	f = Fn3656(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = h
a:
	m.StepsLeft = a
	return d + 28
b:
	m.StepsLeft = a
	return 0
}
func Fn4634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	m.StepsLeft = a - 1
	d = Fn5284(m, 11252608, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a
	return l1 + 28
}
func Fn4635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn3595(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return e
}
func Fn4650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(c) <= uint32(d) {
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	e = Fn4067(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn4652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	return l1 + 28
}
func Fn4653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	return a
}
func Fn4675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == g {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if e == g {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	if base.F64_eq(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == g {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if e == g {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	if base.F64_ne(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if e < g {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if e < g {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if e < g {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	if base.F64_lt(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	if base.F64_lt(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if g < e {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < e {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if g < e {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	if base.F64_le(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_le(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	if base.F64_le(f, g) != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + c
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return l1 + 28
}
func Fn4749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + c
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
	return l1 + 28
}
func Fn4757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	return l1 + 28
}
func Fn4758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	return l1 + 28
}
func Fn4759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	var e float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*float64)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = e
	return l1 + 28
}
func Fn4760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	var e float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = e
	return l1 + 28
}
func Fn4761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e int32
	var f int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	return l1 + 28
}
func Fn4762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	return l1 + 28
}
func Fn4772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = d + e
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	return l1 + 28
}
func Fn4778(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	var d int64
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(b)
	d = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(d, int64(32))
	return
}
func Fn4780(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[175])))
	return a
}
func Fn4789(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[95]))
	d = *(*int32)(unsafe.Add(b, uint32(c)+180))
	m.StepsLeft = a - 1
	Fn5352(m, d, l0, 3)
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
func Fn4791(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module))(m)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4796(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	return (c ^ -1) & 1
}
func Fn4798(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if b == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module))(m)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4799(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return base.B2i32(c != 1)
}
func Fn4800(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return base.B2i32(c != 1)
}
func Fn4803(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[45]))
	return base.B2i32(a != 0)
}
func Fn4805(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, i, d, j, g, k, l, n, o, e, h, p, q int32
	c = *(*int32)(unsafe.Add(a, _consts[45]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i == 1 {
		h = f
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)+12))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if j == 1 {
			e = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
			if k&252 != 204 {
				e = d
			} else {
				l = *(*int32)(unsafe.Add(a, _consts[176]))
				n = *(*int32)(unsafe.Add(a, uint32(g)+16))
				o = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
				e = o
			}
		}
		h = e
	}
	m.StepsLeft = b - 1
	p = Fn4806(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return p
}
func Fn4809(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var f, g, c, d, j, k, h, e, i int32
	f = *(*int32)(unsafe.Add(b, _consts[177]))
	if f != 0 {
		h = f
		goto a
	}
	g = 11252760
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c != 0 {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto e
	}
	i = 8519145
f:
	m.StepsLeft = a
	return i
a:
	e = h
	goto d
g:
	k = *(*int32)(unsafe.Add(b, uint32(d)+100))
	h = k
	goto a
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j != 1 {
		goto g
	}
h:
	g = c + 32
	goto b
e:
	i = e + 16
	goto f
}
func Fn4823(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn4822(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B, C int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if w != 0 {
		goto c
	}
	v = l0 - l0
d:
	m.StepsLeft = a - 1
	B = Fn4827(m, l0, v, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = a
	return B
b:
	v = d - l0
	goto d
a:
	l = c + -5
	n = c + -4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto f
	}
	s = p
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto g
	}
	d = u
	goto b
c:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn4829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[179])) = l0
	return
}
func Fn4830(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, _consts[178])) = uint8(a)
	return
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	b = Fn4822(m, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4833(m, l0, l2)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn4842(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	d = Fn5250(m, 11252816, c)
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
func Fn4843(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4842(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4844(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	c = Fn4840(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return e
}
func Fn4850(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e < d {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4844(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5409(m, c)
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
func Fn4852(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	m.StepsLeft = a - 1
	Fn5199(m, 11252816, 8, 2678, 0)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[180])) = 0
	m.StepsLeft = a
	return
}
func Fn4853(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5199(m, 11252860, 8, 2679, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4855(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5256(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(c == d)
}
func Fn4861(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	m.StepsLeft = a - 1
	Fn5199(m, 11252012, 64, 2682, 1)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[181])) = 1
	m.StepsLeft = a
	return
}
func Fn4862(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4863(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11252012)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4864(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, l, n, f, o, g, p, h, i, d, q, r, e, s int32
	var t int32
	_ = j
	j = 11252012
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if k&4 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(l) <= uint32(c) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[184]))
	f = n + c<<4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 0 {
		e = f
		goto b
	}
a:
	e = 0
b:
	if e == 0 {
		m.StepsLeft = b
		return 0
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b
	return t
c:
	g = *(*int32)(unsafe.Add(a, _consts[184]))
	p = *(*int32)(unsafe.Add(a, _consts[185]))
	h = g + (p|c)<<2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == -1 {
		goto a
	}
	d = g + i
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != c {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		e = d
		goto b
	}
e:
	h = d + 12
	goto d
}
func Fn4873(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn4874(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, 11252240)
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		base.MemoryCopy(m, int32(11252216), l0, int32(68))
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4880(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b&64 != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = l0
	return l0
}
func Fn4881(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[186]))
	return a
}
func Fn4882(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[22]))
	return a
}
func Fn4883(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, _consts[187])))
	return a
}
func Fn4887(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[188])))
	return a
}
func Fn4892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = 16
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	f = Fn5301(m, l0+c, d, 8550478, 2, l1+c, e)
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
func Fn4895(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[189])))
	if c != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn392(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4898(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[155])))
	if c != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn393(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, c, d, f, g int32
	_ = f
	m.StepsLeft = a - 1
	b = Fn4929(m, l1, l2)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	if l1 == 14 {
		goto c
	}
	c = 0
d:
	if l1 == 13 {
		goto e
	}
	d = c
f:
	m.StepsLeft = a - 1
	f = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return b ^ 1
a:
	m.StepsLeft = a
	return 0
c:
	c = 1436
	goto d
e:
	d = 1435
	goto f
}
func Fn4938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[190]))
	m.StepsLeft = a - 1
	d = Fn5007(m, l0, l1, l2, 1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn4940(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if c == 6 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8487140, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	m.StepsLeft = a - 1
	g = Fn5006(m, e, f)
	b = m.M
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
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[191]))
	m.StepsLeft = a - 1
	d = Fn5007(m, l0, l1, l2, 0, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4950(m, l0, l1, l2, 0, -1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4955(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d int32
	c = m.G0
	b = c - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn5012(m, l0, l1, 0, b+15)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn4966(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, d, h int32
	e = 28
	b = *(*int32)(unsafe.Add(a, _consts[192]))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = f + l0*e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if g == 42 {
		d = 4
	} else {
		d = 8
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c+d))) = h
	return
}
func Fn4968(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, d, j, e, k, l, g, n, o, c, h int32
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if i != 512 {
		h = 0
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = 0
		j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
		if j != 256 {
			c = d
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(f)+8))
			k = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
			if k != 64 {
				c = d
			} else {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
				if l != 6 {
					c = d
				} else {
					g = *(*int32)(unsafe.Add(a, uint32(e)+8))
					n = *(*int32)(unsafe.Add(a, uint32(g)+12))
					if n != 7 {
						c = d
					} else {
						m.StepsLeft = b - 1
						o = Fn7207(m, g+16, 8522611, 7)
						a = m.M
						b = m.StepsLeft
						c = base.B2i32(o == 0)
					}
				}
			}
		}
		h = c
	}
	m.StepsLeft = b
	return h
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f int32
	_ = c
	m.StepsLeft = a - 1
	b = Fn99(m, 11252352)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5030(m, l0, l1, l2, l3)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5029(m, b)
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4973(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 1
	c = int32(*(*uint16)(unsafe.Add(d, uint32(l0))))
	if uint32(c+-512) < 4 {
		a = b
	} else {
		if c == 256 {
			a = b
		} else {
			a = 0
		}
	}
	return a
}
func Fn4974(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, f, e, g int32
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
	switch d + -512 {
	case 0, 1, 3:
		goto a
	case 2:
		goto b
	default:
	}
	switch d + -768 {
	case 0, 2:
		goto a
	case 1:
		goto b
	default:
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8456596, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = a
	return
b:
	e = 1
	goto d
a:
	f = *(*int32)(unsafe.Add(c, uint32(b)+8))
	b = f
	goto c
f:
	m.StepsLeft = a
	return
}
func Fn4977(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[193]))
	m.StepsLeft = a - 1
	d = Fn4980(m, c+1, l0)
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
func Fn4978(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 1
	c = int32(*(*uint16)(unsafe.Add(d, uint32(l0))))
	if uint32(c+-768) < 3 {
		a = b
	} else {
		if c == 516 {
			a = b
		} else {
			if c == 551 {
				a = b
			} else {
				a = 0
			}
		}
	}
	return a
}
func Fn4981(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5408(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4982(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	d = *(*int32)(unsafe.Add(b, _consts[192]))
	e = *(*int32)(unsafe.Add(b, uint32(d)+60))
	m.StepsLeft = a - 1
	c = Fn4919(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	g = 42
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(g)
	m.StepsLeft = a
	return e
}
func Fn4996(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn4918(m, b, 137, l0, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5301(m, l0, l1, 8519238, 1, l2, l3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5003(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, i, j, s, k, t, u, v, d, h, l, w, n, x int32
	var y, z, f, o, p, A, q, B, g int32
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if r == 0 {
		m.StepsLeft = b
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, _consts[95]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+256))
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e != s {
		d = e
		h = i
		goto b
	}
	k = 16
	m.StepsLeft = b - 1
	t = Fn5150(m, c+k, e, j+k, e)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto e
	}
	g = 1
a:
	m.StepsLeft = b
	return g
b:
	l = *(*int32)(unsafe.Add(a, uint32(h)+260))
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if d != w {
		f = d
		o = h
		goto c
	}
	n = 16
	m.StepsLeft = b - 1
	x = Fn5150(m, c+n, d, l+n, d)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto f
	}
	g = 2
	goto a
e:
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = v
	h = u
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(o)+80))
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if f != A {
		goto d
	}
	q = 16
	m.StepsLeft = b - 1
	B = Fn5150(m, c+q, f, p+q, f)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto d
	}
	g = 3
	goto a
f:
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = z
	o = y
	goto c
d:
	g = 0
	goto a
}
func Fn5005(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	b = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn5010(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, g, h, c, d, e, o, p, i, j, k, f, l int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n != 11 {
		l = 0
		goto b
	}
	g = l0 + 16
	h = 8408287
	if g != h {
		goto c
	}
	f = 0
a:
	l = base.B2i32(f == 0)
b:
	m.StepsLeft = a
	return l
c:
	c = g
	d = h
	e = 11
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[194]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[194]))))
	if j == k {
		c = c + i
		d = d + i
		e = e + -1
		goto d
	}
	f = j - k
	goto a
e:
	f = 0
	goto a
}
func Fn5021(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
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
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn5022(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, k, s, t, e, f, u, l, g, n, c, d, v, o, w, x int32
	var p, h, q, i, j, y int32
	_, _ = r, s
	r = 11252240
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		e = k
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = t
d:
	f = *(*int32)(unsafe.Add(a, _consts[195]))
	u = *(*int32)(unsafe.Add(a, _consts[196]))
	l = *(*int32)(unsafe.Add(a, uint32(f+(u|e)<<2)))
	if l == -1 {
		goto b
	}
	g = f + l
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n == l0 {
		i = g
		goto c
	}
	c = g
	d = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != e {
		goto a
	}
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != w {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn7207(m, d+16, l0+16, o)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		i = c
		goto c
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == -1 {
		goto b
	}
	h = f + p
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q != l0 {
		c = h
		d = q
		goto e
	}
	i = h
c:
	j = i
f:
	if j == 0 {
		m.StepsLeft = b
		return 0
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b
	return base.B2i32(y&l1 != 0)
b:
	j = 0
	goto f
}
func Fn5024(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32((l0+-1)&65535<<2)+uint32(_consts[197])))
	return a
}
func Fn5025(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[198]))
	return a
}
func Fn5027(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[199]))
	return a
}
func Fn5033(m *base.Module, l0 int32) int32 {
	h := m.M
	var b, f, c, d, e, a, g int32
	b = 1
	f = int32(*(*uint16)(unsafe.Add(h, uint32(l0))))
	if uint32(f+-512) < 4 {
		c = b
	} else {
		if f == 256 {
			c = b
		} else {
			c = 0
		}
	}
	if c != 0 {
		g = b
	} else {
		d = 1
		e = int32(*(*uint16)(unsafe.Add(h, uint32(l0))))
		if uint32(e+-768) < 3 {
			a = d
		} else {
			if e == 516 {
				a = d
			} else {
				if e == 551 {
					a = d
				} else {
					a = 0
				}
			}
		}
		g = a
	}
	return g
}
func Fn5038(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[200])))
	if c&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn4919(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 102
	*(*uint8)(unsafe.Add(b, uint32(d)+24)) = uint8(f)
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn5039(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[200])))
	if c&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn4919(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 103
	*(*uint8)(unsafe.Add(b, uint32(d)+24)) = uint8(f)
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn5040(m *base.Module, l0 int32) {
	b := m.M
	var c, d, a, e, f int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = 1
	if uint32(c+-512) < 4 {
		a = d
	} else {
		if uint32(c+-768) < 3 {
			a = d
		} else {
			a = 0
		}
	}
	if a == 0 {
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
		f = e | 32768
		*(*uint16)(unsafe.Add(b, uint32(l0)+2)) = uint16(f)
	}
	return
}
func Fn5049(m *base.Module, l0 int32) int32 {
	var b, a int32
	b = 1
	if uint32(l0+-512) < 4 {
		a = b
	} else {
		if uint32(l0+-768) < 3 {
			a = b
		} else {
			a = 0
		}
	}
	return a
}
func Fn5067(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = 0
	c = *(*int32)(unsafe.Add(b, _consts[201]))
	if c == d {
	} else {
		m.StepsLeft = a - 1
		Fn7239(m, c)
		b = m.M
		a = m.StepsLeft
		e = 0
		*(*int32)(unsafe.Add(b, _consts[201])) = e
	}
	m.StepsLeft = a
	return
}
func Fn5070(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, _consts[160])))
	return a
}
func Fn5071(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = c
	b = l0
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(b)
	return d
}
func Fn5079(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5405(m, 4096)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	e = c
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn5083(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[203]))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[203])) = 0
	*(*int64)(unsafe.Add(b, _consts[204])) = 0
	m.StepsLeft = a
	return
}
func Fn5084(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	b = d
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+4))
	m.StepsLeft = a - 1
	Fn5416(m, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	b = e
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn5087(m *base.Module) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[204])) = b
	return 11253624
}
func Fn5089(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[205]))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, 8444490, 19, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[206])) = e
	m.StepsLeft = a
	return
}
func Fn5091(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8444543, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5092(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8444510, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5094(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c&15<<2)+uint32(_consts[207])))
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
func Fn5100(m *base.Module, l0 int32) {
	return
}
func Fn5111(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f int32
	var c float64
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if d != 5 {
		goto a
	}
	c = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.F64_eq(c, c) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5112(m, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn5156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	c = Fn5157(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return 0
}
func Fn5158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = Fn5163(m, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn5166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int32
	m.StepsLeft = a - 1
	d = Fn5164(m, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if d != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = b
	m.StepsLeft = a
	return 0
}
func Fn5167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int32
	m.StepsLeft = a - 1
	d = Fn5164(m, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if d != 0 {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = b
	m.StepsLeft = a
	return 0
}
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int32
	m.StepsLeft = a - 1
	d = Fn5157(m, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if d != 0 {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = b
	m.StepsLeft = a
	return 0
}
func Fn5169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int32
	m.StepsLeft = a - 1
	d = Fn5157(m, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if d != 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = b
	m.StepsLeft = a
	return 0
}
func Fn5170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int32
	m.StepsLeft = a - 1
	d = Fn5157(m, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if d < 0 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = b
	m.StepsLeft = a
	return 0
}
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int32
	m.StepsLeft = a - 1
	d = Fn5157(m, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if d < 1 {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = b
	m.StepsLeft = a
	return 0
}
func Fn5176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, g, h, d int32
	e = int32(*(*int8)(unsafe.Add(c, uint32(l0)+16)))
	if 57 < e {
		d = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = 0
	m.StepsLeft = a - 1
	g = Fn5102(m, l0+16, f, l1, l2, b, b, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = g
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn5179(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = c
	m.StepsLeft = a - 1
	b = Fn7096(m, 0, 8551391)
	a = m.StepsLeft
	if b != 0 {
	} else {
		m.StepsLeft = a - 1
		c = Fn7096(m, 0, 8533991)
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn5181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, e, g, h, i int32
	m.StepsLeft = a - 1
	d = Fn5415(m, l1+1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = l0 + c
		if uint32(l0+l1) <= uint32(e) {
			break
		}
		g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
		h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[194]))))
		*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(h)
		c = c + 1
		continue
		break
	}
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l1))) = uint8(i)
	m.StepsLeft = a
	return d
}
func Fn5182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var a, d, e int32
	a = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(l0+l1) <= uint32(a) {
			break
		}
		d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
		e = int32(*(*uint8)(unsafe.Add(c, uint32(d)+uint32(_consts[194]))))
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(e)
		a = a + 1
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5157(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5278(m, l0, l1, l2, l3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5291(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if d&128 == 0 {
		m.StepsLeft = a - 1
		Fn5416(m, c)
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
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5296(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	Fn5251(m, 11253844)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
	e = 0
	*(*int32)(unsafe.Add(b, _consts[95])) = e
	m.StepsLeft = a
	return
}
func Fn5297(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5199(m, 11252288, 1024, 2703, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5298(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11252288)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5302(m *base.Module) {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, _consts[208])))
	if b != 0 {
	} else {
		c = 1
		*(*uint8)(unsafe.Add(a, _consts[208])) = uint8(c)
	}
	return
}
func Fn5303(m *base.Module) {
	return
}
func Fn5307(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[209]))
	if c == -1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, 11254932)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[209])) = -1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn5309(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5305(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5310(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5307(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5322(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5323(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn3520(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5324(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn5325(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn176(m, 10179488, 0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5328(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, _consts[210])) = uint8(b)
	return
}
func Fn5329(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = g
	c = 0
	*(*uint8)(unsafe.Add(b, _consts[211])) = uint8(c)
	d = *(*int32)(unsafe.Add(b, _consts[212]))
	if d != 0 {
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[213]))
	m.StepsLeft = a - 1
	g = Fn3385(m, f, l0, e)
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
}
func Fn5331(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[214]))
	return a
}
func Fn5335(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = 0
	b = *(*int32)(unsafe.Add(c, _consts[215]))
	if b == d {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[b].(func(*base.Module, int32, int32))(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn5336(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, c, f, g, d int32
	b = 0
	c = *(*int32)(unsafe.Add(e, _consts[216]))
	if c == b {
		d = b
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = f
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn5348(m *base.Module) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, _consts[217])) = 0
	b = 1
	*(*uint8)(unsafe.Add(a, _consts[218])) = uint8(b)
	return
}
func Fn5349(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 0
	*(*uint8)(unsafe.Add(b, _consts[218])) = uint8(c)
	d = *(*int32)(unsafe.Add(b, _consts[217]))
	e = *(*int32)(unsafe.Add(b, _consts[219]))
	m.StepsLeft = a - 1
	Fn5338(m, d, e)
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
func Fn5358(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, e, h, i, v, j, k, l, n, f, o, p, q, r, w int32
	var s, g, t, u int32
	if l1 != 0 {
		goto c
	}
	u = 30719
d:
	*(*int32)(unsafe.Add(d, _consts[220])) = u
	m.StepsLeft = a
	return 0
c:
	b = l1 + 16
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 1
	e = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	h = e & 255
	if h == 32 {
		b = c
		goto a
	}
	if 4294967290 < uint32(e+-14) {
		b = c
		goto a
	}
	switch h + -43 {
	case 0:
		i = 1
		goto b
	default:
	case 2:
		goto e
	}
	j = b + 0
	k = e
	l = 1
f:
	n = k + -48
	if 9 < uint32(n) {
		g = 0
		goto g
	}
	f = j + 1
	o = n
	p = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 10
	r = p*q - o
	w = int32(*(*int8)(unsafe.Add(d, uint32(f))))
	s = w + -48
	if uint32(s) < uint32(q) {
		f = f + 1
		o = s
		p = r
		goto h
	}
	g = r
g:
	if l != 0 {
		goto i
	}
	t = g
j:
	u = t
	goto d
b:
	v = int32(*(*int8)(unsafe.Add(d, uint32(c))))
	j = c
	k = v
	l = i
	goto f
e:
	i = 0
	goto b
i:
	t = 0 - g
	goto j
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, k, c, f, l, n, g, h, o, p, i, q, r int32
	_ = q
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 4 {
		c = d
		goto b
	}
	e = 4
	m.StepsLeft = a - 1
	j = Fn5150(m, l1+16, e, 8477836, e)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = k
b:
	if c != 3 {
		g = c
		goto c
	}
	f = 3
	m.StepsLeft = a - 1
	l = Fn5150(m, l1+16, f, 8421599, f)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	g = n
c:
	if g != 2 {
		goto d
	}
	h = 2
	m.StepsLeft = a - 1
	o = Fn5150(m, l1+16, h, 8456007, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	p = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	i = base.B2i32(p != 0)
e:
	m.StepsLeft = a - 1
	q = Fn5069(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
a:
	i = 1
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn5366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, e, i, j, v, k, l, n, o, f, p, q, r, s, w int32
	var t, g, h, u int32
	b = l1 + 16
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 1
	e = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	i = e & 255
	if i == 32 {
		b = c
		goto a
	}
	if 4294967290 < uint32(e+-14) {
		b = c
		goto a
	}
	switch i + -43 {
	case 0:
		j = 1
		goto b
	default:
	case 2:
		goto c
	}
	k = b + 0
	l = e
	n = 1
d:
	o = l + -48
	if 9 < uint32(o) {
		g = 0
		goto e
	}
	f = k + 1
	p = o
	q = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = q*r - p
	w = int32(*(*int8)(unsafe.Add(d, uint32(f))))
	t = w + -48
	if uint32(t) < uint32(r) {
		f = f + 1
		p = t
		q = s
		goto f
	}
	g = s
e:
	if n != 0 {
		goto g
	}
	h = g
h:
	if 1000000 < uint32(h) {
		u = -1
		goto i
	}
	*(*int32)(unsafe.Add(d, _consts[221])) = h
	u = 0
i:
	m.StepsLeft = a
	return u
b:
	v = int32(*(*int8)(unsafe.Add(d, uint32(c))))
	k = c
	l = v
	n = j
	goto d
c:
	j = 0
	goto b
g:
	h = 0 - g
	goto h
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		m.StepsLeft = a - 1
		Fn7239(m, l1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, c, l1, l2)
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
func Fn5373(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5375(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	d = Fn7176(m, 8572495, 14, 1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7045(m, 1)
	b = m.M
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
	return
}
func Fn5387(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return base.B2i32(d == b)
}
func Fn5407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, e, k, f, c, l, n, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		e = 0
		k = m.G0
		f = 16
		c = k - f
		m.G0 = c
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
		m.StepsLeft = a - 1
		l = Fn7243(m, c+12, 2097152, l1)
		b = m.M
		a = m.StepsLeft
		n = *(*int32)(unsafe.Add(b, uint32(c)+12))
		m.G0 = c + f
		if l != 0 {
			g = e
		} else {
			g = n
		}
		m.StepsLeft = a
		return g
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, 2097152)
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
func Fn5420(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn7236(m, l0)
	a = m.StepsLeft
	if l0 == 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	Fn5375(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn5423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn7241(m, l0, l1)
	a = m.StepsLeft
	if l1 == 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	Fn5375(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn5429(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+152))
	return base.B2i32(d != b)
}
func Fn5430(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, _consts[75]))
	if l0 != 0 {
		a = 140
	} else {
		a = 8
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+a)))
	return d
}
func Fn5431(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, _consts[75]))
	if l0 != 0 {
		a = 144
	} else {
		a = 12
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+a)))
	return d
}
func Fn5432(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	return
}
func Fn5433(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	Fn5371(m, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5442(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[75]))
	return a
}
func Fn5445(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, c, b, e int32
	m.StepsLeft = a - 1
	d = Fn7221(m, l0)
	a = m.StepsLeft
	c = d + 1
	m.StepsLeft = a - 1
	b = Fn7235(m, c)
	a = m.StepsLeft
	if b == 0 {
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, b, l0, c)
		}
	}
	if b == 0 {
		m.StepsLeft = a - 1
		Fn5375(m)
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = a
		return b
	}
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5457(m, l0, 1, l1, l2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5457(m, l0, 0, l1, l2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5461(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7236(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5466(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn5467(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn5468(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn5469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return 0
}
func Fn5470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	return 0
}
func Fn5471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	return 0
}
func Fn5472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	return 0
}
func Fn5477(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c int32
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = int32(*(*uint8)(unsafe.Add(d, uint32(l0+b))))
		if c == 0 {
			break
		}
		b = b + 1
		continue
		break
	}
	m.StepsLeft = a
	return b
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a int64
	var b int32
	a = base.I64_extend_i32_s(l2) * base.I64_extend_i32_s(l1)
	if 4294967295 < a {
		b = 1
	} else {
		*(*uint32)(unsafe.Add(c, uint32(l0))) = uint32(a)
		b = 0
	}
	return b
}
func Fn5516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	*(*int32)(unsafe.Add(b, uint32(l4)+152)) = l6
	*(*int32)(unsafe.Add(b, uint32(l4)+148)) = l5
	m.StepsLeft = a - 1
	c = Fn5521(m, l0, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn5525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+104)))
	if l1 != 0 {
		b = l1
	} else {
		b = l0
	}
	m.StepsLeft = a - 1
	e = Fn5524(m, d+1, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn5527(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	return a
}
func Fn5528(m *base.Module, l0 int32) int32 {
	return l0 + 56
}
func Fn5537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f != 0 {
		d = 0
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		b = g + -1
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		if b != 0 {
			c = 1
		} else {
			c = 3
		}
		d = c
	}
	return d
}
func Fn5539(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5536(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5541(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[222]))
	if l0 == c {
		e = 0
		*(*uint8)(unsafe.Add(b, _consts[223])) = uint8(e)
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn5526(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5549(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5550(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5552(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5550(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5556(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5557(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5565(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5557(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5571(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[224]))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = e
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5574(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, c, g, h, l, n, o, p, i, q, f, d int32
	if 15 < uint32(l0) {
		goto d
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		goto f
	}
	if l0 == 10 {
		goto g
	}
	if l0 != 11 {
		goto d
	}
	e = 17
c:
	m.StepsLeft = b - 1
	c = Fn7236(m, e+1)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto h
	}
	g = -34
	if 15 < uint32(l0) {
		f = g
		goto b
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		goto i
	}
	if l0 == 10 {
		goto j
	}
	if l0 != 11 {
		f = g
		goto b
	}
	d = 17
a:
	if d != 0 {
		m.StepsLeft = b
		return c
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
d:
	e = -34
	goto c
k:
	e = k + 1
	goto c
g:
	j = *(*int32)(unsafe.Add(a, _consts[225]))
	m.StepsLeft = b - 1
	k = Fn7221(m, j)
	a = m.M
	b = m.StepsLeft
	goto k
f:
	e = 4
	goto c
b:
	d = f
	goto a
l:
	m.StepsLeft = b - 1
	q = Fn5478(m, c, 8551743)
	a = m.M
	b = m.StepsLeft
	f = q + 1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	d = 0
	goto a
e:
	d = i + 1
	goto a
n:
	o = *(*int32)(unsafe.Add(a, _consts[225]))
	m.StepsLeft = b - 1
	p = Fn5478(m, c, o)
	a = m.M
	b = m.StepsLeft
	i = p
	goto e
j:
	l = *(*int32)(unsafe.Add(a, _consts[225]))
	m.StepsLeft = b - 1
	n = Fn7221(m, l)
	a = m.M
	b = m.StepsLeft
	i = n
	goto e
h:
	switch l0 {
	case 0:
		goto o
	case 1, 8, 13:
		goto p
	default:
		f = -34
		goto b
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto l
	case 12:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
i:
	d = 4
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1088
	d = 0
	goto a
p:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	d = h
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 250
	d = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	d = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 10000000
	d = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 20000000
	d = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 10000000
	d = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	d = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	d = 0
	goto a
}
func Fn5575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	Fn177(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, _consts[226]))
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn5576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e int32
	c = 0
	*(*int32)(unsafe.Add(b, _consts[224])) = c
	m.StepsLeft = a - 1
	d = Fn5463(m, 2738, 2739, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[227])) = d
	if d != 0 {
		e = 0
	} else {
		e = -1
	}
	m.StepsLeft = a
	return e
}
func Fn5577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5415(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5578(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5420(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5585(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5586(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5588(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[228]))
	return a
}
func Fn5589(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 1
	return
}
func Fn5590(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + -1
	return
}
func Fn5591(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn5608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn5613(m *base.Module, l0 int32, l1 int32) {
	base.MemoryFill(m, l0, int32(0), int32(81))
	return
}
func Fn5638(m *base.Module, l0 int32) {
	base.MemoryFill(m, l0, int32(0), int32(200))
	return
}
func Fn5647(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5646(m, l0, 24)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f int32
	e = l4
	if e != 0 {
		d = 1
		if l2+l1 != 1600 {
			b = d
		} else {
			if 1599 < uint32(l1+-1) {
				b = d
			} else {
				if l1&7 != 0 {
					b = d
				} else {
					m.StepsLeft = a - 1
					Fn5638(m, l0)
					c = m.M
					a = m.StepsLeft
					*(*int64)(unsafe.Add(c, uint32(l0)+204)) = 0
					*(*int32)(unsafe.Add(c, uint32(l0)+200)) = l1
					b = 0
				}
			}
		}
		if b != 0 {
			f = b
		} else {
			*(*uint8)(unsafe.Add(c, uint32(l0)+216)) = uint8(e)
			*(*int32)(unsafe.Add(c, uint32(l0)+212)) = l3
			f = 0
		}
		m.StepsLeft = a
		return f
	}
	m.StepsLeft = a
	return 1
}
func Fn5654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, w, x, s, y, z, k, l, g, A, n, B, C, D, c int32
	var e, d, o, p, h, i, t, q, u, f, E, v int32
	_ = D
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
	r = 1
	if j == 0 {
		g = r
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if w != 0 {
		g = r
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	s = int32(uint32(x) >> 3)
	y = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	m.StepsLeft = a - 1
	Fn5639(m, l0, j, y)
	b = m.M
	a = m.StepsLeft
	if base.I32_extend8_s(j) < 0 {
		goto f
	}
	l = s + -1
b:
	m.StepsLeft = a - 1
	Fn5639(m, l0, 128, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(l0)+204)) = 4294967296
	g = 0
a:
	if g != 0 {
		v = g
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	n = int32(uint32(A) >> 3)
	B = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if C != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	D = Fn5650(m, l0, 1)
	b = m.M
	a = m.StepsLeft
g:
	c = int32(uint32(B) >> 3)
	e = l1
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(n) <= uint32(d) {
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	p = n - d
	if uint32(p) < uint32(c) {
		goto e
	}
	if o != c {
		goto e
	}
	h = e
	i = 0 - d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(n+i) < uint32(c) {
		goto j
	}
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5645(m, l0, h, 0, c)
	b = m.M
	a = m.StepsLeft
	h = h + c
	i = i - c
	goto i
c:
	m.StepsLeft = a
	return v
f:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	k = s + -1
	if z != k {
		l = k
		goto b
	}
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	l = k
	goto b
h:
	v = 0
	goto c
e:
	if o != c {
		q = o
		goto k
	}
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	t = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = t
	q = t
k:
	u = c - q
	if uint32(p) < uint32(u) {
		goto l
	}
	f = u
m:
	m.StepsLeft = a - 1
	Fn5645(m, l0, e, q, f)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = E + f
	e = e + f
	d = f + d
	goto d
j:
	e = h
	d = 0 - i
	goto d
l:
	f = p
	goto m
}
func Fn5655(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = 6
	m.StepsLeft = a - 1
	d = Fn5648(m, l0, 1152, 448)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(l0)+212)) = 224
	}
	m.StepsLeft = a
	return
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, c, g, k, h, l, d, n, i, o, p int32
	_ = o
	e = 3
	f = l2 << (uint(e) % 32)
	j = m.G0
	c = j - 16
	m.G0 = c
	g = int32(uint32(f) >> (uint(e) % 32))
	m.StepsLeft = a - 1
	k = Fn5649(m, l0, l1, g)
	b = m.M
	a = m.StepsLeft
	h = f & 7
	if h == 0 {
	} else {
		if k != 0 {
		} else {
			l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
			d = l << (uint(h) % 32)
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
			i = int32(int64(d) | int64(n))
			if 255 < uint32(d) {
				*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(i)
				m.StepsLeft = a - 1
				o = Fn5649(m, l0, c+15, 1)
				b = m.M
				a = m.StepsLeft
				p = int32(uint32(d) >> 8)
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(p)
			} else {
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(i)
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn5657(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	m.StepsLeft = a - 1
	d = Fn5650(m, l1, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		m.StepsLeft = a - 1
		f = Fn5651(m, l1, l0, int32(uint32(e)>>3))
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn5658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	*(*int32)(unsafe.Add(b, uint32(l1))) = 101
	m.StepsLeft = a - 1
	c = Fn5824(m, l0, l2, 8534012)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn5660(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = 6
	m.StepsLeft = a - 1
	d = Fn5648(m, l0, 1088, 512)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(l0)+212)) = 256
	}
	m.StepsLeft = a
	return
}
func Fn5661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, c, g, k, h, l, d, n, i, o, p int32
	_ = o
	e = 3
	f = l2 << (uint(e) % 32)
	j = m.G0
	c = j - 16
	m.G0 = c
	g = int32(uint32(f) >> (uint(e) % 32))
	m.StepsLeft = a - 1
	k = Fn5649(m, l0, l1, g)
	b = m.M
	a = m.StepsLeft
	h = f & 7
	if h == 0 {
	} else {
		if k != 0 {
		} else {
			l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
			d = l << (uint(h) % 32)
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
			i = int32(int64(d) | int64(n))
			if 255 < uint32(d) {
				*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(i)
				m.StepsLeft = a - 1
				o = Fn5649(m, l0, c+15, 1)
				b = m.M
				a = m.StepsLeft
				p = int32(uint32(d) >> 8)
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(p)
			} else {
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(i)
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn5662(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	m.StepsLeft = a - 1
	d = Fn5650(m, l1, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		m.StepsLeft = a - 1
		f = Fn5651(m, l1, l0, int32(uint32(e)>>3))
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn5663(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = 6
	m.StepsLeft = a - 1
	d = Fn5648(m, l0, 832, 768)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(l0)+212)) = 384
	}
	m.StepsLeft = a
	return
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, c, g, k, h, l, d, n, i, o, p int32
	_ = o
	e = 3
	f = l2 << (uint(e) % 32)
	j = m.G0
	c = j - 16
	m.G0 = c
	g = int32(uint32(f) >> (uint(e) % 32))
	m.StepsLeft = a - 1
	k = Fn5649(m, l0, l1, g)
	b = m.M
	a = m.StepsLeft
	h = f & 7
	if h == 0 {
	} else {
		if k != 0 {
		} else {
			l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
			d = l << (uint(h) % 32)
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
			i = int32(int64(d) | int64(n))
			if 255 < uint32(d) {
				*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(i)
				m.StepsLeft = a - 1
				o = Fn5649(m, l0, c+15, 1)
				b = m.M
				a = m.StepsLeft
				p = int32(uint32(d) >> 8)
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(p)
			} else {
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(i)
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn5665(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	m.StepsLeft = a - 1
	d = Fn5650(m, l1, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		m.StepsLeft = a - 1
		f = Fn5651(m, l1, l0, int32(uint32(e)>>3))
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn5666(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = 6
	m.StepsLeft = a - 1
	d = Fn5648(m, l0, 576, 1024)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(l0)+212)) = 512
	}
	m.StepsLeft = a
	return
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, c, g, k, h, l, d, n, i, o, p int32
	_ = o
	e = 3
	f = l2 << (uint(e) % 32)
	j = m.G0
	c = j - 16
	m.G0 = c
	g = int32(uint32(f) >> (uint(e) % 32))
	m.StepsLeft = a - 1
	k = Fn5649(m, l0, l1, g)
	b = m.M
	a = m.StepsLeft
	h = f & 7
	if h == 0 {
	} else {
		if k != 0 {
		} else {
			l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
			d = l << (uint(h) % 32)
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
			i = int32(int64(d) | int64(n))
			if 255 < uint32(d) {
				*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(i)
				m.StepsLeft = a - 1
				o = Fn5649(m, l0, c+15, 1)
				b = m.M
				a = m.StepsLeft
				p = int32(uint32(d) >> 8)
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(p)
			} else {
				*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(i)
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn5668(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	m.StepsLeft = a - 1
	d = Fn5650(m, l1, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		m.StepsLeft = a - 1
		f = Fn5651(m, l1, l0, int32(uint32(e)>>3))
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn5669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn5674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn5686(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var a, d int32
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == 64 {
			break
		}
		d = *(*int32)(unsafe.Add(c, uint32(l1+a)))
		*(*int32)(unsafe.Add(c, uint32(l0+a))) = d
		a = a + 4
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5687(m *base.Module, l0 int32, l1 int32) {
	base.MemoryFill(m, l0, int32(0), int32(168))
	return
}
func Fn5695(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	var d, e int64
	m.StepsLeft = a - 1
	Fn5696(m, l1)
	c = m.M
	a = m.StepsLeft
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == 16 {
			break
		}
		d = *(*int64)(unsafe.Add(c, uint32(l1+b&-8)))
		e = int64(uint64(d) >> (uint(base.I64_extend_i32_u(b<<3)) % 64))
		*(*uint8)(unsafe.Add(c, uint32(l0+b))) = uint8(e)
		b = b + 1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.StepsLeft = a
	return
}
func Fn5698(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	var d, e int64
	m.StepsLeft = a - 1
	Fn5696(m, l1)
	c = m.M
	a = m.StepsLeft
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == 20 {
			break
		}
		d = *(*int64)(unsafe.Add(c, uint32(l1+b&-8)))
		e = int64(uint64(d) >> (uint(base.I64_extend_i32_u(b<<3)) % 64))
		*(*uint8)(unsafe.Add(c, uint32(l0+b))) = uint8(e)
		b = b + 1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.StepsLeft = a
	return
}
func Fn5699(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	var d, e int64
	m.StepsLeft = a - 1
	Fn5696(m, l1)
	c = m.M
	a = m.StepsLeft
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == 24 {
			break
		}
		d = *(*int64)(unsafe.Add(c, uint32(l1+b&-8)))
		e = int64(uint64(d) >> (uint(base.I64_extend_i32_u(b<<3)) % 64))
		*(*uint8)(unsafe.Add(c, uint32(l0+b))) = uint8(e)
		b = b + 1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.StepsLeft = a
	return
}
func Fn5701(m *base.Module, l0 int32, l1 int32) {
	base.MemoryFill(m, l0, int32(0), int32(108))
	return
}
func Fn5707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 10360384
	return
}
func Fn5708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 10364480
	return
}
func Fn5714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn5716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return 0
}
func Fn5718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
}
func Fn5724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return 0
}
func Fn5725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2128831035
	return
}
func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	d := m.M
	var e, b, c, f int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	b = l1
	c = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(l1+l2) <= uint32(b) {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
		b = b + 1
		c = c*16777619 ^ f
		continue
		break
	}
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = a
	return
}
func Fn5728(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	d := m.M
	var c, b, e int32
	c = l0
	b = 3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == -1 {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(l1+b))))
		*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(e)
		c = c + 1
		b = b + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	d := m.M
	var e, b, c, f int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	b = l1
	c = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(l1+l2) <= uint32(b) {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
		b = b + 1
		c = (c ^ f) * 16777619
		continue
		break
	}
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = a
	return
}
func Fn5730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3750763034362895579
	return
}
func Fn5731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	d := m.M
	var e, c, f int64
	var b int32
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	b = l1
	c = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(l1+l2) <= uint32(b) {
			break
		}
		f = int64(*(*uint8)(unsafe.Add(d, uint32(b))))
		b = b + 1
		c = c*1099511628211 ^ f
		continue
		break
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = a
	return
}
func Fn5733(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	d := m.M
	var c, b, e int32
	c = l0
	b = 7
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == -1 {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(l1+b))))
		*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(e)
		c = c + 1
		b = b + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	d := m.M
	var e, c, f int64
	var b int32
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	b = l1
	c = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(l1+l2) <= uint32(b) {
			break
		}
		f = int64(*(*uint8)(unsafe.Add(d, uint32(b))))
		b = b + 1
		c = (c ^ f) * 1099511628211
		continue
		break
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = a
	return
}
func Fn5735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn5745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var aj, O, P, k, Q, A, B, f, l, n, C, o, p, ak, D, R int32
	var S, T, U, V, c, q, d, r, e, s, g, E, W, h, F, G int32
	var X, Y, i, H, I, Z, aa, ab, j, J, K, ac, ad, t, u, v int32
	var w, x, y, L, z, al, N, ae, af, ag, ah, ai int32
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = aj + l2
	O = l0 + 4
	P = 0
	k = *(*int32)(unsafe.Add(b, uint32(O)))
	Q = 3
	A = k & Q
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = (P - l1) & Q
	if f == P {
		c = l1
		q = l2
		d = k
		r = A
		e = B
	} else {
		if l2 < f {
			c = l1
			q = l2
			d = k
			r = A
			e = B
		} else {
			l = k
			n = A
			C = B
			o = f
			p = l1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if o == 0 {
					break
				}
				ak = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
				D = ak<<24 | int32(uint32(l)>>8)
				R = 1
				S = p + R
				T = o + -1
				U = n + R
				if U != 4 {
					l = D
					n = U
					o = T
					p = S
					continue
				}
				V = (int32(uint32(D*-862048943)>>17) | D*380141568) * 461845907
				l = V
				n = 0
				C = base.I32_rotl(V^C, int32(13))*5 + -430675100
				o = T
				p = S
				continue
				break
			}
			c = l1 + f
			q = l2 - f
			d = l
			r = n
			e = C
		}
	}
	s = c + q&-4
	switch r {
	default:
		g = c
		E = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(g) {
				t = g
				u = d
				v = E
				break
			}
			W = *(*int32)(unsafe.Add(b, uint32(g)))
			g = g + 4
			E = base.I32_rotl((int32(uint32(W*-862048943)>>17)|W*380141568)*461845907^E, int32(13))*5 + -430675100
			continue
			break
		}
	case 1:
		h = c
		F = d
		G = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(h) {
				t = h
				u = F
				v = G
				break
			}
			X = *(*int32)(unsafe.Add(b, uint32(h)))
			Y = int32(uint32(F)>>24) | X<<8
			h = h + 4
			F = X
			G = base.I32_rotl((int32(uint32(Y*-862048943)>>17)|Y*380141568)*461845907^G, int32(13))*5 + -430675100
			continue
			break
		}
	case 2:
		i = c
		H = d
		I = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(i) {
				t = i
				u = H
				v = I
				break
			}
			Z = 16
			aa = *(*int32)(unsafe.Add(b, uint32(i)))
			ab = int32(uint32(H)>>(uint(Z)%32)) | aa<<(uint(Z)%32)
			i = i + 4
			H = aa
			I = base.I32_rotl((int32(uint32(ab*-862048943)>>17)|ab*380141568)*461845907^I, int32(13))*5 + -430675100
			continue
			break
		}
	case 3:
		j = c
		J = d
		K = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(j) {
				t = j
				u = J
				v = K
				break
			}
			ac = *(*int32)(unsafe.Add(b, uint32(j)))
			ad = int32(uint32(J)>>8) | ac<<24
			j = j + 4
			J = ac
			K = base.I32_rotl((int32(uint32(ad*-862048943)>>17)|ad*380141568)*461845907^K, int32(13))*5 + -430675100
			continue
			break
		}
	}
	w = t
	x = u
	y = r
	L = v
	z = q & 3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if z == 0 {
			break
		}
		al = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
		N = al<<24 | int32(uint32(x)>>8)
		ae = 1
		af = w + ae
		ag = z + -1
		ah = y + ae
		if ah != 4 {
			w = af
			x = N
			y = ah
			z = ag
			continue
		}
		ai = (int32(uint32(N*-862048943)>>17) | N*380141568) * 461845907
		w = af
		x = ai
		y = 0
		L = base.I32_rotl(ai^L, int32(13))*5 + -430675100
		z = ag
		continue
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	*(*int32)(unsafe.Add(b, uint32(O))) = x&-256 | y
	m.StepsLeft = a
	return
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	return 0
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var f8, u, c8, ai, bs, bt, bu, bv, bw, bx, by, bz, aj, d, R, v int32
	var S, T, U, n, V, o, W, p, X, ak, bA, al, bB, am, bC, bD int32
	var bE, bF, Y, c9, da, an, f9, ga, gb, gc, gd, db, dc, dd, de, df int32
	var dg, dh, di, dj, ao, dk, dl, dm, dn, ap, aq, ar, as, do, c, at int32
	var e, w, f, g, h, i, j, k, l, x, y, bG, dp, bH, dq, bI int32
	var dr, bJ, ds, bK, au, bL, av, bM, aw, bN, bO, bP, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, ax, dG, dH, dI, Z, ay, z int32
	var bQ, dJ, bR, dK, bS, dL, bT, bU, bV, az, bW, aA, bX, aB, bY, bZ int32
	var b0, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var aC, d1, d2, d3, d4, A, b1, d5, b2, d6, b3, d7, b4, aD, b5, aE int32
	var b6, aF, b7, aG, b8, b9, ca, d8, d9, ea, eb, ec, ed, ee, aH, ef int32
	var eg, eh, ei, ge, ej, ek, el, em, aI, aJ, B, cb, en, cc, eo, cd int32
	var ce, cf, aK, cg, aL, ch, aM, ci, aN, cj, ck, cl, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, aO, eB, eC, eD, eE, eF, eG, aP int32
	var aQ, C, cm, cn, co, aR, cp, aS, cq, aT, cr, aU, cs, aV, ct, aW int32
	var cu, cv, cw, eH, eI, eJ, eK, eL, eM, eN, eO, eP, aX, eQ, eR, eS int32
	var eT, eU, aY, aZ, D, cx, eV, cy, cz, cA, a0, cB, a1, cC, a2, cD int32
	var a3, cE, a4, cF, cG, cH, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, a5, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, E int32
	var cI, fk, cJ, a6, cK, a7, cL, a8, cM, a9, cN, ba, cO, bb, cP, cQ int32
	var cR, fl, fm, fn, fo, fp, fq, fr, fs, bc, gf, gg, gh, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, F, cS, fE, cT, fF, cU, bd, cV int32
	var be, cW, bf, cX, bg, cY, bh, cZ, c0, c1, fG, fH, fI, fJ, fK, bi int32
	var fL, fM, fN, fO, gi, gj, fP, fQ, fR, H, I, J, K, L, N, O int32
	var P, Q, q, aa, G, ab, ac, ad, r, ae, s, af, t, ag, bj, c2 int32
	var bk, c3, bl, c4, c5, c6, c7, ah, fS, fT, bm, gk, gl, gm, gn, gp int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, bn, f3, f4, f5, f6, bo, bp int32
	var bq, br, f7 int32
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f8 + l2
	u = l0 + 16
	c8 = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = ai & 15
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = (c8 - l1) & 3
	if aj == c8 {
		c = l1
		at = l2
		e = ai
		w = bs
		f = bt
		g = bu
		h = bv
		i = bw
		j = bx
		k = by
		l = bz
		goto d
	}
	if l2 < aj {
		c = l1
		at = l2
		e = ai
		w = bs
		f = bt
		g = bu
		h = bv
		i = bw
		j = bx
		k = by
		l = bz
		goto d
	}
	R = l1
	S = ai
	U = bs
	V = bt
	W = bu
	X = bv
	bA = bw
	bB = bx
	bC = by
	bE = bz
	Y = aj
	d = R
	v = S
	T = U
	n = V
	o = W
	p = X
	ak = bA
	al = bB
	am = bC
	bD = bE
	bF = Y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = 0 - bF
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 1
	an = c9 + da
	if an == da {
		goto k
	}
	switch T {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto m
	case 8, 9, 10, 11:
		goto n
	case 12, 13, 14:
		goto o
	case 15:
		goto p
	default:
		c9 = an
		goto j
	}
q:
	m.StepsLeft = b
	return
d:
	x = c + at&-16
	switch w {
	case 0:
		goto r
	case 1, 2, 3:
		goto s
	case 4:
		goto t
	case 5, 6, 7:
		goto u
	case 8:
		fv = c
		fw = e
		fx = f
		fy = g
		fz = h
		fA = i
		fB = j
		fC = k
		fD = l
		goto f
	case 9, 10, 11:
		goto v
	case 12:
		fb = c
		fc = e
		fd = f
		fe = g
		ff = h
		fg = i
		fh = j
		fi = k
		fj = l
		goto g
	default:
	}
	eG = w << 3
	aP = 128 - eG
	aQ = eG + -96
	cm = c
	co = e
	cp = f
	cq = g
	cr = h
	cs = i
	ct = j
	cu = k
	cw = l
	C = cm
	cn = co
	aR = cp
	aS = cq
	aT = cr
	aU = cs
	aV = ct
	aW = cu
	cv = cw
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(C) {
		H = C
		I = cn
		J = aR
		K = aS
		L = aT
		N = aU
		O = aV
		P = aW
		Q = cv
		goto a
	}
	eH = 597399067
	eI = 17
	eJ = -1425107063
	eK = *(*int32)(unsafe.Add(a, uint32(C+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(C)))
	eM = 951274213
	eN = 15
	eO = -1578923117
	eP = 16
	aX = 5
	eQ = *(*int32)(unsafe.Add(a, uint32(C+12)))
	eR = *(*int32)(unsafe.Add(a, uint32(C+8)))
	eS = int32(int64(int32(uint32(cn)>>(uint(aP)%32))) | int64(eL<<(uint(aQ)%32)))
	eT = (base.I32_rotl(cv^(int32(uint32(aT*eH)>>(uint(eI)%32))|aT*-888307712)*eJ, int32(19))+aW)*aX + 1444728091
	cm = C + eP
	co = eQ
	cp = int32(int64(eQ<<(uint(aQ)%32)) | int64(int32(uint32(eR)>>(uint(aP)%32))))
	cq = int32(int64(eR<<(uint(aQ)%32)) | int64(int32(uint32(eK)>>(uint(aP)%32))))
	cr = int32(int64(eK<<(uint(aQ)%32)) | int64(int32(uint32(eL)>>(uint(aP)%32))))
	cs = (base.I32_rotl((int32(uint32(eS*eO)>>14)|eS*776732672)*eH^aU, int32(13))+eT)*aX + 850148119
	ct = (base.I32_rotl(aV^(int32(uint32(aR*eM)>>(uint(eN)%32))|aR*-1781923840)*eO, eN)+aU)*aX + -1764942795
	cu = (base.I32_rotl(aW^(int32(uint32(aS*eJ)>>(uint(eP)%32))|aS*-1752629248)*eM, eI)+aV)*aX + 197830471
	cw = eT
	C = cm
	cn = co
	aR = cp
	aS = cq
	aT = cr
	aU = cs
	aV = ct
	aW = cu
	cv = cw
	goto w
b:
	do = 1
	R = d + do
	S = ap
	U = T + do
	V = aq
	W = ar
	X = as
	Y = 0 - an
	d = R
	v = S
	T = U
	n = V
	o = W
	p = X
	bF = Y
	goto e
k:
	c = d
	at = l2 - aj
	e = v
	w = T
	f = n
	g = o
	h = p
	i = ak
	j = al
	k = am
	l = bD
	goto d
p:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	db = 597399067
	dc = 17
	dd = -1425107063
	de = (int32(uint32(p*db)>>(uint(dc)%32)) | p*-888307712) * dd
	df = 951274213
	dg = 15
	dh = -1578923117
	di = (int32(uint32(n*df)>>(uint(dg)%32)) | n*-1781923840) * dh
	dj = (int32(uint32(o*dd)>>16) | o*-1752629248) * df
	ao = 5
	dk = 0
	dl = gd<<24 | int32(uint32(v)>>8)
	dm = (int32(uint32(dl*dh)>>14) | dl*776732672) * db
	dn = (base.I32_rotl(bD^de, int32(19))+am)*ao + 1444728091
	R = d + 1
	S = dm
	U = dk
	V = di
	W = dj
	X = de
	bA = (base.I32_rotl(dm^ak, int32(13))+dn)*ao + 850148119
	bB = (base.I32_rotl(al^di, dg)+ak)*ao + -1764942795
	bC = (base.I32_rotl(am^dj, dc)+al)*ao + 197830471
	bE = dn
	Y = dk - an
	d = R
	v = S
	T = U
	n = V
	o = W
	p = X
	ak = bA
	al = bB
	am = bC
	bD = bE
	bF = Y
	goto e
o:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = gc<<24 | int32(uint32(v)>>8)
	aq = n
	ar = o
	as = p
	goto b
n:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = v
	aq = gb<<24 | int32(uint32(n)>>8)
	ar = o
	as = p
	goto b
m:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = v
	aq = n
	ar = ga<<24 | int32(uint32(o)>>8)
	as = p
	goto b
l:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = v
	aq = n
	ar = o
	as = f9<<24 | int32(uint32(p)>>8)
	goto b
a:
	aa = H
	ab = I
	ad = w
	ae = J
	af = K
	ag = L
	c2 = N
	c3 = O
	c4 = P
	c6 = Q
	ah = at & 15
	q = aa
	G = ab
	ac = ad
	r = ae
	s = af
	t = ag
	bj = c2
	bk = c3
	bl = c4
	c5 = c6
	c7 = ah
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = 0 - c7
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	bm = fS + fT
	if bm == fT {
		goto y
	}
	switch ac {
	case 0, 1, 2, 3:
		goto i
	case 4, 5, 6, 7:
		goto z
	case 8, 9, 10, 11:
		goto A
	case 12, 13, 14:
		goto B
	case 15:
		goto C
	default:
		fS = bm
		goto x
	}
f:
	cS = fv
	cT = fw
	cU = fx
	cV = fy
	cW = fz
	cX = fA
	cY = fB
	cZ = fC
	c1 = fD
	F = cS
	fE = cT
	fF = cU
	bd = cV
	be = cW
	bf = cX
	bg = cY
	bh = cZ
	c0 = c1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(F) {
		H = F
		I = fE
		J = fF
		K = bd
		L = be
		N = bf
		O = bg
		P = bh
		Q = c0
		goto a
	}
	fG = 597399067
	fH = 17
	fI = -1425107063
	fJ = 16
	fK = 951274213
	bi = 5
	fL = *(*int32)(unsafe.Add(a, uint32(F)))
	fM = 15
	fN = -1578923117
	fO = (int32(uint32(fL*fK)>>(uint(fM)%32)) | fL*-1781923840) * fN
	gi = *(*int32)(unsafe.Add(a, uint32(F+12)))
	gj = *(*int32)(unsafe.Add(a, uint32(F+8)))
	fP = *(*int32)(unsafe.Add(a, uint32(F+4)))
	fQ = (int32(uint32(fP*fN)>>14) | fP*776732672) * fG
	fR = (base.I32_rotl(c0^(int32(uint32(be*fG)>>(uint(fH)%32))|be*-888307712)*fI, int32(19))+bh)*bi + 1444728091
	cS = F + fJ
	cT = fQ
	cU = fO
	cV = gi
	cW = gj
	cX = (base.I32_rotl(fQ^bf, int32(13))+fR)*bi + 850148119
	cY = (base.I32_rotl(fO^bg, fM)+bf)*bi + -1764942795
	cZ = (base.I32_rotl(bh^(int32(uint32(bd*fI)>>(uint(fJ)%32))|bd*-1752629248)*fK, fH)+bg)*bi + 197830471
	c1 = fR
	F = cS
	fE = cT
	fF = cU
	bd = cV
	be = cW
	bf = cX
	bg = cY
	bh = cZ
	c0 = c1
	goto D
g:
	cI = fb
	cJ = fc
	cK = fd
	cL = fe
	cM = ff
	cN = fg
	cO = fh
	cP = fi
	cR = fj
	E = cI
	fk = cJ
	a6 = cK
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	bb = cP
	cQ = cR
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(E) {
		H = E
		I = fk
		J = a6
		K = a7
		L = a8
		N = a9
		O = ba
		P = bb
		Q = cQ
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(E)))
	fm = 597399067
	fn = 17
	fo = -1425107063
	fp = 951274213
	fq = 15
	fr = -1578923117
	fs = 16
	bc = 5
	gf = *(*int32)(unsafe.Add(a, uint32(E+12)))
	gg = *(*int32)(unsafe.Add(a, uint32(E+8)))
	gh = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ft = (int32(uint32(fl*fr)>>14) | fl*776732672) * fm
	fu = (base.I32_rotl(cQ^(int32(uint32(a8*fm)>>(uint(fn)%32))|a8*-888307712)*fo, int32(19))+bb)*bc + 1444728091
	cI = E + fs
	cJ = ft
	cK = gf
	cL = gg
	cM = gh
	cN = (base.I32_rotl(ft^a9, int32(13))+fu)*bc + 850148119
	cO = (base.I32_rotl(ba^(int32(uint32(a6*fp)>>(uint(fq)%32))|a6*-1781923840)*fr, fq)+a9)*bc + -1764942795
	cP = (base.I32_rotl(bb^(int32(uint32(a7*fo)>>(uint(fs)%32))|a7*-1752629248)*fp, fn)+ba)*bc + 197830471
	cR = fu
	E = cI
	fk = cJ
	a6 = cK
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	bb = cP
	cQ = cR
	goto E
v:
	eU = w << 3
	aY = 96 - eU
	aZ = eU + -64
	cx = c
	cy = e
	cA = f
	cB = g
	cC = h
	cD = i
	cE = j
	cF = k
	cH = l
	D = cx
	eV = cy
	cz = cA
	a0 = cB
	a1 = cC
	a2 = cD
	a3 = cE
	a4 = cF
	cG = cH
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(D) {
		fb = D
		fc = eV
		fd = cz
		fe = a0
		ff = a1
		fg = a2
		fh = a3
		fi = a4
		fj = cG
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	eX = int32(int64(eW<<(uint(aZ)%32)) | int64(int32(uint32(cz)>>(uint(aY)%32))))
	eY = 951274213
	eZ = 15
	e0 = -1578923117
	e1 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	e2 = int32(int64(e1<<(uint(aZ)%32)) | int64(int32(uint32(eW)>>(uint(aY)%32))))
	e3 = 597399067
	e4 = (int32(uint32(e2*e0)>>14) | e2*776732672) * e3
	e5 = 17
	e6 = -1425107063
	a5 = 5
	e7 = (base.I32_rotl(cG^(int32(uint32(a1*e3)>>(uint(e5)%32))|a1*-888307712)*e6, int32(19))+a4)*a5 + 1444728091
	e8 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	e9 = 16
	fa = *(*int32)(unsafe.Add(a, uint32(D+12)))
	cx = D + e9
	cy = e4
	cA = fa
	cB = int32(int64(fa<<(uint(aZ)%32)) | int64(int32(uint32(e8)>>(uint(aY)%32))))
	cC = int32(int64(e8<<(uint(aZ)%32)) | int64(int32(uint32(e1)>>(uint(aY)%32))))
	cD = (base.I32_rotl(e4^a2, int32(13))+e7)*a5 + 850148119
	cE = (base.I32_rotl((int32(uint32(eX*eY)>>(uint(eZ)%32))|eX*-1781923840)*e0^a3, eZ)+a2)*a5 + -1764942795
	cF = (base.I32_rotl(a4^(int32(uint32(a0*e6)>>(uint(e9)%32))|a0*-1752629248)*eY, e5)+a3)*a5 + 197830471
	cH = e7
	D = cx
	eV = cy
	cz = cA
	a0 = cB
	a1 = cC
	a2 = cD
	a3 = cE
	a4 = cF
	cG = cH
	goto F
u:
	em = w << 3
	aI = 64 - em
	aJ = em + -32
	cb = c
	cc = e
	cd = f
	cf = g
	cg = h
	ch = i
	ci = j
	cj = k
	cl = l
	B = cb
	en = cc
	eo = cd
	ce = cf
	aK = cg
	aL = ch
	aM = ci
	aN = cj
	ck = cl
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(B) {
		fv = B
		fw = en
		fx = eo
		fy = ce
		fz = aK
		fA = aL
		fB = aM
		fC = aN
		fD = ck
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	eq = int32(int64(ep<<(uint(aJ)%32)) | int64(int32(uint32(ce)>>(uint(aI)%32))))
	er = -1425107063
	es = 16
	et = 951274213
	eu = 17
	ev = 597399067
	ew = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ex = int32(int64(ew<<(uint(aJ)%32)) | int64(int32(uint32(ep)>>(uint(aI)%32))))
	ey = 15
	ez = -1578923117
	eA = (int32(uint32(ex*et)>>(uint(ey)%32)) | ex*-1781923840) * ez
	aO = 5
	eB = *(*int32)(unsafe.Add(a, uint32(B+12)))
	eC = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eD = int32(int64(eC<<(uint(aJ)%32)) | int64(int32(uint32(ew)>>(uint(aI)%32))))
	eE = (int32(uint32(eD*ez)>>14) | eD*776732672) * ev
	eF = (base.I32_rotl(ck^(aK*-888307712|int32(uint32(aK*ev)>>(uint(eu)%32)))*er, int32(19))+aN)*aO + 1444728091
	cb = B + es
	cc = eE
	cd = eA
	cf = eB
	cg = int32(int64(eB<<(uint(aJ)%32)) | int64(int32(uint32(eC)>>(uint(aI)%32))))
	ch = (base.I32_rotl(eE^aL, int32(13))+eF)*aO + 850148119
	ci = (base.I32_rotl(eA^aM, ey)+aL)*aO + -1764942795
	cj = (base.I32_rotl((int32(uint32(eq*er)>>(uint(es)%32))|eq*-1752629248)*et^aN, eu)+aM)*aO + 197830471
	cl = eF
	B = cb
	en = cc
	eo = cd
	ce = cf
	aK = cg
	aL = ch
	aM = ci
	aN = cj
	ck = cl
	goto G
t:
	b1 = c
	b2 = e
	b3 = f
	b4 = g
	b5 = h
	b6 = i
	b7 = j
	b8 = k
	ca = l
	A = b1
	d5 = b2
	d6 = b3
	d7 = b4
	aD = b5
	aE = b6
	aF = b7
	aG = b8
	b9 = ca
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(A) {
		H = A
		I = d5
		J = d6
		K = d7
		L = aD
		N = aE
		O = aF
		P = aG
		Q = b9
		goto a
	}
	d8 = 597399067
	d9 = 17
	ea = -1425107063
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = 16
	ed = 951274213
	ee = (int32(uint32(eb*ea)>>(uint(ec)%32)) | eb*-1752629248) * ed
	aH = 5
	ef = *(*int32)(unsafe.Add(a, uint32(A+4)))
	eg = 15
	eh = -1578923117
	ei = (int32(uint32(ef*ed)>>(uint(eg)%32)) | ef*-1781923840) * eh
	ge = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ej = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ek = (int32(uint32(ej*eh)>>14) | ej*776732672) * d8
	el = (base.I32_rotl(b9^(int32(uint32(aD*d8)>>(uint(d9)%32))|aD*-888307712)*ea, int32(19))+aG)*aH + 1444728091
	b1 = A + ec
	b2 = ek
	b3 = ei
	b4 = ee
	b5 = ge
	b6 = (base.I32_rotl(ek^aE, int32(13))+el)*aH + 850148119
	b7 = (base.I32_rotl(ei^aF, eg)+aE)*aH + -1764942795
	b8 = (base.I32_rotl(ee^aG, d9)+aF)*aH + 197830471
	ca = el
	A = b1
	d5 = b2
	d6 = b3
	d7 = b4
	aD = b5
	aE = b6
	aF = b7
	aG = b8
	b9 = ca
	goto H
s:
	Z = w << 3
	ay = 32 - Z
	bQ = c
	bR = e
	bS = f
	bT = g
	bV = h
	bW = i
	bX = j
	bY = k
	b0 = l
	z = bQ
	dJ = bR
	dK = bS
	dL = bT
	bU = bV
	az = bW
	aA = bX
	aB = bY
	bZ = b0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(z) {
		H = z
		I = dJ
		J = dK
		K = dL
		L = bU
		N = az
		O = aA
		P = aB
		Q = bZ
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	dN = int32(int64(dM<<(uint(Z)%32)) | int64(int32(uint32(bU)>>(uint(ay)%32))))
	dO = 597399067
	dP = 17
	dQ = -1425107063
	dR = *(*int32)(unsafe.Add(a, uint32(z+8)))
	dS = *(*int32)(unsafe.Add(a, uint32(z+4)))
	dT = int32(int64(dR<<(uint(Z)%32)) | int64(int32(uint32(dS)>>(uint(ay)%32))))
	dU = 951274213
	dV = 15
	dW = -1578923117
	dX = (int32(uint32(dT*dU)>>(uint(dV)%32)) | dT*-1781923840) * dW
	dY = int32(int64(dS<<(uint(Z)%32)) | int64(int32(uint32(dM)>>(uint(ay)%32))))
	dZ = 16
	d0 = (int32(uint32(dY*dQ)>>(uint(dZ)%32)) | dY*-1752629248) * dU
	aC = 5
	d1 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	d2 = int32(int64(d1<<(uint(Z)%32)) | int64(int32(uint32(dR)>>(uint(ay)%32))))
	d3 = (int32(uint32(d2*dW)>>14) | d2*776732672) * dO
	d4 = (base.I32_rotl((int32(uint32(dN*dO)>>(uint(dP)%32))|dN*-888307712)*dQ^bZ, int32(19))+aB)*aC + 1444728091
	bQ = z + dZ
	bR = d3
	bS = dX
	bT = d0
	bV = d1
	bW = (base.I32_rotl(d3^az, int32(13))+d4)*aC + 850148119
	bX = (base.I32_rotl(dX^aA, dV)+az)*aC + -1764942795
	bY = (base.I32_rotl(d0^aB, dP)+aA)*aC + 197830471
	b0 = d4
	z = bQ
	dJ = bR
	dK = bS
	dL = bT
	bU = bV
	az = bW
	aA = bX
	aB = bY
	bZ = b0
	goto I
r:
	bG = c
	bH = e
	bI = f
	bJ = g
	bK = h
	bL = i
	bM = j
	bN = k
	bP = l
	y = bG
	dp = bH
	dq = bI
	dr = bJ
	ds = bK
	au = bL
	av = bM
	aw = bN
	bO = bP
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(y) {
		H = y
		I = dp
		J = dq
		K = dr
		L = ds
		N = au
		O = av
		P = aw
		Q = bO
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	du = 597399067
	dv = 17
	dw = -1425107063
	dx = (int32(uint32(dt*du)>>(uint(dv)%32)) | dt*-888307712) * dw
	dy = *(*int32)(unsafe.Add(a, uint32(y+8)))
	dz = 951274213
	dA = 15
	dB = -1578923117
	dC = (int32(uint32(dy*dz)>>(uint(dA)%32)) | dy*-1781923840) * dB
	dD = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dE = 16
	dF = (int32(uint32(dD*dw)>>(uint(dE)%32)) | dD*-1752629248) * dz
	ax = 5
	dG = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dH = (int32(uint32(dG*dB)>>14) | dG*776732672) * du
	dI = (base.I32_rotl(dx^bO, int32(19))+aw)*ax + 1444728091
	bG = y + dE
	bH = dH
	bI = dC
	bJ = dF
	bK = dx
	bL = (base.I32_rotl(dH^au, int32(13))+dI)*ax + 850148119
	bM = (base.I32_rotl(dC^av, dA)+au)*ax + -1764942795
	bN = (base.I32_rotl(dF^aw, dv)+av)*ax + 197830471
	bP = dI
	y = bG
	dp = bH
	dq = bI
	dr = bJ
	ds = bK
	au = bL
	av = bM
	aw = bN
	bO = bP
	goto J
c:
	f7 = 1
	aa = q + f7
	ab = bo
	ad = ac + f7
	ae = bp
	af = bq
	ag = br
	ah = 0 - bm
	q = aa
	G = ab
	ac = ad
	r = ae
	s = af
	t = ag
	c7 = ah
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = c5
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G&-256 | ac
	goto q
C:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	fU = 597399067
	fV = 17
	fW = -1425107063
	fX = (int32(uint32(t*fU)>>(uint(fV)%32)) | t*-888307712) * fW
	fY = 951274213
	fZ = 15
	f0 = -1578923117
	f1 = (int32(uint32(r*fY)>>(uint(fZ)%32)) | r*-1781923840) * f0
	f2 = (int32(uint32(s*fW)>>16) | s*-1752629248) * fY
	bn = 5
	f3 = 0
	f4 = gp<<24 | int32(uint32(G)>>8)
	f5 = (int32(uint32(f4*f0)>>14) | f4*776732672) * fU
	f6 = (base.I32_rotl(c5^fX, int32(19))+bl)*bn + 1444728091
	aa = q + 1
	ab = f5
	ad = f3
	ae = f1
	af = f2
	ag = fX
	c2 = (base.I32_rotl(f5^bj, int32(13))+f6)*bn + 850148119
	c3 = (base.I32_rotl(bk^f1, fZ)+bj)*bn + -1764942795
	c4 = (base.I32_rotl(bl^f2, fV)+bk)*bn + 197830471
	c6 = f6
	ah = f3 - bm
	q = aa
	G = ab
	ac = ad
	r = ae
	s = af
	t = ag
	bj = c2
	bk = c3
	bl = c4
	c5 = c6
	c7 = ah
	goto h
B:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bo = gn<<24 | int32(uint32(G)>>8)
	bp = r
	bq = s
	br = t
	goto c
A:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bo = G
	bp = gm<<24 | int32(uint32(r)>>8)
	bq = s
	br = t
	goto c
z:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bo = G
	bp = r
	bq = gl<<24 | int32(uint32(s)>>8)
	br = t
	goto c
i:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bo = G
	bp = r
	bq = s
	br = gk<<24 | int32(uint32(t)>>8)
	goto c
	goto i
}
func Fn5751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = f
	return 0
}
func Fn5753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var bp, v, ae, Q, w, c, t, R, af, ag, x, ah, ai, d, y, h int32
	var z, i, aj, j, k, ak, l, A, e, u, S, al, am, B, an, ao int32
	var C, T, U, V, n, f, D, W, bq, br, bs, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, o, p, q, r, az, aA, E, X, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, Y, F, Z, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, G, H, aa, aY, aZ, a0, a1, a2, a3 int64
	var a4, bt, a5, a6, ab, I, J, ac, a7, a8, a9, ba, bb, bc, bd, be int64
	var K, L, N, O, s, g, P, ad, bu, bv, bw, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo int64
	bp = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = bp + l2
	v = l0 + 16
	ae = 0
	C = *(*int64)(unsafe.Add(b, uint32(v)+8))
	Q = base.I32_wrap_i64(C) & 15
	T = *(*int64)(unsafe.Add(b, uint32(v)))
	U = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	V = *(*int64)(unsafe.Add(b, uint32(l0)))
	w = (ae - l1) & 7
	if w == ae {
		d = l1
		y = l2
		o = C
		h = Q
		p = T
		q = U
		r = V
		goto b
	}
	if l2 < w {
		d = l1
		y = l2
		o = C
		h = Q
		p = T
		q = U
		r = V
		goto b
	}
	c = l1
	n = C
	t = Q
	f = T
	D = U
	W = V
	R = w
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 0 - R
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 1
	x = af + ag
	if x == ag {
		goto i
	}
	switch t {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto j
	case 8, 9, 10, 11, 12, 13, 14:
		goto k
	case 15:
		goto l
	default:
		af = x
		goto h
	}
m:
	m.StepsLeft = a
	return
b:
	z = d + y&-16
	switch h {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7:
		goto o
	case 8:
		goto p
	default:
	}
	ak = h << 3
	a5 = base.I64_extend_i32_u(ak + -64)
	a6 = base.I64_extend_i32_u(128 - ak)
	l = d
	ab = o
	I = p
	J = q
	ac = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(z) <= uint32(l) {
		A = l
		K = ab
		L = I
		N = J
		O = ac
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(l)))
	a8 = a7<<(uint(a5)%64) | int64(uint64(ab)>>(uint(a6)%64))
	a9 = 5545529020109919103
	ba = 31
	bb = -8663945395140668459
	bc = 5
	bd = (base.I64_rotl((int64(uint64(I*bb)>>33)|I*-8601547726154366976)*a9^ac, int64(27))+J)*bc + 1390208809
	be = *(*int64)(unsafe.Add(b, uint32(l+8)))
	l = l + 16
	ab = be
	I = be<<(uint(a5)%64) | int64(uint64(a7)>>(uint(a6)%64))
	J = (base.I64_rotl((int64(uint64(a8*a9)>>(uint(ba)%64))|a8*5659660229084708864)*bb^J, ba)+bd)*bc + 944331445
	ac = bd
	goto q
d:
	ai = 1
	c = c + ai
	n = ax
	t = t + ai
	f = ay
	R = 0 - x
	goto c
i:
	d = c
	y = l2 - w
	o = n
	h = t
	p = f
	q = D
	r = W
	goto b
l:
	bs = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ap = bs<<56 | int64(uint64(n)>>8)
	aq = 5545529020109919103
	ar = 31
	as = -8663945395140668459
	at = (int64(uint64(ap*aq)>>(uint(ar)%64)) | ap*5659660229084708864) * as
	au = (int64(uint64(f*as)>>33) | f*-8601547726154366976) * aq
	av = 5
	aw = (base.I64_rotl(au^W, int64(27))+D)*av + 1390208809
	ah = 0
	c = c + 1
	n = at
	t = ah
	f = au
	D = (base.I64_rotl(at^D, ar)+aw)*av + 944331445
	W = aw
	R = ah - x
	goto c
k:
	br = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ax = br<<56 | int64(uint64(n)>>8)
	ay = f
	goto d
j:
	bq = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ax = n
	ay = bq<<56 | int64(uint64(f)>>8)
	goto d
a:
	e = A
	s = K
	u = h
	g = L
	P = N
	ad = O
	S = y & 15
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 0 - S
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 1
	B = al + am
	if B == am {
		goto s
	}
	switch u {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14:
		goto t
	case 15:
		goto u
	default:
		al = B
		goto r
	}
p:
	k = d
	aX = o
	G = p
	H = q
	aa = r
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(z) <= uint32(k) {
		A = k
		K = aX
		L = G
		N = H
		O = aa
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(k)))
	aZ = 5545529020109919103
	a0 = 31
	a1 = -8663945395140668459
	a2 = (int64(uint64(aY*aZ)>>(uint(a0)%64)) | aY*5659660229084708864) * a1
	a3 = 5
	a4 = (base.I64_rotl((int64(uint64(G*a1)>>33)|G*-8601547726154366976)*aZ^aa, int64(27))+H)*a3 + 1390208809
	bt = *(*int64)(unsafe.Add(b, uint32(k+8)))
	k = k + 16
	aX = a2
	G = bt
	H = (base.I64_rotl(a2^H, a0)+a4)*a3 + 944331445
	aa = a4
	goto v
o:
	aj = h << 3
	aK = base.I64_extend_i32_u(aj)
	aL = base.I64_extend_i32_u(64 - aj)
	j = d
	aM = o
	Y = p
	F = q
	Z = r
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(z) <= uint32(j) {
		A = j
		K = aM
		L = Y
		N = F
		O = Z
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(j)))
	aO = aN<<(uint(aK)%64) | int64(uint64(Y)>>(uint(aL)%64))
	aP = -8663945395140668459
	aQ = 5545529020109919103
	aR = 5
	aS = (base.I64_rotl((int64(uint64(aO*aP)>>33)|aO*-8601547726154366976)*aQ^Z, int64(27))+F)*aR + 1390208809
	aT = *(*int64)(unsafe.Add(b, uint32(j+8)))
	aU = aT<<(uint(aK)%64) | int64(uint64(aN)>>(uint(aL)%64))
	aV = 31
	aW = (int64(uint64(aU*aQ)>>(uint(aV)%64)) | aU*5659660229084708864) * aP
	j = j + 16
	aM = aW
	Y = aT
	F = (aS+base.I64_rotl(aW^F, aV))*aR + 944331445
	Z = aS
	goto w
n:
	i = d
	az = o
	aA = p
	E = q
	X = r
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(z) <= uint32(i) {
		A = i
		K = az
		L = aA
		N = E
		O = X
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(i)))
	aC = -8663945395140668459
	aD = 5545529020109919103
	aE = (int64(uint64(aB*aC)>>33) | aB*-8601547726154366976) * aD
	aF = 5
	aG = (base.I64_rotl(aE^X, int64(27))+E)*aF + 1390208809
	aH = *(*int64)(unsafe.Add(b, uint32(i+8)))
	aI = 31
	aJ = (int64(uint64(aH*aD)>>(uint(aI)%64)) | aH*5659660229084708864) * aC
	i = i + 16
	az = aJ
	aA = aE
	E = (aG+base.I64_rotl(aJ^E, aI))*aF + 944331445
	X = aG
	goto x
g:
	ao = 1
	e = e + ao
	s = bn
	u = u + ao
	g = bo
	S = 0 - B
	goto e
s:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(b, uint32(l0))) = ad
	*(*int64)(unsafe.Add(b, uint32(v))) = g
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = s&-256 | base.I64_extend_i32_s(u)
	goto m
u:
	bw = int64(*(*uint8)(unsafe.Add(b, uint32(e))))
	bf = bw<<56 | int64(uint64(s)>>8)
	bg = 5545529020109919103
	bh = 31
	bi = -8663945395140668459
	bj = (int64(uint64(bf*bg)>>(uint(bh)%64)) | bf*5659660229084708864) * bi
	bk = (int64(uint64(g*bi)>>33) | g*-8601547726154366976) * bg
	bl = 5
	bm = (base.I64_rotl(bk^ad, int64(27))+P)*bl + 1390208809
	an = 0
	e = e + 1
	s = bj
	u = an
	g = bk
	P = (base.I64_rotl(bj^P, bh)+bm)*bl + 944331445
	ad = bm
	S = an - B
	goto e
t:
	bv = int64(*(*uint8)(unsafe.Add(b, uint32(e))))
	bn = bv<<56 | int64(uint64(s)>>8)
	bo = g
	goto g
f:
	bu = int64(*(*uint8)(unsafe.Add(b, uint32(e))))
	bn = s
	bo = bu<<56 | int64(uint64(g)>>8)
	goto g
	goto f
}
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = f
	return 0
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.MemoryCopy(m, l2, l1, int32(48))
	return 0
}
func Fn5766(m *base.Module, l0 int64) int64 {
	var a, b int64
	a = (int64(uint64(l0)>>33) ^ l0) * -4417276706812531889
	b = (int64(uint64(a)>>29) ^ a) * 1609587929392839161
	return int64(uint64(b)>>32) ^ b
}
func Fn5767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.MemoryCopy(m, l2, l1, int32(88))
	return 0
}
func Fn5769(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5772(m, l0, l1, 2890, 2891, 8553132)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c int32
	var b int64
	d = 1
	if l0 == 0 {
		c = d
	} else {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+528)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+520)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
		*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
		*(*int32)(unsafe.Add(a, uint32(l0)+560)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 0
		e = l2 + -64
		*(*int32)(unsafe.Add(a, uint32(l0)+540)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(e) >> 3)
		if l1 == 0 {
			c = d
		} else {
			c = base.B2i32(uint32(l2) < 136)
		}
	}
	return c
}
func Fn5773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5774(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.MemoryCopy(m, l2, l1, int32(576))
	return 0
}
func Fn5782(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5772(m, l0, l1, 2892, 2893, 8551339)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5783(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e int64
	var f, d, c int32
	if l0 != 0 {
		goto b
	}
	c = 1
a:
	m.StepsLeft = a
	return c
b:
	if l1 == 0 {
		m.StepsLeft = a - 1
		Fn5780(m, l0, 0, 10372544, 192)
		b = m.M
		a = m.StepsLeft
		c = 0
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(l0)+544))
	if l1 != e {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+560))
	if f == 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	Fn5781(m, l0+64, l1)
	b = m.M
	a = m.StepsLeft
d:
	d = 0
	m.StepsLeft = a - 1
	Fn5780(m, l0, l1, d, 192)
	b = m.M
	a = m.StepsLeft
	c = d
	goto a
}
func Fn5784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b int32
	c = 1
	if l0 == 0 {
		b = c
	} else {
		m.StepsLeft = a - 1
		Fn5780(m, l0, 0, l1, l2)
		a = m.StepsLeft
		if l1 == 0 {
			b = c
		} else {
			b = base.B2i32(uint32(l2) < 136)
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5774(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.MemoryCopy(m, l2, l1, int32(576))
	return 0
}
func Fn5790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var e, f, g, h, i, c, d, k, l, j int32
	var p, n, q, r, o int64
	e = l1
	f = l2
	g = l3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g == 0 {
			break
		}
		h = e
		i = f
		c = 0
		d = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c == 8 {
				break
			}
			k = 1
			l = l0 + (c^k)<<3
			p = *(*int64)(unsafe.Add(b, uint32(l)))
			n = *(*int64)(unsafe.Add(b, uint32(h)))
			*(*int64)(unsafe.Add(b, uint32(l))) = p + n
			q = *(*int64)(unsafe.Add(b, uint32(d)))
			r = *(*int64)(unsafe.Add(b, uint32(i)))
			o = n ^ r
			*(*int64)(unsafe.Add(b, uint32(d))) = q + o&4294967295*int64(uint64(o)>>32)
			j = 8
			h = h + j
			i = i + j
			c = c + k
			d = d + j
			continue
			break
		}
		e = e + 64
		f = f + 8
		g = g + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5800(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var a, d int32
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == 128 {
			break
		}
		d = *(*int32)(unsafe.Add(c, uint32(l1+a)))
		*(*int32)(unsafe.Add(c, uint32(l0+a))) = d
		a = a + 4
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if a == 0 {
	} else {
		base.MemoryCopy(m, l2, l1, a)
	}
	return 0
}
func Fn5827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = 2
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = *(*int32)(unsafe.Add(b, uint32(e)+28))
		m.StepsLeft = a - 1
		g = Fn5824(m, l0, l2, f)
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
	m.StepsLeft = a
	return -1
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, e, g, b int32
	d = -1
	if l1 != 2 {
		b = d
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)))
		e = *(*int32)(unsafe.Add(c, uint32(f)+28))
		if e == 0 {
			b = d
		} else {
			m.StepsLeft = a - 1
			g = Fn5826(m, l0, l2, e)
			c = m.M
			a = m.StepsLeft
			b = g
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5831(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	d = Fn5424(m, 1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	f := m.M
	var b, c, d, g, h, e int32
	b = l0
	c = l1
	d = l3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		g = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
		h = g ^ l2
		*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(h)
		e = 1
		b = b + e
		c = c + e
		d = d + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5851(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[229]))
	m.StepsLeft = a - 1
	e = Fn3385(m, d, 8436939, c)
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
func Fn5859(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn5854(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
func Fn5860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5251(m, 11255252)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + l2
	return
}
func Fn5871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	n := m.M
	var j, o, d, e, c, f, g, h, a, k, l, i int32
	j = 0
	o = *(*int32)(unsafe.Add(n, uint32(l0)))
	e = o - 1
	f = j
	h = j
	d = e
	c = f
	g = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if l1<<2 == c {
			break
		}
		a = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
		k = a + -48
		if uint32(k&255) <= 9 {
			i = k
		} else {
			if 5 < uint32((a+-65)&255) {
				if uint32((a+-97)&255) < 6 {
					l = a + -87
				} else {
					l = -1
				}
				i = l
			} else {
				i = a + -55
			}
		}
		e = d + -1
		f = c + 4
		h = int32(int64(i<<(uint(c)%32)) | int64(g))
		d = e
		c = f
		g = h
		continue
		break
	}
	m.StepsLeft = b
	return g
}
func Fn5874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
}
func Fn5875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn5876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
}
func Fn5877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 0
}
func Fn5878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if c&1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn3475(m, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	c = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return 0
}
func Fn5881(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	return a
}
func Fn5883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int32
	var d, e, f, g int64
	_ = c
	c = 10377400
	base.MemoryFill(m, l0, int32(0), int32(120))
	m.StepsLeft = b - 1
	Fn5868(m, l0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	d = *(*int64)(unsafe.Add(a, _consts[230]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d
	e = *(*int64)(unsafe.Add(a, _consts[231]))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = e
	f = *(*int64)(unsafe.Add(a, _consts[232]))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = f
	g = *(*int64)(unsafe.Add(a, _consts[233]))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = g
	m.StepsLeft = b
	return
}
func Fn5884(m *base.Module) int32 {
	return 10377432
}
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn5240(m, c, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn5888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b | 1073741824
	return 0
}
func Fn5889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[234])) = a
	return a
}
func Fn5891(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2199023255552
	return
}
func Fn5893(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if 11 < uint32(l0) {
		a = 8439109
	} else {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[235])))
		a = b
	}
	return a
}
func Fn5898(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[234]))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = e
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	_ = b
	b = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = 2980
	*(*int32)(unsafe.Add(a, _consts[99])) = 2979
	*(*int32)(unsafe.Add(a, _consts[101])) = 2981
	*(*int32)(unsafe.Add(a, _consts[102])) = 2982
	return 0
}
func Fn5901(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5415(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5417(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5424(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5904(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5907(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	e = Fn3385(m, d, 8563670, c)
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
func Fn5923(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5952(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(b, uint32(f+-32)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+48))
		if h != 0 {
			c = 2
		} else {
			c = 3
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn5955(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5956(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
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
func Fn5991(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5992(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5993(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5992(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5996(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5997(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5998(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5997(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5999(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6001(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 64)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6002(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6003(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6004(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6005(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 2048)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6006(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 16777216)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6007(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 16384)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6008(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6000(m, l0, l1, 16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6029(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6030(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6031(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6030(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6032(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6030(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6033(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6030(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6041(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6042(m, l0, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6078(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6079(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6080(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6079(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6081(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6079(m, l0, l1, 268435456)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6082(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6079(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6083(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6079(m, l0, l1, 65536)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6084(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6079(m, l0, l1, 80)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6091(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6090(m, l0, l1, 2, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6092(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6090(m, l0, l1, 1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6093(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6090(m, l0, l1, 2, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6094(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn6090(m, l0, l1, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6113(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6042(m, l0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6119(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6121(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6122(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6123(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 4096)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6124(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 2048)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6125(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6126(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 128)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6127(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 64)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6128(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 512)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6129(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6130(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6131(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6130(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6132(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 256)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6158(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6120(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6181(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	e = Fn3385(m, d, 8511104, c)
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
func Fn6184(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	e = Fn3385(m, d, 8480253, c)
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
func Fn6185(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[236]))
	m.StepsLeft = a - 1
	e = Fn3385(m, d, 8563670, c)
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
func Fn6216(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6217(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6218(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6217(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0 + -32
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	m.StepsLeft = a - 1
	c = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6236(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	c = Fn6253(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return e
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6243(m, 1, l0, l1, l2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6258(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = int32(*(*uint16)(unsafe.Add(b, uint32(e+-40))))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6263(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	f = Fn6264(m, e+-64)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6265(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6266(m, l0, l1, 8400996, 5, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6267(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6266(m, l0, l1, 8400961, 5, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6268(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6266(m, l0, l1, 8400995, 6, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6269(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6266(m, l0, l1, 8400960, 6, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6270(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6266(m, l0, l1, 8400938, 7, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6271(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6266(m, l0, l1, 8400983, 11, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6278(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6279(m, e+-64)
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
}
func Fn6284(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6283(m, l0+16, l1)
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
}
func Fn6285(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_ = i
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = d + -64
	m.StepsLeft = a - 1
	e = Fn6236(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
b:
	m.StepsLeft = a - 1
	i = Fn6281(m, c, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6290(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn6262(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6291(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6249(m, 1, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6235(m, 1, l0, l1, l2, l3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6293(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn6262(m, d, l0, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3222(m, c, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0 + -64
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	m.StepsLeft = a - 1
	c = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6305(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6309(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	_ = g
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	c = d + -64
	m.StepsLeft = a - 1
	e = Fn6236(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6281(m, c, e)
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
func Fn6310(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn6279(m, c+-64)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	return 0
}
func Fn6312(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[237]))
	m.StepsLeft = a - 1
	Fn6313(m, l0, d, c)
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
func Fn6316(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6317(m, e+-88, l0+16)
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
}
func Fn6319(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = Fn6320(m, f+-88, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	c = 3
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	c = 2
	goto d
}
func Fn6323(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6318(m, e+-88, l0+16)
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
}
func Fn6324(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-84)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6327(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6328(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6331(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6332(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6333(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6336(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[238]))
	m.StepsLeft = a - 1
	Fn6313(m, l0, c, 1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6344(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	if c&64 != 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(a)))
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6347(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[239]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, c)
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
func Fn6349(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = 1
	if uint32(a) < uint32(int32(uint32(l0)>>(uint(a)%32))&a+l0&a+int32(uint32(l0)>>2)&a+int32(uint32(l0)>>3)&a) {
		b = -1
	} else {
		b = 0
	}
	return b
}
func Fn6350(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[241]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 10)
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
func Fn6364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[242]))
	e = *(*int32)(unsafe.Add(b, _consts[243]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 11)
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
func Fn6365(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[244]))
	e = *(*int32)(unsafe.Add(b, _consts[243]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, c)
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
func Fn6369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[245]))
	e = *(*int32)(unsafe.Add(b, _consts[243]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, c)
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
func Fn6370(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[246]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 8)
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
func Fn6380(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[247]))
	e = *(*int32)(unsafe.Add(b, _consts[243]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 9)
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
func Fn6383(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[248]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 1)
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
func Fn6390(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[249]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 2)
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
func Fn6405(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[250]))
	e = *(*int32)(unsafe.Add(b, _consts[243]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 3)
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
func Fn6408(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[251]))
	e = *(*int32)(unsafe.Add(b, _consts[252]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 4)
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
func Fn6409(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[253]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 5)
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
func Fn6410(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6415(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[254]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 6)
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
func Fn6417(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6418(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6419(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[255]))
	m.StepsLeft = a - 1
	g = Fn3385(m, f, 8437546, e)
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
}
func Fn6420(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[255]))
	m.StepsLeft = a - 1
	g = Fn3385(m, f, 8437584, e)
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
}
func Fn6421(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6422(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = c
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[256]))
	e = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	Fn6348(m, l0, d, e, 7)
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
func Fn6437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if a != 2147483647 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = a + 1
		return 0
	}
	return 2
}
func Fn6441(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6451(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6450(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6451(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6453(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn6320(m, c+-88, l0+48)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn6454(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = *(*int32)(unsafe.Add(b, uint32(c+-88)))
	f = *(*int32)(unsafe.Add(b, uint32(c+-84)))
	d = *(*int32)(unsafe.Add(b, uint32(e+f*40)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+64))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, d)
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
func Fn6456(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn6318(m, c+-88, l0+48)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6457(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn6317(m, c+-88, l0+48)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6459(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6460(m, l0, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6467(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d != 46 {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if e != 0 {
		goto b
	}
	return 1
a:
	return b
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f != 46 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = base.B2i32(g == 0)
	goto a
}
func Fn6478(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c int32
	_ = g
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	switch e {
	case 0, 2:
		goto a
	case 1:
		goto c
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = i
	goto b
c:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if f == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6479(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn6505(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6482(m, c, d+-4168, 2, 0, l1)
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
func Fn6511(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = 0
	m.StepsLeft = a - 1
	Fn5351(m, c, 8480991, c)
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
}
func Fn6512(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6460(m, l0, 4097)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6514(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[257])))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f & 32752
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6520(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6460(m, l0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6521(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6460(m, l0, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6525(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6526(m, l0+16, e+-4168)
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
}
func Fn6537(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-4088)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6540(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[257])))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f & 15
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6542(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-4092)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6543(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6544(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	d = Fn6532(m, l0, l1, base.B2i32(c != 0), l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn6572(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	m.StepsLeft = a - 1
	b = Fn5424(m, 1, 96)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+88)) = l0
	m.StepsLeft = a - 1
	Fn332(m, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6573(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6574(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	if d != 0 {
		a = 0
	} else {
		a = -1
	}
	return a
}
func Fn6575(m *base.Module, l0 int32) int32 {
	return l0 + 72
}
func Fn6576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
}
func Fn6578(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	_ = g
	d = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	e = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if e == d {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	g = Fn2944(m, e, f, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn6463(m, c)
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
}
func Fn6579(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+72)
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
func Fn6601(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, h, c, d, n, e, i, o, p, f, j, q, r, g int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = h + -64
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n&4 == 0 {
		goto d
	}
	e = 0
	i = 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+i))))
	if p == 0 {
		goto f
	}
	g = e
a:
	*(*int32)(unsafe.Add(b, uint32(h+-16))) = g
	*(*int32)(unsafe.Add(b, uint32(h+-20))) = 0
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	f = 0
	j = 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == f {
		g = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+j))))
	if r == 0 {
		goto h
	}
	g = f
	goto a
f:
	e = e + 1
	i = i + 16
	goto e
h:
	f = f + 1
	j = j + 24
	goto g
}
func Fn6602(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, u, o, d, e, c, i, v, p, g, j, w, x, h, k, y int32
	var z, f, A, l, B, C, q, n, r, s int32
	_ = A
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = o + -64
	e = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = *(*int32)(unsafe.Add(b, uint32(o+-16)))
	if uint32(c) < uint32(e) {
		goto g
	}
	i = c
h:
	v = *(*int32)(unsafe.Add(b, uint32(d)+8))
	p = v & 4
	if p != 0 {
		goto i
	}
	g = c
	j = c*24 + 8
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		f = g
		goto b
	}
	g = g + 1
	j = j + 24
	goto j
f:
	m.StepsLeft = a
	return
c:
	if r == 3 {
		goto k
	}
	s = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	m.StepsLeft = a
	return
g:
	i = e
	goto h
a:
	r = 3
	goto c
b:
	A = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		goto m
	}
	l = 2
n:
	if p != 0 {
		n = l
		goto d
	}
	if uint32(e) <= uint32(f) {
		n = l
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+16))
	C = *(*int32)(unsafe.Add(b, uint32(B+f*24)+20))
	if C != 0 {
		goto o
	}
	q = 2
p:
	n = q
d:
	r = n
	goto c
i:
	h = c
	k = c<<4 | 8
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+k))))
	if z != 0 {
		f = h
		goto b
	}
	h = h + 1
	k = k + 16
	goto q
m:
	l = 3
	goto n
o:
	q = 1
	goto p
k:
	s = 2
	goto l
}
func Fn6603(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-20)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6615(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-12)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6620(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-40)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6624(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6625(m, e+-64, 1, l1)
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
}
func Fn6626(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6625(m, e+-64, 2, l1)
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
}
func Fn6628(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6638(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6631(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn6638(m, d, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3222(m, c, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6636(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn3219(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, l0+-64)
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
func Fn6639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 8
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn5157(m, d+c, e+c)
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
func Fn6650(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-40)))
		g = *(*int32)(unsafe.Add(b, uint32(f)+8))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = g
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6654(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-28)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6660(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-32)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6664(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(b, uint32(f+-36)))
		if g != 0 {
			c = 3
		} else {
			c = 2
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn6675(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn6680(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6678(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn6680(m, d, l0, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3222(m, c, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6681(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn5389(m)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 0
	m.StepsLeft = a
	return b
}
func Fn6683(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if b != 0 {
		a = 0
	} else {
		a = -1
	}
	return a
}
func Fn6684(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if a != 0 {
		d = int32(*(*uint8)(unsafe.Add(c, uint32(a)+16)))
		if d != 0 {
			b = a + 8
		} else {
			b = 0
		}
		return b
	}
	return 0
}
func Fn6685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn6686(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn6662(m, l0+72, l0+76, d, e)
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
func Fn6687(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn6666(m, l0+72, l0+76, d, e)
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
func Fn6689(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, g, c, d int32
	if l1 < 1 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = -1
		*(*int64)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn6690(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = l1<<4 - e
	d = g + e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 0 {
			break
		}
		*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
		c = c + -16
		d = d + 16
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn6695(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-16)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6698(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-16)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	e = Fn361(m, l1, l0+16)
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
}
func Fn6712(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn6723(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6717(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn6723(m, d, l0, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3222(m, c, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6722(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn6700(m, l0+-16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3219(m, l0)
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
func Fn6724(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6725(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c < b {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	if c < f {
		d = b
		goto b
	}
a:
	d = -1
b:
	return d
}
func Fn6727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn6728(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + 1
	return
}
func Fn6729(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	return
}
func Fn6730(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-16)))
		g = *(*int32)(unsafe.Add(b, uint32(f)+16))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = g
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6731(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(b, uint32(f+-16)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+16))
		if h != 0 {
			c = 2
		} else {
			c = 3
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn6739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	return base.B2i32(b < a) - base.B2i32(a < b)
}
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b float64
	var c, d int32
	a = *(*float64)(unsafe.Add(e, uint32(l0)+16))
	b = *(*float64)(unsafe.Add(e, uint32(l1)+16))
	if base.F64_lt(a, b) != 0 {
		c = -1
	} else {
		c = 1
	}
	if base.F64_eq(a, b) != 0 {
		d = 0
	} else {
		d = c
	}
	return d
}
func Fn6744(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+16)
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
func Fn6747(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-12)))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6748(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		c = *(*int32)(unsafe.Add(b, uint32(f+-16)))
		g = *(*int32)(unsafe.Add(b, uint32(c)+20))
		*(*int32)(unsafe.Add(b, uint32(c)+20)) = g & -2
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn6749(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-16)))
		g = *(*int32)(unsafe.Add(b, uint32(f)+20))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g&1 | 2
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6756(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(b, uint32(e+-16)))
		g = *(*int32)(unsafe.Add(b, uint32(f)+16))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = g + -1
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6757(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e+-16)))
	m.StepsLeft = a - 1
	g = Fn6736(m, f, 0, l0+16)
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
}
func Fn6758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(b, uint32(f+-16)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+16))
		if h != 0 {
			c = 3
		} else {
			c = 2
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
func Fn6759(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6765(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6766(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6769(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6766(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6772(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn6780(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = l0 + -16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+16))
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	m.StepsLeft = a - 1
	h = Fn3115(m, l0)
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
func Fn6776(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn6780(m, d, l0, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3222(m, c, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = l0 + -16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+16))
	*(*int32)(unsafe.Add(b, uint32(l2))) = g << 1
	m.StepsLeft = a - 1
	h = Fn3115(m, l0)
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
func Fn6783(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if c == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	return
}
func Fn6784(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6785(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn351(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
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
func Fn6786(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 0 {
		b = 0
	} else {
		b = -1
	}
	return b
}
func Fn6787(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, e, h, i, f, j, k, d int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = g + -16
	m.StepsLeft = a - 1
	h = Fn6733(m, e, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if h != 0 {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(e)))
		j = *(*int32)(unsafe.Add(b, uint32(f)+16))
		if j == 0 {
			d = c
		} else {
			k = *(*int32)(unsafe.Add(b, uint32(f)))
			d = k
		}
	}
	m.StepsLeft = a
	return d
}
func Fn6788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(b+-16)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + -1
	return
}
func Fn6789(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_ = h
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	c = d + -16
	m.StepsLeft = a - 1
	e = Fn6733(m, c, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	h = Fn6736(m, g, 0, l0+48)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn351(m, l0)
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
}
func Fn6790(m *base.Module, l0 int32) {
	return
}
func Fn6802(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6805(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[258])) = a
	*(*int32)(unsafe.Add(b, _consts[259])) = a
	return a
}
func Fn6816(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l0 + -260
	if 151 < uint32(a) {
		b = 0
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[260])))
		b = c
	}
	return b
}
func Fn6833(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6855(m, 10409120, 12)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6834(m *base.Module) int32 {
	return 0
}
func Fn6844(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn476(m, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6845(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, f, c int32
	_ = e
	b = *(*int32)(unsafe.Add(d, _consts[261]))
	if b != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn2805(m)
	d = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = 8581403
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn6849(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2924(m, l0, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6850(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	_ = b
	b = 164
	c = int32(*(*uint16)(unsafe.Add(a, _consts[120])))
	d = c | 2
	*(*uint16)(unsafe.Add(a, _consts[120])) = uint16(d)
	return
}
func Fn6857(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, _consts[262]))
	m.StepsLeft = a - 1
	e = Fn2814(m, l0+16, c, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return e
}
func Fn6858(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6847(m, l0, 137)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6859(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5198(m, 11164772, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	m.StepsLeft = a - 1
	c = Fn563(m, l0+16, 8515694, 65673, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6863(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6864(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn6865(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = d
	c = 1
	*(*uint16)(unsafe.Add(b, _consts[120])) = uint16(c)
	d = 32
	e = *(*int32)(unsafe.Add(b, _consts[131]))
	*(*int32)(unsafe.Add(b, _consts[131])) = e&-16 | 2
	f = int32(*(*uint8)(unsafe.Add(b, _consts[263])))
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn5330(m, 8515355, 2729)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, q, r, e, i, s, t, f, j, u, v, k, l, w int32
	var x, n, y, o, p, c, z int32
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g != 2 {
		e = g
		goto c
	}
	h = 2
	m.StepsLeft = a - 1
	q = Fn5150(m, l1+16, h, 8456007, h)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = r
c:
	if e != 3 {
		f = e
		goto d
	}
	i = 3
	m.StepsLeft = a - 1
	s = Fn5150(m, l1+16, i, 8421599, i)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = t
d:
	if f != 4 {
		k = f
		goto e
	}
	j = 4
	m.StepsLeft = a - 1
	u = Fn5150(m, l1+16, j, 8477836, j)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	k = v
e:
	if k != 6 {
		goto b
	}
	l = 6
	m.StepsLeft = a - 1
	w = Fn5150(m, l1+16, l, 8435700, l)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto f
	}
	c = 2
a:
	z = c & 255
	*(*uint8)(unsafe.Add(b, _consts[264])) = uint8(z)
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	o = Fn7196(m, l1+16)
	b = m.M
	a = m.StepsLeft
	if 2 < uint32(o&255) {
		goto g
	}
	p = o
h:
	c = p
	goto a
f:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if x != 6 {
		goto b
	}
	n = 6
	m.StepsLeft = a - 1
	y = Fn5150(m, l1+16, n, 8398429, n)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		c = d
		goto a
	}
	goto b
g:
	p = 1
	goto h
}
func Fn6869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, k, l, c, g, n, o, h, i, p, q, d, j, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 4 {
		c = e
		goto b
	}
	f = 4
	m.StepsLeft = a - 1
	k = Fn5150(m, l1+16, f, 8477836, f)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l
b:
	if c != 3 {
		h = c
		goto c
	}
	g = 3
	m.StepsLeft = a - 1
	n = Fn5150(m, l1+16, g, 8421599, g)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = o
c:
	if h != 2 {
		goto d
	}
	i = 2
	m.StepsLeft = a - 1
	p = Fn5150(m, l1+16, i, 8456007, i)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	q = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(q != 0)
e:
	if d != 0 {
		goto f
	}
	j = 0
	m.StepsLeft = a - 1
	Fn6840(m, j, 8192, 8504360, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
f:
	*(*uint8)(unsafe.Add(b, uint32(l3+l2))) = uint8(d)
	m.StepsLeft = a
	return 0
a:
	d = 1
	goto e
g:
	m.StepsLeft = a
	return 0
}
func Fn6870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, e, i, j, v, k, l, n, o, f, p, q, r, s, w int32
	var t, g, h, u int32
	b = l1 + 16
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 1
	e = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	i = e & 255
	if i == 32 {
		b = c
		goto a
	}
	if 4294967290 < uint32(e+-14) {
		b = c
		goto a
	}
	switch i + -43 {
	case 0:
		j = 1
		goto b
	default:
	case 2:
		goto c
	}
	k = b + 0
	l = e
	n = 1
d:
	o = l + -48
	if 9 < uint32(o) {
		g = 0
		goto e
	}
	f = k + 1
	p = o
	q = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = q*r - p
	w = int32(*(*int8)(unsafe.Add(d, uint32(f))))
	t = w + -48
	if uint32(t) < uint32(r) {
		f = f + 1
		p = t
		q = s
		goto f
	}
	g = s
e:
	if n != 0 {
		goto g
	}
	h = g
h:
	if h < -1 {
		u = -1
		goto i
	}
	*(*int32)(unsafe.Add(d, _consts[265])) = h
	u = 0
i:
	m.StepsLeft = a
	return u
b:
	v = int32(*(*int8)(unsafe.Add(d, uint32(c))))
	k = c
	l = v
	n = j
	goto d
c:
	j = 0
	goto b
g:
	h = 0 - g
	goto h
}
func Fn6873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f int32
	if l1 != 0 {
		goto a
	}
	c = 0
b:
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = c
	e = 0
	d = *(*int32)(unsafe.Add(b, _consts[266]))
	if d == e {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return 0
a:
	c = l1 + 16
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn6874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f int32
	if l1 != 0 {
		goto a
	}
	c = 0
b:
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = c
	e = 0
	d = *(*int32)(unsafe.Add(b, _consts[266]))
	if d == e {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return 0
a:
	c = l1 + 16
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f int32
	if l1 != 0 {
		goto a
	}
	c = 0
b:
	*(*int32)(unsafe.Add(b, uint32(l3+l2))) = c
	e = 0
	d = *(*int32)(unsafe.Add(b, _consts[266]))
	if d == e {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return 0
a:
	c = l1 + 16
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, e, i, j, v, k, l, n, o, f, p, q, r, s, w int32
	var t, g, h, u int32
	b = l1 + 16
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 1
	e = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	i = e & 255
	if i == 32 {
		b = c
		goto a
	}
	if 4294967290 < uint32(e+-14) {
		b = c
		goto a
	}
	switch i + -43 {
	case 0:
		j = 1
		goto b
	default:
	case 2:
		goto c
	}
	k = b + 0
	l = e
	n = 1
d:
	o = l + -48
	if 9 < uint32(o) {
		g = 0
		goto e
	}
	f = k + 1
	p = o
	q = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = q*r - p
	w = int32(*(*int8)(unsafe.Add(d, uint32(f))))
	t = w + -48
	if uint32(t) < uint32(r) {
		f = f + 1
		p = t
		q = s
		goto f
	}
	g = s
e:
	if n != 0 {
		goto g
	}
	h = g
h:
	if h < -1 {
		u = -1
		goto i
	}
	*(*int32)(unsafe.Add(d, _consts[267])) = h
	u = 0
i:
	m.StepsLeft = a
	return u
b:
	v = int32(*(*int8)(unsafe.Add(d, uint32(c))))
	k = c
	l = v
	n = j
	goto d
c:
	j = 0
	goto b
g:
	h = 0 - g
	goto h
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, c, z, f, A, g, B, h, C, i, d, l, n, o, p, j int32
	var q, r, s, k, t, u, D, e, v, w, x int32
	if l1 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l1 + 16
	if c&3 == 0 {
		d = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if z != 0 {
		goto d
	}
	v = c - c
e:
	if y != v {
		x = -1
		goto f
	}
c:
	if l5 == 32 {
		goto g
	}
	w = 0
h:
	x = w
f:
	m.StepsLeft = a
	return x
b:
	v = e - c
	goto e
a:
	l = d + -5
	n = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	j = n + o
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = j
		goto i
	}
	s = p
	k = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if D != 0 {
		s = u
		k = k + t
		goto j
	}
	e = u
	goto b
d:
	f = l1 + 17
	if f&3 == 0 {
		d = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		e = f
		goto b
	}
	g = l1 + 18
	if g&3 == 0 {
		d = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		e = g
		goto b
	}
	h = l1 + 19
	if h&3 == 0 {
		d = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		e = h
		goto b
	}
	i = l1 + 20
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
	goto a
g:
	w = -1
	goto h
}
func Fn6886(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6856(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6887(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	d = Fn7158(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn6889(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	d = Fn7158(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != -1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6865(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6890(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn6891(m *base.Module) int32 {
	return 0
}
func Fn6892(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6895(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	m.StepsLeft = a - 1
	Fn6852(m, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6864(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2777(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6903(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if a == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	if d == l1 {
		goto b
	}
	b = 0
c:
	return b
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = a
	goto c
}
func Fn6904(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b int32
	a = 1
	if uint32(a) < uint32(l1) {
		b = l1
	} else {
		b = a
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
func Fn6905(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = m.G1
	m.StepsLeft = a - 1
	Fn6908(m, b+8471772)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6907(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
	if -1 < c {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn6918(m, d)
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return l0
}
func Fn6916(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = m.G3
	b = *(*int32)(unsafe.Add(c, uint32(a)))
	return b
}
func Fn6918(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6919(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7238(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6920(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn7238(m, f)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn7238(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7238(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn6950(m, e)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		*(*int32)(unsafe.Add(b, _consts[0])) = c
		d = -1
	} else {
		d = 0
	}
	m.StepsLeft = a
	return d
}
func Fn6921(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn6923(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6926(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6934(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var i, z, a, A, j, k, B, C, D, l, g, n int32
	var d, o, e, p, q, h, r, s, t, u, v, w, x, y, f int64
	i = 0
	z = m.G0
	a = z - 112
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*uint16)(unsafe.Add(b, uint32(a)+104)) = uint16(i)
	A = *(*int32)(unsafe.Add(b, _consts[268]))
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = A
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 999999999 < uint32(j) {
		g = 28
	} else {
		o = *(*int64)(unsafe.Add(b, uint32(l0)))
		if o < 0 {
			f = d
		} else {
			k = 0
			*(*int32)(unsafe.Add(b, uint32(a)+20)) = k
			e = 0
			m.StepsLeft = c - 1
			Fn6927(m, a, o, e, 1000000000, e, a+20)
			b = m.M
			c = m.StepsLeft
			p = -1
			q = *(*int64)(unsafe.Add(b, uint32(a)+8))
			h = e - q&1
			B = *(*int32)(unsafe.Add(b, uint32(a)+20))
			if base.B2i32(h^q != e)|base.B2i32(B != k) != 0 {
				f = p
			} else {
				if h < 0 {
					f = p
				} else {
					r = -1
					s = *(*int64)(unsafe.Add(b, uint32(a)))
					t = s + base.I64_extend_i32_u(j)
					u = 0
					v = base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) + h
					w = u - v&1
					if w < u {
						x = r
					} else {
						x = t
					}
					if w^v != 0 {
						y = r
					} else {
						y = x
					}
					f = y
				}
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
		m.StepsLeft = c - 1
		C = Fn6975(m, a+64, a+24, 1, a+60)
		b = m.M
		c = m.StepsLeft
		D = int32(*(*uint16)(unsafe.Add(b, uint32(a)+32)))
		if (C|D)&65535 != 0 {
			l = 58
		} else {
			l = 0
		}
		g = l
	}
	m.G0 = a + 112
	if g == 0 {
		n = i
	} else {
		*(*int32)(unsafe.Add(b, _consts[0])) = g
		n = -1
	}
	m.StepsLeft = c
	return n
}
func Fn6936(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6951(m, l0)
	d = m.M
	a = m.StepsLeft
	if b != 0 {
		if b == 76 {
			c = 8
		} else {
			c = b
		}
		*(*int32)(unsafe.Add(d, _consts[0])) = c
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6937(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6962(m, l0)
	d = m.M
	a = m.StepsLeft
	if b != 0 {
		if b == 76 {
			c = 28
		} else {
			c = b
		}
		*(*int32)(unsafe.Add(d, _consts[0])) = c
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6938(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c int32
	if 0 <= l1 {
		goto a
	}
	c = 28
b:
	*(*int32)(unsafe.Add(d, _consts[0])) = c
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a - 1
	b = Fn6955(m, l0, l1)
	d = m.M
	a = m.StepsLeft
	if b != 0 {
		c = b
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn6945(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0+-4096, int32(20))
	if 11 < uint32(a) {
		b = 0
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[269])))
		b = c
	}
	return b
}
func Fn6946(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, d, f, l, n, g, e, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, _consts[270])))
	if j&1 != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[270])))
	if k&1 != 0 {
		goto a
	}
	d = 3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	f = Fn6957(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto e
	}
	if f != 8 {
		goto b
	}
	l = 1
	*(*uint8)(unsafe.Add(b, _consts[270])) = uint8(l)
a:
	m.G0 = c + 16
	m.StepsLeft = a - 1
	h = Fn6950(m, l0)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn7002(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	Fn7002(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn7235(m, g+1)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6958(m, d, e, g)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(e+p))) = uint8(q)
	m.StepsLeft = a - 1
	r = Fn7027(m, d, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7238(m, e)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto c
	}
g:
	d = d + 1
	goto d
f:
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	m.StepsLeft = a
	return -1
}
func Fn6947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Environ_get(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6949(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Clock_time_get(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6950(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_close(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6951(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_datasync(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_fdstat_get(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_filestat_get(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6955(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_pread(m, l0, l1, l2, l3, l4)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_prestat_get(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_read(m, l0, l1, l2, l3)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_readdir(m, l0, l1, l2, l3, l4)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6961(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2, l3)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6962(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_sync(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_tell(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_write(m, l0, l1, l2, l3)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	v = l1 - l1
d:
	m.StepsLeft = a - 1
	B = m.Wasi_snapshot_preview1.Path_create_directory(m, l0, l1, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B & 65535
b:
	v = d - l1
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l2&3 == 0 {
		c = l2
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if w != 0 {
		goto c
	}
	v = l2 - l2
d:
	m.StepsLeft = a - 1
	B = m.Wasi_snapshot_preview1.Path_filestat_get(m, l0, l1, l2, v, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B & 65535
b:
	v = d - l2
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l2 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l2 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l2 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l2 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l2&3 == 0 {
		c = l2
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if w != 0 {
		goto c
	}
	v = l2 - l2
d:
	m.StepsLeft = a - 1
	B = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, l0, l1, l2, v, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B & 65535
b:
	v = d - l2
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l2 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l2 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l2 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l2 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn6968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, g, R, h, S, t, i, T, n, c, u, v, w, x, o, y int32
	var z, A, p, B, C, U, e, D, V, j, W, k, X, E, l, Y int32
	var q, d, F, G, H, I, r, J, K, L, s, N, O, Z, f, P int32
	var aa int32
	if l2&3 == 0 {
		c = l2
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if Q != 0 {
		goto e
	}
	D = l2 - l2
f:
	if l4&3 == 0 {
		d = l4
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	if V != 0 {
		goto g
	}
	P = l4 - l4
h:
	m.StepsLeft = a - 1
	aa = m.Wasi_snapshot_preview1.Path_link(m, l0, l1, l2, D, l3, l4, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return aa & 65535
c:
	D = e - l2
	goto f
a:
	u = c + -5
	v = c + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto i
	}
	A = x
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if U != 0 {
		A = C
		p = p + B
		goto j
	}
	e = C
	goto c
e:
	g = l2 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if R == 0 {
		e = g
		goto c
	}
	h = l2 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if S == 0 {
		e = h
		goto c
	}
	t = 3
	i = l2 + t
	if i&t == 0 {
		c = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		e = i
		goto c
	}
	n = l2 + 4
	if n&3 != 0 {
		e = n
		goto c
	}
	c = n
	goto a
d:
	P = f - l4
	goto h
b:
	F = d + -5
	G = d + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 4
	I = F + H
	r = G + H
	J = *(*int32)(unsafe.Add(b, uint32(r)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = r
		goto k
	}
	L = I
	s = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if Z != 0 {
		L = O
		s = s + N
		goto l
	}
	f = O
	goto d
g:
	j = l4 + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto d
	}
	k = l4 + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto d
	}
	E = 3
	l = l4 + E
	if l&E == 0 {
		d = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Y == 0 {
		f = l
		goto d
	}
	q = l4 + 4
	if q&3 != 0 {
		f = q
		goto d
	}
	d = q
	goto b
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l2&3 == 0 {
		c = l2
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if w != 0 {
		goto c
	}
	v = l2 - l2
d:
	m.StepsLeft = a - 1
	B = m.Wasi_snapshot_preview1.Path_open(m, l0, l1, l2, v, l3, l4, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B & 65535
b:
	v = d - l2
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l2 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l2 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l2 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l2 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	v = l1 - l1
d:
	m.StepsLeft = a - 1
	B = m.Wasi_snapshot_preview1.Path_readlink(m, l0, l1, v, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B & 65535
b:
	v = d - l1
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn6971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	v = l1 - l1
d:
	m.StepsLeft = a - 1
	B = m.Wasi_snapshot_preview1.Path_remove_directory(m, l0, l1, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B & 65535
b:
	v = d - l1
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, g, R, h, S, t, i, T, n, c, u, v, w, x, o, y int32
	var z, A, p, B, C, U, e, D, V, j, W, k, X, E, l, Y int32
	var q, d, F, G, H, I, r, J, K, L, s, N, O, Z, f, P int32
	var aa int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if Q != 0 {
		goto e
	}
	D = l1 - l1
f:
	if l3&3 == 0 {
		d = l3
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if V != 0 {
		goto g
	}
	P = l3 - l3
h:
	m.StepsLeft = a - 1
	aa = m.Wasi_snapshot_preview1.Path_rename(m, l0, l1, D, l2, l3, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return aa & 65535
c:
	D = e - l1
	goto f
a:
	u = c + -5
	v = c + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto i
	}
	A = x
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if U != 0 {
		A = C
		p = p + B
		goto j
	}
	e = C
	goto c
e:
	g = l1 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if R == 0 {
		e = g
		goto c
	}
	h = l1 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if S == 0 {
		e = h
		goto c
	}
	t = 3
	i = l1 + t
	if i&t == 0 {
		c = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		e = i
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		e = n
		goto c
	}
	c = n
	goto a
d:
	P = f - l3
	goto h
b:
	F = d + -5
	G = d + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 4
	I = F + H
	r = G + H
	J = *(*int32)(unsafe.Add(b, uint32(r)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = r
		goto k
	}
	L = I
	s = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if Z != 0 {
		L = O
		s = s + N
		goto l
	}
	f = O
	goto d
g:
	j = l3 + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto d
	}
	k = l3 + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto d
	}
	E = 3
	l = l3 + E
	if l&E == 0 {
		d = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Y == 0 {
		f = l
		goto d
	}
	q = l3 + 4
	if q&3 != 0 {
		f = q
		goto d
	}
	d = q
	goto b
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, g, R, h, S, t, i, T, n, c, u, v, w, x, o, y int32
	var z, A, p, B, C, U, e, D, V, j, W, k, X, E, l, Y int32
	var q, d, F, G, H, I, r, J, K, L, s, N, O, Z, f, P int32
	var aa int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if Q != 0 {
		goto e
	}
	D = l0 - l0
f:
	if l2&3 == 0 {
		d = l2
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if V != 0 {
		goto g
	}
	P = l2 - l2
h:
	m.StepsLeft = a - 1
	aa = m.Wasi_snapshot_preview1.Path_symlink(m, l0, D, l1, l2, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return aa & 65535
c:
	D = e - l0
	goto f
a:
	u = c + -5
	v = c + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto i
	}
	A = x
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if U != 0 {
		A = C
		p = p + B
		goto j
	}
	e = C
	goto c
e:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if R == 0 {
		e = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if S == 0 {
		e = h
		goto c
	}
	t = 3
	i = l0 + t
	if i&t == 0 {
		c = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		e = i
		goto c
	}
	n = l0 + 4
	if n&3 != 0 {
		e = n
		goto c
	}
	c = n
	goto a
d:
	P = f - l2
	goto h
b:
	F = d + -5
	G = d + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 4
	I = F + H
	r = G + H
	J = *(*int32)(unsafe.Add(b, uint32(r)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = r
		goto k
	}
	L = I
	s = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if Z != 0 {
		L = O
		s = s + N
		goto l
	}
	f = O
	goto d
g:
	j = l2 + 1
	if j&3 == 0 {
		d = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto d
	}
	k = l2 + 2
	if k&3 == 0 {
		d = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto d
	}
	E = 3
	l = l2 + E
	if l&E == 0 {
		d = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Y == 0 {
		f = l
		goto d
	}
	q = l2 + 4
	if q&3 != 0 {
		f = q
		goto d
	}
	d = q
	goto b
}
func Fn6974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 0 {
		goto c
	}
	v = l1 - l1
d:
	m.StepsLeft = a - 1
	B = m.Wasi_snapshot_preview1.Path_unlink_file(m, l0, l1, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B & 65535
b:
	v = d - l1
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Poll_oneoff(m, l0, l1, l2, l3)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6976(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Random_get(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Sock_accept(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Sock_recv(m, l0, l1, l2, l3, l4, l5)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Sock_send(m, l0, l1, l2, l3, l4)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Sock_shutdown(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6983(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn6973(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, _consts[0])) = b
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn6965(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, _consts[0])) = b
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	c = Fn6968(m, l0, int32(uint32(l4)>>(uint(b)%32))&b, l1, l2, l3)
	d = m.M
	a = m.StepsLeft
	if c != 0 {
		*(*int32)(unsafe.Add(d, _consts[0])) = c
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn6972(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, _consts[0])) = b
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn6974(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, _consts[0])) = b
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn6971(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, _consts[0])) = b
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn6998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, u, e, g, h, v, w, i, x, c, j, k, l, n, o, p int32
	var y, d int32
	var f, q, r, s int64
	if l0 == -2 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t != 47 {
		goto d
	}
c:
	u = m.G0
	e = u - 16
	m.G0 = e
	m.StepsLeft = a - 1
	g = Fn7001(m, l1, e+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	h = -1
	if g != h {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 44
	i = h
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return i
d:
	x = m.G0
	c = x - 32
	m.G0 = c
	j = int32(uint32(l2&503316480+-33554432) >> 25)
	if 9 < uint32(j) {
		goto g
	}
	k = int32(1) << (uint(j) % 32)
	if k&642 != 0 {
		goto h
	}
	if k&9 != 0 {
		r = -4211012
		goto b
	}
g:
	*(*int32)(unsafe.Add(b, _consts[0])) = 28
	d = -1
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
e:
	v = *(*int32)(unsafe.Add(b, _consts[271]))
	m.StepsLeft = a - 1
	w = Fn6984(m, g, v, l2)
	b = m.M
	a = m.StepsLeft
	i = w
	goto f
b:
	m.StepsLeft = a - 1
	l = Fn6952(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = l
	d = -1
	goto a
h:
	if l2&67108864 != 0 {
		goto j
	}
	f = -4211012
k:
	if l2&268435456 != 0 {
		goto l
	}
	q = f
m:
	r = q
	goto b
j:
	f = -4194626
	goto k
l:
	q = f | 4194625
	goto m
i:
	n = -1
	o = 4095
	s = *(*int64)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	p = Fn6969(m, l0, int32(uint32(l2^n)>>24)&1, l1, int32(uint32(l2)>>12)&o, s&r, s, l2&o, c+4)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		*(*int32)(unsafe.Add(b, _consts[0])) = p
		d = n
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = y
	goto a
}
func Fn6999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, w, g, i, j, x, y, k, z, b, l, n, f, A, o, B int32
	var h int32
	var d, C, D, E, F, p, e, q, r, s, t, u, G, H, I int64
	if l0 == -2 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v != 47 {
		goto c
	}
b:
	w = m.G0
	g = w - 16
	m.G0 = g
	m.StepsLeft = c - 1
	i = Fn7001(m, l1, g+12, 28034728, 28034732, 1)
	a = m.M
	c = m.StepsLeft
	j = -1
	if i != j {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 44
	k = j
e:
	m.G0 = g + 16
	m.StepsLeft = c
	return k
c:
	z = m.G0
	b = z - 64
	m.G0 = b
	l = -1
	m.StepsLeft = c - 1
	n = Fn6966(m, l0, (l3^l)&1, l1, b)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	h = l
a:
	m.G0 = b + 64
	m.StepsLeft = c
	return h
d:
	x = *(*int32)(unsafe.Add(a, _consts[271]))
	m.StepsLeft = c - 1
	y = Fn6992(m, i, x, l2, l3)
	a = m.M
	c = m.StepsLeft
	k = y
	goto e
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 1000000000
	q = base.I64_div_u_s(p, e)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	s = base.I64_div_u_s(r, e)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+40))
	u = base.I64_div_u_s(t, e)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = u
	G = t - u*e
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(G)
	H = r - s*e
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(H)
	I = p - q*e
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(I)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	o = (A + -2) & 255
	if 5 < uint32(o) {
		h = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = B
	h = f
	goto a
}
func Fn7002(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6976(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7003(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, f, g, l, d, e, n, h int32
	i = *(*int32)(unsafe.Add(b, _consts[273]))
	if i != -1 {
		goto c
	}
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	k = Fn6948(m, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto d
	}
	h = 28034720
e:
	*(*int32)(unsafe.Add(b, _consts[273])) = h
	m.G0 = c + 16
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn7002(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f + 1
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	d = Fn7235(m, l)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn7240(m, g, 4)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7238(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn7002(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = a - 1
	n = Fn6947(m, e, d)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		h = e
		goto e
	}
	m.StepsLeft = a - 1
	Fn7238(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7238(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn7023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn7024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d, e int32
	b = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if base.I32_wrap_i64(int64(uint64(b)>>32)) == 0 {
		m.StepsLeft = a - 1
		e = Fn7241(m, l0, base.I32_wrap_i64(b))
		c = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return e
	}
	d = 0
	*(*int32)(unsafe.Add(c, _consts[0])) = 48
	m.StepsLeft = a
	return d
}
func Fn7034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c int32
	if uint32(l1+-4) < 4294967293 {
		c = 28
		goto a
	}
	m.StepsLeft = a - 1
	b = Fn6981(m, l0, l1)
	d = m.M
	a = m.StepsLeft
	if b != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(d, _consts[0])) = c
	m.StepsLeft = a
	return -1
}
func Fn7036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 9
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, _consts[149]))
	if f != 0 {
	} else {
		*(*int32)(unsafe.Add(b, _consts[149])) = 28034768
	}
	m.StepsLeft = a - 1
	g = Fn7213(m, d+c, e+c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
}
func Fn7038(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn7045(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn7151(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn6976(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7049(m *base.Module, l0 int32) int32 {
	var a int32
	a = 16711935
	return base.I32_rotr(l0&a, int32(8)) | base.I32_rotr(l0, int32(24))&a
}
func Fn7050(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0)>>(uint(a)%32))) & 65535
}
func Fn7053(m *base.Module, l0 int32) int32 {
	var a int32
	a = 16711935
	return base.I32_rotr(l0&a, int32(8)) | base.I32_rotr(l0, int32(24))&a
}
func Fn7054(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0)>>(uint(a)%32))) & 65535
}
func Fn7056(m *base.Module, l0 int64, l1 int64) float64 {
	return base.F64_convert_i64_s(l0 - l1)
}
func Fn7059(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn7063(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[274])))
	if l1 != 0 {
		b = a + 86400
	} else {
		b = a
	}
	if 1 < l0 {
		c = b
	} else {
		c = a
	}
	return c
}
func Fn7073(m *base.Module) int32 {
	a := m.M
	var b, c, d, f, e int32
	b = *(*int32)(unsafe.Add(a, _consts[149]))
	if b != 0 {
		d = b
	} else {
		c = 28034768
		*(*int32)(unsafe.Add(a, _consts[149])) = c
		d = c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		e = 4
	} else {
		e = 1
	}
	return e
}
func Fn7074(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-48) < 10) | base.B2i32(uint32(l0|32+-97) < 26)
}
func Fn7075(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0|32+-97) < 26)
}
func Fn7076(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == 32) | base.B2i32(l0 == 9)
}
func Fn7077(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0) < 32) | base.B2i32(l0 == 127)
}
func Fn7078(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-48) < 10)
}
func Fn7079(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-33) < 94)
}
func Fn7080(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-97) < 26)
}
func Fn7081(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-32) < 95)
}
func Fn7082(m *base.Module, l0 int32) int32 {
	var a int32
	if 93 < uint32(l0+-33) {
		a = 0
	} else {
		a = base.B2i32(base.B2i32(uint32(l0+-48) < 10)|base.B2i32(uint32(l0|32+-97) < 26) == 0)
	}
	return a
}
func Fn7083(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == 32) | base.B2i32(uint32(l0+-9) < 5)
}
func Fn7084(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-65) < 26)
}
func Fn7085(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-48) < 10) | base.B2i32(uint32(l0|32+-97) < 6)
}
func Fn7086(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0+-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
func Fn7087(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0+-97) < 26 {
		a = l0 & 95
	} else {
		a = l0
	}
	return a
}
func Fn7088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, e int32
	if l1 != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l1)))
		g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		m.StepsLeft = a - 1
		c = Fn7093(m, f, g, l0)
		b = m.M
		a = m.StepsLeft
		if c != 0 {
			d = c
		} else {
			d = l0
		}
		e = d
	} else {
		e = l0
	}
	m.StepsLeft = a
	return e
}
func Fn7091(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, o, f, x, p, e, q, d, r, s, g, t, h, j, u, y int32
	var v, w, k, i, z, A, B, b, l int32
	n = *(*int32)(unsafe.Add(c, _consts[149]))
	if n != 0 {
		f = n
		goto f
	}
	o = 28034768
	*(*int32)(unsafe.Add(c, _consts[149])) = o
	f = o
f:
	if l0 != 14 {
		goto g
	}
	x = *(*int32)(unsafe.Add(c, uint32(f)))
	if x != 0 {
		goto h
	}
	p = 8529151
i:
	l = p
c:
	m.StepsLeft = a
	return l
g:
	e = l0 >> 16
	q = 65535
	d = l0 & q
	if d != q {
		goto d
	}
	if 5 < e {
		goto d
	}
	r = *(*int32)(unsafe.Add(c, uint32(f+e<<2)))
	if r != 0 {
		goto j
	}
	s = 8533991
k:
	l = s
	goto c
h:
	p = 8551439
	goto i
d:
	g = 8581403
	switch e + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		b = g
	case 3:
		goto n
	case 4:
		goto o
	}
a:
	l = b
	goto c
j:
	s = r + 8
	goto k
e:
	z = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if z == 0 {
		b = i
		goto a
	}
	A = *(*int32)(unsafe.Add(c, uint32(f+e<<2)))
	m.StepsLeft = a - 1
	B = Fn7088(m, i, A)
	c = m.M
	a = m.StepsLeft
	b = B
	goto a
b:
	if d == 0 {
		k = h
		goto p
	}
	j = h
	u = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn7221(m, j)
	c = m.M
	a = m.StepsLeft
	v = j + y + 1
	w = u + -1
	if w != 0 {
		j = v
		u = w
		goto q
	}
	k = v
p:
	if e == 1 {
		b = k
		goto a
	}
	i = k
	goto e
o:
	if 3 < uint32(d) {
		b = g
		goto a
	}
	h = 10416736
	goto b
n:
	t = 8581403
	if d == 0 {
		i = t
		goto e
	}
	b = t
	goto a
m:
	if 49 < uint32(d) {
		b = g
		goto a
	}
	h = 10416416
	goto b
l:
	if 1 < uint32(d) {
		b = g
		goto a
	}
	h = 10416400
	goto b
}
func Fn7092(m *base.Module) int32 {
	return 10416756
}
func Fn7094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d int32
	if l1 != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l1)))
		f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		m.StepsLeft = a - 1
		c = Fn7093(m, e, f, l0)
		b = m.M
		a = m.StepsLeft
		if c != 0 {
			d = c
		} else {
			d = l0
		}
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a
	return l0
}
func Fn7097(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, g, c, k, h, i, j, d, l, e, f int32
	n = *(*int32)(unsafe.Add(a, _consts[149]))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = 28034768
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == 0 {
		e = g
		f = c
		goto a
	}
	if c != g&255 {
		e = g
		f = c
		goto a
	}
	k = 1
	h = l0 + k
	i = l1 + k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		e = j
		f = d
		goto a
	}
	l = 1
	if d == j&255 {
		h = h + l
		i = i + l
		goto c
	}
	e = j
	f = d
a:
	m.StepsLeft = b
	return f - e&255
}
func Fn7110(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, u, v, j, k, l, w, x, d, g, y, z, A, B, C float64
	var n, D, o, c, p float64
	var h, i, E, q int64
	var e, r, F, s int32
	_ = F
	f = base.F64_add(l0, float64(-1416.0996898839683))
	h = base.I64_reinterpret_f64(f)
	e = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if 63 <= uint32(e+-969) {
		goto b
	}
	r = e
c:
	F = 0
	v = *(*float64)(unsafe.Add(a, _consts[275]))
	j = *(*float64)(unsafe.Add(a, _consts[276]))
	k = base.F64_add(base.F64_mul(f, v), j)
	l = base.F64_sub(k, j)
	w = *(*float64)(unsafe.Add(a, _consts[277]))
	x = *(*float64)(unsafe.Add(a, _consts[278]))
	d = base.F64_add(base.F64_mul(l, w), base.F64_add(base.F64_mul(l, x), f))
	g = base.F64_mul(d, d)
	y = *(*float64)(unsafe.Add(a, _consts[279]))
	z = *(*float64)(unsafe.Add(a, _consts[280]))
	A = *(*float64)(unsafe.Add(a, _consts[281]))
	B = *(*float64)(unsafe.Add(a, _consts[282]))
	i = base.I64_reinterpret_f64(k)
	s = base.I32_wrap_i64(i) << 4 & 2032
	C = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	n = base.F64_add(base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(d, y), z)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(d, A), B)), base.F64_add(C, d)))
	E = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	q = E + i<<45
	if r != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn7116(m, n, q, i)
	a = m.M
	b = m.StepsLeft
	c = D
a:
	p = float64(2.247116418577895e+307)
	m.StepsLeft = b
	return base.F64_mul(base.F64_mul(c, p), p)
b:
	if !(969 <= uint32(e)) {
		c = float64(1)
		goto a
	}
	if uint32(e) < 1033 {
		r = 0
		goto c
	}
	if h == -4503599627370496 {
		c = float64(0)
		goto a
	}
	if e == 2047 {
		c = base.F64_add(f, float64(1))
		goto a
	}
	if !(-1 < h) {
		m.StepsLeft = b - 1
		t = Fn7113(m, 0)
		a = m.M
		b = m.StepsLeft
		c = t
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn7114(m, 0)
	a = m.M
	b = m.StepsLeft
	c = u
	goto a
d:
	o = base.F64_reinterpret_i64(q)
	c = base.F64_add(base.F64_mul(o, n), o)
	goto a
}
func Fn7112(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn7113(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn7114(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn7122(m *base.Module, l0 int32) float64 {
	var a float64
	if l0 != 0 {
		a = math.Float64frombits(uint64(0xfff0000000000000))
	} else {
		a = math.Float64frombits(uint64(0x7ff0000000000000))
	}
	return a
}
func Fn7123(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn7140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, o, j, c, k, l, n, p, q, b, d int32
	if l0 != 0 {
		goto d
	}
	d = 0
c:
	return d
d:
	if l1 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = base.I32_extend8_s(e)
	if f < 0 {
		goto e
	}
	d = base.B2i32(f != 0)
	goto c
b:
	d = b
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 25
	b = -1
	goto b
e:
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	if g != 0 {
		i = g
		goto f
	}
	h = 28034768
	*(*int32)(unsafe.Add(a, _consts[149])) = h
	i = h
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		b = 1
		goto b
	}
	j = e + -194
	if 50 < uint32(j) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[285])))
	if 3 < uint32(l1) {
		goto g
	}
	if c<<(uint(l1*6+-6)%32) < 0 {
		goto a
	}
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	l = int32(uint32(k) >> 3)
	if 7 < uint32(l+-16|(l+c>>26)) {
		goto a
	}
	n = k + -128 | c<<6
	if !(n < 0) {
		b = 2
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 63 < uint32(p+-128) {
		goto a
	}
	if !(n<<6 < 0) {
		b = 3
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 63 < uint32(q+-128) {
		goto a
	}
	b = 4
	goto b
}
func Fn7143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		return 0
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	if 127 < uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
a:
	return c
b:
	c = k
	goto a
c:
	f = *(*int32)(unsafe.Add(b, _consts[149]))
	if f != 0 {
		h = f
		goto d
	}
	g = 28034768
	*(*int32)(unsafe.Add(b, _consts[149])) = g
	h = g
d:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l != 0 {
		goto e
	}
	if a&-128 == 57216 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 25
g:
	k = -1
	goto b
e:
	if 2047 < uint32(a) {
		goto h
	}
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
f:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
h:
	if uint32(a) < 55296 {
		goto i
	}
	if a&-8192 != 57344 {
		goto j
	}
i:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
j:
	if !(1048575 < uint32(a+-65536)) {
		d = 63
		e = 128
		s = a&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
		t = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
		u = int32(uint32(a)>>6)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
		v = int32(uint32(a)>>12)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
		c = 4
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 25
	goto g
}
func Fn7145(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn6950(m, e)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		*(*int32)(unsafe.Add(b, _consts[0])) = c
		d = -1
	} else {
		d = 0
	}
	m.StepsLeft = a
	return d
}
func Fn7148(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, h, b, d, e int32
	var i, f int64
	g = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	h = m.G0
	b = h - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn6961(m, g, l1, l2&255, b+8)
	c = m.M
	a = m.StepsLeft
	if d == 0 {
		i = *(*int64)(unsafe.Add(c, uint32(b)+8))
		f = i
	} else {
		if d == 76 {
			e = 70
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[0])) = e
		f = -1
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn7155(m *base.Module, l0 int32) {
	return
}
func Fn7157(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>4) & 1
}
func Fn7159(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == d {
		m.StepsLeft = a - 1
		f = Fn7154(m, l0)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c + 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a
	return e
}
func Fn7160(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	if -1 < a {
		b = a
	} else {
		*(*int32)(unsafe.Add(c, _consts[0])) = 8
		b = -1
	}
	return b
}
func Fn7167(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		m.StepsLeft = a - 1
		f = m.T0[d].(func(*base.Module, int32) int32)(m, e)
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
	m.StepsLeft = a
	return 0
}
func Fn7171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, e, y, f, z, l, g, A, h, c, n, o, p, q, i, r int32
	var s, t, j, u, v, B, d, k, C, D, w int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if x != 0 {
		goto c
	}
	k = l0 - l0
d:
	m.StepsLeft = a - 1
	C = Fn7176(m, l0, 1, k, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	if k != C {
		goto f
	}
	w = 0
g:
	m.StepsLeft = a
	return w
b:
	k = d - l0
	goto d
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
	i = o + p
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto h
	}
	t = q
	j = i
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if B != 0 {
		t = v
		j = j + u
		goto i
	}
	d = v
	goto b
c:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if y == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if z == 0 {
		d = f
		goto b
	}
	l = 3
	g = l0 + l
	if g&l == 0 {
		c = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return 0
f:
	w = -1
	goto g
}
func Fn7177(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == d {
		m.StepsLeft = a - 1
		f = Fn7154(m, l0)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c + 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a
	return e
}
func Fn7178(m *base.Module) int32 {
	return 28035056
}
func Fn7179(m *base.Module) {
	return
}
func Fn7180(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 28035056
	b = *(*int32)(unsafe.Add(a, _consts[286]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	}
	*(*int32)(unsafe.Add(a, _consts[286])) = l0
	return l0
}
func Fn7188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn7186(m, l0, 2147483647, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn7191(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 != 0 {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		return base.B2i32(a == 0)
	}
	return 1
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn7197(m, l0, l1, l2, 3811, l3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn7205(m *base.Module, l0 int32, l1 int32) {
	if l1 == 0 {
	} else {
		base.MemoryFill(m, l0, int32(0), l1)
	}
	return
}
func Fn7208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, e int32
	b = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
c:
	c = b + -1
	d = c + l0
	e = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if e != l1&255 {
		b = c
		goto b
	}
	goto a
	goto a
}
func Fn7210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, f, y, k, g, z, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, A, d, v, B int32
	_ = B
	if l0&3 == 0 {
		c = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if w != 0 {
		goto c
	}
	v = l0 - l0
d:
	m.StepsLeft = a - 1
	B = Fn7214(m, l0+v, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l0
b:
	v = d - l0
	goto d
a:
	l = c + -5
	n = c + -4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto e
	}
	s = p
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		s = u
		j = j + t
		goto f
	}
	d = u
	goto b
c:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if x == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		c = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn7211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, D, e, r, f, s, t, g, u, d, j, v, k, w, x int32
	var y, l, n, z, o, A, i, B, c, h, E, C int32
	p = l1 & 255
	if p == 0 {
		goto e
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q != 0 {
		goto f
	}
	h = l0
c:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == l1&255 {
		goto g
	}
	C = 0
h:
	m.StepsLeft = a
	return C
a:
	h = c
	goto c
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	v = -2139062144
	if (16843008-j|j)&v != v {
		o = d
		goto d
	}
	k = d
	w = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w ^ p*16843009
	y = -2139062144
	if (16843008-x|x)&y != y {
		o = k
		goto d
	}
	l = k + 4
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	z = -2139062144
	if (16843008-n|n)&z == z {
		k = l
		w = n
		goto i
	}
	o = l
d:
	A = o + -1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = A + 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B == 0 {
		c = i
		goto a
	}
	if B != l1&255 {
		A = i
		goto j
	}
	c = i
	goto a
k:
	e = l0 + 1
	if e&3 != 0 {
		goto l
	}
	d = e
	goto b
e:
	m.StepsLeft = a - 1
	D = Fn7221(m, l0)
	b = m.M
	a = m.StepsLeft
	h = l0 + D
	goto c
f:
	if q != l1&255 {
		goto k
	}
	h = l0
	goto c
l:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r == 0 {
		c = e
		goto a
	}
	if r == l1&255 {
		c = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		d = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 0 {
		c = f
		goto a
	}
	if s == l1&255 {
		c = f
		goto a
	}
	t = 3
	g = l0 + t
	if g&t == 0 {
		d = g
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u == 0 {
		c = g
		goto a
	}
	if u == l1&255 {
		c = g
		goto a
	}
	d = l0 + 4
	goto b
g:
	C = h
	goto h
}
func Fn7215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, d int32
	var c, e, B, n, C, D, E, F, o, f, G, g, p, h, q, H int32
	var I, J, K int32
	if (l1^l0)&3 == 0 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = l0
	p = l1
	h = L
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	if h&255 != 0 {
		goto f
	}
d:
	m.StepsLeft = b
	return l0
a:
	goto d
e:
	if l1&3 == 0 {
		d = l0
		c = l1
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r != 0 {
		goto g
	}
	goto d
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		g = d
		p = c
		h = e
		goto c
	}
	n = d
	C = c
	D = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		n = F
		C = o
		D = f
		goto h
	}
	g = F
	p = o
	h = f
	goto c
g:
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		d = t
		c = i
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		d = w
		c = j
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		d = y
		c = l
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	d = l0 + A
	c = l1 + A
	goto b
f:
	q = p + 1
	H = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
	goto a
	goto a
}
func Fn7217(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, e, z, f, A, n, g, B, h, c, o, p, q, r, i, s int32
	var t, u, j, v, w, C, d, x, k, l int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y != 0 {
		goto d
	}
	x = l0 - l0
e:
	k = x + 1
	m.StepsLeft = a - 1
	l = Fn7236(m, k)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, l, l0, k)
c:
	m.StepsLeft = a
	return l
b:
	x = d - l0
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
	i = p + q
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = i
		goto f
	}
	u = r
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if C != 0 {
		u = w
		j = j + v
		goto g
	}
	d = w
	goto b
d:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if z == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		d = f
		goto b
	}
	n = 3
	g = l0 + n
	if g&n == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn7225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var F, G, H, r, i, I, s, J, K, t, j, L, u, N, v, w int32
	var k, O, x, P, Q, R, e, b, c, h, ad, l, y, n, z, S int32
	var T, U, V, A, B, o, p, W, X, Y, C, D, q, Z, aa, ab int32
	var ac, E, g, f int32
	if (l1^l0)&3 == 0 {
		goto i
	}
	B = l1
	o = l2
	p = l0
d:
	if o == 0 {
		E = p
		goto c
	}
	W = B
	X = o
	Y = p
j:
	C = W
	D = X
	q = Y
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Z)
	if Z != 0 {
		goto l
	}
	g = q
	f = D
a:
	if f == 0 {
		goto m
	}
	base.MemoryFill(m, g, int32(0), f)
m:
	m.StepsLeft = d
	return l0
c:
	g = E
	f = 0
	goto a
i:
	F = base.B2i32(l2 != 0)
	if l1&3 != 0 {
		goto n
	}
	e = l1
	b = l2
	c = l0
	h = F
b:
	if h == 0 {
		E = c
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		goto o
	}
	g = c
	f = b
	goto a
n:
	if l2 == 0 {
		e = l1
		b = l2
		c = l0
		h = F
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	if G == 0 {
		g = l0
		f = l2
		goto a
	}
	H = 1
	r = l0 + H
	i = l2 + -1
	I = 0
	s = l1 + H
	if s&3 == I {
		goto e
	}
	if i == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(J)
	if J == 0 {
		g = r
		f = i
		goto a
	}
	K = 2
	t = l0 + K
	j = l2 + -2
	L = 0
	u = l1 + K
	if u&3 == L {
		goto f
	}
	if j == 0 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(N)
	if N == 0 {
		g = t
		f = j
		goto a
	}
	v = 3
	w = l0 + v
	k = l2 + -3
	O = 0
	x = l1 + v
	if x&v == O {
		goto g
	}
	if k == 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(P)
	if P == 0 {
		g = w
		f = k
		goto a
	}
	Q = 4
	R = l2 + -4
	e = l1 + Q
	b = R
	c = l0 + Q
	h = base.B2i32(R != 0)
	goto b
e:
	e = s
	b = i
	c = r
	h = base.B2i32(i != I)
	goto b
f:
	e = u
	b = j
	c = t
	h = base.B2i32(j != L)
	goto b
g:
	e = x
	b = k
	c = w
	h = base.B2i32(k != O)
	goto b
o:
	if uint32(b) < 4 {
		B = e
		o = b
		p = c
		goto d
	}
	l = e
	y = b
	n = c
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	S = -2139062144
	if (16843008-z|z)&S != S {
		W = l
		X = y
		Y = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	T = 4
	U = n + T
	V = l + T
	A = y + -4
	if 3 < uint32(A) {
		l = V
		y = A
		n = U
		goto p
	}
	B = V
	o = A
	p = U
	goto d
h:
	E = ab
	goto c
l:
	aa = 1
	ab = q + aa
	ac = D + -1
	if ac != 0 {
		C = C + aa
		D = ac
		q = ab
		goto k
	}
	goto h
	goto h
}
func Fn7226(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	e := m.M
	var v, K, h, w, x, i, L, j, y, z, k, N, l, A, B, C int32
	var n, O, D, d, a, b, P, o, r, Q, E, F, G, s, t, p int32
	var f, g, q, H, R, I, u, J int32
	v = 0
	if l0&3 == v {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if K != 0 {
		goto f
	}
	f = l0
	g = l1
b:
	q = f
	H = g
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = int32(*(*uint8)(unsafe.Add(e, uint32(q))))
	if R != 0 {
		goto h
	}
	u = q
i:
	if u != 0 {
		goto j
	}
	J = l1
k:
	m.StepsLeft = c
	return J
c:
	u = 0
	goto i
a:
	if d == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if P == 0 {
		t = a
		p = b
		goto e
	}
	if uint32(b) < 4 {
		t = a
		p = b
		goto e
	}
	o = a
	r = b
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(e, uint32(o)))
	E = Q ^ 0
	F = -2139062144
	if (16843008-E|E)&F != F {
		f = o
		g = r
		goto b
	}
	G = o + 4
	s = r + -4
	if 3 < uint32(s) {
		o = G
		r = s
		goto l
	}
	t = G
	p = s
e:
	if p == 0 {
		goto c
	}
	f = t
	g = p
	goto b
d:
	d = base.B2i32(l1 != v)
	a = l0
	b = l1
	goto a
f:
	h = l1 + -1
	w = 0
	x = base.B2i32(h != w)
	i = l0 + 1
	if i&3 == w {
		d = x
		a = i
		b = h
		goto a
	}
	if h == 0 {
		d = x
		a = i
		b = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(e, uint32(i))))
	if L == 0 {
		f = i
		g = h
		goto b
	}
	j = l1 + -2
	y = 0
	z = base.B2i32(j != y)
	k = l0 + 2
	if k&3 == y {
		d = z
		a = k
		b = j
		goto a
	}
	if j == 0 {
		d = z
		a = k
		b = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	if N == 0 {
		f = k
		g = j
		goto b
	}
	l = l1 + -3
	A = 0
	B = base.B2i32(l != A)
	C = 3
	n = l0 + C
	if n&C == A {
		d = B
		a = n
		b = l
		goto a
	}
	if l == 0 {
		d = B
		a = n
		b = l
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	if O == 0 {
		f = n
		g = l
		goto b
	}
	D = l1 + -4
	d = base.B2i32(D != 0)
	a = l0 + 4
	b = D
	goto a
h:
	I = H + -1
	if I != 0 {
		q = q + 1
		H = I
		goto g
	}
	goto c
j:
	J = u - l0
	goto k
}
func Fn7227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, f, u, v, g, h, l, w, n, o, p, i, j, x, k int32
	var q, d, r, y, s int32
	var e int64
	t = m.G0
	c = t - 32
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if u != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	v = Fn7212(m, l0, base.I32_extend8_s(f))
	b = m.M
	a = m.StepsLeft
	d = v
a:
	m.G0 = c + 32
	r = l0 + (d - l0)
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if y != 0 {
		goto d
	}
	s = 0
e:
	m.StepsLeft = a
	return s
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(c))) = e
	g = l1 + 1
	h = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = c + int32(uint32(h)>>3)&28
	w = *(*int32)(unsafe.Add(b, uint32(l)))
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l))) = int32(int64(w) | int64(n<<(uint(h)%32)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if o != 0 {
		g = g + n
		h = o
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if p == 0 {
		d = l0
		goto a
	}
	i = l0
	j = p
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(j)>>3)&28)))
	if int32(uint32(x)>>(uint(j)%32))&1 != 0 {
		d = i
		goto a
	}
	k = i + 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != 0 {
		i = k
		j = q
		goto g
	}
	d = k
	goto a
d:
	s = r
	goto e
}
func Fn7228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var A, e, B, f, C, l, g, D, h, c, n, o, p, q, i, r int32
	var s, t, j, u, v, E, d, w, k, x, y, F, z int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A != 0 {
		goto d
	}
	w = l0 - l0
e:
	k = w + 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto g
	}
	z = 0
h:
	m.StepsLeft = a
	return z
b:
	w = d - l0
	goto e
a:
	n = c + -5
	o = c + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	i = o + p
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto i
	}
	t = q
	j = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E != 0 {
		t = v
		j = j + u
		goto j
	}
	d = v
	goto b
d:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if C == 0 {
		d = f
		goto b
	}
	l = 3
	g = l0 + l
	if g&l == 0 {
		c = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
c:
	z = y
	goto h
g:
	x = k + -1
	y = x + l0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if F != l1&255 {
		k = x
		goto f
	}
	goto c
	goto c
}
func Fn7235(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7236(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7238(m *base.Module, l0 int32) {
	f := m.StepsLeft
	a := m.M
	var R, z, C, D, d, A, c, aL, i, aM, k, E, aN, aO, s, S int32
	var T, U, V, W, l, t, F, u, X, Y, Z, aa, g, ab, ac, aP int32
	var aQ, aR, aS, G, H, e, b, q, aT, aU, aV, ad, aW, ae, af, aX int32
	var aY, B, v, n, I, aZ, a0, w, ag, ah, ai, aj, ak, o, x, J int32
	var y, al, am, h, an, ao, a1, a2, a3, a4, K, L, j, N, ap, aq int32
	var ar, a5, O, as, at, r, P, au, av, aw, a6, Q, p, a7, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, a8, a9, aI, aJ, aK int32
	_, _, _, _, _, _, _ = aN, aQ, aU, aX, aZ, a2, a8
	if l0 == 0 {
		goto b
	}
	R = -8
	z = l0 + R
	C = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	D = C & R
	d = z + D
	if C&1 != 0 {
		e = D
		b = z
		goto a
	}
	if C&2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = z - A
	aL = *(*int32)(unsafe.Add(a, _consts[287]))
	if uint32(c) < uint32(aL) {
		goto b
	}
	i = A + D
	aM = *(*int32)(unsafe.Add(a, _consts[288]))
	if c == aM {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(A) {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != E {
		goto n
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[289]))
	*(*int32)(unsafe.Add(a, _consts[289])) = aO & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
	e = i
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&1 == 0 {
		goto b
	}
	if q&2 != 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, _consts[290]))
	if d != aT {
		goto p
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[290])) = b
	aV = *(*int32)(unsafe.Add(a, _consts[291]))
	ad = aV + e
	*(*int32)(unsafe.Add(a, _consts[291])) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad | 1
	aW = *(*int32)(unsafe.Add(a, _consts[288]))
	if b != aW {
		goto b
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[292])) = ae
	*(*int32)(unsafe.Add(a, _consts[288])) = ae
d:
	m.StepsLeft = f
	return
b:
	goto d
e:
	if s == 0 {
		e = i
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = ab << 2
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293])))
	if c != aP {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293]))) = g
	if g != 0 {
		goto g
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[294]))
	*(*int32)(unsafe.Add(a, _consts[294])) = aR & base.I32_rotl(int32(-2), ab)
	e = i
	b = c
	goto a
r:
	g = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	e = i
	b = c
	goto a
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = 3
	if Z&aa != aa {
		e = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z & -2
	*(*int32)(unsafe.Add(a, _consts[292])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	goto d
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		S = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(S)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
		g = k
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T == 0 {
		goto s
	}
	V = T
	W = c + 20
t:
	t = V
	u = W
	l = t
	F = u
h:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X != 0 {
		t = X
		u = l + 20
		l = t
		F = u
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Y != 0 {
		t = Y
		u = l + 16
		l = t
		F = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = l
	goto e
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U == 0 {
		goto r
	}
	V = U
	W = c + 16
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
u:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H == 0 {
		e = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	e = i
	b = c
	goto a
q:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aS != c {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
w:
	if g == 0 {
		e = i
		b = c
		goto a
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	goto w
i:
	if 255 < uint32(j) {
		goto x
	}
	N = j & 248
	ap = N + 28037188
	aq = *(*int32)(unsafe.Add(a, _consts[289]))
	ar = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if aq&ar != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[289])) = int32(int64(aq) | int64(ar))
	O = ap
z:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[295]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != af {
		j = v
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[292])) = v
	goto d
f:
	if w == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = an << 2
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[293])))
	if d != a1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[293]))) = h
	if h != 0 {
		goto j
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[294]))
	*(*int32)(unsafe.Add(a, _consts[294])) = a3 & base.I32_rotl(int32(-2), an)
	goto c
B:
	h = 0
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	j = e
	goto i
p:
	af = *(*int32)(unsafe.Add(a, _consts[288]))
	if d == af {
		aX = 0
		*(*int32)(unsafe.Add(a, _consts[288])) = b
		aY = *(*int32)(unsafe.Add(a, _consts[292]))
		B = aY + e
		*(*int32)(unsafe.Add(a, _consts[292])) = B
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
		*(*int32)(unsafe.Add(a, uint32(b+B))) = B
		goto d
	}
	v = q&-8 + e
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(q) {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != I {
		goto D
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[289]))
	*(*int32)(unsafe.Add(a, _consts[289])) = a0 & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
	goto c
C:
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == d {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	h = n
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	goto c
E:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ah == 0 {
		goto F
	}
	aj = ah
	ak = d + 20
G:
	x = aj
	y = ak
	o = x
	J = y
k:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if al != 0 {
		x = al
		y = o + 20
		o = x
		J = y
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != 0 {
		x = am
		y = o + 16
		o = x
		J = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	h = o
	goto f
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ai == 0 {
		goto B
	}
	aj = ai
	ak = d + 16
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = h
H:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = h
	goto c
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a4 != d {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
J:
	if h == 0 {
		goto c
	}
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
	goto J
x:
	if 16777215 < uint32(j) {
		r = 31
		goto K
	}
	as = base.I32_clz(int32(uint32(j) >> 8))
	at = 1
	r = int32(uint32(j)>>(uint(38-as)%32))&at | as<<(uint(at)%32) ^ 62
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	P = r << 2
	au = *(*int32)(unsafe.Add(a, _consts[294]))
	av = int32(1) << (uint(r) % 32)
	if au&av != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[293]))) = b
	*(*int32)(unsafe.Add(a, _consts[294])) = int32(int64(au) | int64(av))
	az = 8
	aA = 24
	aB = P + 28037452
M:
	aD = az
	aE = aA
	aF = b
	aG = b
	aH = aB
N:
	*(*int32)(unsafe.Add(a, uint32(b+aE))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aF
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[296]))
	aI = -1
	aJ = a9 + aI
	if aJ != 0 {
		goto O
	}
	aK = aI
P:
	*(*int32)(unsafe.Add(a, _consts[296])) = aK
	goto b
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[295])))
	O = a5
	goto z
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	aD = 24
	aE = 8
	aF = 0
	aG = p
	aH = aC
	goto N
L:
	if r == 31 {
		goto R
	}
	aw = 25 - int32(uint32(r)>>1)
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[293])))
	Q = j << (uint(aw) % 32)
	p = a6
T:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a7&-8 == j {
		goto Q
	}
	ax = p + int32(uint32(Q)>>29)&4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if ay != 0 {
		Q = Q << 1
		p = ay
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = b
	az = 8
	aA = 24
	aB = p
	goto M
R:
	aw = 0
	goto S
O:
	aK = aJ
	goto P
}
func Fn7262(m *base.Module) int32 {
	return 0
}
