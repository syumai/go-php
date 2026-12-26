package p36

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p35"
	"math"
	"unsafe"
)

func Fn148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, y, z, A, f, l, n, o, B, p, q, r, s, g, h, c int32
	var i, d, C, D, t, u, E, e, j, v, w, F, x int32
	k = l1 & 3
	if k == 0 {
		f = l0
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[0])))
	m.StepsLeft = a - 1
	z = Fn145(m, l0, y, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
e:
	l = int32(uint32(l1) >> 2)
	if l == 0 {
		x = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if n != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn147(m, 625)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = o
	p = 0
	q = o
g:
	r = f
	s = l
	g = p
	h = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g {
	case 0:
		goto h
	default:
	}
	c = r
	i = s
	d = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&1 == 0 {
		e = c
		goto j
	}
	m.StepsLeft = a - 1
	C = Fn149(m, c, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t < 8 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7238(m, c)
	b = m.M
	a = m.StepsLeft
l:
	e = C
j:
	j = int32(uint32(i) >> 1)
	if j == 0 {
		x = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	if v != 0 {
		c = e
		i = j
		d = v
		goto i
	}
	m.StepsLeft = a - 1
	w = Fn149(m, d, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = w
		r = e
		s = j
		g = 0
		h = w
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return x
f:
	p = 1
	q = n
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	g = 1
	goto c
d:
	goto l
k:
	u = t << 2
	E = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(b, uint32(c))) = E
	*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[2]))) = c
	goto d
}
func Fn155(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var h, u, i, j, a, B, k, c, C, l, d, D, n, e, E, o int32
	var p, v, b, w, F, x, y, G, g, q, r, z, H, A, s, t int32
	_, _, _, _ = B, C, D, E
	h = l0 + 20
	u = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	i = h + u<<2
	j = i + -4
	a = *(*int32)(unsafe.Add(f, uint32(j)))
	B = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = 16
	} else {
		k = 0
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	C = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	D = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	E = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		v = 32
	} else {
		v = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = v
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if 10 < uint32(b) {
		if u < 2 {
			g = 0
			q = j
		} else {
			y = i + -8
			G = *(*int32)(unsafe.Add(f, uint32(y)))
			g = G
			q = y
		}
		r = b + -11
		if r != 0 {
			z = 43 - b
			if uint32(q) <= uint32(h) {
				A = 0
			} else {
				H = *(*int32)(unsafe.Add(f, uint32(q+-4)))
				A = H
			}
			s = int32(int64(int32(uint32(A)>>(uint(z)%32))) | int64(g<<(uint(r)%32)))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(g)>>(uint(z)%32))))
		} else {
			s = g
			t = a
		}
	} else {
		w = 11 - b
		if uint32(j) <= uint32(h) {
			x = 0
		} else {
			F = *(*int32)(unsafe.Add(f, uint32(i+-8)))
			x = F
		}
		s = int32(int64(int32(uint32(x)>>(uint(w)%32))) | int64(a<<(uint(b+21)%32)))
		t = int32(uint32(a) >> (uint(w) % 32))
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(t|1072693248)<<32 | base.I64_extend_i32_u(s))
}
func Fn263(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, s, f, c, t, u, v, k, w, x, y, z, A, l, B int32
	var C, D, g, h, i, n, o, p, q, r, j int32
	var E int64
	d = l0
	e = -2128831035
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(l0+l1) <= uint32(d)) {
		s = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		d = d + 1
		e = e*16777619 ^ s
		goto f
	}
	f = e&1023<<2 + 11159660
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u == t {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if l2 <= E {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	l = y - k + -33
h:
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	m.StepsLeft = b
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != B {
		goto d
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if l1 != C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 0
	if l1 == g {
		j = g
		goto e
	}
	h = l0
	i = D
	n = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o != p {
		goto j
	}
	q = 1
	r = n + -1
	if r != 0 {
		h = h + q
		i = i + q
		n = r
		goto i
	}
	j = g
e:
	if j == 0 {
		goto b
	}
d:
	f = c + 12
	goto a
g:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	l = z - (k + A) + -34
	goto h
j:
	j = o - p
	goto e
}
func Fn303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, o, f, g, h, p, i, j, q, r, s, k, t, l int32
	var u, v, w, x, y, z, n, A int32
	_ = y
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if c == 0 {
		goto b
	}
	d = 71
	m.StepsLeft = b - 1
	e = Fn7212(m, c, d)
	a = m.M
	b = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == d {
		goto d
	}
	f = 0
e:
	if f != 0 {
		goto f
	}
	g = 103
	m.StepsLeft = b - 1
	h = Fn7212(m, c, g)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == g {
		goto g
	}
	i = 0
h:
	if i == 0 {
		goto b
	}
f:
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, 1, j, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	y = Fn5226(m, 11252608, l0, 11257248)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	m.StepsLeft = b
	return 0
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if s == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	l = t + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn5094(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	w = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 775
	*(*int32)(unsafe.Add(a, _consts[8])) = w
	goto i
d:
	f = e
	goto e
g:
	i = h
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn305(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, o, f, g, h, p, i, j, q, r, s, k, t, l int32
	var u, v, w, x, y, z, n, A int32
	_ = y
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if c == 0 {
		goto b
	}
	d = 67
	m.StepsLeft = b - 1
	e = Fn7212(m, c, d)
	a = m.M
	b = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == d {
		goto d
	}
	f = 0
e:
	if f != 0 {
		goto f
	}
	g = 99
	m.StepsLeft = b - 1
	h = Fn7212(m, c, g)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == g {
		goto g
	}
	i = 0
h:
	if i == 0 {
		goto b
	}
f:
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, 2, j, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	y = Fn5226(m, 11252608, l0, 11257264)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	m.StepsLeft = b
	return 0
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if s == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	l = t + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	Fn5094(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	w = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 775
	*(*int32)(unsafe.Add(a, _consts[12])) = w
	goto i
d:
	f = e
	goto e
g:
	i = h
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, l, f, n, o, p, c, q, r, s, g, t, u, v int32
	var d, w, x, h, y, i int32
	var z, A int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[14])) = k
	e = 11253624
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	if f != n {
		c = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	c = p
e:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = r + 16
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if g != t {
		d = g
		goto g
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	d = v
g:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = x + 16
f:
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	i = (y - h) >> 4
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, h, d, e, n, o, p, q, i, r, f, s, t int32
	var u, v, g, w int32
	_ = s
	j = m.G0
	c = j - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn350(m, l0, l1, c+16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l != 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if e == 0 {
		goto b
	}
	if e != 51 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != n {
		goto c
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	if o != 0 {
		g = 0
		goto d
	}
	if l0 != 0 {
		i = l0
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 16
	f = 0
	m.StepsLeft = b - 1
	s = Fn3405(m, f, f, 8438278, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = f
d:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return g
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, c+16, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto d
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, c, h, i, j, e, p, q, k, r, s, t, u, v, l int32
	var w, f, x, y, n, z, A, g int32
	_ = z
	d = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	e = Fn349(m, i, j, d, 8476701, 9, c+16, d, d, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		f = h
		goto c
	case 1:
		g = h
		goto b
	default:
		l = h
	case 6:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = l
c:
	if f == -1 {
		goto f
	}
	g = f
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	s = Fn5426(m, k+16, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = s
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v
		l = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	if x != 0 {
		g = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 16
	n = 0
	m.StepsLeft = b - 1
	z = Fn3405(m, n, n, 8527947, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = -1
	goto b
}
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, c, g, e, h, i, j, b, k int32
	f = l0
	m.StepsLeft = d - 1
	c = Fn417(m, 20)
	a = m.M
	d = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	if l1 == e {
		if l2 == 0 {
			if l3 != 0 {
				j = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
				switch j + -64 {
				case 0:
					b = l3 + 20
				case 1:
					b = l3 + 20
				default:
					b = l3 + 4
				}
			} else {
				b = 11252084
			}
		} else {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		}
	} else {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		switch h + -64 {
		case 0:
			b = l1 + 20
		case 1:
			b = l1 + 20
		default:
			b = l1 + 4
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	m.StepsLeft = d
	return c
}
func Fn495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, e, k, l, n, f, o, p, g, q, r, d, h, s, t int32
	var u, v, i, w, x int32
	_ = s
	j = m.G0
	c = j - 48
	m.G0 = c
	e = c + 8
	base.MemoryFill(m, e, int32(0), int32(40))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
c:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if g != 0 {
		d = 0
		h = g
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q&64 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	d = l1
	h = l1
d:
	m.StepsLeft = b - 1
	s = Fn5237(m, 11252652, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	i = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn326(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.G0 = c + 48
		m.StepsLeft = b
		return f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn508(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, g, p, q, e, d, r, s, t int32
	var u, f int32
	_, _, _ = i, n, t
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 11164616
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	if base.B2i32(j == 0) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	n = Fn3405(m, l, k, 8564691, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	f = -1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
d:
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1 <= g {
		goto f
	}
	e = 0
g:
	d = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if l0 == 125 {
		goto h
	}
	if d == 123 {
		goto b
	}
h:
	if l0 == 93 {
		goto i
	}
	if d == 91 {
		goto b
	}
i:
	if l0 == 41 {
		goto c
	}
	if d != 40 {
		goto c
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn511(m, d, r, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = -1
		goto a
	}
e:
	m.StepsLeft = b
	return 0
f:
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	e = p + q*(g+-1)
	goto g
c:
	t = 11164616
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = u + -1
	f = 0
	goto a
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, s, g, j, I, t, J, K, c, L, k, N, l, O int32
	var u, n, P, o, f, v, w, x, y, p, z, A, B, q, C, D int32
	var Q, h, E, R, S, F, r, T, G, H int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if d == 0 {
		goto d
	}
	if d == l2&255 {
		goto d
	}
	s = e + 1
	if d == 39 {
		goto g
	}
	if d != 34 {
		e = s
		goto c
	}
g:
	g = s
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if j == 0 {
		goto e
	}
	if j == d {
		goto e
	}
	if j != 92 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if I == d {
		t = 2
		goto j
	}
i:
	t = 1
j:
	g = g + t
	goto h
d:
	if d != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	J = Fn5425(m, i)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&3 == 0 {
		f = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if L != 0 {
		goto l
	}
	E = c - c
m:
	G = J
	H = c + E
n:
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	m.StepsLeft = a
	return G
e:
	e = g + base.B2i32(j != 0)
	goto c
k:
	m.StepsLeft = a - 1
	R = Fn5426(m, i, e-i)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	F = e + -1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = F + 1
	T = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if T == l2&255 {
		F = r
		goto o
	}
	G = R
	H = r
	goto n
f:
	m.StepsLeft = a
	return 0
b:
	E = h - c
	goto m
a:
	v = f + -5
	w = f + -4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	p = w + x
	z = *(*int32)(unsafe.Add(b, uint32(p)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = p
		goto p
	}
	B = y
	q = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Q != 0 {
		B = D
		q = q + C
		goto q
	}
	h = D
	goto b
l:
	k = c + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if O == 0 {
		h = l
		goto b
	}
	u = 3
	n = c + u
	if n&u == 0 {
		f = n
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if P == 0 {
		h = n
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto b
	}
	f = o
	goto a
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, A, B, C, e, h, k, f, D, q, r, c, l, s, E, o int32
	var F, t, u, i, n, v, G, g, w, d, H, x, y, I, z, J int32
	var j, K, L int32
	_ = A
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 5119 < uint32(p) {
		e = p
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn544(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = C
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	D = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	q = h
	r = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn7206(m, q, D, r)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto b
	}
	l = h - c + e
	if f < l {
		goto h
	}
	s = l
i:
	m.StepsLeft = a - 1
	E = Fn7207(m, k, c, s)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto j
	}
	if 0&base.B2i32(l < f) == 0 {
		goto b
	}
j:
	q = c + 1
	r = l + -1
	goto g
f:
	m.StepsLeft = a
	return 0
a:
	if g != 0 {
		goto k
	}
	m.StepsLeft = a
	return 0
l:
	o = c - h
	if l2 == 0 {
		g = o
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	t = h
	u = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn7206(m, t, F, u)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto c
	}
	n = h - i + e
	if f < n {
		goto n
	}
	v = n
o:
	m.StepsLeft = a - 1
	G = Fn7207(m, k, i, v)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		goto p
	}
	if 1&base.B2i32(n < f) == 0 {
		goto c
	}
p:
	t = i + 1
	u = n + -1
	goto m
q:
	if c != 0 {
		goto l
	}
	g = e
	goto a
b:
	goto q
h:
	s = f
	goto i
r:
	if i == 0 {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	g = o
	goto a
c:
	goto r
n:
	v = f
	goto o
k:
	w = 5119
	if uint32(g) < uint32(w) {
		goto s
	}
	d = w
t:
	if d == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryCopy(m, l1, H, d)
u:
	x = l1 + d
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(y)
	if c == y {
		j = d
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(x+-1))))
	if I != 13 {
		j = d
		goto d
	}
	z = d + -1
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+z))) = uint8(J)
	j = z
d:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = K - j
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = L + j
	m.StepsLeft = a
	return j
s:
	d = g
	goto t
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, k, g, h, l, n, i, o, d, p, j, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, f, D, E int32
	_, _, _ = s, v, A
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		m.StepsLeft = b
		return -1
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 8643248 {
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+96))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g+l2) < uint32(l) {
		f = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	d = Fn2826(m, o, 8447549, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	j = 0
	m.StepsLeft = b - 1
	Fn6840(m, j, 2, 8556316, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	D = Fn2934(m, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
c:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	s = Fn2934(m, d, i+16, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	v = Fn2923(m, u, 3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	y = x | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	A = Fn2944(m, z, g, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		f = C
		goto b
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, j, k, f, d, l, g, n, o, p, h, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _ = r, w, B
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 11157628 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn562(m, e, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b
	return -1
c:
	if l2 != 0 {
		goto d
	}
	if l1|l2 != 0 {
		goto e
	}
	f = 0
f:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	d = Fn2828(m, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	g = 0
	m.StepsLeft = b - 1
	Fn6840(m, g, 2, 8557664, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	f = -1
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	r = Fn2934(m, d, h+16, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+96))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	w = Fn2923(m, v, 3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	z = y | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	B = Fn2944(m, A, u, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn562(m, D, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return E
}
func Fn677(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, d, w, c, W, i, X, j, Y, x, k, Z, q, e, y, z int32
	var A, B, r, C, D, E, s, F, G, aa, g, H, ab, l, ac, n int32
	var ad, I, o, ae, t, f, J, K, L, N, u, O, P, Q, v, R int32
	var S, af, h, T, U, ag, ah, ai, aj, ak, al, p, am, an, ao, ap int32
	var aq, ar int32
	_, _ = ai, ao
	V = m.G0
	d = V - 48
	m.G0 = d
	w = *(*int32)(unsafe.Add(b, _consts[22]))
	if w != 0 {
		goto g
	}
	c = 8449684
h:
	if c == 0 {
		goto i
	}
	if l0&3 == 0 {
		e = l0
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if W != 0 {
		goto j
	}
	H = l0 - l0
k:
	if c&3 == 0 {
		f = c
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab != 0 {
		goto l
	}
	T = c - c
m:
	m.StepsLeft = a - 1
	U = Fn5415(m, H+T+128)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, _consts[24]))
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = ah
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = l0
	m.StepsLeft = a - 1
	ai = Fn7183(m, U, 8573149, d+32)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = U
n:
	am = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	if am != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	an = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	ao = Fn7168(m, an, 8435309, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn5416(m, p)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	ak = Fn5425(m, 8573073)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = ak
	goto n
g:
	c = w + 16
	goto h
d:
	H = g - l0
	goto k
b:
	y = e + -5
	z = e + -4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(b, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto p
	}
	E = B
	s = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 1
	G = E + F
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aa != 0 {
		E = G
		s = s + F
		goto q
	}
	g = G
	goto d
j:
	i = l0 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		g = i
		goto d
	}
	j = l0 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		g = j
		goto d
	}
	x = 3
	k = l0 + x
	if k&x == 0 {
		e = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Z == 0 {
		g = k
		goto d
	}
	q = l0 + 4
	if q&3 != 0 {
		g = q
		goto d
	}
	e = q
	goto b
e:
	T = h - c
	goto m
c:
	J = f + -5
	K = f + -4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(b, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto r
	}
	Q = N
	v = u
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	af = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if af != 0 {
		Q = S
		v = v + R
		goto s
	}
	h = S
	goto e
l:
	l = c + 1
	if l&3 == 0 {
		f = l
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ac == 0 {
		h = l
		goto e
	}
	n = c + 2
	if n&3 == 0 {
		f = n
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ad == 0 {
		h = n
		goto e
	}
	I = 3
	o = c + I
	if o&I == 0 {
		f = o
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ae == 0 {
		h = o
		goto e
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto e
	}
	f = t
	goto c
a:
	m.StepsLeft = a
	return
o:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = p
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8435481, d+16)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn715(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, d, j, k, q, r, s, t, u, v, w, x, c int32
	var y, l, z, A, B, C, D, f, n, E, o, F int32
	var p, G, H int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	d = h
b:
	if d != 0 {
		k = d
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto f
	}
	k = j
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b
	return l0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	d = e
	goto b
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if t != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	u = Fn5420(m, 28)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
h:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	l = base.I32_wrap_i64(p)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if z != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn5420(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, f, E, n)
k:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	m.StepsLeft = b - 1
	Fn717(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	w = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		c = w
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	C = Fn5415(m, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto j
}
func Fn734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, r, g, h, i, j, k, l, n, s, o, p, t int32
	var f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = base.B2i32(e|32 == 120)
	if e|32 == 120 {
		goto c
	}
	i = e
	j = d
d:
	if 9 < uint32(base.I32_extend8_s(i)+-48) {
		goto b
	}
	k = 10
	l = j
e:
	m.StepsLeft = b - 1
	n = Fn7204(m, l, c+12, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = -1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if t != 59 {
		f = p
		goto a
	}
	if 1114111 < n {
		f = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	f = -1
	goto a
c:
	g = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if r == 0 {
		goto g
	}
	if base.B2i32(uint32(h+-48) < 10)|base.B2i32(uint32(h|32+-97) < 6) == 0 {
		goto b
	}
	if e|32 == 120 {
		k = 16
		l = g
		goto e
	}
g:
	i = h
	j = g
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn735(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, a int32
	b = 1
	switch base.I32_rotl(l1, int32(28)) {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
		a = b
	}
a:
	return a
c:
	if uint32(l0+-32) < 55264 {
		a = b
		goto a
	}
	if 13 < uint32(l0) {
		goto e
	}
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		a = b
		goto a
	}
e:
	a = base.B2i32(uint32(l0+-65536) < 4294967294) & base.B2i32(uint32(l0+-57344) < 1056768)
	goto a
d:
	if uint32(l0+-32) < 95 {
		a = b
		goto a
	}
	if uint32(l0+-160) < 55136 {
		a = b
		goto a
	}
	if base.B2i32(l0 != 11)&base.B2i32(uint32(l0+-9) < 5) != 0 {
		a = b
		goto a
	}
	c = 0
	if uint32(l0+-1114112) < 4293910528 {
		a = c
		goto a
	}
	d = 65534
	if l0&d == d {
		a = c
		goto a
	}
	return base.B2i32(uint32(l0+-65008) < 4294967264)
b:
	if uint32(l0+-32) < 95 {
		a = b
		goto a
	}
	if 13 < uint32(l0) {
		goto f
	}
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		a = b
		goto a
	}
f:
	if uint32(l0+-160) < 55136 {
		a = b
		goto a
	}
	return base.B2i32(uint32(l0+-57344) < 1056768)
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, h, i, e, f, j, k, l, c, d, n, o, p, q, g int32
	a = l2
	switch l1 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	default:
		g = 0
	}
c:
	return g
a:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	g = 1
	goto c
b:
	if uint32(a) <= 127 {
		goto a
	}
	if !(2047 < uint32(a)) {
		h = a&63 | 128
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(h)
		i = int32(uint32(a)>>6) | 192
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(i)
		return 2
	}
	if !(65535 < uint32(a)) {
		e = 63
		f = 128
		j = a&e | f
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(j)
		k = int32(uint32(a)>>12) | 224
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(k)
		l = int32(uint32(a)>>6)&e | f
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
		return 3
	}
	c = 63
	d = 128
	n = a&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(n)
	o = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	p = int32(uint32(a)>>6)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 4
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, i, j, k, E, l, n, o, W, X, F, G, H, p, q, r int32
	var s, I, t, u, v, Y, Z, J, K, L, w, N, g, c, e, h int32
	var x, y, O, z, A, B, aa, ab, P, Q, R, C, S, T, U, d int32
	var ac, ad, f int32
	var V, ae, af float32
	D = 9184304
	i = 8513777
	m.StepsLeft = a - 1
	j = Fn7221(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn7221(m, l0)
	b = m.M
	a = m.StepsLeft
	if i != l0 {
		goto f
	}
	p = 0
b:
	if p == 0 {
		f = D
		goto a
	}
	q = 8405533
	m.StepsLeft = a - 1
	r = Fn7221(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn7221(m, l0)
	b = m.M
	a = m.StepsLeft
	if q != l0 {
		goto g
	}
	w = 0
c:
	if w == 0 {
		f = D
		goto a
	}
	V = base.F32_convert_i32_s(l1)
	N = 0
	g = N
	c = 9164224
	e = N
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	x = Fn7221(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn7221(m, h)
	b = m.M
	a = m.StepsLeft
	if l0 != h {
		goto j
	}
	C = 0
d:
	if C != 0 {
		T = g
		U = e
		goto k
	}
	if e != 0 {
		goto l
	}
	if l1 == -1 {
		goto e
	}
l:
	ae = *(*float32)(unsafe.Add(b, uint32(c+8)))
	if base.F32_eq(ae, V) != 0 {
		goto e
	}
	if e != 0 {
		goto m
	}
	S = c
n:
	T = S
	U = 1
k:
	g = T
	c = c + 16
	e = U
	goto h
e:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return f
f:
	if uint32(j) < uint32(k) {
		goto o
	}
	E = k
p:
	l = i
	n = l0
	o = E
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto r
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	F = 1
	G = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[26]))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[26]))))
	if G == H {
		l = l + F
		n = n + F
		o = o + -1
		goto q
	}
	p = G - H
	goto b
o:
	E = j
	goto p
r:
	p = j - k
	goto b
g:
	if uint32(r) < uint32(s) {
		goto s
	}
	I = s
t:
	t = q
	u = l0
	v = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 0 {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	J = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[26]))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[26]))))
	if K == L {
		t = t + J
		u = u + J
		v = v + -1
		goto u
	}
	w = K - L
	goto c
s:
	I = r
	goto t
v:
	w = r - s
	goto c
i:
	if e != 0 {
		f = g
		goto a
	}
	d = 9184320
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if ac != 0 {
		goto x
	}
	f = 0
	goto a
j:
	if uint32(x) < uint32(y) {
		goto y
	}
	O = y
z:
	z = l0
	A = h
	B = O
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto B
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	P = 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[26]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[26]))))
	if Q == R {
		z = z + P
		A = A + P
		B = B + -1
		goto A
	}
	C = Q - R
	goto d
y:
	O = x
	goto z
B:
	C = x - y
	goto d
m:
	S = g
	goto n
x:
	af = *(*float32)(unsafe.Add(b, uint32(d+8)))
	if base.F32_ne(af, V) != 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if ad == l2 {
		f = d
		goto a
	}
C:
	d = d + 16
	goto w
}
func Fn799(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, e, f, d, h, i, l, g, n, j, o, p int32
	var q, r float64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = k + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c+-1))))
	if e == 58 {
		goto a
	}
	if e == 46 {
		goto a
	}
	if 245 < uint32((e+-58)&255) {
		goto a
	}
	if e != 0 {
		goto e
	}
	m.StepsLeft = a
	return -9999999
a:
	f = e
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = f & 255
	if h == 46 {
		goto b
	}
	if h == 58 {
		goto b
	}
	if 9 < uint32((f+-48)&255) {
		goto g
	}
b:
	i = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	f = l
	d = d + 1
	goto f
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto d
g:
	m.StepsLeft = a - 1
	g = Fn5424(m, 1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = d + -1
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, g, c, j)
h:
	m.StepsLeft = a - 1
	q = Fn782(m, g, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a - 1
		r = Fn7129(m, float64(10), base.F64_convert_i32_s(7-d))
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return base.I64_trunc_sat_f64_s(base.F64_mul(q, r))
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn800(m *base.Module, l0 int32, l1 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, e, f, g, k, F int32
	var l, n, o, i, G, h, j, p, H, q, r int32
	var s, t, u, v int64
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = w + 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 8447973
	d = int32(*(*int8)(unsafe.Add(a, uint32(c+-1))))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if y != d&255 {
		goto c
	}
	e = x
	f = 5
a:
	g = e
	k = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F != d&255 {
		goto e
	}
	n = g
f:
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		c = c + 1
		goto b
	}
	if d&255|32 != 97 {
		goto g
	}
	if l1 == 12 {
		goto h
	}
	s = 0
i:
	v = s
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o != 46 {
		h = c
		j = o
		goto k
	}
	i = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	h = i
	j = G
k:
	if (j|32)&255 == 109 {
		goto l
	}
	q = j
	r = h
m:
	if q&255 != 46 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
n:
	m.StepsLeft = b
	return v
o:
	n = 0
	goto f
p:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if E != d&255 {
	}
	e = D
	f = 2
	goto a
c:
	z = 8447974
	A = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if A == d&255 {
		e = z
		f = 4
		goto a
	}
	B = 8447975
	C = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if C == d&255 {
		e = B
		f = 3
		goto a
	}
	D = 8447976
	goto p
e:
	l = k + -1
	if l != 0 {
		g = g + 1
		k = l
		goto d
	}
	goto o
g:
	t = 12
	if l1 == t {
		goto q
	}
	u = t
r:
	v = u
	goto j
h:
	s = -12
	goto i
q:
	u = 0
	goto r
l:
	p = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	q = H
	r = p
	goto m
}
func Fn816(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, b, r, V, W, s, X, Y, Z, aa, ab, ac, ad, ae, f int32
	var t, u, v, w, g, af, d, k, ag, ah, ai, e, l, aj, ak, al int32
	var x, y int32
	var z, A, B, C, am, n, D, an, ao, h, E, F, o, ap, aq, ar int64
	var p, G, as, at, i, H, I, q, au, av, J, K, aw, ax int64
	var L, N, O, P, Q, R, S, T, ay, az float64
	_ = af
	j = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if r != V {
		f = j
		goto a
	}
	switch r + -1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		f = j
	}
a:
	t = f
e:
	if t == 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if z != A {
		goto g
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if B == C {
		w = 0
		goto b
	}
	if B < C {
		goto h
	}
	u = 1
i:
	g = u
j:
	af = base.B2i32(g < 0)
	if g < 0 {
		goto k
	}
	d = l1
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+48))
	L = base.F64_div(base.F64_convert_i32_s(ai), float64(3.6e+09))
	N = base.F64_div(base.F64_convert_i32_s(ah), float64(3600))
	O = base.F64_div(base.F64_convert_i32_s(ag), float64(60))
	if k < 0 {
		goto m
	}
	P = base.F64_add(base.F64_add(base.F64_add(O, base.F64_convert_i32_u(k)), N), L)
n:
	*(*float64)(unsafe.Add(a, uint32(b+8))) = P
	if g < 0 {
		goto o
	}
	e = l0
p:
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+40))
	al = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Q = base.F64_div(base.F64_convert_i32_s(al), float64(3.6e+09))
	R = base.F64_div(base.F64_convert_i32_s(ak), float64(3600))
	S = base.F64_div(base.F64_convert_i32_s(aj), float64(60))
	if l < 0 {
		goto q
	}
	T = base.F64_add(base.F64_add(base.F64_add(S, base.F64_convert_i32_u(l)), R), Q)
r:
	*(*float64)(unsafe.Add(a, uint32(b))) = T
	am = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < n {
		goto s
	}
	D = 9
t:
	an = base.I64_div_s((D+n)*153+2, int64(5))
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = ao - base.I64_extend_i32_u(base.B2i32(n < 3))
	if h < 0 {
		goto u
	}
	E = h
v:
	F = base.I64_div_s(E, int64(400))
	o = F*-400 + h
	ap = base.I64_div_s(o, int64(4))
	aq = base.I64_div_s(o, int64(-100))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 2 < p {
		goto w
	}
	G = 9
x:
	as = base.I64_div_s((G+p)*153+2, int64(5))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = at - base.I64_extend_i32_u(base.B2i32(p < 3))
	if i < 0 {
		goto y
	}
	H = i
z:
	I = base.I64_div_s(H, int64(400))
	q = I*-400 + i
	au = base.I64_div_s(q, int64(4))
	av = base.I64_div_s(q, int64(-100))
	J = am + an + F*146097 + ap + o*365 + aq + -719469 - (ar + as + I*146097 + au + q*365 + av + -719469)
	K = J >> 63
	x = base.I32_wrap_i64(J ^ K - K)
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	az = *(*float64)(unsafe.Add(a, uint32(b)+8))
	y = x - base.F64_lt(ay, az)&base.B2i32(0 < x)
A:
	m.G0 = b + 16
	m.StepsLeft = c
	return y
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	y = base.I32_trunc_sat_f64_s(base.F64_abs(base.F64_div(base.F64_convert_i64_s(aw-ax), float64(86400))))
	goto A
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = c - 1
	ae = Fn7213(m, ab, ad)
	a = m.M
	c = m.StepsLeft
	if ae != 0 {
		f = j
		goto a
	}
	f = 1
	goto a
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = 3600
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	t = base.B2i32(W*s+X == Y*s+Z)
	goto e
b:
	g = w
	goto j
g:
	if z < A {
		goto B
	}
	v = 1
C:
	w = v
	goto b
h:
	u = -1
	goto i
B:
	v = -1
	goto C
k:
	d = l0
	goto l
m:
	P = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(k), O), N), L)
	goto n
o:
	e = l1
	goto p
q:
	T = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(l), S), R), Q)
	goto r
s:
	D = -3
	goto t
u:
	E = h + -399
	goto v
w:
	G = -3
	goto x
y:
	H = i + -399
	goto z
}
func Fn817(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, l, n, o, p, h, q, r, e, i, j, s, g, t, u, k int32
	var v, d, w, x, y, z, A, B, f, C, D int64
	_ = u
	m.StepsLeft = c - 1
	b = Fn646(m, l0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if o == 0 {
		goto d
	}
c:
	base.MemoryCopy(m, b+72, l1, int32(104))
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	m.StepsLeft = c - 1
	Fn642(m, b, h)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G0
	e = r - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+176))
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch s + -1 {
	case 0, 1:
		goto f
	case 2:
		goto g
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, f)
	a = m.M
	c = m.StepsLeft
b:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	base.MemoryFill(m, b+72, int32(0), int32(104))
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		goto h
	}
	d = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v * d
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w * d
	x = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x * d
	y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y * d
	z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z * d
	A = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A * d
	B = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B * d
	goto e
h:
	d = -1
	goto i
g:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	u = Fn635(m, f, t, e+12, g, g)
	a = m.M
	c = m.StepsLeft
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	D = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, C+D)
	a = m.M
	c = m.StepsLeft
	goto b
f:
	m.StepsLeft = c - 1
	Fn606(m, b, f+base.I64_extend_i32_s(j)+base.I64_extend_i32_s(i*3600))
	a = m.M
	c = m.StepsLeft
	goto b
}
func Fn818(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, z, d, A, B, e, h, i, C, g, D, E, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, f, F int64
	var G int64
	_ = E
	m.StepsLeft = c - 1
	b = Fn646(m, l0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	base.MemoryFill(m, b+72, int32(0), int32(104))
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto c
	}
	l = 0 - k
d:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	o = 0 - n
f:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if d != 0 {
		goto g
	}
	q = 0 - p
h:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if d != 0 {
		goto i
	}
	s = 0 - r
j:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if d != 0 {
		goto k
	}
	u = 0 - t
l:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if d != 0 {
		goto m
	}
	w = 0 - v
n:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	if d != 0 {
		goto o
	}
	y = 0 - x
p:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	m.StepsLeft = c - 1
	Fn642(m, b, 0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = m.G0
	e = B - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+176))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch C + -1 {
	case 0, 1:
		goto q
	case 2:
		goto r
	default:
	}
	m.StepsLeft = c - 1
	Fn606(m, b, f)
	a = m.M
	c = m.StepsLeft
b:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
c:
	l = k
	goto d
e:
	o = n
	goto f
g:
	q = p
	goto h
i:
	s = r
	goto j
k:
	u = t
	goto l
m:
	w = v
	goto n
o:
	y = x
	goto p
r:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	E = Fn635(m, f, D, e+12, g, g)
	a = m.M
	c = m.StepsLeft
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	G = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = c - 1
	Fn606(m, b, F+G)
	a = m.M
	c = m.StepsLeft
	goto b
q:
	m.StepsLeft = c - 1
	Fn606(m, b, f+base.I64_extend_i32_s(i)+base.I64_extend_i32_s(h*3600))
	a = m.M
	c = m.StepsLeft
	goto b
}
func Fn865(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, f, s, g, t, h, u, i, v int32
	var w, j, x, y, k, z, A, l, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn862(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3222(m, c, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = -8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(q)
	e = -12
	r = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	*(*int32)(unsafe.Add(a, uint32(c+e))) = r
	f = -7
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(s)
	g = -6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(t)
	h = -28
	u = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0+-32)))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn646(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = v
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+-24)))
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn646(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+-24))) = x
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+-20)))
	if k == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn646(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+-20))) = z
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+-16)))
	if l == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn649(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = B
e:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, O, P, ay, az, aA, v, aB, n, aC, o, aD, Q, p, aE int32
	var w, g, R, S, T, U, x, V, W, X, y, Y, Z, aF, j, q int32
	var aa, c, z, k, d, ab, e, aG, aH, aI, aJ, aK, aL, aM, aN, h int32
	var aO, ac, A, aP, ad, B, aQ, ae, C, aR, af, D, aS, ag, E, aT int32
	var ah, ai, aU, F, aj, aV, ak, al, r, aW, G, aX, aY, H, aZ, I int32
	var a0, a1, a2, a3, s, a4, t, a5, am, u, a6, J, i, an, ao, ap int32
	var aq, K, ar, as, at, L, au, av, a7, l, aw, a8, a9, N int32
	_ = a8
	ax = m.G0
	f = ax - 32
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	if O != 0 {
		v = O
		goto n
	}
	m.StepsLeft = b - 1
	P = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = P
	m.StepsLeft = b - 1
	Fn5199(m, P, 4, 177, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[31]))
	v = aA
n:
	if l0&3 == 0 {
		g = l0
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aB != 0 {
		goto o
	}
	q = l0 - l0
p:
	aa = 0
	c = 5381
	z = aa
	k = aa
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + z
	ab = q + k
	if uint32(ab) < 8 {
		goto r
	}
	e = 33
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+aG)*e+aH)*e+aI)*e+aJ)*e+aK)*e+aL)*e+aM)*e + aN
	z = z + 8
	k = k + -8
	goto q
e:
	m.StepsLeft = b
	return 0
f:
	m.G0 = f + 32
	m.StepsLeft = b
	return N
s:
	m.StepsLeft = b - 1
	I = Fn627(m, l0, l1, f+12)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	if I != 0 {
		goto t
	}
	N = 0
	goto f
b:
	q = j - l0
	goto p
a:
	R = g + -5
	S = g + -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	x = S + T
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = x
		goto u
	}
	X = U
	y = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aF != 0 {
		X = Z
		y = y + Y
		goto v
	}
	j = Z
	goto b
o:
	n = l0 + 1
	if n&3 == 0 {
		g = n
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC == 0 {
		j = n
		goto b
	}
	o = l0 + 2
	if o&3 == 0 {
		g = o
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD == 0 {
		j = o
		goto b
	}
	Q = 3
	p = l0 + Q
	if p&Q == 0 {
		g = p
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aE == 0 {
		j = p
		goto b
	}
	w = l0 + 4
	if w&3 != 0 {
		j = w
		goto b
	}
	g = w
	goto a
w:
	if H == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	N = aZ
	goto f
r:
	h = l0 - k
	switch ab {
	default:
		F = c
	case 1:
		goto x
	case 2:
		ag = c
		E = h
		goto h
	case 3:
		goto y
	case 4:
		ae = c
		C = h
		goto i
	case 5:
		goto z
	case 6:
		ac = c
		A = h
		goto j
	case 7:
		goto A
	}
B:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ak = aj + (aV|F)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != -1 {
		goto D
	}
	H = 0
E:
	goto w
k:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	F = ah*33 + aU
	goto B
h:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ah = ag*33 + aT
	ai = E + 1
	goto k
l:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ag = af*33 + aS
	E = D + 1
	goto h
i:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	af = ae*33 + aR
	D = C + 1
	goto l
m:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	ae = ad*33 + aQ
	C = B + 1
	goto i
j:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ad = ac*33 + aP
	B = A + 1
	goto m
A:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ac = c*33 + aO
	A = l0 - k + 1
	goto j
x:
	ah = c
	ai = h
	goto k
y:
	af = c
	D = h
	goto l
z:
	ad = c
	B = h
	goto m
D:
	r = aj + al
	aW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aW != F|-2147483648 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aX != q {
		goto g
	}
	m.StepsLeft = b - 1
	aY = Fn7207(m, G+16, l0, q)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		H = r
		goto E
	}
g:
	ak = r + 12
	goto C
t:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if l0&3 == a1 {
		i = l0
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a3 != 0 {
		goto F
	}
	aw = l0 - l0
G:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	m.StepsLeft = b - 1
	a8 = Fn5231(m, a2, l0, aw, f+16)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto e
	}
	N = I
	goto f
d:
	aw = l - l0
	goto G
c:
	an = i + -5
	ao = i + -4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 4
	aq = an + ap
	K = ao + ap
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	as = -2139062144
	if (16843008-ar|ar)&as == as {
		an = aq
		ao = K
		goto H
	}
	at = aq
	L = K
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	av = at + au
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a7 != 0 {
		at = av
		L = L + au
		goto I
	}
	l = av
	goto d
F:
	s = l0 + 1
	if s&3 == 0 {
		i = s
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a4 == 0 {
		l = s
		goto d
	}
	t = l0 + 2
	if t&3 == 0 {
		i = t
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a5 == 0 {
		l = t
		goto d
	}
	am = 3
	u = l0 + am
	if u&am == 0 {
		i = u
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a6 == 0 {
		l = u
		goto d
	}
	J = l0 + 4
	if J&3 != 0 {
		l = J
		goto d
	}
	i = J
	goto c
}
func Fn908(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, d, e, f, l, g, h, n, o, i, p, q, r, s int32
	j = m.G0
	c = j - 48
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if k == 1 {
		goto c
	}
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	f = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if f == 0 {
		goto e
	}
	if e&255 == 2 {
		d = f
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = l + 16
	h = *(*int32)(unsafe.Add(b, _consts[32]))
	if e&255 == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn5351(m, h, 8436707, c+32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 16
	r = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	Fn5351(m, r, 8436481, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	i = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = o + i
	m.StepsLeft = a - 1
	Fn5351(m, h, 8436586, c+i)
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
func Fn922(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, e, d, h, u, v, i, c, j, k, w, f, g, l, n int32
	var o, p, q, r, x, y int32
	var z int64
	s = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	e = s
	d = t
	h = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if u&4 == 0 {
		goto e
	}
	i = d + 16
	c = h
f:
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if j == 0 {
		goto a
	}
	if j == 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch k + -4 {
	case 0:
		goto g
	case 1, 2, 3:
		goto b
	case 4:
		goto h
	default:
	}
	if k != 13 {
		goto b
	}
	f = c + 16
	g = 8483235
	l = 13
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if n != o {
		goto j
	}
	p = 1
	q = l + -1
	if q != 0 {
		f = f + p
		g = g + p
		l = q
		goto i
	}
	r = 0
k:
	if r == 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn923(m, x, c, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto l
	}
a:
	e = e + -1
	d = i
	h = c
	goto c
d:
	m.StepsLeft = a
	return
e:
	v = *(*int32)(unsafe.Add(b, uint32(d)+20))
	i = d + 24
	c = v
	goto f
h:
	z = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if z != 7308901816747256180 {
		goto b
	}
	goto a
g:
	w = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if w != 1702125924 {
		goto b
	}
	goto a
j:
	r = n - o
	goto k
l:
	m.StepsLeft = a
	return
}
func Fn933(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, b, k, l, n, e, o, p, q, f, d, r, s, t, u int32
	var v, g, w, x, h int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if l == 8 {
		goto c
	}
	e = i
d:
	m.StepsLeft = c - 1
	o = Fn3463(m, k, e, 8426456, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	d = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	if d != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = c - 1
	Fn908(m, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = c - 1
	g = Fn876(m, t, u, d, base.B2i32(v != 0))
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto b
f:
	h = 6
	goto g
}
func Fn943(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, b, j, k, l, n, f, o, p, q, r, d, s, t, u int32
	var v, w, g, x, y, z, e, A int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if k == 8 {
		goto b
	}
	f = h
c:
	m.StepsLeft = c - 1
	o = Fn3463(m, j, f, 8526423, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto d
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	d = b + 16
	if d == q {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
e:
	*(*int32)(unsafe.Add(a, _consts[38])) = r
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn942(m, u, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[37])) = x
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, _consts[38])) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	f = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn951(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, k, f, g, l, n, o, p, q, r, s, t int32
	var u, e, v int32
	d = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if j == 8 {
		goto b
	}
	g = d
c:
	m.StepsLeft = c - 1
	l = Fn3463(m, i, g, 8463605, b)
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn952(m, o, p, q, r, s)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	g = l0 + f
	goto c
a:
	m.StepsLeft = c
	return
}
func Fn965(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, g, c, s, t, u, h, v, w, x, i, j, d, y, z int32
	var A, B, C, f, e, k, l, n, D, E, F, G int32
	var o, H, p int64
	q = 0
	r = m.G0
	g = 16
	c = r - g
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if t == 8 {
		goto d
	}
	h = q
e:
	m.StepsLeft = b - 1
	v = Fn3463(m, s, h, 8526769, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	j = i + -8
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn908(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	h = l0 + g
	goto e
a:
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if A != 0 {
		f = d
		goto g
	}
	m.StepsLeft = b - 1
	Fn642(m, d, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	f = C
g:
	e = c + 8
	o = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if 18446744069414584319 < uint64(o+-2147483648) {
		goto h
	}
	k = 0
	if e == k {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	n = 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto j
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn5351(m, F, 8443261, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	n = l
	goto i
h:
	if e == 0 {
		p = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	H = *(*int64)(unsafe.Add(a, uint32(f)+176))
	p = H
k:
	l = base.I32_wrap_i64(p)
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
}
func Fn1020(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, ad, e, f, r, s, t, u, v, w, g, h, x, y, z, A int32
	var B, C, i, j, D, E, F, G, H, I, k, l, J, K, L, N int32
	var O, P, Q, n, o, R, S, T, U, V, W, c, p, q, X, Y int32
	var Z, aa, ab, ac int32
	var ae int64
	d = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch ad + -3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 8:
		goto g
	case 13:
		goto h
	case 15:
		goto i
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 1
i:
	p = l0 + 16
	q = 8481320
	X = 18
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Y != Z {
		goto k
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		p = p + aa
		q = q + aa
		X = ab
		goto j
	}
	ac = 0
l:
	m.StepsLeft = a
	return base.B2i32(ac == 0)
h:
	Q = 16
	n = l0 + Q
	o = 8481339
	R = Q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if S != T {
		goto n
	}
	U = 1
	V = R + -1
	if V != 0 {
		n = n + U
		o = o + U
		R = V
		goto m
	}
	W = 0
o:
	c = base.B2i32(W == 0)
	goto a
g:
	k = l0 + 16
	l = 8424945
	J = 11
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if K != L {
		goto q
	}
	N = 1
	O = J + -1
	if O != 0 {
		k = k + N
		l = l + N
		J = O
		goto p
	}
	P = 0
r:
	if P == 0 {
		goto b
	}
	c = d
	goto a
f:
	ae = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	if ae == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
c:
	i = l0 + 16
	j = 8498334
	D = 3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E != F {
		goto t
	}
	G = 1
	H = D + -1
	if H != 0 {
		i = i + G
		j = j + G
		D = H
		goto s
	}
	I = 0
u:
	if I == 0 {
		goto b
	}
	c = d
	goto a
e:
	g = l0 + 16
	h = 8403488
	x = 7
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if y != z {
		goto w
	}
	A = 1
	B = x + -1
	if B != 0 {
		g = g + A
		h = h + A
		x = B
		goto v
	}
	C = 0
x:
	if C == 0 {
		goto b
	}
	c = d
	goto a
d:
	e = l0 + 16
	f = 8401593
	r = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s != t {
		goto z
	}
	u = 1
	v = r + -1
	if v != 0 {
		e = e + u
		f = f + u
		r = v
		goto y
	}
	w = 0
A:
	if w != 0 {
		c = d
		goto a
	}
	goto b
z:
	w = s - t
	goto A
w:
	C = y - z
	goto x
t:
	I = E - F
	goto u
q:
	P = K - L
	goto r
n:
	W = S - T
	goto o
k:
	ac = Y - Z
	goto l
}
func Fn1067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, h, q, f, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	j = f
	k = f
	l = g
	n = f
e:
	m.StepsLeft = b - 1
	Fn3421(m, l, j, 0, k, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 4 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn5122(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 != 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
a:
	m.StepsLeft = b
	return
h:
	i = 1
	m.StepsLeft = b - 1
	s = Fn3450(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	j = i
	k = 22
	l = 9
	n = d
	goto e
f:
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_ceil(z)
	goto b
}
func Fn1068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, h, q, f, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	j = f
	k = f
	l = g
	n = f
e:
	m.StepsLeft = b - 1
	Fn3421(m, l, j, 0, k, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 4 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn5122(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 != 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
a:
	m.StepsLeft = b
	return
h:
	i = 1
	m.StepsLeft = b - 1
	s = Fn3450(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	j = i
	k = 22
	l = 9
	n = d
	goto e
f:
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_floor(z)
	goto b
}
func Fn1077(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, e, F, r, G, k, l, H, s, I, J, n, K, t, L, N int32
	var u, o, v, w, i, f, j, x, y, z, A, B, C, O int32
	var P, g, d, Q, R, S, h, T, p, c float64
	var D, q int64
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F == 2 {
		goto e
	}
	r = 2
	m.StepsLeft = a - 1
	Fn3420(m, r, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = 0
	z = 1
	A = k
	B = k
	C = k
f:
	m.StepsLeft = a - 1
	Fn3421(m, z, B, 0, A, C)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
g:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	l = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H != 5 {
		goto h
	}
	P = *(*float64)(unsafe.Add(b, uint32(l)))
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = P
i:
	n = l0 + 64
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if K == 5 {
		u = n
		goto j
	}
	t = 2
	m.StepsLeft = a - 1
	L = Fn3449(m, n, e, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		x = t
		y = n
		goto c
	}
	u = e
j:
	g = *(*float64)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	d = *(*float64)(unsafe.Add(b, uint32(e)+8))
	if base.F64_eq(g, g)&base.F64_eq(d, d) != 0 {
		goto k
	}
	c = base.F64_add(d, g)
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	goto g
b:
	m.StepsLeft = a
	return
c:
	z = 9
	A = 20
	B = x
	C = y
	goto f
h:
	s = 1
	m.StepsLeft = a - 1
	I = Fn3449(m, l, e+8, s)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		x = s
		y = l
		goto c
	}
	goto i
k:
	D = base.I64_reinterpret_f64(g)
	o = base.I32_wrap_i64(int64(uint64(D) >> 32))
	v = base.I32_wrap_i64(D)
	if o+-1072693248|v == 0 {
		m.StepsLeft = a - 1
		Q = Fn7102(m, d)
		b = m.M
		a = m.StepsLeft
		c = Q
		goto a
	}
	w = int32(uint32(o)>>30) & 2
	q = base.I64_reinterpret_f64(d)
	i = w | base.I32_wrap_i64(int64(uint64(q)>>63))
	f = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if f|base.I32_wrap_i64(q) != 0 {
		goto l
	}
	switch i {
	default:
		p = d
	case 2:
		goto m
	case 3:
		goto n
	}
d:
	c = p
	goto a
l:
	j = o & 2147483647
	if j|v != 0 {
		goto o
	}
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
n:
	c = float64(-3.141592653589793)
	goto a
m:
	c = float64(3.141592653589793)
	goto a
o:
	if j != 2146435072 {
		goto p
	}
	if f == 2146435072 {
		R = *(*float64)(unsafe.Add(b, uint32(i<<3)+uint32(_consts[40])))
		c = R
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(i<<3)+uint32(_consts[41])))
	p = T
	goto d
p:
	if f == 2146435072 {
		goto q
	}
	if uint32(f) <= uint32(j+67108864) {
		goto r
	}
q:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
r:
	if w == 0 {
		goto s
	}
	if uint32(f+67108864) < uint32(j) {
		h = float64(0)
		goto t
	}
s:
	m.StepsLeft = a - 1
	S = Fn7102(m, base.F64_abs(base.F64_div(d, g)))
	b = m.M
	a = m.StepsLeft
	h = S
t:
	switch i {
	default:
		p = h
		goto d
	case 1:
		goto u
	case 2:
		goto v
	case 3:
	}
	c = base.F64_add(base.F64_add(h, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
v:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(h, float64(-1.2246467991473532e-16)))
	goto a
u:
	c = base.F64_neg(h)
	goto a
}
func Fn1107(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, i, o, p, q, r, f, e, c, s, j, g, h, t int32
	var k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n != 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	f = i
c:
	if f != 0 {
		goto d
	}
	e = 1
e:
	m.StepsLeft = a - 1
	c = Fn5415(m, e&8+24)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(c+e+16))) = uint8(j)
	g = f
	h = e + 15
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g&15)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(t)
	k = int32(uint32(g) >> 4)
	if k != 0 {
		g = k
		h = h + -1
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	o = Fn3447(m, l1, d+12, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn3429(m, 1, 0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = r
	goto c
a:
	m.StepsLeft = a
	return
d:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto e
}
func Fn1112(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var an, c, ao, D, ap, n, o, aq, E, ar, as, p, at, F, au, av int32
	var G, H, q, I, J, K, L, r, h, N, O, P, s, i, Q, R int32
	var t, S, T, j, U, V, W, X, Y, Z, aw int32
	var ax, k, d, aa, ab, f float64
	var g, u, e, ac, ad, ae, af, v, ag, ah, ai, w, x, y, aj, ak int64
	var z, A, l, B, al, C, am int64
	an = m.G0
	c = an - 16
	m.G0 = c
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ao == 2 {
		goto h
	}
	D = 2
	m.StepsLeft = a - 1
	Fn3420(m, D, D)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = 0
	W = 1
	X = n
	Y = n
	Z = n
i:
	m.StepsLeft = a - 1
	Fn3421(m, W, Y, 0, X, Z)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	o = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aq != 5 {
		goto k
	}
	ax = *(*float64)(unsafe.Add(b, uint32(o)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = ax
l:
	p = l0 + 64
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if at == 5 {
		G = p
		goto m
	}
	F = 2
	m.StepsLeft = a - 1
	au = Fn3449(m, p, c, F)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		U = F
		V = p
		goto c
	}
	G = c
m:
	k = *(*float64)(unsafe.Add(b, uint32(G)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	d = *(*float64)(unsafe.Add(b, uint32(c)+8))
	g = base.I64_reinterpret_f64(k)
	u = g << 1
	if u == 0 {
		goto d
	}
	if base.F64_ne(k, k) != 0 {
		goto d
	}
	e = base.I64_reinterpret_f64(d)
	H = 2047
	q = base.I32_wrap_i64(int64(uint64(e)>>52)) & H
	if q != H {
		goto n
	}
d:
	aa = base.F64_mul(d, k)
	f = base.F64_div(aa, aa)
b:
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	goto j
a:
	m.StepsLeft = a
	return
c:
	W = 9
	X = 20
	Y = U
	Z = V
	goto i
k:
	E = 1
	m.StepsLeft = a - 1
	ar = Fn3449(m, o, c+8, E)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		U = E
		V = o
		goto c
	}
	goto l
n:
	ac = e << 1
	if uint64(u) < uint64(ac) {
		goto o
	}
	if ac == u {
		goto p
	}
	ab = d
q:
	f = ab
	goto b
o:
	I = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if q != 0 {
		goto r
	}
	J = 0
	ad = e << 12
	if ad < 0 {
		r = J
		goto s
	}
	ae = ad
	K = J
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K + -1
	af = ae << 1
	if -1 < af {
		ae = af
		K = L
		goto t
	}
	r = L
s:
	v = e << (uint(base.I64_extend_i32_u(1-r)) % 64)
	h = r
u:
	if I != 0 {
		goto v
	}
	N = 0
	ag = g << 12
	if ag < 0 {
		s = N
		goto w
	}
	ah = ag
	O = N
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = O + -1
	ai = ah << 1
	if -1 < ai {
		ah = ai
		O = P
		goto x
	}
	s = P
w:
	w = g << (uint(base.I64_extend_i32_u(1-s)) % 64)
	i = s
y:
	if h <= i {
		z = v
		t = h
		goto e
	}
	x = v
	Q = h
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = x - w
	if y < 0 {
		aj = x
		goto f
	}
	if y != 0 {
		aj = y
		goto f
	}
	f = base.F64_mul(d, float64(0))
	goto b
p:
	ab = base.F64_mul(d, float64(0))
	goto q
r:
	v = e&4503599627370495 | 4503599627370496
	h = q
	goto u
v:
	w = g&4503599627370495 | 4503599627370496
	i = I
	goto y
e:
	A = z - w
	if A < 0 {
		l = z
		goto g
	}
	if A != 0 {
		l = A
		goto g
	}
	f = base.F64_mul(d, float64(0))
	goto b
A:
	z = ak
	t = i
	goto e
f:
	ak = aj << 1
	R = Q + -1
	if i < R {
		x = ak
		Q = R
		goto z
	}
	goto A
g:
	if 4503599627370495 < uint64(l) {
		C = l
		j = t
		goto B
	}
	B = l
	S = t
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = S + -1
	al = B << 1
	if uint64(B) < 2251799813685248 {
		B = al
		S = T
		goto C
	}
	C = al
	j = T
B:
	if j < 1 {
		goto D
	}
	am = C + -4503599627370496 | base.I64_extend_i32_u(j)<<52
E:
	f = base.F64_reinterpret_i64(am | e&int64(-9223372036854775807-1))
	goto b
D:
	am = int64(uint64(C) >> (uint(base.I64_extend_i32_u(1-j)) % 64))
	goto E
}
func Fn1113(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, g, t, d, e, u, h, v, w, f, x, i, y, z int32
	var j, k, l, n, o, p, q, A int32
	var B, C, D float64
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == 2 {
		goto d
	}
	g = 2
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	n = 1
	o = d
	p = d
	q = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, n, p, 0, o, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 5 {
		goto g
	}
	B = *(*float64)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = B
b:
	f = l0 + 64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 5 {
		j = f
		goto h
	}
	i = 2
	m.StepsLeft = a - 1
	y = Fn3449(m, f, c, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		k = i
		l = f
		goto c
	}
	j = c
h:
	C = *(*float64)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	D = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_div(D, C)
	goto f
a:
	m.StepsLeft = a
	return
c:
	n = 9
	o = 20
	p = k
	q = l
	goto e
g:
	h = 1
	m.StepsLeft = a - 1
	v = Fn3449(m, e, c+8, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		k = h
		l = e
		goto c
	}
	goto b
	goto b
}
func Fn1114(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, g, t, d, e, u, h, v, w, f, x, i, y, z int32
	var j, k, l, n, o, p, q, A int32
	var B, C, D, E float64
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == 2 {
		goto d
	}
	g = 2
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	n = 1
	o = d
	p = d
	q = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, n, p, 0, o, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 5 {
		goto g
	}
	B = *(*float64)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = B
b:
	f = l0 + 64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 5 {
		j = f
		goto h
	}
	i = 2
	m.StepsLeft = a - 1
	y = Fn3449(m, f, c, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		k = i
		l = f
		goto c
	}
	j = c
h:
	C = *(*float64)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	D = *(*float64)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	E = Fn7129(m, D, C)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l1))) = E
	goto f
a:
	m.StepsLeft = a
	return
c:
	n = 9
	o = 20
	p = k
	q = l
	goto e
g:
	h = 1
	m.StepsLeft = a - 1
	v = Fn3449(m, e, c+8, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		k = h
		l = e
		goto c
	}
	goto b
	goto b
}
func Fn1130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var U, u, d, f, V, W, X, v, Y, w, Z, x, y, k, aa, ab int32
	var g, ac, p, ad, z, A, ae, B, h, l, q, C, D, E, F, r int32
	var G, H, I, af, e, s, ag, ah, J, ai, K, aj, L, N, n, ak int32
	var al, i, am, O, t, an, ao, P, ap, Q, aq, R, S, o, ar, as int32
	var j, at, T, c int32
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if U != 626 {
		c = 0
		goto a
	}
	u = l0 + 4
	d = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 624 {
		goto j
	}
	f = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V&4 == f {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(W) <= uint32(d) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = X + d<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Y != 0 {
		g = v
		goto d
	}
c:
	g = 0
d:
	if g == 0 {
		c = f
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac != 6 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ad != 8 {
		c = f
		goto a
	}
	z = 1
	A = u + 4
	ae = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = int32(uint32(ae) >> (uint(z) % 32))
	h = 0
	l = p + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == h {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	C = q & 223
	D = C + -65 ^ (C + -71)
	E = 31
	if int32(uint32(D)>>(uint(E)%32))|(q^48+-10)>>(uint(E)%32) == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	r = F & 223
	G = r + -65 ^ (r + -71)
	H = 31
	if int32(uint32(G)>>(uint(H)%32))|(F^48+-10)>>(uint(H)%32) == 0 {
		goto b
	}
	I = 31
	af = r + G>>(uint(I)%32)&217 + -16 | (D>>(uint(I)%32)&9+q)<<4
	*(*uint8)(unsafe.Add(a, uint32(A+h))) = uint8(af)
	h = h + 1
	l = l + 2
	goto l
a:
	m.StepsLeft = b
	return c
j:
	e = 0
	s = 624
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ag&4 == e {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ah) <= uint32(s) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[43]))))
	if ai != 0 {
		i = J + 9984
		goto f
	}
e:
	i = 0
f:
	if i == 0 {
		c = e
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if am != 4 {
		c = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if 624 < uint32(O) {
		c = e
		goto a
	}
	t = 625
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an&4 == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ao) <= uint32(t) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[44]))))
	if ap != 0 {
		j = P + 10000
		goto h
	}
g:
	j = 0
h:
	if j == 0 {
		c = e
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if at != 4 {
		c = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	c = base.B2i32(uint32(T) < 2)
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = w + (Z|d)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto c
	}
	k = w + y
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aa != d {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ab == 0 {
		g = k
		goto d
	}
p:
	x = k + 12
	goto o
q:
	if uint32(B) <= uint32(h) {
		u = A
		d = d + z
		goto i
	}
	c = f
	goto a
b:
	goto q
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = K + (aj|s)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto e
	}
	n = K + N
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ak != s {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if al == 0 {
		i = n
		goto f
	}
s:
	L = n + 12
	goto r
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = Q + (aq|t)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto g
	}
	o = Q + S
	ar = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ar != t {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if as == 0 {
		j = o
		goto h
	}
u:
	R = o + 12
	goto t
}
func Fn1134(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, f, C, D int32
	_, _, _ = p, u, C
	g = m.G0
	c = g - 16
	m.G0 = c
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
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b - 1
	e = Fn3115(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	p = Fn5240(m, o, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	u = Fn5240(m, t, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, w, x)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	C = Fn3385(m, f, 8507217, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn1149(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, N, d, O, h, u, P, v, Q, l, R, w, x, S, T, y int32
	var z, A, B, U, V, n, W, X, c, Y int32
	var o, i, p, q, e, f, r, s, j, k, C, g, D, E, F, G int64
	var H, I, Z, J, aa, ab, ac, ad, ae, af, ag, ah, K, L, ai int64
	_ = Y
	t = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	u = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P == u {
		goto d
	}
	v = 1
	m.StepsLeft = b - 1
	Fn3420(m, v, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = t
	z = u
	A = 0
e:
	B = 0
	m.StepsLeft = b - 1
	Fn3421(m, z, y, B, B, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	if -1 < n {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = V
	goto c
d:
	l = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 4 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	n = w
	goto c
a:
	m.StepsLeft = b
	return
h:
	x = 1
	m.StepsLeft = b - 1
	S = Fn3446(m, l, d+12, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	y = x
	z = 9
	A = l
	goto e
f:
	o = 0
	X = m.G0
	c = X - 80
	m.G0 = c
	i = base.I64_extend_i32_u(n)
	p = 6364136223846793005
	q = 1442695040888963407
	e = 2549297995355413924
	f = 4865540595714422341
	r = 1
	s = o
	j = o
	k = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7264(m, c+64, j, k, f, e)
	a = m.M
	b = m.StepsLeft
	C = 1
	g = i & C
	Y = base.B2i32(g == 0)
	if g == 0 {
		goto k
	}
	D = f
l:
	E = 0
	m.StepsLeft = b - 1
	Fn7264(m, c+16, r, s, D, (E-g)&e)
	a = m.M
	b = m.StepsLeft
	F = f + 1
	m.StepsLeft = b - 1
	Fn7264(m, c+32, q, p, F, e+base.I64_extend_i32_u(base.B2i32(F == E)))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7264(m, c+48, f, e, f, e)
	a = m.M
	b = m.StepsLeft
	G = *(*int64)(unsafe.Add(a, uint32(c)+64))
	H = G + q
	if g == 0 {
		goto m
	}
	I = H
n:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if g == 0 {
		goto o
	}
	J = Z + p + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G)))
p:
	aa = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	af = *(*int64)(unsafe.Add(a, uint32(c)+32))
	i = int64(uint64(i) >> 1)
	p = ae
	q = af
	e = aa
	f = ab
	r = ad
	s = ac
	j = I
	k = J
	goto i
j:
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn7264(m, c, ag, ah, r, s)
	a = m.M
	b = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	L = K + j
	*(*int64)(unsafe.Add(a, uint32(h))) = L
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai + k + base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K)))
	m.G0 = c + 80
	goto b
k:
	D = C
	goto l
m:
	I = j
	goto n
o:
	J = k
	goto p
}
func Fn1168(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var p, e, q int32
	var k, r, s, b, g, l, f, n, o, c float64
	var h, t, i, j int64
	p = m.G0
	e = p - 16
	m.G0 = e
	k = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_gt(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn7128(m, l1, float64(1.7976931348623157e+308))
	d = m.M
	a = m.StepsLeft
	b = base.F64_sub(r, l1)
c:
	g = base.F64_div(l2, b)
	l = base.F64_div(l1, b)
	f = base.F64_sub(g, l)
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto d
	}
	n = base.F64_sub(base.F64_div(base.F64_neg(l1), b), base.F64_sub(f, g))
e:
	o = base.F64_ceil(f)
	h = base.I64_trunc_sat_f64_u(o) + base.I64_extend_i32_u(base.F64_eq(f, o)&base.F64_gt(n, float64(0)))
	if base.F64_le(l2, l1) != 0 {
		c = k
		goto a
	}
	if h == 0 {
		c = k
		goto a
	}
	t = *(*int64)(unsafe.Add(d, uint32(l0)))
	*(*int64)(unsafe.Add(d, uint32(e)+8)) = t
	m.StepsLeft = a - 1
	i = Fn1371(m, e+8, h+-1)
	d = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto g
	}
	j = i + 1
	if j == h {
		c = l1
		goto a
	}
	c = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(l2, float64(0.25)), base.F64_mul(b, base.F64_convert_i64_u(int64(uint64(j)>>2)))), float64(4)), base.F64_mul(b, base.F64_convert_i64_u(j&3)))
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	s = Fn7128(m, l2, float64(-1.7976931348623157e+308))
	d = m.M
	a = m.StepsLeft
	b = base.F64_sub(l2, s)
	goto c
d:
	n = base.F64_sub(g, base.F64_add(l, f))
	goto e
f:
	m.StepsLeft = a
	return float64(0)
g:
	c = base.F64_add(base.F64_mul(b, base.F64_convert_i64_u(i&3)), base.F64_mul(base.F64_add(base.F64_mul(l1, float64(0.25)), base.F64_mul(b, base.F64_convert_i64_u(int64(uint64(i)>>2)))), float64(4)))
	goto a
}
func Fn1171(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var n, f, o int32
	var p, q, b, h, j, g, k, l, d float64
	var r, i, c int64
	n = m.G0
	f = n - 16
	m.G0 = f
	if base.F64_gt(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn7128(m, l1, float64(1.7976931348623157e+308))
	e = m.M
	a = m.StepsLeft
	b = base.F64_sub(p, l1)
c:
	if base.F64_lt(l2, l1) == 0 {
		goto d
	}
	d = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	q = Fn7128(m, l2, float64(-1.7976931348623157e+308))
	e = m.M
	a = m.StepsLeft
	b = base.F64_sub(l2, q)
	goto c
d:
	r = *(*int64)(unsafe.Add(e, uint32(l0)))
	*(*int64)(unsafe.Add(e, uint32(f)+8)) = r
	h = base.F64_div(l2, b)
	j = base.F64_div(l1, b)
	g = base.F64_sub(h, j)
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto e
	}
	k = base.F64_sub(base.F64_div(base.F64_neg(l1), b), base.F64_sub(g, h))
f:
	l = base.F64_ceil(g)
	i = base.I64_trunc_sat_f64_u(l) + base.I64_extend_i32_u(base.F64_eq(g, l)&base.F64_gt(k, float64(0)))
	m.StepsLeft = a - 1
	c = Fn1371(m, f+8, i)
	e = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto h
	}
	if c == i {
		d = l1
		goto a
	}
	d = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(l2, float64(0.25)), base.F64_mul(b, base.F64_convert_i64_u(int64(uint64(c)>>2)))), float64(4)), base.F64_mul(b, base.F64_convert_i64_u(c&3)))
	goto a
e:
	k = base.F64_sub(h, base.F64_add(j, g))
	goto f
g:
	m.StepsLeft = a
	return float64(0)
h:
	if c == i {
		d = l2
		goto a
	}
	d = base.F64_add(base.F64_mul(b, base.F64_convert_i64_u(c&3)), base.F64_mul(base.F64_add(base.F64_mul(l1, float64(0.25)), base.F64_mul(b, base.F64_convert_i64_u(int64(uint64(c)>>2)))), float64(4)))
	goto a
}
func Fn1172(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var q, e, r int32
	var i, s, t, b, h, j, f, k, l, c float64
	var n, u, o, g, p int64
	q = m.G0
	e = q - 16
	m.G0 = e
	i = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_gt(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn7128(m, l1, float64(1.7976931348623157e+308))
	d = m.M
	a = m.StepsLeft
	b = base.F64_sub(s, l1)
c:
	h = base.F64_div(l2, b)
	j = base.F64_div(l1, b)
	f = base.F64_sub(h, j)
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto d
	}
	k = base.F64_sub(base.F64_div(base.F64_neg(l1), b), base.F64_sub(f, h))
e:
	l = base.F64_ceil(f)
	n = base.I64_trunc_sat_f64_u(l) + base.I64_extend_i32_u(base.F64_eq(f, l)&base.F64_gt(k, float64(0)))
	if base.F64_le(l2, l1) != 0 {
		c = i
		goto a
	}
	if n == 0 {
		c = i
		goto a
	}
	u = *(*int64)(unsafe.Add(d, uint32(l0)))
	*(*int64)(unsafe.Add(d, uint32(e)+8)) = u
	o = n + -1
	m.StepsLeft = a - 1
	g = Fn1371(m, e+8, o)
	d = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto g
	}
	c = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(l2, float64(0.25)), base.F64_mul(b, base.F64_convert_i64_u(int64(uint64(g)>>2)))), float64(4)), base.F64_mul(b, base.F64_convert_i64_u(g&3)))
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	t = Fn7128(m, l2, float64(-1.7976931348623157e+308))
	d = m.M
	a = m.StepsLeft
	b = base.F64_sub(l2, t)
	goto c
d:
	k = base.F64_sub(h, base.F64_add(j, f))
	goto e
f:
	m.StepsLeft = a
	return float64(0)
g:
	if g == o {
		c = l2
		goto a
	}
	p = g + 1
	c = base.F64_add(base.F64_mul(b, base.F64_convert_i64_u(p&3)), base.F64_mul(base.F64_add(base.F64_mul(l1, float64(0.25)), base.F64_mul(b, base.F64_convert_i64_u(int64(uint64(p)>>2)))), float64(4)))
	goto a
}
func Fn1173(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, d, r int32
	var h, s, t, b, g, i, e, j, k, l, n, f float64
	var o, u, v, p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_gt(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn7128(m, l1, float64(1.7976931348623157e+308))
	c = m.M
	a = m.StepsLeft
	b = base.F64_sub(s, l1)
c:
	g = base.F64_div(l2, b)
	i = base.F64_div(l1, b)
	e = base.F64_sub(g, i)
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto d
	}
	j = base.F64_sub(base.F64_div(base.F64_neg(l1), b), base.F64_sub(e, g))
e:
	k = base.F64_ceil(e)
	o = base.I64_trunc_sat_f64_u(k) + base.I64_extend_i32_u(base.F64_eq(e, k)&base.F64_gt(j, float64(0)))
	if base.F64_le(l2, l1) != 0 {
		f = h
		goto a
	}
	if uint64(o) < 2 {
		f = h
		goto a
	}
	u = *(*int64)(unsafe.Add(c, uint32(l0)))
	*(*int64)(unsafe.Add(c, uint32(d)+8)) = u
	m.StepsLeft = a - 1
	v = Fn1371(m, d+8, o+-2)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	p = v + 1
	l = base.F64_mul(b, base.F64_convert_i64_u(p&3))
	n = base.F64_mul(b, base.F64_convert_i64_u(int64(uint64(p)>>2)))
	if base.F64_le(base.F64_abs(l1), base.F64_abs(l2)) == 0 {
		goto g
	}
	f = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(l2, float64(0.25)), n), float64(4)), l)
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	t = Fn7128(m, l2, float64(-1.7976931348623157e+308))
	c = m.M
	a = m.StepsLeft
	b = base.F64_sub(l2, t)
	goto c
d:
	j = base.F64_sub(g, base.F64_add(i, e))
	goto e
f:
	m.StepsLeft = a
	return float64(0)
g:
	f = base.F64_add(l, base.F64_mul(base.F64_add(base.F64_mul(l1, float64(0.25)), n), float64(4)))
	goto a
}
func Fn1191(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, d, e, h, r, i, s, t, u, j, v, k, w, l, n int32
	var x, y, f, o, p, g int32
	q = m.G0
	b = q - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < h {
		goto g
	}
	i = -1
h:
	g = i
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return g
b:
	if f != 0 {
		g = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.B2i32(uint32(p) < uint32(o)) - base.B2i32(uint32(o) < uint32(p))
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	x = Fn5157(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	f = x
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto j
	}
	k = 262
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = w
	n = 4
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto l
	}
	j = 262
m:
	l = d
	n = j
	goto c
e:
	if d == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	s = Fn5159(m, e, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	f = s
	goto b
g:
	i = 1
	goto h
d:
	m.StepsLeft = c
	return 0
l:
	j = 6
	goto m
j:
	k = 6
	goto k
}
func Fn1193(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, o, p, q, r, s, c, f, d, g, j, t, k, l, u int32
	var v, w, h, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e&64 != 0 {
		goto a
	}
	if e&32 == 0 {
		goto d
	}
	i = 0
	m.StepsLeft = a - 1
	Fn6840(m, i, 2, 8502164, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = q
	f = r
	d = s
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if g == 0 {
		h = d
		goto c
	}
	if g != 10 {
		k = g
		l = c
		goto g
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	k = t
	l = j + 8
g:
	if k&255 != 7 {
		h = d
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	v = Fn1193(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = v + d
c:
	c = c + (p<<1&8 ^ 24)
	f = f + -1
	d = h
	goto e
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e | 32
	goto a
b:
	m.StepsLeft = a
	return 0
f:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = n & -97
h:
	m.StepsLeft = a
	return d
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, r, k, s, e, l, t, u, c, n, o, p, v, d, w, x int32
	var y, z, A, B, f, g, h, i, C, D, q, E int32
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == j {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	f = e
	g = j
	h = e
	i = e
c:
	m.StepsLeft = b - 1
	Fn3421(m, g, i, 0, f, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != 0 {
		goto e
	}
	q = 340
f:
	m.StepsLeft = b - 1
	Fn5279(m, D, 5, q, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
d:
	l = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 10 {
		c = l
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	c = u + 8
g:
	n = 1
	o = 6
	p = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 7 {
		f = o
		g = p
		h = c
		i = n
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn5221(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + -1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 7 {
		goto b
	}
	f = o
	g = p
	h = c
	i = n
	goto c
a:
	m.StepsLeft = b
	return
e:
	q = 339
	goto f
}
func Fn1213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, g, h, u, i, j, e, v, w, k, l, x, n, o, p int32
	var f, y, z, q, r, s, c int32
	m.StepsLeft = b - 1
	d = Fn5157(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 10 {
		i = l1
		j = g
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = u
d:
	if j&255 != 8 {
		goto e
	}
	switch d {
	case 0:
		goto b
	case 1:
		goto f
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = base.B2i32(uint32(s) < uint32(r)) - base.B2i32(uint32(r) < uint32(s))
	goto a
e:
	if d != 0 {
		c = d
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	if w&16 == 0 {
		c = 1
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 10 {
		n = k
		o = l0
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = x
	o = l + 8
g:
	p = -1
	if n&255 != 8 {
		c = p
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	if z&16 == 0 {
		c = p
		goto a
	}
	if f == e {
		goto b
	}
	if uint32(f) < uint32(e) {
		goto h
	}
	q = 1
i:
	m.StepsLeft = b
	return q
h:
	q = -1
	goto i
}
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, G, t, c, H, n, o, p, u, v, I, i, w, J, j int32
	var x, K, L, N, y, z, O, P, g, h, q, r, s, A, B, Q int32
	var k, C, R, l, D, S, T, U, E, F, V, W, e, X, Y int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	d = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	t = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	c = d + 16
	if f == t {
		goto e
	}
	base.MemoryCopy(m, c, l1+16, f)
e:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(H)
	if l2 != 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n != 0 {
		goto g
	}
	g = 0
a:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn3433(m, 2, 8554538, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.StepsLeft = a
	return
f:
	if l2 < 1 {
		goto h
	}
	h = f
	q = l2 + -1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto j
	}
	e = 0
b:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	if uint32(h) <= uint32(e) {
		goto d
	}
	if q != 0 {
		h = e
		q = q + -1
		goto i
	}
	goto d
g:
	o = c + n
	p = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = o + -1 + p
	if uint32(u) < uint32(c) {
		goto l
	}
	v = p + -1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if I == 47 {
		p = v
		goto k
	}
	i = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = o + i
	if uint32(w) < uint32(c) {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if J != 47 {
		goto o
	}
	j = i
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = o + j
	if uint32(x) < uint32(c) {
		goto q
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if K != 47 {
		goto r
	}
	j = j + -1
	goto p
l:
	P = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(P)
	g = 1
	goto a
r:
	y = n + j
	z = 1
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(y+c+z))) = uint8(O)
	g = y + z
	goto a
q:
	N = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(N)
	g = 1
	goto a
n:
	L = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(L)
	g = 1
	goto a
o:
	i = i + -1
	goto m
j:
	r = c + h
	s = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = r + -1 + s
	if uint32(A) < uint32(c) {
		goto t
	}
	B = s + -1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if Q == 47 {
		s = B
		goto s
	}
	k = B
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = r + k
	if uint32(C) < uint32(c) {
		goto v
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if R != 47 {
		goto w
	}
	l = k
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = r + l
	if uint32(D) < uint32(c) {
		goto y
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if S != 47 {
		goto z
	}
	l = l + -1
	goto x
t:
	W = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(W)
	e = 1
	goto b
z:
	E = h + l
	F = 1
	V = 0
	*(*uint8)(unsafe.Add(b, uint32(E+c+F))) = uint8(V)
	e = E + F
	goto b
y:
	U = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(U)
	e = 1
	goto b
v:
	T = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(T)
	e = 1
	goto b
w:
	k = k + -1
	goto u
}
func Fn1469(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, h, d, u, i, j, v, w, k, l, n int32
	var o, x, y, e, p, z, A, q, B int32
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
	h = 0
	k = h
	l = f
	n = h
d:
	o = 0
	m.StepsLeft = a - 1
	Fn3421(m, l, k, o, o, n)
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
	if uint32(e) < 256 {
		q = e
		goto f
	}
	p = 0
	m.StepsLeft = a - 1
	Fn6840(m, p, 8192, 8552024, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	q = A
f:
	B = *(*int32)(unsafe.Add(b, uint32(q&255<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	goto e
g:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = y
	goto b
c:
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 4 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	e = i
	goto b
a:
	m.StepsLeft = a
	return
h:
	j = 1
	m.StepsLeft = a - 1
	v = Fn3446(m, d, c+12, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	k = j
	l = 9
	n = d
	goto d
}
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var o, c, p, q, f, d, r, g, h, i, j, e, k, s, t, l int32
	var u, v, n int32
	o = m.G0
	c = o - 256
	m.G0 = c
	switch l4 {
	case 0:
	case 1:
		p = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
		q = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
		f = l1
		d = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if f == 0 {
				break
			}
			r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if r != q&255 {
			} else {
				*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(p)
			}
			f = f + -1
			d = d + 1
			continue
			break
		}
	default:
		base.MemoryFill(m, c, int32(0), int32(256))
		g = l2
		h = l3
		i = l4
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if i != 0 {
				l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
				u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
				v = u - l
				*(*uint8)(unsafe.Add(b, uint32(c+l))) = uint8(v)
				n = 1
				g = g + n
				h = h + n
				i = i + -1
				continue
			}
			break
			break
		}
		j = l1
		e = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if j == 0 {
				break
			}
			k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			s = int32(*(*uint8)(unsafe.Add(b, uint32(c+k))))
			t = s + k
			*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(t)
			j = j + -1
			e = e + 1
			continue
			break
		}
	}
	m.G0 = c + 256
	m.StepsLeft = a
	return l0
}
func Fn1487(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, g, s, h, t, d, e, u, i, j, v, w, k, l, n int32
	var o, x, y, f, z, A, p, B, C, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == g {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	k = d
	l = d
	n = g
	o = d
e:
	m.StepsLeft = b - 1
	Fn3421(m, n, k, 0, l, o)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = y
	goto c
d:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 6 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	f = i
	goto c
a:
	m.StepsLeft = b
	return
h:
	j = 1
	m.StepsLeft = b - 1
	v = Fn3453(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	k = j
	l = 4
	n = 9
	o = e
	goto e
f:
	m.StepsLeft = b - 1
	p = Fn1488(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if C&64 != 0 {
		goto i
	}
	q = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
i:
	q = 6
	goto j
}
func Fn1567(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, c, g, h, i, t, j, u, d, k, l, v, w, n, o int32
	var p, q, x, y, e, z, r, A int32
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) < 2 {
		goto d
	}
	h = 1
	i = 0
	m.StepsLeft = b - 1
	Fn3420(m, i, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	n = j
	o = h
	p = i
	q = j
e:
	m.StepsLeft = b - 1
	Fn3421(m, o, p, 0, n, q)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	if e&1 != 0 {
		goto g
	}
	r = 8
h:
	A = *(*int32)(unsafe.Add(a, uint32(z+r)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto f
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = y
	goto b
d:
	if g == 0 {
		e = f
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch u + -2 {
	case 0:
		goto j
	case 1:
		d = 1
		goto c
	default:
	}
	k = 1
	l = l0 + 48
	m.StepsLeft = b - 1
	v = Fn3443(m, l, c+15, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto i
	}
	n = 2
	o = 9
	p = k
	q = l
	goto e
a:
	m.StepsLeft = b
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	e = d
	goto b
j:
	d = 0
	goto c
g:
	r = 140
	goto h
}
func Fn1568(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, c, g, h, i, t, j, u, d, k, l, v, w, n, o int32
	var p, q, x, y, e, z, r, A int32
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) < 2 {
		goto d
	}
	h = 1
	i = 0
	m.StepsLeft = b - 1
	Fn3420(m, i, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	n = j
	o = h
	p = i
	q = j
e:
	m.StepsLeft = b - 1
	Fn3421(m, o, p, 0, n, q)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	if e&1 != 0 {
		goto g
	}
	r = 12
h:
	A = *(*int32)(unsafe.Add(a, uint32(z+r)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto f
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = y
	goto b
d:
	if g == 0 {
		e = f
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch u + -2 {
	case 0:
		goto j
	case 1:
		d = 1
		goto c
	default:
	}
	k = 1
	l = l0 + 48
	m.StepsLeft = b - 1
	v = Fn3443(m, l, c+15, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto i
	}
	n = 2
	o = 9
	p = k
	q = l
	goto e
a:
	m.StepsLeft = b
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	e = d
	goto b
j:
	d = 0
	goto c
g:
	r = 144
	goto h
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, d, k, g, c, l, n, h, o, e, p, q, u, v, w int32
	var x, y, z, A, i, B, C, D, r, E, s, F, f int32
	j = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	e = n
c:
	if e != 0 {
		q = e
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto h
	}
	q = p
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	m.StepsLeft = b - 1
	y = Fn1593(m, k, l0, l3, v, w, d+12, x&1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	s = c
j:
	m.StepsLeft = b - 1
	Fn717(m, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
e:
	if l5 == 0 {
		goto k
	}
	i = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	m.StepsLeft = b - 1
	C = Fn1593(m, k, l0, l3, i, i, d+12, B&1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto l
	}
k:
	r = 2
	if l4 == 0 {
		f = r
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
	f = r
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	e = h
	goto c
i:
	m.StepsLeft = b - 1
	Fn717(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		g = c
		goto d
	}
a:
	m.StepsLeft = b
	return 0
l:
	if g == 0 {
		f = i
		goto b
	}
	s = g
	goto j
}
func Fn1629(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, c, k, e, l, n, f, o, p, q, g, r, h, s int32
	var t, u int32
	_ = p
	i = m.G0
	d = i - 16
	m.G0 = d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(e)
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = n
	f = l0 + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	p = Fn4820(m, o, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1728(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, w, i, c, j, k, d, x, y, z, A, B, C, l int32
	var n, o, p, q, r, s, t, D, e, u, E, v, F, G int32
	_ = F
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f) < 2 {
		goto d
	}
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn3420(m, h, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	q = g
	r = i
	s = h
	t = i
e:
	m.StepsLeft = a - 1
	Fn3421(m, q, t, 0, s, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	u = Fn1725(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	v = 0
	m.StepsLeft = a - 1
	F = Fn2944(m, u, v, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	c = 0
	if f == c {
		e = c
		goto b
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k == 9 {
		goto g
	}
	if k != 1 {
		goto c
	}
	e = c
	goto b
a:
	m.StepsLeft = a
	return
c:
	l = 1
	n = *(*int32)(unsafe.Add(b, _consts[16]))
	if n != 0 {
		goto h
	}
	o = 9
i:
	if n != 0 {
		goto j
	}
	p = 15
k:
	q = o
	r = j
	s = p
	t = l
	goto e
g:
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	y = *(*int32)(unsafe.Add(b, _consts[50]))
	if x == y {
		goto l
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	A = *(*int32)(unsafe.Add(b, _consts[51]))
	if z != A {
		goto m
	}
l:
	B = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = B
	goto b
m:
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	o = l
	goto i
j:
	p = 0
	goto k
}
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, c, h, A, B, d, j, n, C, o, D, p, q, r, s int32
	var t, E, f, u, v, w, F, G, i, H, I, k, J, g, e, K int32
	var L int32
	var x, N, y, O int64
	l = 0
	z = m.G0
	c = z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l7
	h = -1
	A = 12289
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	if l4 == l {
		j = h
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	if 2147482 < uint64(x) {
		j = h
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	y = 1000
	O = base.I64_div_s(N, y)
	j = base.I32_wrap_i64(O + x*y)
b:
	m.StepsLeft = b - 1
	n = Fn6925(m, d+8, 1, j)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*int16)(unsafe.Add(a, uint32(d)+14)))
	m.G0 = d + 16
	if 0 < n {
		goto d
	}
	o = n
e:
	switch o + 1 {
	case 0:
		goto f
	case 1:
		g = h
		e = 73
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 48
	p = 16
	q = c + p
	r = 12
	s = c + r
	t = 0
	E = m.G0
	f = E - p
	m.G0 = f
	u = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	m.StepsLeft = b - 1
	v = Fn6978(m, l0, t, f+r)
	a = m.M
	b = m.StepsLeft
	if v == t {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = v
	i = u
h:
	m.G0 = f + 16
	if i == -1 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1798(m, c+16, H, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	k = 0
	if l7 == k {
		g = i
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 52
	g = i
	e = k
a:
	if l6 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = e
j:
	if l5 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	K = Fn1793(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = K
k:
	m.G0 = c + 80
	m.StepsLeft = b
	return g
f:
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	g = h
	e = D
	goto a
d:
	o = C
	goto e
i:
	J = *(*int32)(unsafe.Add(a, _consts[52]))
	g = -1
	e = J
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if w == 0 {
		goto l
	}
	base.MemoryFill(m, q, int32(0), w)
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = 16
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = G
	goto h
c:
	m.StepsLeft = b
	return 0
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, h, d, s, i, j, t, u, k, e, l int32
	var v, w, n, o, x int32
	p = m.G0
	c = p - 32
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q == f {
		goto d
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
	h = 0
	k = f
	e = h
	l = h
e:
	m.StepsLeft = a - 1
	Fn3421(m, k, e, 0, e, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn1828(m, l0, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	o = 4
	goto b
g:
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	n = w
	goto c
d:
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch s + -1 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	j = 1
	m.StepsLeft = a - 1
	t = Fn3446(m, d, c+28, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	k = 9
	e = j
	l = d
	goto e
a:
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	o = 1
	goto b
i:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	n = i
	goto c
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n int64
	var o, p, d, q, r, s, t, e, u, c, v, f, g int32
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l2, 4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d != 0 {
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return g
a:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = n
	g = 1
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	if t == e {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if c == 0 {
		g = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	l = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	goto a
}
func Fn1880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	c = l2 - l1
	if c <= 1 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	switch d + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l1+1, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn1889(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
d:
	if c == 2 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	switch e + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l1+2, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	goto c
e:
	m.StepsLeft = a
	return l1 + 3
b:
	m.StepsLeft = a
	return 0
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, d, h, i, j, e, k, l, n int32
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(l2) {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn1889(m, l0, b, l3)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(i)+12)) = b
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = b + 1
	*(*int32)(unsafe.Add(c, uint32(j)+16)) = e
	m.StepsLeft = a - 1
	k = Fn1898(m, l0, e, l2, l3)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
d:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch g + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto g
	default:
		goto e
	case 25:
		goto h
	case 31:
		goto f
	}
a:
	m.StepsLeft = a
	return 0
h:
	b = b + 1
	goto c
g:
	m.StepsLeft = a - 1
	d = Fn1894(m, l0, b, l2, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto c
	}
	goto b
	goto b
}
func Fn1907(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	e := m.M
	var a, f, d, g, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if uint32(l1) <= uint32(l0) {
		b = a
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch f + -65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto b
	default:
		b = a
	}
a:
	m.StepsLeft = c
	return b
b:
	d = l0 + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(d) < uint32(l1)) {
		b = 1
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(d))))
	switch g + -43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
	default:
		b = a
		goto a
	}
	d = d + 1
	goto c
}
func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, d, u, v, w, x, y, e, i, z, A, B, r, f, C int32
	var s, g, D, h, E, j, F, k, t, l, n, o, G, H, c int32
	p = 2
	if l0 == 0 {
		c = p
		goto a
	}
	q = 0
	if base.B2i32(l1 == q) == base.B2i32(l2 != q) {
		c = p
		goto a
	}
	if l3 != 0 {
		goto e
	}
	i = 10433448
f:
	if l1 == 0 {
		goto g
	}
	if uint32(l1) < uint32(l2) {
		goto h
	}
g:
	m.StepsLeft = a - 1
	z = Fn1915(m, l0, l1, l2, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	m.StepsLeft = a
	return z
a:
	m.StepsLeft = a
	return c
e:
	d = 0
	if l3 == d {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v == 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if w == 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if x == 0 {
		e = d
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	e = base.B2i32(y != 0)
b:
	if e != 1 {
		c = 10
		goto a
	}
	i = l3
	goto f
h:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 91 {
		goto j
	}
	r = 1
	if l2-l1 < 2 {
		c = r
		goto a
	}
	f = l2 + -1
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if C != 93 {
		c = r
		goto a
	}
	s = 1
	g = l1 + s
	if uint32(f) <= uint32(g) {
		c = s
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D|32 == 118 {
		l = g
		n = f
		o = 2
		goto c
	}
	l = g
	n = f
	o = 1
c:
	m.StepsLeft = a - 1
	G = Fn1913(m, l0, o, l, n, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		c = G
		goto a
	}
i:
	m.StepsLeft = a
	return 0
j:
	h = 0
	E = m.G0
	j = E - 16
	m.G0 = j
	if l1 == h {
		k = h
		goto d
	}
	if l2 == 0 {
		k = h
		goto d
	}
	m.StepsLeft = a - 1
	F = Fn1875(m, j+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = base.B2i32(F == 0)
d:
	m.G0 = j + 16
	if k != 0 {
		goto k
	}
	t = 3
l:
	l = l1
	n = l2
	o = t
	goto c
k:
	t = h
	goto l
}
func Fn2042(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var l, c, b, d, s, a, g, h, t, n, o, p, i, q, j, k int32
	var u, r int32
	if l0 == 59335 {
		r = 7457
		goto c
	}
	l = 0
	c = 207
	b = l
	d = l
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(d) < uint32(c) {
		goto d
	}
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[53])))
	n = b
	o = s
e:
	j = o
	k = n
b:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[54])))
	r = u + l0 - j
c:
	m.StepsLeft = e
	return r
f:
	j = q
	k = i
	goto b
g:
	p = 0
	i = a + -1
	if i == p {
		c = p
		b = a
		goto a
	}
	q = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[53])))
	if uint32(l0) < uint32(q) {
		c = i
		b = a
		goto a
	}
	goto f
d:
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[53])))
	if uint32(l0) <= uint32(g) {
		goto h
	}
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[53])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto b
h:
	if uint32(l0) < uint32(g) {
		goto g
	}
	n = a
	o = g
	goto e
}
func Fn2056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, c, e, l, n, f, o, p, h, g, i, q, r, s, t int32
	var u, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(l2) {
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 15
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if 127 < uint32(c) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(c)
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = u + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	d = j
	goto c
a:
	goto e
f:
	if c&-128 != 63360 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(c)
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		m.StepsLeft = b
		return 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) < uint32(g+i) {
		goto a
	}
	if g == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, r+i, h, g)
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
	goto b
}
func Fn2064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, u, e, f, v, d, g, h, q, r, s int32
	var t, w, i, j, x, y, c int32
	b = l3
	if 127 < uint32(b) {
		goto d
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b)
	c = k
a:
	return base.I32_extend8_s(c)
d:
	n = 255
	if b == 58853 {
		c = n
		goto a
	}
	if b == 8364 {
		o = 1
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = p + o
		u = 128
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
		c = o
		goto a
	}
	if 65510 < uint32(b) {
		d = 65535
		goto b
	}
	if 40891 < uint32(b) {
		goto e
	}
	if 942 <= uint32(b+-164) {
		goto f
	}
	e = -328
	f = 11015600
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<1+e))))
	d = v
b:
	g = d & 65535
	if g == 65535 {
		c = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		c = 254
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + q
	r = 65535
	s = 190
	t = base.I32_div_u_s(g&r, s)
	w = t + -127
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(w)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + q
	j = g - t*s
	if 62 < uint32(j&r) {
		goto g
	}
	x = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
h:
	c = 2
	goto a
e:
	if uint32(b) < 57344 {
		d = 65535
		goto b
	}
	if b == 65510 {
		d = 65535
		goto b
	}
	e = -114688
	f = 11083792
	goto c
f:
	if uint32(b) <= 7742 {
		d = 65535
		goto b
	}
	e = -15486
	f = 11017488
	goto c
g:
	y = j + 65
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
	goto h
}
func Fn2113(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var n, o, c, b, d, t, a, g, h, u, p, q, r, i, s, k int32
	var l, v, j int32
	n = 2097151
	if 1237575 < uint32(l0) {
		j = n
		goto b
	}
	if uint32(l0+-39419) < 149581 {
		j = n
		goto b
	}
	if l0 == 7457 {
		j = 59335
		goto b
	}
	o = 0
	c = 207
	b = o
	d = o
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(d) < uint32(c) {
		goto d
	}
	t = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[54])))
	p = b
	q = t
e:
	k = q
	l = p
c:
	v = *(*int32)(unsafe.Add(f, uint32(l<<3)+uint32(_consts[53])))
	j = v + l0 - k
b:
	m.StepsLeft = e
	return j
f:
	k = s
	l = i
	goto c
g:
	r = 0
	i = a + -1
	if i == r {
		c = r
		b = a
		goto a
	}
	s = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[54])))
	if uint32(l0) < uint32(s) {
		c = i
		b = a
		goto a
	}
	goto f
d:
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[54])))
	if uint32(l0) <= uint32(g) {
		goto h
	}
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	u = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[54])))
	if uint32(u) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	k = g
	l = a
	goto c
h:
	if uint32(l0) < uint32(g) {
		goto g
	}
	p = a
	q = g
	goto e
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, h, D, E, e, d, q, i, F, r, j, s, G, t, u int32
	var H, v, k, l, I, w, n, x, J, y, K, f, g, z, o, L int32
	var A, N, B, O, P, p int32
	C = m.G0
	b = C - 4112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = b
	h = b + 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = E
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(D) <= uint32(e) {
		goto h
	}
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 2097151 {
		goto d
	}
	if 127 < uint32(d) {
		goto j
	}
	f = d
	g = 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = z + 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(f)
	o = g
e:
	if base.I32_extend8_s(o) != -2 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	m.StepsLeft = c - 1
	A = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, b, L-b, l2)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if A != 0 {
		p = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = b
	goto i
b:
	m.G0 = b + 4112
	m.StepsLeft = c
	return p
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if B != b {
		goto k
	}
	p = 0
	goto b
d:
	e = e + 8
	goto g
c:
	o = 254
	goto e
j:
	if 2047 < uint32(d) {
		goto l
	}
	q = 2
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if uint32(h) < uint32(i+q) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i + 1
	F = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(F)
	f = d&63 | -128
	g = q
	goto a
l:
	if 65535 < uint32(d) {
		goto m
	}
	r = 3
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if uint32(h) < uint32(j+r) {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = j + s
	G = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(G)
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = t + s
	u = 63
	H = int32(uint32(d)>>6)&u | 128
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(H)
	f = d&u | -128
	g = r
	goto a
m:
	if !(uint32(d) <= 1114111) {
		o = 255
		goto e
	}
	v = 4
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if uint32(h) < uint32(k+v) {
		goto c
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = k + l
	I = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(I)
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w + l
	n = 63
	x = 128
	J = int32(uint32(d)>>12)&n | x
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(J)
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = y + l
	K = int32(uint32(d)>>6)&n | x
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(K)
	f = d&n | -128
	g = v
	goto a
f:
	m.StepsLeft = c
	return 0
k:
	m.StepsLeft = c - 1
	O = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, b, B-b, l2)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	p = O
	goto b
}
func Fn2237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, a, l, n, o, p, d, e, f, g, h, q, r, i, j, s int32
	var t int32
	_ = s
	k = m.G0
	a = k - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[55]))) = l5
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[56]))) = a + 4096
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[57]))) = a
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[58]))) = a
	if l6 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn2232(m, l0, l1, l2, 564, a, l5)
	c = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
c:
	if d != 0 {
		i = d
		goto d
	}
	e = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[58])))
	f = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[57])))
	if uint32(e) <= uint32(f) {
		h = e
		goto e
	}
	g = e + -1
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[58]))) = g
	h = g
e:
	m.StepsLeft = b - 1
	q = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, f, h-f, l4)
	c = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
d:
	j = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[57])))
	if j == a {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn1961(m, j)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	m.G0 = a + 4112
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	o = Fn2235(m, l0, l1, l2, 564, a, l5)
	c = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, a, l, n, o, p, d, e, f, g, h, q, r, i, j, s int32
	var t int32
	_ = s
	k = m.G0
	a = k - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[55]))) = l5
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[56]))) = a + 4096
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[57]))) = a
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[58]))) = a
	if l6 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn2232(m, l0, l1, l2, 566, a, l5)
	c = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
c:
	if d != 0 {
		i = d
		goto d
	}
	e = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[58])))
	f = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[57])))
	if uint32(e) <= uint32(f) {
		h = e
		goto e
	}
	g = e + -1
	*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[58]))) = g
	h = g
e:
	m.StepsLeft = b - 1
	q = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, f, h-f, l4)
	c = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
d:
	j = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[57])))
	if j == a {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn1961(m, j)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	m.G0 = a + 4112
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	o = Fn2235(m, l0, l1, l2, 566, a, l5)
	c = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, e, o, p, q, r, c, s, t, i, f, u, j, k int32
	var v, l, w, x, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[56])))
	if uint32(g+l1+6) <= uint32(h) {
		f = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	e = l1 + (h-d)<<2 + 6
	if d != l2 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn1958(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
d:
	if c != 0 {
		goto e
	}
	m.StepsLeft = b
	return 2
a:
	if l3 != 0 {
		k = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 757952120
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	j = u + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58]))) = j
	k = j
f:
	if l1 == 0 {
		goto g
	}
	base.MemoryCopy(m, k, l0, l1)
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	l = v + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58]))) = l + 1
	w = 46
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(n)
	m.StepsLeft = b
	return n
b:
	m.StepsLeft = b - 1
	q = Fn1959(m, d, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
c:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[56]))) = c + e
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57]))) = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	i = c + (t - s)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58]))) = i
	f = i
	goto a
}
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, p, q, h, i, r, s, t, f, c, g, u, v, j, w int32
	var x, k, l, n, y, o int32
	d = l1 - l0
	e = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(l1) <= uint32(e) {
			break
		}
		p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[59]))))
		if l4&q != 0 {
			h = d + 2
		} else {
			h = d
		}
		d = h
		e = e + 1
		continue
		break
	}
	m.StepsLeft = b - 1
	i = Fn2263(m, l2, l3, d+1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	if i != 0 {
		o = i
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		f = l0
		c = s + t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(l1) <= uint32(f) {
				break
			}
			g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))))
			if l4&u == 0 {
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
				k = c + 1
			} else {
				v = 37
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
				j = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[60])))
				w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
				k = c + 3
			}
			f = f + 1
			c = k
			continue
			break
		}
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
		n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		y = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n + c - (y + n)
		o = l
	}
	m.StepsLeft = b
	return o
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, i, j, f, g, k, l, n, o, p, d, q, h, r, s int32
	var t int32
	var u, v int64
	_, _ = i, n
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	if 2 < uint32(e) {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn2249(m, l1+4, l2, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b
	return f
d:
	if 2 < uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto b
	}
	h = 4
	m.StepsLeft = b - 1
	r = Fn2278(m, l0+h, l1+h, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return r
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = p
	goto d
e:
	if 2 < uint32(e) {
		d = c
		goto d
	}
	if 2 < uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	g = 4
	m.StepsLeft = b - 1
	k = Fn2278(m, l0+g, l1+g, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	n = Fn2249(m, l1+4, l2, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	if d == 4 {
		u = *(*int64)(unsafe.Add(a, uint32(l0)+12))
		*(*int64)(unsafe.Add(a, uint32(l1)+12)) = u
		v = *(*int64)(unsafe.Add(a, uint32(l0)+4))
		*(*int64)(unsafe.Add(a, uint32(l1)+4)) = v
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	goto b
}
func Fn2282(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _, _, _, _, _ = e, i, n, r, v, z, D
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	e = Fn2249(m, l0, d, 0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1 < uint32(g+-1) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	i = Fn2249(m, l0+16, h, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	n = Fn2249(m, l0+32, l, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	r = Fn2249(m, l0+40, q, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	v = Fn2249(m, l0+52, u, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if x == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	z = Fn2249(m, l0+68, y, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	D = Fn2249(m, l0+76, C, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var k, l, n, f, o, g, a int64
	var h, t, u, p, i, q, j, r, s, e, v, b int32
	k = 0
	if uint32(l0) < uint32(l1) {
		goto d
	}
	a = k
	b = 1
a:
	*(*int64)(unsafe.Add(d, uint32(l2))) = a
	m.StepsLeft = c
	return b
d:
	h = l0 + 1
	if uint32(l1) <= uint32(h) {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if t != 48 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if u|32 == 120 {
		goto e
	}
	p = 10110368
	l = 8
	i = h
f:
	q = 20
	if uint32(l1) <= uint32(i) {
		a = k
		b = q
		goto a
	}
	j = q
	r = p
	n = l
	s = i
g:
	f = 0
	e = s
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(e) {
		a = f
		b = j
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	o = int64(*(*uint8)(unsafe.Add(d, uint32(r+v))))
	if o != 255 {
		goto i
	}
	a = 0
	b = 1
	goto a
b:
	j = 0
	r = 10109728
	n = 10
	s = l0
	goto g
e:
	p = 10107264
	l = 16
	i = l0 + 2
	goto f
c:
	a = g
	b = j
	goto a
i:
	g = f*n + o
	if uint64(g) < 4294967296 {
		f = g
		e = e + 1
		goto h
	}
	goto c
	goto c
}
func Fn2326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, l, n, e, o, p, q, r, s, f, t, g int32
	var u, v, w, x, y, z, A, h int32
	_ = q
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 4 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn5115(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	e = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	q = Fn2248(m, c+8, o, d+16, p)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	g = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	y = Fn2292(m, l0, 11246968, w, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
	h = 0
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8581403
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	e = 6
	goto e
f:
	m.StepsLeft = b - 1
	Fn2318(m, l2, 8401461)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = -1
	goto g
}
func Fn2389(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, f, u, L, v, N, l, h, O, w, x, P, Q, R, c, y int32
	var S, d, T, i, U, j, V, k, W, n, e, z, A, B, C, o int32
	var D, E, F, p, G, H, X, g, I, q, r, s, t, Y, Z, J int32
	var aa int32
	K = m.G0
	f = K - 16
	m.G0 = f
	u = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L == u {
		goto f
	}
	v = 1
	m.StepsLeft = a - 1
	Fn3420(m, v, v)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	l = 0
	q = u
	r = l
	s = l
	t = l
d:
	m.StepsLeft = a - 1
	Fn3421(m, q, t, 0, r, s)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	J = 0
	m.StepsLeft = a - 1
	Fn2349(m, l0, l1, c, Z+-8, 1, J, J)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto g
f:
	h = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = w
	c = w
i:
	if c == 0 {
		goto e
	}
	y = 16
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = c + y
	if d&3 == 0 {
		e = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if T != 0 {
		goto j
	}
	I = d - d
k:
	if S == I {
		goto e
	}
	q = 9
	r = y
	s = h
	t = 1
	goto d
c:
	m.StepsLeft = a
	return
h:
	x = 1
	m.StepsLeft = a - 1
	P = Fn3453(m, h, f+12, x)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		q = 9
		r = 16
		s = h
		t = x
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = R
	goto i
b:
	I = g - d
	goto k
a:
	z = e + -5
	A = e + -4
l:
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
		goto l
	}
	F = C
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X != 0 {
		F = H
		p = p + G
		goto m
	}
	g = H
	goto b
j:
	i = c + 17
	if i&3 == 0 {
		e = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		g = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		g = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if W == 0 {
		g = k
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto b
	}
	e = n
	goto a
}
func Fn2447(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, o, h, p, e, i, q, j, r, k, f, c, s, t, u int32
	var v, w, l, x, y, z, A, B, n int32
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	if d == 0 {
		goto e
	}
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
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
e:
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	if e == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	j = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	if i&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
g:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	k = Fn262(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	f = k&1023<<2 + 11159660
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != s {
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if l2 != t {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	v = Fn7207(m, l1, u, l2)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != y {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	n = z - l + -33
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = n
	m.StepsLeft = b - 1
	Fn7238(m, c)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
n:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto n
	}
	goto b
d:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn257(m, 11159660, 11159648)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	f = c + 12
	goto j
l:
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	n = A - (l + B) + -34
	goto m
}
func Fn2527(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, Q, R, j, S, o, g, u, v, w, x, p, T, q int32
	var y, z, A, B, U, V, W, X, d, Y, k, Z, l, aa, n, ab int32
	var r, e, C, D, E, F, s, G, H, I, t, J, K, ac, h, f int32
	var i, ad, L, N, ae int32
	_ = T
	O = m.G0
	c = O - 272
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
d:
	m.G0 = c + 272
	m.StepsLeft = b
	return
f:
	R = m.G0
	j = R - 400
	m.G0 = j
	m.StepsLeft = b - 1
	S = Fn7048(m, j+10)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto g
	}
	p = -1
e:
	m.G0 = j + 400
	if p == 0 {
		goto h
	}
	T = 0
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if y != 0 {
		A = y
		goto i
	}
	z = 28034768
	*(*int32)(unsafe.Add(a, _consts[64])) = z
	A = z
i:
	if 76 < uint32(q) {
		goto j
	}
	B = q
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[65]))))
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.StepsLeft = b - 1
	W = Fn7088(m, U+10414028, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8434572, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto d
	}
c:
	m.StepsLeft = b
	return
h:
	d = c + 16
	if d&3 == 0 {
		e = d
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 0 {
		goto l
	}
	f = d - d
m:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	L = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	N = i + 16
	if f == L {
		goto n
	}
	base.MemoryCopy(m, N, c+16, f)
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(N+f))) = uint8(ae)
	goto d
g:
	o = 65
	g = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j+75+g))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+g))) = uint8(u)
	if u == 0 {
		w = g
		goto p
	}
	v = g + 1
	if o != v {
		g = v
		goto o
	}
	w = o
p:
	if w != o {
		p = 0
		goto e
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(x)
	p = x
	goto e
j:
	B = 0
	goto k
b:
	f = h - d
	goto m
a:
	C = e + -5
	D = e + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	s = D + E
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = s
		goto q
	}
	I = F
	t = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 0 {
		I = K
		t = t + J
		goto r
	}
	h = K
	goto b
l:
	k = c + 17
	if k&3 == 0 {
		e = k
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		h = k
		goto b
	}
	l = c + 18
	if l&3 == 0 {
		e = l
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa == 0 {
		h = l
		goto b
	}
	n = c + 19
	if n&3 == 0 {
		e = n
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab == 0 {
		h = n
		goto b
	}
	r = c + 20
	if r&3 != 0 {
		h = r
		goto b
	}
	e = r
	goto a
}
func Fn2603(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, u, i, e, j, k, l, n, o, p, q, v, w, c int32
	var r, s, x, d, y, z, A, t, B int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) < 2 {
		goto c
	}
	g = 1
	h = 0
	m.StepsLeft = b - 1
	Fn3420(m, h, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	n = g
	o = i
	p = h
	q = i
d:
	m.StepsLeft = b - 1
	Fn3421(m, n, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	if r != 0 {
		d = r
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = s
	d = s
e:
	if c == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn2596(m, d, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto g
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
g:
	m.StepsLeft = b
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	c = w
	goto b
c:
	e = 0
	if f == e {
		c = e
		goto b
	}
	j = l0 + 48
	k = 7
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == k {
		goto h
	}
	if l == 1 {
		c = e
		goto b
	}
	n = 9
	o = j
	p = k
	q = 1
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn2625(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, g, s, h, t, d, e, u, i, j, v, w, k, l, n int32
	var o, x, y, f, z, p, A, B, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == g {
		goto c
	}
	h = 1
	m.StepsLeft = a - 1
	Fn3420(m, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	p = Fn2623(m, f+16, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	B = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if B&64 != 0 {
		goto f
	}
	q = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	goto e
h:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = y
	goto b
c:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 6 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	f = i
	goto b
a:
	m.StepsLeft = a
	return
i:
	j = 1
	m.StepsLeft = a - 1
	v = Fn3453(m, e, c+12, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	k = j
	l = 4
	n = 9
	o = e
	goto d
f:
	q = 6
	goto g
}
func Fn2637(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var cl, r, as, cm, at, cn, S, T, co, au, av, cp, cq, aw, ax, ay int32
	var az, cr, aA, U, cs, aB, l, c, ct, i, e, aC, V, aD, cu, aE int32
	var A, s, aF, cv, W, aG, aH, aI, B, cw, aJ, aK, X, aL, cx, aM int32
	var C, t, aN, cy, Y, aO, aP, aQ, D, cz, aR, aS, Z, aT, cA, aU int32
	var E, u, aV, cB, aa, aW, aX, aY, F, cC, aZ, a0, ab, a1, cD, a2 int32
	var G, v, a3, cE, ac, a4, a5, a6, cF, a7, cG, a8, h, j, ad, k int32
	var a9, ba, bb, ae, bc, bd, be, af, cH, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, H, I, ag, ah, bt, ai, bu, bv, bw int32
	var n, o, J, q, bx, aj, by, bz, bA, bB, bC, bD, d, cI, bE, cJ int32
	var bF, cK, bG, cL, bH, cM, bI, cN, bJ, cO, bK, cP, cQ, bL, bM, bN int32
	var f, bO, ak, bP, cR, bQ, K, w, bR, cS, al, bS, bT, bU, L, cT int32
	var bV, bW, am, bX, cU, bY, N, x, bZ, cV, an, b0, b1, b2, O, cW int32
	var b3, b4, ao, b5, cX, b6, P, y, b7, cY, ap, b8, b9, ca, Q, cZ int32
	var cb, cc, aq, cd, c0, ce, R, z, cf, c1, ar, cg, ch, ci, c2, b int32
	var p, cj, ck int32
	_, _, _, _, _, _, _, _ = cv, cy, cB, cE, cS, cV, cY, c1
	cl = m.G0
	r = cl - 16
	m.G0 = r
	as = 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cm == as {
		goto m
	}
	at = 1
	m.StepsLeft = g - 1
	Fn3420(m, at, at)
	a = m.M
	g = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto d
	}
	S = 0
	aw = S
	ax = as
	ay = S
	az = S
n:
	m.StepsLeft = g - 1
	Fn3421(m, ax, ay, 0, aw, az)
	a = m.M
	g = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto d
	}
g:
	m.G0 = r + 16
	m.StepsLeft = g
	return
h:
	U = *(*int32)(unsafe.Add(a, uint32(aA)))
	cs = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if cs == 0 {
		goto o
	}
	aB = 16
	l = U + aB
	c = r + 8
	ct = m.G0
	i = ct - aB
	switch int32(0) {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 5
	p = -1
b:
	if p == 1 {
		goto r
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
m:
	T = l0 + 48
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if co != 6 {
		goto s
	}
	aA = T
	goto h
d:
	m.StepsLeft = g
	return
s:
	au = r + 12
	av = 1
	m.StepsLeft = g - 1
	cp = Fn3453(m, T, au, av)
	a = m.M
	g = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	if cp != 0 {
		aA = au
		goto h
	}
	aw = 4
	ax = 9
	ay = av
	az = T
	goto n
r:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	ck = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(cj&ck, int32(8)) | base.I32_rotr(cj, int32(24))&ck
	goto g
a:
	p = b
	goto b
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a7 != 58 {
		a8 = l
		goto i
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cG == 58 {
		goto t
	}
	p = 0
	goto b
p:
	e = 0
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	V = aC + -48
	if 9 < uint32(V) {
		b = e
		goto a
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if uint32(aD+-48) <= 9 {
		goto u
	}
	aH = V
	aI = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aH)
	B = l + aI
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cw != 46 {
		b = e
		goto a
	}
	aJ = B + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	X = aK + -48
	if 9 < uint32(X) {
		b = e
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if uint32(aL+-48) <= 9 {
		goto w
	}
	aP = 1
	aQ = X
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aQ)
	D = aJ + aP
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cz != 46 {
		b = e
		goto a
	}
	aR = D + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	Z = aS + -48
	if 9 < uint32(Z) {
		b = e
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if uint32(aT+-48) <= 9 {
		goto y
	}
	aX = 1
	aY = Z
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aY)
	F = aR + aX
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cC != 46 {
		b = e
		goto a
	}
	aZ = F + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ab = a0 + -48
	if 9 < uint32(ab) {
		b = e
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if 9 < uint32(a1+-48) {
		a5 = ab
		a6 = 1
		goto A
	}
	if a0 == 48 {
		b = e
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	a2 = -48
	G = cD + a2
	v = 10
	a3 = ab*v + a1 + a2
	cE = base.B2i32(uint32(G) < uint32(v))
	if uint32(G) < uint32(v) {
		goto B
	}
	ac = a3
C:
	if 255 < uint32(ac) {
		b = e
		goto a
	}
	if uint32(G) < uint32(v) {
		goto D
	}
	a4 = 2
E:
	a5 = ac
	a6 = a4
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(a5)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+a6))))
	p = base.B2i32(cF == 0)
	goto b
u:
	if aC == 48 {
		b = e
		goto a
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	aE = -48
	A = cu + aE
	s = 10
	aF = V*s + aD + aE
	cv = base.B2i32(uint32(A) < uint32(s))
	if uint32(A) < uint32(s) {
		goto F
	}
	W = aF
G:
	if 255 < uint32(W) {
		b = e
		goto a
	}
	if uint32(A) < uint32(s) {
		goto H
	}
	aG = 2
I:
	aH = W
	aI = aG
	goto v
F:
	W = A + aF*s
	goto G
H:
	aG = 3
	goto I
w:
	if aK == 48 {
		b = e
		goto a
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	aM = -48
	C = cx + aM
	t = 10
	aN = X*t + aL + aM
	cy = base.B2i32(uint32(C) < uint32(t))
	if uint32(C) < uint32(t) {
		goto J
	}
	Y = aN
K:
	if 255 < uint32(Y) {
		b = e
		goto a
	}
	if uint32(C) < uint32(t) {
		goto L
	}
	aO = 2
M:
	aP = aO
	aQ = Y
	goto x
J:
	Y = C + aN*t
	goto K
L:
	aO = 3
	goto M
y:
	if aS == 48 {
		b = e
		goto a
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aU = -48
	E = cA + aU
	u = 10
	aV = Z*u + aT + aU
	cB = base.B2i32(uint32(E) < uint32(u))
	if uint32(E) < uint32(u) {
		goto N
	}
	aa = aV
O:
	if 255 < uint32(aa) {
		b = e
		goto a
	}
	if uint32(E) < uint32(u) {
		goto P
	}
	aW = 2
Q:
	aX = aW
	aY = aa
	goto z
N:
	aa = E + aV*u
	goto O
P:
	aW = 3
	goto Q
B:
	ac = G + a3*v
	goto C
D:
	a4 = 3
	goto E
i:
	h = 0
	j = a8
	ad = a7
	k = -1
R:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if ad&255 != 58 {
		goto S
	}
	if k < 0 {
		goto T
	}
S:
	a9 = base.I32_extend8_s(ad)
	ba = a9 + -48
	if uint32(ba) < 10 {
		ae = ba
		goto U
	}
	bb = a9 | 32
	if 5 < uint32(bb+-97) {
		goto j
	}
	ae = bb + -87
U:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bd = bc + -48
	if uint32(bd) < 10 {
		bh = bd
		goto k
	}
	be = bc | 32
	if uint32(be+-97) <= 5 {
		goto V
	}
	H = ae
	I = 1
e:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(H)
	ag = j + I
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah != 0 {
		goto W
	}
	bt = 1
	if -1 < k {
		n = h
		o = j
		J = bt
		q = k
		goto c
	}
	if h == 7 {
		n = h
		o = j
		J = bt
		q = k
		goto c
	}
	p = 0
	goto b
t:
	a8 = U + 17
	goto i
X:
	f = 0
	bO = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	ak = bO + -48
	if 9 < uint32(ak) {
		b = f
		goto a
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(bP+-48) <= 9 {
		goto Y
	}
	bT = ak
	bU = 1
Z:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bT)
	L = o + bU
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cT != 46 {
		b = f
		goto a
	}
	bV = L + 1
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	am = bW + -48
	if 9 < uint32(am) {
		b = f
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	if uint32(bX+-48) <= 9 {
		goto aa
	}
	b1 = 1
	b2 = am
ab:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(b2)
	O = bV + b1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cW != 46 {
		b = f
		goto a
	}
	b3 = O + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	ao = b4 + -48
	if 9 < uint32(ao) {
		b = f
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if uint32(b5+-48) <= 9 {
		goto ac
	}
	b9 = 1
	ca = ao
ad:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ca)
	Q = b3 + b9
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cZ != 46 {
		b = f
		goto a
	}
	cb = Q + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	aq = cc + -48
	if 9 < uint32(aq) {
		b = f
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if 9 < uint32(cd+-48) {
		ch = aq
		ci = 1
		goto ae
	}
	if cc == 48 {
		b = f
		goto a
	}
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	ce = -48
	R = c0 + ce
	z = 10
	cf = aq*z + cd + ce
	c1 = base.B2i32(uint32(R) < uint32(z))
	if uint32(R) < uint32(z) {
		goto af
	}
	ar = cf
ag:
	if 255 < uint32(ar) {
		b = f
		goto a
	}
	if uint32(R) < uint32(z) {
		goto ah
	}
	cg = 2
ai:
	ch = ar
	ci = cg
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ch)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(cb+ci))))
	b = base.B2i32(c2 == 0)
	goto a
l:
	h = h + 1
	j = bM
	ad = bL
	k = bN
	goto R
aj:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	bL = cQ
	bM = ag + 1
	bN = k
	goto l
c:
	if q < 0 {
		goto f
	}
	bx = 1
	aj = i + q<<(uint(bx)%32)
	by = (n-q)<<(uint(bx)%32) + 2
	if by == 0 {
		goto ak
	}
	base.MemoryCopy(m, aj-n<<1+14, aj, by)
ak:
	if 6 < n {
		goto f
	}
	bz = 7 - n
	bA = 1
	if bA < bz {
		goto al
	}
	bB = bA
am:
	bC = bB << 1
	if bC == 0 {
		goto f
	}
	base.MemoryFill(m, aj, int32(0), bC)
f:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	d = 8
	cI = bD<<(uint(d)%32) | int32(uint32(bD)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cI)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cJ = bE<<(uint(d)%32) | int32(uint32(bE)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cJ)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cK = bF<<(uint(d)%32) | int32(uint32(bF)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cK)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cL = bG<<(uint(d)%32) | int32(uint32(bG)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cL)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cM = bH<<(uint(d)%32) | int32(uint32(bH)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cM)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cN = bI<<(uint(d)%32) | int32(uint32(bI)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cN)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cO = bJ<<(uint(d)%32) | int32(uint32(bJ)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cO)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cP = bK<<(uint(d)%32) | int32(uint32(bK)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cP)
	if J == 0 {
		goto X
	}
	p = 1
	goto b
k:
	bi = bh + ae<<4
	bj = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bk = bj + -48
	if uint32(bk) < 10 {
		bm = bk
		goto an
	}
	bl = bj | 32
	if 5 < uint32(bl+-97) {
		goto ao
	}
	bm = bl + -87
an:
	bn = bm + bi<<4
	bo = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bp = bo + -48
	if uint32(bp) < 10 {
		br = bp
		goto ap
	}
	bq = bo | 32
	if 5 < uint32(bq+-97) {
		goto aq
	}
	br = bq + -87
ap:
	bs = 4
	H = br + bn<<(uint(bs)%32)
	I = bs
	goto e
V:
	bh = be + -87
	goto k
j:
	p = 0
	goto b
T:
	af = 1
	cH = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(af)%32)))) = uint16(cH)
	bf = j + af
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bg == 0 {
		n = h
		o = bf
		J = af
		q = h
		goto c
	}
	if h != 7 {
		bL = bg
		bM = bf
		bN = h
		goto l
	}
	goto j
aq:
	H = bn
	I = 3
	goto e
ao:
	H = bi
	I = 2
	goto e
W:
	ai = 0
	if h == 7 {
		b = ai
		goto a
	}
	if ah == 58 {
		goto aj
	}
	if ah != 46 {
		b = ai
		goto a
	}
	if 5 < uint32(h) {
		goto ar
	}
	if k < 0 {
		b = ai
		goto a
	}
ar:
	bu = 0
	bv = 1
	bw = h + bv
	*(*uint16)(unsafe.Add(a, uint32(i|bw&7<<(uint(bv)%32)))) = uint16(bu)
	n = bw
	o = j
	J = bu
	q = k
	goto c
al:
	bB = bz
	goto am
Y:
	if bO == 48 {
		b = f
		goto a
	}
	cR = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	bQ = -48
	K = cR + bQ
	w = 10
	bR = ak*w + bP + bQ
	cS = base.B2i32(uint32(K) < uint32(w))
	if uint32(K) < uint32(w) {
		goto as
	}
	al = bR
at:
	if 255 < uint32(al) {
		b = f
		goto a
	}
	if uint32(K) < uint32(w) {
		goto au
	}
	bS = 2
av:
	bT = al
	bU = bS
	goto Z
as:
	al = K + bR*w
	goto at
au:
	bS = 3
	goto av
aa:
	if bW == 48 {
		b = f
		goto a
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(L)+3)))
	bY = -48
	N = cU + bY
	x = 10
	bZ = am*x + bX + bY
	cV = base.B2i32(uint32(N) < uint32(x))
	if uint32(N) < uint32(x) {
		goto aw
	}
	an = bZ
ax:
	if 255 < uint32(an) {
		b = f
		goto a
	}
	if uint32(N) < uint32(x) {
		goto ay
	}
	b0 = 2
az:
	b1 = b0
	b2 = an
	goto ab
aw:
	an = N + bZ*x
	goto ax
ay:
	b0 = 3
	goto az
ac:
	if b4 == 48 {
		b = f
		goto a
	}
	cX = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	b6 = -48
	P = cX + b6
	y = 10
	b7 = ao*y + b5 + b6
	cY = base.B2i32(uint32(P) < uint32(y))
	if uint32(P) < uint32(y) {
		goto aA
	}
	ap = b7
aB:
	if 255 < uint32(ap) {
		b = f
		goto a
	}
	if uint32(P) < uint32(y) {
		goto aC
	}
	b8 = 2
aD:
	b9 = b8
	ca = ap
	goto ad
aA:
	ap = P + b7*y
	goto aB
aC:
	b8 = 3
	goto aD
af:
	ar = R + cf*z
	goto ag
ah:
	cg = 3
	goto ai
}
func Fn2644(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, h, u, i, v, j, f, w, k, l, x, y, n, o, p int32
	var q, z, A, e, B, g, C, r, d, D, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u == h {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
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
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = A
	goto c
d:
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != 4 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	e = k
	goto c
a:
	m.StepsLeft = a
	return
h:
	l = 1
	m.StepsLeft = a - 1
	x = Fn3446(m, f, c+12, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	n = l
	o = 9
	p = f
	goto e
f:
	g = 0
	C = m.G0
	r = 16
	d = C - r
	m.G0 = d
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = base.I64_extend_i32_u(e)
	m.StepsLeft = a - 1
	D = Fn6933(m, 10413952, g, d, g)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + r
	if D != 0 {
		goto i
	}
	s = g
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	goto b
i:
	s = e
	goto j
}
func Fn2659(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, s, c, i, j, k, t, u, v, w, d, l, e, n, x, y int32
	var z, o, p, f, q, r, A, g, B int32
	var C int64
	_ = v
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
	t = 0
	u = *(*int32)(unsafe.Add(b, _consts[67]))
	if u == t {
		goto d
	}
	v = 256
	w = *(*int32)(unsafe.Add(b, _consts[68]))
	d = c + 16
	*(*int32)(unsafe.Add(b, _consts[68])) = d
	l = c + 12
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	e = w
	n = 0
c:
	if n != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	Fn5257(m, x, 848)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(b, _consts[68])) = e
d:
	m.G0 = c + 192
	m.StepsLeft = a
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = int32(m.ExcTag)
	C = int64(m.ExcVals[0])
	m.ExcPending = 0
	if z == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	m.StepsLeft = a
	return
h:
	o = int32(C)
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
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A == q {
		goto j
	}
	g = 0
k:
	if g != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn6904(m, f, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = g
	j = e
	k = p
	goto b
a:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = r
	goto k
}
func Fn2663(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, g, k, h, l, n, e, o, p, q, r, s, c, t int32
	var i, u, v, w int32
	var x, y, z int64
	j = m.G0
	d = j - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[67]))
	if f != 0 {
		e = f
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = g
	h = 0
	m.StepsLeft = b - 1
	Fn5199(m, g, h, 849, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	e = n
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn5420(m, 28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	i = Fn5240(m, e, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(i != 0)
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	r = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto e
f:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2664(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, g, i, n, o, d, p, j, q, r, s, t, e, u int32
	var k, v, w, x, y, z int32
	var l int64
	h = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = h
	g = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(f) < uint32(n) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	j = p + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3232(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn3458(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	k = u + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	if k != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3232(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5095(m, i+g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		f = f + 1
		g = g + 16
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5072(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5072(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2681(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, f, h, l, n, c, o, i, p, q, r, s, d, t, j int32
	var u, v, w, x int32
	var k int64
	g = 0
	e = g
	f = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(f) < uint32(l) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	i = o + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3232(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn3458(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	j = t + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3232(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5095(m, h+e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		e = e + 16
		f = f + 1
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5072(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
g:
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5072(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2685(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, x, y, d, z, A, B, C, D, E, h, i, j, F, q int32
	var k, l, n, r, s, t, u, v, o, e, G, H, I, J, K, L int32
	var w, N, p, O, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if x&4 == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if y&4 == 0 {
		goto c
	}
	d = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != A {
		b = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B != C {
		b = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D != E {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != F {
		b = d
		goto a
	}
	q = 16
	k = 0
	if j == k {
		o = k
		goto d
	}
	l = h + q
	n = i + q
	r = j
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if s != t {
		goto f
	}
	u = 1
	v = r + -1
	if v != 0 {
		l = l + u
		n = n + u
		r = v
		goto e
	}
	o = k
d:
	if o == 0 {
		goto b
	}
	b = d
a:
	m.StepsLeft = c
	return b
b:
	w = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if N != w {
		b = w
		goto a
	}
	p = 0
	m.StepsLeft = c - 1
	Fn5351(m, p, 8500774, p)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	b = p
	goto a
c:
	e = 0
	if g != f {
		b = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != H {
		b = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != J {
		b = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != L {
		b = e
		goto a
	}
	goto b
f:
	o = s - t
	goto d
g:
	m.StepsLeft = c
	return 0
}
func Fn2720(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, e, o, p, d, q, r, s, t, c, f int32
	var u, g, v int32
	_, _, _ = j, n, r
	h = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if h&16 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2721(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	j = 32
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = k ^ 1048576
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	if l == 0 {
		goto d
	}
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 11248408
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1 <= e {
		goto f
	}
	d = 0
g:
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2722(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 11248408
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = s + -1
	goto e
c:
	c = *(*int32)(unsafe.Add(a, _consts[74]))
	if c == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	g = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
h:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn97(m, 11248408)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
f:
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	d = o + p*(e+-1)
	goto g
i:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2779(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, l, n, e, o, d, p int32
	var f int64
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	m.StepsLeft = c - 1
	i = Fn3462(m, h, 8476363, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if k == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn5095(m, 11249096)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	f = 0
	*(*int64)(unsafe.Add(a, _consts[81])) = f
	*(*int64)(unsafe.Add(a, _consts[82])) = f
d:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if n != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[78])) = o
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[79])) = d
	if e&65280 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
c:
	m.G0 = b + 80
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn2797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, c, d, y, o, i, z, p, j, e, k, l, f, n, A, B int32
	var q, r, s, t, g, h, C, D, E, u, v, w, F, G, H, I int32
	_ = H
	x = *(*int32)(unsafe.Add(b, _consts[83]))
	c = x
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(y) <= uint32(l2) {
		c = d
		goto a
	}
	o = c + 8
	i = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(l2) < uint32(l1) {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i+l2))))
	if z&255 != 58 {
		c = d
		goto a
	}
e:
	if l1 != 0 {
		goto f
	}
	u = 0
g:
	if u != 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = d
i:
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = w
k:
	m.StepsLeft = a - 1
	Fn2778(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = 92
	I = *(*int32)(unsafe.Add(b, _consts[84]))
	*(*int32)(unsafe.Add(b, _consts[84])) = I + -1
	c = d
	goto a
d:
	m.StepsLeft = a
	return
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if p == 0 {
		t = l0
		goto l
	}
	j = i + 1
	e = l0
	k = l1 + -1
	l = p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l & 255
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n == 0 {
		g = e
		h = f
		goto b
	}
	if k == 0 {
		g = e
		h = f
		goto b
	}
	if l&255 == n {
		goto n
	}
	m.StepsLeft = a - 1
	A = Fn7086(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn7086(m, n)
	b = m.M
	a = m.StepsLeft
	if A != B {
		g = e
		h = f
		goto b
	}
n:
	q = 1
	r = e + q
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if s != 0 {
		j = j + q
		e = r
		k = k + -1
		l = s
		goto m
	}
	t = r
l:
	g = t
	h = 0
b:
	m.StepsLeft = a - 1
	C = Fn7086(m, h)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	E = Fn7086(m, D)
	b = m.M
	a = m.StepsLeft
	u = C - E
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[83])) = d
	goto i
j:
	*(*int32)(unsafe.Add(b, _consts[85])) = w
	goto k
c:
	m.StepsLeft = a
	return
}
func Fn2819(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, l, n, d, i, e, g, f, j, k, o, p int32
	if l0 == 0 {
		m.StepsLeft = a
		return 8581403
	}
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h == 58 {
		goto d
	}
	if h == 0 {
		goto a
	}
b:
	c = c + 1
	goto c
a:
	m.StepsLeft = a
	return l0
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 47 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if n != 47 {
		goto b
	}
	d = c + 3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if i == 0 {
		goto a
	}
	if i != 64 {
		goto f
	}
	e = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + e
	if 2 < uint32(e+-3) {
		goto h
	}
	if uint32(g) < uint32(d) {
		goto i
	}
h:
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = g + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d+f))))
	if k == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	f = f + 1
	goto j
f:
	d = d + 1
	goto e
i:
	p = 46
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(p)
	e = e + 1
	goto g
k:
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(o)
	goto a
}
func Fn2820(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, aj, l, ak, n, al, G, o, am, u, e, H, I, J, K int32
	var v, L, N, O, w, P, Q, an, g, h, R, ao, ap, aq, ar, as int32
	var at, p, S, q, x, au, av, y, T, z, A, aw, U, ax, V, i int32
	var d, ay, az, r, aA, s, aB, W, t, aC, B, f, X, Y, Z, aa int32
	var C, ab, ac, ad, D, ae, af, aD, j, E, ag, aE, ah, aF, aG, aH int32
	var aI, k, ai int32
	F = *(*int32)(unsafe.Add(b, _consts[86]))
	if F != 0 {
		ai = F
		goto k
	}
	c = *(*int32)(unsafe.Add(b, _consts[87]))
	if c == 0 {
		goto g
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aj != 0 {
		goto l
	}
	h = c - c
m:
	if uint32(h) < 2 {
		goto n
	}
	R = h + -1
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c+R))))
	if ao != 47 {
		goto i
	}
	m.StepsLeft = a - 1
	ap = Fn5426(m, c, R)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	k = ap
h:
	*(*int32)(unsafe.Add(b, _consts[86])) = k
	ai = k
k:
	m.StepsLeft = a
	return ai
g:
	p = 8524629
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn7212(m, p, 61)
	b = m.M
	a = m.StepsLeft
	if S != p {
		goto o
	}
	d = 0
p:
	if d == 0 {
		goto j
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ay == 0 {
		goto j
	}
	if d&3 == 0 {
		f = d
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if az != 0 {
		goto q
	}
	E = d - d
r:
	ag = E + -1
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(d+ag))))
	if aE == 47 {
		goto s
	}
	ah = E
t:
	m.StepsLeft = a - 1
	aF = Fn5426(m, d, ah)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	k = aF
	goto h
i:
	m.StepsLeft = a - 1
	as = Fn5426(m, c, h)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	k = as
	goto h
n:
	if h == 0 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ar == 47 {
		goto g
	}
	goto i
c:
	h = g - c
	goto m
a:
	H = e + -5
	I = e + -4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 4
	K = H + J
	v = I + J
	L = *(*int32)(unsafe.Add(b, uint32(v)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = v
		goto u
	}
	O = K
	w = v
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 1
	Q = O + P
	an = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if an != 0 {
		O = Q
		w = w + P
		goto v
	}
	g = Q
	goto c
l:
	l = c + 1
	if l&3 == 0 {
		e = l
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ak == 0 {
		g = l
		goto c
	}
	n = c + 2
	if n&3 == 0 {
		e = n
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if al == 0 {
		g = n
		goto c
	}
	G = 3
	o = c + G
	if o&G == 0 {
		e = o
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if am == 0 {
		g = o
		goto c
	}
	u = c + 4
	if u&3 != 0 {
		g = u
		goto c
	}
	e = u
	goto a
e:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	aH = Fn5425(m, 8581403)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	k = aH
	goto h
o:
	q = 0
	x = S - p
	au = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[88]))))
	if au != 0 {
		i = q
		goto f
	}
	av = 0
	y = *(*int32)(unsafe.Add(b, _consts[89]))
	if y == av {
		i = q
		goto f
	}
	T = *(*int32)(unsafe.Add(b, uint32(y)))
	if T == 0 {
		i = q
		goto f
	}
	z = T
	A = y + 4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aw = Fn7223(m, p, z, x)
	b = m.M
	a = m.StepsLeft
	if aw != 0 {
		goto x
	}
	U = z + x
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if ax == 61 {
		goto y
	}
x:
	V = *(*int32)(unsafe.Add(b, uint32(A)))
	if V != 0 {
		z = V
		A = A + 4
		goto w
	}
	i = q
f:
	d = i
	goto p
y:
	i = U + 1
	goto f
d:
	E = j - d
	goto r
b:
	X = f + -5
	Y = f + -4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 4
	aa = X + Z
	C = Y + Z
	ab = *(*int32)(unsafe.Add(b, uint32(C)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = C
		goto z
	}
	ad = aa
	D = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 1
	af = ad + ae
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aD != 0 {
		ad = af
		D = D + ae
		goto A
	}
	j = af
	goto d
q:
	r = d + 1
	if r&3 == 0 {
		f = r
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aA == 0 {
		j = r
		goto d
	}
	s = d + 2
	if s&3 == 0 {
		f = s
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aB == 0 {
		j = s
		goto d
	}
	W = 3
	t = d + W
	if t&W == 0 {
		f = t
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aC == 0 {
		j = t
		goto d
	}
	B = d + 4
	if B&3 != 0 {
		j = B
		goto d
	}
	f = B
	goto b
s:
	ah = ag
	goto t
}
func Fn2834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, k, l, q, d, h, n, r, e, s, g, t, u, v, w int32
	var x, y, z, f, A, i, B, j, o int32
	p = m.G0
	c = p - 272
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l < 0 {
		goto d
	}
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	h = Fn6964(m, l, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto e
	}
	if h == 76 {
		goto f
	}
	n = h
g:
	*(*int32)(unsafe.Add(a, _consts[52])) = n
	e = -1
h:
	m.G0 = d + 16
	if -1 < e {
		f = e
		goto b
	}
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if g == 6 {
		o = s
		goto i
	}
	if g == 27 {
		j = e
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if t&1 != 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn1803(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8, 8433857, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e
b:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if A != 1 {
		j = f
		goto c
	}
	i = 0
	m.StepsLeft = b - 1
	Fn2447(m, i, i, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = f
c:
	o = j
i:
	m.G0 = c + 272
	m.StepsLeft = b
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	y = Fn7176(m, l1, 1, l2, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = r
	goto h
f:
	n = 8
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, l, n, o, d, p, q, r, s int32
	_, _ = h, q
	e = l1 & 3
	if e != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3433(m, l2, 8526813, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if l3 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn3545(m, c, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[91])))
	m.StepsLeft = a - 1
	l = Fn2933(m, l0, 6, k|l1&4, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[52]))
	if o != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if p == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	q = Fn3545(m, d, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5096(m, c+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	goto c
f:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 3
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5096(m, d+8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
	goto b
}
func Fn2869(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, g, u, c, h, v, d, w, x, y, z, A, i, j, k int32
	var l, n, o, p, q, B, e, C, r, D, E, s, F, G int32
	_ = F
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == f {
		goto c
	}
	g = 1
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
	n = c
	o = c
	p = f
	q = c
d:
	m.StepsLeft = b - 1
	Fn3421(m, p, n, 0, o, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if C&128 == 0 {
		goto e
	}
	r = 0
	m.StepsLeft = b - 1
	Fn6840(m, r, 2, 8505152, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v != 9 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, _consts[50]))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, _consts[51]))
	if y == z {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	i = 1
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	if j != 0 {
		goto g
	}
	k = 9
h:
	if j != 0 {
		goto i
	}
	l = 14
j:
	n = i
	o = l
	p = k
	q = h
	goto d
a:
	m.StepsLeft = b
	return
g:
	k = i
	goto h
i:
	l = 0
	goto j
e:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	if E&1 != 0 {
		goto k
	}
	s = 67
l:
	m.StepsLeft = b - 1
	F = Fn2924(m, e, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
k:
	s = 83
	goto l
}
func Fn2871(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, f, r, c, g, s, d, t, u, v, w, x, h, i, j int32
	var k, l, n, o, p, y, z, A, B, C, D int32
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
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	m.StepsLeft = b - 1
	Fn4843(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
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
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, _consts[51]))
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
	i = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn2874(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, f, s, c, g, t, d, u, v, w, x, y, h, i, j int32
	var k, l, n, o, p, z, A, q, B, C int32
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
	m.StepsLeft = b - 1
	q = Fn2936(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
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
	v = *(*int32)(unsafe.Add(a, _consts[50]))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, _consts[51]))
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
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h != 0 {
		goto g
	}
	i = 14
h:
	j = 1
	if h != 0 {
		goto i
	}
	k = 9
j:
	l = j
	n = i
	o = k
	p = g
	goto d
a:
	m.StepsLeft = b
	return
g:
	i = 0
	goto h
i:
	k = j
	goto j
e:
	C = *(*int32)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	m.StepsLeft = b
	return
}
func Fn2888(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, f, v, c, g, w, d, x, y, z, A, B, h, i, j int32
	var k, l, n, o, p, C, q, r, D, E, s, F, G, H, t int32
	e = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	r = 0
	m.StepsLeft = a - 1
	D = Fn2933(m, q, 14, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	s = 0
	m.StepsLeft = a - 1
	Fn6840(m, s, 2, 8568248, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != 9 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	y = *(*int32)(unsafe.Add(b, _consts[50]))
	if x == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	A = *(*int32)(unsafe.Add(b, _consts[51]))
	if z == A {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	h = 1
	i = *(*int32)(unsafe.Add(b, _consts[16]))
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
	m.StepsLeft = a - 1
	G = Fn2945(m, q, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	t = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
k:
	t = 2
	goto l
}
func Fn2889(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, f, v, c, g, w, d, x, y, z, A, B, h, i, j int32
	var k, l, n, o, p, C, q, r, D, E, s, F, G, H, t int32
	e = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u == e {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	r = 0
	m.StepsLeft = a - 1
	D = Fn2933(m, q, 14, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	s = 0
	m.StepsLeft = a - 1
	Fn6840(m, s, 2, 8568248, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != 9 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	y = *(*int32)(unsafe.Add(b, _consts[50]))
	if x == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	A = *(*int32)(unsafe.Add(b, _consts[51]))
	if z == A {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3432(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	h = 1
	i = *(*int32)(unsafe.Add(b, _consts[16]))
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
	m.StepsLeft = a - 1
	G = Fn2945(m, q, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	t = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
k:
	t = 2
	goto l
}
func Fn2951(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, e, n, o, p, q, r, d, s, t, u int32
	var v, w, x, y, z, f, c int32
	g = 0
	m.StepsLeft = a - 1
	h = Fn4859(m, 1422, g, 8462775, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[50])) = h
	j = 0
	m.StepsLeft = a - 1
	k = Fn4859(m, j, 1423, 8462292, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[51])) = k
	e = 0
	m.StepsLeft = a - 1
	n = Fn4859(m, e, e, 8441137, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[94])) = n
	m.StepsLeft = a - 1
	Fn5199(m, 11249224, 8, 0, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5199(m, 11164924, 8, 0, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5199(m, 11164880, 8, 0, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = -1
	m.StepsLeft = a - 1
	s = Fn697(m, 8447624, 1424)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn697(m, 8447620, 1424)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn697(m, 8394711, 1424)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn697(m, 8474546, 1424)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	f = 0
d:
	c = f
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	f = -1
	goto d
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, d, n, c, o, p, i, j, q, e, r, s, k, t, f int32
	var u, v, h int32
	g = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	if l0 == g {
		h = g
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == 0 {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	m.StepsLeft = a - 1
	c = Fn2961(m, l0, d+12, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	f = 0
b:
	if l1&8 == 0 {
		goto d
	}
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2966(m, c, l0, 8390807)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn2967(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = f
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(p)+16))
	if i == 0 {
		goto f
	}
	j = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	e = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, q, 8446267, l1&-9, j, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = c
	s = *(*int32)(unsafe.Add(b, uint32(e)+76))
	*(*int32)(unsafe.Add(b, uint32(e)+76)) = s | 66
	f = e
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	k = 0
	m.StepsLeft = a - 1
	Fn2919(m, c, l1&-9, 8502024, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = k
	goto b
}
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	a := m.M
	var cC, cK, c3, cD, cL, cM, aq, c4, c5, c6, c7, b, cN, ar, i, g int32
	var cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p, q, r int32
	var s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B, C, D int32
	var E, F, G, H, I, J, K, L, aN, cg, cO, aO, aP, ch, aQ, aR int32
	var ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d, cj int32
	var a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var cn, cF, cP, cQ, cR, cS, cT, cG, bi, c8, c9, da, db, c, cU, bj int32
	var N, h, cH, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, co, O, P, cp, Q, cq, R, S, T int32
	var U, V, W, X, Y, Z, aa, bE, ab, ac, cr, ad, cs, ae, ct, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, bF, cu, cV, bG, bH, cv int32
	var bI, bJ, cw, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var e, cx, bX, cy, bY, cz, bZ, cA, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, cB, cI, cW, cX, cY, cZ, c0, c1, c2, cJ int32
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = (cC + l2) & 536870911
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c3 + base.B2i32(uint32(cK) < uint32(cC)) + int32(uint32(l2)>>29)
	cD = cC & 63
	if cD == 0 {
		cG = l1
		bi = l2
		goto a
	}
	cL = l0 + 24
	cM = cL + cD
	aq = 64 - cD
	if uint32(aq) <= uint32(l2) {
		goto c
	}
	if l2 != 0 {
		base.MemoryCopy(m, cM, l1, l2)
		m.StepsLeft = f
		return
	}
b:
	m.StepsLeft = f
	return
a:
	if 64 <= uint32(bi) {
		goto d
	}
	c2 = cG
	cJ = bi
e:
	if cJ == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+24, c2, cJ)
	goto b
c:
	if aq == 0 {
		goto f
	}
	base.MemoryCopy(m, cM, l1, aq)
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = cL
	cN = 64
	ar = c4
	i = c5
	g = c6
	cE = c7
g:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = as
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(b+at)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = av
	aw = 12
	ax = *(*int32)(unsafe.Add(a, uint32(b+aw)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ax
	ay = 16
	az = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = az
	aA = 20
	aB = *(*int32)(unsafe.Add(a, uint32(b+aA)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aL
	ca = 7
	j = base.I32_rotl(as+(cE+(g&(ar^i)^ar))+-680876936, ca) + g
	k = base.I32_rotl(ar+au+(j&(g^i)^i)+-389564586, aw) + j
	cb = 17
	l = base.I32_rotl(i+av+(k&(j^g)^g)+606105819, cb) + k
	cc = 22
	n = base.I32_rotl(g+ax+(l&(k^j)^j)+-1044525330, cc) + l
	o = base.I32_rotl(j+az+(n&(l^k)^k)+-176418897, ca) + n
	p = base.I32_rotl(k+aB+(o&(n^l)^l)+1200080426, aw) + o
	q = base.I32_rotl(aC+l+(p&(o^n)^n)+-1473231341, cb) + p
	r = base.I32_rotl(n+aD+(q&(p^o)^o)+-45705983, cc) + q
	s = base.I32_rotl(o+aE+(r&(q^p)^p)+1770035416, ca) + r
	t = base.I32_rotl(p+aF+(s&(r^q)^q)+-1958414417, aw) + s
	u = base.I32_rotl(aG+q+(t&(s^r)^r)+-42063, cb) + t
	v = base.I32_rotl(r+aH+(u&(t^s)^s)+-1990404162, cc) + u
	w = base.I32_rotl(aI+s+(v&(u^t)^t)+1804603682, ca) + v
	aM = base.I32_rotl(aJ+t+(w&(v^u)^u)+-40341101, aw) + w
	x = base.I32_rotl(aK+u+(aM&(w^v)^v)+-1502002290, cb) + aM
	y = base.I32_rotl(aL+v+(x&(aM^w)^w)+1236535329, cc) + x
	cd = 5
	z = base.I32_rotl(au+w+((y^x)&aM^x)+-165796510, cd) + y
	ce = 9
	A = base.I32_rotl(aC+aM+((z^y)&x^y)+-1069501632, ce) + z
	cf = 14
	B = base.I32_rotl(aH+x+((A^z)&y^z)+643717713, cf) + A
	C = base.I32_rotl(as+y+((B^A)&z^A)+-373897302, aA) + B
	D = base.I32_rotl(aB+z+((C^B)&A^B)+-701558691, cd) + C
	E = base.I32_rotl(aG+A+((D^C)&B^C)+38016083, ce) + D
	F = base.I32_rotl(aL+B+((E^D)&C^D)+-660478335, cf) + E
	G = base.I32_rotl(az+C+((F^E)&D^E)+-405537848, aA) + F
	H = base.I32_rotl(aF+D+((G^F)&E^F)+568446438, cd) + G
	I = base.I32_rotl(aK+E+((H^G)&F^G)+-1019803690, ce) + H
	J = base.I32_rotl(ax+F+((I^H)&G^H)+-187363961, cf) + I
	K = base.I32_rotl(aE+G+((J^I)&H^I)+1163531501, aA) + J
	L = base.I32_rotl(aJ+H+((K^J)&I^J)+-1444681467, cd) + K
	aN = base.I32_rotl(av+I+((L^K)&J^K)+-51403784, ce) + L
	cg = base.I32_rotl(aD+J+((aN^L)&K^L)+1735328473, cf) + aN
	cO = cg ^ aN
	aO = base.I32_rotl(aI+K+(cO&L^aN)+-1926607734, aA) + cg
	aP = base.I32_rotl(aB+L+(cO^aO)+-378558, at) + aO
	ch = 11
	aQ = base.I32_rotl(aE+aN+(aO^cg^aP)+-2022574463, ch) + aP
	aR = base.I32_rotl(aH+cg+(aP^aO^aQ)+1839030562, ay) + aQ
	ci = 23
	aS = base.I32_rotl(aK+aO+(aQ^aP^aR)+-35309556, ci) + aR
	aT = base.I32_rotl(au+aP+(aR^aQ^aS)+-1530992060, at) + aS
	aU = base.I32_rotl(az+aQ+(aS^aR^aT)+1272893353, ch) + aT
	aV = base.I32_rotl(aD+aR+(aT^aS^aU)+-155497632, ay) + aU
	aW = base.I32_rotl(aG+aS+(aU^aT^aV)+-1094730640, ci) + aV
	aX = base.I32_rotl(aJ+aT+(aV^aU^aW)+681279174, at) + aW
	aY = base.I32_rotl(as+aU+(aW^aV^aX)+-358537222, ch) + aX
	aZ = base.I32_rotl(ax+aV+(aX^aW^aY)+-722521979, ay) + aY
	a0 = base.I32_rotl(aC+aW+(aY^aX^aZ)+76029189, ci) + aZ
	a1 = base.I32_rotl(aF+aX+(aZ^aY^a0)+-640364487, at) + a0
	a2 = base.I32_rotl(aI+aY+(a0^aZ^a1)+-421815835, ch) + a1
	a3 = base.I32_rotl(aL+aZ+(a1^a0^a2)+530742520, ay) + a2
	a4 = base.I32_rotl(av+a0+(a2^a1^a3)+-995338651, ci) + a3
	d = -1
	cj = 6
	a5 = base.I32_rotl(as+a1+(a4|(a2^d)^a3)+-198630844, cj) + a4
	ck = 10
	a6 = base.I32_rotl(aD+a2+(a5|(a3^d)^a4)+1126891415, ck) + a5
	cl = 15
	a7 = base.I32_rotl(aK+a3+(a6|(a4^d)^a5)+-1416354905, cl) + a6
	cm = 21
	a8 = base.I32_rotl(aB+a4+(a7|(a5^d)^a6)+-57434055, cm) + a7
	a9 = base.I32_rotl(aI+a5+(a8|(a6^d)^a7)+1700485571, cj) + a8
	ba = base.I32_rotl(ax+a6+(a9|(a7^d)^a8)+-1894986606, ck) + a9
	bb = base.I32_rotl(aG+a7+(ba|(a8^d)^a9)+-1051523, cl) + ba
	bc = base.I32_rotl(au+a8+(bb|(a9^d)^ba)+-2054922799, cm) + bb
	bd = base.I32_rotl(aE+a9+(bc|(ba^d)^bb)+1873313359, cj) + bc
	be = base.I32_rotl(aL+ba+(bd|(bb^d)^bc)+-30611744, ck) + bd
	bf = base.I32_rotl(aC+bb+(be|(bc^d)^bd)+-1560198380, cl) + be
	bg = base.I32_rotl(aJ+bc+(bf|(bd^d)^be)+1309151649, cm) + bf
	bh = base.I32_rotl(az+bd+(bg|(be^d)^bf)+-145523070, cj) + bg
	cn = base.I32_rotl(aH+be+(bh|(bf^d)^bg)+-1120210379, ck) + bh
	cF = base.I32_rotl(av+bf+(cn|(bg^d)^bh)+718787259, cl) + cn
	cP = cF + g + base.I32_rotl(aF+bg+(cF|(bh^d)^cn)+-343485551, cm)
	cQ = cF + i
	cR = cn + ar
	cS = bh + cE
	cT = cN + -64
	if cT != 0 {
		b = b + 64
		cN = cT
		ar = cR
		i = cQ
		g = cP
		cE = cS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cS
	cG = l1 + aq
	bi = l2 - aq
	goto a
d:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = cG
	cU = bi & -64
	bj = c8
	N = c9
	h = da
	cH = db
h:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bk
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(c+bl)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bn
	bo = 12
	bp = *(*int32)(unsafe.Add(a, uint32(c+bo)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bp
	bq = 16
	br = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = br
	bs = 20
	bt = *(*int32)(unsafe.Add(a, uint32(c+bs)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD
	co = 7
	O = base.I32_rotl(bk+(cH+(h&(bj^N)^bj))+-680876936, co) + h
	P = base.I32_rotl(bj+bm+(O&(h^N)^N)+-389564586, bo) + O
	cp = 17
	Q = base.I32_rotl(N+bn+(P&(O^h)^h)+606105819, cp) + P
	cq = 22
	R = base.I32_rotl(h+bp+(Q&(P^O)^O)+-1044525330, cq) + Q
	S = base.I32_rotl(O+br+(R&(Q^P)^P)+-176418897, co) + R
	T = base.I32_rotl(P+bt+(S&(R^Q)^Q)+1200080426, bo) + S
	U = base.I32_rotl(bu+Q+(T&(S^R)^R)+-1473231341, cp) + T
	V = base.I32_rotl(R+bv+(U&(T^S)^S)+-45705983, cq) + U
	W = base.I32_rotl(S+bw+(V&(U^T)^T)+1770035416, co) + V
	X = base.I32_rotl(T+bx+(W&(V^U)^U)+-1958414417, bo) + W
	Y = base.I32_rotl(by+U+(X&(W^V)^V)+-42063, cp) + X
	Z = base.I32_rotl(V+bz+(Y&(X^W)^W)+-1990404162, cq) + Y
	aa = base.I32_rotl(bA+W+(Z&(Y^X)^X)+1804603682, co) + Z
	bE = base.I32_rotl(bB+X+(aa&(Z^Y)^Y)+-40341101, bo) + aa
	ab = base.I32_rotl(bC+Y+(bE&(aa^Z)^Z)+-1502002290, cp) + bE
	ac = base.I32_rotl(bD+Z+(ab&(bE^aa)^aa)+1236535329, cq) + ab
	cr = 5
	ad = base.I32_rotl(bm+aa+((ac^ab)&bE^ab)+-165796510, cr) + ac
	cs = 9
	ae = base.I32_rotl(bu+bE+((ad^ac)&ab^ac)+-1069501632, cs) + ad
	ct = 14
	af = base.I32_rotl(bz+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
	ag = base.I32_rotl(bk+ac+((af^ae)&ad^ae)+-373897302, bs) + af
	ah = base.I32_rotl(bt+ad+((ag^af)&ae^af)+-701558691, cr) + ag
	ai = base.I32_rotl(by+ae+((ah^ag)&af^ag)+38016083, cs) + ah
	aj = base.I32_rotl(bD+af+((ai^ah)&ag^ah)+-660478335, ct) + ai
	ak = base.I32_rotl(br+ag+((aj^ai)&ah^ai)+-405537848, bs) + aj
	al = base.I32_rotl(bx+ah+((ak^aj)&ai^aj)+568446438, cr) + ak
	am = base.I32_rotl(bC+ai+((al^ak)&aj^ak)+-1019803690, cs) + al
	an = base.I32_rotl(bp+aj+((am^al)&ak^al)+-187363961, ct) + am
	ao = base.I32_rotl(bw+ak+((an^am)&al^am)+1163531501, bs) + an
	ap = base.I32_rotl(bB+al+((ao^an)&am^an)+-1444681467, cr) + ao
	bF = base.I32_rotl(bn+am+((ap^ao)&an^ao)+-51403784, cs) + ap
	cu = base.I32_rotl(bv+an+((bF^ap)&ao^ap)+1735328473, ct) + bF
	cV = cu ^ bF
	bG = base.I32_rotl(bA+ao+(cV&ap^bF)+-1926607734, bs) + cu
	bH = base.I32_rotl(bt+ap+(cV^bG)+-378558, bl) + bG
	cv = 11
	bI = base.I32_rotl(bw+bF+(bG^cu^bH)+-2022574463, cv) + bH
	bJ = base.I32_rotl(bz+cu+(bH^bG^bI)+1839030562, bq) + bI
	cw = 23
	bK = base.I32_rotl(bC+bG+(bI^bH^bJ)+-35309556, cw) + bJ
	bL = base.I32_rotl(bm+bH+(bJ^bI^bK)+-1530992060, bl) + bK
	bM = base.I32_rotl(br+bI+(bK^bJ^bL)+1272893353, cv) + bL
	bN = base.I32_rotl(bv+bJ+(bL^bK^bM)+-155497632, bq) + bM
	bO = base.I32_rotl(by+bK+(bM^bL^bN)+-1094730640, cw) + bN
	bP = base.I32_rotl(bB+bL+(bN^bM^bO)+681279174, bl) + bO
	bQ = base.I32_rotl(bk+bM+(bO^bN^bP)+-358537222, cv) + bP
	bR = base.I32_rotl(bp+bN+(bP^bO^bQ)+-722521979, bq) + bQ
	bS = base.I32_rotl(bu+bO+(bQ^bP^bR)+76029189, cw) + bR
	bT = base.I32_rotl(bx+bP+(bR^bQ^bS)+-640364487, bl) + bS
	bU = base.I32_rotl(bA+bQ+(bS^bR^bT)+-421815835, cv) + bT
	bV = base.I32_rotl(bD+bR+(bT^bS^bU)+530742520, bq) + bU
	bW = base.I32_rotl(bn+bS+(bU^bT^bV)+-995338651, cw) + bV
	e = -1
	cx = 6
	bX = base.I32_rotl(bk+bT+(bW|(bU^e)^bV)+-198630844, cx) + bW
	cy = 10
	bY = base.I32_rotl(bv+bU+(bX|(bV^e)^bW)+1126891415, cy) + bX
	cz = 15
	bZ = base.I32_rotl(bC+bV+(bY|(bW^e)^bX)+-1416354905, cz) + bY
	cA = 21
	b0 = base.I32_rotl(bt+bW+(bZ|(bX^e)^bY)+-57434055, cA) + bZ
	b1 = base.I32_rotl(bA+bX+(b0|(bY^e)^bZ)+1700485571, cx) + b0
	b2 = base.I32_rotl(bp+bY+(b1|(bZ^e)^b0)+-1894986606, cy) + b1
	b3 = base.I32_rotl(by+bZ+(b2|(b0^e)^b1)+-1051523, cz) + b2
	b4 = base.I32_rotl(bm+b0+(b3|(b1^e)^b2)+-2054922799, cA) + b3
	b5 = base.I32_rotl(bw+b1+(b4|(b2^e)^b3)+1873313359, cx) + b4
	b6 = base.I32_rotl(bD+b2+(b5|(b3^e)^b4)+-30611744, cy) + b5
	b7 = base.I32_rotl(bu+b3+(b6|(b4^e)^b5)+-1560198380, cz) + b6
	b8 = base.I32_rotl(bB+b4+(b7|(b5^e)^b6)+1309151649, cA) + b7
	b9 = base.I32_rotl(br+b5+(b8|(b6^e)^b7)+-145523070, cx) + b8
	cB = base.I32_rotl(bz+b6+(b9|(b7^e)^b8)+-1120210379, cy) + b9
	cI = base.I32_rotl(bn+b7+(cB|(b8^e)^b9)+718787259, cz) + cB
	cW = cI + h + base.I32_rotl(bx+b8+(cI|(b9^e)^cB)+-343485551, cA)
	cX = cI + N
	cY = cB + bj
	cZ = b9 + cH
	c0 = c + 64
	c1 = cU + -64
	if c1 != 0 {
		c = c0
		cU = c1
		bj = cY
		N = cX
		h = cW
		cH = cZ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c2 = c0
	cJ = bi & 63
	goto e
}
func Fn3010(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, g, e, h, l, f, n, o, c, i, p, j, q int32
	var r int64
	k = m.G0
	d = k - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g&4194304 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = e + 4
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h+l<<3) <= uint32(f) {
		goto e
	}
	r = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = r
	m.StepsLeft = a - 1
	Fn3010(m, d+8, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = f + 8
	goto d
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	if g&16777216 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	j = p + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		goto a
	}
	if i&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
e:
	if g&1048576 != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, e, v, w, f, g, x, l, h, i, j, n, o, p, q int32
	var r, k, y, s, z, A, c, B, C, D, E, t, F int32
	u = m.G0
	d = u - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l3 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	c = v
b:
	m.StepsLeft = a - 1
	B = Fn3029(m, e, l2, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	if l2 == 0 {
		t = c
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	E = *(*int32)(unsafe.Add(b, uint32(D)+16))
	t = E
g:
	m.StepsLeft = a - 1
	Fn3030(m, l0, e+48, c, t, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
f:
	if l4 == 0 {
		c = 0
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[95]))
	f = *(*int32)(unsafe.Add(b, uint32(w)+80))
	if l4 == f {
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	x = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != x {
		goto d
	}
	l = 16
	h = 0
	if g == h {
		k = h
		goto e
	}
	i = l4 + l
	j = f + l
	n = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o != p {
		goto j
	}
	q = 1
	r = n + -1
	if r != 0 {
		i = i + q
		j = j + q
		n = r
		goto i
	}
	k = h
e:
	if k != 0 {
		goto d
	}
h:
	y = *(*int32)(unsafe.Add(b, uint32(e)+60))
	c = y
	goto b
d:
	m.StepsLeft = a - 1
	s = Fn4823(m, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if s != 0 {
		c = s
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l4 + 16
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8496753, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	goto c
j:
	k = o - p
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn3047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, e, x, y, f, z, A, B, C, d, D, E, o, F, G int32
	var H, I, J, K, L, N, O, g, h, i, P, p, j, k, l, q int32
	var r, s, t, u, n, c int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v != 8 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if y == A {
		goto d
	}
b:
	m.StepsLeft = b - 1
	B = Fn3167(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = b
	return B
d:
	d = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if D&128 == 0 {
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if E&128 == 0 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+208)))
	if o != F {
		c = d
		goto a
	}
	if o != 8 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+200))
	H = *(*int32)(unsafe.Add(a, uint32(f)+200))
	if G != H {
		c = d
		goto a
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)+216))
	J = *(*int32)(unsafe.Add(a, uint32(f)+216))
	if I != J {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if K != L {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+60))
	O = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if N != O {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g == h {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != P {
		c = d
		goto a
	}
	p = 16
	j = 0
	if i == j {
		n = j
		goto c
	}
	k = g + p
	l = h + p
	q = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r != s {
		goto i
	}
	t = 1
	u = q + -1
	if u != 0 {
		k = k + t
		l = l + t
		q = u
		goto h
	}
	n = j
c:
	if n != 0 {
		c = d
		goto a
	}
g:
	c = 0
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return 0
i:
	n = r - s
	goto c
}
func Fn3078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, d, k, g, l, n, h, c, q, e, r, i, f, s int32
	var t int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn5420(m, 88)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.MemoryCopy(m, j, l0, int32(88))
	i = j
d:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
b:
	m.StepsLeft = b
	return i
c:
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k-g) < 88 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 88
	e = g
f:
	base.MemoryCopy(m, e, l0, int32(88))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r | 33554432
	i = e
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	l = k - d
	n = 104
	if uint32(n) < uint32(l) {
		goto g
	}
	h = n
h:
	m.StepsLeft = b - 1
	c = Fn5415(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 104
	e = c + 16
	goto f
g:
	h = l
	goto h
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, b, k, e, l, n, d, f, o, g int32
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	if h != 0 {
		goto a
	}
	b = 11253396
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	e = 8408100
d:
	m.StepsLeft = c - 1
	l = Fn5301(m, 8564967, 1, l2+16, k, e, 5)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = 0
	f = base.B2i32(l1 != d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	if l1 != 0 {
		goto f
	}
	g = 1477
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 10147568
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c - 1
	i = Fn5424(m, 1, 88)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		b = i
		goto b
	}
e:
	m.StepsLeft = c
	return 0
c:
	e = 8407480
	goto d
f:
	g = 1476
	goto g
}
func Fn3174(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, e, l, n, f, o, g, p, q, r, s int32
	var t int32
	_, _, _ = l, q, s
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i | 128
	m.StepsLeft = b - 1
	d = Fn5243(m, 11253576, int32(uint32(l0)>>3))
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&3 != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	l = Fn5239(m, e&-4, l1, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	f = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5199(m, f, g, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	q = Fn5239(m, f, e, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	s = Fn5239(m, f, l1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = f | 2
	goto b
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, h, r, i, s, j, k, e, t, u, f, v int32
	var g, d, l, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	_, _, _, _ = n, w, A, G
	n = 11253576
	c = int32(uint32(l0) >> 3)
	o = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	if o&4 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, _consts[99]))
	if uint32(p) <= uint32(c) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[100]))
	h = q + c<<4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if r != 0 {
		f = h
		goto d
	}
c:
	f = 0
d:
	if f != 0 {
		goto f
	}
	g = 0
g:
	d = g & -4
	l = g & 3
	if l == 2 {
		goto h
	}
	m.StepsLeft = a - 1
	w = Fn5250(m, 11253576, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = y & -129
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3176(m, d, l, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	g = v
	goto g
e:
	i = *(*int32)(unsafe.Add(b, _consts[100]))
	s = *(*int32)(unsafe.Add(b, _consts[101]))
	j = i + (s|c)<<2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k == -1 {
		goto c
	}
	e = i + k
	t = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if t != c {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if u == 0 {
		f = e
		goto d
	}
j:
	j = e + 12
	goto i
b:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	A = Fn5250(m, d, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if C != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = D & -129
	m.StepsLeft = a - 1
	Fn5251(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5411(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn5250(m, 11253576, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3176(m, l1&-4, l1&3, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, g, l, n, c, d, o, p, h, q, r, s, e, t, f, u int32
	var v, w, i, x, y, j, z int32
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[14])) = k
	g = 11253624
	l = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+-32)))
	c = n
	d = l * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	if h != q {
		e = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	e = s
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = p << 3
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	f = t + 16
	*(*int32)(unsafe.Add(a, _consts[14])) = f
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	if f != u {
		i = f
		goto f
	}
	m.StepsLeft = b - 1
	Fn5088(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	i = w
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 13
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = y + 16
d:
	c = c + 24
	d = d + -24
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (z - j) >> 4
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn3219(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, e, f, g, h, d, t, i, u, c, j, v int32
	var w, x, k, y, l, z, A, n, B, C int32
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if o&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3179(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(q) < 1073741824 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn111(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn3216(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if g == 0 {
		c = e
		j = f
		goto e
	}
	h = g << 4
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3217(m, l0, l0+d+32)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = d + 16
	if h != i {
		d = i
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = e + h
	j = u
e:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j)+19)))
	if v&64 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch w + -6 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5251(m, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5411(m, n)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	if x == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	l = y + -1
	*(*int32)(unsafe.Add(b, uint32(k))) = l
	if l != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5416(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn3252(m *base.Module, l0 int32, l1 int32) {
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if B == 0 {
		goto c
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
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
func Fn3257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, g, h, r, i, s, t, u int32
	var d, v, w, j, x, y, z, A, B int32
	_ = A
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	e = *(*int32)(unsafe.Add(a, uint32(o)+192))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = 16
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	t = Fn5301(m, g+h, r, 8550478, 2, i+h, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
e:
	j = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	A = Fn5226(m, x, z, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		j = 6
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto e
}
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, f, g, k, l, h, n, e, o, p int32
	var d int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = f
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g)+180)) = f
	}
	k = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
	*(*int32)(unsafe.Add(a, _consts[103])) = l0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		if h&65280 == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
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
func Fn3295(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, k, l, f, n, o, g, p, q, r int32
	var d int64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if i != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	m.StepsLeft = c - 1
	e = Fn3410(m)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	l = k | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = n
c:
	o = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	*(*int32)(unsafe.Add(a, _consts[103])) = l0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	m.StepsLeft = c - 1
	Fn3275(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn3320(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, c, d, h, e, i, r, j, f, s, k, t, l int32
	var u, v, w, g, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n | 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = p
	d = q
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(d == 0)
	if d == 0 {
		g = h
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if e == 0 {
		goto a
	}
	if e != 10 {
		j = e
		f = c
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = r
	f = i + 8
e:
	if j&255 != 7 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if s == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if t&32 == 0 {
		goto f
	}
	l = 0
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8394139, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	g = l
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x & -33
	m.StepsLeft = b
	return g
a:
	c = c + (o<<1&8 ^ 24)
	d = d + -1
	goto d
f:
	m.StepsLeft = b - 1
	v = Fn3320(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v == 0 {
		g = h
		goto b
	}
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3349(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, f, z, A, B, k, l, n, g, h, C, D int32
	var o, p, q, r, d, i, E, e, F, G, H, I, s, j, J, t int32
	var u, K, L, N int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1024
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	x = Fn3462(m, w, 8462884, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.I32_popcnt(f) != 1 {
		goto h
	}
	switch base.I32_ctz(f) + -8 {
	case 0:
		goto i
	case 1, 2, 6:
		k = f
		goto d
	default:
	}
h:
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8533114, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	if l != 0 {
		o = l
		goto e
	}
	n = 11252760
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g != 0 {
		goto k
	}
	p = 0
l:
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	if q != -1 {
		t = q
		goto f
	}
	r = 11252760
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d != 0 {
		goto n
	}
	u = 0
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5337(m, k, p, u, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8510298, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B
	goto d
e:
	p = o
	goto l
p:
	D = *(*int32)(unsafe.Add(a, uint32(h)+100))
	o = D
	goto e
k:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto q
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto p
	}
q:
	n = g + 32
	goto j
f:
	u = t
	goto o
r:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+64))
	j = F
g:
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = J
	goto f
n:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		goto t
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E != 1 {
		goto r
	}
t:
	r = d + 32
	goto m
s:
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	if G == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if H != 149 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	if s != 0 {
		j = s
		goto g
	}
c:
	j = e
	goto g
}
func Fn3361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, k, l, c, n, o, p, e, q, f, r, g, s int32
	var t, u int32
	h = m.G0
	d = h - 16
	m.G0 = d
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
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	if l&2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391962, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	f = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	g = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
e:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	t = Fn5221(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
}
func Fn3365(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, l, n, o, p, q, d, e, r, s int32
	var t, u, v int32
	_ = u
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(f)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	i = Fn3462(m, h, 8515538, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if n != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn138(m, 11249468, 1563, l1)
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
a:
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, _consts[108]))
	q = *(*int32)(unsafe.Add(b, _consts[109]))
	d = q
	e = p * 24
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+20))
	m.StepsLeft = a - 1
	u = Fn3493(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	d = d + 24
	e = e + -24
	goto d
}
func Fn3368(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, k, l, n, o, p, d, q, r, s, t, u int32
	var f, v, g, w, x int32
	_ = t
	e = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	j = Fn3462(m, i, 8463613, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn3369(m, c+8, 1, l, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn3398(m, p, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d+16, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	g = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, f, l, g, C, h, i, n, o, p, q, r, s, j, k int32
	var t, u, v, w, x, y, d, e, D, E, z, A, F int32
	B = m.G0
	c = B - 16
	m.G0 = c
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if l != 0 {
		f = l
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	C = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch C + -5 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d&2 == 0 {
		goto g
	}
	e = 8406510
a:
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	z = 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = E + z
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = D + z
	if d&268435456 != 0 {
		goto h
	}
	A = 8509866
i:
	m.StepsLeft = a - 1
	Fn5345(m, 1, A, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
f:
	j = g + 16
	k = 8452239
	t = 9
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if u != v {
		goto l
	}
	w = 1
	x = t + -1
	if x != 0 {
		j = j + w
		k = k + w
		t = x
		goto k
	}
	y = 0
m:
	if y == 0 {
		goto c
	}
	goto b
e:
	h = g + 16
	i = 8439661
	n = 5
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if o != p {
		goto o
	}
	q = 1
	r = n + -1
	if r != 0 {
		h = h + q
		i = i + q
		n = r
		goto n
	}
	s = 0
p:
	if s != 0 {
		goto b
	}
	goto c
o:
	s = o - p
	goto p
l:
	y = u - v
	goto m
g:
	if d&1 != 0 {
		e = 8495796
		goto a
	}
	if d&268435456 != 0 {
		e = 8461127
		goto a
	}
	e = 8416206
	goto a
h:
	A = 8433264
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn3420(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, e, d, p, g, q, h, i, f, j, r, k, s, l int32
	var t int32
	_ = q
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	e = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	d = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c+g))) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d + g
	q = base.B2i32(uint32(e) < uint32(l0))
	if uint32(e) < uint32(l0) {
		goto c
	}
	h = 8398604
d:
	if l0 == l1 {
		goto e
	}
	i = h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if uint32(e) < uint32(l0) {
		goto g
	}
	f = l1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 1 {
		goto i
	}
	j = 8435482
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	Fn5354(m, 8459350, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	l = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 == 0 {
		goto k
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
c:
	h = 8400869
	goto d
e:
	i = 8391458
	goto f
g:
	f = l0
	goto h
i:
	j = 8581403
	goto j
k:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, f, k, l, n, g, o, p, e int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch d + -4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	if 2 < uint32(d) {
		goto g
	}
	g = 1
	if d != g {
		goto h
	}
	m.StepsLeft = b - 1
	o = Fn3442(m, 8410742, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	e = g
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	e = 0
	goto d
b:
	e = 1
	goto d
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn5176(m, j, c+12, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if f == 5 {
		goto i
	}
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(l)
i:
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	if n == 0 {
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(i)
	goto b
c:
	m.StepsLeft = b
	return 0
g:
	if d != 3 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4607182418800017408
	goto b
}
func Fn3466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, f, i, j, g, k, e, l, n, o, p, q, r, s, t int32
	var u, d int32
	var v int64
	h = m.G0
	c = h - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f&33554431 == 0 {
		goto c
	}
	if f&262143 != 1022 {
		goto d
	}
c:
	m.StepsLeft = b - 1
	i = Fn4814(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if g&65280 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
e:
	m.StepsLeft = b - 1
	n = Fn4814(m, c, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	q = Fn3596(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = -1
	goto b
g:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	d = 0
	goto b
}
func Fn3482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, f, v, l, n, w, o, i, x, p, g, y, j, k, q int32
	var h, e, z, r, s, A, t, d, B, C, D, E, F int32
	_, _ = C, E
	u = m.G0
	c = u - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn5415(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if l4 == l {
		goto e
	}
	base.MemoryCopy(m, n, l3, l4)
e:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(n+l4))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < i {
		goto b
	}
	if 47 < i {
		goto f
	}
	if i != 45 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((x+-58)&255) < 246 {
		goto b
	}
f:
	p = c + 28
	g = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.B2i32(y == 45)
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1+j))))
	if uint32(l2) < 2 {
		goto g
	}
	if k == 48 {
		d = g
		goto a
	}
g:
	q = l2 - j
	if 10 < q {
		d = g
		goto a
	}
	if k < 51 {
		goto h
	}
	if q == 10 {
		d = g
		goto a
	}
h:
	h = j + 1
	e = k + -48
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	if l2 != h {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z != 45 {
		goto k
	}
	r = 0
	if e+-1 < r {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - e
d:
	d = 1
a:
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	C = Fn5242(m, o, B, c+8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	E = Fn5232(m, o, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto l
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	t = (A + -48) & 255
	if 9 < uint32(t) {
		d = g
		goto a
	}
	h = h + 1
	e = e*10 + t
	goto i
k:
	s = 0
	if e < s {
		d = s
		goto a
	}
	goto d
	goto d
}
func Fn3575(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, i, q, r, d, s, t, e, g, u, v, w, x, y, z int32
	var A, h, f, j, k, l, B, n, C, o, D int32
	p = m.G0
	c = p - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[102]))
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	d = Fn4806(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = 0
	if e == g {
		h = g
		goto a
	}
	if l0 == 0 {
		h = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(u) < uint32(l0) {
		h = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 2 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if w&4 == 0 {
		goto e
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = *(*int32)(unsafe.Add(a, uint32(x+l0<<4+-16)))
	f = y + 16
f:
	if f != 0 {
		goto g
	}
	j = 8581403
h:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	if f != 0 {
		goto i
	}
	k = 8581403
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if f != 0 {
		goto k
	}
	l = 8581403
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8494121, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	o = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	if n&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	f = h
	goto f
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = *(*int32)(unsafe.Add(a, uint32(z+l0<<4+-16)))
	h = A
	goto a
g:
	j = 8563825
	goto h
i:
	k = f
	goto j
k:
	l = 8564965
	goto l
m:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3581(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, r, f, g, s, h, i, j, t, u, v, w, k int32
	var e, x, y, z, A, B, l, C, D, n, E, o, F int32
	var G int64
	_ = A
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	m.StepsLeft = b - 1
	d = Fn4904(m, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f != 10 {
		h = l1
		i = f
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = s
e:
	j = i & 255
	switch j {
	case 0:
		k = 8464064
		goto d
	default:
	case 2:
		goto f
	case 3:
		goto g
	case 8:
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn3416(m, j)
	a = m.M
	b = m.StepsLeft
	e = w
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	A = Fn4906(m, z, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + l
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	m.StepsLeft = b - 1
	Fn5353(m, 8432698, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	if n&128 == 0 {
		goto i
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
d:
	e = k
	goto c
g:
	k = 8477836
	goto d
f:
	e = 8481809
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = v + 16
	goto c
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3582(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, r, h, i, s, j, e, k, t, u, v, w, f int32
	var x, y, z, A, B, g, l, C, D, n, E, o, F int32
	var G int64
	_ = A
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	m.StepsLeft = b - 1
	d = Fn4904(m, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 10 {
		j = l1
		e = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = s
d:
	k = e & 255
	if k != 0 {
		goto e
	}
	f = 8464064
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	A = Fn4906(m, z, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d + g
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	l = y + g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	C = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	m.StepsLeft = b - 1
	Fn5353(m, 8432534, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	if n&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	if k == 8 {
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+16))
		v = *(*int32)(unsafe.Add(a, uint32(u)+4))
		f = v + 16
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn3416(m, e&255)
	a = m.M
	b = m.StepsLeft
	f = w
	goto c
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, d, e, t, u, f, v, w, x, g, k, h, l int32
	var n, o, y, z, A, B, p, q, i, C int32
	r = m.G0
	c = r - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[111]))
	if j != 0 {
		h = j
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	d = s
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if t != 8 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = u
b:
	k = g
f:
	h = k
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&4096 != 0 {
		o = 8559021
		goto g
	}
	if l&128 != 0 {
		goto h
	}
	n = 8559034
i:
	o = n
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if h != 0 {
		goto j
	}
	p = 8581403
	q = 8484771
k:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = p
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c+i))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A + i
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8426785, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto l
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	k = 0
	goto f
e:
	if e != 0 {
		g = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto m
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w != 0 {
		g = 0
		goto b
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = x
	goto d
h:
	n = 8391640
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = B + 16
	q = 8569694
	goto k
l:
	m.StepsLeft = b
	return
}
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, f, d, h, k, l, n, o, p, q, g, i, r, s, t int32
	var e int32
	var u int64
	j = m.G0
	c = j - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if int32(uint32(d)>>(uint(h)%32))&f != 0 {
		e = f
		goto a
	}
	if d&29392896 == 0 {
		g = d
		goto c
	}
	if h != 8 {
		g = d
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	u = *(*int64)(unsafe.Add(b, uint32(l0+28)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = u
	m.StepsLeft = a - 1
	o = Fn3591(m, k, c+8, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	g = q
c:
	i = 1
	m.StepsLeft = a - 1
	r = Fn3578(m, g, l2, i, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = i
		goto a
	}
	m.StepsLeft = a - 1
	Fn3580(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn3604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, r, d, f, g, s, h, t int32
	var i, u int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	n = Fn3602(m, k, l, c+28)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if r&64 != 0 {
		goto c
	}
	f = 8405320
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q + 16
	if p == 1 {
		goto e
	}
	g = 16384
f:
	m.StepsLeft = b - 1
	Fn5343(m, g, 8523164, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	i = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	if h&128 == 0 {
		goto g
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
c:
	f = 8481925
	goto d
e:
	g = 8192
	goto f
g:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, d, e, p, q, r, s, c, f, t int32
	var g, u int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h&64 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&64 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
f:
	m.StepsLeft = b - 1
	Fn3611(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = 0
	switch d {
	case 0:
		goto g
	case 1:
		goto d
	default:
		c = e
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = t + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g != 0 {
		goto b
	}
	if f&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if q != 0 {
		c = 0
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn5228(m, l0, l1, 11252440)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto c
g:
	m.StepsLeft = b - 1
	Fn5253(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = e
	goto c
b:
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b - 1
	Fn5416(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3632(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, q, f, g, r, h, i, j, s, t, u, v, k, e int32
	var w, x, y, z, A, l, B, C, n, D, o, E int32
	var F int64
	_ = z
	p = m.G0
	c = p - 32
	m.G0 = c
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	m.StepsLeft = b - 1
	d = Fn4904(m, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f != 10 {
		h = l1
		i = f
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = r
e:
	j = i & 255
	switch j {
	case 0:
		k = 8464064
		goto d
	default:
	case 2:
		goto f
	case 3:
		goto g
	case 8:
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3416(m, j)
	a = m.M
	b = m.StepsLeft
	e = v
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	z = Fn4906(m, y, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + l
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	Fn5353(m, 8432381, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	if n&128 == 0 {
		goto i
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
d:
	e = k
	goto c
g:
	k = 8477836
	goto d
f:
	e = 8481809
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = u + 16
	goto c
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, o, p, c, q, r, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e == n {
		goto d
	}
	c = 0
a:
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
d:
	if !(4 <= uint32(e)) {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn5164(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto a
	}
f:
	m.StepsLeft = b
	return 0
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g == 18 {
		goto g
	}
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	v = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	m.StepsLeft = b
	return v
c:
	m.StepsLeft = b
	return k
h:
	if c != 0 {
		goto k
	}
	m.StepsLeft = b
	return l1 + 56
g:
	if c == 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
i:
	h = 3
	goto j
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		k = i
		goto c
	}
	l = i
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn3754(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, o, p, c, q, r, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e == n {
		goto d
	}
	c = 1
a:
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
d:
	if !(4 <= uint32(e)) {
		c = 0
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn5164(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o ^ 1
		goto a
	}
f:
	m.StepsLeft = b
	return 0
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g == 18 {
		goto g
	}
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	v = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	m.StepsLeft = b
	return v
c:
	m.StepsLeft = b
	return k
h:
	if c != 0 {
		goto k
	}
	m.StepsLeft = b
	return l1 + 56
g:
	if c == 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
i:
	h = 3
	goto j
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		k = i
		goto c
	}
	l = i
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn3801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_lt(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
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
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_lt(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_lt(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3805(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_lt(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_lt(f, e) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o + -4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j + -4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_lt(f, e) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3799(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_lt(f, e) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_le(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_le(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_le(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_le(f, e) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_le(f, e) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o + -4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j + -4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l < k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_le(f, e) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3810(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_le(f, e) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l + -4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, c, n, o, g, p, q, r, s, t, i, u, f, v int32
	var e, w, j, x, y, z, h, A, B int32
	var C, D int64
	_ = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		h = c
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		f = c
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	s = Fn3636(m, c, d, 2, int32(uint32(r)>>31))
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = D
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = C
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	j = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
e:
	i = g + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if u == 0 {
		h = i
		goto c
	}
	f = i
	goto d
b:
	m.StepsLeft = b
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, k, l, n, o, p, q, r, g, s, t, e, u int32
	var v, w, h, x, y, z, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j + -4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 6:
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn3622(m, l0, c, d+8, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch o + -4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if u&4 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(v) <= uint32(e) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = w + e<<4
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x != 0 {
		f = h
		goto b
	}
d:
	m.StepsLeft = a - 1
	y = Fn5243(m, l0, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	m.StepsLeft = a - 1
	s = Fn5230(m, l0, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	c = n + 8
	goto f
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l
	goto e
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k
	goto c
j:
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = r
	goto c
k:
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = q
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn3920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, o, f, l, p, q, d, r, s, t, u, e, v int32
	var g, w, x, h, n, y, z int32
	_ = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto d
	}
	if k != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[113])))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = d
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		d = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn3917(m, f, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = l
		goto e
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, g, h, i, t, u, j, v, d, w, x, k, y int32
	var z, e, A, l, B, n, C, D, E, f, F, o, G, p, H, I int32
	var J int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 12 {
		g = c
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t != 0 {
		j = i
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 11252440
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 12 {
		k = d
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x
f:
	m.StepsLeft = b - 1
	Fn3961(m, g, j, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, w, d, x, h int32
	var y, z, i, l, A, B, j, C, n, D, o, E, F, G int32
	_ = v
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q != 12 {
		c = e
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		g = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + z
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if C == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	o = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G + 28
a:
	m.StepsLeft = b - 1
	v = Fn5175(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = g
		goto f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3989(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, w, d, x, h int32
	var y, z, i, l, A, B, j, C, n, D, o, E, F, G int32
	_ = v
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q != 12 {
		c = e
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		g = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + z
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if C == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	o = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G + 28
a:
	m.StepsLeft = b - 1
	v = Fn5177(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = g
		goto f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, d, q, f, r, c, g, s, t, h, j, u, v int32
	var w, x, y, z, i, A, k, B, l, C, D, E int32
	_ = v
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 12 {
		d = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	d = p
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 10 {
		c = d
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if r != 0 {
		goto e
	}
	c = f + 8
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if j&65280 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
f:
	m.StepsLeft = b - 1
	v = Fn5175(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if A == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4785(m, f, l0+x, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, d, q, f, r, c, g, s, t, h, j, u, v int32
	var w, x, y, z, i, A, k, B, l, C, D, E int32
	_ = v
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 12 {
		d = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	d = p
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 10 {
		c = d
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if r != 0 {
		goto e
	}
	c = f + 8
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if j&65280 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
f:
	m.StepsLeft = b - 1
	v = Fn5177(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if A == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4785(m, f, l0+x, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, e, o, p, f, h, i, q, g, r, s, c, j, t, u int32
	var v, w, x, k, y, z, A, B, l, C, D int32
	_, _ = v, y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e == 6 {
		i = d
		goto c
	}
	if e != 0 {
		f = d
		h = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	f = 11252440
	h = p
d:
	if h&255 != 6 {
		goto e
	}
	i = f
c:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	j = q
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if t&10 == 0 {
		goto g
	}
	k = 11252608
h:
	m.StepsLeft = b - 1
	y = Fn5248(m, k, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	l = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
e:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		c = g
		j = g
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if u&16 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	v = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = x
	goto h
}
func Fn4333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, g, r, c, s, t, h, u, v, w, x, e, y, i int32
	var z, j, k, A, B, f, C, l, D, n, o, E, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch q + -8 {
	case 0:
		c = d
		goto c
	default:
	case 2:
		goto d
	}
e:
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8414865, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if C == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	o = f
f:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
c:
	m.StepsLeft = b - 1
	Fn3377(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
g:
	m.StepsLeft = b - 1
	Fn3408(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3378(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		o = e
		goto f
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if r != 8 {
		goto e
	}
	c = g + 8
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn4397(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, p, q, r, c, s, t, u, d, g, v, w, j, k int32
	var x, h, l, y, e, z, i int32
	var A int64
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3655(m, l0+4, p, f+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = t
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = w + 28
		goto a
	}
c:
	m.StepsLeft = b
	return 0
e:
	if g&65280 == 0 {
		e = d
		goto b
	}
	if g&255 != 10 {
		h = d
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if x == 0 {
		e = k
		goto b
	}
	h = k
f:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	e = h
b:
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	i = l1 + 28
	goto a
}
func Fn4435(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, n, e, G, i, h, f, H, I, o, J, K, p, j int32
	var q, L, r, s, g, t, u, v, w, x, y, z, A, N, O, B int32
	var k, C, D, l, P, Q, E, R int32
	var S int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) <= uint32(G) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if H&1 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + f*28
d:
	o = i << 4
	J = *(*int32)(unsafe.Add(a, uint32(h)+44))
	K = *(*int32)(unsafe.Add(a, uint32(h)+56))
	p = J + K
	if p != f {
		goto e
	}
	j = b + o + 41
	q = f - i
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 0 {
		goto b
	}
	r = q + 1
	if r != 0 {
		j = j + -16
		q = r
		goto f
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(B) <= uint32(e) {
		goto g
	}
	k = e<<4 + b + 56
	C = e - B
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	D = C + 1
	if D != 0 {
		k = k + 16
		C = D
		goto h
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 == 0 {
		E = l
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	E = Q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return R | 1
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if O&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
	goto a
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N | 524288
	goto a
e:
	s = f - i
	g = b + o
	t = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = g + (p-f)<<4
	v = 40
	w = g + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(u+v))) = x
	y = 32
	S = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = x | t
	A = s + 1
	if A != 0 {
		s = A
		g = g + -16
		t = z
		goto j
	}
	if z&65280 == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, c, h, i, n, j, d, k, o, p, e, q, r, f, s int32
	var t, u, v, w, x, y, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch h + -8 {
	case 0:
		j = c
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3875(m, c, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
f:
	m.StepsLeft = b - 1
	Fn4442(m, d, k, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4003(m, f, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = o + p
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+36))
	m.StepsLeft = b - 1
	f = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, k, 2, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t != 15 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 1
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if n != 8 {
		goto c
	}
	j = i + 8
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn4458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, c, h, i, n, j, d, k, o, p, e, q, r, f, s int32
	var t, u, v, w, x, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch h + -8 {
	case 0:
		j = c
		goto d
	case 1:
		goto b
	case 2:
		goto e
	default:
	}
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn3875(m, c, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
f:
	m.StepsLeft = b - 1
	Fn4452(m, d, k, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4005(m, f, x, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = o + p
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+36))
	m.StepsLeft = b - 1
	f = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, k, 2, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t != 15 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 1
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if n != 8 {
		goto b
	}
	j = i + 8
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn4462(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, f, g, o, p, q, c, r, h, s, t, u, v, w int32
	var i, x, y, e, z, j, A, k, B, C, D int32
	_, _ = p, t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, f+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
d:
	m.StepsLeft = b - 1
	c = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c+16, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn4481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, e, p, f, q, r, s, t, d, g, u, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return 0
e:
	d = l & 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g == 18 {
		goto f
	}
	if g == 34 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = d | 2
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b - 1
	x = Fn3659(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.StepsLeft = b
	return x
d:
	m.StepsLeft = b
	return j
g:
	if d != 0 {
		goto h
	}
	m.StepsLeft = b
	return l1 + 56
f:
	if d != 0 {
		m.StepsLeft = b
		return l1 + 56
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if v != 1 {
		j = h
		goto d
	}
	k = h
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if w == 1 {
		k = i
		goto c
	}
	j = i
	goto d
}
func Fn4486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, f, c, p, q, r, d, s, t, u, g, v, h, i int32
	var w, j, x, k, l, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = f & 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, o, c, p+f&-2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return 0
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g == 18 {
		goto e
	}
	if g == 34 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == d {
		goto g
	}
	h = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = h
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	y = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return k
f:
	if c != d {
		goto i
	}
	m.StepsLeft = b
	return l1 + 56
e:
	if c == d {
		goto j
	}
	m.StepsLeft = b
	return l1 + 56
g:
	h = 2
	goto h
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if w != 1 {
		k = i
		goto c
	}
	l = i
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if x == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn4494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, c, k, l, n, o, p, q, r, s, t, u, v int32
	var w, e, x, y, z, A, B, C, D, E, f, F, G, H, I, J int32
	var g int32
	_, _ = u, C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[116])))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d {
	case 0:
		g = c
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[117]))
	E = *(*int32)(unsafe.Add(a, _consts[118]))
	f = 2
	F = *(*int32)(unsafe.Add(a, uint32(E+d&255<<(uint(f)%32))))
	m.StepsLeft = b - 1
	G = Fn4779(m, F, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(D+G<<(uint(f)%32))))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[117]))
	w = *(*int32)(unsafe.Add(a, _consts[118]))
	e = 2
	x = *(*int32)(unsafe.Add(a, uint32(w+t<<(uint(e)%32))))
	m.StepsLeft = b - 1
	y = Fn4779(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(v+y<<(uint(e)%32))))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
f:
	m.StepsLeft = b
	return c | 1
e:
	r = *(*int32)(unsafe.Add(a, _consts[102]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return s | 1
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if k&1 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[102])) = n
	m.StepsLeft = b - 1
	Fn3236(m, l, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	p = Fn4061(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
}
func Fn4502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, l, n, f, g, o, p, h, i, q, r, c, j, s int32
	var t int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(e) < 2 {
		goto b
	}
	if e != 10 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if n == 1 {
		goto b
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f == 34 {
		goto e
	}
	if f != 18 {
		goto f
	}
	m.StepsLeft = b
	return l1 + 56
c:
	m.StepsLeft = b - 1
	s = Fn3659(m, l0, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b
	return l1 + 56
a:
	m.StepsLeft = b
	return c
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h == 34 {
		goto h
	}
	if h != 18 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if q == 1 {
		j = i
		goto c
	}
	c = i
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if o != 1 {
		c = g
		goto a
	}
	j = g
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	c = l1 + 28
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn4521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, p, d, q, r, e, s, t int32
	var f int32
	var u int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn4515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if n&16 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + t
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto e
}
func Fn4527(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, k, l, n, o, d, e, p, f, q, r, g, h, s, t int32
	var u, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&2 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	k = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = c
	return k
c:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 == 0 {
		g = f
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = r
d:
	if g&255 != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h <= s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto f
}
func Fn4544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, j, k, l, d, n, o, p, f, q, g, r, s, h int32
	var t, u, v, w int32
	var x int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if i&2 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8438557, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k&6 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+l)+8)) = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 7 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = x
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if p == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == g {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
d:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8423900, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u&6 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 0
	goto a
}
func Fn4600(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, c, j, t, g, u, v, e, w, x, y, z, k, l int32
	var A, n, o, p, B, C, D, E, q, f, F, G, h, i, H int32
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch j + -8 {
	case 0:
		goto g
	case 1:
		goto b
	case 2:
		goto h
	default:
	}
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 10 {
		n = c
		o = k
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = A
i:
	p = o & 255
	switch p {
	case 0:
		q = 8464064
		goto d
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	E = Fn3416(m, p)
	a = m.M
	b = m.StepsLeft
	f = E
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8457621, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + G
	i = 0
e:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return H + 28
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 != 0 {
		h = g
		i = 6
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	h = g
	i = 262
	goto e
c:
	m.StepsLeft = b
	return 0
d:
	f = q
	goto a
k:
	q = 8477836
	goto d
j:
	f = 8481809
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = D + 16
	goto a
}
func Fn4604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, f, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, h, K, L, i, c, N, j, d, O int32
	var P, Q, k, l, R, g, S, n, T, o, U, V, W int32
	var X int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q != 10 {
		f = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r + 8
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch s + -1 {
	case 0:
		goto e
	case 1, 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	default:
		i = 0
	}
m:
	c = i
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + N
	if c != 0 {
		k = c
		l = 6
		goto n
	}
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(P)
	X = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	k = d
	l = 262
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if S == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	o = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W + 28
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	I = Fn4864(m, H)
	a = m.M
	b = m.StepsLeft
	J = 0
	h = *(*int32)(unsafe.Add(a, _consts[95]))
	if I == J {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+184))
	c = K
	goto a
k:
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c = G
	goto a
j:
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+180))
	c = E
	goto a
i:
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+116))
	c = C
	goto a
h:
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+176))
	c = A
	goto a
g:
	x = *(*int32)(unsafe.Add(a, _consts[95]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+172))
	c = y
	goto a
f:
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+168))
	c = w
	goto a
e:
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+164))
	c = u
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(h)+188))
	i = L
	goto m
b:
	m.StepsLeft = b
	return 0
}
func Fn4606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, l, n, o, p, q, c, r, s, f, t, g, h, u, i int32
	var v, j, k, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 7 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	o = Fn4607(m, n, e, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
e:
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b - 1
	Fn4608(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f == 18 {
		goto g
	}
	if f == 34 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	g = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = g
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	w = Fn3659(m, l0, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return w
c:
	m.StepsLeft = b
	return j
h:
	if c != 0 {
		goto k
	}
	m.StepsLeft = b
	return l1 + 56
g:
	if c == 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
i:
	g = 3
	goto j
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u != 1 {
		j = h
		goto c
	}
	k = h
	goto b
k:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if v == 1 {
		k = i
		goto b
	}
	j = i
	goto c
}
func Fn4614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, d, n, o, p, q, r, c, s, t, f, u, g, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 7 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	p = Fn4607(m, o, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	if s == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	Fn4608(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f == 18 {
		goto g
	}
	if f == 34 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	g = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	x = Fn3659(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
c:
	m.StepsLeft = b
	return j
h:
	if c != 0 {
		goto k
	}
	m.StepsLeft = b
	return l1 + 56
g:
	if c == 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
i:
	g = 3
	goto j
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if v != 1 {
		j = h
		goto c
	}
	k = h
	goto b
k:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if w == 1 {
		k = i
		goto b
	}
	j = i
	goto c
}
func Fn4618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, c, e, s, d, t, J, K, j, k, L, u, l, v, f int32
	var g, N, w, O, P, x, n, y, o, z, Q, R, S, T, h, U int32
	var V, W, A, X, B, Y, C, D, i, Z, aa, p, q, ab, E, ac int32
	var ad, F, ae, G, af, ag, r int32
	_ = J
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	e = l0 + H
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch (s<<7 | int32(uint32(s)>>1)) & 255 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 5:
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = l1 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if ae != 1 {
		r = F
		goto c
	}
	G = F
o:
	m.StepsLeft = b - 1
	af = Fn3659(m, l0, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	r = af
c:
	m.StepsLeft = b
	return r
e:
	if q == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	E = l1 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if ac == 1 {
		G = E
		goto o
	}
	r = E
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) <= uint32(h) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = W + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if X != 0 {
		p = A
		goto g
	}
f:
	p = 0
g:
	q = p
	goto e
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	if S == 0 {
		e = 11252440
		goto b
	}
	goto q
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Q + 8
	goto b
l:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != 0 {
		j = t
		goto r
	}
	m.StepsLeft = b - 1
	J = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = K
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(L|j)<<2)))
	if u == -1 {
		goto h
	}
	l = k + u
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == d {
		o = l
		goto i
	}
	f = l
	g = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if N != j {
		goto a
	}
	if g == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != O {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn7207(m, g+16, d+16, w)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		o = f
		goto i
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto h
	}
	n = k + x
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != d {
		f = n
		g = y
		goto s
	}
	o = n
i:
	z = o
t:
	q = z
	goto e
h:
	z = 0
	goto t
d:
	m.StepsLeft = b
	return 0
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + (Y|h)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto f
	}
	i = B + D
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Z != h {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		p = i
		goto g
	}
v:
	C = i + 12
	goto u
}
func Fn4619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, e, f, o, p, q, c, r, s, g, t, h, i, u, j int32
	var v, k, l, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e == o {
		goto d
	}
	c = 0
a:
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
d:
	if !(4 <= uint32(e)) {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn5164(m, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto a
	}
f:
	m.StepsLeft = b
	return 0
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g == 18 {
		goto g
	}
	if g == 34 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = h
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	w = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	m.StepsLeft = b
	return w
c:
	m.StepsLeft = b
	return k
h:
	if c != 0 {
		goto k
	}
	m.StepsLeft = b
	return l1 + 56
g:
	if c == 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
i:
	h = 3
	goto j
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if u != 1 {
		k = i
		goto c
	}
	l = i
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if v == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, o, p, f, i, q, r, c, s, t, u, j, k, v int32
	var w, g, x, l, y, n, z, A, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 == 0 {
		goto c
	}
	if h != 2 {
		goto d
	}
	c = l0 + d
a:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 7 {
		k = 2
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u != 0 {
		goto f
	}
	j = 3
g:
	k = j
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if x == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto h
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = k
	m.StepsLeft = b
	return l1 + 28
c:
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto i
	}
	if i != 10 {
		c = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	c = q + 8
	goto a
d:
	e = l0 + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 10 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	c = p + 8
	goto a
i:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11252440
		goto a
	}
h:
	m.StepsLeft = b
	return 0
f:
	j = 2
	goto g
}
func Fn4702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, o, p, f, i, q, r, c, s, t, u, j, k, v int32
	var w, g, x, l, y, n, z, A, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 == 0 {
		goto c
	}
	if h != 2 {
		goto d
	}
	c = l0 + d
a:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 7 {
		k = 3
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u != 0 {
		goto f
	}
	j = 2
g:
	k = j
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if x == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto h
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = k
	m.StepsLeft = b
	return l1 + 28
c:
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto i
	}
	if i != 10 {
		c = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	c = q + 8
	goto a
d:
	e = l0 + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 10 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	c = p + 8
	goto a
i:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11252440
		goto a
	}
h:
	m.StepsLeft = b
	return 0
f:
	j = 3
	goto g
}
func Fn4706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e == p {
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
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto g
	}
	h = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
d:
	if !(4 <= uint32(e)) {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn5164(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
i:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	v = Fn3659(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	m.StepsLeft = a
	return v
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[112])))
	if t != 1 {
		k = i
		goto c
	}
	l = i
	goto b
j:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[112])))
	if u == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn4708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e == p {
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
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto g
	}
	h = 3
h:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
d:
	if !(4 <= uint32(e)) {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn5164(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
i:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	v = Fn3659(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	m.StepsLeft = a
	return v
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[112])))
	if t != 1 {
		k = i
		goto c
	}
	l = i
	goto b
j:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[112])))
	if u == 1 {
		l = j
		goto b
	}
	k = j
	goto c
}
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, e, l, f, n, g, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l2 + h
	switch l0 {
	default:
	case 1, 2:
		goto b
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if i == 8 {
		d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b - 1
	Fn5343(m, 2, 8420756, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = b - 1
	Fn5351(m, g, 8420714, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	m.StepsLeft = b - 1
	Fn5351(m, f, 8420733, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if k == 8 {
		e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, g, h, o, p, i, q, d, r, s, e, t, u, f int32
	var j, v, w, x, y, k int32
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n&64 != 0 {
		goto c
	}
	g = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	h = 0
	m.StepsLeft = b - 1
	o = Fn3537(m, c+32, l0, 2, h, c+12, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	k = -1
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return k
c:
	g = 6
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if q&4 == 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d, s, int32(152))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		f = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	f = d
b:
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn4818(m, f, v, w, l2, l3, l4, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = j
		goto f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, k, l, n, J, h, K, y, o, p, q, L, d, N, z int32
	var O, P, Q, c, r, R, S, s, T, U, V, t, u, W, i, A int32
	var B, X, C, Y, Z, aa, e, v, D, ab, E, ac, ad, ae, j, F int32
	var G, af, H, ag, f, I, ah, ai, g int32
	w = l1 & 15
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch w + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
p:
	m.StepsLeft = a - 1
	I = Fn4822(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if I != 0 {
		g = I
		goto b
	}
	m.StepsLeft = a - 1
	Fn4833(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = 0
b:
	m.StepsLeft = a
	return g
o:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(b, _consts[95]))
	B = *(*int32)(unsafe.Add(b, uint32(A)+256))
	X = *(*int32)(unsafe.Add(b, uint32(B)+12))
	if i != X {
		e = i
		v = A
		goto d
	}
	C = 16
	m.StepsLeft = a - 1
	Y = Fn5150(m, l0+C, i, B+C, i)
	b = m.M
	a = m.StepsLeft
	if Y != 0 {
		goto q
	}
	f = 1
c:
	if f != 0 {
		w = f
		goto k
	}
	goto p
n:
	Q = *(*int32)(unsafe.Add(b, _consts[102]))
	c = Q
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if R != 8 {
		goto s
	}
	S = *(*int32)(unsafe.Add(b, uint32(r)+16))
	t = S
f:
	u = t
t:
	if u != 0 {
		g = u
		goto b
	}
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, 8477381, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
m:
	y = 11252760
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(y)))
	if o != 0 {
		goto v
	}
	d = 0
g:
	if d != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, 8477029, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	x = 11252760
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(x)))
	if k != 0 {
		goto y
	}
	h = 0
h:
	if h != 0 {
		g = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, 8477229, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
y:
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if l == 0 {
		goto z
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if J != 1 {
		h = n
		goto h
	}
	if n != 0 {
		h = n
		goto h
	}
z:
	x = k + 32
	goto x
a:
	m.StepsLeft = a
	return 0
w:
	z = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if z != 0 {
		g = z
		goto b
	}
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, 8403591, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a
	return P
v:
	p = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if p == 0 {
		goto A
	}
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if L != 1 {
		d = q
		goto g
	}
	if q != 0 {
		d = q
		goto g
	}
A:
	y = o + 32
	goto u
e:
	u = 0
	goto t
s:
	if r != 0 {
		t = r
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s == 0 {
		goto B
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if T != 1 {
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if U != 0 {
		t = 0
		goto f
	}
B:
	V = *(*int32)(unsafe.Add(b, uint32(c)+32))
	c = V
	goto r
d:
	D = *(*int32)(unsafe.Add(b, uint32(v)+260))
	ab = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if e != ab {
		j = e
		F = v
		goto i
	}
	E = 16
	m.StepsLeft = a - 1
	ac = Fn5150(m, l0+E, e, D+E, e)
	b = m.M
	a = m.StepsLeft
	if ac != 0 {
		goto C
	}
	f = 2
	goto c
q:
	Z = *(*int32)(unsafe.Add(b, _consts[95]))
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = aa
	v = Z
	goto d
i:
	G = *(*int32)(unsafe.Add(b, uint32(F)+80))
	af = *(*int32)(unsafe.Add(b, uint32(G)+12))
	if j != af {
		goto j
	}
	H = 16
	m.StepsLeft = a - 1
	ag = Fn5150(m, l0+H, j, G+H, j)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto j
	}
	f = 3
	goto c
C:
	ad = *(*int32)(unsafe.Add(b, _consts[95]))
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = ae
	F = ad
	goto i
j:
	f = 0
	goto c
}
func Fn4837(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, j, A, c, f, s, e, k, B, t, u, l, v, g, h int32
	var C, w, D, E, x, n, y, o, d, p, F, G, H, I, J, i int32
	var z int32
	var K, L int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if r == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(q)+76))
	c = l0 + 48
	f = A
	s = r << 2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(k+(B|t)<<2)))
	if u == -1 {
		goto b
	}
	l = k + u
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == e {
		o = l
		goto c
	}
	g = l
	h = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != t {
		goto a
	}
	if h == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != D {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn7207(m, h+16, e+16, w)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		o = g
		goto c
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto b
	}
	n = k + x
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != e {
		g = n
		h = y
		goto g
	}
	o = n
c:
	d = o
h:
	if d == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 12 {
		goto j
	}
	K = *(*int64)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	i = d
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	z = s + -4
	if z != 0 {
		c = c + 16
		f = f + 4
		s = z
		goto f
	}
e:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	I = Fn5228(m, j, H, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	i = I
	goto d
b:
	d = 0
	goto h
j:
	L = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	i = d
	goto d
k:
	m.StepsLeft = b
	return
}
func Fn4848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, g, d, h, x, T, y, U, z, i, A, V, B, j, W int32
	var k, l, C, X, n, Y, D, E, F, Z, o, G, aa, ab, p, e int32
	var q, H, ac, I, ad, J, r, K, ae, L, s, af, t, u, N, ag int32
	var v, ah, O, P, Q, ai, w, R, aj, ak, al, am, f int32
	S = m.G0
	c = S - 48
	m.G0 = c
	if l0 != 0 {
		goto m
	}
	g = 0
	if l1 == g {
		f = g
		goto a
	}
	d = c + 44
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h != 0 {
		goto n
	}
	if d != 0 {
		goto c
	}
d:
	j = 8581403
e:
	W = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if l == k {
		o = k
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if X == 1 {
		F = C
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn4802(m, l)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch Y + -1 {
	case 0:
		F = n
		goto g
	case 1:
		goto o
	default:
		o = k
	}
f:
	G = o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn5353(m, 8507823, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	f = g
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab == 9 {
		goto q
	}
	p = 0
	if l1 == p {
		f = p
		goto a
	}
	e = c + 44
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	if q != 0 {
		goto r
	}
	if e != 0 {
		goto h
	}
i:
	s = 8581403
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	if u == t {
		w = t
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ag == 1 {
		Q = N
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn4802(m, u)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch ah + -1 {
	case 0:
		Q = v
		goto l
	case 1:
		goto s
	default:
		w = t
	}
k:
	R = w
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	Fn5353(m, 8493182, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	f = p
	goto a
c:
	B = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	j = B
	goto e
n:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T == 1 {
		z = x
		goto u
	}
	m.StepsLeft = b - 1
	y = Fn4802(m, h)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 1 < uint32((U+-1)&255) {
		goto v
	}
	z = y
u:
	i = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if d == 0 {
		goto w
	}
	if i != 0 {
		goto x
	}
	A = 8581403
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
w:
	if i == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = V + 16
	goto e
v:
	if d == 0 {
		goto d
	}
	goto c
x:
	A = 8550478
	goto y
g:
	Z = *(*int32)(unsafe.Add(a, uint32(F)+8))
	o = Z + 16
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D != 0 {
		goto z
	}
	E = 8456567
A:
	G = E
	goto p
z:
	E = D + 16
	goto A
b:
	m.StepsLeft = b
	return 0
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	al = Fn4847(m, ak, l1, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	f = al
	goto a
h:
	L = 8581403
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	s = L
	goto j
r:
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ac == 1 {
		J = H
		goto B
	}
	m.StepsLeft = b - 1
	I = Fn4802(m, q)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 1 < uint32((ad+-1)&255) {
		goto C
	}
	J = I
B:
	r = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e == 0 {
		goto D
	}
	if r != 0 {
		goto E
	}
	K = 8581403
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = K
D:
	if r == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ae + 16
	goto j
C:
	if e == 0 {
		goto i
	}
	goto h
E:
	K = 8550478
	goto F
l:
	ai = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	w = ai + 16
	goto k
s:
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if O != 0 {
		goto G
	}
	P = 8456567
H:
	R = P
	goto t
G:
	P = O + 16
	goto H
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, g, d, h, x, T, y, U, z, i, A, V, B, j, W int32
	var k, l, C, X, n, Y, D, E, F, Z, o, G, aa, ab, p, e int32
	var q, H, ac, I, ad, J, r, K, ae, L, s, af, t, u, N, ag int32
	var v, ah, O, P, Q, ai, w, R, aj, ak, al, am, f int32
	S = m.G0
	c = S - 48
	m.G0 = c
	if l0 != 0 {
		goto m
	}
	g = 0
	if l1 == g {
		f = g
		goto a
	}
	d = c + 44
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h != 0 {
		goto n
	}
	if d != 0 {
		goto c
	}
d:
	j = 8581403
e:
	W = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if l == k {
		o = k
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if X == 1 {
		F = C
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn4802(m, l)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch Y + -1 {
	case 0:
		F = n
		goto g
	case 1:
		goto o
	default:
		o = k
	}
f:
	G = o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn5353(m, 8507823, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	f = g
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab == 9 {
		goto q
	}
	p = 0
	if l1 == p {
		f = p
		goto a
	}
	e = c + 44
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	if q != 0 {
		goto r
	}
	if e != 0 {
		goto h
	}
i:
	s = 8581403
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	if u == t {
		w = t
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ag == 1 {
		Q = N
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn4802(m, u)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch ah + -1 {
	case 0:
		Q = v
		goto l
	case 1:
		goto s
	default:
		w = t
	}
k:
	R = w
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	Fn5353(m, 8493182, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	f = p
	goto a
c:
	B = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	j = B
	goto e
n:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T == 1 {
		z = x
		goto u
	}
	m.StepsLeft = b - 1
	y = Fn4802(m, h)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 1 < uint32((U+-1)&255) {
		goto v
	}
	z = y
u:
	i = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if d == 0 {
		goto w
	}
	if i != 0 {
		goto x
	}
	A = 8581403
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
w:
	if i == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = V + 16
	goto e
v:
	if d == 0 {
		goto d
	}
	goto c
x:
	A = 8550478
	goto y
g:
	Z = *(*int32)(unsafe.Add(a, uint32(F)+8))
	o = Z + 16
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D != 0 {
		goto z
	}
	E = 8456567
A:
	G = E
	goto p
z:
	E = D + 16
	goto A
b:
	m.StepsLeft = b
	return 0
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	al = Fn4846(m, ak, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	f = al
	goto a
h:
	L = 8581403
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	s = L
	goto j
r:
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ac == 1 {
		J = H
		goto B
	}
	m.StepsLeft = b - 1
	I = Fn4802(m, q)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 1 < uint32((ad+-1)&255) {
		goto C
	}
	J = I
B:
	r = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e == 0 {
		goto D
	}
	if r != 0 {
		goto E
	}
	K = 8581403
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = K
D:
	if r == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ae + 16
	goto j
C:
	if e == 0 {
		goto i
	}
	goto h
E:
	K = 8550478
	goto F
l:
	ai = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	w = ai + 16
	goto k
s:
	O = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if O != 0 {
		goto G
	}
	P = 8456567
H:
	R = P
	goto t
G:
	P = O + 16
	goto H
}
func Fn4878(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, d, n, o, p, e, q, r, s int32
	m.StepsLeft = a - 1
	Fn4879(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn97(m, 11252060)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn97(m, 11252352)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn97(m, 11252420)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[121]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5251(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[121]))
	m.StepsLeft = a - 1
	Fn5411(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[121])) = 0
b:
	d = *(*int32)(unsafe.Add(b, _consts[122]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5251(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[122]))
	m.StepsLeft = a - 1
	Fn5411(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[122])) = 0
c:
	e = *(*int32)(unsafe.Add(b, _consts[123]))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5251(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a - 1
	Fn5411(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[123])) = 0
d:
	*(*int32)(unsafe.Add(b, _consts[124])) = 0
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, f, g, h, i, j, d, t, k, u, l, e, v, n, w int32
	var o, p, x, c, q int32
	if l0 != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if r&64 != 0 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s + 1
	m.StepsLeft = a
	return l1
c:
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return c
e:
	f = 16
	g = l1 + f
	h = l0 + f
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l2 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn5301(m, h, j, 8564927, 1, g, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k&64 != 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = u + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	if l != 0 {
		c = d
		goto a
	}
	if k&128 == 0 {
		p = d
		goto d
	}
	q = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = p
	goto a
f:
	m.StepsLeft = a - 1
	e = Fn5301(m, h, j, 8388841, 1, g, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n&64 != 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = w + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	if o != 0 {
		c = e
		goto a
	}
	if n&128 != 0 {
		q = e
		goto c
	}
	p = e
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn4910(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, d, f, o, g, p, q, j, k, r, s, e, h, t int32
	var c, u, v, w, x, y, z int32
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	l = *(*int32)(unsafe.Add(a, uint32(i)+20))
	n = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = n
	f = l * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if o == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p != 0 {
		j = 1
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = base.B2i32(q != 0)
e:
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(j)
d:
	d = d + 24
	f = f + -24
	goto b
c:
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = s
	h = r * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if t == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(y)
a:
	e = e + 24
	h = h + -24
	goto f
g:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b
	return
}
func Fn4912(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, i, d, j, k, l, c, e, n int32
	var f int64
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 17592186044417
	h = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	if h&1024 != 0 {
		goto c
	}
	g = 4096
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = base.B2i32(i == 1)
	m.StepsLeft = b - 1
	Fn5199(m, l0+84, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5199(m, l0+128, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5199(m, l0+40, 8, 1473, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 10147600
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+308)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f
	if l1 == c {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	base.MemoryFill(m, l0+184, e, int32(52))
	base.MemoryFill(m, l0+240, e, int32(60))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+316)) = 0
b:
	m.StepsLeft = b
	return
c:
	g = 1073745920
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn4922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, e, f, q, g, r, h, i, s, j, k, t, u, l, n int32
	var o, p, a int32
	if l1 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if d == 68 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
	c = 536870912
e:
	e = *(*int32)(unsafe.Add(b, _consts[126]))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if q != 1 {
		goto c
	}
	if e&8 != 0 {
		goto c
	}
	g = 60
	if d != 61 {
		a = g
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[128]))
	if r != 0 {
		a = g
		goto a
	}
	if f&(c|2048) != 0 {
		goto f
	}
	h = -127
g:
	a = h
a:
	return a & 255
b:
	k = 60
	t = *(*int32)(unsafe.Add(b, _consts[127]))
	if t != 1426 {
		a = k
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[128]))
	if u != 0 {
		a = k
		goto a
	}
	l = -125
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if n == 69 {
		goto h
	}
	o = 60
i:
	if n == 59 {
		goto j
	}
	p = o
k:
	a = p
	goto a
d:
	c = 0
	goto e
c:
	i = 60
	if e&512 != 0 {
		a = i
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[127]))
	if s != 1426 {
		a = i
		goto a
	}
	if f&(c|2048) != 0 {
		goto l
	}
	j = -126
m:
	a = j
	goto a
f:
	h = -125
	goto g
l:
	j = -125
	goto m
h:
	o = l
	goto i
j:
	p = l
	goto k
}
func Fn4925(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, f, k, c, g, h, o, l, p, q, n, i, j, r int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
	} else {
		f = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(k) < uint32(f) {
			c = k
		} else {
			c = f
		}
		g = d
		h = e + 8
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if c<<1 == g {
				break
			}
			o = *(*int32)(unsafe.Add(a, uint32(h)))
			l = g + 2
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(int32(uint32(o)>>19)&192<<(uint(l)%32)) | int64(p))
			g = l
			h = h + 16
			continue
			break
		}
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		if q&64 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(e+c<<4)+8))
			if n&100663296 == 0 {
			} else {
				i = c<<1 + 2
				j = f - c
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if j == 0 {
						break
					}
					r = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(r) | int64(int32(uint32(n)>>19)&192<<(uint(i)%32)))
					i = i + 2
					j = j + -1
					continue
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, v, n, w, x, o, y, z, A, d, e, B, p, f int32
	var g, h, q, r, s, t, u, i, C, j, D, E, F, G, H, I int32
	var J int32
	k = *(*int32)(unsafe.Add(a, _consts[129]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if l != 0 {
		o = l
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v | 16384
e:
	m.StepsLeft = b - 1
	n = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = n
	o = n
d:
	m.StepsLeft = b - 1
	y = Fn5226(m, o, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	d = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if l0 == d {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != B {
		goto b
	}
	p = 16
	f = 0
	if e == f {
		i = f
		goto c
	}
	g = l0 + p
	h = d + p
	q = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != s {
		goto h
	}
	t = 1
	u = q + -1
	if u != 0 {
		g = g + t
		h = h + t
		q = u
		goto g
	}
	i = f
c:
	if i != 0 {
		goto b
	}
f:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8490035, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	j = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 2231
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(E)
	m.StepsLeft = b - 1
	F = Fn4965(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	H = *(*int32)(unsafe.Add(a, _consts[129]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y - J | l2
	m.StepsLeft = b
	return
h:
	i = r - s
	goto c
}
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, o, x, e, d, f, y, p, g, q, z, r, s, h, i int32
	var j, A, B, t, u, v, k, C, D, E, l, n int32
	w = m.G0
	c = w - 16
	m.G0 = c
	o = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x&o != 0 {
		n = o
		goto a
	}
	if l2 != 0 {
		goto e
	}
	n = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return n & 1
e:
	e = 0
	d = 1
	f = l2 + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) <= uint32(e) {
		n = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if g == 0 {
		l = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != 3 {
		goto c
	}
	r = q + 16
	s = 8407513
	if r != s {
		goto g
	}
	k = 0
d:
	if k != 0 {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if C == 287 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	m.StepsLeft = b - 1
	Fn5017(m, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 1 {
		l = d
		goto b
	}
h:
	l = 0
b:
	e = e + 1
	d = l
	f = f + 4
	goto f
g:
	h = r
	i = s
	j = 3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[130]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[130]))))
	if u == v {
		h = h + t
		i = i + t
		j = j + -1
		goto j
	}
	k = u - v
	goto d
k:
	k = 0
	goto d
i:
	m.StepsLeft = b
	return 0
}
func Fn5017(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, w, d, x, e, y, z, A, p, B, C, f, g, h int32
	var D, q, i, j, k, r, s, t, u, v, l, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((n+-513)&65535) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if w != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 64 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if y != 64 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z != 6 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if A != 6 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if B != 4 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if C != 1936287860 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != D {
		goto a
	}
	q = 16
	i = 0
	if h == i {
		l = i
		goto c
	}
	j = f + q
	k = g + q
	r = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s != t {
		goto f
	}
	u = 1
	v = r + -1
	if v != 0 {
		j = j + u
		k = k + u
		r = v
		goto e
	}
	l = i
c:
	if l != 0 {
		goto a
	}
d:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(E)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	if n&64 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn449(m, c, 2687, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	goto b
f:
	l = s - t
	goto c
g:
	m.StepsLeft = b
	return
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, p, d, e, q, r, s, f, g, h, t int32
	var u, v, i int32
	if l2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	k = 54
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(d)
	e = l3 + 8
	if d != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn4920(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(g)
	h = l1 + 8
	if g != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4920(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = t
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	m.StepsLeft = b
	return l0
c:
	l = 55
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(c)
	if c != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	n = Fn4920(m, l1+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v
	goto g
}
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, p, q, r, e, f, s, t, u, g, h int32
	var i, v, w, x, j int32
	m.StepsLeft = b - 1
	c = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	n = 54
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(n)
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	f = l2 + 8
	if e != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn4920(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	i = l0 + 8
	if h != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn4920(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	o = 55
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(o)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	p = Fn4920(m, l0+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x
	goto g
}
func Fn5045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, e, q, g, r, s, h, t, u, i, v, j, w, x, c int32
	var y, k, z, A, B, l, n, o, p, C, D int32
	_ = r
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	f = 1
	if uint32(d+-512) < 4 {
		e = f
		goto b
	}
	if uint32(d+-768) < 3 {
		e = f
		goto b
	}
	e = 0
b:
	if e != 0 {
		goto c
	}
	if 1 < uint32((d+-263)&65535) {
		goto a
	}
c:
	q = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	if q < 0 {
		goto a
	}
	g = l1 + 8
	r = 11252420
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	if s == l0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[131]))
	if 1 <= h {
		goto e
	}
	i = 0
f:
	v = 28
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	w = *(*int32)(unsafe.Add(a, uint32(j)+64))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	c = w + x*v
	y = *(*int32)(unsafe.Add(a, uint32(j)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(k)
	if k != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	z = Fn4920(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	l = z
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if n == 263 {
		goto j
	}
	o = 0
k:
	if n == 264 {
		goto l
	}
	p = o
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p | C
	D = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = D + -1
	goto d
a:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	u = *(*int32)(unsafe.Add(a, _consts[133]))
	i = t + u*(h+-1)
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	l = B
	goto i
h:
	m.StepsLeft = b
	return
j:
	o = 2
	goto k
l:
	p = 1
	goto m
}
func Fn5068(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, q, b, r, f, s, e, t, g, h, i int32
	var d, j, k, l, n, u, v, w, o int64
	p = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	if r == p {
	} else {
		f = 0
		d = 0
		*(*int64)(unsafe.Add(a, _consts[135])) = d
		*(*int64)(unsafe.Add(a, _consts[136])) = d
		*(*int64)(unsafe.Add(a, _consts[137])) = 4294967296
		*(*int64)(unsafe.Add(a, _consts[138])) = d
		*(*int64)(unsafe.Add(a, _consts[139])) = d
		*(*int64)(unsafe.Add(a, _consts[140])) = d
		*(*int32)(unsafe.Add(a, _consts[141])) = 1
		*(*int32)(unsafe.Add(a, _consts[142])) = f
		*(*int32)(unsafe.Add(a, _consts[143])) = f
		*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(f)
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	s = m.G0
	e = s - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = c - 1
	g = Fn6949(m, t, 1, e+8)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		k = *(*int64)(unsafe.Add(a, uint32(e)+8))
		l = 1000000000
		n = base.I64_div_u_s(k, l)
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		u = k - n*l
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(u)
		i = h
	} else {
		*(*int32)(unsafe.Add(a, _consts[52])) = g
		i = -1
	}
	m.G0 = e + 16
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	if i != 0 {
		o = 0
	} else {
		o = v*1000000000 + w
	}
	*(*int64)(unsafe.Add(a, _consts[146])) = o
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn5072(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, f, g, n, o, e, p, q, r, c, h, i, s int32
	var t, u, v int32
	_, _, _, _ = l, o, q, t
	j = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if j != 0 {
		goto a
	}
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[137]))
	if d == k {
		goto b
	}
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[134]))
	g = 2
	n = *(*int32)(unsafe.Add(a, uint32(f+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[137])) = int32(uint32(n) >> (uint(g) % 32))
	c = d
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = l0
	if uint32(c) < 524288 {
		i = c
		goto d
	}
	i = c&524287 | 524288
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i<<10 | s&1023 + -1073741824
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = u + 1
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5073(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	m.StepsLeft = b
	return
b:
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	p = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(p) <= uint32(e) {
		goto e
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = e + 1
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	c = e
	h = r
	goto c
f:
	m.StepsLeft = b
	return
}
func Fn5081(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, g, n, o, e, p, q, r, f, s, c, t, h int32
	var i, u, v, w int32
	_, _, _, _ = k, o, r, v
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[137]))
	if d == j {
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[134]))
	g = 2
	n = *(*int32)(unsafe.Add(a, uint32(l+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[137])) = int32(uint32(n) >> (uint(g) % 32))
	c = d
a:
	t = *(*int32)(unsafe.Add(a, _consts[134]))
	h = 2
	*(*int32)(unsafe.Add(a, uint32(t+c<<(uint(h)%32)))) = l0 | h
	if uint32(c) < 524288 {
		i = c
		goto c
	}
	i = c&524287 | 524288
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u&1023 | i<<10
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = w + 1
d:
	m.StepsLeft = b
	return
b:
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	if e != p {
		*(*int32)(unsafe.Add(a, _consts[148])) = e + 1
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn5074(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[148]))
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	if f == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = f + 1
	c = f
	goto a
e:
	m.StepsLeft = b
	return
}
func Fn5090(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, g, l, n, e, o, p, q, f, r, c, s, h int32
	var t, u, v int32
	_, _, _, _ = j, n, q, u
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[137]))
	if d == i {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[134]))
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[137])) = int32(uint32(l) >> (uint(g) % 32))
	c = d
a:
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(s+c<<2))) = l0
	if uint32(c) < 524288 {
		h = c
		goto c
	}
	h = c&524287 | 524288
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t&-1073740801 + h<<10
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = v + 1
d:
	m.StepsLeft = b
	return
b:
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	o = *(*int32)(unsafe.Add(a, _consts[150]))
	if e != o {
		*(*int32)(unsafe.Add(a, _consts[148])) = e + 1
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn5074(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[148]))
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	if f == r {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = f + 1
	c = f
	goto a
e:
	m.StepsLeft = b
	return
}
func Fn5140(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, g, h, d, n, o, p, q, r, s, t, u, v int32
	var w, e, x int32
	var f, y, i float64
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j + -3 {
	case 0:
		goto a
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
l:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 1
k:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	c = x + 8
	goto d
b:
	m.StepsLeft = a
	return e
j:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	e = base.B2i32(w != 0)
	goto b
i:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+20))
	s = *(*int32)(unsafe.Add(b, uint32(r)+72))
	if s == 50 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn5141(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	m.StepsLeft = a
	return t
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a
	return base.B2i32(p != 0)
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if 1 < uint32(h) {
		goto a
	}
	d = 0
	if h == d {
		e = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if n == 48 {
		e = d
		goto b
	}
	goto a
f:
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		i = f
		goto m
	}
	m.StepsLeft = a - 1
	Fn5112(m, 18)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	y = *(*float64)(unsafe.Add(b, uint32(c)))
	i = y
m:
	if base.F64_ne(i, float64(0)) != 0 {
		goto a
	}
	goto l
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return base.B2i32(k != 0)
c:
	m.StepsLeft = a
	return 0
}
func Fn5163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, c, l, d, n, e, o, p, f, q, g, r, s int32
	if l0 == l1 {
		m.StepsLeft = a
		return 0
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h&64 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = i + 1
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if j&64 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + 1
e:
	m.StepsLeft = a - 1
	c = Fn5280(m, l0, l1, 2696, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = n + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5094(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = q + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	if g != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5094(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
f:
	if d&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5072(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
b:
	m.StepsLeft = a
	return c
g:
	if f&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5072(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, d, w, x, y, z, e, f, g, A, n, h, i, j, o int32
	var p, q, r, s, k, t, u, B, C, D, E, c int32
	var F, G float64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != v {
		c = 0
		goto a
	}
	d = 1
	switch l + -1 {
	case 0, 1, 2:
		c = d
		goto a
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
	}
	c = 0
a:
	m.StepsLeft = b
	return c
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b
	return base.B2i32(D == E)
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == u {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn5280(m, t, u, 2697, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	m.StepsLeft = b
	return base.B2i32(B == 0)
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == f {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != A {
		c = 0
		goto a
	}
	n = 16
	h = 0
	if g == h {
		k = h
		goto b
	}
	i = e + n
	j = f + n
	o = g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p != q {
		goto k
	}
	r = 1
	s = o + -1
	if s != 0 {
		i = i + r
		j = j + r
		o = s
		goto j
	}
	k = h
b:
	m.StepsLeft = b
	return base.B2i32(k == 0)
d:
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b
	return base.F64_eq(F, G)
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b
	return base.B2i32(y == z)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b
	return base.B2i32(w == x)
k:
	k = p - q
	goto b
i:
	m.StepsLeft = b
	return 0
}
func Fn5211(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, h, o, p, q, r, s, e, i, j, t, c, f, d int32
	var u, k, v, w, x int32
	var y int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = l<<4 | 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o&128 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn5420(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	i = h + n<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	*(*int64)(unsafe.Add(a, uint32(e))) = -1
	j = e + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t | 20
	c = j
	f = 0
	d = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(u) <= uint32(f) {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	k = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	c = c + 16
	f = f + 1
	d = d + 24
	goto d
b:
	m.StepsLeft = b - 1
	r = Fn5415(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = r
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if w&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, i)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, c, h, o, k, d, i, p, q, e, j, r, s, f, t, l int32
	var n, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = o & 4
	if k == 0 {
		goto e
	}
	d = c
	i = c<<4 | 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+i))))
	if q != 0 {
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
	m.StepsLeft = b
	return 3
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
h:
	m.StepsLeft = b
	return 2
e:
	e = c
	j = c*24 + 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == e {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	if s != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto i
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = t + f*24
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		m.StepsLeft = b
		return 1
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto h
}
func Fn5304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, d, c, v, w, x, y, f, g, h, n, o, z, p, i, e int32
	var j, k, q, A, r, s, t, l int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if u != 0 {
		d = -1073741696
	} else {
		d = -2147483520
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v != 0 {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if w&4 == 0 {
			z = *(*int32)(unsafe.Add(a, uint32(c)+20))
			p = *(*int32)(unsafe.Add(a, uint32(c)+16))
			i = z * 24
			e = d
			j = p
			k = p + 20
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if i == 0 {
					l = e
					break
				}
				q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
				if q == 0 {
					s = e
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(k)))
					if A != 0 {
						r = 8388608
					} else {
						r = 4194304
					}
					s = int32(int64(int32(1024)<<(uint(q)%32))|int64(r)) | e
				}
				t = 24
				i = i + -24
				e = s
				j = j + t
				k = k + t
				continue
				break
			}
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(c)+20))
			y = *(*int32)(unsafe.Add(a, uint32(c)+16))
			f = x << 4
			g = d | 2097152
			h = y
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if f == 0 {
					l = g
					break
				}
				n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
				if n != 0 {
					o = int32(1024) << (uint(n) % 32)
				} else {
					o = 0
				}
				f = f + -16
				g = o | g
				h = h + 16
				continue
				break
			}
		}
	} else {
		l = d | 536870912
	}
	m.StepsLeft = b
	return l
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, c, i, j, k, l, u, v, d, n, e, o, w, x, y int32
	var p, q, f, r, s, z, g, A int32
	var B int64
	_ = u
	h = 0
	t = m.G0
	c = t - 192
	m.G0 = c
	i = -1
	j = h
	k = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		e = j
		o = k
		goto d
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = l
	u = 256
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	d = c + 16
	*(*int32)(unsafe.Add(a, _consts[68])) = d
	n = c + 12
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	e = v
	o = 0
d:
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn5345(m, 1, l1, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = int32(m.ExcTag)
	B = int64(m.ExcVals[0])
	m.ExcPending = 0
	if y == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, _consts[68])) = e
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = 0
	m.StepsLeft = b - 1
	Fn5330(m, 8515407, 418)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	p = int32(B)
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	r = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s == 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z == r {
		goto j
	}
	g = 0
k:
	if g != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6904(m, f, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = g
	j = e
	k = q
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = s
	goto k
}
func Fn5503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, i, j, e, f, g, h, b int32
	c = l0 + -6
	if uint32(c) <= 5 {
		goto b
	}
	e = 1
	f = -2145910768
c:
	if l2&131072 == 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + -2145910784
	return l1 + 4
b:
	d = c << 2
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	e = base.B2i32(j&l3 == 0)
	f = i
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = l1 + 4
	if 11 < uint32(l0) {
		b = g
		goto a
	}
	h = int32(1) << (uint(l0) % 32)
	if h&192 != 0 {
		goto f
	}
	if h&768 != 0 {
		goto g
	}
	if int32(1)<<(uint(l0)%32)&3072 == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 589824
	return l1 + 8
a:
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 458752
	b = l1 + 8
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 196621
	return l1 + 8
}
func Fn5581(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, c, i, n, d, o, e, j, k, p, f, q, g, r, s int32
	var t, u, v, w, x int32
	h = 0
	l = m.G0
	c = l - 64
	m.G0 = c
	i = 11
	m.StepsLeft = a - 1
	n = Fn5535(m, i, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn7235(m, n+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn5535(m, i, d)
	b = m.M
	a = m.StepsLeft
	if o == h {
		goto b
	}
	e = d
c:
	j = 10
	k = 0
	m.StepsLeft = a - 1
	p = Fn5535(m, j, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn7235(m, p+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn5535(m, j, f)
	b = m.M
	a = m.StepsLeft
	if q == k {
		goto d
	}
	g = f
e:
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8507718
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8401308
	m.StepsLeft = a - 1
	Fn754(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8455456
	m.StepsLeft = a - 1
	Fn754(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8455511
	m.StepsLeft = a - 1
	Fn754(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8456786
	*(*int32)(unsafe.Add(b, uint32(c))) = 8401278
	m.StepsLeft = a - 1
	Fn754(m, 2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn682(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = c + 64
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn7238(m, d)
	b = m.M
	a = m.StepsLeft
	e = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn7238(m, f)
	b = m.M
	a = m.StepsLeft
	g = 0
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var i, o, A, U, B, e, C, j, p, D, q, k, r, E, V, W int32
	var F, X, f, G, H, Y, Z, aa, I, s, J, ab, ac, ad, ae, t int32
	var u, c, d, K, g, L, l, v, N, w, n, x, O, af, ag, P int32
	var ah, h, Q, R, ai, aj, ak, S, y, T, al, am, z int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if i == 0 {
		t = l1
		goto a
	}
	o = l0 + 64
	A = o + i
	if 15 < uint32(l2+i) {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, A, l1, l2)
e:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	z = U + l2
b:
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(z)
f:
	m.StepsLeft = a
	return
a:
	u = l1 + l2
	c = u - t
	d = t
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = d + 16
	if uint32(u) < uint32(K) {
		goto h
	}
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 16 {
		goto j
	}
	L = 0
	v = L
	w = L
	l = v
	N = w
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 17 < uint32(l&255) {
		goto l
	}
	n = 0
	x = N
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 48 {
		goto n
	}
	O = l0 + n
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x&255)+uint32(_consts[153]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	P = af ^ ag
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(P)
	n = n + 1
	x = P
	goto m
d:
	B = 16 - i
	if B == 0 {
		goto o
	}
	base.MemoryCopy(m, A, l1, B)
o:
	e = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 16 {
		goto q
	}
	C = 0
	p = C
	q = C
	j = p
	D = q
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 17 < uint32(j&255) {
		goto s
	}
	k = 0
	r = D
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 48 {
		goto u
	}
	E = l0 + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r&255)+uint32(_consts[153]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	F = V ^ W
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(F)
	k = k + 1
	r = F
	goto t
v:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(ae)
	t = l1 - ad + 16
	goto a
q:
	s = l0 + e
	J = int32(*(*uint8)(unsafe.Add(b, uint32(o+e))))
	*(*uint8)(unsafe.Add(b, uint32(s+16))) = uint8(J)
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ac = J ^ ab
	*(*uint8)(unsafe.Add(b, uint32(s+32))) = uint8(ac)
	e = e + 1
	goto p
s:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	f = 0
	G = X
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 16 {
		goto v
	}
	H = l0 + 48 + f
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(o+f))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z^G&255)+uint32(_consts[153]))))
	I = Y ^ aa
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(I)
	f = f + 1
	G = I
	goto w
u:
	p = j + 1
	q = r + j
	j = p
	D = q
	goto r
h:
	if uint32(u) <= uint32(d) {
		goto f
	}
	if c == 0 {
		z = c
		goto b
	}
	base.MemoryCopy(m, l0+64, d, c)
	z = c
	goto b
c:
	c = c + -16
	d = K
	goto g
j:
	y = l0 + g
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d+g))))
	*(*uint8)(unsafe.Add(b, uint32(y+16))) = uint8(T)
	al = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	am = T ^ al
	*(*uint8)(unsafe.Add(b, uint32(y+32))) = uint8(am)
	g = g + 1
	goto i
l:
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	h = 0
	Q = ah
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 16 {
		goto c
	}
	R = l0 + 48 + h
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(d+h))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj^Q&255)+uint32(_consts[153]))))
	S = ai ^ ak
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	h = h + 1
	Q = S
	goto x
n:
	v = l + 1
	w = x + l
	l = v
	N = w
	goto k
	goto c
}
func Fn5649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, c, q, d, f, l, g, h, j, r, s, e, t, n, o int32
	var i, p, u, k, B, v, w, x, y int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if z != 0 {
		y = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	c = int32(uint32(A) >> 3)
	q = 0
	d = l1
	f = q
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(f) {
		y = q
		goto b
	}
	l = l2 - f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if g != 0 {
		goto c
	}
	if uint32(l) < uint32(c) {
		goto c
	}
	h = d
	j = 0 - f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2+j) < uint32(c) {
		goto e
	}
	r = int32(uint32(c) >> 3)
	m.StepsLeft = a - 1
	Fn5641(m, l0, h, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, l0, r, h+c&-8, 0, c&7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5646(m, l0, 24)
	b = m.M
	a = m.StepsLeft
	h = h + c
	j = j - c
	goto d
b:
	m.StepsLeft = a
	return y
c:
	s = c - g
	if uint32(l) < uint32(s) {
		goto f
	}
	e = s
g:
	if g != 0 {
		goto h
	}
	t = int32(uint32(e) >> 3)
	m.StepsLeft = a - 1
	Fn5641(m, l0, d, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, l0, t, d+e&-8, 0, e&7)
	b = m.M
	a = m.StepsLeft
i:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	v = B + e
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = v
	w = d + e
	x = e + f
	if v != c {
		d = w
		f = x
		goto a
	}
	m.StepsLeft = a - 1
	Fn5646(m, l0, 24)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
	d = w
	f = x
	goto a
e:
	d = h
	f = 0 - j
	goto a
f:
	e = l
	goto g
h:
	n = d
	o = int32(uint32(g) >> 3)
	i = e
	p = g & 7
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto i
	}
	u = 8 - p
	if uint32(u) < uint32(i) {
		goto k
	}
	k = i
l:
	m.StepsLeft = a - 1
	Fn5640(m, l0, o, n, p, k)
	b = m.M
	a = m.StepsLeft
	n = n + k
	o = o + 1
	i = i - k
	p = 0
	goto j
k:
	k = u
	goto l
}
func Fn5776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, n, c, d, e, G, f, g, H, h, v, w, I, J, o, p int32
	var i, j, x, y, q, r, K, s, t, k, l, z, A, u int32
	var L, B, N, O, C, P, D, Q, R, E int64
	F = m.G0
	n = 64
	c = F - n
	m.G0 = c
	base.MemoryCopy(m, l0, l1, n)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+512))
	if uint32(d) < uint32(n) {
		r = 64 - d
		if r == 0 {
		} else {
			base.MemoryCopy(m, c, l1+d+448, r)
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, c+r, l1+256, d)
		}
		K = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		s = c
		t = l2 + K + -7
		k = 0
		l = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if k == 8 {
				break
			}
			z = 1
			A = l0 + (k^z)<<3
			P = *(*int64)(unsafe.Add(a, uint32(A)))
			D = *(*int64)(unsafe.Add(a, uint32(s)))
			*(*int64)(unsafe.Add(a, uint32(A))) = P + D
			Q = *(*int64)(unsafe.Add(a, uint32(l)))
			R = *(*int64)(unsafe.Add(a, uint32(t)))
			E = D ^ R
			*(*int64)(unsafe.Add(a, uint32(l))) = Q + E&4294967295*int64(uint64(E)>>32)
			u = 8
			s = s + u
			t = t + u
			k = k + z
			l = l + u
			continue
			break
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+520))
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		G = *(*int32)(unsafe.Add(a, uint32(l1)+536))
		f = l1 + 256
		g = int32(uint32(d+-1) >> 6)
		H = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		h = G - e
		if uint32(g) < uint32(h) {
			m.StepsLeft = b - 1
			Fn5790(m, l0, f, l2+e<<3, g)
			a = m.M
			b = m.StepsLeft
			w = e + g
		} else {
			m.StepsLeft = b - 1
			Fn5790(m, l0, f, l2+e<<3, h)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn5791(m, l0, l2+H)
			a = m.M
			b = m.StepsLeft
			v = g - h
			m.StepsLeft = b - 1
			Fn5790(m, l0, f+h<<6, l2, v)
			a = m.M
			b = m.StepsLeft
			w = v
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		I = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		o = f + I + -64
		p = l2 + J + -7
		i = 0
		j = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if i == 8 {
				break
			}
			x = 1
			y = l0 + (i^x)<<3
			L = *(*int64)(unsafe.Add(a, uint32(y)))
			B = *(*int64)(unsafe.Add(a, uint32(o)))
			*(*int64)(unsafe.Add(a, uint32(y))) = L + B
			N = *(*int64)(unsafe.Add(a, uint32(j)))
			O = *(*int64)(unsafe.Add(a, uint32(p)))
			C = B ^ O
			*(*int64)(unsafe.Add(a, uint32(j))) = N + C&4294967295*int64(uint64(C)>>32)
			q = 8
			o = o + q
			p = p + q
			i = i + x
			j = j + q
			continue
			break
		}
	}
	m.G0 = c + 64
	m.StepsLeft = b
	return
}
func Fn5797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, o, p, c, q, r, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 127
	d = 128 - f
	if uint32(d) <= uint32(l2) {
		goto b
	}
	g = 0
	k = f
c:
	l = l2 - g
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+k+40, l1+g, l)
d:
	m.StepsLeft = a
	return
b:
	j = l0 + 40
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, j+f, l1, d)
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c+127) < uint32(l2) {
		goto g
	}
	g = c
	k = 0
	goto c
a:
	m.StepsLeft = a
	return
g:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l1+c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = c + 128
	goto f
}
func Fn5855(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, f, C, D, E, F, G, H, c, I, i, J, j, K, p, k int32
	var L, l, d, q, r, s, t, n, u, v, w, o, x, y, N, g int32
	var e, h, O, z, A, P, Q, R, S int32
	_ = R
	B = m.G0
	f = B - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	F = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	H = *(*int32)(unsafe.Add(a, uint32(E+-16)))
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = b - 1
	h = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	z = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	A = h + 16
	if e == z {
		goto h
	}
	base.MemoryCopy(m, A, c, e)
h:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(A+e))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	R = Fn5232(m, Q, 8448854, 4, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return
b:
	e = g - c
	goto g
a:
	q = d + -5
	r = d + -4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	t = q + s
	n = r + s
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = n
		goto i
	}
	w = t
	o = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = w + x
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N != 0 {
		w = y
		o = o + x
		goto j
	}
	g = y
	goto b
f:
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	p = 3
	k = c + p
	if k&p == 0 {
		d = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		g = k
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	d = l
	goto a
}
func Fn5863(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, L, N, O, P, h, Q, i, R, r, j, S, k, f, s int32
	var t, u, v, l, w, x, y, n, z, A, T, g, d, B, C, U int32
	var D, V, E, W, e, o, F, p, X, q, Y, G, Z, H, I, J int32
	var aa int32
	_ = N
	K = m.G0
	c = K - 1088
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	N = Fn167(m, l1, L, 46, 101, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if c&3 == 0 {
		f = c
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if P != 0 {
		goto e
	}
	d = c - c
f:
	if l2&1024 == 0 {
		e = d
		goto c
	}
	B = 46
	m.StepsLeft = b - 1
	C = Fn7212(m, c, B)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U == B {
		goto g
	}
	D = 0
h:
	if D != 0 {
		e = d
		goto c
	}
	if 1074 < uint32(d) {
		e = d
		goto c
	}
	V = 12334
	*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(V)
	E = d + 2
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(W)
	e = E
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		q = e
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = F + e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(X) {
		H = p
		I = o
		J = F
		goto j
	}
	q = p
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, q)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = q
	I = G
	J = Z
j:
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, I+J+16, c, e)
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = H
	m.G0 = c + 1088
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
b:
	d = g - c
	goto f
a:
	s = f + -5
	t = f + -4
l:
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
		goto l
	}
	y = v
	n = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T != 0 {
		y = A
		n = n + z
		goto m
	}
	g = A
	goto b
e:
	h = c + 1
	if h&3 == 0 {
		f = h
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q == 0 {
		g = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		f = i
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if R == 0 {
		g = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		f = j
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if S == 0 {
		g = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		g = k
		goto b
	}
	f = k
	goto a
g:
	D = C
	goto h
}
func Fn5917(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, s, f, t, u, g, v, h, w int32
	var x, i, j, k, l, y int32
	n = m.G0
	c = n - 16
	m.G0 = c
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
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d+-16)))
	if q != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	if r == s {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+-24))))
	if u == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+12, c+8, c+4, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		l = j
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k == 0 {
		goto a
	}
	l = k
f:
	m.StepsLeft = b - 1
	Fn5906(m, l, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5927(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, f, k, l, g, n, o, c, p, q, d, r, s int32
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
		goto d
	}
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if e != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	if k == l {
		goto a
	}
f:
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch o + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn5942(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, k, p, H, I, q, J, K, r, c, L, h, N, i int32
	var O, s, j, P, l, d, t, u, v, w, n, x, y, z, o, A int32
	var B, Q, f, e, g, R, C, D, S int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	m.StepsLeft = b
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(G+-16)))
	if k != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+16))
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	if H == I {
		goto d
	}
g:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if r == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L != 0 {
		goto i
	}
	e = c - c
j:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = g + 16
	if e == C {
		goto k
	}
	base.MemoryCopy(m, D, c, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(S)
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	e = f - c
	goto j
a:
	t = d + -5
	u = d + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto l
	}
	z = w
	o = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q != 0 {
		z = B
		o = o + A
		goto m
	}
	f = B
	goto b
i:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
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
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, c, f, p, g, d, h, q, r, i, j, s, e, t int32
	var u, k int32
	_ = n
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	n = Fn3473(m, l3, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c+-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+-12))) = l0
	if l2 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		p = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(c+-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c+-32))) = f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	h = 6
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		i = h
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
		i = 262
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		k = h
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
		k = 262
	}
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = k
	m.StepsLeft = b
	return
}
func Fn6021(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, f, d, g, n, o, h, p, e, q, r, s, i int32
	var t, u, v, w, x, y int32
	_ = v
	j = m.G0
	c = j - 16
	m.G0 = c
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
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	if d != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	if n == o {
		goto a
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + i
	*(*int32)(unsafe.Add(a, uint32(c))) = r + i
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	v = Fn3405(m, u, t, 8482953, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn5949(m, x, e, 0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, g, n, o, h, p, q, r, s, i, e, f, t int32
	var u, v, d, w, x, y, z int32
	_ = y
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
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l+-16)))
	if c != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	if n == o {
		goto b
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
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
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	r = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	i = 0
	e = i
	f = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(t) <= uint32(e) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+284))
	v = *(*int32)(unsafe.Add(a, uint32(u+f)))
	d = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
g:
	m.StepsLeft = b - 1
	y = Fn3492(m, l1, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = e + 1
	f = f + 4
	goto f
}
func Fn6102(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, g, n, o, h, p, q, r, s, i, e, f, t int32
	var u, d, v, w, x, y int32
	_ = x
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
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l+-16)))
	if c != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	if n == o {
		goto b
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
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
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	r = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	i = 0
	e = i
	f = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(t) <= uint32(e) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+288))
	d = *(*int32)(unsafe.Add(a, uint32(u+f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
g:
	m.StepsLeft = b - 1
	x = Fn3492(m, l1, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = e + 1
	f = f + 8
	goto f
}
func Fn6109(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, k, p, H, I, q, J, K, r, c, L, h, N, i int32
	var O, s, j, P, l, d, t, u, v, w, n, x, y, z, o, A int32
	var B, Q, f, e, g, R, C, D, S int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(G+-16)))
	if k != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+16))
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	if H == I {
		goto d
	}
h:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+320))
	if r == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L != 0 {
		goto i
	}
	e = c - c
j:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = g + 16
	if e == C {
		goto k
	}
	base.MemoryCopy(m, D, c, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(S)
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	e = f - c
	goto j
a:
	t = d + -5
	u = d + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto l
	}
	z = w
	o = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q != 0 {
		z = B
		o = o + A
		goto m
	}
	f = B
	goto b
i:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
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
func Fn6111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, k, e, w, f, l, n, x int32
	var g, c, d, y, o, p, z, A int32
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
		goto a
	}
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s+-16)))
	if h != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	if i == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	if t == u {
		goto b
	}
f:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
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
e:
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto h
	}
	g = 0
i:
	if g == 0 {
		goto j
	}
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c == o {
		goto k
	}
	base.MemoryCopy(m, p, e, c)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(z)
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
c:
	g = n
	goto i
h:
	l = f + -1
	n = l + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != 92 {
		f = l
		goto g
	}
	goto c
	goto c
}
func Fn6118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, l, n, g, o, h, c, p, q, d, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k+-16)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[155]))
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
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn6177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, c, J, h, K, i, L, r int32
	var j, N, k, d, s, t, u, v, l, w, x, y, n, z, A, O int32
	var f, e, g, P, B, C, Q, R int32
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[155]))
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
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c == 0 {
		goto h
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto i
	}
	e = c - c
j:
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
		goto k
	}
	base.MemoryCopy(m, C, c, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Q)
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto d
b:
	e = f - c
	goto j
a:
	s = d + -5
	t = d + -4
l:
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
		goto l
	}
	y = v
	n = l
m:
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
		goto m
	}
	f = A
	goto b
i:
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
func Fn6178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, c, J, h, K, i, L, r int32
	var j, N, k, d, s, t, u, v, l, w, x, y, n, z, A, O int32
	var f, e, g, P, B, C, Q, R int32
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[155]))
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
	c = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if c == 0 {
		goto h
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto i
	}
	e = c - c
j:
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
		goto k
	}
	base.MemoryCopy(m, C, c, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Q)
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto d
b:
	e = f - c
	goto j
a:
	s = d + -5
	t = d + -4
l:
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
		goto l
	}
	y = v
	n = l
m:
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
		goto m
	}
	f = A
	goto b
i:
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
func Fn6179(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, c, J, h, K, i, L, r int32
	var j, N, k, d, s, t, u, v, l, w, x, y, n, z, A, O int32
	var f, e, g, P, B, C, Q, R int32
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[155]))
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
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c == 0 {
		goto h
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto i
	}
	e = c - c
j:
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
		goto k
	}
	base.MemoryCopy(m, C, c, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Q)
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto d
b:
	e = f - c
	goto j
a:
	s = d + -5
	t = d + -4
l:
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
		goto l
	}
	y = v
	n = l
m:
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
		goto m
	}
	f = A
	goto b
i:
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
func Fn6180(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, o, p, G, H, q, I, c, J, h, K, i, L, r int32
	var j, N, k, d, s, t, u, v, l, w, x, y, n, z, A, O int32
	var f, e, g, P, B, C, Q, R int32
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[155]))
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
	c = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c == 0 {
		goto h
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto i
	}
	e = c - c
j:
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
		goto k
	}
	base.MemoryCopy(m, C, c, e)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Q)
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto d
b:
	e = f - c
	goto j
a:
	s = d + -5
	t = d + -4
l:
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
		goto l
	}
	y = v
	n = l
m:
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
		goto m
	}
	f = A
	goto b
i:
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
func Fn6198(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, f, g, n, o, h, p, e, d, q int32
	var r int64
	i = m.G0
	c = i - 16
	m.G0 = c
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
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l+-16)))
	if f != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	if n == o {
		goto a
	}
f:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(f)+304))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	switch e + -13 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 5:
		d = 12
		goto b
	}
	d = int32(1) << (uint(e) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn5966(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
h:
	d = 1022
	goto b
g:
	d = 2097152
	goto b
}
func Fn6202(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, f, n, o, g, p, q, r, s, t, u, e, d int32
	var v, h, i, w, x int32
	_ = s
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
		goto b
	}
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l+-16)))
	if c != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	if n == o {
		goto a
	}
e:
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 11 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	s = Fn4814(m, c, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	if u != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+48))
	v = *(*int32)(unsafe.Add(a, uint32(e)+52))
	h = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if h&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&128 == 0 {
		goto g
	}
	if i&15 != 8 {
		goto h
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn5099(m, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, k, e, w, f, l, n, x int32
	var g, c, d, y, o, p, z, A int32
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
		goto a
	}
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s+-16)))
	if h != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	if i == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	if t == u {
		goto b
	}
f:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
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
e:
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto h
	}
	g = 0
i:
	if g == 0 {
		goto j
	}
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c == o {
		goto k
	}
	base.MemoryCopy(m, p, e, c)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(z)
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
c:
	g = n
	goto i
h:
	l = f + -1
	n = l + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != 92 {
		f = l
		goto g
	}
	goto c
	goto c
}
func Fn6287(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, c, B, C, D, r, s, E, F, t, G, j, d, k, H int32
	var u, f, l, I, J, g, n, K, L, h, v, e, w, x, N, y int32
	var o, O, P, z, Q, A, p int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = i + -64
	m.StepsLeft = b - 1
	c = Fn6236(m, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
f:
	r = i + -44
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		t = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn6250(m, c, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	t = F
g:
	G = *(*int32)(unsafe.Add(a, _consts[157]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(G+t*12+4)))
	if uint32(d) < uint32(j) {
		goto h
	}
	k = d
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = H & 4
	if u == 0 {
		goto j
	}
	f = d
	l = d<<4 | 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == f {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+l))))
	if J != 0 {
		h = f
		goto d
	}
	f = f + 1
	l = l + 16
	goto k
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 12 {
		y = e
		o = w
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	y = x
	o = N
m:
	if o&255 != 10 {
		z = o
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	z = P
n:
	switch z&255 + -7 {
	case 0:
		p = 3
		goto e
	case 1:
		goto o
	default:
	}
	p = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b
	return
b:
	if e != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	k = j
	goto i
a:
	e = 0
	goto b
d:
	if uint32(j) <= uint32(h) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == 0 {
		goto p
	}
	e = v + h<<4
	goto b
j:
	g = d
	n = d*24 + 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == g {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+n))))
	if L != 0 {
		h = g
		goto d
	}
	g = g + 1
	n = n + 24
	goto q
p:
	e = v + h*24
	goto b
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+-40))))
	if Q&4 != 0 {
		goto r
	}
	A = 3
s:
	p = A
	goto e
r:
	A = 2
	goto s
}
func Fn6355(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, l, n, o, c, f, p, g, q, r, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o&-2 != 2 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0+88)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6401(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, c, k, f, l, n, o, p, q, r, s, t, e int32
	var u, g, v int32
	_ = s
	h = m.G0
	d = h - 16
	m.G0 = d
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
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if k != -1 {
		goto d
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8507004, f)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+-39))))
	if n&1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 16
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	s = Fn3405(m, r, q, 8559127, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	u = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	g = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	goto a
}
func Fn6438(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, g, a, h, d, i, j, k, l, n, o, p, q, r int32
	var e int64
	f = 0
	g = m.G0
	a = g - 112
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 24 | 4
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	d = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	i = *(*int32)(unsafe.Add(b, _consts[159]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	m.StepsLeft = c - 1
	j = Fn3462(m, h, 8568277, a)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3458(m, d)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 112
	m.StepsLeft = c
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	o = Fn6432(m, n, 3322, a+24)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3458(m, d)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	r = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn6443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, p, C, D, q, E, F, r, G, s, h, H, I, t int32
	var u, J, K, i, j, L, v, k, w, d, e, N, x, O, P, y int32
	var l, z, n, o, A, Q, R, S, T, U, V, f int32
	_ = J
	B = m.G0
	c = B - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(g+-88)))
	if p != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 16
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8391466, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = q
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	F = *(*int32)(unsafe.Add(a, uint32(g+-84)))
	m.StepsLeft = b - 1
	r = Fn3158(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if r != 0 {
		f = r
		goto a
	}
	s = 40
	h = p + F*s
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	t = I + s
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		i = u
		goto g
	}
	m.StepsLeft = b - 1
	J = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = K
g:
	j = *(*int32)(unsafe.Add(a, uint32(t)+16))
	L = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j+(L|i)<<2)))
	if v == -1 {
		goto d
	}
	k = j + v
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == l1 {
		n = k
		goto e
	}
	d = k
	e = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N != i {
		goto b
	}
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != O {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn7207(m, e+16, l1+16, x)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		n = d
		goto e
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == -1 {
		goto d
	}
	l = j + y
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != l1 {
		d = l
		e = z
		goto h
	}
	n = l
e:
	o = n
i:
	if o != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		f = S
		goto a
	}
c:
	m.StepsLeft = b
	return 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	f = U
	goto a
d:
	o = 0
	goto i
}
func Fn6458(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, t, j, u, k, h, i, o, v, w, l, n, p, c, f int32
	var x, q, r, y, d, z, A, g int32
	s = m.G0
	e = s - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 9205972 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	h = e + 12
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i == k {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if o == 0 {
		goto d
	}
	if h == 0 {
		n = o
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	w = *(*int32)(unsafe.Add(a, uint32(i)+56))
	p = w
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = f + 16
	if c == q {
		goto g
	}
	base.MemoryCopy(m, r, p, c)
g:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(r+c))) = uint8(y)
	g = f
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto h
	}
	g = 0
	goto a
c:
	p = n
	goto e
d:
	l = 0
	if h == l {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = l
	goto c
f:
	m.StepsLeft = b
	return 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		g = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	g = d
	goto a
}
func Fn6466(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, n, f, o, p, q, r, g, s, t, u, v, e, h int32
	var d, i, w, j, x int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[160])))
	if n != 0 {
		goto e
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8499515, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[161])))
	q = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[162]))) = q + 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6463(m, c+-4168)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if p&4096 == 0 {
		goto g
	}
	g = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[163]))))
	if s != 46 {
		e = g
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[164]))))
	if t != 0 {
		goto h
	}
	h = 1
i:
	if h != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[165])))
	if d == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	j = w + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto a
	}
	if i&128 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
a:
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[165]))) = 0
j:
	m.StepsLeft = a
	return
c:
	h = e
	goto i
h:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[164]))))
	if u != 46 {
		e = g
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[166]))))
	e = base.B2i32(v == 0)
	goto c
k:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6480(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, d, E, j, F, k, G, l, H, n, e, q, r int32
	var s, t, o, u, v, w, p, x, y, I, g, f, h, J, z, A int32
	var K, L, N, i, O, P int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	if D&3840 != 256 {
		goto f
	}
	d = c + -4104
	if d&3 == 0 {
		e = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))))
	if E != 0 {
		goto g
	}
	f = d - d
h:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	z = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	A = h + 16
	if f == z {
		goto i
	}
	base.MemoryCopy(m, A, d, f)
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(K)
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	L = Fn6479(m, c+-4168)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == -1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if O&64 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
b:
	f = g - d
	goto h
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I != 0 {
		w = y
		p = p + x
		goto l
	}
	g = y
	goto b
g:
	j = c + -4103
	if j&3 == 0 {
		e = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))))
	if F == 0 {
		g = j
		goto b
	}
	k = c + -4102
	if k&3 == 0 {
		e = k
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	if G == 0 {
		g = k
		goto b
	}
	l = c + -4101
	if l&3 == 0 {
		e = l
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	if H == 0 {
		g = l
		goto b
	}
	n = c + -4100
	if n&3 != 0 {
		g = n
		goto b
	}
	e = n
	goto a
d:
	m.StepsLeft = b
	return
j:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto d
}
func Fn6519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, E, c, q, F, G, e, H, j, I, k, J, l, K int32
	var n, f, r, s, t, u, o, v, w, x, p, y, z, L, h, g int32
	var i, N, A, B, O int32
	C = m.G0
	d = C - 16
	m.G0 = d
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
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + -4104
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 16
	m.StepsLeft = b - 1
	F = Fn5314(m, 0, 8426969, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = F
		goto d
	}
c:
	m.StepsLeft = b
	return
f:
	e = c + -4104
	if e&3 == 0 {
		f = e
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))))
	if H != 0 {
		goto g
	}
	g = e - e
h:
	m.StepsLeft = b - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	A = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	B = i + 16
	if g == A {
		goto i
	}
	base.MemoryCopy(m, B, e, g)
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(O)
	goto d
b:
	g = h - e
	goto h
a:
	r = f + -5
	s = f + -4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	o = s + t
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = o
		goto j
	}
	x = u
	p = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if L != 0 {
		x = z
		p = p + y
		goto k
	}
	h = z
	goto b
g:
	j = c + -4103
	if j&3 == 0 {
		f = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))))
	if I == 0 {
		h = j
		goto b
	}
	k = c + -4102
	if k&3 == 0 {
		f = k
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	if J == 0 {
		h = k
		goto b
	}
	l = c + -4101
	if l&3 == 0 {
		f = l
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	if K == 0 {
		h = l
		goto b
	}
	n = c + -4100
	if n&3 != 0 {
		h = n
		goto b
	}
	f = n
	goto a
}
func Fn6551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, n, e, o, f, p, g, q, r, s int32
	var t, u, v int32
	_, _, _ = q, s, u
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4060))))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4059))))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	f = *(*int32)(unsafe.Add(a, uint32(d+-4056)))
	if f == -1 {
		g = e
		goto d
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(p)
	g = f
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(g)
	m.StepsLeft = b - 1
	q = Fn3493(m, l1, c+14)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn3493(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn3493(m, l1, c+10)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn6558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, d, j, k, l, n, f, o, g, p, q, r, h, s int32
	var t, u, v, w, x int32
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	m.StepsLeft = b - 1
	k = Fn3462(m, j, 8558111, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	if n != 0 {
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
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	p = Fn6548(m, d+-4168, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	h = 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	v = Fn1118(m, r+h, s+h, t, u, 0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3413(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6562(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, l, e, f, n, o, p, g, q, r, s, t int32
	var u, v, w, x, y, z, A, h int32
	_ = v
	i = m.G0
	c = i - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	k = Fn3462(m, j, 8466404, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[160])))
	if e != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8499515, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if -1 < o {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	g = 0
	m.StepsLeft = a - 1
	q = Fn2933(m, e, 10, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(b, uint32(c))) = s + 16
	t = 0
	u = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	v = Fn3405(m, u, t, 8433130, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[160])))
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	z = Fn2946(m, x, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto b
f:
	h = 2
	goto g
}
func Fn6587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, g, t, u, v, h, i, w, x, f, j, k, y, l int32
	var n, o, z, A, B, C, p, d, D, E, F, q, G, e int32
	_ = u
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	g = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = c - 1
	u = Fn349(m, l1+64, t, l1+56, 8470087, 7, b+16, 1, b+32, g)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if h == 6 {
		goto f
	}
	i = -1
	if h == 0 {
		e = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = b + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if j != 10 {
		l = f
		n = j
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = y
g:
	o = n & 255
	switch o {
	case 0:
		p = 8464064
		goto d
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = c - 1
	C = Fn3416(m, o)
	a = m.M
	c = m.StepsLeft
	d = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 16
	m.StepsLeft = c - 1
	Fn5353(m, 8506429, b)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+16)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = i
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	e = q
	goto b
a:
	m.StepsLeft = c
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	e = g
	goto b
d:
	d = p
	goto c
i:
	p = 8477836
	goto d
h:
	d = 8481809
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = B + 16
	goto c
}
func Fn6596(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, d, Z, j, aa, ab, ac, R, i, ad, S, c, k, l, ae, n int32
	var A, af, ag, o, B, ah, ai, p, C, e, D, aj, T, q, E, ak int32
	var al, r, F, am, an, s, U, t, ao, ap, aq, ar, f, g, G, as int32
	var V, u, H, at, au, v, I, av, aw, h, J, K, W, ax, ay, L int32
	var N, X, az, aA, O, w, aB, x, P, aC, aD, y, Q, aE, aF, z int32
	var aG int32
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(b, _consts[171]))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 12
	m.StepsLeft = a - 1
	ab = Fn3462(m, Z, 8526769, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	if ab == -1 {
		goto g
	}
	R = -64
	i = j + R
	ad = *(*int32)(unsafe.Add(b, uint32(d)+12))
	S = *(*int32)(unsafe.Add(b, uint32(ad)))
	c = S + R
	k = S + -32
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ae&4 == 0 {
		goto n
	}
	n = 0
	A = 8
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == n {
		p = l
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af+A))))
	if ag == 0 {
		goto p
	}
	p = n
a:
	*(*int32)(unsafe.Add(b, uint32(k))) = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(e) < uint32(C) {
		goto q
	}
	D = e
r:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	T = aj & 4
	if T == 0 {
		goto s
	}
	q = e
	E = e<<4 | 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == q {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)+16))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak+E))))
	if al != 0 {
		s = q
		goto i
	}
	q = q + 1
	E = E + 16
	goto t
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
n:
	o = 0
	B = 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == o {
		p = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+B))))
	if ai == 0 {
		goto v
	}
	p = o
	goto a
p:
	n = n + 1
	A = A + 16
	goto o
v:
	o = o + 1
	B = B + 24
	goto u
w:
	w = *(*int32)(unsafe.Add(b, uint32(i)+20))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if aB&4 == 0 {
		goto x
	}
	x = 0
	P = 8
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == x {
		z = w
		goto c
	}
	aC = *(*int32)(unsafe.Add(b, uint32(i)+16))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC+P))))
	if aD == 0 {
		goto z
	}
	z = x
c:
	*(*int32)(unsafe.Add(b, uint32(j+-16))) = z
	*(*int32)(unsafe.Add(b, uint32(j+-20))) = 0
	aG = *(*int32)(unsafe.Add(b, uint32(j+-40)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = aG
	goto g
d:
	if t == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(b, uint32(t)))
	ap = *(*int32)(unsafe.Add(b, uint32(ao)))
	m.StepsLeft = a - 1
	aq = Fn6591(m, i, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	if aq != -1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(g) < uint32(f) {
		goto A
	}
	G = g
B:
	as = *(*int32)(unsafe.Add(b, uint32(c)+8))
	V = as & 4
	if V == 0 {
		goto C
	}
	u = g
	H = g<<4 | 8
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == u {
		goto e
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+H))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	H = H + 16
	goto D
q:
	D = C
	goto r
b:
	t = 0
	goto d
i:
	if uint32(C) <= uint32(s) {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if T == 0 {
		goto E
	}
	t = U + s<<4
	goto d
s:
	r = e
	F = e*24 + 8
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == r {
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+F))))
	if an != 0 {
		s = r
		goto i
	}
	r = r + 1
	F = F + 24
	goto F
E:
	t = U + s*24
	goto d
k:
	goto h
A:
	G = f
	goto B
e:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto e
	}
	if V == 0 {
		goto G
	}
	J = h
	K = h<<4 + 24
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f+-1 == J {
		goto l
	}
	W = J + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+K))))
	if ay == 0 {
		J = W
		K = K + 16
		goto H
	}
	O = W
m:
	*(*int32)(unsafe.Add(b, uint32(k))) = O
	goto k
C:
	v = g
	I = g*24 + 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == v {
		goto e
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+I))))
	if aw != 0 {
		h = v
		goto j
	}
	v = v + 1
	I = I + 24
	goto I
l:
	O = f
	goto m
G:
	L = h
	N = h*24 + 32
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f+-1 == L {
		goto l
	}
	X = L + 1
	az = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(az+N))))
	if aA == 0 {
		L = X
		N = N + 24
		goto J
	}
	O = X
	goto m
x:
	y = 0
	Q = 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == y {
		z = w
		goto c
	}
	aE = *(*int32)(unsafe.Add(b, uint32(i)+16))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE+Q))))
	if aF == 0 {
		goto L
	}
	z = y
	goto c
z:
	x = x + 1
	P = P + 16
	goto y
L:
	y = y + 1
	Q = Q + 24
	goto K
}
func Fn6606(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, r, w, x, y, e, k, d, l, z, s, g, n, A, B int32
	var h, o, C, D, i, t, j, f, E, p, u, F, q, G, H int32
	var I int64
	v = m.G0
	c = v - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	x = Fn3462(m, w, 8389030, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x == -1 {
		goto a
	}
	e = r + -64
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = *(*int32)(unsafe.Add(a, uint32(r+-16)))
	if uint32(d) < uint32(k) {
		goto f
	}
	l = d
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = z & 4
	if s == 0 {
		goto h
	}
	g = d
	n = d<<4 | 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == g {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+n))))
	if B != 0 {
		i = g
		goto e
	}
	g = g + 1
	n = n + 16
	goto i
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(p)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	if u&65280 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
k:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	goto a
c:
	if j != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
f:
	l = k
	goto g
b:
	j = 0
	goto c
e:
	if uint32(k) <= uint32(i) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s == 0 {
		goto l
	}
	j = t + i<<4
	goto c
h:
	h = d
	o = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == h {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+o))))
	if D != 0 {
		i = h
		goto e
	}
	h = h + 1
	o = o + 24
	goto m
l:
	j = t + i*24
	goto c
}
func Fn6635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, c, z, d, A, B, C, j, D, k, E, l, n int32
	var e, F, G, f, o, H, I, J, p, h, q, r, s, K, i, t int32
	var L, g, N, u int32
	var O int64
	_ = I
	if l1 == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-12))))
	if w&1 == 0 {
		goto f
	}
a:
	m.StepsLeft = b - 1
	x = Fn3142(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	m.StepsLeft = b
	return x
f:
	c = l0 + -64
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(d) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = C + d<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 0 {
		f = j
		goto c
	}
b:
	f = 0
c:
	if f != 0 {
		goto i
	}
	if l2 == 3 {
		u = 11252440
		goto d
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	I = Fn3405(m, H, o, 8496615, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = b
		return 0
	}
g:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return u
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = p + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q&65280 == 0 {
		g = h
		goto e
	}
	if q&255 != 10 {
		i = h
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if K == 0 {
		g = s
		goto e
	}
	i = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	g = i
e:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	u = l3
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (E|d)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto b
	}
	e = k + n
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F != d {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G == 0 {
		f = e
		goto c
	}
l:
	l = e + 12
	goto k
}
func Fn6643(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, d, n, o, p, q, e, f, b, r, i, j, g, s, k, t int32
	var u, h, v int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	o = Fn3462(m, n, 8389030, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(q+-40)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	b = Fn5390(m)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if k&65280 == i {
		h = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	h = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v + 1
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	goto e
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, f, r, e, s int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	if l3&2 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + -1
	if l3&1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6645(m, l2, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = q + -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	if f != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s + 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l3&1 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6647(m, l2, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
	goto b
}
func Fn6679(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, g, h, d, p, q, r, s, t, c, i, u, v, j int32
	var w, x, k, f, y, l, z, A int32
	n = m.G0
	e = n - 16
	m.G0 = e
	m.StepsLeft = a - 1
	Fn3219(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = l0 + -40
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		goto b
	}
	d = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if p < 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6645(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(b, uint32(g)))
		d = s
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	k = l0 + -36
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)+20))
	l = y + -1
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = l
	if l != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn5416(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	c = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn5095(m, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = v + -1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	if j != 0 {
		c = i
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
	goto d
g:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6692(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, p, q, r, j, s, t, u, v, w, x, d, g, e, k int32
	var y, l, z, h, A, i, n, B, o, C int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn3115(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	j = f + -16
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn6689(m, j, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = w
	g = x
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	k = d + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y == 0 {
		o = e
		goto f
	}
	l = 4
	z = *(*int32)(unsafe.Add(a, uint32(d+l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	i = A + e<<(uint(l)%32)
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if n&65280 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
g:
	o = e + 1
f:
	d = d + (v<<1&8 ^ 24)
	g = g + -1
	e = o
	goto d
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5254(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6792(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, d, w, x, y, g, z, A, B, h, C int32
	var D, i, f, j, E, k, l, F, n, o, p, G, H, I, J, q int32
	var e, K int32
	r = m.G0
	c = r - 32
	m.G0 = c
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 27
	m.StepsLeft = b - 1
	u = Fn3462(m, t, 8515522, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w + -6 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k != 10 {
		n = d
		o = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = F
h:
	p = o & 255
	switch p {
	case 0:
		q = 8464064
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn3416(m, p)
	a = m.M
	b = m.StepsLeft
	e = J
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	C = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	i = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	Fn6227(m, l1, f, j, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = f
	goto l
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	h = B
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	g = Fn6793(m, x, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	e = q
	goto c
j:
	q = 8477836
	goto d
i:
	e = 8481809
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = I + 16
	goto c
}
func Fn6793(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, p, c, B, q, r, C, D, i, j, E, s, k, t, g int32
	var h, F, u, G, H, v, l, w, n, o, I, f, x, J, y, K int32
	var L, N, d, z, O int32
	_ = C
	A = m.G0
	e = A - 16
	m.G0 = e
	if l1 != 0 {
		goto f
	}
	p = 0
	m.StepsLeft = b - 1
	c = Fn5184(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[173]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		i = r
		goto g
	}
	m.StepsLeft = b - 1
	C = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = D
g:
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(E|i)<<2)))
	if s == -1 {
		goto d
	}
	k = j + s
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == c {
		n = k
		goto e
	}
	g = k
	h = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if F != i {
		goto c
	}
	if h == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != G {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn7207(m, h+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		n = g
		goto e
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v == -1 {
		goto d
	}
	l = j + v
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != c {
		g = l
		h = w
		goto h
	}
	n = l
e:
	o = n
i:
	if o == 0 {
		f = p
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	f = I
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	y = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		d = f
		goto a
	}
	if x&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	d = f
a:
	if d != 0 {
		goto l
	}
	if l1 != 0 {
		goto m
	}
	z = 8581403
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8426510, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
f:
	m.StepsLeft = b - 1
	L = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		d = L
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	o = 0
	goto i
k:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = f
	goto a
m:
	z = 8509119
	goto n
}
func Fn6794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, d, u, f, g, v, h, i, j, w, x int32
	var y, z, k, e, A, B, C, l, D, E, F, n, G, H, o, I int32
	p = m.G0
	c = p - 32
	m.G0 = c
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 27
	m.StepsLeft = b - 1
	s = Fn3462(m, r, 8515522, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch u + -6 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if f != 10 {
		h = d
		i = f
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = v
h:
	j = i & 255
	switch j {
	case 0:
		k = 8464064
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	z = Fn3416(m, j)
	a = m.M
	b = m.StepsLeft
	e = z
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	G = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	o = 1
	m.StepsLeft = b - 1
	Fn6228(m, l1, n, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	n = F
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	l = Fn6793(m, B, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	e = k
	goto c
j:
	k = 8477836
	goto d
i:
	e = 8481809
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = y + 16
	goto c
}
func Fn6795(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, t, f, g, u, h, i, j, v, w int32
	var x, y, k, e, z, A, B, l, C, D, E, n, F, G, H int32
	o = m.G0
	c = o - 32
	m.G0 = c
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 27
	m.StepsLeft = b - 1
	r = Fn3462(m, q, 8515522, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch t + -6 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if f != 10 {
		h = d
		i = f
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = u
h:
	j = i & 255
	switch j {
	case 0:
		k = 8464064
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	y = Fn3416(m, j)
	a = m.M
	b = m.StepsLeft
	e = y
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	F = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	m.StepsLeft = b - 1
	Fn6229(m, l1, n, 1, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n = E
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	l = Fn6793(m, A, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	e = k
	goto c
j:
	k = 8477836
	goto d
i:
	e = 8481809
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = x + 16
	goto c
}
func Fn6868(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, I, c, f, J, K, Y, Z, u, L, aa, ab, v, N, ac, ad int32
	var O, P, ae, af, Q, ag, R, S, d, T, ah, e, w, g, x, y int32
	var z, h, U, i, j, A, k, B, C, D, l, V, n, o, E, p int32
	var F, G, H, q, W, r, s, t, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar int32
	_, _, _, _, _ = ai, ak, am, ao, aq
	if l1 != 1 {
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if X != 0 {
		I = 24
		goto i
	}
h:
	I = 20
i:
	c = *(*int32)(unsafe.Add(b, uint32(l0+I)))
	f = 1
	if c == 0 {
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if J != 2 {
		u = J
		goto j
	}
	K = 2
	m.StepsLeft = a - 1
	Y = Fn5150(m, c+16, K, 8456007, K)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		d = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = Z
j:
	if u != 3 {
		v = u
		goto k
	}
	L = 3
	m.StepsLeft = a - 1
	aa = Fn5150(m, c+16, L, 8421599, L)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		d = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	v = ab
k:
	if v != 4 {
		O = v
		goto l
	}
	N = 4
	m.StepsLeft = a - 1
	ac = Fn5150(m, c+16, N, 8477836, N)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		d = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+12))
	O = ad
l:
	if O != 6 {
		goto c
	}
	P = 6
	m.StepsLeft = a - 1
	ae = Fn5150(m, c+16, P, 8435700, P)
	b = m.M
	a = m.StepsLeft
	if ae != 0 {
		goto m
	}
	d = 2
a:
	T = 1
	ah = 0
	e = *(*int32)(unsafe.Add(b, _consts[174]))
	w = int32(*(*uint8)(unsafe.Add(b, _consts[175])))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if g == ah {
		i = w
		j = g
		goto d
	}
	if g != w&255 {
		i = w
		j = g
		goto d
	}
	x = e + 1
	y = 8468219
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if h == 0 {
		i = z
		j = h
		goto d
	}
	U = 1
	if h == z&255 {
		x = x + U
		y = y + U
		goto n
	}
	i = z
	j = h
d:
	if j-i&255 == 0 {
		t = T
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(b, _consts[176])))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if k == 0 {
		n = A
		o = k
		goto e
	}
	if k != A&255 {
		n = A
		o = k
		goto e
	}
	B = e + 1
	C = 8468776
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if l == 0 {
		n = D
		o = l
		goto e
	}
	V = 1
	if l == D&255 {
		B = B + V
		C = C + V
		goto o
	}
	n = D
	o = l
e:
	if o-n&255 == 0 {
		t = T
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if p == 0 {
		r = E
		s = p
		goto f
	}
	if p != E&255 {
		r = E
		s = p
		goto f
	}
	F = e + 1
	G = 8474551
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if q == 0 {
		r = H
		s = q
		goto f
	}
	W = 1
	if q == H&255 {
		F = F + W
		G = G + W
		goto p
	}
	r = H
	s = q
f:
	t = base.B2i32(s-r&255 == 0)
g:
	switch d&255 + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	m.StepsLeft = a - 1
	aq = Fn2725(m, 8476154, 3)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	R = Fn7196(m, c+16)
	b = m.M
	a = m.StepsLeft
	if 2 < uint32(R&255) {
		goto s
	}
	S = R
t:
	d = S
	goto a
m:
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if af != 6 {
		goto c
	}
	Q = 6
	m.StepsLeft = a - 1
	ag = Fn5150(m, c+16, Q, 8398429, Q)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		d = f
		goto a
	}
	goto c
s:
	S = 1
	goto t
q:
	if t == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	am = Fn2725(m, 8520265, 6)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = a
	return
r:
	if t == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	ai = Fn2725(m, 8523910, 6)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = a
	return
v:
	m.StepsLeft = a - 1
	ak = Fn2725(m, 8460955, 2)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
u:
	m.StepsLeft = a - 1
	ao = Fn2725(m, 8460955, 2)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn6894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, n, o, p, c, d, q, e int32
	_ = k
	m.StepsLeft = a - 1
	Fn2775(m, 11158900)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = 10412672
	*(*int32)(unsafe.Add(b, _consts[179])) = 10412576
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, _consts[180])) = g
c:
	h = *(*int32)(unsafe.Add(b, _consts[181]))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, 11158900)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		e = -1
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[182])) = l1
	*(*int32)(unsafe.Add(b, _consts[183])) = l0
	k = 304
	l = *(*int32)(unsafe.Add(b, _consts[184]))
	*(*int32)(unsafe.Add(b, _consts[184])) = l | 1
	m.StepsLeft = a - 1
	n = Fn6851(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6864(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return e
d:
	c = 1
	*(*uint8)(unsafe.Add(b, _consts[185])) = uint8(c)
	*(*uint8)(unsafe.Add(b, _consts[77])) = uint8(c)
	d = 0
	m.StepsLeft = a - 1
	Fn292(m, 8530373, 8558088, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn6991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, f, d, g, l, e int32
	var h, i, j, n int64
	k = m.G0
	c = k - 96
	m.G0 = c
	if 7 < uint32(l2) {
		goto c
	}
	if l3 == 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(b, _consts[52])) = 28
a:
	e = -1
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	f = Fn6966(m, l0, 1, l1, c+32)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		*(*int32)(unsafe.Add(b, _consts[52])) = f
		goto a
	}
	d = 0
	if l2 == d {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6952(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		*(*int32)(unsafe.Add(b, _consts[52])) = g
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	if l == 3 {
		goto e
	}
	h = 2
f:
	if uint32(l2) < 4 {
		goto g
	}
	i = h
h:
	j = i | base.I64_extend_i32_u(l2<<5&64)
	n = *(*int64)(unsafe.Add(b, uint32(c)+24))
	if j&n == j {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[52])) = 2
	goto a
e:
	h = 16384
	goto f
g:
	i = 0
	goto h
}
func Fn7014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, e, as, at, au, i, G, H, av, I, J, t, aw, K, u, n int32
	var ax, L, N, v, ay, w, az, aA, O, P, x, aB, aC, y, Q, aD int32
	var R, aE, z, aF, aG, A, aH, S, T, aI, j, U, V, aJ, f, aK int32
	var c, B, g, W, aL, k, C, h, X, aM, o, Y, d, Z, aa int32
	var ab, aN, aO, ac, D, ad, p, ae, E, af, ag, ah, ai, aj, l, ak int64
	var q, al, F, am, an, ao, ap, aq, r, s int64
	_, _, _, _, _, _ = as, at, aw, az, aC, aI
	ar = m.G0
	e = ar - 48
	m.G0 = e
	as = 28034728
	at = 28034732
	au = m.G0
	i = au - 16
	m.G0 = i
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch G + -46 {
	case 0:
		goto h
	case 1:
		y = l0
		goto b
	default:
	}
	if G != 0 {
		t = l0
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(a, _consts[186]))
	if J != 0 {
		y = J
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, _consts[52])) = 48
	j = -1
c:
	m.G0 = i + 16
	U = -1
	if j != U {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 44
	aa = U
k:
	m.G0 = e + 48
	m.StepsLeft = b
	return aa
l:
	aD = *(*int32)(unsafe.Add(a, _consts[187]))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aE = Fn7221(m, R)
	a = m.M
	b = m.StepsLeft
	z = aE + 1
	if uint32(aD) < uint32(z) {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, _consts[188]))
	S = R
	T = aF
n:
	m.StepsLeft = b - 1
	aI = Fn7215(m, T, S)
	a = m.M
	b = m.StepsLeft
	j = Q
	goto c
b:
	m.StepsLeft = b - 1
	Q = Fn7029(m, y, e+44, i+12)
	a = m.M
	b = m.StepsLeft
	if Q != -1 {
		goto l
	}
	j = -1
	goto c
e:
	aw = 0
	K = *(*int32)(unsafe.Add(a, _consts[189]))
	u = *(*int32)(unsafe.Add(a, _consts[186]))
	m.StepsLeft = b - 1
	n = Fn7221(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn7221(m, t)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u+n+-1))))
	N = base.B2i32(L != 47)
	v = n + ax + N + 1
	ay = *(*int32)(unsafe.Add(a, _consts[190]))
	if uint32(v) <= uint32(ay) {
		O = K
		P = u
		goto o
	}
	m.StepsLeft = b - 1
	w = Fn7241(m, K, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto i
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[190])) = v
	*(*int32)(unsafe.Add(a, _consts[189])) = w
	aA = *(*int32)(unsafe.Add(a, _consts[186]))
	O = w
	P = aA
o:
	m.StepsLeft = b - 1
	x = Fn7215(m, O, P)
	a = m.M
	b = m.StepsLeft
	if L == 47 {
		goto p
	}
	aB = 47
	*(*uint16)(unsafe.Add(a, uint32(x+n))) = uint16(aB)
p:
	m.StepsLeft = b - 1
	aC = Fn7215(m, x+n+N, t)
	a = m.M
	b = m.StepsLeft
	y = x
	goto b
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if H == 0 {
		goto f
	}
	if H == 47 {
		goto q
	}
	I = 0
r:
	t = l0 + I
	goto e
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if av == 0 {
		goto f
	}
	I = 2
	goto r
m:
	aG = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	A = Fn7241(m, aG, z)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		*(*int32)(unsafe.Add(a, _consts[52])) = 48
		j = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = z
	*(*int32)(unsafe.Add(a, _consts[188])) = A
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = aH
	T = A
	goto n
j:
	V = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[188]))
	if l1 == V {
		f = V
		goto s
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ab
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aO
	f = e + 8
s:
	aK = m.G0
	c = aK - 64
	m.G0 = c
	if f != 0 {
		goto t
	}
	ac = 0
	o = 10
	r = ac
	s = ac
d:
	m.StepsLeft = b - 1
	Y = Fn6967(m, j, 1, aJ, r, s, o)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		d = Y
		goto a
	}
	Z = 0
u:
	m.G0 = c + 64
	aa = Z
	goto k
a:
	*(*int32)(unsafe.Add(a, _consts[52])) = d
	Z = -1
	goto u
t:
	D = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch B + 2 {
	case 0:
		k = 0
		l = D
		goto g
	case 1:
		goto v
	default:
	}
	g = 28
	if 999999999 < uint32(B) {
		d = g
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	if ad < 0 {
		d = g
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	p = 0
	m.StepsLeft = b - 1
	Fn6927(m, c+32, ad, p, 1000000000, p, c+60)
	a = m.M
	b = m.StepsLeft
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	E = p - ae&1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(E^ae != p)|base.B2i32(aL != W) != 0 {
		d = g
		goto a
	}
	if E < 0 {
		d = g
		goto a
	}
	af = 0
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ah = ag + base.I64_extend_i32_u(B)
	ai = base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(ag))) + E
	aj = af - ai&1
	if aj^ai != af {
		d = g
		goto a
	}
	if aj < 0 {
		d = g
		goto a
	}
	k = 1
	l = ah
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+24))
	switch C + 2 {
	case 0:
		o = k
		r = l
		s = D
		goto d
	case 1:
		goto w
	default:
	}
	h = 28
	if 999999999 < uint32(C) {
		d = h
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if ak < 0 {
		d = h
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	q = 0
	m.StepsLeft = b - 1
	Fn6927(m, c, ak, q, 1000000000, q, c+28)
	a = m.M
	b = m.StepsLeft
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	F = q - al&1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(F^al != q)|base.B2i32(aM != X) != 0 {
		d = h
		goto a
	}
	if F < 0 {
		d = h
		goto a
	}
	am = 0
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	ao = an + base.I64_extend_i32_u(C)
	ap = base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(an))) + F
	aq = am - ap&1
	if aq^ap != am {
		d = h
		goto a
	}
	if aq < 0 {
		d = h
		goto a
	}
	o = k | 4
	r = l
	s = ao
	goto d
v:
	k = 2
	l = 0
	goto g
w:
	o = k | 8
	r = l
	s = D
	goto d
}
func Fn7026(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, t, u, f, k, v, w, l, g, x, y, z, e, A, n int32
	var h, i, o, B, c, C, p, q, D, E, r, j int32
	_ = B
	s = m.G0
	d = s - 16
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(b, _consts[191])))
	if t&1 != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, _consts[191])))
	if u&1 != 0 {
		goto b
	}
	f = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	k = Fn6957(m, f, d+8)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto h
	}
	if k != 8 {
		goto c
	}
	v = 1
	*(*uint8)(unsafe.Add(b, _consts[191])) = uint8(v)
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn6976(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a - 1
	Fn6976(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if w != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	g = Fn7236(m, l+1)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn6958(m, f, g, l)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(g+y))) = uint8(z)
	e = *(*int32)(unsafe.Add(b, _consts[192]))
	A = *(*int32)(unsafe.Add(b, _consts[193]))
	if e != A {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, _consts[194]))
	if e != 0 {
		goto j
	}
	h = 4
k:
	m.StepsLeft = a - 1
	i = Fn7240(m, 8, h)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		goto l
	}
	j = -1
f:
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		goto d
	}
i:
	f = f + 1
	goto g
e:
	c = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch C + -46 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	m.StepsLeft = a - 1
	q = Fn7217(m, c)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto p
	}
	j = -1
	goto f
l:
	o = e << 3
	if o == 0 {
		goto q
	}
	base.MemoryCopy(m, i, n, o)
q:
	B = 0
	*(*int32)(unsafe.Add(b, _consts[193])) = h
	*(*int32)(unsafe.Add(b, _consts[194])) = i
	m.StepsLeft = a - 1
	Fn7238(m, n)
	b = m.M
	a = m.StepsLeft
	goto e
j:
	h = e << 1
	goto k
m:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if p == 0 {
		c = c + 1
		goto a
	}
	if p != 47 {
		goto o
	}
	c = c + 2
	goto a
n:
	c = c + 1
	goto a
p:
	D = 0
	*(*int32)(unsafe.Add(b, _consts[192])) = e + 1
	E = *(*int32)(unsafe.Add(b, _consts[194]))
	r = E + e<<3
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(r))) = q
	j = D
	goto f
}
func Fn7037(m *base.Module) {
	a := m.M
	var c, b, d int32
	*(*int32)(unsafe.Add(a, _consts[195])) = 28034796
	c = 0
	*(*int32)(unsafe.Add(a, _consts[196])) = c
	*(*int32)(unsafe.Add(a, _consts[197])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[198])) = 8388608
	b = 28034796
	*(*int32)(unsafe.Add(a, _consts[199])) = b
	*(*int32)(unsafe.Add(a, _consts[200])) = b
	d = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, _consts[202])) = d
	*(*int32)(unsafe.Add(a, _consts[203])) = 8388608
	return
}
func Fn7047(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, i, j, k, l int64
	var n, o, e, s, t, u, f, p, c, g, h, q int32
	r = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = r + base.I64_extend_i32_s(n-o)
	i = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if i == 0 {
		goto b
	}
	if i <= d {
		f = n
		p = o
		goto c
	}
b:
	m.StepsLeft = b - 1
	e = Fn7154(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if -1 < e {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = t
	p = u
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = d + base.I64_extend_i32_s(p-f)
	m.StepsLeft = b
	return -1
e:
	j = d + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if k == 0 {
		h = g
		goto a
	}
	l = k - j
	if base.I64_extend_i32_s(g-c) <= l {
		h = g
		goto a
	}
	h = c + base.I32_wrap_i64(l)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = j + base.I64_extend_i32_s(q-c)
	if uint32(q) < uint32(c) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c+-1))) = uint8(e)
f:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b
	return 0
}
func Fn7067(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, j, k, c, p, q, e, r, f, g, s, t, l, n, u, v int32
	var w, h, i, o, x, y, a int32
	b = 53
	j = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	c = 7
	p = base.I32_rem_u_s(k+6, c)
	q = base.I32_div_u_s(j-p+c, c)
	e = k - j
	r = base.I32_rem_u_s(e+369, c)
	f = q + base.B2i32(uint32(r) < 3)
	if f == b {
		goto d
	}
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	s = base.I32_rem_u_s(e+6, int32(7))
	switch s + -4 {
	case 0:
		goto b
	case 1:
		goto e
	default:
		a = g
	}
a:
	return a
d:
	w = base.I32_rem_u_s(e+371, int32(7))
	switch w + -3 {
	case 0:
		goto f
	case 1:
		a = b
		goto a
	default:
	}
c:
	a = 1
	goto a
b:
	return 53
e:
	t = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	l = base.I32_rem_s(t, int32(400))
	if l&3 != 1 {
		a = g
		goto a
	}
	n = (l + 1899) & 65535
	u = base.I32_rem_u_s(n, int32(400))
	v = base.I32_rem_u_s(n, int32(100))
	if v != 0 {
		goto b
	}
	if u != 0 {
		a = g
		goto a
	}
	goto b
f:
	h = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	if 2147481747 < h {
		goto g
	}
	i = h
h:
	if i&3 != 0 {
		goto c
	}
	o = i + 1900
	x = base.I32_rem_s(o, int32(400))
	y = base.I32_rem_s(o, int32(100))
	if y != 0 {
		a = b
		goto a
	}
	if x == 0 {
		a = b
		goto a
	}
	goto c
g:
	i = h + -2000
	goto h
}
func Fn7109(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var B, j, k, C int32
	var n, b, o, p, q, h, a, r, c, s, t, u, e, v, w, d float64
	var x, y, z, f, A, g float64
	B = m.G0
	j = B - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < uint32(k) {
		if uint32(k) < 2146435072 {
			m.StepsLeft = i - 1
			C = Fn7107(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch C & 3 {
			default:
				r = float64(1)
				c = base.F64_mul(a, a)
				s = base.F64_mul(c, float64(0.5))
				t = base.F64_sub(r, s)
				u = base.F64_mul(c, c)
				g = base.F64_add(t, base.F64_add(base.F64_sub(base.F64_sub(r, t), s), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 1:
				e = base.F64_mul(a, a)
				v = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(v, float64(0.16666666666666632)))))
			case 2:
				w = float64(1)
				d = base.F64_mul(a, a)
				x = base.F64_mul(d, float64(0.5))
				y = base.F64_sub(w, x)
				z = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(y, base.F64_add(base.F64_sub(base.F64_sub(w, y), x), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(z, z), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 3:
				f = base.F64_mul(a, a)
				A = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(A, float64(0.16666666666666632))))
			}
		} else {
			g = base.F64_sub(l0, l0)
		}
	} else {
		if uint32(k) < 1044816030 {
			g = float64(1)
		} else {
			n = float64(1)
			b = base.F64_mul(l0, l0)
			o = base.F64_mul(b, float64(0.5))
			p = base.F64_sub(n, o)
			q = base.F64_mul(b, b)
			g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn7120(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, d, q, r, n, s, t, u, v, g, w, C, e, x, y, o int32
	var D, E, F int32
	var b, p, z, h, f, A, G, H, I, J, i, j, K, L, k, l int64
	B = m.G0
	d = B - 32
	m.G0 = d
	q = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	r = 32767
	n = q & r
	if n == r {
		k = l1
		l = l2
		goto b
	}
	if n != 0 {
		goto e
	}
	b = 0
	p = l2 & 9223372036854775807
	z = 9223090561878065152
	if p == z {
		goto f
	}
	s = base.B2i32(uint64(z) < uint64(p))
g:
	if s != 0 {
		v = 1
		goto d
	}
	if base.B2i32(b|l1|(0|p) == 0) == 0 {
		goto h
	}
	g = 0
a:
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = l1
	l = l2
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = d + 32
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + -16382
	k = l1
	l = base.I64_extend_i32_u(q&32768|16382)<<48 | l2&281474976710655
	goto b
i:
	m.StepsLeft = c - 1
	Fn7256(m, d, l1, l2, 0, 4645181540655955968)
	a = m.M
	c = m.StepsLeft
	w = d + 16
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	f = *(*int64)(unsafe.Add(a, uint32(d)+8))
	C = m.G0
	e = C - 32
	m.G0 = e
	x = base.I32_wrap_i64(int64(uint64(f) >> 48))
	y = 32767
	o = x & y
	if o == y {
		i = h
		j = f
		goto c
	}
	if o != 0 {
		goto j
	}
	A = 0
	m.StepsLeft = c - 1
	D = Fn7246(m, h, f, A, A)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = h
	j = f
c:
	*(*int64)(unsafe.Add(a, uint32(w))) = i
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = j
	m.G0 = e + 32
	K = *(*int64)(unsafe.Add(a, uint32(d)+24))
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + -120
	k = L
	l = K
	goto b
d:
	g = v
	goto a
f:
	s = base.B2i32(l1 != b)
	goto g
h:
	if b&l2 < 0 {
		goto l
	}
	if l2 == b {
		goto m
	}
	t = base.B2i32(l2 < b)
n:
	if t == 0 {
		goto o
	}
	g = -1
	goto a
l:
	if l2 == b {
		goto p
	}
	u = base.B2i32(b < l2)
q:
	if u == 0 {
		goto r
	}
	g = -1
	goto a
o:
	g = base.B2i32(l1^b|(l2^b) != 0)
	goto a
m:
	t = base.B2i32(uint64(l1) < uint64(b))
	goto n
r:
	v = base.B2i32(l1^b|(l2^b) != 0)
	goto d
p:
	u = base.B2i32(uint64(b) < uint64(l1))
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o + -16382
	i = h
	j = base.I64_extend_i32_u(x&32768|16382)<<48 | f&281474976710655
	goto c
k:
	m.StepsLeft = c - 1
	Fn7256(m, e, h, f, 0, 4645181540655955968)
	a = m.M
	c = m.StepsLeft
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = c - 1
	Fn7120(m, e+16, G, H, l3)
	a = m.M
	c = m.StepsLeft
	I = *(*int64)(unsafe.Add(a, uint32(e)+24))
	J = *(*int64)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = E + -120
	i = J
	j = I
	goto c
}
func Fn7135(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var x, j, k, y int32
	var d, h, a, e, n, o, b, p, q, r, f, s, t, c, u, v float64
	var w, g float64
	x = m.G0
	j = x - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < uint32(k) {
		if uint32(k) < 2146435072 {
			m.StepsLeft = i - 1
			y = Fn7107(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch y & 3 {
			default:
				e = base.F64_mul(a, a)
				n = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(n, float64(0.16666666666666632))))
			case 1:
				o = float64(1)
				b = base.F64_mul(a, a)
				p = base.F64_mul(b, float64(0.5))
				q = base.F64_sub(o, p)
				r = base.F64_mul(b, b)
				g = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 2:
				f = base.F64_mul(a, a)
				s = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(s, float64(0.16666666666666632)))))
			case 3:
				t = float64(1)
				c = base.F64_mul(a, a)
				u = base.F64_mul(c, float64(0.5))
				v = base.F64_sub(t, u)
				w = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(v, base.F64_add(base.F64_sub(base.F64_sub(t, v), u), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(w, w), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			}
		} else {
			g = base.F64_sub(l0, l0)
		}
	} else {
		if uint32(k) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn7139(m *base.Module, l0 float64) float64 {
	var i, d, U, v, w, V, a, F, W, j, X, Y, Z, r, aa, ab float64
	var G, ac, ad, ae, H, k, e, af, x, y, ag, b, I, ah, l, ai float64
	var aj, ak, s, al, am, J, an, ao, ap, K, g, f, aq, z, A, ar float64
	var c, L, as, n, at, au, av, t, aw, ax, M, ay, az, aA, N, h float64
	var u, aB float64
	var B, O, P, Q int64
	var C, aC, R, o, D, aD, S, p, E, aE, T, q int32
	i = base.F64_abs(l0)
	B = base.I64_reinterpret_f64(i)
	if uint64(B) < 4603122931675955200 {
		goto q
	}
	if uint64(B) < 4626322721511309312 {
		goto r
	}
	u = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), i), float64(1))
d:
	if base.I64_reinterpret_f64(l0) < 0 {
		goto s
	}
	aB = u
t:
	return aB
q:
	if uint64(B) < 4598272728187797504 {
		goto u
	}
	e = base.F64_add(i, i)
	P = base.I64_reinterpret_f64(e)
	D = base.I32_wrap_i64(int64(uint64(P)>>32)) & 2147483647
	if uint32(D) < 1078159482 {
		goto v
	}
	if base.F64_ne(e, e) != 0 {
		K = e
		goto e
	}
	if 0 <= P {
		goto w
	}
	g = float64(-1)
a:
	u = base.F64_div(g, base.F64_add(g, float64(2)))
	goto d
r:
	d = base.F64_add(i, i)
	O = base.I64_reinterpret_f64(d)
	C = base.I32_wrap_i64(int64(uint64(O)>>32)) & 2147483647
	if uint32(C) < 1078159482 {
		goto x
	}
	if base.F64_ne(d, d) != 0 {
		H = d
		goto f
	}
	if 0 <= O {
		goto y
	}
	k = float64(-1)
b:
	u = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(k, float64(2))))
	goto d
f:
	k = H
	goto b
k:
	W = base.F64_mul(a, float64(0.5))
	j = base.F64_mul(a, W)
	X = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	Y = base.F64_sub(float64(3), base.F64_mul(X, W))
	Z = base.F64_mul(j, base.F64_div(base.F64_sub(X, Y), base.F64_sub(float64(6), base.F64_mul(a, Y))))
	if o != 0 {
		goto z
	}
	k = base.F64_sub(a, base.F64_sub(base.F64_mul(a, Z), j))
	goto b
A:
	if uint32(C) < 1016070144 {
		H = d
		goto f
	}
	a = d
	o = 0
	F = float64(0)
	goto k
g:
	V = base.F64_sub(v, w)
	a = V
	o = R
	F = base.F64_sub(base.F64_sub(v, V), w)
	goto k
l:
	aC = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	U = base.F64_convert_i32_s(aC)
	R = aC
	v = base.F64_add(d, base.F64_mul(U, float64(-0.6931471803691238)))
	w = base.F64_mul(U, float64(1.9082149292705877e-10))
	goto g
x:
	if uint32(C) < 1071001155 {
		goto A
	}
	if 1072734897 < uint32(C) {
		goto l
	}
	if O < 0 {
		goto B
	}
	R = 1
	v = base.F64_add(d, float64(-0.6931471803691238))
	w = float64(1.9082149292705877e-10)
	goto g
y:
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto l
	}
	k = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
B:
	R = -1
	v = base.F64_add(d, float64(0.6931471803691238))
	w = float64(-1.9082149292705877e-10)
	goto g
z:
	r = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(Z, F)), F), j)
	switch o + 1 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
	ab = base.F64_reinterpret_i64(base.I64_extend_i32_u(o+1023) << 52)
	if uint32(o) < 57 {
		goto E
	}
	G = base.F64_add(base.F64_sub(a, r), float64(1))
	if o == 1024 {
		goto F
	}
	ac = base.F64_mul(G, ab)
G:
	k = base.F64_add(ac, float64(-1))
	goto b
D:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto H
	}
	k = base.F64_mul(base.F64_sub(r, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
C:
	k = base.F64_add(base.F64_mul(base.F64_sub(a, r), float64(0.5)), float64(-0.5))
	goto b
H:
	aa = base.F64_sub(a, r)
	k = base.F64_add(base.F64_add(aa, aa), float64(1))
	goto b
E:
	ad = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-o) << 52)
	if 19 < uint32(o) {
		goto I
	}
	ae = base.F64_add(base.F64_sub(float64(1), ad), base.F64_sub(a, r))
J:
	H = base.F64_mul(ae, ab)
	goto f
F:
	ac = base.F64_mul(base.F64_add(G, G), float64(8.98846567431158e+307))
	goto G
I:
	ae = base.F64_add(base.F64_sub(a, base.F64_add(r, ad)), float64(1))
	goto J
u:
	if uint64(B) < 4503599627370496 {
		u = i
		goto d
	}
	f = base.F64_mul(i, float64(-2))
	Q = base.I64_reinterpret_f64(f)
	E = base.I32_wrap_i64(int64(uint64(Q)>>32)) & 2147483647
	if uint32(E) < 1078159482 {
		goto K
	}
	if base.F64_ne(f, f) != 0 {
		N = f
		goto h
	}
	if 0 <= Q {
		goto L
	}
	h = float64(-1)
c:
	u = base.F64_div(base.F64_neg(h), base.F64_add(h, float64(2)))
	goto d
e:
	g = K
	goto a
m:
	ah = base.F64_mul(b, float64(0.5))
	l = base.F64_mul(b, ah)
	ai = base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aj = base.F64_sub(float64(3), base.F64_mul(ai, ah))
	ak = base.F64_mul(l, base.F64_div(base.F64_sub(ai, aj), base.F64_sub(float64(6), base.F64_mul(b, aj))))
	if p != 0 {
		goto M
	}
	g = base.F64_sub(b, base.F64_sub(base.F64_mul(b, ak), l))
	goto a
N:
	if uint32(D) < 1016070144 {
		K = e
		goto e
	}
	b = e
	p = 0
	I = float64(0)
	goto m
i:
	ag = base.F64_sub(x, y)
	b = ag
	p = S
	I = base.F64_sub(base.F64_sub(x, ag), y)
	goto m
n:
	aD = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	af = base.F64_convert_i32_s(aD)
	S = aD
	x = base.F64_add(e, base.F64_mul(af, float64(-0.6931471803691238)))
	y = base.F64_mul(af, float64(1.9082149292705877e-10))
	goto i
v:
	if uint32(D) < 1071001155 {
		goto N
	}
	if 1072734897 < uint32(D) {
		goto n
	}
	if P < 0 {
		goto O
	}
	S = 1
	x = base.F64_add(e, float64(-0.6931471803691238))
	y = float64(1.9082149292705877e-10)
	goto i
w:
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto n
	}
	g = base.F64_mul(e, float64(8.98846567431158e+307))
	goto a
O:
	S = -1
	x = base.F64_add(e, float64(0.6931471803691238))
	y = float64(-1.9082149292705877e-10)
	goto i
M:
	s = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(ak, I)), I), l)
	switch p + 1 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	am = base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023) << 52)
	if uint32(p) < 57 {
		goto R
	}
	J = base.F64_add(base.F64_sub(b, s), float64(1))
	if p == 1024 {
		goto S
	}
	an = base.F64_mul(J, am)
T:
	g = base.F64_add(an, float64(-1))
	goto a
Q:
	if base.F64_lt(b, float64(-0.25)) == 0 {
		goto U
	}
	g = base.F64_mul(base.F64_sub(s, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
P:
	g = base.F64_add(base.F64_mul(base.F64_sub(b, s), float64(0.5)), float64(-0.5))
	goto a
U:
	al = base.F64_sub(b, s)
	g = base.F64_add(base.F64_add(al, al), float64(1))
	goto a
R:
	ao = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-p) << 52)
	if 19 < uint32(p) {
		goto V
	}
	ap = base.F64_add(base.F64_sub(float64(1), ao), base.F64_sub(b, s))
W:
	K = base.F64_mul(ap, am)
	goto e
S:
	an = base.F64_mul(base.F64_add(J, J), float64(8.98846567431158e+307))
	goto T
V:
	ap = base.F64_add(base.F64_sub(b, base.F64_add(s, ao)), float64(1))
	goto W
h:
	h = N
	goto c
o:
	as = base.F64_mul(c, float64(0.5))
	n = base.F64_mul(c, as)
	at = base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	au = base.F64_sub(float64(3), base.F64_mul(at, as))
	av = base.F64_mul(n, base.F64_div(base.F64_sub(at, au), base.F64_sub(float64(6), base.F64_mul(c, au))))
	if q != 0 {
		goto X
	}
	h = base.F64_sub(c, base.F64_sub(base.F64_mul(c, av), n))
	goto c
Y:
	if uint32(E) < 1016070144 {
		N = f
		goto h
	}
	c = f
	q = 0
	L = float64(0)
	goto o
j:
	ar = base.F64_sub(z, A)
	c = ar
	q = T
	L = base.F64_sub(base.F64_sub(z, ar), A)
	goto o
p:
	aE = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aq = base.F64_convert_i32_s(aE)
	T = aE
	z = base.F64_add(f, base.F64_mul(aq, float64(-0.6931471803691238)))
	A = base.F64_mul(aq, float64(1.9082149292705877e-10))
	goto j
K:
	if uint32(E) < 1071001155 {
		goto Y
	}
	if 1072734897 < uint32(E) {
		goto p
	}
	if Q < 0 {
		goto Z
	}
	T = 1
	z = base.F64_add(f, float64(-0.6931471803691238))
	A = float64(1.9082149292705877e-10)
	goto j
L:
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto p
	}
	h = base.F64_mul(f, float64(8.98846567431158e+307))
	goto c
Z:
	T = -1
	z = base.F64_add(f, float64(0.6931471803691238))
	A = float64(-1.9082149292705877e-10)
	goto j
X:
	t = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(av, L)), L), n)
	switch q + 1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	ax = base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023) << 52)
	if uint32(q) < 57 {
		goto ac
	}
	M = base.F64_add(base.F64_sub(c, t), float64(1))
	if q == 1024 {
		goto ad
	}
	ay = base.F64_mul(M, ax)
ae:
	h = base.F64_add(ay, float64(-1))
	goto c
ab:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto af
	}
	h = base.F64_mul(base.F64_sub(t, base.F64_add(c, float64(0.5))), float64(-2))
	goto c
aa:
	h = base.F64_add(base.F64_mul(base.F64_sub(c, t), float64(0.5)), float64(-0.5))
	goto c
af:
	aw = base.F64_sub(c, t)
	h = base.F64_add(base.F64_add(aw, aw), float64(1))
	goto c
ac:
	az = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-q) << 52)
	if 19 < uint32(q) {
		goto ag
	}
	aA = base.F64_add(base.F64_sub(float64(1), az), base.F64_sub(c, t))
ah:
	N = base.F64_mul(aA, ax)
	goto h
ad:
	ay = base.F64_mul(base.F64_add(M, M), float64(8.98846567431158e+307))
	goto ae
ag:
	aA = base.F64_add(base.F64_sub(c, base.F64_add(t, az)), float64(1))
	goto ah
s:
	aB = base.F64_neg(u)
	goto t
}
func Fn7163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, D, e, g, E, n, o, p, h, q, i, r, s, f int32
	var t, F, u, v, G, c, w, x, y, H, z, A, B, C, j int32
	var I, J int64
	k = 8515888
	d = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	l = 4
	D = int32(*(*uint8)(unsafe.Add(a, _consts[204])))
	if D == d&255 {
		q = k
		i = l
		goto b
	}
	e = k
	g = l
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E ^ d&255*16843009
	o = -2139062144
	if (16843008-n|n)&o != o {
		r = e
		s = g
		goto d
	}
	p = e + 4
	h = g + -4
	if 3 < uint32(h) {
		e = p
		g = h
		goto c
	}
	q = p
	i = h
b:
	if i == 0 {
		goto a
	}
	r = q
	s = i
d:
	f = r
	t = s
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if F != d&255 {
		goto f
	}
	v = f
g:
	if v == 0 {
		G = 0
		*(*int32)(unsafe.Add(a, _consts[52])) = 28
		m.StepsLeft = b
		return G
	}
	m.StepsLeft = b - 1
	c = Fn7236(m, 1168)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
a:
	v = 0
	goto g
f:
	u = t + -1
	if u != 0 {
		f = f + 1
		t = u
		goto e
	}
	goto a
h:
	w = 0
	base.MemoryFill(m, c, w, int32(112))
	x = 43
	m.StepsLeft = b - 1
	y = Fn7212(m, l1, x)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if H == x {
		goto i
	}
	z = w
j:
	if z != 0 {
		goto k
	}
	if d == 114 {
		goto l
	}
	A = 4
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
k:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	B = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3804
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3805
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3806
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3807
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 140
	m.StepsLeft = b - 1
	C = Fn7178(m)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = c
n:
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	m.StepsLeft = b - 1
	Fn7179(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c
i:
	z = y
	goto j
l:
	A = 8
	goto m
}
func Fn7216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, c, o, T, f, z, A, U, g, B, h, C, D, i, E, e int32
	var p, F, q, G, H, I, r, s, J, t, K, j, L, d, k, u int32
	var v, N, V, O, P, Q, w, x, W, y, R, l int32
	var n int64
	S = m.G0
	c = S - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o == 0 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if T != 0 {
		goto g
	}
f:
	f = base.I32_extend8_s(o)
	z = f & 255
	if z == 0 {
		goto h
	}
	if l0&3 == 0 {
		e = l0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A != 0 {
		goto i
	}
	k = l0
c:
	l = k
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return l - l0
g:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(c))) = n
	u = l1 + 1
	v = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = c + int32(uint32(v)>>3)&28
	V = *(*int32)(unsafe.Add(b, uint32(N)))
	O = 1
	*(*int32)(unsafe.Add(b, uint32(N))) = int32(int64(V) | int64(O<<(uint(v)%32)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if P != 0 {
		u = u + O
		v = P
		goto j
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if Q == 0 {
		l = l0
		goto d
	}
	w = l0
	x = Q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(x)>>3)&28)))
	if int32(uint32(W)>>(uint(x)%32))&1 != 0 {
		l = w
		goto d
	}
	y = w + 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if R != 0 {
		w = y
		x = R
		goto k
	}
	l = y
	goto d
a:
	k = d
	goto c
b:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	F = -2139062144
	if (16843008-p|p)&F != F {
		t = e
		goto e
	}
	q = e
	G = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G ^ z*16843009
	I = -2139062144
	if (16843008-H|H)&I != I {
		t = q
		goto e
	}
	r = q + 4
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	J = -2139062144
	if (16843008-s|s)&J == J {
		q = r
		G = s
		goto l
	}
	t = r
e:
	K = t + -1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		d = j
		goto a
	}
	if L != f&255 {
		K = j
		goto m
	}
	d = j
	goto a
n:
	g = l0 + 1
	if g&3 != 0 {
		goto o
	}
	e = g
	goto b
h:
	m.StepsLeft = a - 1
	U = Fn7221(m, l0)
	b = m.M
	a = m.StepsLeft
	k = l0 + U
	goto c
i:
	if A != f&255 {
		goto n
	}
	k = l0
	goto c
o:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		d = g
		goto a
	}
	if B == f&255 {
		d = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		e = h
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		d = h
		goto a
	}
	if C == f&255 {
		d = h
		goto a
	}
	D = 3
	i = l0 + D
	if i&D == 0 {
		e = i
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		d = i
		goto a
	}
	if E == f&255 {
		d = i
		goto a
	}
	e = l0 + 4
	goto b
}
func Fn7229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var s, c, f, t, g, h, n, u, o, p, q, i, j, v, k, r int32
	var l, d, w int32
	var e int64
	s = m.G0
	c = s - 32
	e = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(c))) = e
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if t == 0 {
		goto b
	}
	g = l1 + 1
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = c + int32(uint32(h)>>3)&28
	u = *(*int32)(unsafe.Add(b, uint32(n)))
	o = 1
	*(*int32)(unsafe.Add(b, uint32(n))) = int32(int64(u) | int64(o<<(uint(h)%32)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if p != 0 {
		g = g + o
		h = p
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		l = l0
		goto a
	}
	i = l0
	j = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(j)>>3)&28)))
	if int32(uint32(v)>>(uint(j)%32))&1 == 0 {
		l = i
		goto a
	}
	k = i + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r != 0 {
		i = k
		j = r
		goto d
	}
	l = k
a:
	m.StepsLeft = a
	return l - l0
b:
	d = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0+d))))
	if w == f {
		d = d + 1
		goto e
	}
	m.StepsLeft = a
	return d + 0
}
func Fn7246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var d, e, f, g, h, a int32
	var b, i, c, j int64
	d = 1
	b = l1 & 9223372036854775807
	i = 9223090561878065152
	if b == i {
		goto b
	}
	e = base.B2i32(uint64(i) < uint64(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l3 & 9223372036854775807
	j = 9223090561878065152
	if c == j {
		goto d
	}
	f = base.B2i32(uint64(j) < uint64(c))
e:
	if f != 0 {
		a = d
		goto a
	}
	if base.B2i32(l2|l0|(c|b) == 0) == 0 {
		goto f
	}
	return 0
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	if l3&l1 < 0 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	g = base.B2i32(l1 < l3)
i:
	if g == 0 {
		goto j
	}
	return -1
g:
	if l1 == l3 {
		goto k
	}
	h = base.B2i32(l3 < l1)
l:
	if h == 0 {
		goto m
	}
	return -1
j:
	return base.B2i32(l0^l2|(l1^l3) != 0)
h:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto i
m:
	a = base.B2i32(l0^l2|(l1^l3) != 0)
	goto a
k:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto l
}
func Fn7247(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var b, e, f, g, h, a int32
	var c, i, d, j int64
	b = -1
	c = l1 & 9223372036854775807
	i = 9223090561878065152
	if c == i {
		goto b
	}
	e = base.B2i32(uint64(i) < uint64(c))
c:
	if e != 0 {
		a = b
		goto a
	}
	d = l3 & 9223372036854775807
	j = 9223090561878065152
	if d == j {
		goto d
	}
	f = base.B2i32(uint64(j) < uint64(d))
e:
	if f != 0 {
		a = b
		goto a
	}
	if base.B2i32(l2|l0|(d|c) == 0) == 0 {
		goto f
	}
	return 0
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	if l3&l1 < 0 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	g = base.B2i32(l1 < l3)
i:
	if g != 0 {
		a = b
		goto a
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
g:
	if l1 == l3 {
		goto j
	}
	h = base.B2i32(l3 < l1)
k:
	if h != 0 {
		a = b
		goto a
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
	goto a
h:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto i
j:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto k
}
func Fn7250(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var q, b, h, d int32
	var i, a, j, k, o, p, l, n, r, s, e, f, g int64
	q = m.G0
	b = q - 16
	m.G0 = b
	i = base.I64_reinterpret_f64(l1)
	a = i & 4503599627370495
	j = int64(uint64(i)>>52) & 2047
	if j == 0 {
		if base.B2i32(a == 0) == 0 {
			o = 0
			h = base.I32_wrap_i64(base.I64_clz(a))
			d = h + 49
			if d&64 == 0 {
				if d == 0 {
					l = a
					n = o
				} else {
					p = base.I64_extend_i32_u(d)
					l = a << (uint(p) % 64)
					n = int64(uint64(a)>>(uint(base.I64_extend_i32_u(64-d))%64)) | o<<(uint(p)%64)
				}
			} else {
				l = 0
				n = a << (uint(base.I64_extend_i32_u(h+-15)) % 64)
			}
			*(*int64)(unsafe.Add(c, uint32(b))) = l
			*(*int64)(unsafe.Add(c, uint32(b)+8)) = n
			r = *(*int64)(unsafe.Add(c, uint32(b)+8))
			s = *(*int64)(unsafe.Add(c, uint32(b)))
			e = s
			f = base.I64_extend_i32_u(15372 - h)
			g = r ^ 281474976710656
		} else {
			k = 0
			e = k
			f = k
			g = k
		}
	} else {
		if j == 2047 {
			e = a << 60
			f = 32767
			g = int64(uint64(a) >> 4)
		} else {
			e = a << 60
			f = j + 15360
			g = int64(uint64(a) >> 4)
		}
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = e
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f<<48 | i&int64(-9223372036854775807-1) | g
	m.G0 = b + 16
	return
}
func Fn7251(m *base.Module, l0 int32, l1 float32) {
	b := m.M
	var s, a, i, c, n, o, j, d, e int32
	var p, f, q, r, k, l, t, u, g, h int64
	s = m.G0
	a = s - 16
	m.G0 = a
	i = base.I32_reinterpret_f32(l1)
	c = i & 8388607
	n = int32(uint32(i) >> 23)
	o = n & 255
	if o == 0 {
		if c != 0 {
			f = base.I64_extend_i32_u(c)
			q = 0
			j = base.I32_clz(c)
			d = j + 81
			if d&64 == 0 {
				if d == 0 {
					k = f
					l = q
				} else {
					r = base.I64_extend_i32_u(d)
					k = f << (uint(r) % 64)
					l = int64(uint64(f)>>(uint(base.I64_extend_i32_u(64-d))%64)) | q<<(uint(r)%64)
				}
			} else {
				k = 0
				l = f << (uint(base.I64_extend_i32_u(j+17)) % 64)
			}
			*(*int64)(unsafe.Add(b, uint32(a))) = k
			*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
			t = *(*int64)(unsafe.Add(b, uint32(a)+8))
			u = *(*int64)(unsafe.Add(b, uint32(a)))
			e = 16265 - j
			g = t ^ 281474976710656
			h = u
		} else {
			p = 0
			e = 0
			g = p
			h = p
		}
	} else {
		if o == 255 {
			e = 32767
			g = base.I64_extend_i32_u(c) << 25
			h = 0
		} else {
			e = n&255 + 16256
			g = base.I64_extend_i32_u(c) << 25
			h = 0
		}
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = base.I64_extend_i32_u(e)<<48 | base.I64_extend_i32_u(int32(uint32(i)>>31))<<63 | g
	m.G0 = a + 16
	return
}
