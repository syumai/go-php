package p60

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p54"
	"math"
	"unsafe"
)

func Fn41(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, e, l, n, o, p, g, c, q, r, s, t, d, h int32
	var i int32
	var u int64
	_, _ = l, q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch j {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(h) {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + 4
	goto a
d:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	q = Fn46(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r + base.I32_wrap_i64(u)
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + 8
	goto a
b:
	k = m.G0
	f = 16
	e = k - f
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	l = Fn46(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = n
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn67(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	if b <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= 0 {
		goto d
	}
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
	if o <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l1, l2)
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
c:
	m.StepsLeft = a - 1
	d = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d <= 0 {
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
	if g <= 0 {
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
d:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, k, l, g, h, d, i, n, j, o, p, q, r int32
	e = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto c
	}
	f = c + 8
	m.StepsLeft = a - 1
	k = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto d
	}
	h = l0
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	if d != 0 {
		goto f
	}
	i = l0
g:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = n
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j != 0 {
		goto h
	}
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if p != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
k:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r - 1
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	h = g
	goto e
f:
	i = d
	goto g
h:
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto k
}
func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, o, e, d, f, p, B, q, C, r, s, g, t, D, u int32
	var h, E, i, j, v, F, k, G, w, x, y, H, l, z, I, J int32
	var n int32
	A = m.G0
	c = A - 32
	m.G0 = c
	if l0 != 0 {
		goto g
	}
h:
	e = 0
	if l1 == e {
		n = e
		goto b
	}
	d = c + 28
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 1 {
		goto j
	}
	s = p
k:
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if d != 0 {
		goto l
	}
m:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = D + 16
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == i {
		l = i
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F == 1 {
		y = v
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn3189(m, j)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G - 1 {
	case 0:
		y = k
		goto e
	case 1:
		goto n
	default:
		l = i
	}
d:
	z = l
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4472(m, 8565589, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto p
	}
	n = e
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = J
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(l2 == o)|base.B2i32(l3 == o) != 0 {
		goto q
	}
	goto h
a:
	h = 8762000
	goto c
f:
	u = 8762000
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	h = u
	goto c
i:
	if d != 0 {
		goto f
	}
	goto a
r:
	if d == 0 {
		goto a
	}
	goto f
j:
	m.StepsLeft = b - 1
	q = Fn3189(m, f)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = 1
	if uint32(r) < uint32((C-r)&255) {
		goto r
	}
	s = q
	goto k
l:
	if g != 0 {
		goto s
	}
	t = 8762000
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	goto m
s:
	t = 8665129
	goto t
e:
	H = *(*int32)(unsafe.Add(a, uint32(y)+8))
	l = H + 16
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w != 0 {
		goto u
	}
	x = 8496529
v:
	z = x
	goto o
u:
	x = w + 16
	goto v
p:
	m.StepsLeft = b
	return 0
}
func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = Fn3189(m, j)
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
	Fn4472(m, 8565589, c)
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
	h = 8762000
	goto c
f:
	t = 8762000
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
	p = Fn3189(m, f)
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
	s = 8762000
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto l
q:
	s = 8665129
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
	w = 8496529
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
func Fn92(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn10607(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	h = Fn4551(m, 12620148, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if h == 0 {
		m.StepsLeft = b - 1
		Fn10608(m, c)
		a = m.M
		b = m.StepsLeft
		e = -1
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		e = j - 1
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return e
}
func Fn112(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, k, q, l, r, n, s, t, h, c, d, u, i, e, v, w int32
	var j, f, x, y, g, z, o, A, B, C int32
	m.StepsLeft = b - 1
	Fn4647(m, l0+128)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = k
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if q == k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	n = r - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4646(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u&4 != 0 {
		goto e
	}
	j = 8
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == d {
		g = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+j))))
	if y != 0 {
		goto d
	}
	j = j + 24
	f = f + 1
	goto f
b:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(base.B2i32(z == o))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(A+B*12)+4)) = C
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
	goto g
e:
	i = 8
	e = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d {
		g = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+i))))
	if w == 0 {
		i = i + 16
		e = e + 1
		goto h
	}
	g = e
	goto a
d:
	g = f
	goto a
	goto d
}
func Fn202(m *base.Module, l0 int32) int32 {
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
			n = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn218(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, e, l, n, d, o, f, p int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn211(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if k == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	o = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	l = Fn506(m, e, 8590040, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn506(m, g, 8566392, g)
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
	i = Fn506(m, f, 8465063, f)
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
	c = Fn4959(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn98(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8764272
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, d, b, e, h, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(c, uint32(l2)+16))
	if b&2 != 0 {
		e = 8621594
		goto a
	}
	if b&1 != 0 {
		e = 8625479
		goto a
	}
	if b&65536 != 0 {
		e = 8621790
		goto a
	}
	if b&268435456 == 0 {
		goto b
	}
	e = 8623601
a:
	h = *(*int32)(unsafe.Add(c, uint32(l2)+4))
	*(*int32)(unsafe.Add(c, uint32(d))) = h
	m.StepsLeft = a - 1
	i = Fn4447(m, 0, e, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
b:
	*(*int32)(unsafe.Add(c, uint32(l2)+16)) = b | 32768
	f = 0
	goto d
c:
	m.StepsLeft = a
	return 0
}
func Fn258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	d = m.G0
	c = d - 32
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if e&16 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8625299, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8625387, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if f == 0 {
		goto c
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, j, k, f, g, c, e, l, h, n, o, p, q, i int32
	d = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = k<<(uint(d)%32)&8 ^ 24
	g = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = j + f*(g-d)
	e = g
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		i = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if l != 0 {
		goto d
	}
b:
	c = c + (0 - f)
	e = e - 1
	goto c
a:
	m.StepsLeft = b
	return i
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	i = q + 1
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if n&64 != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn273(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, f, j, k, g, l, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d
	if d != 0 {
		goto b
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if h&8 != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = f
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	if j != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if k == 0 {
		goto g
	}
	g = 8580654
h:
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn4470(m, l, g, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = l0 + 48
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = i
	goto e
g:
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8574787, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 8402931
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn286(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, e, i, f, j, k, l, n, o int32
	var g int64
	m.StepsLeft = a - 1
	Fn4647(m, l0+120)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+160)) = g
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(l0)+168)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+176)) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if c == d {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+144)) = e
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4630(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4647(m, l0+192)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4360(m, l0)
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
	Fn4369(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn327(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, z, A, d, e, f, g, ab, ac, B, C, h, ad, i, D, E int32
	var j, k, l, n, ae, af, F, G, o, ag, H, I, J, p, q, r int32
	var s, ah, ai, K, L, t, u, c, v, N, O, P, aj, Q, R, S int32
	var T, U, w, V, W, X, Y, ak, Z, x, aa int32
	if l0 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if y == 4 {
		goto g
	}
	i = y
h:
	if i == 3 {
		goto i
	}
	H = i
j:
	if H == 2 {
		goto k
	}
l:
	u = l0 + 16
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = u + 1
	v = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	N = v & 255
	if base.B2i32(N == 32)|base.B2i32(4294967290 < uint32(v-14)) != 0 {
		u = c
		goto m
	}
	O = 1
	switch N - 43 {
	case 0:
		P = O
		goto b
	default:
	case 2:
		goto n
	}
	Q = c - 1
	R = v
	S = O
o:
	T = 0
	U = R - 48
	if uint32(U) <= 9 {
		goto p
	}
	x = T
q:
	if S != 0 {
		goto r
	}
	aa = x
s:
	m.StepsLeft = a
	return base.B2i32(aa != 0)
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 1
g:
	z = l0 + 16
	A = 8535465
	if z == A {
		goto t
	}
	d = z
	e = A
	f = 4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto v
	}
	g = 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[7]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[7]))))
	if B == C {
		d = d + g
		e = e + g
		f = f - g
		goto u
	}
	h = B - C
c:
	if h == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = ad
	goto h
t:
	h = 0
	goto c
v:
	h = 0
	goto c
i:
	D = l0 + 16
	E = 8446402
	if D == E {
		goto w
	}
	j = D
	k = E
	l = 3
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto y
	}
	n = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[7]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[7]))))
	if F == G {
		j = j + n
		k = k + n
		l = l - n
		goto x
	}
	o = F - G
d:
	if o == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	H = ag
	goto j
w:
	o = 0
	goto d
y:
	o = 0
	goto d
k:
	I = l0 + 16
	J = 8495766
	if I == J {
		goto z
	}
	p = I
	q = J
	r = 2
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		goto B
	}
	s = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[7]))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[7]))))
	if K == L {
		p = p + s
		q = q + s
		r = r - s
		goto A
	}
	t = K - L
e:
	if t == 0 {
		goto a
	}
	goto l
z:
	t = 0
	goto e
B:
	t = 0
	goto e
b:
	aj = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	Q = c
	R = aj
	S = P
	goto o
n:
	P = 0
	goto b
p:
	w = Q + 1
	V = U
	W = T
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 10
	Y = W*X - V
	ak = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	Z = ak - 48
	if uint32(Z) < uint32(X) {
		w = w + 1
		V = Z
		W = Y
		goto C
	}
	x = Y
	goto q
r:
	aa = 0 - x
	goto s
}
func Fn330(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn328(m, l0, c+12)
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
	Fn4464(m, 2, 8625823, c)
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
	Fn4930(m, d)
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
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn331(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn329(m, l0, 1, c+12)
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
	Fn4464(m, 2, 8625823, c)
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
	Fn4930(m, d)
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
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn4761(m, b+24, e)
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
	Fn4466(m, 64, 8624864, b)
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
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, f, k, l, n, o, p int32
	g = m.G0
	c = g - 32
	m.G0 = c
	d = l4 & 1
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4&255 | l5<<8
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j&64 != 0 {
		goto b
	}
	f = 262
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	k = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l
	m.StepsLeft = a - 1
	o = Fn403(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return o
	}
a:
	m.StepsLeft = a
	return 0
b:
	f = 6
	goto c
}
func Fn415(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4983(m, l, n, f, 0)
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
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, e, h, i, j, c, k, l, n, o, p int32
	switch l0 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = a
	return
d:
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, _consts[9]))
	if k <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[10]))
	n = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l*c+n, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		c = c + 1
		goto e
	}
	goto a
c:
	f = *(*int32)(unsafe.Add(b, _consts[9]))
	d = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d <= 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[11]))
	e = d - 1
	h = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g+e*h, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		d = e
		goto f
	}
	goto a
b:
	m.StepsLeft = a
	return
}
func Fn436(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(b, uint32(n)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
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
func Fn445(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn689(m, c, i)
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
	Fn672(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	q = 12716208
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
	Fn671(m, h, h)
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
	B = Fn413(m, p, s, 256)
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
func Fn476(m *base.Module, l0 int32, l1 int32) {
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if g != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i == 0 {
		goto d
	}
	j = 12716464
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	if d <= 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	c = k + l*(d-1)
f:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	*(*int64)(unsafe.Add(a, _consts[16])) = q
	o = 12716464
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = p - 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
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
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn4647(m, 12716416)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto g
e:
	c = 0
	goto f
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	c = Fn4446(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn502(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[17]))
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
	Fn4930(m, c)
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
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn510(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, a, f, g, h, i, j, k, l, n, o int32
	_ = n
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(b, _consts[18]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	h = Fn709(m, f, 8719303, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto c
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(a)+28))
	k = *(*int32)(unsafe.Add(b, uint32(a)+24))
	l = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	n = Fn508(m, l0, j, k, l)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn522(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, d, o, g, p, h, q, r, s, e, t int32
	var u, v, w, i, x, y, z int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	if f != d {
		goto d
	}
	h = d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+124))
	m.StepsLeft = b - 1
	e = Fn793(m, h, q, s, 1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 10 {
		goto f
	}
	i = e
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	y = Fn521(m, x, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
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
	goto e
h:
	g = 12621688
	goto i
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w + 8
	goto g
}
func Fn534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, f, k, l, g, n, o, p, h, i, q, r, e int32
	_, _ = k, q
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if l0 == d {
		goto b
	}
	g = -1
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c+12, c+8, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == -1 {
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto d
	}
	q = 12715720
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = i
	*(*int32)(unsafe.Add(a, _consts[21])) = h
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	f = 0
	k = 12715720
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[22])) = f
	*(*int32)(unsafe.Add(a, _consts[21])) = f
	e = d
	goto a
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, d, i, f, j, g int32
	e = 0
	base.MemoryFill(m, l0+4, e, int32(36))
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(h)
	if l2 != 0 {
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	c = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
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
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(j)
	g = d
	goto b
c:
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, f, l2, c)
	goto e
}
func Fn556(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn576(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, h, f, i, j, g, c, l, k int32
	e = (l0 + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[24]))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(h-f) {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + e
		m.StepsLeft = b
		return f
	}
	i = e + 16
	j = h - d
	if uint32(j) < uint32(i) {
		g = i
	} else {
		g = j
	}
	m.StepsLeft = b - 1
	c = Fn4978(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[24])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
	k = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = k + e
	m.StepsLeft = b
	return k
}
func Fn581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, j, d, c, t, k, l, n, e, f, g, h, u, v, o, p int32
	var i, q, w, r, x, y, z, A, B int32
	s = *(*int32)(unsafe.Add(b, _consts[20]))
	j = *(*int32)(unsafe.Add(b, uint32(s)+12))
	d = *(*int32)(unsafe.Add(b, uint32(j)+12))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != t {
		goto c
	}
	k = 16
	l = c + k
	n = j + k
	if l == n {
		goto e
	}
	e = l
	f = n
	g = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	h = 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[7]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[7]))))
	if o == p {
		e = e + h
		f = f + h
		g = g - h
		goto f
	}
	i = o - p
d:
	if i != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	r = w - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	y = Fn582(m, 275, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a
	return y
c:
	m.StepsLeft = a - 1
	A = Fn583(m, 517, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = a
	return A
e:
	i = 0
	goto d
g:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
h:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn611(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn5011(m, l0, f, 0)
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
func Fn626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = c - 68
	if 5 < uint32(d) {
		switch c - 774 {
		case 0:
			*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l1
			m.StepsLeft = a
			return l0
		case 1:
			base.Wasm_trap_unreachable()
			for {
			}
		case 2:
			*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l1
			m.StepsLeft = a
			return l0
		default:
			if c == 139 {
				m.StepsLeft = a - 1
				e = Fn595(m, l0, l1)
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
			*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l1
			m.StepsLeft = a
			return l0
		}
	} else {
		if d != 3 {
			*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l1
			m.StepsLeft = a
			return l0
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l1
		m.StepsLeft = a
		return l0
	}
}
func Fn646(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, f, g, b, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var h, O, P, i, Q, j, R, S, T, d, U int32
	var V, W, X, Y, Z, aa, ab int64
	_ = x
	e = 0
	k = m.G0
	f = k - 144
	m.G0 = f
	g = 8
	b = f + g
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = 12622576
	V = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = V
	W = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = W
	m.StepsLeft = c - 1
	Fn414(m, s, 4)
	a = m.M
	c = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	t = 12622612
	Y = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	m.StepsLeft = c - 1
	Fn414(m, t, g)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Z = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aa
	m.StepsLeft = c - 1
	Fn531(m)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = 12715468
	ab = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(ab, int64(32))
	y = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	H = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	m.StepsLeft = c - 1
	J = Fn645(m, l0)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = c - 1
	j = Fn647(m, 2)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		d = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn4468(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4469(m)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = j
b:
	m.StepsLeft = c - 1
	Fn638(m, f+8)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = f + 144
		m.StepsLeft = c
		return d
	}
a:
	m.StepsLeft = c
	return 0
d:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if L != 0 {
		d = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = N + 16
	if l1 == 8 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4457(m, 1, h)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = e
	goto b
f:
	m.StepsLeft = c - 1
	Fn4457(m, 2, h)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = e
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(Q)
	goto c
	goto c
}
func Fn651(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, i, b, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, f int32
	var L, g, e, N, O int32
	var P, Q, R, S, T, U, V int64
	_ = v
	h = m.G0
	d = h - 176
	m.G0 = d
	m.StepsLeft = c - 1
	Fn547(m, d, l0)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = d + 40
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = 12622576
	P = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Q
	m.StepsLeft = c - 1
	Fn414(m, q, 4)
	a = m.M
	c = m.StepsLeft
	R = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	r = 12622612
	S = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	m.StepsLeft = c - 1
	Fn414(m, r, 8)
	a = m.M
	c = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	T = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = U
	m.StepsLeft = c - 1
	Fn531(m)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 12715468
	V = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(V, int64(32))
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	B = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	D = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	F = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	G = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	m.StepsLeft = c - 1
	H = Fn645(m, d)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn636(m, l1)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	if f == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4930(m, f)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = g
	e = g
b:
	m.StepsLeft = c - 1
	Fn555(m, d)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn638(m, d+40)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.G0 = d + 176
		m.StepsLeft = c
		return e
	}
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn4457(m, 3, l0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = -1
	goto b
d:
	e = 0
	goto b
}
func Fn665(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, g, r, c, h, i, j, s, k, f, t, u, v int32
	var w, l, e, x, y, z, n, A int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	g = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = g
	h = g
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 10 {
		goto g
	}
	k = l0
	f = i
h:
	switch f {
	case 0:
		l = 8510066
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
	w = Fn667(m, f)
	a = m.M
	b = m.StepsLeft
	e = w
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8457181, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	h = q
	goto f
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	f = s
	goto h
d:
	e = l
	goto b
j:
	l = 8535465
	goto d
i:
	e = 8542427
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = v + 16
	goto b
}
func Fn670(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, j, k, e, l, f, n int32
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	c = Fn3192(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a - 1
	Fn4473(m, 8497027, d)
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
	Fn4930(m, c)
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
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = 8437280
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
	Fn4464(m, l0, 8693030, b+16)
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
	d = 8420911
	goto a
c:
	d = 8569652
	goto a
d:
	d = 8503436
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn4464(m, l0, 8622675, b)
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
func Fn706(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, d, k, l, g, n int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(f)+4))
		d = j + 16
	} else {
		d = 8762000
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if k != 0 {
		g = 8665129
	} else {
		g = 8762000
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	m.StepsLeft = c - 1
	Fn4466(m, 16, 8460289, b)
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
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	y = Fn4544(m, k, l1, l2, c+8)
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
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	w = Fn4553(m, k, v, c+8)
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
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = a
	return
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = Fn4544(m, k, l1, l2, l3)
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
	w = Fn4553(m, k, v, l3)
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
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k, l int32
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn4553(m, j, l1, c)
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
b:
	base.MemoryCopy(m, f, l2, d)
	goto c
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = Fn4978(m, l3&-8+24)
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
	j = Fn4553(m, i, l1, c)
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
func Fn735(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k, l int32
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn4551(m, j, c)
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
b:
	base.MemoryCopy(m, f, l1, d)
	goto c
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn4978(m, l2&-8+24)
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
	j = Fn4551(m, i, c)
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
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10596(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn739(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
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
	base.MemoryCopy(m, f, l3, d)
	goto c
}
func Fn765(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, d, e, j, k, l, f, n, o, g, h, p, q, r, i int32
	var s, t, v, w, x, y, z int32
	_ = x
	u = m.G0
	c = u - 16
	m.G0 = c
	switch l1 - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	w = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	x = Fn4561(m, w, l0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8698732, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto g
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	if v == 1953069157 {
		goto b
	}
	goto a
f:
	g = l0
	h = 8550135
	p = 5
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == r {
		goto i
	}
	t = q - r
j:
	if t != 0 {
		goto a
	}
	goto b
d:
	d = l0
	e = 8559719
	j = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if k == l {
		goto l
	}
	o = k - l
m:
	if o == 0 {
		goto b
	}
	goto a
l:
	f = 1
	n = j - f
	if n != 0 {
		d = d + f
		e = e + f
		j = n
		goto k
	}
	o = 0
	goto m
i:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto h
	}
	t = 0
	goto j
c:
	m.StepsLeft = a
	return
}
func Fn778(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k int32
	_ = j
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	j = Fn773(m, l0, c)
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
	base.MemoryCopy(m, f, l1, d)
	goto c
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn4978(m, l2&-8+24)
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
	i = Fn773(m, l0, c)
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
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, g, j int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10596(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int64)(unsafe.Add(b, uint32(e)+4)) = 22
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(g)
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn785(m, l0, l1, l2, l3, c)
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
	base.MemoryCopy(m, f, l4, d)
	goto c
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = Fn4978(m, l3&-8+24)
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
	Fn785(m, l0, l1, 8610482, 4, c)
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
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, e, l int32
	m.StepsLeft = a - 1
	c = Fn4978(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+d))) = uint8(g)
	m.StepsLeft = a - 1
	h = Fn793(m, l0, l1, c, l4, l5)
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
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn10412(m, a+8, 1, d)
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
func Fn820(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, c, f, i, j, p, k, l, g, d, e, q, n, r int32
	o = m.G0
	h = 1024
	c = o - h
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn10464(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	if uint32(h) <= uint32(i) {
		j = 1023
		base.MemoryCopy(m, c, f, j)
		p = 0
		*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(p)
		l = 68
	} else {
		k = i + 1
		if k != 0 {
			base.MemoryCopy(m, c, f, k)
		} else {
		}
		l = 0
	}
	if l != 0 {
		g = 8465799
	} else {
		g = c
	}
	m.StepsLeft = a - 1
	d = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		base.MemoryCopy(m, n, g, d)
	} else {
	}
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(d+n))) = uint8(r)
	m.G0 = c + 1024
	m.StepsLeft = a
	return e
}
func Fn832(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8389590
	if b != 0 {
		goto d
	}
	i = 8483341
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn10345(m, 0, 2, 8486960, d)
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
func Fn843(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, o, g, p, c, q, r, h, i, s, j, k, l, n, t int32
	var d, u, v, w int32
	e = 0
	f = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != f {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, c, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn842(m, d+16, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r
	goto b
}
func Fn851(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, o, g, p, c, q, r, h, i, s, j, k, l, n, t int32
	var d, u, v, w int32
	e = 0
	f = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != f {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, c, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn849(m, d+16, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r
	goto b
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, f, g, e, k, l, d, n, o, p, q int32
	m.StepsLeft = b - 1
	c = Fn4986(m, 1, 40)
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
	f = 8608572
e:
	if l0 == 1 {
		goto f
	}
	g = f
g:
	m.StepsLeft = b - 1
	e = Fn3118(m, 8830644, c, 0, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = l | 2
	m.StepsLeft = b - 1
	d = Fn920(m, l0)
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
	i = Fn4987(m, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto c
d:
	f = 8608580
	goto e
f:
	g = 8608286
	goto g
}
func Fn937(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var f, c, g, h, e, d, i, j, k, o, l int32
	var n int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		g = f + c
		h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
		if h != 48 {
			break
		}
		l = 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = g + l
		c = c + l
		continue
		break
	}
	e = 0
	d = c
	i = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		j = (i - 48) & 255
		if uint32(j) <= 9 {
			k = d + (f + 1)
			*(*int32)(unsafe.Add(b, uint32(l0))) = k
			o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
			e = e*10 + j
			d = d + 1
			i = o
			continue
		}
		break
		break
	}
	if d != 0 {
		n = base.I64_extend_i32_s(e)
	} else {
		n = -9999999
	}
	m.StepsLeft = a
	return n
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, f, u, c, g, h, i, r, j, k, l, n, v, w, s int32
	var t, d, o, p, x, y, z int32
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if q != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
d:
	x = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(b, uint32(y+c<<3)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = x + z
	m.StepsLeft = a
	return 1
b:
	e = q - 1
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	c = int32(uint32(e+f) >> 1)
	g = *(*int32)(unsafe.Add(b, uint32(u+c<<3)))
	m.StepsLeft = a - 1
	h = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	if l1 == g {
		goto f
	}
	if uint32(h) < uint32(i) {
		goto g
	}
	r = i
h:
	j = l1
	k = g
	l = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto j
	}
	n = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[54]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[54]))))
	if s == t {
		j = j + n
		k = k + n
		l = l - n
		goto i
	}
	d = s - t
a:
	if d < 0 {
		goto k
	}
	if d == 0 {
		goto d
	}
	o = e
	p = c + 1
l:
	if p <= o {
		e = o
		f = p
		goto e
	}
	goto c
f:
	d = 0
	goto a
g:
	r = h
	goto h
j:
	d = h - i
	goto a
k:
	o = c - 1
	p = f
	goto l
}
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn982(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, i, j, k, l, e, f, h, n, o, p, q, r int32
	c = 12
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i <= d {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c+g)))
	m.StepsLeft = a - 1
	Fn4930(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = c + 16
	d = d + 1
	goto c
d:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 12
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n <= f {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(e+h)))
	m.StepsLeft = a - 1
	Fn4930(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = e + 16
		f = f + 1
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
	goto b
}
func Fn986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, e, f, g, h, l, n, j, k int32
	m.StepsLeft = a - 1
	c = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == l1 {
		goto a
	}
	if uint32(c) < uint32(d) {
		goto b
	}
	i = d
c:
	e = l0
	f = l1
	g = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto e
	}
	h = 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[54]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[54]))))
	if j == k {
		e = e + h
		f = f + h
		g = g - h
		goto d
	}
	m.StepsLeft = a
	return j - k
a:
	m.StepsLeft = a
	return 0
b:
	i = c
	goto c
e:
	m.StepsLeft = a
	return c - d
}
func Fn1002(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, k, l, n, e, o, p, q, r, f, s int32
	var t int32
	_, _, _ = j, o, s
	g = m.G0
	c = g - 16
	m.G0 = c
	switch l0 - 10 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 4, 5, 6, 7:
		goto e
	}
	q = *(*int32)(unsafe.Add(b, _consts[55]))
	if uint32(l0) <= 17 {
		goto f
	}
	f = 8564248
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	s = Fn527(m, q, 0, 8458558, c)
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
	l = *(*int32)(unsafe.Add(b, _consts[55]))
	if uint32(l0) <= 17 {
		goto h
	}
	e = 8564248
i:
	m.StepsLeft = a - 1
	o = Fn506(m, l, e, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	i = *(*int32)(unsafe.Add(b, _consts[57]))
	d = 0
	m.StepsLeft = a - 1
	j = Fn527(m, i, d, 8481610, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	Fn1003(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[56])))
	e = n
	goto i
f:
	r = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[56])))
	f = r
	goto g
}
func Fn1007(m *base.Module, l0 int32) int32 {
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
		Fn1003(m)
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
func Fn1015(m *base.Module, l0 int32, l1 int32) {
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
	Fn1005(m, l1, j, k)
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
	Fn670(m)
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
func Fn1045(m *base.Module, l0 int32) {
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
	l = 8574717
	m.StepsLeft = a - 1
	d = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn10596(m, l)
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
	V = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[54]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[54]))))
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
	u = 8571180
	m.StepsLeft = a - 1
	f = Fn10596(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn10596(m, u)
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
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[54]))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[54]))))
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
	C = 8408396
	m.StepsLeft = a - 1
	h = Fn10596(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn10596(m, C)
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
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[54]))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[54]))))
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
	K = 8519678
	m.StepsLeft = a - 1
	j = Fn10596(m, J)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn10596(m, K)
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
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[54]))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[54]))))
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
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, j, k, l, n, h, o, f, i, d, p, q, r, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 16 {
		goto b
	}
	f = c
	i = g
c:
	if i <= 15 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn993(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966529
	m.StepsLeft = b - 1
	l = Fn4987(m, 8589930)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		o = *(*int32)(unsafe.Add(a, uint32(h)+8))
		f = h
		i = o
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn993(m, f, f+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4 - l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(q)
	m.StepsLeft = b - 1
	r = Fn4987(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	goto e
}
func Fn1066(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, c, o, e, f, p, q, g, h, r, s, t, u int32
	var i, j, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	d = Fn1063(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4364(m, d, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l0 - 8
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto b
	}
	e = d - 8
	m.StepsLeft = b - 1
	f = Fn972(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, q, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto c
	}
	i = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = j
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	r = Fn4987(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = r
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u
	goto d
}
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, h, i, j, k, l, n, b int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0-8))))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1081(m, l0, l1, 3, l3, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if e == 12715888 {
		goto b
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		b = 1
		goto a
	default:
	}
	b = 0
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	l = Fn4436(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		b = l
		goto a
	}
c:
	m.StepsLeft = a
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(c, uint32(e)+8)))
	b = base.B2i32(k != 1)
	goto a
e:
	m.StepsLeft = a - 1
	i = Fn4685(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
	goto a
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, n, o, p, q, i, r, c, s, g, t, u, v int32
	var h, w, x, y, z, j, A, e int32
	var B int64
	d = 0
	k = m.G0
	f = k - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch l - 3 {
	case 0:
		goto f
	default:
		c = d
	case 2:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 8:
		goto j
	case 13:
		goto k
	case 15:
		goto l
	}
a:
	g = c
e:
	if g == 0 {
		goto m
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if v == 0 {
		goto n
	}
	if l2 == 2 {
		e = 1
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1092(m, l0, l1, 3, l3, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if l2 == 1 {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	j = base.B2i32(z != 1)
p:
	m.StepsLeft = a - 1
	Fn4647(m, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	e = j
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
b:
	g = 1
	goto e
l:
	m.StepsLeft = a - 1
	s = Fn10583(m, l1+16, 8540985, 18)
	b = m.M
	a = m.StepsLeft
	g = base.B2i32(s == 0)
	goto e
k:
	i = 16
	m.StepsLeft = a - 1
	r = Fn10583(m, l1+i, 8541004, i)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(r == 0)
	goto a
j:
	m.StepsLeft = a - 1
	q = Fn10583(m, l1+16, 8451868, 11)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto b
	}
	c = d
	goto a
i:
	B = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if B == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	p = Fn10583(m, l1+16, 8574407, 3)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
	c = d
	goto a
h:
	m.StepsLeft = a - 1
	o = Fn10583(m, l1+16, 8414415, 7)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto b
	}
	c = d
	goto a
g:
	m.StepsLeft = a - 1
	n = Fn10583(m, l1+16, 8409814, 5)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		c = d
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	t = Fn4436(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto c
	}
d:
	m.StepsLeft = a
	return 0
n:
	e = base.B2i32(l2 == 2)
	goto c
o:
	m.StepsLeft = a - 1
	x = Fn4685(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	j = x
	goto p
}
func Fn1090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, c, j, k, l, n, o, p, f, q, r, s, d int32
	g = m.G0
	e = g - 16
	m.G0 = e
	if l1 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+228))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	c = Fn4388(m, l0, e+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if k != 0 {
		d = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if l&64 != 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = n + 1
	d = c
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	o = Fn4385(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn4533(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if r != 1 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn1239(m, l0-32, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = f
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn1098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, e, c, k, i, l, f, n, g, o, p, q, h int32
	d = *(*int32)(unsafe.Add(a, _consts[58]))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e == 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 0 {
		h = e
		goto b
	}
a:
	h = 8646866
b:
	m.StepsLeft = b
	return h
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j != 0 {
		h = d
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	c = Fn4501(m, 12628508, 8550043, 14)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 6 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto a
	}
	f = 16
	n = m.G0
	g = n - f
	m.G0 = g
	m.StepsLeft = b - 1
	o = Fn942(m, g+12, i+f, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + f
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return p + 16
}
func Fn1170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, d, i, j, k, l, n int32
	var o, p int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	switch d - c {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	p = int64(*(*int32)(unsafe.Add(a, uint32(l1)+56)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	l = Fn4987(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	goto f
c:
	o = int64(*(*int32)(unsafe.Add(a, uint32(l1)+56)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	m.StepsLeft = b
	return
}
func Fn1182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, k, l, n, o, p, q, r, s, t int32
	var h, d, i, e, j int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = f - 8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = base.I64_extend_i32_s(l1)
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = d
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, p+72, int32(0), int32(104))
	i = 7
	m.StepsLeft = b - 1
	e = Fn957(m, h, d, d)
	a = m.M
	b = m.StepsLeft
	if 4 < e {
		goto b
	}
	j = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = base.I64_extend_i32_s(l2)*i + base.I64_extend_i32_s(l3) - j - 7
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn970(m, s, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1133(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	j = e - i
	goto c
}
func Fn1202(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, i, j, k, e, l, n, o, f, g, p, q, r, s int32
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	l = Fn710(m, i, e, 8633190, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	g = f - 24
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1200(m, g, l1)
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
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1133(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1208(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	r = Fn718(m, l1, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn1209(m, t-16, p)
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
func Fn1228(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, f, g, c, d, k, h, l int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[62]))
	if e != 0 {
		goto b
	}
	f = 9192484
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	c = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(l)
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
d:
	m.StepsLeft = a
	return
b:
	f = e
	goto c
e:
	base.MemoryCopy(m, h, g, c)
	goto f
}
func Fn1231(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, j, f, c, d, k, g, l int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1101(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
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
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	c = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(l)
	goto d
e:
	base.MemoryCopy(m, g, f, c)
	goto f
}
func Fn1236(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, o, g, h, i, j, p, q, r, s, t int32
	var u, v, w, k, x int32
	_ = s
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != c {
		goto c
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 7 {
		goto d
	}
	g = 6
	h = 9
	i = f
	j = 1
e:
	m.StepsLeft = a - 1
	Fn672(m, h, j, 0, g, i)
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
	r = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	s = Fn718(m, l1, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	v = Fn1237(m, u-32, q)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
b:
	m.StepsLeft = a
	return
c:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	k = 0
	m.StepsLeft = a - 1
	Fn4470(m, k, 8425787, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1242(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, d, p, e, f, q, g, h, i, j, r, k, s, l, t int32
	var u, n, v, w int32
	c = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != c {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto c
	}
	g = f
	h = 9
	i = 6
	j = 1
d:
	m.StepsLeft = a - 1
	Fn672(m, h, j, 0, i, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	k = l0 + 16
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	t = Fn1237(m, s-32, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1243(m, k, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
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
	n = 0
	m.StepsLeft = a - 1
	Fn4470(m, n, 8425787, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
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
	Fn1147(m, y, c, e)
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
	x = Fn10583(m, c+16, 8540985, 18)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(x == 0)
	goto d
m:
	l = 16
	m.StepsLeft = a - 1
	w = Fn10583(m, c+l, 8541004, l)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(w == 0)
	goto a
l:
	m.StepsLeft = a - 1
	v = Fn10583(m, c+16, 8451868, 11)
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
	u = Fn10583(m, c+16, 8574407, 3)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	d = f
	goto a
j:
	m.StepsLeft = a - 1
	t = Fn10583(m, c+16, 8414415, 7)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	d = f
	goto a
i:
	m.StepsLeft = a - 1
	s = Fn10583(m, c+16, 8409814, 5)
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
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, f, o, g, d, p, h, i, q, j, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[62]))
	if e != 0 {
		goto b
	}
	f = 9192484
c:
	o = m.G0
	g = 16
	d = o - g
	m.G0 = d
	m.StepsLeft = a - 1
	p = Fn942(m, d+12, l1+16, f)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + g
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(b, _consts[59]))
	if h != 0 {
		goto d
	}
	i = 8646866
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8602299, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	l = -1
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
a:
	j = 0
	if l1 != 0 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = k
	l = j
	goto g
b:
	f = e
	goto c
d:
	i = h
	goto e
f:
	m.StepsLeft = a
	return 0
h:
	k = l1 + 16
	goto i
}
func Fn1249(m *base.Module, l0 int32) int32 {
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
func Fn1252(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, d, c, f, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = l, p
	g = m.G0
	e = 16
	d = g - e
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	f = c - 24
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	i = *(*int32)(unsafe.Add(b, uint32(c-e)))
	m.StepsLeft = a - 1
	Fn1253(m, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741824 <= uint32(k) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn4383(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	s = *(*int32)(unsafe.Add(b, uint32(c-28)))
	m.StepsLeft = a - 1
	Fn1240(m, r, s, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = v + 1
	m.StepsLeft = a - 1
	Fn1248(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.G0 = d + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	l = Fn4381(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1257(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, u, v, c, d, e, f, H, I, w, x, g, J, h, y, z int32
	var i, j, k, l, K, L, A, B, n, N, C, D, E, o, p, q int32
	var r, O, P, F, G, s int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == 6 {
		goto e
	}
	h = t
f:
	if h == 3 {
		goto g
	}
	C = h
h:
	if C != 4 {
		goto i
	}
	D = l0 + 16
	E = 8550229
	if D == E {
		goto j
	}
	o = D
	p = E
	q = 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto l
	}
	r = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[7]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[7]))))
	if F == G {
		o = o + r
		p = p + r
		q = q - r
		goto k
	}
	s = F - G
a:
	m.StepsLeft = a
	return base.B2i32(s == 0)
b:
	m.StepsLeft = a
	return 1
e:
	u = l0 + 16
	v = 8424125
	if u == v {
		goto m
	}
	c = u
	d = v
	e = 6
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto o
	}
	f = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[7]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[7]))))
	if w == x {
		c = c + f
		d = d + f
		e = e - f
		goto n
	}
	g = w - x
c:
	if g == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = J
	goto f
m:
	g = 0
	goto c
o:
	g = 0
	goto c
g:
	y = l0 + 16
	z = 8399441
	if y == z {
		goto p
	}
	i = y
	j = z
	k = 3
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto r
	}
	l = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[7]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[7]))))
	if A == B {
		i = i + l
		j = j + l
		k = k - l
		goto q
	}
	n = A - B
d:
	if n == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	C = N
	goto h
p:
	n = 0
	goto d
r:
	n = 0
	goto d
i:
	m.StepsLeft = a
	return 0
j:
	s = 0
	goto a
l:
	s = 0
	goto a
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, j, k, f, l int32
	m.StepsLeft = a - 1
	c = Fn4978(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l1 != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(h)
	m.StepsLeft = a - 1
	e = Fn1321(m, c, l3, l4&-61456)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = l2
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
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
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn1324(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, e, k, l, n, o, f, p, q, r, g, h, s, i int32
	var t int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return i
a:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32))(m, k, l, b+12, b+8, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g & h
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s&h | g&1
e:
	i = 0
	goto b
c:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q | 1
	goto e
}
func Fn1327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, x, c, f, o, p, y, d, g, q, r, z, s, A, B, e int32
	var h, i, j, t, u, v, k, w, l, C, D int32
	n = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn1311(m)
	b = m.M
	a = m.StepsLeft
	if f == n {
		e = n
		goto a
	}
	o = 0
	if o < f {
		goto e
	}
	p = o
f:
	y = *(*int32)(unsafe.Add(b, _consts[11]))
	d = p
	g = y
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 0
	r = base.B2i32(d != q)
	if d == q {
		e = r
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)))
	s = *(*int32)(unsafe.Add(b, uint32(z)))
	A = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if l3 == A {
		goto h
	}
i:
	d = d - 1
	g = g + 4
	goto g
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
j:
	if e == 0 {
		goto b
	}
	if l1 == l3 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 2, 8704309, c+16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
a:
	goto j
e:
	p = f
	goto f
h:
	m.StepsLeft = a - 1
	B = Fn10583(m, s+16, l2, l3)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		e = r
		goto a
	}
	goto i
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 2, 8567983, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto b
k:
	h = 0
	if l1 == h {
		l = h
		goto d
	}
	i = l0
	j = l2
	t = l1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u == v {
		goto o
	}
	l = u - v
d:
	if l == 0 {
		goto m
	}
	goto l
o:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto n
	}
	l = h
	goto d
c:
	m.StepsLeft = a
	return 0
}
func Fn1328(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, e, o int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[64]))
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8618249, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	d = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 3107
	m.StepsLeft = a - 1
	j = Fn4537(m, 12623600, d, c)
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
func Fn1329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = -1
	b = *(*int32)(unsafe.Add(a, _consts[65]))
	if b == 0 {
		c = d
		goto b
	}
	switch l0 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
		c = d
	}
b:
	return c
a:
	c = 0
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h | 8192
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g & -81
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 32
	goto a
}
func Fn1336(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1316(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn1312(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[66]))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(c))) = n + 16
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 8, 8693215, c)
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
d:
	m.StepsLeft = a - 1
	Fn10345(m, 8508911, 8, 8519795, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn1348(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, e, f, g, h, i, j, k, l int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	f = Fn709(m, e, 8437583, a)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
c:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+28))
	i = *(*int32)(unsafe.Add(b, uint32(a)+20))
	j = *(*int32)(unsafe.Add(b, uint32(a)+24))
	k = *(*int32)(unsafe.Add(b, uint32(a)+16))
	m.StepsLeft = c - 1
	Fn1284(m, h, i, j, k, 0)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
}
func Fn1362(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, e, f, l, c, n, g, h, o, p, q, r int32
	d = *(*int32)(unsafe.Add(b, _consts[67]))
	if d != 0 {
		goto c
	}
d:
	if l0 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = 58
	m.StepsLeft = a - 1
	f = Fn10588(m, k, e)
	b = m.M
	a = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if l == e {
		goto e
	}
	c = 0
f:
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(g)
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	o = Fn10596(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1363(m, h, o, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(n)
b:
	m.StepsLeft = a - 1
	Fn70(m, 12623920, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn394(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	i = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 12623920)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i&1 == 0 {
		goto g
	}
	goto d
a:
	m.StepsLeft = a
	return
e:
	c = f
	goto f
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, A, c, p, q, r, s, h, d, i, e, j, t, B, C, k int32
	var u, v, w, l, n, D, E, F, x, y, G, o, H, z, I, J int32
	var K, L, f int32
	_ = J
	g = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, _consts[68]))
	if p == g {
		f = g
		goto a
	}
	q = 8614477
	if l1 == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if r != 0 {
		goto e
	}
	w = q
f:
	l = w
	n = 0
c:
	m.StepsLeft = a - 1
	D = Fn10497(m, n)
	b = m.M
	a = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	F = Fn10497(m, E)
	b = m.M
	a = m.StepsLeft
	x = D - F
g:
	if x == 0 {
		f = g
		goto a
	}
	m.StepsLeft = a - 1
	y = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if y == 0 {
		f = g
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn4987(m, y)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	z = *(*int32)(unsafe.Add(b, _consts[69]))
	if z == 0 {
		f = o
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn10596(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 3, l0, c+12, I, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = L
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
d:
	x = 0
	goto g
e:
	s = 1
	h = l0 + s
	d = q
	i = l1 - s
	e = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	t = 0
	if base.B2i32(j == t)|base.B2i32(i == t) != 0 {
		l = d
		n = e
		goto c
	}
	if e != j {
		goto i
	}
j:
	k = 1
	u = d + k
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if v != 0 {
		h = h + k
		d = u
		i = i - k
		e = v
		goto h
	}
	w = u
	goto f
i:
	m.StepsLeft = a - 1
	B = Fn10497(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	if B != C {
		l = d
		n = e
		goto c
	}
	goto j
b:
	m.StepsLeft = a
	return 0
}
func Fn1373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, k, l, n, o, e, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	k = Fn4536(m, 12624264, d, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	e = o - 1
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
	if k != 0 {
		goto c
	}
	f = -1
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	goto d
}
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, l, n, c, e, f, o, g, h int32
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+64)))
	d = i & 1
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4954(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
c:
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	e = 0
	if l4|base.B2i32(d == e) == e {
		goto d
	}
	g = l1
	h = base.B2i32(l3 != 0)
e:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+21)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	j = Fn4928(m, 28)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	f = Fn4928(m, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
g:
	g = f
	h = 1
	goto e
f:
	base.MemoryCopy(m, f, l1, l2)
	goto g
}
func Fn1389(m *base.Module, l0 int32) {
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
	Fn1384(m, l0)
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
	Fn78(m, g)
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
func Fn1406(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, h, i, d, e, j int32
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *(*int32)(unsafe.Add(c, _consts[70]))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn10596(m, l1)
	c = m.M
	b = m.StepsLeft
	d = 8724185
	*(*int32)(unsafe.Add(c, uint32(a+32))) = d
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = d
	e = base.I32_div_s(74-i, int32(2))
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = e
	m.StepsLeft = b - 1
	Fn1392(m, 8732019, a+16)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = a + 48
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(a))) = l0
	m.StepsLeft = b - 1
	Fn1392(m, 8746971, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
}
func Fn1432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, d, j, f int32
	_ = j
	if 3 <= uint32(l0) {
		m.StepsLeft = b - 1
		Fn4464(m, 2, 8563250, 0)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = l0
	*(*int32)(unsafe.Add(a, _consts[72])) = 1
	*(*int32)(unsafe.Add(a, _consts[73])) = l1
	e = 0
	if l1 == e {
		d = e
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if h&64 != 0 {
			d = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
			d = c
		}
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	j = 12628468
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = 4
	f = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = f
	m.StepsLeft = b
	return f
}
func Fn1470(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, l, u, n, h, v, o, w, p, q, r, s, x, y, e int32
	var i, z int32
	var A, j, c, B, f, g, C, D, E, F, d float64
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	j = Fn699(m, h, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		c = j
		goto c
	}
	p = o
	q = h
	r = 9
	s = 20
f:
	m.StepsLeft = a - 1
	Fn672(m, r, p, 0, s, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	y = m.G0
	e = y - 16
	m.G0 = e
	i = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(i) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(i) {
		goto h
	}
	m.StepsLeft = a - 1
	z = Fn10509(m, c, e)
	b = m.M
	a = m.StepsLeft
	f = *(*float64)(unsafe.Add(b, uint32(e)+8))
	g = *(*float64)(unsafe.Add(b, uint32(e)))
	switch z&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	m.StepsLeft = a - 1
	C = Fn10510(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	d = C
a:
	m.G0 = e + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	A = *(*float64)(unsafe.Add(b, uint32(h)))
	c = A
	goto c
g:
	if uint32(i) < 1045430272 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn10510(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	d = B
	goto a
h:
	d = base.F64_sub(c, c)
	goto a
k:
	m.StepsLeft = a - 1
	F = Fn10508(m, g, f)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(F)
	goto a
j:
	m.StepsLeft = a - 1
	E = Fn10510(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(E)
	goto a
i:
	m.StepsLeft = a - 1
	D = Fn10508(m, g, f)
	b = m.M
	a = m.StepsLeft
	d = D
	goto a
}
func Fn1471(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, l, u, n, h, v, o, w, p, q, r, s, x, y, e int32
	var i, z int32
	var A, j, d, B, f, g, C, D, E, F, c float64
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	j = Fn699(m, h, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		d = j
		goto c
	}
	p = o
	q = h
	r = 9
	s = 20
f:
	m.StepsLeft = a - 1
	Fn672(m, r, p, 0, s, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	y = m.G0
	e = y - 16
	m.G0 = e
	i = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(i) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(i) {
		c = base.F64_sub(d, d)
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn10509(m, d, e)
	b = m.M
	a = m.StepsLeft
	f = *(*float64)(unsafe.Add(b, uint32(e)+8))
	g = *(*float64)(unsafe.Add(b, uint32(e)))
	switch z&3 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	m.StepsLeft = a - 1
	C = Fn10508(m, g, f)
	b = m.M
	a = m.StepsLeft
	c = C
a:
	m.G0 = e + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	A = *(*float64)(unsafe.Add(b, uint32(h)))
	d = A
	goto c
g:
	if uint32(i) < 1044816030 {
		c = float64(1)
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn10508(m, d, float64(0))
	b = m.M
	a = m.StepsLeft
	c = B
	goto a
j:
	m.StepsLeft = a - 1
	F = Fn10510(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	c = F
	goto a
i:
	m.StepsLeft = a - 1
	E = Fn10508(m, g, f)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(E)
	goto a
h:
	m.StepsLeft = a - 1
	D = Fn10510(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(D)
	goto a
}
func Fn1472(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, j, s, k, f, t, l, u, n, o, p, q, v, w, d int32
	var g, x int32
	var y, h, c, z, A, B, C, e float64
	i = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != i {
		goto d
	}
	f = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 5 {
		goto e
	}
	l = 1
	m.StepsLeft = a - 1
	h = Fn699(m, f, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if base.F64_eq(h, h) != 0 {
		c = h
		goto c
	}
	n = l
	o = f
	p = 9
	q = 20
f:
	m.StepsLeft = a - 1
	Fn672(m, p, n, 0, q, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	w = m.G0
	d = w - 16
	m.G0 = d
	g = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(g) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(g) {
		goto h
	}
	m.StepsLeft = a - 1
	x = Fn10509(m, c, d)
	b = m.M
	a = m.StepsLeft
	A = *(*float64)(unsafe.Add(b, uint32(d)))
	B = *(*float64)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	C = Fn10531(m, A, B, x&1)
	b = m.M
	a = m.StepsLeft
	e = C
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return
d:
	j = 1
	m.StepsLeft = a - 1
	Fn671(m, j, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = 0
		n = k
		o = 0
		p = i
		q = k
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	y = *(*float64)(unsafe.Add(b, uint32(f)))
	c = y
	goto c
g:
	if uint32(g) < 1044381696 {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn10531(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	e = z
	goto a
h:
	e = base.F64_sub(c, c)
	goto a
}
func Fn1474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f := m.M
	var o, D, p, E, q, k, F, r, G, s, t, u, v, H, h int32
	var I, l, d, w, e, x, c, y, z, A, a, n, i, B, C, g float64
	var j int64
	o = 1
	D = *(*int32)(unsafe.Add(f, uint32(l0)+28))
	if D != o {
		goto d
	}
	k = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+56)))
	if F == 5 {
		goto e
	}
	r = 1
	m.StepsLeft = b - 1
	l = Fn699(m, k, r)
	f = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.F64_eq(l, l) != 0 {
		d = l
		goto c
	}
	s = r
	t = k
	u = 9
	v = 20
f:
	m.StepsLeft = b - 1
	Fn672(m, u, s, 0, v, t)
	f = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(f, uint32(l1)+8)) = 5
	j = base.I64_reinterpret_f64(d)
	h = base.I32_wrap_i64(int64(uint64(j)>>32)) & 2147483647
	if 1072693248 <= uint32(h) {
		goto g
	}
	if uint32(h) <= 1071644671 {
		goto h
	}
	if j < 0 {
		goto i
	}
	A = float64(1)
	a = base.F64_mul(base.F64_sub(A, d), float64(0.5))
	n = base.F64_sqrt(a)
	i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	B = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), A)), n), base.F64_div(base.F64_sub(a, base.F64_mul(i, i)), base.F64_add(n, i))), i)
	C = base.F64_add(B, B)
j:
	g = C
a:
	*(*float64)(unsafe.Add(f, uint32(l1))) = g
	m.StepsLeft = b
	return
d:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	f = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto f
	}
b:
	m.StepsLeft = b
	return
e:
	I = *(*float64)(unsafe.Add(f, uint32(k)))
	d = I
	goto c
g:
	if base.I32_wrap_i64(j)|(h-1072693248) != 0 {
		g = base.F64_div(float64(0), base.F64_sub(d, d))
		goto a
	}
	if 0 <= j {
		goto k
	}
	w = float64(3.141592653589793)
l:
	g = w
	goto a
k:
	w = float64(0)
	goto l
h:
	if uint32(h) < 1012924417 {
		C = float64(1.5707963267948966)
		goto j
	}
	e = base.F64_mul(d, d)
	g = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(d, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), d), float64(1.5707963267948966))
	goto a
i:
	x = float64(1)
	c = base.F64_mul(base.F64_add(d, x), float64(0.5))
	y = base.F64_sqrt(c)
	z = base.F64_sub(float64(1.5707963267948966), base.F64_add(y, base.F64_add(base.F64_mul(y, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), x))), float64(-6.123233995736766e-17))))
	g = base.F64_add(z, z)
	goto a
}
func Fn1475(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var o, C, p, D, q, i, E, r, F, s, t, u, v, G, g, h int32
	var w int32
	var H, j, e, f, b, k, c, x, y, I, J, z, A, l, n float64
	var B int64
	o = 1
	C = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	if C != o {
		goto f
	}
	i = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+56)))
	if E == 5 {
		goto g
	}
	r = 1
	m.StepsLeft = a - 1
	j = Fn699(m, i, r)
	d = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		e = j
		goto c
	}
	s = r
	t = i
	u = 9
	v = 20
h:
	m.StepsLeft = a - 1
	Fn672(m, u, s, 0, v, t)
	d = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(d, uint32(l1)+8)) = 5
	B = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(g) {
		goto i
	}
	if uint32(g) <= 1071382527 {
		goto j
	}
	f = base.F64_abs(e)
	if uint32(g) <= 1072889855 {
		goto k
	}
	if uint32(g) <= 1073971199 {
		goto l
	}
	b = base.F64_div(float64(-1), f)
	h = 3
a:
	k = base.F64_mul(b, b)
	c = base.F64_mul(k, k)
	x = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	y = base.F64_mul(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto m
	}
	w = h << 3
	I = *(*float64)(unsafe.Add(d, uint32(w)+uint32(_consts[79])))
	J = *(*float64)(unsafe.Add(d, uint32(w)+uint32(_consts[80])))
	z = base.F64_sub(I, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(x, y)), J), b))
	if B < 0 {
		goto n
	}
	A = z
o:
	l = A
d:
	n = l
e:
	*(*float64)(unsafe.Add(d, uint32(l1))) = n
	m.StepsLeft = a
	return
f:
	p = 1
	m.StepsLeft = a - 1
	Fn671(m, p, p)
	d = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto h
	}
b:
	m.StepsLeft = a
	return
g:
	H = *(*float64)(unsafe.Add(d, uint32(i)))
	e = H
	goto c
i:
	if base.F64_ne(e, e) != 0 {
		l = e
		goto d
	}
	n = base.F64_copysign(float64(1.5707963267948966), e)
	goto e
j:
	if 1044381696 <= uint32(g) {
		b = e
		h = -1
		goto a
	}
	l = e
	goto d
k:
	if !(uint32(g) <= 1072037887) {
		b = base.F64_div(base.F64_add(f, float64(-1)), base.F64_add(f, float64(1)))
		h = 1
		goto a
	}
	b = base.F64_div(base.F64_add(base.F64_add(f, f), float64(-1)), base.F64_add(f, float64(2)))
	h = 0
	goto a
l:
	b = base.F64_div(base.F64_add(f, float64(-1.5)), base.F64_add(base.F64_mul(f, float64(1.5)), float64(1)))
	h = 2
	goto a
m:
	n = base.F64_sub(b, base.F64_mul(b, base.F64_add(x, y)))
	goto e
n:
	A = base.F64_neg(z)
	goto o
}
func Fn1485(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, g, c, r, h, s, i, j, k, l, t, n int32
	var u, d, o float64
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	d = Fn699(m, c, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		o = d
		goto b
	}
	i = h
	j = c
	k = 9
	l = 20
e:
	m.StepsLeft = a - 1
	Fn672(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	n = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = n
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*float64)(unsafe.Add(b, uint32(c)))
	o = u
	goto b
f:
	n = 3
	goto g
}
func Fn1486(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, g, q, h, c, r, i, s, j, k, l, n, t, o int32
	var u, d, e float64
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != f {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	d = Fn699(m, c, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		e = d
		goto b
	}
	j = i
	k = c
	l = 9
	n = 20
e:
	m.StepsLeft = a - 1
	Fn672(m, l, j, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	if base.F64_ne(e, e) != 0 {
		goto f
	}
	o = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*float64)(unsafe.Add(b, uint32(c)))
	e = u
	goto b
f:
	o = 3
	goto g
}
func Fn1488(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, K, r, L, s, h, N, t, O, u, v, w, x, P, d, y int32
	var z int32
	var Q, i, e, R, S, T, A, B, C, U, V, f, j, W, X, Y float64
	var Z, aa, k, D, l, E, g, F, G, H, I, J, c float64
	var n, o, ab, p int64
	q = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != q {
		goto e
	}
	h = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 5 {
		goto f
	}
	t = 1
	m.StepsLeft = b - 1
	i = Fn699(m, h, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if base.F64_eq(i, i) != 0 {
		e = i
		goto c
	}
	u = t
	v = h
	w = 9
	x = 20
g:
	m.StepsLeft = b - 1
	Fn672(m, w, u, 0, x, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	n = base.I64_reinterpret_f64(e)
	d = base.I32_wrap_i64(int64(uint64(n)>>52)) & 2047
	if uint32(d-969) < 63 {
		goto h
	}
	if uint32(d) < 969 {
		goto i
	}
	if uint32(d) < 1033 {
		y = 0
		goto d
	}
	if n == -4503599627370496 {
		goto j
	}
	if d == 2047 {
		goto k
	}
	if n < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	S = Fn10515(m, 0)
	a = m.M
	b = m.StepsLeft
	c = S
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
e:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		s = 0
		u = s
		v = 0
		w = q
		x = s
		goto g
	}
b:
	m.StepsLeft = b
	return
f:
	Q = *(*float64)(unsafe.Add(a, uint32(h)))
	e = Q
	goto c
d:
	T = *(*float64)(unsafe.Add(a, _consts[81]))
	A = *(*float64)(unsafe.Add(a, _consts[82]))
	B = base.F64_add(base.F64_mul(e, T), A)
	C = base.F64_sub(B, A)
	U = *(*float64)(unsafe.Add(a, _consts[83]))
	V = *(*float64)(unsafe.Add(a, _consts[84]))
	f = base.F64_add(base.F64_mul(C, U), base.F64_add(base.F64_mul(C, V), e))
	j = base.F64_mul(f, f)
	W = *(*float64)(unsafe.Add(a, _consts[85]))
	X = *(*float64)(unsafe.Add(a, _consts[86]))
	Y = *(*float64)(unsafe.Add(a, _consts[87]))
	Z = *(*float64)(unsafe.Add(a, _consts[88]))
	o = base.I64_reinterpret_f64(B)
	z = base.I32_wrap_i64(o) << 4 & 2032
	aa = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	k = base.F64_add(base.F64_mul(base.F64_mul(j, j), base.F64_add(base.F64_mul(f, W), X)), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(f, Y), Z)), base.F64_add(aa, f)))
	ab = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	p = ab + o<<45
	if y == 0 {
		goto m
	}
	J = base.F64_reinterpret_i64(p)
	c = base.F64_add(base.F64_mul(J, k), J)
	goto a
h:
	y = d
	goto d
i:
	c = float64(1)
	goto a
j:
	c = float64(0)
	goto a
k:
	c = base.F64_add(e, float64(1))
	goto a
l:
	m.StepsLeft = b - 1
	R = Fn10514(m, 0)
	a = m.M
	b = m.StepsLeft
	c = R
	goto a
m:
	if o&2147483648 == 0 {
		goto n
	}
	l = base.F64_reinterpret_i64(p + 4602678819172646912)
	E = base.F64_mul(l, k)
	g = base.F64_add(E, l)
	if base.F64_lt(g, float64(1)) != 0 {
		goto o
	}
	H = g
p:
	I = base.F64_mul(H, float64(2.2250738585072014e-308))
q:
	c = I
	goto a
n:
	D = base.F64_reinterpret_i64(p - 4544132024016830464)
	I = base.F64_mul(base.F64_add(base.F64_mul(D, k), D), float64(5.486124068793689e+303))
	goto q
o:
	F = float64(1)
	G = base.F64_add(g, F)
	H = base.F64_add(base.F64_add(G, base.F64_add(base.F64_add(E, base.F64_sub(l, g)), base.F64_add(g, base.F64_sub(F, G)))), float64(-1))
	goto p
}
func Fn1489(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g := m.M
	var t, P, u, Q, v, l, R, w, S, x, y, z, A, T, i, B int32
	var n, d int32
	var U, o, a, C, j, k, D, b, p, E, e, F, G, H, h, I float64
	var J, q, K, L, N, O, r, f float64
	var s int64
	t = 1
	P = *(*int32)(unsafe.Add(g, uint32(l0)+28))
	if P != t {
		goto g
	}
	l = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(g, uint32(l0)+56)))
	if R == 5 {
		goto h
	}
	w = 1
	m.StepsLeft = c - 1
	o = Fn699(m, l, w)
	g = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if base.F64_eq(o, o) != 0 {
		a = o
		goto c
	}
	x = w
	y = l
	z = 9
	A = 20
i:
	m.StepsLeft = c - 1
	Fn672(m, z, x, 0, A, y)
	g = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(g, uint32(l1)+8)) = 5
	s = base.I64_reinterpret_f64(a)
	i = base.I32_wrap_i64(int64(uint64(s)>>32)) & 2147483647
	if 1078159482 <= uint32(i) {
		goto j
	}
	if uint32(i) < 1071001155 {
		goto k
	}
	if 1072734897 < uint32(i) {
		goto d
	}
	if 0 <= s {
		goto l
	}
	n = -1
	j = float64(-1.9082149292705877e-10)
	k = base.F64_add(a, float64(0.6931471803691238))
e:
	D = base.F64_sub(k, j)
	b = D
	d = n
	p = base.F64_sub(base.F64_sub(k, D), j)
m:
	E = base.F64_mul(b, float64(0.5))
	e = base.F64_mul(b, E)
	F = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	G = base.F64_sub(float64(3), base.F64_mul(F, E))
	H = base.F64_mul(e, base.F64_div(base.F64_sub(F, G), base.F64_sub(float64(6), base.F64_mul(b, G))))
	if d == 0 {
		goto n
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(H, p)), p), e)
	switch d + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	J = base.F64_reinterpret_i64(base.I64_extend_i32_u(d+1023) << 52)
	if 57 <= uint32(d) {
		goto q
	}
	L = float64(1)
	N = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-d) << 52)
	if uint32(d) <= 19 {
		goto r
	}
	O = base.F64_add(base.F64_sub(b, base.F64_add(h, N)), L)
s:
	r = base.F64_mul(O, J)
f:
	f = r
a:
	*(*float64)(unsafe.Add(g, uint32(l1))) = f
	m.StepsLeft = c
	return
g:
	u = 1
	m.StepsLeft = c - 1
	Fn671(m, u, u)
	g = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		v = 0
		x = v
		y = 0
		z = t
		A = v
		goto i
	}
b:
	m.StepsLeft = c
	return
h:
	U = *(*float64)(unsafe.Add(g, uint32(l)))
	a = U
	goto c
k:
	if uint32(i) < 1016070144 {
		r = a
		goto f
	}
	b = a
	d = 0
	p = float64(0)
	goto m
d:
	B = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	C = base.F64_convert_i32_s(B)
	n = B
	j = base.F64_mul(C, float64(1.9082149292705877e-10))
	k = base.F64_add(a, base.F64_mul(C, float64(-0.6931471803691238)))
	goto e
j:
	if base.F64_ne(a, a) != 0 {
		r = a
		goto f
	}
	if s < 0 {
		goto t
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto d
	}
	f = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
t:
	f = float64(-1)
	goto a
l:
	n = 1
	j = float64(1.9082149292705877e-10)
	k = base.F64_add(a, float64(-0.6931471803691238))
	goto e
n:
	f = base.F64_sub(b, base.F64_sub(base.F64_mul(b, H), e))
	goto a
p:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto u
	}
	I = base.F64_sub(b, h)
	f = base.F64_add(base.F64_add(I, I), float64(1))
	goto a
o:
	f = base.F64_add(base.F64_mul(base.F64_sub(b, h), float64(0.5)), float64(-0.5))
	goto a
u:
	f = base.F64_mul(base.F64_sub(h, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
q:
	q = base.F64_add(base.F64_sub(b, h), float64(1))
	if d == 1024 {
		goto v
	}
	K = base.F64_mul(q, J)
w:
	f = base.F64_add(K, float64(-1))
	goto a
v:
	K = base.F64_mul(base.F64_add(q, q), float64(8.98846567431158e+307))
	goto w
r:
	O = base.F64_add(base.F64_sub(L, N), base.F64_sub(b, h))
	goto s
}
func Fn1490(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var o, G, p, H, q, j, I, r, J, s, t, u, v, K, g int32
	var L, k, b, w, x, h, y, z, A, d, B, C, l, D, n, e float64
	var E, i float64
	var f, F int64
	o = 1
	G = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if G != o {
		goto g
	}
	j = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if I == 5 {
		goto h
	}
	r = 1
	m.StepsLeft = a - 1
	k = Fn699(m, j, r)
	c = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if base.F64_eq(k, k) != 0 {
		b = k
		goto c
	}
	s = r
	t = j
	u = 9
	v = 20
i:
	m.StepsLeft = a - 1
	Fn672(m, u, s, 0, v, t)
	c = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	w = float64(0)
	f = base.I64_reinterpret_f64(b)
	if f <= 4601133429810003967 {
		goto j
	}
	if uint64(f) <= 9218868437227405311 {
		goto d
	}
	i = b
a:
	*(*float64)(unsafe.Add(c, uint32(l1))) = i
	m.StepsLeft = a
	return
g:
	p = 1
	m.StepsLeft = a - 1
	Fn671(m, p, p)
	c = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto i
	}
b:
	m.StepsLeft = a
	return
h:
	L = *(*float64)(unsafe.Add(c, uint32(j)))
	b = L
	goto c
e:
	i = E
	goto a
f:
	l = base.F64_div(d, base.F64_add(d, float64(2)))
	D = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	n = base.F64_mul(l, l)
	e = base.F64_mul(n, n)
	E = base.F64_add(base.F64_mul(B, float64(0.6931471803691238)), base.F64_add(d, base.F64_sub(base.F64_add(base.F64_mul(l, base.F64_add(D, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(n, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), C), D)))
	goto e
d:
	x = float64(1)
	h = base.F64_add(b, x)
	F = base.I64_reinterpret_f64(h)
	g = base.I32_wrap_i64(int64(uint64(F)>>32)) + 614242
	if 1074790399 < uint32(g) {
		goto k
	}
	y = base.F64_sub(b, base.F64_add(h, float64(-1)))
l:
	if uint32(g) <= 1129316351 {
		goto m
	}
	z = float64(0)
n:
	A = base.F64_convert_i32_s(int32(uint32(g)>>20) - 1023)
	d = base.F64_add(base.F64_reinterpret_i64(F&4294967295|base.I64_extend_i32_u(g&1048575+1072079006)<<32), float64(-1))
	B = A
	C = base.F64_add(base.F64_mul(A, float64(1.9082149292705877e-10)), z)
	goto f
j:
	if 13830554455654793216 <= uint64(f) {
		goto o
	}
	if uint32(base.I32_wrap_i64(int64(uint64(f)>>31))) < 2034237440 {
		goto p
	}
	if 13822319959671308288 <= uint64(f) {
		goto d
	}
	d = b
	B = w
	C = w
	goto f
o:
	if base.F64_eq(b, float64(-1)) != 0 {
		E = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	i = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
p:
	i = b
	goto a
k:
	y = base.F64_add(base.F64_sub(b, h), x)
	goto l
m:
	z = base.F64_div(y, h)
	goto n
}
func Fn1492(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, K, s, L, t, h, N, u, O, v, w, x, y, P, z, i int32
	var j, A int32
	var Q, k, b, B, C, e, l, n, D, E, F, o, p, f, G, H float64
	var g float64
	var d, I, J, q int64
	r = 1
	K = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if K != r {
		goto f
	}
	h = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if N == 5 {
		goto g
	}
	u = 1
	m.StepsLeft = a - 1
	k = Fn699(m, h, u)
	c = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if base.F64_eq(k, k) != 0 {
		b = k
		goto d
	}
	v = u
	w = h
	x = 9
	y = 20
h:
	m.StepsLeft = a - 1
	Fn672(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	d = base.I64_reinterpret_f64(b)
	if d <= 4503599627370495 {
		goto i
	}
	if 9218868437227405311 < uint64(d) {
		H = b
		goto e
	}
	z = -1023
	I = int64(uint64(d) >> 32)
	if I != 1072693248 {
		goto j
	}
	if base.I32_wrap_i64(d) != 0 {
		q = d
		i = z
		j = 1072693248
		goto a
	}
	g = float64(0)
b:
	*(*float64)(unsafe.Add(c, uint32(l1))) = g
	m.StepsLeft = a
	return
f:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	c = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto h
	}
c:
	m.StepsLeft = a
	return
g:
	Q = *(*float64)(unsafe.Add(c, uint32(h)))
	b = Q
	goto d
e:
	g = H
	goto b
a:
	A = j + 614242
	B = base.F64_convert_i32_s(int32(uint32(A)>>20) + i)
	C = base.F64_mul(B, float64(0.30102999566361177))
	e = base.F64_add(base.F64_reinterpret_i64(q&4294967295|base.I64_extend_i32_u(A&1048575+1072079006)<<32), float64(-1))
	l = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(e, l)) & -4294967296)
	D = float64(0.4342944818781689)
	E = base.F64_mul(n, D)
	F = base.F64_add(C, E)
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	G = base.F64_add(base.F64_mul(o, base.F64_add(l, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(e, n), l))
	H = base.F64_add(F, base.F64_add(base.F64_add(E, base.F64_sub(C, F)), base.F64_add(base.F64_mul(G, D), base.F64_add(base.F64_mul(B, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(G, n), float64(2.5082946711645275e-11))))))
	goto e
k:
	J = base.I64_reinterpret_f64(base.F64_mul(b, float64(1.8014398509481984e+16)))
	q = J
	i = -1077
	j = base.I32_wrap_i64(int64(uint64(J) >> 32))
	goto a
i:
	if base.F64_eq(b, float64(0)) != 0 {
		goto l
	}
	if 0 <= d {
		goto k
	}
	g = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
l:
	g = base.F64_div(float64(-1), base.F64_mul(b, b))
	goto b
j:
	q = d
	i = z
	j = base.I32_wrap_i64(I)
	goto a
}
func Fn1493(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, f, p, g, c, q, h, r, i, j, k, l, s int32
	var t, d, n float64
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 5 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	d = Fn699(m, c, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		n = d
		goto b
	}
	i = h
	j = c
	k = 9
	l = 20
e:
	m.StepsLeft = a - 1
	Fn672(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_sqrt(n)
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
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*float64)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
}
func Fn1584(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, q, f, r, c, s, t, g, h, u, i, j, k, l, v int32
	var n, o, w, x, p int32
	d = 0
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != e {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn689(m, c, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	o = Fn4730(m, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	x = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if x&64 != 0 {
		goto f
	}
	p = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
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
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
f:
	p = 6
	goto g
}
func Fn1586(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, q, f, r, c, s, t, g, h, u, i, j, k, l, v int32
	var n, o, w, x, p int32
	d = 0
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != e {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn689(m, c, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	o = Fn4729(m, n, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	x = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if x&64 != 0 {
		goto f
	}
	p = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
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
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
f:
	p = 6
	goto g
}
func Fn1683(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q int32
	var r, s int64
	_ = p
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	i = *(*int32)(unsafe.Add(a, uint32(d-16)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 <= uint32(n) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	s = int64(uint64(r) >> 1)
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(s)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	p = Fn506(m, o, 8412558, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, e, f, d, g, h, j, k, l int32
	m.StepsLeft = a - 1
	c = Fn4981(m, l1, 2, 24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1 << 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = l0
	f = l1
	d = c + 16
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 0 {
			g = 1
			h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			j = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[92]))))
			*(*uint8)(unsafe.Add(b, uint32(d+g))) = uint8(j)
			k = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(h)>>4))+uint32(_consts[92]))))
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(k)
			e = e + g
			f = f - g
			d = d + 2
			continue
		}
		break
		break
	}
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(l)
	m.StepsLeft = a
	return c
}
func Fn1704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, d int32
	var s int64
	_, _, _ = f, i, o
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn1698(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[93]))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn1698(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, 12628684)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(c)))
	d = l0 + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i32_s(l1), base.F64_convert_i32_s(l0)), float64(1)), base.F64_mul(base.F64_convert_i64_u(int64(uint64(s)>>1)), float64(4.656612873077393e-10))))
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn1698(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 12628684, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto c
}
func Fn1755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, q, h, r, i, j, s, t, k, l, n int32
	var o, p, u, c, d float64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn288(m, e+16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i == 0 {
		goto c
	}
	j = i
	p = o
d:
	m.StepsLeft = a - 1
	u = Fn288(m, j+16, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = p
	d = u
e:
	if base.F64_ne(c, d) != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a
	return base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
c:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = o
	d = base.F64_convert_i32_s(t)
	goto e
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g != 0 {
		j = g
		p = base.F64_convert_i32_s(f)
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if q < f {
		goto g
	}
	h = -1
h:
	m.StepsLeft = a
	return h
g:
	h = 1
	goto h
a:
	m.StepsLeft = a
	return 0
f:
	if base.F64_lt(c, d) != 0 {
		goto i
	}
	k = 1
j:
	m.StepsLeft = a
	return k
i:
	k = -1
	goto j
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn4584(m, l1, f)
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
	w = Fn4580(m, l1, f)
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
	v = Fn4579(m, l1, f)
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
func Fn1778(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, u, t, 0, w, v)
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
	c = Fn1771(m, s, 0)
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
	g = Fn4584(m, c, x)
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
	Fn671(m, q, q)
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
	R = Fn4579(m, c, x)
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
func Fn1816(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, p, D, q, E, r, s, F, t, u, v, w, G, e, k int32
	var c, l, H, x, y, h, n, I, J, z, i, o, K, L, j, A int32
	var N, B, f, O, P, Q, d int32
	C = m.G0
	g = C - 16
	m.G0 = g
	p = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != p {
		goto c
	}
	s = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 7 {
		goto d
	}
	t = 1
	u = 9
	v = s
	w = 6
e:
	m.StepsLeft = b - 1
	Fn672(m, u, t, 0, w, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(c) < uint32(k) {
		goto h
	}
	l = c
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = H & 4
	if x != 0 {
		goto j
	}
	z = 1
	i = c
	o = c*24 + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == l {
		d = z
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+o))))
	if L != 0 {
		j = i
		A = z
		goto b
	}
	i = i + 1
	o = o + 24
	goto k
c:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		r = 0
		t = r
		u = p
		v = 0
		w = r
		goto e
	}
f:
	m.StepsLeft = b
	return
h:
	l = k
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto g
b:
	if uint32(k) <= uint32(j) {
		d = A
		goto a
	}
	if x != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = N + j*24
	f = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if f != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
n:
	d = 4
	goto a
j:
	y = 1
	h = c
	n = c<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		d = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+n))))
	if J != 0 {
		j = h
		A = y
		goto b
	}
	h = h + 1
	n = n + 16
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
		d = 262
		goto a
	}
	d = 6
	goto a
}
func Fn1817(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, k, v, N, w, O, x, y, P, z, A, B, C, Q, c, D int32
	var f, R, l, n, E, S, T, o, p, F, U, V, q, r, d, s int32
	var W, G, H, h, t, X, Y, I, i, u, Z, aa, j, J, ab, K int32
	var g, ac, ad, ae, e int32
	L = m.G0
	k = L - 16
	m.G0 = k
	v = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != v {
		goto e
	}
	y = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 7 {
		goto f
	}
	z = 1
	A = 9
	B = y
	C = 6
g:
	m.StepsLeft = b - 1
	Fn672(m, A, z, 0, C, B)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
i:
	m.G0 = k + 16
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	D = k + 12
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R&4 != 0 {
		goto j
	}
	o = f
	p = f*24 - 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto b
	}
	F = o - 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	if V == 0 {
		o = F
		p = p - 24
		goto k
	}
	q = F
c:
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(d) < uint32(r) {
		goto l
	}
	s = d
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = W & 4
	if G != 0 {
		goto n
	}
	I = 1
	i = d
	u = d*24 + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		e = I
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+u))))
	if aa != 0 {
		j = i
		J = I
		goto d
	}
	i = i + 1
	u = u + 24
	goto o
e:
	w = 1
	m.StepsLeft = b - 1
	Fn671(m, w, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		x = 0
		z = x
		A = v
		B = 0
		C = x
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	q = f
	goto c
j:
	l = f
	n = f<<4 - 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	E = l - 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+n))))
	if T == 0 {
		l = E
		n = n - 16
		goto p
	}
	q = E
	goto c
l:
	s = r
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto i
d:
	if uint32(r) <= uint32(j) {
		e = J
		goto a
	}
	if G != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = ab + j*24
	g = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if g != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
s:
	e = 4
	goto a
n:
	H = 1
	h = d
	t = d<<4 | 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == s {
		e = H
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+t))))
	if Y != 0 {
		j = h
		J = H
		goto d
	}
	h = h + 1
	t = t + 16
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn1829(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0&-9 - 1 {
	case 0:
		if l1 != 0 {
			a = 612
		} else {
			a = 613
		}
		return a
	case 1:
		if l0&8 != 0 {
			if l1 != 0 {
				b = 614
			} else {
				b = 615
			}
			return b
		}
		if l1 != 0 {
			c = 616
		} else {
			c = 617
		}
		return c
	default:
		if l1 != 0 {
			g = 624
		} else {
			g = 625
		}
		return g
	case 4:
		if l1 != 0 {
			f = 622
		} else {
			f = 623
		}
		return f
	case 5:
		if l0&8 != 0 {
			if l1 != 0 {
				d = 618
			} else {
				d = 619
			}
			return d
		}
		if l1 != 0 {
			e = 620
		} else {
			e = 621
		}
		return e
	}
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn1895(m, l0, l1, l2, l3)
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
func Fn1897(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var g, k, a, b, e, h, l, i, j, n, o, f, p int32
	g = 0
	k = *(*int32)(unsafe.Add(d, uint32(l0)))
	a = k + 32
	b = l1
	e = l1<<2 + 8
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = 0
	if base.B2i32(a == h)|base.B2i32(b < 1018) != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, uint32(a)))
	if l == 1018 {
		goto d
	}
	i = 1
e:
	j = 0
	if base.B2i32(i == j)|base.B2i32(b < j) != 0 {
		f = g
		goto a
	}
	n = *(*int32)(unsafe.Add(d, uint32(a)))
	if n <= b {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(d, uint32(a+e)))
	f = o
a:
	m.StepsLeft = c
	return f
d:
	p = *(*int32)(unsafe.Add(d, uint32(a)+4))
	a = p
	b = b - 1018
	e = e - 4072
	goto b
c:
	i = base.B2i32(a != h)
	goto e
}
func Fn1904(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, h, c, d, d, d)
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
	Fn1902(m, f, 1)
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
	Fn671(m, g, -1)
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
func Fn1906(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, h, c, d, d, d)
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
	Fn1905(m, f, 1)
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
	Fn671(m, g, -1)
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
func Fn1917(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, e, l, n, f, g, h int32
	i = *(*int32)(unsafe.Add(a, _consts[96]))
	if i == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	c = Fn4957(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, c, 16, 131, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	l = *(*int32)(unsafe.Add(a, _consts[96]))
	if l != 0 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = c
	f = c
	g = 1
e:
	*(*int32)(unsafe.Add(a, _consts[97])) = g
	h = f
d:
	m.StepsLeft = b
	return h
f:
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	f = n
	g = d + 1
	goto e
b:
	d = *(*int32)(unsafe.Add(a, _consts[97]))
	if d != 0 {
		goto f
	}
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn1942(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, g, j, k, e, l, n, f, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if l == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, f)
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
d:
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
f:
	m.StepsLeft = a - 1
	Fn10608(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 648
	*(*int32)(unsafe.Add(a, uint32(l0))) = 649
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
	j = Fn4988(m, l1, l2)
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
	h = Fn4989(m, l1, l2)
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
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, q, r, e, b, h, i, g, j, f, k, l, s, t, n, o int32
	var p, u, v, w, x, y int32
	_ = w
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == -1 {
		goto b
	}
c:
	e = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != 0 {
		goto e
	}
	if l4 != 0 {
		goto f
	}
g:
	if l5&2 != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + e
	m.StepsLeft = c
	return 2
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	f = g
a:
	if f == 0 {
		goto k
	}
	l = f
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b != n {
		goto n
	}
o:
	e = e + t
	goto d
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	f = i
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto m
	}
	l = k
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		goto p
	}
	p = l3
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	goto o
p:
	p = o
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	w = Fn3139(m, l0, u+v, 0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto i
	}
	m.StepsLeft = c
	return 0
}
func Fn1982(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, e, j, k, l, n, o int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = g
	d = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4563(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if n == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
f:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if j == 1 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = c + (f<<1&8 ^ 24)
	d = d - 1
	goto e
h:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn10608(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2025(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, n, p, 0, o, l)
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
	u = *(*int32)(unsafe.Add(b, _consts[99]))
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
	Fn671(m, j, j)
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
	K = Fn2023(m, J-56, h)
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
	F = Fn4717(m, t, u)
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
	Fn678(m, 1, 8443300, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2070(m *base.Module, l0 int32) int32 {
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
	j = Fn10588(m, g, i)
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
	d = Fn4978(m, c&-8+24)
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
func Fn2079(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2082(m, l0, d, c+12)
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
	h = Fn2082(m, l0, 64, c+12)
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
func Fn2095(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, i, j, e, k, l, n, o, f, g, p, q int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != l0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(j-16180) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if e != 0 {
		goto b
	}
	f = c
	g = d
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, p, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
a:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, k, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		f = o
		g = n
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn2201(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9406752, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, 9406752, c)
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
func Fn2219(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, n, d, f, o, g, p, h, q, i, r, j, k, s, l, e int32
	if base.B2i32(l0 == 0)|base.B2i32(uint32(l1) <= uint32(l0)) != 0 {
		goto b
	}
	a = l0 + 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(a) {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a-2))))
	if n == 37 {
		goto d
	}
e:
	a = a + 1
	goto c
a:
	m.StepsLeft = c
	return e
b:
	e = 0
	goto a
d:
	d = 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(a-d))))
	if uint32((f-97)&255) < 6 {
		e = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32((o-97)&255) < 6 {
		e = d
		goto a
	}
	g = (f - 48) & 255
	if uint32(g) <= 54 {
		goto f
	}
	h = 0
g:
	q = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	i = (q - 48) & 255
	if uint32(i) <= 54 {
		goto h
	}
	j = 0
i:
	k = h<<4 + j - 45
	if uint32(k) <= 81 {
		goto j
	}
	l = 0
k:
	if l != 0 {
		e = d
		goto a
	}
	goto e
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[101]))))
	h = p
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[101]))))
	j = r
	goto i
j:
	s = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[102])))
	l = s
	goto k
}
func Fn2226(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if h == c {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	if i == 0 {
		e = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[105]))
	if j == 0 {
		e = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	if k == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[100]))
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
	o = Fn2225(m, l0, d+12, 9406752)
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
	Fn2216(m, l0, q, 9406752)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = 3
	goto b
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, c, o, p, q, b int32
	switch l1 - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
f:
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(b)
	goto f
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 4
	o = l + n<<(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = p + q<<(uint(c)%32)
	goto a
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = j + k<<4
	goto a
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = g + h<<4
	goto a
b:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = e
	goto a
}
func Fn2242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, f, g, d, k, l, n int32
	_ = j
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, 9406752, 1, 16)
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
	e = *(*int32)(unsafe.Add(a, _consts[107]))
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
func Fn2259(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, l, g, n, c, o, x, h, e, p, f int32
	var i, y, j, z, q, k, A, B, d, C, D, E, F, G int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l1
	s = 9406752
	t = *(*int32)(unsafe.Add(a, _consts[103]))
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
	i = Fn2236(m, f, n, c)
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
	Fn2233(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn2236(m, f, i+1, c)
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
	Fn2233(m, f, g+q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn2236(m, f, j+q, c)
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
	Fn2233(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn2236(m, f, k+1, c)
	a = m.M
	b = m.StepsLeft
	if B != c {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2233(m, f, g+3)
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
	E = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, 9406752, D)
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
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, f, g, n, o, p, c, q, r, h, i, s, t int32
	var u, d int32
	_ = t
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = f + 16
	n = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	o = Fn2261(m, l0, g, g+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		h = 8591330
		i = 12710952
		goto e
	default:
	}
	m.StepsLeft = a - 1
	q = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = -1
		goto b
	}
	h = 8551750
	i = 12710928
e:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	t = Fn506(m, s, h, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	k = Fn2261(m, l0, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, k, l, h, n, o, c, p, q, i, j, r, s, t int32
	var d int32
	_ = s
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 0 {
		goto c
	}
	h = e + 16
	m.StepsLeft = a - 1
	n = Fn2271(m, l0, h, h+f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		i = 8591298
		j = 12710952
		goto e
	default:
	}
	m.StepsLeft = a - 1
	p = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		d = -1
		goto b
	}
	i = 8519321
	j = 12710928
e:
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	s = Fn506(m, r, i, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	g = 0
	m.StepsLeft = a - 1
	k = Fn2271(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, f, g, n, o, p, c, q, r, h, i, s, t int32
	var u, d int32
	_ = t
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = f + 16
	n = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	o = Fn2273(m, l0, g, g+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		h = 8591099
		i = 12710952
		goto e
	default:
	}
	m.StepsLeft = a - 1
	q = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = -1
		goto b
	}
	h = 8393530
	i = 12710928
e:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	t = Fn506(m, s, h, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	k = Fn2273(m, l0, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, f, g, n, o, p, c, q, r, h, i, s, t int32
	var u, d int32
	_ = t
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = f + 16
	n = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	o = Fn2274(m, l0, g, g+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		h = 8591196
		i = 12710952
		goto e
	default:
	}
	m.StepsLeft = a - 1
	q = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = -1
		goto b
	}
	h = 8416643
	i = 12710928
e:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	t = Fn506(m, s, h, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	k = Fn2274(m, l0, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2316(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4648(m, c+8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
e:
	p = *(*int32)(unsafe.Add(b, _consts[4]))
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
	Fn4565(m, l1)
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
	l = Fn780(m, c, l1)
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
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	_ = t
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
		goto b
	}
	if k != -1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[108]))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[110])))
	s = *(*int32)(unsafe.Add(a, uint32(q+r)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	t = Fn527(m, p, 0, 8578799, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5007(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, g, n, c, o, h, p, i, q, j, d, k, e int32
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn2326(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = a - 1
	g = Fn2327(m, f, l1+4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2333(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	if c != 0 {
		goto e
	}
	d = 3
f:
	if d != 0 {
		e = d
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = k
	e = k
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 3
d:
	m.StepsLeft = a
	return 9
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn2326(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	i = Fn2342(m, h, 512, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	j = 0
h:
	d = j
	goto f
g:
	j = i
	goto h
}
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, i, j, e, k, f, g, l, h, n, o int32
	b = l2
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + d
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		j = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + d
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(b)
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(b)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h+n))) = uint8(o)
	return
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn2323(m, f, g)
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + c>>1<<2
	m.StepsLeft = a
	return d + c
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
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn2323(m, l0, f)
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
	n = Fn2325(m, l0)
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
	d = Fn2322(m, f)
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
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn2564(m, c, b, l2)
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
	g = Fn2564(m, c, b, l2)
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
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, h, d, o, e, p, q, i, j, r, k, l, s, t int32
	var u, v, f int32
	n = l2
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 4294967293 < uint32(c) {
		f = g
		goto a
	}
	h = c + 2
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if uint32(o) < uint32(h) {
		goto b
	}
	i = d
	j = c
c:
	*(*uint8)(unsafe.Add(a, uint32(j+i))) = uint8(n)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 1
	l = r + k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = u + v - k
a:
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b - 1
	e = Fn2360(m, l1, d, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if e == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = e
	j = q
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn2596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, k, l, n, e, g, h, c, o, i, j int32
	f = *(*int32)(unsafe.Add(b, _consts[111]))
	if f == 0 {
		goto c
	}
	h = f
d:
	m.StepsLeft = a - 1
	c = Fn2364(m, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	j = i
e:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a - 1
	d = Fn2324(m, 1, 16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[111])) = d
	if d != 0 {
		goto f
	}
	e = 3
g:
	if e != 0 {
		j = e
		goto e
	}
	g = *(*int32)(unsafe.Add(b, _consts[111]))
	if g == 0 {
		goto b
	}
	h = g
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	l = Fn2362(m, d, 5, 12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto g
}
func Fn2605(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, i, f, j, k, g, l, n, o, p, h int32
	var q int64
	_ = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		g = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) < uint32(e) {
		goto e
	}
	f = e + 1
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, d, c, f)
b:
	m.StepsLeft = b
	return 0
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	n = Fn2568(m, l1, l2, g, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		goto f
	}
	h = 2
g:
	m.StepsLeft = b
	return h
e:
	m.StepsLeft = b - 1
	Fn2570(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = k
	goto a
d:
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	goto b
c:
	m.StepsLeft = b
	return 0
f:
	h = 0
	goto g
}
func Fn2609(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2589(m, l1)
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
	c = Fn2358(m, j, k+1)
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
func Fn2625(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, e, c, n, d, f, o, p, i, q, r, s, t, u, j int32
	var g, v, k int32
	h = 0
	l = m.G0
	e = l - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, _consts[111]))
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = h
	f = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != n {
		goto b
	}
	k = d
c:
	if c != 0 {
		goto d
	}
e:
	m.G0 = e + 16
	m.StepsLeft = a
	return k
b:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = o + p*f
	q = *(*int32)(unsafe.Add(b, uint32(i)+8))
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	s = Fn2629(m, l0, q, r, e+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if d != 0 {
		goto g
	}
	j = u
h:
	if s != 0 {
		goto i
	}
	g = d
j:
	v = *(*int32)(unsafe.Add(b, _consts[108]))
	if v == 0 {
		d = g
		f = f + 1
		goto a
	}
	k = g
	goto c
f:
	m.StepsLeft = a
	return 0
g:
	j = d
	goto h
i:
	g = j
	goto j
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	goto e
}
func Fn2641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, e, f, g, d, h, p, q, c, i, j, k, l, r, s, t int32
	var u, n int32
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if o == 6 {
		goto b
	}
	d = 8762000
	h = 0
c:
	m.StepsLeft = a - 1
	Fn2586(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = m.G0
	c = q - 32
	m.G0 = c
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(i)
	if d != 0 {
		goto d
	}
	j = c + 11
e:
	if d != 0 {
		goto f
	}
	k = 0
g:
	l = 1
	m.StepsLeft = a - 1
	r = Fn2594(m, l0, i, j, k, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 12710528 {
		goto h
	}
i:
	m.G0 = c + 32
	if r != 0 {
		goto j
	}
	n = 0
k:
	m.StepsLeft = a
	return n
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f != 0 {
		goto l
	}
	g = 8762000
m:
	d = g
	h = f
	goto c
l:
	g = e + 16
	goto m
a:
	m.StepsLeft = a
	return 0
d:
	j = d
	goto e
f:
	k = h
	goto g
h:
	m.StepsLeft = a - 1
	Fn2587(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn2636(m, l2, 8551843)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = -1
	goto k
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, i, e, j, k, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[112]))
	f = k
	g = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.StepsLeft = b
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(j)
	f = d
	g = 262
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, e, h, c)
	goto e
}
func Fn2714(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, p, f, q, c, r, s, g, h, t, i, j, k, l, u int32
	var n, v, o, w int32
	d = 0
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn689(m, c, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = 0
	m.StepsLeft = a - 1
	Fn2673(m, l0, l1, n, v-8, 1, o, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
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
	q = m.ExcPending
	if q == 0 {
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
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	n = s
	goto b
}
func Fn2752(m *base.Module, l0 int32) int32 {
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
	Fn4364(m, c, l0)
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
	Fn4630(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn5007(m)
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
	Fn4369(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2753(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, d, k, l, n, o, p, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, e, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	l = Fn4536(m, 12710856, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	f = p - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	if l != 0 {
		goto c
	}
	g = -1
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	g = 0
	goto d
}
func Fn2788(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d int32
	var j, k int64
	m.StepsLeft = b - 1
	c = Fn1369(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	if f != -1 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
	d = 65534
	*(*int32)(unsafe.Add(a, _consts[113])) = d
	*(*int32)(unsafe.Add(a, _consts[114])) = d
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[114]))
	if g != -1 {
		goto e
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, _consts[113])) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, _consts[114])) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*uint32)(unsafe.Add(a, _consts[115])) = uint32(j)
	k = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, _consts[116])) = k
	m.StepsLeft = b
	return
}
func Fn2809(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn4671(m, g)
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
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, d, d, d, d)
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
func Fn2820(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, f, h, d, i, j, e, k, l, c, n, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch j - 4 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, d, d, d, d)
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
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	k = int32(*(*int8)(unsafe.Add(b, uint32(e)+16)))
	if 57 < k {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = 0
	m.StepsLeft = a - 1
	n = Fn4653(m, e+16, l, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn2825(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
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
	v = *(*int32)(unsafe.Add(b, _consts[117]))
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
func Fn2828(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, s, j, t, d, u, v, k, l, w, n, o, p, q, x int32
	var e, y, c, f, g, z, A, r int32
	h = 0
	i = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != i {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn689(m, d, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = d
	o = 9
	p = k
	q = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, o, p, 0, q, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = -1
	f = e + 16
	g = y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c ^ -1
	m.StepsLeft = a
	return
c:
	j = 1
	m.StepsLeft = a - 1
	Fn671(m, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
g:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	A = *(*int32)(unsafe.Add(b, uint32((z^c)&255<<2)+uint32(_consts[118])))
	r = 1
	c = A ^ int32(uint32(c)>>8)
	f = f + r
	g = g - r
	goto f
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn2842(m, l0, l1, b+g+499, l3, c, l4, l5, c-g, c, l8, c)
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
func Fn2845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, l, n, o, p, e, d, c, h, q, i, r, j int32
	var s int64
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	g = Fn4981(m, k, 16, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = p
	d = o
	c = f
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 0 {
			h = d + 8
			q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			if q != 0 {
				i = g + c<<4
				r = *(*int32)(unsafe.Add(b, uint32(h)))
				*(*int32)(unsafe.Add(b, uint32(i)+8)) = r
				s = *(*int64)(unsafe.Add(b, uint32(d)))
				*(*int64)(unsafe.Add(b, uint32(i))) = s
				j = c + 1
			} else {
				j = c
			}
			e = e - 1
			d = d + (n<<1&8 ^ 24)
			c = j
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return g
}
func Fn2933(m *base.Module, l0 int32) {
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
	I = Fn10588(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g != I {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, _consts[119])) = 28
c:
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn10608(m, V)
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
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4930(m, d)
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
	x = Fn10588(m, c, 61)
	b = m.M
	a = m.StepsLeft
	if c != x {
		goto m
	}
n:
	m.StepsLeft = a - 1
	P = Fn10463(m, c)
	b = m.M
	a = m.StepsLeft
o:
	goto c
p:
	m.StepsLeft = a - 1
	Fn10441(m)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, _consts[120]))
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
	Q = Fn10598(m, c, A, y+1)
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
	r = *(*int32)(unsafe.Add(b, _consts[121]))
	if r == e {
		goto s
	}
	m.StepsLeft = a - 1
	s = Fn10607(m, F)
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
	Fn10608(m, r)
	b = m.M
	a = m.StepsLeft
	j = s
v:
	*(*int32)(unsafe.Add(b, _consts[121])) = j
	*(*int32)(unsafe.Add(b, _consts[120])) = j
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
	Fn10608(m, 0)
	b = m.M
	a = m.StepsLeft
	goto g
s:
	m.StepsLeft = a - 1
	G = Fn10610(m, r, F)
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
	Fn10441(m)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, _consts[120]))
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
	T = Fn10598(m, g, l, u)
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
	Fn10608(m, i)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn2959(m *base.Module, l0 int32) int32 {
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
	d = Fn4963(m)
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
	Fn3205(m, f, q, r, g, j, i, g, g)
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
func Fn2982(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, g, l, c, n, o, d, p, q, e, r, s, f int32
	var t, u int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if l&4 == 0 {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c, o, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	e = c
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	m.StepsLeft = b - 1
	Fn3205(m, e, r, s, f, k, j, f, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(u)
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn3039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, y, c, o, p, h, d, i, e, j, q, z, A, k, r, s int32
	var t, l, n, B, C, D, u, v, E, F, G, H, I, J, K, w int32
	var x, L, g int32
	f = 0
	y = m.G0
	c = y - 272
	m.G0 = c
	o = 8682370
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if p != 0 {
		goto d
	}
	t = o
e:
	l = t
	n = 0
c:
	m.StepsLeft = a - 1
	B = Fn10497(m, n)
	b = m.M
	a = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	D = Fn10497(m, C)
	b = m.M
	a = m.StepsLeft
	if B-D != 0 {
		goto f
	}
	u = 7
g:
	v = l1 + u
	m.StepsLeft = a - 1
	E = Fn1424(m, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn10452(m, v)
	b = m.M
	a = m.StepsLeft
	if G == -1 {
		goto h
	}
	w = 1
	x = 0
	m.StepsLeft = a - 1
	Fn2994(m, w, x, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = w
b:
	m.G0 = c + 272
	m.StepsLeft = a
	return g
d:
	h = l1 + 1
	d = o
	i = 6
	e = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = 0
	if base.B2i32(j == q)|base.B2i32(i == q) != 0 {
		l = d
		n = e
		goto c
	}
	if e != j {
		goto j
	}
k:
	k = 1
	r = d + k
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if s != 0 {
		h = h + k
		d = r
		i = i - k
		e = s
		goto i
	}
	t = r
	goto e
j:
	m.StepsLeft = a - 1
	z = Fn10497(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	if z != A {
		l = d
		n = e
		goto c
	}
	goto k
f:
	u = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	if l2&8 == 0 {
		g = f
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[119]))
	m.StepsLeft = a - 1
	I = Fn824(m, H, c+16, 256)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	Fn3057(m, l0, l3, l2, 2, 1, 24, 8461360, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = f
	goto b
}
func Fn3053(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, j, k, l, c, n, o, f, g, h, p, i, q int32
	_ = k
	e = *(*int32)(unsafe.Add(a, _consts[122]))
	if e != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[123]))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[122])) = e - 1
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
	Fn3051(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	goto c
d:
	k = 12712332
	l = *(*int32)(unsafe.Add(a, _consts[124]))
	c = l - 1
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(n) < uint32(c) {
		goto h
	}
	f = 0
i:
	g = f
j:
	*(*int32)(unsafe.Add(a, _consts[123])) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return
h:
	if !(uint32(c) <= 8) {
		o = *(*int32)(unsafe.Add(a, _consts[126]))
		f = o + c*12 - 108
		goto i
	}
	g = c*12 + 12712340
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = p
	goto f
g:
	m.StepsLeft = b
	return
}
func Fn3114(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, j, k, c, d, l, e, n, f, g int32
	h = *(*int32)(unsafe.Add(a, _consts[127]))
	i = *(*int32)(unsafe.Add(a, _consts[128]))
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	k = *(*int32)(unsafe.Add(a, _consts[130]))
	c = j
	d = k
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
			if l == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				n = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if n != i {
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(e)+16))
					g = 0
					*(*int32)(unsafe.Add(a, uint32(f)+100)) = g
					*(*int32)(unsafe.Add(a, uint32(f)+88)) = g
				}
			}
			c = c + (h<<1&8 ^ 24)
			d = d - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 0
}
func Fn3140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = 8558174
h:
	i = *(*int32)(unsafe.Add(c, uint32(b)))
	j = *(*int32)(unsafe.Add(c, uint32(i)+12))
	*(*int32)(unsafe.Add(c, uint32(d))) = j
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, g, d)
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
	g = 8486737
	goto h
i:
	m.StepsLeft = a
	return 0
}
func Fn3149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, i, g, h, j, q, k, l, n, r, d, s, t, u, e int32
	var v, w, o, f int32
	p = m.G0
	c = p - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	g = l0
	h = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	q = Fn10485(m, j)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto f
	}
g:
	l = 1
	g = g + l
	h = h - l
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
h:
	if n == -1 {
		f = -1
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	t = Fn4536(m, 12712460, d, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto i
	}
	e = -1
j:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if v&64 != 0 {
		f = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	o = w - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	f = e
	goto a
c:
	goto h
e:
	n = 0
	goto c
f:
	k = j - 43
	if base.B2i32(3 < uint32(k))|base.B2i32(k == 1) != 0 {
		n = -1
		goto c
	}
	goto g
b:
	m.StepsLeft = a
	return 0
i:
	e = 0
	goto j
}
func Fn3181(m *base.Module, l0 int32) {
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
	Fn4630(m, h)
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
	Fn4646(m, c)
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
func Fn3193(m *base.Module, l0 int32) int32 {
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
	d = Fn4953(m)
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
	h = Fn4756(m, g, c)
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
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, h, e, i, j, k, l int32
	_ = g
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = d
	m.StepsLeft = a - 1
	g = Fn4444(m, b+24, d, l1, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if l0&512 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8461360, b)
	c = m.M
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
b:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = e
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8461360, b+16)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn4930(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return
}
func Fn3223(m *base.Module, l0 int32) {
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
	q = Fn4537(m, g, i, c-8)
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
	o = Fn4559(m, g, i)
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
func Fn3245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, d, e, f, j, c, g, k, b, l, h int32
	var n int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&65280 == 0 {
		b = l2
		goto a
	}
	if d&255 == 10 {
		goto c
	}
	c = l2
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	b = c
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0+l1<<4)+48)) = n
	h = l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<4)+56)) = h
	return
b:
	h = 1
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = e + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if j == 0 {
		b = f
		goto a
	}
	c = f
	goto d
}
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4681(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4681(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, k, e, l, n, o, p, f, g, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + h
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = base.I32_rem_s(o, e)
	f = p
b:
	g = l0 + k
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	q = Fn3321(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a - 1
	l = Fn3323(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn3324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, e, l, n, o, p, f, g, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = base.I32_rem_s(o, e)
	f = p
b:
	g = l0 + k
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	q = Fn3321(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a - 1
	l = Fn3323(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn3325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, l, e, n, o, p, q, f, g, r, s int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + h
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if k != 4 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = base.I32_rem_s(p, e)
	f = q
b:
	g = l0 + l
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	r = Fn3321(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a - 1
	n = Fn3323(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4678(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4678(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn4688(m, l0+i, d)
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
	Fn4646(m, q)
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = 12715888
		goto d
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4684(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3568(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3569(m, l0+16, h, e, l1, l0)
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
	Fn4646(m, q)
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
func Fn3573(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3572(m, l0+16, l0+g, c, l1, l0)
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
	return q + 56
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3576(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3561(m, l0+h, i, e, l1, l0)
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
	Fn4646(m, r)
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
func Fn3579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, l, d, n, e, o, f, p, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3564(m, l0+h, l0+g, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r + 56
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, c, k, l, n, o, p, d, q, f, r, g, s, t int32
	var u, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	n = Fn4671(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
d:
	m.StepsLeft = b
	return h + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	h = l1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3643(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4671(m, c)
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
	Fn3263(m, l0)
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
func Fn3690(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn4551(m, j, c)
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
	Fn3260(m)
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
	Fn4646(m, q)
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
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, d, e, f, g, k, l, n, o, p, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch j - 8 {
	case 0:
		f = c
		goto b
	default:
	case 2:
		goto d
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
e:
	if e != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, g, k, l+n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if e != 8 {
		goto e
	}
	f = d + 8
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn3908(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, e, i, j, k, l, n, o, p, q, r, c int32
	_, _, _ = f, j, p
	f = 12716224
	g = *(*int32)(unsafe.Add(a, _consts[131]))
	d = g + 1
	*(*int32)(unsafe.Add(a, _consts[131])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(d) < uint32(h) {
		c = l1
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = e
	i = *(*int32)(unsafe.Add(a, _consts[132]))
	if i == e {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 12621512
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 12621512
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = r
a:
	m.StepsLeft = b
	return c + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn3940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, e, j, f, k, l, n, g, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + i
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch d - 6 {
	case 0:
		f = c
		goto c
	case 1, 2, 3:
		goto a
	case 4:
		goto e
	default:
	}
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3263(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		goto d
	}
a:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8526454, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p
c:
	m.StepsLeft = a - 1
	Fn3938(m, h, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if j != 6 {
		goto a
	}
	f = e + 8
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn3980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, c, k, l, g, h, n, o, d, e, p, i, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = f + j
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 1
	if int32(uint32(l)>>(uint(g<<(uint(h)%32)+6)%32))&h != 0 {
		m.StepsLeft = b - 1
		n = Fn3978(m, l0, l1, g, c)
		a = m.M
		b = m.StepsLeft
		o = m.ExcPending
		if o != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if i&65280 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	} else {
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn4013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, c, n, h, i, o, j, e, p, q, r, s, f, t, u int32
	var v, g, w, x, y, z, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 7 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	g = Fn4014(m, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = x
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = z + 28
	goto f
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 10 {
		goto g
	}
	j = c
	e = h
h:
	if e == 0 {
		goto i
	}
	if e == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	f = s
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8557714, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = o
	goto h
i:
	f = 8510066
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = r + 16
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4064(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[133]))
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
	A = Fn10583(m, e+16, c+16, q)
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
	D = Fn4760(m, j, l, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn4090(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4464(m, 8, 8537232, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3900(m, c, e, 1, l1, l0)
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
	Fn3782(m, f, g, 1, l1, l0)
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
func Fn4092(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4464(m, 8, 8537232, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3900(m, c, e, 8, l1, l0)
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
	Fn3782(m, f, g, 8, l1, l0)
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
func Fn4135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, e, f, l, g, n, o, p, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 2 <= uint32(i) {
		goto a
	}
	h = l1 + 28
b:
	m.StepsLeft = b
	return h
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + k
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if f&65280 != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if n != 1 {
		h = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	m.StepsLeft = b
	return o
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn4143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4701(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4701(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4185(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, f, C, D, g, b, E, d, F, G, H, h, i, j, I int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch k - 1 {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	default:
		g = 0
	}
j:
	b = g
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto k
	}
	h = 6
	i = b
l:
	j = l0 + E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c
	return I + 28
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	B = Fn94(m, A)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if B != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+192))
	g = D
	goto j
h:
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+184))
	b = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+120))
	b = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+180))
	b = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+176))
	b = r
	goto a
c:
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+172))
	b = p
	goto a
b:
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+168))
	b = n
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(f)+188))
	b = C
	goto a
k:
	m.StepsLeft = c - 1
	d = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		G = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(G)
		J = *(*int64)(unsafe.Add(a, _consts[135]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
		H = *(*int32)(unsafe.Add(a, _consts[136]))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
		h = 262
		i = d
		goto l
	}
	m.StepsLeft = c
	return 0
}
func Fn4321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e + 1
	if c < e {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
		g = 1105199104
		h = 0
		i = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = k
		h = c
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn4325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e - 1
	if e <= c {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
		g = -1042284544
		h = 2097152
		i = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = k
		h = c
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn4342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, i, j, k, l, n, c, d, o, p, e, g, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(i)>>(uint(j<<1+6)%32))&3 != 0 {
		m.StepsLeft = b - 1
		k = Fn3679(m, l0, l1)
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
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = f + p
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if g&65280 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	} else {
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn4347(m *base.Module, l0 int32) {
	a := m.M
	var h, o, i, p, q, r, s, t, u, b, v, w, e, x, y, d int32
	var z, f, A, j, k, B, C, D, E, l, g, n, F, c, G int32
	var H int64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[137]))))
	i = *(*int32)(unsafe.Add(a, _consts[138]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+h<<2)+2)))
	if p&128 == 0 {
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		if uint32(r) <= uint32(q) {
		} else {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
			*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(t)
			*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(s)
			H = *(*int64)(unsafe.Add(a, uint32(l0)+4))
			*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(H, int64(32))
		}
	}
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	b = *(*int32)(unsafe.Add(a, uint32(i+o<<2)))
	if b&65536 != 0 {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[140])))
		e = w
	} else {
		e = 0
	}
	if b&131072 != 0 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[140])))
		d = y + e*5
	} else {
		d = e
	}
	if uint32(b) < 262144 {
		c = d
	} else {
		if b&524288 != 0 {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
			f = d<<1 | base.B2i32(z != 0)
			A = *(*int32)(unsafe.Add(a, _consts[141]))
			if A != -1 {
				j = f + 2
			} else {
				j = f
			}
			if int32(uint32(b&33554432)>>25) != 0 {
				k = j
			} else {
				k = f
			}
			c = k
		} else {
			if b&1048576 != 0 {
				B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				c = d<<1 | base.B2i32(uint32(B) < 13)
			} else {
				if b&262144 != 0 {
					C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
					D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[140])))
					c = D + d*5
				} else {
					if b&16777216 != 0 {
						E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						l = 1
						c = E&l | d<<(uint(l)%32)
					} else {
						if b&2097152 != 0 {
							g = d * 3
							n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
							if n != 34 {
								if n != 18 {
									c = g
								} else {
									c = g + 1
								}
							} else {
								c = g + 2
							}
						} else {
							if b&33554432 == 0 {
								c = d
							} else {
								F = *(*int32)(unsafe.Add(a, _consts[141]))
								c = d<<1 | base.B2i32(F != -1)
							}
						}
					}
				}
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(u+(c+b&65535)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	return
}
func Fn4350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, d, s, t, u, e, f, g, h, F, G, v, w, i int32
	var H, I, c, x, y, J, z, A, B, j, k, l, n, K, L, C int32
	var D, o, N, O, P, E int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+260))
	d = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p == d {
		goto e
	}
	c = p
	x = q
f:
	y = *(*int32)(unsafe.Add(a, uint32(x)+264))
	J = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if c != J {
		goto a
	}
	z = 16
	A = l0 + z
	B = y + z
	if A == B {
		goto g
	}
	j = A
	k = B
	l = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	n = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[7]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[7]))))
	if C == D {
		j = j + n
		k = k + n
		l = l - n
		goto h
	}
	o = C - D
b:
	if o != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return N
c:
	m.StepsLeft = b
	return E
e:
	s = 16
	t = l0 + s
	u = r + s
	if t == u {
		goto j
	}
	e = t
	f = u
	g = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto l
	}
	h = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[7]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[7]))))
	if v == w {
		e = e + h
		f = f + h
		g = g - h
		goto k
	}
	i = v - w
d:
	if i == 0 {
		E = l1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = I
	x = H
	goto f
j:
	i = 0
	goto d
l:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
a:
	m.StepsLeft = b - 1
	O = Fn3209(m, l0, 0, 128)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	E = O
	goto c
g:
	o = 0
	goto b
i:
	o = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto b
m:
	m.StepsLeft = b
	return 0
}
func Fn4362(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	b = Fn4978(m, (e-int32(uint32(f^-1)>>30)&1)<<4+48)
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
	Fn4368(m, b)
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
func Fn4363(m *base.Module, l0 int32, l1 int32) {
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
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, e, j, k, c, l, n, o, p, q, r, d, s, t int32
	var g, u, v, w int32
	m.StepsLeft = a - 1
	h = Fn4401(m, l0)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		c = 1
		goto a
	}
	f = 0
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	e = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if e == l3 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if j&-1073741824 == 1073741824 {
		goto d
	}
e:
	c = 1
a:
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = q + 1
	r = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn3205(m, l2, l3, r, l4, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = t - 1
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	if g == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4630(m, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	k = Fn4373(m, e)
	b = m.M
	a = m.StepsLeft
	if k == l3 {
		c = f
		goto a
	}
	goto e
f:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if l&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	Fn4407(m, o, l1, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return c
	}
b:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn4369(m, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return c
}
func Fn4426(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		e = 8540116
	} else {
		e = 8581714
	}
	if d&1 != 0 {
		f = 8606182
	} else {
		f = e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l2 != 0 {
		g = l2 + 4
	} else {
		g = 12714048
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	if l2 != 0 {
		h = 8721650
	} else {
		h = 8549784
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8619306, b)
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
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var j, v, w, x, y, k, l, e, f, z, A, n, o, p, q, c int32
	var g, B, d, C, D, E, F, r, h, G, s, t, u, i, H, I int32
	var J int32
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	j = base.I32_ctz(l0)
	if base.B2i32(14 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&30671 == 0) != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if v != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.B2i32(y != 0) == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	if k != 0 {
		goto g
	}
	l = 12716208
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto j
	}
k:
	l = e + 32
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	i = u
	goto b
f:
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	x = *(*int32)(unsafe.Add(a, _consts[144]))
	i = x
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	if p == -1 {
		goto n
	}
	s = p
o:
	t = s
p:
	i = t
	goto b
g:
	n = k
q:
	o = n
	goto d
r:
	A = *(*int32)(unsafe.Add(a, uint32(f)+104))
	n = A
	goto q
i:
	o = 0
	goto d
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z != 1 {
		goto r
	}
	goto k
n:
	q = 12716208
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto u
	}
v:
	q = c + 32
	goto s
w:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if E != 149 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	if r != 0 {
		h = r
		goto e
	}
c:
	h = d
e:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = G
	goto o
t:
	t = 0
	goto p
u:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 1 {
		goto w
	}
	goto v
x:
	C = *(*int32)(unsafe.Add(a, uint32(g)+68))
	h = C
	goto e
l:
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+44))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto m
}
func Fn4475(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, j, k, l, n, d, f, w, e, x, y int32
	var z, A, o, g, B, p, q, h, i, C, D, E int32
	_ = C
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if s != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.B2i32(v != 0) == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto f
	}
	k = 8614188
g:
	l = *(*int32)(unsafe.Add(a, _consts[145]))
	if l == -1 {
		goto h
	}
	p = l
i:
	q = p
j:
	h = k
	i = q
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	C = Fn4445(m, c+12, 0, 8460570, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return E
d:
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	h = t + 16
	i = u
	goto b
e:
	h = 8483349
	i = 0
	goto b
f:
	k = j + 16
	goto g
h:
	n = 12716208
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto n
	}
o:
	n = d + 32
	goto l
p:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	if y == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if z != 149 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[146]))
	if o != 0 {
		g = o
		goto c
	}
a:
	g = e
c:
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = B
	goto i
m:
	q = 0
	goto j
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 1 {
		goto p
	}
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(f)+68))
	g = x
	goto c
k:
	m.StepsLeft = b
	return 0
}
func Fn4510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h int32
	var i, j int64
	m.StepsLeft = b - 1
	c = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934572
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 8589934594
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 8
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		i = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
		h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
		j = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4515(m *base.Module, l0 int32) int32 {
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
	k = Fn4990(m, d<<4|8)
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
	g = Fn4928(m, d<<4|8)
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
	i = Fn4990(m, 136)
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
func Fn4525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var k, g, h, i, j, c, d, e, l, n, o, p, q, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	g = 24
	h = k * g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + h
	c = j - 12
	d = l1*g - h
	e = j
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(e-16))))
			if l != 0 {
				n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n - 1
				o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				p = *(*int32)(unsafe.Add(a, uint32(c+4)))
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(i+(o|p)<<2))) = q
			} else {
			}
			f = 24
			c = c - f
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
func Fn4534(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, l, f, n, g, h, o int32
	i = *(*int32)(unsafe.Add(b, _consts[147]))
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
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	f = Fn4529(m, l1, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = *(*int32)(unsafe.Add(b, _consts[2]))
		h = c + g + 4
		o = *(*int32)(unsafe.Add(b, uint32(h)))
		*(*int32)(unsafe.Add(b, uint32(g+f*12)+8)) = o
		*(*int32)(unsafe.Add(b, uint32(h))) = f
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn4577(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var i, c, j, g, d, k, l, h, e, n, o, f int32
	i = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if j&4 != 0 {
		goto c
	}
	h = 8
	e = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == c {
		f = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n+h))))
	if o != 0 {
		goto b
	}
	h = h + 24
	e = e + 1
	goto d
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
c:
	g = 8
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == c {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k+g))))
	if l == 0 {
		g = g + 16
		d = d + 1
		goto e
	}
	f = d
	goto a
b:
	f = e
	goto a
	goto b
}
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4589(m, l0, 152, l1, l2)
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
	Fn4630(m, f)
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
	Fn4522(m, l0)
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
	Fn4565(m, l0)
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
func Fn4622(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, h, i, r, s, t, c, f, u, v, w, x, y, d int32
	var j, g, z, k, A, l, n, o int32
	p = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	e = Fn4619(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 48
	i = e - h
	m.StepsLeft = b - 1
	Fn4571(m, i, l0-h, 0)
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
	Fn4595(m, v<<3, i|1)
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
func Fn4648(m *base.Module, l0 int32) {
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
	Fn4630(m, g)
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
	l = *(*int32)(unsafe.Add(a, uint32(k&15<<2)+uint32(_consts[149])))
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
func Fn4650(m *base.Module, l0 int32) {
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
func Fn4652(m *base.Module, l0 int32) {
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
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn4974(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[149])))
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
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[7]))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[7]))))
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
func Fn4746(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(b, _consts[150]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[151]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[152]))
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn4566(m, 12715628)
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
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[150]))
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, _consts[150])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a - 1
	Fn4930(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[151])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4563(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[152]))
	m.StepsLeft = a - 1
	Fn4930(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[152])) = 0
	goto g
}
func Fn4770(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(b, _consts[153]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	f = Fn4536(m, e, l0, c)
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
	n = Fn4952(m)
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
	k = Fn4928(m, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto e
}
func Fn4773(m *base.Module, l0 int32) int32 {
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
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	f = l1
	m.StepsLeft = b - 1
	c = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	if e == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
c:
	if l0 != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	h = Fn4778(m, l2+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	goto b
f:
	m.StepsLeft = b - 1
	k = Fn4778(m, l3+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
g:
	m.StepsLeft = b - 1
	Fn10726(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	goto d
	goto d
}
func Fn4813(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, f, k, l, d, n, o, p, q int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if g&1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 101
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(i)
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		d = e
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if j == 0 {
		d = 1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = l
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n == 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn4778(m, l0+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	m.StepsLeft = b
	return
}
func Fn4821(m *base.Module, l0 int32) {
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
	Fn4466(m, 64, 8403362, 0)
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
	Fn4466(m, 64, 8403163, 0)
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
	Fn4466(m, 64, 8403313, 0)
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
	Fn4466(m, 64, 8399310, 0)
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
	s = Fn10583(m, j+16, 8626981, 7)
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
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	f = l1
	m.StepsLeft = b - 1
	c = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	if e == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
c:
	if l0 != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	h = Fn4778(m, l2+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	goto b
f:
	m.StepsLeft = b - 1
	k = Fn4778(m, l3+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
g:
	m.StepsLeft = b - 1
	Fn10726(m, l0, c, 2)
	a = m.M
	b = m.StepsLeft
	goto d
	goto d
}
func Fn4840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, o, p, g, i, q, r, s, e, b, j, k, d, l, n int32
	var t, u int32
	h = *(*int32)(unsafe.Add(a, _consts[155]))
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
	t = Fn4776(m, n, l0, l1, n)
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
func Fn4842(m *base.Module, l0 int32, l1 int32) {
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
	Fn4843(m, l0)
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
	Fn4814(m, l0, e)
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
	Fn4852(m, e)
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
func Fn4866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, n, u, v, c, g, h, o, p, q, w, r, x, y int32
	var d, i, j, s, z, e, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(k) < uint32(l) {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 8
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = v
	g = t + n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(c == 0)
	if c == 0 {
		f = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 7 <= uint32(o) {
		goto e
	}
f:
	c = c - 1
	g = g + (u<<1&n ^ 24)
	goto d
a:
	m.StepsLeft = b
	return f
e:
	if o != 7 {
		f = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(q) {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - q
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = y
	i = w + r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = base.B2i32(d == 0)
	if d == 0 {
		e = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 7 <= uint32(s) {
		goto h
	}
c:
	d = d - 1
	i = i + (x<<1&r ^ 24)
	goto g
i:
	if e == 0 {
		f = h
		goto a
	}
	goto f
b:
	goto i
h:
	if s != 7 {
		e = j
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn4866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		e = j
		goto b
	}
	goto c
	goto c
}
func Fn4877(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, e, n, g, o, p, f, h, i, q, j, k, r, s int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[155]))
	if e == d {
		f = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if n&64 != 0 {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[156]))
	if g == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	f = base.B2i32(p&2 == 0)
b:
	h = f
e:
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[156]))
	if i == 0 {
		goto f
	}
	if l0 != 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 0 {
		goto g
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8414602, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l0 == 2 {
		goto h
	}
	j = 8605790
i:
	if l0 == 1 {
		goto j
	}
	k = j
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8533545, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = base.B2i32(o != 0)
	goto e
h:
	j = 8414724
	goto i
j:
	k = 8531525
	goto k
c:
	m.StepsLeft = b
	return
}
func Fn4948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, e, h, c, i, j, k int32
	d = l1 & 2097151
	if d == 0 {
		goto b
	}
	e = l1 & -2097152
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if l0 == h {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4927(m, 8580814)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	f = Fn4949(m, l0, l1)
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
d:
	m.StepsLeft = a - 1
	Fn4927(m, 8580814)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(e|int32(uint32(d)>>10)&2044)+432))
	if c < 0 {
		goto e
	}
	if uint32(c) <= 1073741823 {
		goto d
	}
	m.StepsLeft = a
	return c << 12 & 4190208
e:
	i = *(*int32)(unsafe.Add(b, uint32(c&31<<2)+uint32(_consts[157])))
	m.StepsLeft = a
	return i
}
func Fn4949(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4927(m, 8580814)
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
	Fn4927(m, 8580814)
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
	Fn4927(m, 8580814)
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
	g = *(*int32)(unsafe.Add(b, _consts[158]))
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
func Fn4977(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, k, e, f, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[159]))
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
	Fn4944(m, c, d, int32(uint32(l0)>>(uint(f)%32))&511, int32(uint32(e)>>(uint(f)%32)))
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
	Fn4927(m, 8580814)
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
func Fn4986(m *base.Module, l0 int32, l1 int32) int32 {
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
	base.MemoryFill(m, e, int32(0), d)
	f = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	j = *(*int32)(unsafe.Add(b, _consts[159]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn4925(m, k, 8688021, c)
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
func Fn4989(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn10607(m, e)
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
	Fn4938(m)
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
	h = *(*int32)(unsafe.Add(b, _consts[159]))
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
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn5003(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, k, l, n, o, p, q, e, f, g, h, i, r, s, j int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[159]))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+224))
		n = *(*int32)(unsafe.Add(a, uint32(b)+220))
		o = *(*int32)(unsafe.Add(a, uint32(b)+208))
		p = *(*int32)(unsafe.Add(a, uint32(b)+212))
		q = *(*int32)(unsafe.Add(a, uint32(b)+216))
		e = q
		f = o
		g = p
		h = l
		i = n
	} else {
		e = d
		f = d
		g = d
		h = d
		i = d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	r = Fn4931(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = c
		return 0
	}
	if e|g|f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
		j = 1
	} else {
		j = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c
	return r
}
func Fn5008(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4928(m, d)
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
	j = *(*int32)(unsafe.Add(b, _consts[159]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn4925(m, k, 8688021, c)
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
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, j, k, g, l, h, f, i int32
	if base.B2i32(l0 == l1)|base.B2i32(l2 <= 0) != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = l0
	d = l1
	e = l2 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[160]))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[160]))))
	h = k - l
	if h != 0 {
		i = h
		goto e
	}
	if e == 0 {
		goto a
	}
	f = 1
	if g != 0 {
		c = c + f
		d = d + f
		e = e - f
		goto d
	}
a:
	i = 0
e:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return 1
}
func Fn5061(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, d, f, i, g, j, k, e, l int32
	b = 0
	h = m.G0
	d = h - 16
	m.G0 = d
	f = 1450
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = f
	i = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(d))) = l1
	m.StepsLeft = a - 1
	j = Fn5494(m, b, b, b, b, b, 14, f, 3, b, l1, g, b, i-g, 8735765, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = a - 1
	Fn5484(m, e, e, e, 14, e)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, c, A, l, n, g, h, o, B, p, q, C, r, D, d int32
	var E, s, t, i, j, u, F, v, w, G, H, e, x, I, f, y int32
	k = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)))
	if c == k {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if uint32(A) < 2 {
		} else {
			l = 0
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
			n = *(*int32)(unsafe.Add(a, uint32(c)+24))
			if n <= l {
			} else {
				g = 4
				h = n
				o = k
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					B = *(*int32)(unsafe.Add(a, uint32(c)+28))
					p = B + g
					q = *(*int32)(unsafe.Add(a, uint32(p)))
					if q < 0 {
						f = h
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(p-4)))
						if C != 0 {
							f = h
						} else {
							r = 0
							D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
							d = *(*int32)(unsafe.Add(a, uint32(D+q<<2)))
							if d == r {
							} else {
								E = *(*int32)(unsafe.Add(a, uint32(d)+4))
								if uint32(E) < 2 {
								} else {
									s = 0
									*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
									t = *(*int32)(unsafe.Add(a, uint32(d)+24))
									if t <= s {
									} else {
										i = 4
										j = t
										u = r
										for {
											b--
											if b < 0 {
												b = base.StepsOut(m, b)
											}
											F = *(*int32)(unsafe.Add(a, uint32(d)+28))
											v = F + i
											w = *(*int32)(unsafe.Add(a, uint32(v)))
											if w < 0 {
												e = j
											} else {
												G = *(*int32)(unsafe.Add(a, uint32(v-4)))
												if G != 0 {
													e = j
												} else {
													m.StepsLeft = b - 1
													Fn5064(m, l0, w)
													a = m.M
													b = m.StepsLeft
													H = *(*int32)(unsafe.Add(a, uint32(d)+24))
													e = H
												}
											}
											x = u + 1
											if x < e {
												i = i + 20
												j = e
												u = x
												continue
											}
											break
											break
										}
									}
								}
							}
							I = *(*int32)(unsafe.Add(a, uint32(c)+24))
							f = I
						}
					}
					y = o + 1
					if y < f {
						g = g + 20
						h = f
						o = y
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn5073(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, g, d, h, t, i, u, j, v, c, w, k, l, e, n int32
	var x, o, y, p, z, A, q, r int32
	if l1 == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if s != 2 {
		} else {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
			g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			if g <= f {
			} else {
				d = 4
				h = g
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
					i = t + d
					u = *(*int32)(unsafe.Add(a, uint32(i-4)))
					if u != 0 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(i)))
						if j < 0 {
						} else {
							v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
							c = *(*int32)(unsafe.Add(a, uint32(v+j<<2)))
							if c == 0 {
							} else {
								w = *(*int32)(unsafe.Add(a, uint32(c)+8))
								if w != 2 {
								} else {
									k = 0
									*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
									l = *(*int32)(unsafe.Add(a, uint32(c)+24))
									if l <= k {
									} else {
										e = 4
										n = l
										for {
											b--
											if b < 0 {
												b = base.StepsOut(m, b)
											}
											x = *(*int32)(unsafe.Add(a, uint32(c)+28))
											o = x + e
											y = *(*int32)(unsafe.Add(a, uint32(o-4)))
											if y != 0 {
											} else {
												p = *(*int32)(unsafe.Add(a, uint32(o)))
												if p < 0 {
												} else {
													z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
													A = *(*int32)(unsafe.Add(a, uint32(z+p<<2)))
													m.StepsLeft = b - 1
													Fn5073(m, l0, A)
													a = m.M
													b = m.StepsLeft
												}
											}
											q = n - 1
											if q != 0 {
												e = e + 20
												n = q
												continue
											}
											break
											break
										}
									}
								}
							}
						}
					}
					r = h - 1
					if r != 0 {
						d = d + 20
						h = r
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn5123(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, k, l, n, e int32
	f = 0
	if l0 == -1 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 4294967294
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	i = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0+1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(n)
	e = c
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, e, k, l, n, f, o, p, g, h, q, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i&7 != 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if l1 == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j-e) < uint32(l2) {
		goto c
	}
	f = e
d:
	if l2 != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = p + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(q+g))) = uint8(h)
	c = h
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	k = Fn5129(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	if k < 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = n
	goto d
g:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, o+f, l1, l2)
	goto f
}
func Fn5150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, i, c, j, h, k, l, e int32
	var d int64
	f = 1
	if l1 == 0 {
		e = f
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	if l0 == g {
		e = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	h = Fn5151(m, c, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	Fn5152(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, f, d, o, g, p, h, e, q, r, s, i, j, k int32
	var t, u, v int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l != 0 {
		goto c
	}
d:
	if c == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+44))
	h = p
h:
	e = h
i:
	if e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn5434(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5394(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(i)+44)) = 0
	j = i
k:
	m.StepsLeft = a - 1
	k = Fn5397(m, j, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(u)+44)) = k
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if n != 1 {
		goto a
	}
	goto d
e:
	e = 0
	goto i
f:
	d = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o == 14 {
		h = d
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if g != 0 {
		d = g
		goto l
	}
	goto g
j:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = q
	goto k
b:
	m.StepsLeft = a
	return
}
func Fn5232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, b, d int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	c = l1 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = e&6889572 | l1&74000869
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(f)+72)) = 2855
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
func Fn5295(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, o, p, q, g, r, c, h, d, s, t, i, j, u, v int32
	var k, l, w, n int32
	_, _ = o, u
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f == e {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn5260(m, f, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = q + l1
	if g <= 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	c = r
	h = g
	d = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	i = h - d
	if i < c {
		goto d
	}
	j = c
e:
	m.StepsLeft = a - 1
	u = Fn5260(m, s, t*j, l0+24)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	l = k + d
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = w + l1
	if l < n {
		c = k
		h = n
		d = l
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	j = i
	goto e
}
func Fn5308(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, h, i, j, k, f, l, n, o, p, q, r, s, t int32
	var g int32
	_, _, _ = n, q, s
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch h - 3 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g != 0 {
		c = g
		goto e
	}
	goto d
g:
	m.StepsLeft = a - 1
	n = Fn5260(m, d, 1, 8707933)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	q = Fn5291(m, d, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn5260(m, d, 1, 8664704)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+40))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		goto h
	}
	f = 3
i:
	m.StepsLeft = a - 1
	Fn5259(m, i, j, -1, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
h:
	f = 1
	goto i
a:
	m.StepsLeft = a
	return
}
func Fn5317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, i, j, k, l, n, o, c, p, e, g int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != i {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = c
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l < 0 {
		f = d
		goto c
	}
	goto e
b:
	m.StepsLeft = b
	return
}
func Fn5318(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, k, l, n, i, j, o, p, q, r int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != e {
		goto d
	}
	j = e
e:
	o = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	c = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(g))) = d
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i != d {
		c = d
		goto f
	}
	j = i
	goto e
g:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
}
func Fn5348(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, s, f, j, t, u, c, k, d, l, e, v, n, o, g, p int32
	var w, q, x, y, h, r, z, A int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i != 0 {
		goto f
	}
	f = 0
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j != 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	q = c
k:
	x = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h != 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(b, uint32(i)+80))
	f = s
	goto g
h:
	t = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto i
	}
b:
	m.StepsLeft = a
	return
j:
	k = -1
	if c == 0 {
		g = k
		goto c
	}
	d = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = k
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if l != 0 {
		goto o
	}
p:
	o = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if o != 0 {
		d = o
		goto n
	}
	g = 0
c:
	p = g
q:
	if p != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	q = w
	goto k
o:
	e = l
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(e+20) {
		goto s
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if !(uint32(v) < uint32(c)) {
		p = 1
		goto q
	}
s:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if n != 0 {
		e = n
		goto r
	}
	goto p
l:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(h)+40)) = r
	*(*int32)(unsafe.Add(b, uint32(h)+48)) = r
	goto m
}
func Fn5385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, j, g, k, h, l, i int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if f == 58 {
		goto a
	}
	d = f
	c = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	if d != 58 {
		goto d
	}
	g = l0 + c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if k == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5021(m, l0, c-1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return g
b:
	i = 0
g:
	m.StepsLeft = a
	return i
a:
	i = l0
	goto g
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	d = j
	c = c + 1
	goto c
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
}
func Fn5417(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, e, h, i, j, k int32
	var d int64
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = c - 1
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	h = *(*int32)(unsafe.Add(a, _consts[163]))
	if h == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[164]))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 0
}
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, y, k, l, z, R, A, d, B, n, o, C, S, D, e, E int32
	var p, q, F, T, G, f, r, H, s, t, I, U, J, g, K, u int32
	var v, L, V, N, h, O, w, x, P, W, Q, i, c int32
	if l0|l1 == 0 {
		c = -1
		goto a
	}
	if l1 != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	c = 0
a:
	m.StepsLeft = a
	return c
h:
	j = 1
	y = 8634322
	if l1 == y {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	k = l1
	l = y
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if z != R {
		goto o
	}
	A = 1
	if z != 0 {
		k = k + A
		l = l + A
		goto n
	}
	d = 1
b:
	if d != 0 {
		c = j
		goto a
	}
	B = 8634287
	if l1 == B {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	n = l1
	o = B
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if C != S {
		goto s
	}
	D = 1
	if C != 0 {
		n = n + D
		o = o + D
		goto r
	}
	e = 1
c:
	if e != 0 {
		c = j
		goto a
	}
	E = 8634393
	if l1 == E {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	p = l1
	q = E
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if F != T {
		goto w
	}
	G = 1
	if F != 0 {
		p = p + G
		q = q + G
		goto v
	}
	f = 1
d:
	if f != 0 {
		c = j
		goto a
	}
	goto i
l:
	d = 1
	goto b
m:
	d = 0
	goto b
o:
	d = 0
	goto b
p:
	e = 1
	goto c
q:
	e = 0
	goto c
s:
	e = 0
	goto c
t:
	f = 1
	goto d
u:
	f = 0
	goto d
w:
	f = 0
	goto d
j:
	r = 1
	H = 8570263
	if l0 == H {
		goto x
	}
	if l0 == 0 {
		goto y
	}
	s = l0
	t = H
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if I != U {
		goto A
	}
	J = 1
	if I != 0 {
		s = s + J
		t = t + J
		goto z
	}
	g = 1
e:
	if g != 0 {
		c = r
		goto a
	}
	K = 8570211
	if l0 == K {
		goto B
	}
	if l0 == 0 {
		goto C
	}
	u = l0
	v = K
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if L != V {
		goto E
	}
	N = 1
	if L != 0 {
		u = u + N
		v = v + N
		goto D
	}
	h = 1
f:
	if h != 0 {
		c = r
		goto a
	}
	O = 8570372
	if l0 == O {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	w = l0
	x = O
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if P != W {
		goto I
	}
	Q = 1
	if P != 0 {
		w = w + Q
		x = x + Q
		goto H
	}
	i = 1
g:
	if i != 0 {
		c = r
		goto a
	}
	goto k
x:
	g = 1
	goto e
y:
	g = 0
	goto e
A:
	g = 0
	goto e
B:
	h = 1
	goto f
C:
	h = 0
	goto f
E:
	h = 0
	goto f
F:
	i = 1
	goto g
G:
	i = 0
	goto g
I:
	i = 0
	goto g
}
func Fn5501(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, k, l, h, c, i, n, o, p, q int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = d - e
	if e < d {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h != 0 {
		goto h
	}
c:
	p = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5501(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto i
	}
	goto c
	goto c
}
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, c, l, g, h, i, j, f, n, k, o, d int32
	b = 0
	if l2 == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(e, uint32(l2)))
	if 0 < c {
		goto b
	}
	if l3 < 0 {
		d = b
		goto a
	}
	f = l3
c:
	n = *(*int32)(unsafe.Add(e, _consts[165]))
	m.StepsLeft = a - 1
	k = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1*f)
	e = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if k == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(e, uint32(l2))) = f
	d = k
a:
	m.StepsLeft = a
	return d
b:
	if 1000000000 <= c {
		d = b
		goto a
	}
	l = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(l) < uint32(c) {
		d = b
		goto a
	}
	g = 1000000000
	h = 1
	i = int32(uint32(c+h) >> (uint(h) % 32))
	if g-i < c {
		goto e
	}
	j = i + c
f:
	f = j
	goto c
e:
	j = g
	goto f
d:
	m.StepsLeft = a
	return 0
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, d, k, l, n, o, p, q int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if f != 0 {
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5100(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
	if c != 0 {
		d = c
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn5484(m, h, 0, i, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn5110(m, d, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn5484(m, o, 0, p, 12, l0+136)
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
	Fn5122(m, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5543(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, e, f, i, j, k int32
	var d int64
	g = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 48)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	if l0 != 0 {
		goto d
	}
	e = 8762000
e:
	m.StepsLeft = b - 1
	f = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if f != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	e = l0
	goto e
f:
	m.StepsLeft = b
	return c
}
func Fn5567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, g, j, h, k, f, l, i, d, n, o, c int32
	b = 0
	if l0 == b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if e == 0 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)+4))
			j = *(*int32)(unsafe.Add(a, uint32(g)+4))
			h = j - 2
			if base.B2i32(h == 0)|base.B2i32(h == 16) != 0 {
				c = b
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e)))
				if l1 == k {
					c = b
				} else {
					if l1 == 0 {
						d = g
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
						if f == 0 {
							d = l1
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(f)+4))
							if l == 14 {
								i = f
							} else {
								i = l1
							}
							d = i
						}
					}
					n = *(*int32)(unsafe.Add(a, uint32(d)+4))
					if n == 9 {
						c = b
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(d)+28))
						c = o
					}
				}
			}
		}
	}
	return c
}
func Fn5688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, e, i, f, j, k, l, n, g, o, p, q, r int32
	m.StepsLeft = b - 1
	c = Fn6045(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	p = Fn6129(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6044(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return p
	}
a:
	m.StepsLeft = b
	return 0
b:
	e = 0
	if d == e {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, d, f, k, 18, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = i
	goto h
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto i
	}
j:
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = d
	goto j
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if c != 0 {
		goto k
	}
l:
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = g
	goto l
}
func Fn5739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, f, g, e, u, v, w, x, y, z int32
	var A, h, B, i, C, D, j, E, F, G, H, k, l, n, o, I int32
	var J, p, K, L, N, c, q, O, ab, P, ac, ad, ae, af, ag, Q int32
	var r, s, R, ah, d, S, T, ai, t, aj, ak int32
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	V = U | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(W)+28))
	m.StepsLeft = b - 1
	Y = Fn5109(m, X, l2, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y < 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 0
	if base.B2i32(f == e)|base.B2i32(g == e) != 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = base.I32_rotl(v, int32(15))
	x = v ^ 15104
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y != 0 {
		goto h
	}
	j = x
	E = w
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = j * 81
	H = 7
	k = 5
	l = base.I32_rotl(G+base.I32_rotl(E+j*9, H)*k, H) * k
	n = l ^ G + base.I32_rotl(l, int32(14))
	o = n ^ l + base.I32_rotl(n, int32(26))
	I = o ^ n + base.I32_rotl(o, k)
	J = I ^ o + base.I32_rotl(I, int32(24))
	p = u - 1
	K = J & p
	L = F + K*20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		d = e
		goto a
	}
	c = L
	q = 0
	O = N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != J|-2147483648 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(ab == 0)|base.B2i32(P != g) != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto e
	}
d:
	m.StepsLeft = b - 1
	ae = Fn10589(m, P, g)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag == 0 {
		goto e
	}
c:
	Q = q + (K + 1)
	if Q&p != 0 {
		goto k
	}
	r = F
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		d = e
		goto a
	}
	R = q + 1
	if uint32(R) <= uint32((Q-s)&p) {
		c = r
		q = R
		O = s
		goto j
	}
	d = e
a:
	if d == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0
	goto g
h:
	z = y
	A = x
	h = g + 1
	B = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = (A + z&255) * 9
	C = base.I32_rotl(i+B, int32(7)) * 5
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		z = D
		A = i
		h = h + 1
		B = C
		goto n
	}
	j = i
	E = C
	goto i
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = ah
	goto a
e:
	goto o
k:
	r = c + 20
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S != 0 {
		goto p
	}
	t = 0
	m.StepsLeft = b - 1
	Fn5687(m, l1, t, 1098, 8730922, t, t)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b
	return
p:
	T = 0
	m.StepsLeft = b - 1
	Fn5687(m, l1, T, 1098, 8757443, S, T)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn5773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, l4, l5, l6, l7, l8)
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
func Fn5783(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, n, e, h, o, i, j, k, l, f, b int32
	g = -1
	if l0 == 0 {
		b = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c == 0 {
		b = g
		goto a
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 1 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = o - 2
	if i != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if k == 0 {
		b = d
		goto a
	}
	f = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	b = 1
a:
	return b
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l == 0 {
		b = d
		goto a
	}
	f = l
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != 0 {
		f = h
		goto b
	}
	goto c
e:
	if i != 16 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto c
	}
	f = j
	goto b
}
func Fn5785(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, f, g, d, s, t, h, i, j, k, l, n, o, p, q, r int32
	var e int32
	c = 0
	if l0 == c {
		m.StepsLeft = a
		return -1
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f == 0 {
		e = c
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		if g != 0 {
			d = g
		} else {
			d = f
		}
		s = *(*int32)(unsafe.Add(b, uint32(d)+4))
		if s != 1 {
			e = c
		} else {
			t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			switch t - 2 {
			case 0, 2:
				e = c
			default:
				h = *(*int32)(unsafe.Add(b, uint32(d)+44))
				if h != 0 {
					i = h
					j = c
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						k = j + 1
						l = *(*int32)(unsafe.Add(b, uint32(i)+24))
						if l != 0 {
							i = l
							j = k
							continue
						}
						break
						break
					}
					n = k
				} else {
					n = c
				}
				o = d + 48
				p = n - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					q = p + 1
					r = *(*int32)(unsafe.Add(b, uint32(o)))
					if r != 0 {
						o = r
						p = q
						continue
					}
					break
					break
				}
				e = q
			}
		}
	}
	m.StepsLeft = a
	return e
}
func Fn5807(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, j, c, g, k, l, d, h, n, o, p, q int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f != 0 {
		goto h
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	d = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto i
	}
c:
	p = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn5987(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5075(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5830(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, d, a, f, b int32
	c = 0
	d = *(*int32)(unsafe.Add(e, uint32(l0)))
	switch d - 2 {
	case 0, 19, 20, 21, 22:
		goto c
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		b = c
		goto b
	case 2, 3, 12:
		a = 36
		goto a
	case 4, 5, 6:
		goto d
	case 13:
		goto e
	case 14:
		goto f
	case 15, 23:
		goto g
	case 24:
		goto h
	default:
	}
	if d != 2000 {
		b = c
		goto b
	}
h:
	a = 20
a:
	f = *(*int32)(unsafe.Add(e, uint32(l0+a)))
	b = f
b:
	return b
f:
	a = 32
	goto a
d:
	a = 16
	goto a
g:
	a = 24
	goto a
c:
	a = 12
	goto a
e:
	a = 52
	goto a
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, f, n, g, o, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn5832(m, c+12, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn5036(m, j, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	e = Fn5036(m, d, 8756649)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 1, l1, l2, f, e, l4, l5, l6, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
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
	o = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e, j, k, l, n, o, p, q, r, s int32
	var t int32
	m.StepsLeft = a - 1
	d = Fn5441(m, l2)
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
	k = *(*int32)(unsafe.Add(b, _consts[162]))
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
	m.StepsLeft = a - 1
	s = Fn5946(m, l0, l1, l2, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return s
	}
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
func Fn5856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, d, k, e, l, n int32
	_ = h
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = c - 1
	h = Fn5831(m, b+28, l1, g)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8419624
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8577212
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	d = 0
	m.StepsLeft = c - 1
	Fn5839(m, l0, l2, 3051, 2, d, d, d, 8755280, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, ad, bo, ae, n, o, f, af, ag, ah, ai, aj, ak, al int32
	var u, am, v, an, ao, w, ap, aq, ar, as, x, y, z, A, at, au int32
	var B, av, aw, ax, c, C, ay, bp, az, bq, br, bs, bt, bu, aA, D int32
	var E, aB, bv, g, aC, bw, aD, p, k, h, aE, aF, aG, aH, aI, aJ int32
	var aK, F, aL, G, aM, aN, H, aO, aP, aQ, aR, I, J, K, L, aS int32
	var aT, N, aU, aV, aW, d, O, aX, bx, aY, by, bz, bA, bB, bC, aZ int32
	var P, Q, a0, bD, i, bE, q, j, a1, a2, a3, a4, a5, a6, a7, R int32
	var a8, S, a9, ba, T, bb, bc, bd, be, U, V, W, X, bf, bg, Y int32
	var bh, bi, bj, e, Z, bk, bF, bl, bG, bH, bI, bJ, bK, bm, aa, ab int32
	var bn, bL, l, ac int32
	if l0 == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == r {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	if r == 0 {
		goto s
	}
	s = l2
	t = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad != bo {
		goto u
	}
	ae = 1
	if ad != 0 {
		s = s + ae
		t = t + ae
		goto t
	}
	n = 1
d:
	if n != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aC == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = bw
y:
	if aD < 2 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto A
	}
	k = 8708092
B:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aE == 0 {
		i = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		goto C
	}
	H = aH
	aO = aG
D:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = H * 81
	aR = 7
	I = 5
	J = base.I32_rotl(aQ+base.I32_rotl(aO+H*9, aR)*I, aR) * I
	K = J ^ aQ + base.I32_rotl(J, int32(14))
	L = K ^ J + base.I32_rotl(K, int32(26))
	aS = L ^ K + base.I32_rotl(L, I)
	aT = aS ^ L + base.I32_rotl(aS, int32(24))
	N = aE - 1
	aU = aT & N
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		i = h
		goto a
	}
	d = aV
	O = 0
	aX = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != aT|-2147483648 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bx == 0)|base.B2i32(aY != k) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	bA = Fn10589(m, aY, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bC == 0 {
		goto i
	}
e:
	aZ = O + (aU + 1)
	if aZ&N != 0 {
		goto F
	}
	P = aP
G:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		i = h
		goto a
	}
	a0 = O + 1
	if uint32(a0) <= uint32((aZ-Q)&N) {
		d = P
		O = a0
		aX = Q
		goto E
	}
	i = h
a:
	if i == 0 {
		ac = 0
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a1 == 0 {
		l = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a3 = base.I32_rotl(a2, int32(15))
	a4 = a2 ^ 15104
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a5 != 0 {
		goto H
	}
	T = a4
	bb = a3
I:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = T * 81
	be = 7
	U = 5
	V = base.I32_rotl(bd+base.I32_rotl(bb+T*9, be)*U, be) * U
	W = V ^ bd + base.I32_rotl(V, int32(14))
	X = W ^ V + base.I32_rotl(W, int32(26))
	bf = X ^ W + base.I32_rotl(X, U)
	bg = bf ^ X + base.I32_rotl(bf, int32(24))
	Y = a1 - 1
	bh = bg & Y
	bi = bc + bh*20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 0 {
		l = j
		goto b
	}
	e = bi
	Z = 0
	bk = bj
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != bg|-2147483648 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bF == 0)|base.B2i32(bl != l1) != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bI = Fn10589(m, bl, l1)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK == 0 {
		goto l
	}
f:
	bm = Z + (bh + 1)
	if bm&Y != 0 {
		goto K
	}
	aa = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		l = j
		goto b
	}
	bn = Z + 1
	if uint32(bn) <= uint32((bm-ab)&Y) {
		e = aa
		Z = bn
		bk = ab
		goto J
	}
	l = j
b:
	ac = l
j:
	m.StepsLeft = b
	return ac
o:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	n = 1
	goto d
r:
	n = 0
	goto d
s:
	n = 0
	goto d
u:
	n = 0
	goto d
v:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if af == 0 {
		g = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ah = base.I32_rotl(ag, int32(15))
	ai = ag ^ 15104
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 0 {
		goto M
	}
	w = ai
	ap = ah
N:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = w * 81
	as = 7
	x = 5
	y = base.I32_rotl(ar+base.I32_rotl(ap+w*9, as)*x, as) * x
	z = y ^ ar + base.I32_rotl(y, int32(14))
	A = z ^ y + base.I32_rotl(z, int32(26))
	at = A ^ z + base.I32_rotl(A, x)
	au = at ^ A + base.I32_rotl(at, int32(24))
	B = af - 1
	av = au & B
	aw = aq + av*20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		g = f
		goto c
	}
	c = aw
	C = 0
	ay = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != au|-2147483648 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bp == 0)|base.B2i32(az != l1) != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bs = Fn10589(m, az, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu == 0 {
		goto n
	}
g:
	aA = C + (av + 1)
	if aA&B != 0 {
		goto P
	}
	D = aq
Q:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		g = f
		goto c
	}
	aB = C + 1
	if uint32(aB) <= uint32((aA-E)&B) {
		c = D
		C = aB
		ay = E
		goto O
	}
	g = f
c:
	if g != 0 {
		ac = g
		goto j
	}
	goto w
M:
	ak = aj
	al = ai
	u = l1 + 1
	am = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = (al + ak&255) * 9
	an = base.I32_rotl(v+am, int32(7)) * 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		ak = ao
		al = v
		u = u + 1
		am = an
		goto R
	}
	w = v
	ap = an
	goto N
S:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bv
	goto c
n:
	goto S
P:
	D = c + 20
	goto Q
x:
	aD = -1
	goto y
z:
	m.StepsLeft = b
	return 0
A:
	k = l2
	goto B
C:
	aJ = aI
	aK = aH
	F = k + 1
	aL = aG
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (aK + aJ&255) * 9
	aM = base.I32_rotl(G+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aN != 0 {
		aJ = aN
		aK = G
		F = F + 1
		aL = aM
		goto T
	}
	H = G
	aO = aM
	goto D
U:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bD
	goto a
i:
	goto U
F:
	P = d + 20
	goto G
H:
	a6 = a5
	a7 = a4
	R = l1 + 1
	a8 = a3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (a7 + a6&255) * 9
	a9 = base.I32_rotl(S+a8, int32(7)) * 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ba != 0 {
		a6 = ba
		a7 = S
		R = R + 1
		a8 = a9
		goto V
	}
	T = S
	bb = a9
	goto I
W:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bL
	goto b
l:
	goto W
K:
	aa = e + 20
	goto L
}
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, h, i, c, l, f, g, n, j, o, p, q, r, e int32
	d = 0
	if l2 == d {
		e = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	if k == 1 {
		e = d
		goto b
	}
	if l1 == l2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+48))
	if j&65536 != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+48)) = j | 65536
	o = *(*int32)(unsafe.Add(b, uint32(l2)+64))
	m.StepsLeft = a - 1
	p = Fn5871(m, l0, l1, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)+48))
	*(*int32)(unsafe.Add(b, uint32(l2)+48)) = r ^ 65536
	e = p
b:
	m.StepsLeft = a
	return e
e:
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch i - 2 {
	case 0, 19, 20, 21, 22:
		goto f
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		f = h
		goto d
	case 2, 3, 12:
		c = 36
		goto a
	case 4, 5, 6:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15, 23:
		goto j
	case 24:
		goto k
	default:
	}
	if i != 2000 {
		f = h
		goto d
	}
k:
	c = 20
a:
	l = *(*int32)(unsafe.Add(b, uint32(l1+c)))
	f = l
d:
	g = 0
	m.StepsLeft = a - 1
	Fn5848(m, l0, 3009, l1, f, 8476136, g, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = a
	return 3009
i:
	c = 32
	goto a
g:
	c = 16
	goto a
j:
	c = 24
	goto a
f:
	c = 12
	goto a
h:
	c = 52
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn5926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, b, G, s, i, j, t, H, u, e, v, k, l, w, I, x int32
	var f, y, n, o, z, J, A, g, B, C, p, q, D, K, E, h int32
	var L, N, F, O, d, P, Q int32
	r = 1
	m.StepsLeft = a - 1
	b = Fn5441(m, l1)
	c = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 8535465
	if b == s {
		goto h
	}
	if b == 0 {
		goto i
	}
	i = b
	j = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if t != H {
		goto k
	}
	u = 1
	if t != 0 {
		i = i + u
		j = j + u
		goto j
	}
	e = 1
c:
	if e != 0 {
		d = r
		goto b
	}
	v = 8542427
	if b == v {
		goto l
	}
	if b == 0 {
		goto m
	}
	k = b
	l = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	I = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if w != I {
		goto o
	}
	x = 1
	if w != 0 {
		k = k + x
		l = l + x
		goto n
	}
	f = 1
d:
	if f != 0 {
		goto p
	}
	y = 8678253
	if b == y {
		goto q
	}
	if b == 0 {
		goto r
	}
	n = b
	o = y
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if z != J {
		goto t
	}
	A = 1
	if z != 0 {
		n = n + A
		o = o + A
		goto s
	}
	g = 1
e:
	if g != 0 {
		d = r
		goto b
	}
	B = 0
	C = 8680755
	if b == C {
		goto u
	}
	if b == 0 {
		goto v
	}
	p = b
	q = C
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	if D != K {
		goto x
	}
	E = 1
	if D != 0 {
		p = p + E
		q = q + E
		goto w
	}
	h = 1
f:
	if h != 0 {
		d = B
		goto b
	}
	m.StepsLeft = a - 1
	L = Fn5983(m, 15)
	c = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn5843(m, l0, 1714, l1, L, F, b, F)
	c = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = B
b:
	if b != 0 {
		goto y
	}
g:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
h:
	e = 1
	goto c
i:
	e = 0
	goto c
k:
	e = 0
	goto c
l:
	f = 1
	goto d
m:
	f = 0
	goto d
o:
	f = 0
	goto d
p:
	d = 0
	goto b
q:
	g = 1
	goto e
r:
	g = 0
	goto e
t:
	g = 0
	goto e
u:
	h = 1
	goto f
v:
	h = 0
	goto f
x:
	h = 0
	goto f
y:
	P = *(*int32)(unsafe.Add(c, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, b)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, ad, bo, ae, n, o, f, af, ag, ah, ai, aj, ak, al int32
	var u, am, v, an, ao, w, ap, aq, ar, as, x, y, z, A, at, au int32
	var B, av, aw, ax, c, C, ay, bp, az, bq, br, bs, bt, bu, aA, D int32
	var E, aB, bv, g, aC, bw, aD, p, k, h, aE, aF, aG, aH, aI, aJ int32
	var aK, F, aL, G, aM, aN, H, aO, aP, aQ, aR, I, J, K, L, aS int32
	var aT, N, aU, aV, aW, d, O, aX, bx, aY, by, bz, bA, bB, bC, aZ int32
	var P, Q, a0, bD, i, bE, q, j, a1, a2, a3, a4, a5, a6, a7, R int32
	var a8, S, a9, ba, T, bb, bc, bd, be, U, V, W, X, bf, bg, Y int32
	var bh, bi, bj, e, Z, bk, bF, bl, bG, bH, bI, bJ, bK, bm, aa, ab int32
	var bn, bL, l, ac int32
	if l0 == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == r {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	if r == 0 {
		goto s
	}
	s = l2
	t = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad != bo {
		goto u
	}
	ae = 1
	if ad != 0 {
		s = s + ae
		t = t + ae
		goto t
	}
	n = 1
d:
	if n != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aC == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = bw
y:
	if aD < 2 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto A
	}
	k = 8708092
B:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aE == 0 {
		i = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		goto C
	}
	H = aH
	aO = aG
D:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = H * 81
	aR = 7
	I = 5
	J = base.I32_rotl(aQ+base.I32_rotl(aO+H*9, aR)*I, aR) * I
	K = J ^ aQ + base.I32_rotl(J, int32(14))
	L = K ^ J + base.I32_rotl(K, int32(26))
	aS = L ^ K + base.I32_rotl(L, I)
	aT = aS ^ L + base.I32_rotl(aS, int32(24))
	N = aE - 1
	aU = aT & N
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		i = h
		goto a
	}
	d = aV
	O = 0
	aX = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != aT|-2147483648 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bx == 0)|base.B2i32(aY != k) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	bA = Fn10589(m, aY, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bC == 0 {
		goto i
	}
e:
	aZ = O + (aU + 1)
	if aZ&N != 0 {
		goto F
	}
	P = aP
G:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		i = h
		goto a
	}
	a0 = O + 1
	if uint32(a0) <= uint32((aZ-Q)&N) {
		d = P
		O = a0
		aX = Q
		goto E
	}
	i = h
a:
	if i == 0 {
		ac = 0
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bE)+40))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a1 == 0 {
		l = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a3 = base.I32_rotl(a2, int32(15))
	a4 = a2 ^ 15104
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a5 != 0 {
		goto H
	}
	T = a4
	bb = a3
I:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = T * 81
	be = 7
	U = 5
	V = base.I32_rotl(bd+base.I32_rotl(bb+T*9, be)*U, be) * U
	W = V ^ bd + base.I32_rotl(V, int32(14))
	X = W ^ V + base.I32_rotl(W, int32(26))
	bf = X ^ W + base.I32_rotl(X, U)
	bg = bf ^ X + base.I32_rotl(bf, int32(24))
	Y = a1 - 1
	bh = bg & Y
	bi = bc + bh*20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 0 {
		l = j
		goto b
	}
	e = bi
	Z = 0
	bk = bj
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != bg|-2147483648 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bF == 0)|base.B2i32(bl != l1) != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bI = Fn10589(m, bl, l1)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK == 0 {
		goto l
	}
f:
	bm = Z + (bh + 1)
	if bm&Y != 0 {
		goto K
	}
	aa = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		l = j
		goto b
	}
	bn = Z + 1
	if uint32(bn) <= uint32((bm-ab)&Y) {
		e = aa
		Z = bn
		bk = ab
		goto J
	}
	l = j
b:
	ac = l
j:
	m.StepsLeft = b
	return ac
o:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	n = 1
	goto d
r:
	n = 0
	goto d
s:
	n = 0
	goto d
u:
	n = 0
	goto d
v:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if af == 0 {
		g = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ah = base.I32_rotl(ag, int32(15))
	ai = ag ^ 15104
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 0 {
		goto M
	}
	w = ai
	ap = ah
N:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = w * 81
	as = 7
	x = 5
	y = base.I32_rotl(ar+base.I32_rotl(ap+w*9, as)*x, as) * x
	z = y ^ ar + base.I32_rotl(y, int32(14))
	A = z ^ y + base.I32_rotl(z, int32(26))
	at = A ^ z + base.I32_rotl(A, x)
	au = at ^ A + base.I32_rotl(at, int32(24))
	B = af - 1
	av = au & B
	aw = aq + av*20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		g = f
		goto c
	}
	c = aw
	C = 0
	ay = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != au|-2147483648 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bp == 0)|base.B2i32(az != l1) != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bs = Fn10589(m, az, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu == 0 {
		goto n
	}
g:
	aA = C + (av + 1)
	if aA&B != 0 {
		goto P
	}
	D = aq
Q:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		g = f
		goto c
	}
	aB = C + 1
	if uint32(aB) <= uint32((aA-E)&B) {
		c = D
		C = aB
		ay = E
		goto O
	}
	g = f
c:
	if g != 0 {
		ac = g
		goto j
	}
	goto w
M:
	ak = aj
	al = ai
	u = l1 + 1
	am = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = (al + ak&255) * 9
	an = base.I32_rotl(v+am, int32(7)) * 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		ak = ao
		al = v
		u = u + 1
		am = an
		goto R
	}
	w = v
	ap = an
	goto N
S:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bv
	goto c
n:
	goto S
P:
	D = c + 20
	goto Q
x:
	aD = -1
	goto y
z:
	m.StepsLeft = b
	return 0
A:
	k = l2
	goto B
C:
	aJ = aI
	aK = aH
	F = k + 1
	aL = aG
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (aK + aJ&255) * 9
	aM = base.I32_rotl(G+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aN != 0 {
		aJ = aN
		aK = G
		F = F + 1
		aL = aM
		goto T
	}
	H = G
	aO = aM
	goto D
U:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bD
	goto a
i:
	goto U
F:
	P = d + 20
	goto G
H:
	a6 = a5
	a7 = a4
	R = l1 + 1
	a8 = a3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (a7 + a6&255) * 9
	a9 = base.I32_rotl(S+a8, int32(7)) * 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ba != 0 {
		a6 = ba
		a7 = S
		R = R + 1
		a8 = a9
		goto V
	}
	T = S
	bb = a9
	goto I
W:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bL
	goto b
l:
	goto W
K:
	aa = e + 20
	goto L
}
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, ad, bo, ae, n, o, f, af, ag, ah, ai, aj, ak, al int32
	var u, am, v, an, ao, w, ap, aq, ar, as, x, y, z, A, at, au int32
	var B, av, aw, ax, c, C, ay, bp, az, bq, br, bs, bt, bu, aA, D int32
	var E, aB, bv, g, aC, bw, aD, p, k, h, aE, aF, aG, aH, aI, aJ int32
	var aK, F, aL, G, aM, aN, H, aO, aP, aQ, aR, I, J, K, L, aS int32
	var aT, N, aU, aV, aW, d, O, aX, bx, aY, by, bz, bA, bB, bC, aZ int32
	var P, Q, a0, bD, i, bE, q, j, a1, a2, a3, a4, a5, a6, a7, R int32
	var a8, S, a9, ba, T, bb, bc, bd, be, U, V, W, X, bf, bg, Y int32
	var bh, bi, bj, e, Z, bk, bF, bl, bG, bH, bI, bJ, bK, bm, aa, ab int32
	var bn, bL, l, ac int32
	if l0 == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == r {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	if r == 0 {
		goto s
	}
	s = l2
	t = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad != bo {
		goto u
	}
	ae = 1
	if ad != 0 {
		s = s + ae
		t = t + ae
		goto t
	}
	n = 1
d:
	if n != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aC == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = bw
y:
	if aD < 2 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto A
	}
	k = 8708092
B:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aE == 0 {
		i = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		goto C
	}
	H = aH
	aO = aG
D:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = H * 81
	aR = 7
	I = 5
	J = base.I32_rotl(aQ+base.I32_rotl(aO+H*9, aR)*I, aR) * I
	K = J ^ aQ + base.I32_rotl(J, int32(14))
	L = K ^ J + base.I32_rotl(K, int32(26))
	aS = L ^ K + base.I32_rotl(L, I)
	aT = aS ^ L + base.I32_rotl(aS, int32(24))
	N = aE - 1
	aU = aT & N
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		i = h
		goto a
	}
	d = aV
	O = 0
	aX = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != aT|-2147483648 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bx == 0)|base.B2i32(aY != k) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	bA = Fn10589(m, aY, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bC == 0 {
		goto i
	}
e:
	aZ = O + (aU + 1)
	if aZ&N != 0 {
		goto F
	}
	P = aP
G:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		i = h
		goto a
	}
	a0 = O + 1
	if uint32(a0) <= uint32((aZ-Q)&N) {
		d = P
		O = a0
		aX = Q
		goto E
	}
	i = h
a:
	if i == 0 {
		ac = 0
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bE)+44))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a1 == 0 {
		l = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a3 = base.I32_rotl(a2, int32(15))
	a4 = a2 ^ 15104
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a5 != 0 {
		goto H
	}
	T = a4
	bb = a3
I:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = T * 81
	be = 7
	U = 5
	V = base.I32_rotl(bd+base.I32_rotl(bb+T*9, be)*U, be) * U
	W = V ^ bd + base.I32_rotl(V, int32(14))
	X = W ^ V + base.I32_rotl(W, int32(26))
	bf = X ^ W + base.I32_rotl(X, U)
	bg = bf ^ X + base.I32_rotl(bf, int32(24))
	Y = a1 - 1
	bh = bg & Y
	bi = bc + bh*20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 0 {
		l = j
		goto b
	}
	e = bi
	Z = 0
	bk = bj
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != bg|-2147483648 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bF == 0)|base.B2i32(bl != l1) != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bI = Fn10589(m, bl, l1)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK == 0 {
		goto l
	}
f:
	bm = Z + (bh + 1)
	if bm&Y != 0 {
		goto K
	}
	aa = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		l = j
		goto b
	}
	bn = Z + 1
	if uint32(bn) <= uint32((bm-ab)&Y) {
		e = aa
		Z = bn
		bk = ab
		goto J
	}
	l = j
b:
	ac = l
j:
	m.StepsLeft = b
	return ac
o:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	n = 1
	goto d
r:
	n = 0
	goto d
s:
	n = 0
	goto d
u:
	n = 0
	goto d
v:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if af == 0 {
		g = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ah = base.I32_rotl(ag, int32(15))
	ai = ag ^ 15104
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 0 {
		goto M
	}
	w = ai
	ap = ah
N:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = w * 81
	as = 7
	x = 5
	y = base.I32_rotl(ar+base.I32_rotl(ap+w*9, as)*x, as) * x
	z = y ^ ar + base.I32_rotl(y, int32(14))
	A = z ^ y + base.I32_rotl(z, int32(26))
	at = A ^ z + base.I32_rotl(A, x)
	au = at ^ A + base.I32_rotl(at, int32(24))
	B = af - 1
	av = au & B
	aw = aq + av*20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		g = f
		goto c
	}
	c = aw
	C = 0
	ay = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != au|-2147483648 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bp == 0)|base.B2i32(az != l1) != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bs = Fn10589(m, az, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu == 0 {
		goto n
	}
g:
	aA = C + (av + 1)
	if aA&B != 0 {
		goto P
	}
	D = aq
Q:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		g = f
		goto c
	}
	aB = C + 1
	if uint32(aB) <= uint32((aA-E)&B) {
		c = D
		C = aB
		ay = E
		goto O
	}
	g = f
c:
	if g != 0 {
		ac = g
		goto j
	}
	goto w
M:
	ak = aj
	al = ai
	u = l1 + 1
	am = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = (al + ak&255) * 9
	an = base.I32_rotl(v+am, int32(7)) * 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		ak = ao
		al = v
		u = u + 1
		am = an
		goto R
	}
	w = v
	ap = an
	goto N
S:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bv
	goto c
n:
	goto S
P:
	D = c + 20
	goto Q
x:
	aD = -1
	goto y
z:
	m.StepsLeft = b
	return 0
A:
	k = l2
	goto B
C:
	aJ = aI
	aK = aH
	F = k + 1
	aL = aG
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (aK + aJ&255) * 9
	aM = base.I32_rotl(G+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aN != 0 {
		aJ = aN
		aK = G
		F = F + 1
		aL = aM
		goto T
	}
	H = G
	aO = aM
	goto D
U:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bD
	goto a
i:
	goto U
F:
	P = d + 20
	goto G
H:
	a6 = a5
	a7 = a4
	R = l1 + 1
	a8 = a3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (a7 + a6&255) * 9
	a9 = base.I32_rotl(S+a8, int32(7)) * 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ba != 0 {
		a6 = ba
		a7 = S
		R = R + 1
		a8 = a9
		goto V
	}
	T = S
	bb = a9
	goto I
W:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bL
	goto b
l:
	goto W
K:
	aa = e + 20
	goto L
}
func Fn5993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((e-58)&255) < 246 {
		b = d
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		if uint32((f-58)&255) < 246 {
			b = d
		} else {
			g = e*10 + f
			if 30 < uint32(g-529) {
				b = 2
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h&-497 + g<<4 - 8448
				*(*int32)(unsafe.Add(a, uint32(l1))) = c + 2
				b = 0
			}
		}
	}
	return b
}
func Fn5998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, d, C, h, D, i, j, k, e, E, l, n, o, F, p, q int32
	var r, f, G, s, t, u, H, v, I, J, w, K, x, y, z, g int32
	var L, A, B, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = d + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if base.B2i32(h == 0)|base.B2i32(h != D) != 0 {
		l = h
		n = D
		goto a
	}
	i = d + 2
	j = 8679801
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		l = e
		n = k
		goto a
	}
	E = 1
	if e == k {
		i = i + E
		j = j + E
		goto d
	}
	l = e
	n = k
a:
	if l-n != 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if base.B2i32(o == 0)|base.B2i32(o != F) != 0 {
		s = o
		t = F
		goto b
	}
	p = c + 2
	q = 8679801
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if f == 0 {
		s = f
		t = r
		goto b
	}
	G = 1
	if f == r {
		p = p + G
		q = q + G
		goto f
	}
	s = f
	t = r
b:
	if s-t == 0 {
		m.StepsLeft = b
		return 0
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != H {
		goto g
	}
	if u == 45 {
		goto h
	}
	v = 1
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != J {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if base.B2i32(w == 0)|base.B2i32(w != K) != 0 {
		A = w
		B = K
		goto c
	}
	N = 2
	x = d + N
	y = c + N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if g == 0 {
		A = g
		B = z
		goto c
	}
	L = 1
	if g == z {
		x = x + L
		y = y + L
		goto k
	}
	A = g
	B = z
c:
	m.StepsLeft = b
	return (A - B) * v
g:
	m.StepsLeft = b
	return H - u
h:
	v = -1
	goto i
j:
	m.StepsLeft = b
	return (I - J) * v
}
func Fn6032(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, e, f, l, g, n, o, p int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	h = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	j = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5265(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	c := m.M
	var f, b, e, g, h, i, d, j int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != l2 {
			e = b + (l0 + 20)
			g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
			h = int32(*(*uint8)(unsafe.Add(c, uint32(b+(l1+f+512)))))
			i = g | (h ^ -1)
			*(*uint8)(unsafe.Add(c, uint32(e))) = uint8(i)
			b = b + 1
			continue
		}
		break
		break
	}
	if l2 == 32 {
	} else {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 8 {
				break
			}
			j = 255
			*(*uint8)(unsafe.Add(c, uint32(l0+44+d))) = uint8(j)
			d = d + 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn6227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var f, g, a, c, h, i, j, k, e int32
	f = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	a = l0
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = a + 1
	if l1-c < 2 {
		e = f
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch h - 91 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		e = f
		goto b
	default:
	}
c:
	if g != h {
		a = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if k != 93 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	e = 1
b:
	m.StepsLeft = d
	return e
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if j == g {
		e = f
		goto b
	}
	goto c
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if i&254 == 92 {
		a = a + 2
		goto a
	}
	goto c
	goto c
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, p, k, d, l, n, o, e, f, c, g, q int32
	_, _ = p, q
	h = *(*int32)(unsafe.Add(b, uint32(l5)))
	if h != 0 {
		i = 0
		j = h - 1
		*(*int32)(unsafe.Add(b, uint32(l4)+152)) = j
		*(*int32)(unsafe.Add(b, uint32(l4)+148)) = i
		m.StepsLeft = a - 1
		p = Fn6245(m, l0, l1, l2, l3, l4, i, j)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l2&524288 != 0 {
		k = 1114111
	} else {
		k = -1
	}
	d = l5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		l = *(*int32)(unsafe.Add(b, uint32(d)))
		if l != -1 {
			n = d
			o = l
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				e = o + 1
				f = n + 4
				c = *(*int32)(unsafe.Add(b, uint32(f)))
				if e == c {
					n = f
					o = c
					continue
				}
				break
				break
			}
			if c == -1 {
				g = k
			} else {
				g = c - 1
			}
			*(*int32)(unsafe.Add(b, uint32(l4)+152)) = g
			*(*int32)(unsafe.Add(b, uint32(l4)+148)) = e
			m.StepsLeft = a - 1
			q = Fn6245(m, l0, l1, l2, l3, l4, e, g)
			b = m.M
			a = m.StepsLeft
			d = f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn6261(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, f, r, b, s, c, t, u, v, w, x, g, y, h, z, i int32
	var A, j, B, k, l, C, D, E, F, G, H, n, e, I, o, J int32
	var K, L, N, O, p int32
	q = m.G0
	f = q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if r != 0 {
		goto c
	}
	if l0 != 0 {
		goto e
	}
	b = f + 12
	if 0|b == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if s != 1346589253 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if c&1 == 0 {
		goto i
	}
	switch int32(4) {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 21:
		goto E
	case 22:
		goto F
	case 23:
		goto G
	case 24:
		goto H
	case 25:
		goto I
	case 26:
		goto J
	default:
		n = -34
	}
K:
	e = n
b:
	if e < 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = I
L:
	if 32 < uint32(o+1) {
		goto c
	}
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[169]))
	p = K
M:
	m.G0 = f + 16
	m.StepsLeft = d
	return p
c:
	L = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = d - 1
	N = Fn6249(m, l1, L)
	a = m.M
	d = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto N
	}
	p = N
	goto M
e:
	o = l0
	goto L
f:
	e = 4
	goto b
g:
	e = -51
	goto b
h:
	e = -31
	goto b
i:
	e = -32
	goto b
d:
	e = -55
	goto b
a:
	n = 0
	goto K
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto a
D:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + 112
	goto a
A:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	goto a
B:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	goto a
z:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	goto a
y:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	goto a
x:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == -1 {
		goto d
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>13) & 1
	goto a
u:
	if c&128 != 0 {
		goto O
	}
	k = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>7) & 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>10) & 1
	goto a
I:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j == -1 {
		goto d
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>11) & 1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>22) & 1
	goto a
H:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A<<3 + 88
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = (l1 + 20) & (c << 25 >> 31)
	goto a
o:
	if c&16 != 0 {
		goto Q
	}
	i = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto a
p:
	if c&16 != 0 {
		goto S
	}
	h = int32(uint32(c)>>8) & 2
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	goto a
J:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	goto a
E:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != -1 {
		goto a
	}
	goto d
n:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto a
m:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto a
l:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto a
S:
	h = 1
	goto T
Q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	i = z
	goto R
O:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	k = B
	goto P
N:
	m.StepsLeft = d
	return 0
}
func Fn6305(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, f, k, l int32
	m.StepsLeft = a - 1
	Fn4563(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[168]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[170]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[171]))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, _consts[169]))
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn4563(m, 12718600)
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
	m.StepsLeft = a - 1
	Fn6200(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[168])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn6200(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[170])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn6200(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[171])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn6250(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[169])) = 0
	goto i
}
func Fn6336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, f, d, g, h, i, s, e, j, k, l, n, t int32
	var u, v, o, w int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if q&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = b + 28
	if d == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(h != 31153)&base.B2i32(h != 7247) != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if g != 0 {
		goto c
	}
d:
	if i != -4 {
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s != -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[119]))
	j = *(*int32)(unsafe.Add(a, _consts[172]))
	if j == 0 {
		goto e
	}
	l = j
f:
	if uint32(e) <= 76 {
		goto g
	}
	n = 0
h:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[173]))))
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = c - 1
	v = Fn10499(m, t+11740984, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	o = 0
	m.StepsLeft = c - 1
	Fn3058(m, l0, o, 8, o, 3, 8457786, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto d
e:
	k = 29503808
	*(*int32)(unsafe.Add(a, _consts[172])) = k
	l = k
	goto f
g:
	n = e
	goto h
i:
	m.StepsLeft = c
	return
}
func Fn6347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, i, j, k, l, g, n, o, p, h, q, d, r, e int32
	var s int64
	f = -1
	if l1 == 0 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c == 0 {
		e = f
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+77)))
	if i == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn2091(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn10345(m, h, 2, 8540243, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return e
c:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*uint8)(unsafe.Add(b, uint32(c)+77)) = uint8(d)
	r = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	s = *(*int64)(unsafe.Add(b, uint32(c)+64))
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = s
	e = d
	goto a
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	k = Fn2092(m, c, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn10345(m, g, 2, 8540289, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn6348(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e, j, k, l, n int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+77)))
	if f == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if h == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(c)+64))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if j == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
h:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if l == 1 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2095(m, c)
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
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6351(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e, j, k, l, n int32
	_ = f
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn6317(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if h == 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)+64))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if j == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
f:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if l == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, c, e, j, k, v, l, n, o, d, w, x, p, y, q int32
	var r, z, s, g, A, B, C, D, t, f, E, h int32
	i = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	m.StepsLeft = b - 1
	e = Fn4501(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if e == i {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 12 {
		goto f
	}
	l = j
	n = e
g:
	if l&255 != 0 {
		goto h
	}
	o = 0
i:
	d = o
j:
	if d == 0 {
		h = 1
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn4654(m, d, c+15)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	p = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if y != p {
		h = p
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto k
	}
	s = d
	g = q
l:
	switch g {
	case 0:
		t = 8510066
		goto d
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	D = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	f = D
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn678(m, 2, 8497764, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	h = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
e:
	d = 0
	goto j
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	l = v
	n = k
	goto g
h:
	o = n
	goto i
c:
	m.StepsLeft = b
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	g = z
	goto l
d:
	f = t
	goto a
n:
	t = 8535465
	goto d
m:
	f = 8542427
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto a
}
func Fn6444(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, f, e, j, c, k, l, g, n int32
	h = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	d = Fn6441(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	f = 8
	e = *(*int32)(unsafe.Add(a, uint32(l0-f)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(d-f))) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if c != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if k&64 == 0 {
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(d-16))) = c
	} else {
	}
	g = 12
	n = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(d-g))) = n
	m.StepsLeft = b
	return d
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, d, c, z, n, e, f, g, o, p, q, h, r, i, j, k int32
	var s, t, u, l, v, w, A, B, x, C, D, E int32
	y = *(*int32)(unsafe.Add(b, _consts[20]))
	d = *(*int32)(unsafe.Add(b, uint32(y)+92))
	if l1 == d {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c == z {
		goto e
	}
f:
	if c != 5 {
		goto b
	}
	j = l1 + 16
	k = 8559478
	s = 5
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if t == u {
		goto h
	}
	w = t - u
i:
	if w != 0 {
		goto b
	}
a:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	x = 16
	m.StepsLeft = a - 1
	Fn3233(m, B+x, l1+x)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = a
	return 12715904
b:
	m.StepsLeft = a - 1
	D = Fn4408(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	m.StepsLeft = a
	return D
e:
	n = 16
	e = 0
	if c == e {
		i = e
		goto d
	}
	f = l1 + n
	g = d + n
	o = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if p == q {
		goto k
	}
	i = p - q
d:
	if i == 0 {
		goto a
	}
	goto f
k:
	h = 1
	r = o - h
	if r != 0 {
		f = f + h
		g = g + h
		o = r
		goto j
	}
	i = e
	goto d
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	w = 0
	goto i
c:
	m.StepsLeft = a
	return 0
}
func Fn6534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, f, l int32
	var e int64
	g = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 24)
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
	return c
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	d = Fn4555(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	f = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	f = 1
	goto e
}
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, e, i, j, k, l, n, o, p, q, r, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6559(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(k) <= 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6602(m, p, q, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8623062, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	Fn4471(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn6566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, i, d, j, k, f, l, n, o int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4960(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(96))
	m.StepsLeft = a - 1
	Fn98(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = j + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10610688
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(k-16)))
	l = *(*int32)(unsafe.Add(b, uint32(f)+36))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, f, 0, c+72)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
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
}
func Fn6578(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, o, p, q, r, e, s, f, g, h, j, t, k, c, u int32
	var l, v, w, x, i, y, z, A, B, C int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	q = Fn5469(m, p, 8437280, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6573(m, q, d+15)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if e == f {
		goto d
	}
	if e == 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	g = e
	h = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if j != t {
		goto h
	}
	k = 1
	if j != 0 {
		g = g + k
		h = h + k
		goto g
	}
	c = 1
b:
	if c == 0 {
		goto i
	}
j:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	if A == 1 {
		goto k
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	c = 1
	goto b
e:
	c = 0
	goto b
f:
	c = 0
	goto b
h:
	c = 0
	goto b
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	l = u + 1
	if l != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn4930(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn4504(m, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6572(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = l
	goto m
k:
	B = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, e, h, i, j, k, l int32
	d = l0
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == c {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if f != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	i = Fn10596(m, e+16)
	b = m.M
	a = m.StepsLeft
	if h != i {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn6588(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	d = d + 16
	c = c + 1
	goto c
f:
	m.StepsLeft = a
	return base.B2i32(uint32(l1) <= uint32(c))
a:
	goto f
d:
	m.StepsLeft = a - 1
	Fn677(m, c+1, 4, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn679(m, c+1, 8447528, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6589(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, h, i, l, n, o, e, p, f, g, q, r, s int32
	var t int32
	_ = s
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&8 != 0 {
		goto c
	}
	h = l0 + 48
	if c != 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a - 1
	l = Fn6586(m, i, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = o - 72
	m.StepsLeft = a - 1
	Fn6578(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = c
	g = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	s = Fn4559(m, e, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = f - 1
	g = g + 16
	goto f
c:
	d = 0
	m.StepsLeft = a - 1
	Fn672(m, 10, c, d, d, d)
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
b:
	m.StepsLeft = a
	return
d:
	i = h
	goto e
g:
	m.StepsLeft = a - 1
	Fn6587(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, p, n, d, q, c, r, s, o, e, t, i, f, u, v, j int32
	var g, w, x, h, k, y, z int32
	if l2 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = n - 72
	m.StepsLeft = a - 1
	Fn6578(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4959(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn98(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	o = 0
	e = *(*int32)(unsafe.Add(b, uint32(d)+20))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if t&4 != 0 {
		goto e
	}
	j = 8
	g = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == e {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		goto c
	}
	j = j + 24
	g = g + 1
	goto f
d:
	l = 0
	m.StepsLeft = a - 1
	Fn4470(m, l, 8566982, l)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
g:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(k))) = y + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10610720
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = k
	z = *(*int32)(unsafe.Add(b, uint32(n-24)))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = z
	m.StepsLeft = a
	return c
a:
	*(*int32)(unsafe.Add(b, uint32(c+72))) = h
	goto g
e:
	i = 8
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == e {
		h = e
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+i))))
	if v == 0 {
		i = i + 16
		f = f + 1
		goto h
	}
	h = f
	goto a
c:
	h = g
	goto a
	goto c
}
func Fn6609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, d, g, h, p, c, q, i, f, r, j, k, s, l, t int32
	var u, v, w, x, y, n int32
	_ = w
	e = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	c = p
a:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if c != 0 {
		goto c
	}
	n = e
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch q - 9 {
	case 0, 4:
		goto e
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	w = Fn7630(m, c, l, t, u, v, d+12, 2147483646)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = y
	goto d
e:
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto b
	}
	f = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if j != 0 {
		f = j
		goto h
	}
b:
	k = 0
j:
	l = k
	goto f
i:
	k = f
	goto j
g:
	m.StepsLeft = b
	return 0
}
func Fn6652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, d, e, f, g, l, n, h, i int32
	if uint32(l3) < 17 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn2358(m, j, l3+1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	e = d
	f = l3
	g = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto e
	}
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+d))) = uint8(i)
	m.StepsLeft = a
	return i
b:
	d = l1
	goto a
c:
	m.StepsLeft = a
	return 0
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(n)
	h = 1
	e = e + h
	f = f - h
	g = g + h
	goto d
}
func Fn6654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, l, g, h, n, i, o, j, p, q, k, r, d int32
	if l0 == 0 {
		goto c
	}
	e = 32
	if uint32(l1) <= uint32(e) {
		goto d
	}
	c = l1
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	m.StepsLeft = a - 1
	f = Fn2326(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	g = int32(uint32(c) >> 1)
	m.StepsLeft = a - 1
	h = Fn2342(m, f, g, 40)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn2333(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	m.StepsLeft = a - 1
	j = Fn2355(m, i, g*12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	k = Fn2324(m, q, 4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = k
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 40
	d = 0
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 3
d:
	c = e
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 2
}
func Fn6659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, d, c, e, o, f, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = base.I32_rem_u_s(h, l)
	d = k + n<<2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 17 <= uint32(e) {
		goto e
	}
	f = c
f:
	if l3 == e {
		goto g
	}
c:
	d = c + 24
	goto d
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return c
b:
	goto h
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o
	goto f
g:
	m.StepsLeft = a - 1
	p = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6692(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	switch c - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+84))
	m.StepsLeft = a - 1
	w = Fn2361(m, v, l0)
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
j:
	m.StepsLeft = a - 1
	s = Fn6689(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
i:
	m.StepsLeft = a - 1
	q = Fn6687(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
h:
	m.StepsLeft = a - 1
	o = Fn6689(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
g:
	m.StepsLeft = a - 1
	l = Fn6680(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
f:
	m.StepsLeft = a - 1
	j = Fn6682(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
e:
	m.StepsLeft = a - 1
	h = Fn6688(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a - 1
	f = Fn6680(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	d = Fn6672(m, l0)
	b = m.M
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
func Fn6702(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, c, i, j, d, e, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if l0 == f {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
			h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			c = h
		} else {
			c = b
		}
		i = *(*int32)(unsafe.Add(a, uint32(c)+36))
		if i != l0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	} else {
	}
	if d != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	return
}
func Fn6722(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, f, e, k, d, l, n, o, p, q, g, h int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	c = Fn2359(m, i, 96)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	h = 0
c:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	if l0 == f {
		goto d
	}
	e = f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	k = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = b - 1
	d = Fn2359(m, k, 56)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = c
	g = c
i:
	h = g
	goto c
d:
	e = l0
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	goto g
h:
	m.StepsLeft = b - 1
	o = Fn6710(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	goto i
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, g, d, n, o, h, c, e, i, j, p, k int32
	_ = n
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = f - (l + g)
	m.StepsLeft = a - 1
	n = Fn2567(m, l1, l2, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		m.StepsLeft = a
		return 2
	}
	c = g
	e = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(c) < uint32(f) {
			i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			j = c + 1
			if i == 0 {
				c = j
				continue
			}
			*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(i)
			c = j
			e = e + 1
			continue
			continue
		}
		break
		break
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(p+d))) = uint8(k)
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d
	m.StepsLeft = a
	return k
}
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, j, k, l, n, o, p, e int32
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l1 + d
	if uint32(c) < uint32(l2) {
		goto e
	}
	if uint32(l1) < uint32(c) {
		goto f
	}
b:
	e = c
c:
	m.StepsLeft = a
	return e
e:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[176])))
	if g != 255 {
		d = d + 1
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn6743(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		e = l2
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if j == 59 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
g:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6730(m, k, c, 48)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto h
f:
	m.StepsLeft = a - 1
	o = Fn6743(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		e = l2
		goto c
	}
	goto b
	goto b
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, l, e, n, o, f, g int32
	c = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != l2 {
		goto c
	}
	f = c
d:
	m.StepsLeft = a
	return f
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if uint32(g) <= 1114111 {
		goto f
	}
g:
	c = c + 1
	goto b
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[177]))))
	if d != 255 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if j == 59 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6730(m, k, c, 28)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
i:
	m.StepsLeft = a - 1
	n = Fn6809(m, l0, e, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto d
h:
	e = c + 1
	goto i
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g*10 + d
	goto g
}
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, i, j, k, f int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch c - 60 {
	case 0:
		goto e
	case 1:
		goto a
	case 2:
		goto f
	default:
	}
	if c != 45 {
		goto a
	}
	d = 1
	m.StepsLeft = a - 1
	g = Fn6743(m, l0, 8686459, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto g
	}
	e = l1 + d
h:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return f
d:
	f = l1
	goto c
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3498
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3490
	goto d
e:
	m.StepsLeft = a - 1
	i = Fn6743(m, l0, 8664608, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		f = l2
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3497
	m.StepsLeft = a
	return l1 + 1
b:
	m.StepsLeft = a
	return 0
g:
	e = l2
	goto h
}
func Fn6842(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = o, r, u, x
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if e == 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	A = Fn2336(m, z, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = A
	m.StepsLeft = a - 1
	C = Fn2325(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return C
b:
	m.StepsLeft = a
	return 0
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if c&1 != 0 {
		goto e
	}
	d = c
f:
	if d&2 != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	o = Fn2357(m, n, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	r = Fn2344(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	u = Fn2344(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	x = Fn2325(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = Fn6656(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
		i = *(*int32)(unsafe.Add(b, uint32(l0)+120))
		d = i
		goto f
	}
a:
	m.StepsLeft = a
	return 0
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	k = Fn6656(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = k
	goto h
}
func Fn6847(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var f, c, g, d, h, i, j, e, o, k, l, n, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	h = c + 1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto b
	}
	j = 4
	e = d - j
	o = *(*int32)(unsafe.Add(a, uint32(d+(g+c<<2)-j)))
	if o != l1 {
		d = e
		h = i
		goto a
	}
	k = -4 - e
	if k != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p - 1
b:
	m.StepsLeft = b
	return
c:
	l = g + c<<2 + e
	base.MemoryCopy(m, l, l+4, k)
	goto d
}
func Fn6855(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var f, c, g, d, h, i, j, e, o, k, l, n, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	h = c + 1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto b
	}
	j = 4
	e = d - j
	o = *(*int32)(unsafe.Add(a, uint32(d+(g+c<<2)-j)))
	if o != l1 {
		d = e
		h = i
		goto a
	}
	k = -4 - e
	if k != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p - 1
b:
	m.StepsLeft = b
	return
c:
	l = g + c<<2 + e
	base.MemoryCopy(m, l, l+4, k)
	goto d
}
func Fn6882(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, b, d, e, f, g, h, i, k int32
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+44)))
	if j&2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l1)+40))
	d = b - 100
	if int32(1)<<(uint(d)%32)&16810081 != 0 {
		goto b
	}
	e = 0
c:
	if e != 0 {
		goto a
	}
	f = b - 18
	if int32(1)<<(uint(f)%32)&4210721 != 0 {
		goto d
	}
	g = 0
e:
	if g != 0 {
		goto a
	}
	h = b - 168
	if int32(1)<<(uint(h)%32)&272629761 != 0 {
		goto f
	}
	i = 0
g:
	if base.B2i32(b == 55)|i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6904(m, l0, l1, 11)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
b:
	e = base.B2i32(uint32(d) <= 24)
	goto c
d:
	g = base.B2i32(uint32(f) <= 22)
	goto e
f:
	i = base.B2i32(uint32(h) <= 28)
	goto g
h:
	m.StepsLeft = a
	return
}
func Fn6913(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, d, l, n, e, o, p, q, r, s, f int32
	_ = l
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+88))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = j - k
	m.StepsLeft = b - 1
	l = Fn2567(m, c+8, i, d+1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto b
	}
	f = 2
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
b:
	if d != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	r = Fn6914(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, e, o, d)
	goto e
}
func Fn6915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, y, h, o, z, c, p, q, r, A, B, e, C, D, E, s int32
	var t, j, F, G, H, u, I, J, K, L, N, v, w, O, P, Q int32
	var f, d, R, S, T, i, k, U, V, g, W, X, Y, Z, x, aa int32
	var ab, n int32
	l = 0
	y = m.G0
	h = y - 16
	m.G0 = h
	if l2 == l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	k = l2
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	g = Fn6910(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if g == 0 {
		n = l
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	m.StepsLeft = b - 1
	x = Fn6735(m, l1, g+52, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x != 0 {
		n = l
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6703(m, k, g)
	a = m.M
	b = m.StepsLeft
k:
	n = g
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
h:
	o = h + 12
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == p {
		e = p
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(A+r<<2-4)))
	e = B
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if C != 1 {
		f = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != 2 {
		d = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = E - 178
	if base.B2i32(11 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&2371 == 0) != 0 {
		d = e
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
		goto m
	}
	if j != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	f = K
a:
	if f != 0 {
		d = f
		goto c
	}
	i = 0
b:
	m.G0 = c + 16
	k = i
	goto i
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 181 {
		i = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != 2 {
		i = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+92))
	i = T
	goto b
g:
	f = 0
	goto a
f:
	L = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if L != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = N - 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(O) <= uint32(v) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+v<<2)))
	f = Q
	goto a
m:
	if j != 0 {
		goto o
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(t)+92))
	i = H
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(F) <= uint32(G) {
		goto f
	}
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	f = j
	goto a
d:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn6705(m, k, g)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn6917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, f, c, g, h, j, k, l int32
	_ = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(i+e<<2-4)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = c - 142
	if int32(1)<<(uint(g)%32)&61451 != 0 {
		goto d
	}
	h = 0
e:
	if base.B2i32(h|(base.B2i32(c == 44)|base.B2i32(c == 113)) == 0)&base.B2i32(c != 53) != 0 {
		goto a
	}
	if l1 == c {
		goto f
	}
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	l = Fn2339(m, k)
	b = m.M
	a = m.StepsLeft
	goto c
g:
	m.StepsLeft = a
	return
a:
	goto g
d:
	h = base.B2i32(uint32(g) <= 15)
	goto e
f:
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j == l2 {
		goto a
	}
	goto b
	goto b
}
func Fn6921(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, o, c, i, j, k, d, e, p, l, q, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	c = o + h<<2 - 4
	i = h + 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	k = i - 1
	if k == j {
		f = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&-2 == 142 {
		goto c
	}
d:
	l = 0
	if base.B2i32(197 < uint32(e))|0 == l {
		goto e
	}
	n = 0
f:
	if base.B2i32(n != 0) == 0 {
		c = c - 4
		i = k
		goto b
	}
	f = l
a:
	m.StepsLeft = b
	return f
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 2 {
		f = d
		goto a
	}
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(e<<5)+uint32(_consts[178])))
	n = q & 8
	goto f
}
func Fn6932(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, e, f, n, o, p, q, g, c, h, i, r, s, j int32
	var t, u, v int32
	_, _, _ = k, n, t
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f != 0 {
		goto e
	}
	g = e
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == c {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto g
	}
	j = c
h:
	m.StepsLeft = b - 1
	t = Fn6935(m, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	k = Fn6689(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		goto d
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	n = Fn6713(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = q
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = s
	goto h
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, e, k, l, n, f int32
	g = m.G0
	c = g - 48
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h == 1 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	d = Fn6957(m, l0, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3637
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	m.StepsLeft = b - 1
	k = Fn6958(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6956(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = k
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn6979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, s, t, h, u, v, w, i, j, x, k, e, y, l, f int32
	var z, n, g, A, o, p, q, B, C, r, D, E int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if s == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = w + 24
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 8 {
		goto c
	}
	l = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if f == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z != 1 {
		l = f
		goto d
	}
	n = f
e:
	g = n
f:
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3546
	m.StepsLeft = b
	return l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if t != 0 {
		goto h
	}
	h = 3548
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return u
h:
	h = 3556
	goto i
a:
	g = 0
	goto f
c:
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if e == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y != 1 {
		k = e
		goto j
	}
	n = e
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if o != 0 {
		goto k
	}
	p = 3547
l:
	if o != 0 {
		goto m
	}
	q = 3548
n:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	C = Fn6980(m, B, A)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto o
	}
	r = q
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return D
k:
	p = 3557
	goto l
m:
	q = 3556
	goto n
o:
	r = p
	goto p
}
func Fn6994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c) <= uint32(h) {
		e = f
		goto a
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn2571(m, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l
a:
	if c != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 2
d:
	m.StepsLeft = b - 1
	d = Fn2358(m, l2, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	e = d
	goto a
b:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, e, n, c)
	goto f
}
func Fn7024(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, d, i, f, j, v, k, l, n, h, w, c int32
	var x, y, o, e, p, z, A, B, C, D, E, F, G, q, H, I int32
	m.StepsLeft = b - 1
	g = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if u == 1 {
		goto d
	}
	q = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+51)) = uint8(I)
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	m.StepsLeft = b
	return t
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = f & -261633
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		h = j | (f&261632 + 512)
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 262144 <= uint32(f) {
		goto e
	}
	l = 512
	if k != 1 {
		goto f
	}
	n = f&511 | l
g:
	h = n
b:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn7037(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	E = Fn6994(m, g, c+8, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return E
e:
	if k != 1 {
		goto h
	}
	h = j | 512
	goto b
f:
	n = l
	goto g
i:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if p != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = c
	goto m
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, o, p, q, d, r, s int32
	var t, u, v int32
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f != 3602 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, h, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6993(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn6992(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn7061(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g
	m.StepsLeft = b
	return l0 + 48
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = t
	m.StepsLeft = b
	return 0
}
func Fn7080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = l2 + 1
	if uint32(l3) <= uint32(c) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32((d-48)&255) <= 9 {
		goto c
	}
	if d != 46 {
		goto b
	}
	e = l2 + 2
	if uint32(l3) <= uint32(e) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if 9 < uint32((f-48)&255) {
		goto b
	}
c:
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+25)) = uint8(g)
	m.StepsLeft = a - 1
	h = Fn7081(m, l0, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return h
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 1
	m.StepsLeft = a
	return c
b:
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn7086(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, e, c, f, g, h, i, j, k, a int32
	b = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	switch b - 43 {
	case 0, 2:
		goto c
	default:
	}
	if 10 <= uint32((b-48)&255) {
		g = l0
		h = b
		goto b
	}
	return 1
a:
	return a
b:
	i = 0
	if h != 46 {
		a = i
		goto a
	}
	j = g + 1
	if uint32(l1) <= uint32(j) {
		a = i
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	a = base.B2i32(uint32((k-48)&255) < 10)
	goto a
d:
	f = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	if uint32((f-48)&255) < 10 {
		a = e
		goto a
	}
	g = c
	h = f
	goto b
c:
	e = 1
	c = l0 + e
	if uint32(c) < uint32(l1) {
		goto d
	}
	return 0
}
func Fn7108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(g) <= uint32(f) {
		goto b
	}
	d = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = 0
a:
	m.StepsLeft = b
	return e
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = g - h
	j = i >> 2
	if 4294966271 < uint32(j) {
		e = 13
		goto a
	}
	k = 2
	l = j + 1024
	m.StepsLeft = b - 1
	c = Fn2323(m, h, l<<(uint(k)%32))
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if c == 0 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c + l<<2
	d = c + i
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn7176(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, f, g, l, n, o, p, h, q int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&8 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = f - 16
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	if l == 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a - 1
	Fn7218(m, g, h, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn672(m, 10, d, e, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	h = l0 + 48
	goto f
}
func Fn7179(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, f, g, l, n, o, p, h, q int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&8 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = f - 16
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	if l == 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a - 1
	Fn7222(m, g, h, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn672(m, 10, d, e, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	h = l0 + 48
	goto f
}
func Fn7197(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, e, d, f, k, l, n, o, p, q, g, r, s int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = e - 16
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b - 1
	Fn7198(m, q+8, g, o, d)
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
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, e, f int32
	if l0 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if d != 0 {
			b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			*(*int32)(unsafe.Add(a, uint32(l2)+28)) = b
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l3
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
		e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l2)+28)) = e
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0 == f {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
	} else {
	}
	return
}
func Fn7233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, d, e, z, A, h, i, j, k, B, r, s, t, u, f, l int32
	var n, o, p, C, v, w, x, y, q, c int32
	if l0 == l1 {
		goto d
	}
	g = -1
	if l0 == 0 {
		c = g
		goto a
	}
	if l1 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != e {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l != n {
		goto h
	}
i:
	y = 0
j:
	q = y
b:
	c = q
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 1
f:
	if d == 0 {
		c = g
		goto a
	}
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z == 0 {
		c = g
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if A == 0 {
		c = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	i = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if h != i {
		goto l
	}
m:
	u = 0
n:
	f = u
c:
	if f != 0 {
		c = f
		goto a
	}
	goto g
k:
	m.StepsLeft = a
	return 1
l:
	if h == 0 {
		goto o
	}
	if i == 0 {
		goto p
	}
	j = h
	k = i
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	s = B - r
	if s != 0 {
		u = s
		goto n
	}
	t = 1
	if r != 0 {
		j = j + t
		k = k + t
		goto q
	}
	goto m
o:
	f = -1
	goto c
p:
	f = 1
	goto c
h:
	if l == 0 {
		goto r
	}
	if n == 0 {
		goto s
	}
	o = l
	p = n
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	w = C - v
	if w != 0 {
		y = w
		goto j
	}
	x = 1
	if v != 0 {
		o = o + x
		p = p + x
		goto t
	}
	goto i
r:
	q = -1
	goto b
s:
	q = 1
	goto b
}
func Fn7236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, e, Q, c, R, w, S, x, p, y, k, T, l, U, z int32
	var A, V, W, X, Y, Z, i, B, q, C, aa, D, f, E, ab, ac int32
	var r, h, d, ad, F, ae, G, s, H, n, af, o, ag, I, J, ah int32
	var ai, aj, ak, al, j, K, t, L, am, N, g, O, u int32
	var an, ao, ap int64
	v = 0
	P = m.G0
	e = P - 32
	m.G0 = e
	if base.B2i32(l0 == v)|base.B2i32(l1 == v) != 0 {
		u = 1
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q != 18 {
		goto g
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ap
	if l2 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ab != 2 {
		r = l2
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	r = ac
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	h = e + 8
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(h == d) != 0 {
		g = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad != 18 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G <= 0 {
		g = d
		goto a
	}
	s = d
	H = d
	n = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(af+s)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ag != 18 {
		j = n
		goto c
	}
	I = 1
	if h == o {
		g = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J == 0 {
		j = n
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah != J {
		j = n
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	ak = Fn5025(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		g = I
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = al
c:
	K = H + 1
	if K < j {
		s = s + 4
		H = K
		n = j
		goto j
	}
	O = 0
k:
	u = O
e:
	m.G0 = e + 32
	m.StepsLeft = b
	return u
g:
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		f = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R != 18 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 0 {
		f = c
		goto b
	}
	p = c
	y = c
	k = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(T+p)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U != 18 {
		i = k
		goto d
	}
	z = 1
	if l1 == l {
		f = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		i = k
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V != A {
		i = k
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Y = Fn5025(m, W, X)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		f = z
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Z
d:
	B = y + 1
	if B < i {
		p = p + 4
		y = B
		k = i
		goto m
	}
	E = 0
n:
	u = E
	goto e
b:
	E = f
	goto n
o:
	q = S
	C = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if l1 != aa {
		goto q
	}
	f = 1
	goto b
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 0 {
		f = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	goto o
q:
	D = C - 1
	if D != 0 {
		q = q + 4
		C = D
		goto p
	}
	f = c
	goto b
h:
	r = 0
	goto f
a:
	O = g
	goto k
r:
	t = ae
	L = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if h != am {
		goto t
	}
	g = 1
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= 0 {
		g = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	goto r
t:
	N = L - 1
	if N != 0 {
		t = t + 4
		L = N
		goto s
	}
	g = d
	goto a
}
func Fn7256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, j, c, k, l, g, n, o, h, p, i, q, r, s, e int32
	var t int32
	_ = q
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
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	c = j
a:
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(g)+24)))
	if o&255 == 2 {
		goto f
	}
	h = 12720804
g:
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	i = p
h:
	m.StepsLeft = a - 1
	q = Fn718(m, l1, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = 0
	m.StepsLeft = a - 1
	Fn6601(m, l0, s-16, e, e, e, 10610752)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, _consts[179]))
	i = n
	goto h
f:
	h = 12720852
	goto g
}
func Fn7270(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, p, j, d, q, c, k, r, l, e, s, n, f, o, g, h int32
	var t int32
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn7269(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if p != 1 {
		goto c
	}
	j = l0 + 44
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7268(m, d, l1)
	b = m.M
	a = m.StepsLeft
	j = d + 24
	goto e
a:
	m.StepsLeft = a
	return
f:
	if i == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = q
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn7269(m, c, l1)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto d
	}
	l = c + 44
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(l)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7268(m, e, l1)
	b = m.M
	a = m.StepsLeft
	l = e + 24
	goto g
c:
	goto f
h:
	if k == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s == 1 {
		goto i
	}
j:
	f = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if o != 0 {
		c = o
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if l0 == g {
		goto l
	}
	if g != 0 {
		f = g
		goto k
	}
	h = 0
	m.StepsLeft = a - 1
	Fn4470(m, h, 8686027, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto m
	}
	c = h
	goto b
d:
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		c = n
		goto b
	}
	goto j
l:
	c = 0
	goto b
m:
	m.StepsLeft = a
	return
}
func Fn7285(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, e, n, o, p, f, g, q, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if (base.B2i32(14 < uint32(g))|int32(base.Ui32(int32(10855))>>(uint(g)%32)))&1 != 0 {
		goto d
	}
	i = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
a:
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
		goto a
	}
f:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		goto g
	}
	h = 2
h:
	i = h
	goto e
g:
	h = 3
	goto h
}
func Fn7287(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, k, l, n, f, g, o, p, q int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(d-12)))
	if g == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g)+24)))
	if o != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7634(m, f)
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
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = a - 1
	Fn7631(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, e, l, n, o, f, p, q, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p == 1 {
		goto d
	}
	h = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if q != 0 {
		goto g
	}
	g = 2
h:
	h = g
	goto e
g:
	g = 3
	goto h
}
func Fn7333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, i, j, d, k, g, l, n, o, p, q, r, s int32
	var t, u int32
	_ = r
	e = 0
	if l0 == e {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
b:
	if c == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7331(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn7646(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+24)))
	if l != 2 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	p = Fn5420(m, n, d+16, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5432(m, c, p)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn5460(m, c, d+16, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7366(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, f, k, l, n, o, g, p, q, r int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	g = Fn5417(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7586(m, g, l1, e)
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
c:
	m.StepsLeft = a - 1
	Fn670(m)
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
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, n, o, p, g, d, q, h, i, r, s, j, t, u int32
	var v, w, x, y, e, z, A, B, k int32
	_ = A
	m.StepsLeft = a - 1
	f = Fn5241(m, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5275(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	d = Fn5297(m, p, g, l4, 32)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = -1
d:
	z = *(*int32)(unsafe.Add(b, uint32(g)+104))
	m.StepsLeft = a - 1
	A = Fn5267(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e < 0 {
		goto e
	}
	k = z
f:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn5245(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	h = 0
	m.StepsLeft = a - 1
	i = Fn7580(m, l2)
	b = m.M
	a = m.StepsLeft
	if i == h {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	j = s
h:
	m.StepsLeft = a - 1
	t = Fn6637(m, d, c, l2, l3, h, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn5268(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn5312(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = t | v | x
	goto d
g:
	j = 0
	goto h
e:
	k = e
	goto f
}
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, n, o, p, e, f, q, r, d int32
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
	switch i {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f < e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn6600(m, l0-16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = base.B2i32(f < q)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn7438(m, c, n, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = base.B2i32(p != 0)
	goto b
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
func Fn7466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, e, s, t, c, f, u, v, l, n, w, g, x, y, z int32
	var d, h, A, o, i, j, p, q int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = t
	f = s << 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u != 0 {
		goto i
	}
j:
	p = 16
	c = c + p
	f = f - p
	goto h
c:
	m.StepsLeft = b
	return q
a:
	q = l0 + 24
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == l1 {
		goto a
	}
	goto g
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		i = 0
	}
d:
	j = i
m:
	if j != 0 {
		q = j
		goto c
	}
	goto j
b:
	i = 0
	goto d
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = y
	h = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if A != 0 {
		goto o
	}
e:
	d = d + (x<<1&8 ^ 24)
	h = h - 1
	goto n
l:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if n == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w != l1 {
		goto b
	}
	j = l - 16
	goto m
o:
	m.StepsLeft = b - 1
	o = Fn7478(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		i = o
		goto d
	}
	goto e
	goto e
}
func Fn7473(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, k, e, l, n, o, p, f, q, r, s int32
	var t, u, v, w int32
	m.StepsLeft = a - 1
	c = Fn7476(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7450(m, l0, l1, 1, c+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(k)+108))
	m.StepsLeft = a - 1
	l = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	n = Fn4501(m, j, e, l)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(p)+104))
	m.StepsLeft = a - 1
	q = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn7452(m, c, o, l0, d, l1, f, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7451(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn7444(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	u = Fn5543(m, 8762000)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, l0, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, e, J, r, s, f, d, t, u, v, h, i, j, k, l int32
	var w, x, K, y, n, o, g, p, L, q, N, z, A, B, C, D int32
	var E, F, G, O, H, P int32
	I = m.G0
	c = I - 16
	m.G0 = c
	e = l0 + 20
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = l2 - J
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(s) {
		f = r
	} else {
		f = s
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v != 0 {
		if uint32(f) < uint32(d) {
			h = d
		} else {
			h = f
		}
		i = v + d<<2
		j = t
		k = h - d
		l = u
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if k == 0 {
				A = j
				B = h
				C = l
				break
			}
			w = 1
			x = *(*int32)(unsafe.Add(a, uint32(i)))
			K = base.B2i32(x == 10)
			if x == 10 {
				y = w
			} else {
				y = l + w
			}
			i = i + 4
			j = j + K
			k = k - 1
			l = y
			continue
			break
		}
	} else {
		if uint32(f) < uint32(d) {
			n = d
		} else {
			n = f
		}
		o = t
		g = d
		p = u
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if g == n {
				A = o
				B = n
				C = p
				break
			}
			L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			q = int32(*(*int8)(unsafe.Add(a, uint32(L+g))))
			N = base.B2i32(q&255 == 10)
			if q&255 == 10 {
				z = 1
			} else {
				z = p + base.B2i32(-65 < q)
			}
			o = o + N
			g = g + 1
			p = z
			continue
			break
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(G) <= 48 {
		O = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[180])))
		H = O
	} else {
		H = 8465772
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	m.StepsLeft = b - 1
	Fn6164(m, F, E, D, 8727643, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn7505(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, c, j, d, b, e, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 8 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) < uint32(d+b) {
		goto e
	}
	e = b << 2
	if e != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + b
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		goto a
	}
	goto c
d:
	return
e:
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, k+d<<2, c, e)
	goto g
}
func Fn7520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, f, w, n, d, x, o, y, p, i, q, j, k, r, z int32
	var s, g, t, c, A, B, u, C, v, D, E, F, h int32
	e = 0
	if l0 == e {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == 0 {
		goto d
	}
	f = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if w == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if n != 0 {
		f = n
		goto e
	}
d:
	d = 0
g:
	if d == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, _consts[181]))
	o = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if o == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	y = Fn6525(m, o, x)
	b = m.M
	a = m.StepsLeft
	p = y
j:
	if p == 0 {
		h = e
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	q = 8509412
	if i == q {
		goto k
	}
	if i == 0 {
		goto l
	}
	j = i
	k = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r != z {
		goto n
	}
	s = 1
	if r != 0 {
		j = j + s
		k = k + s
		goto m
	}
	g = 1
b:
	if g == 0 {
		h = e
		goto a
	}
	t = d + 12
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(t)))
	if c == 0 {
		h = e
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[181]))
	u = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if u == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	C = Fn6525(m, u, B)
	b = m.M
	a = m.StepsLeft
	v = C
q:
	if v == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	E = m.T0[l1].(func(*base.Module, int32) int32)(m, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto r
	}
	if E == 0 {
		goto c
	}
	h = c
a:
	m.StepsLeft = a
	return h
f:
	d = f
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	p = 0
	goto j
k:
	g = 1
	goto b
l:
	g = 0
	goto b
n:
	g = 0
	goto b
c:
	t = c + 24
	goto o
p:
	v = 0
	goto q
r:
	m.StepsLeft = a
	return 0
}
func Fn7528(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, t, i, u, j, e, k, f, g, l, v, n, d, w int32
	var o, h, p, q int32
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = r
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s != 1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, _consts[181]))
	i = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if i == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn6525(m, i, t)
	b = m.M
	a = m.StepsLeft
	j = u
f:
	if j != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if w != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		c = o
		goto a
	}
d:
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if p != 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if q != 0 {
		h = q
		goto i
	}
	c = 0
	goto a
j:
	m.StepsLeft = a
	return c
c:
	goto j
e:
	j = 0
	goto f
g:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = 8554524
	if e == k {
		goto k
	}
	if e == 0 {
		goto l
	}
	f = e
	g = k
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if l != v {
		goto n
	}
	n = 1
	if l != 0 {
		f = f + n
		g = g + n
		goto m
	}
	d = 1
b:
	if d != 0 {
		goto c
	}
	goto h
k:
	d = 1
	goto b
l:
	d = 0
	goto b
n:
	d = 0
	goto b
}
func Fn7552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, w, d, x, e, c, y, z, l, n, i, j, o, p, A int32
	var B, q, f, r, g, s, t, C, u, D, E, F, G, v, H int32
	_ = D
	h = 0
	if l0 == h {
		d = h
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	d = w
b:
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(b, _consts[182]))
	if e == c {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if z&1 != 0 {
		goto f
	}
	q = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(f == c)
	if f == c {
		g = r
		goto a
	}
	if f != 0 {
		q = f
		goto g
	}
	g = r
a:
	s = g
h:
	if s&1 != 0 {
		goto i
	}
	t = 12720804
j:
	C = *(*int32)(unsafe.Add(b, uint32(t)))
	u = C
k:
	m.StepsLeft = a - 1
	D = Fn718(m, l1, u)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	G = *(*int32)(unsafe.Add(b, uint32(d)+48))
	v = 0
	m.StepsLeft = a - 1
	Fn6601(m, l0, F-16, G, v, v, 10610872)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
e:
	y = *(*int32)(unsafe.Add(b, _consts[183]))
	u = y
	goto k
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if l == 0 {
		goto l
	}
	n = l + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		g = p
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+288))
	B = *(*int32)(unsafe.Add(b, uint32(A+i)))
	if B != c {
		n = j
		i = i + 4
		goto m
	}
	g = p
	goto a
l:
	s = 0
	goto h
i:
	t = 12720856
	goto j
}
func Fn7553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, w, d, x, e, c, y, z, l, n, i, j, o, p, A int32
	var B, q, f, r, g, s, t, C, u, D, E, F, G, v, H int32
	_ = D
	h = 0
	if l0 == h {
		d = h
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	d = w
b:
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(b, _consts[182]))
	if e == c {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if z&1 != 0 {
		goto f
	}
	q = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(f == c)
	if f == c {
		g = r
		goto a
	}
	if f != 0 {
		q = f
		goto g
	}
	g = r
a:
	s = g
h:
	if s&1 != 0 {
		goto i
	}
	t = 12720804
j:
	C = *(*int32)(unsafe.Add(b, uint32(t)))
	u = C
k:
	m.StepsLeft = a - 1
	D = Fn718(m, l1, u)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	G = *(*int32)(unsafe.Add(b, uint32(d)+36))
	v = 0
	m.StepsLeft = a - 1
	Fn6601(m, l0, F-16, G, v, v, 10610896)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
e:
	y = *(*int32)(unsafe.Add(b, _consts[183]))
	u = y
	goto k
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if l == 0 {
		goto l
	}
	n = l + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		g = p
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+288))
	B = *(*int32)(unsafe.Add(b, uint32(A+i)))
	if B != c {
		n = j
		i = i + 4
		goto m
	}
	g = p
	goto a
l:
	s = 0
	goto h
i:
	t = 12720856
	goto j
}
func Fn7564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, k, e, l, h, c, d, n, i, j int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	e = k
a:
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	c = Fn10596(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(j)
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn7573(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, o, g, p, q, r, d, e, h, s, f int32
	var t, u int32
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn709(m, j, 8461380, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	g = Fn5421(m, 0, n, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = r - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h == 0 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(h)))
	f = s
c:
	if f != 0 {
		goto f
	}
d:
	m.StepsLeft = a - 1
	Fn6183(m, d, g, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn6187(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, j, k, l, f, n, o, p, q, r, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 10 {
		goto d
	}
	f = l1
e:
	m.StepsLeft = a - 1
	n = Fn7621(m, f, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6602(m, p, q, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8422052, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + 8
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 1
	d = l3
	goto b
}
func Fn7631(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, e, j, k, l, n, o, f, d, p, q int32
	g = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+4))
	switch h - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
c:
	q = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = q
	goto b
e:
	m.StepsLeft = a - 1
	Fn7631(m, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = b + 44
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(f)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7631(m, d)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = d + 24
	goto g
f:
	m.StepsLeft = a - 1
	Fn7632(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if e != 0 {
		goto h
	}
d:
	k = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5434(m, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7633(m, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		b = k
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	j = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if j != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, c, d, h, i, f, p, q, u, g, j, k, l, r, v int32
	var s, e, t, w int32
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if o == n {
		goto c
	}
	d = o
	i = n
	c = d
	h = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn5466(m, l2, p)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto f
	}
g:
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	if h == t {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = f
i:
	m.StepsLeft = a - 1
	Fn6151(m, l0, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	d = f
	c = d
	goto d
c:
	m.StepsLeft = a
	return
b:
	d = f
	i = c
	c = d
	h = i
	goto d
e:
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if j == g {
		goto j
	}
	if j == 0 {
		goto k
	}
	if g == 0 {
		goto l
	}
	k = j
	l = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if r != v {
		goto n
	}
	s = 1
	if r != 0 {
		k = k + s
		l = l + s
		goto m
	}
	e = 1
a:
	if e == 0 {
		goto b
	}
	goto g
j:
	e = 1
	goto a
k:
	e = 0
	goto a
l:
	e = 0
	goto a
n:
	e = 0
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = f
	goto i
}
func Fn7641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, j, d, e, k, l, n, o, p, q, f int32
	_, _ = i, n
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn880(m, b+16, 50, 8419624, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = b + 16
	m.StepsLeft = a - 1
	k = Fn5465(m, l0, e)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn5389(m, l0, l1, b+16)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
e:
	m.G0 = b + 80
	m.StepsLeft = a
	return f
b:
	f = 0
	goto e
a:
	m.StepsLeft = a
	return 0
d:
	if d == 1001 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	n = Fn880(m, e, 50, 8602910, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = d + 1
	goto c
}
func Fn7643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, N, i, j, k, c, O, l, n, o, P, p, q, r, d, Q int32
	var s, t, u, R, v, w, x, e, S, y, z, T, A, U, B, C int32
	var D, f, V, E, F, G, W, H, I, J, g, X, K, L, Y, ab int32
	var Z, aa int32
	if l3 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[184])))
	if base.B2i32(h == 0)|base.B2i32(h != N) != 0 {
		l = h
		n = N
		goto c
	}
	i = l3 + 1
	j = 8509290
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if c == 0 {
		l = c
		n = k
		goto c
	}
	O = 1
	if c == k {
		i = i + O
		j = j + O
		goto h
	}
	l = c
	n = k
c:
	if l-n == 0 {
		goto i
	}
j:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[185])))
	if base.B2i32(u == 0)|base.B2i32(u != R) != 0 {
		y = u
		z = R
		goto d
	}
	v = l3 + 1
	w = 8443008
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if e == 0 {
		y = e
		z = x
		goto d
	}
	S = 1
	if e == x {
		v = v + S
		w = w + S
		goto k
	}
	y = e
	z = x
d:
	T = y - z
	if T == 0 {
		goto l
	}
m:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	W = int32(*(*uint8)(unsafe.Add(b, _consts[186])))
	if base.B2i32(G == 0)|base.B2i32(G != W) != 0 {
		K = G
		L = W
		goto e
	}
	H = l1 + 1
	I = 8680782
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if g == 0 {
		K = g
		L = J
		goto e
	}
	X = 1
	if g == J {
		H = H + X
		I = I + X
		goto n
	}
	K = g
	L = J
e:
	if T == 0 {
		goto b
	}
	if K-L == 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Y = Fn7642(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	if Y != 0 {
		Z = Y
		aa = 0
		goto p
	}
a:
	Z = 0
	aa = 14
p:
	*(*int32)(unsafe.Add(b, uint32(l2))) = aa
	m.StepsLeft = a
	return Z
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	P = int32(*(*uint8)(unsafe.Add(b, _consts[187])))
	if base.B2i32(o == 0)|base.B2i32(o != P) != 0 {
		s = o
		t = P
		goto f
	}
	p = l1 + 1
	q = 8568526
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if d == 0 {
		s = d
		t = r
		goto f
	}
	Q = 1
	if d == r {
		p = p + Q
		q = q + Q
		goto q
	}
	s = d
	t = r
f:
	if s-t != 0 {
		goto a
	}
	goto j
l:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	U = int32(*(*uint8)(unsafe.Add(b, _consts[186])))
	if base.B2i32(A == 0)|base.B2i32(A != U) != 0 {
		E = A
		F = U
		goto g
	}
	B = l1 + 1
	C = 8680782
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if f == 0 {
		E = f
		F = D
		goto g
	}
	V = 1
	if f == D {
		B = B + V
		C = C + V
		goto r
	}
	E = f
	F = D
g:
	if E-F != 0 {
		goto a
	}
	goto m
o:
	m.StepsLeft = a
	return 0
}
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, l, c, n, w, d, e, x, o, p, y, f, g, z, q, r int32
	var A, h, i, B, s, t, C, j, k, D, u, E int32
	v = m.G0
	l = 1024
	c = v - l
	m.G0 = c
	base.MemoryFill(m, c, int32(0), l)
	n = 8665274
	m.StepsLeft = a - 1
	w = Fn10596(m, n)
	b = m.M
	a = m.StepsLeft
	d = n
	e = w
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 0 {
			x = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			*(*int32)(unsafe.Add(b, uint32(c+x<<2))) = 1
			o = 1
			d = d + o
			e = e - o
			continue
		}
		break
		break
	}
	if l1&4096 != 0 {
		p = 8686401
		m.StepsLeft = a - 1
		y = Fn10596(m, p)
		b = m.M
		a = m.StepsLeft
		f = p
		g = y
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if g != 0 {
				z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
				*(*int32)(unsafe.Add(b, uint32(c+z<<2))) = 2
				q = 1
				f = f + q
				g = g - q
				continue
			}
			break
			break
		}
	} else {
	}
	if l1&8192 != 0 {
		r = 8686470
		m.StepsLeft = a - 1
		A = Fn10596(m, r)
		b = m.M
		a = m.StepsLeft
		h = r
		i = A
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if i != 0 {
				B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
				*(*int32)(unsafe.Add(b, uint32(c+B<<2))) = 3
				s = 1
				h = h + s
				i = i - s
				continue
			}
			break
			break
		}
	} else {
	}
	if l1&16384 != 0 {
		t = 8640771
		m.StepsLeft = a - 1
		C = Fn10596(m, t)
		b = m.M
		a = m.StepsLeft
		j = t
		k = C
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k != 0 {
				D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
				*(*int32)(unsafe.Add(b, uint32(c+D<<2))) = 4
				u = 1
				j = j + u
				k = k - u
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	Fn7664(m, l0, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = c + 1024
	m.StepsLeft = a
	return 0
}
func Fn7690(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, l, C, D, n, d, o, E, F, g, h int32
	var G, p, i, q, e, f, H, r, I, J, s, j, t, k, u, v int32
	var w int32
	_ = E
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	z = Fn709(m, y, 8625861, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	l = Fn7691(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D != 0 {
		goto b
	}
	if l != 0 {
		goto f
	}
	w = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto h
	}
	g = o
i:
	h = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+(G|g)<<2)))
	if p == -1 {
		goto c
	}
	i = p + h
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == d {
		k = i
		goto d
	}
	e = i
	f = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(H != g) != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != I {
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn10583(m, f+16, d+16, r)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		k = e
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s == -1 {
		goto c
	}
	j = s + h
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != d {
		e = j
		f = t
		goto j
	}
	k = j
d:
	u = k
k:
	if u != 0 {
		goto l
	}
	v = 2
m:
	w = v
	goto g
h:
	m.StepsLeft = b - 1
	E = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = F
	goto i
c:
	u = 0
	goto k
l:
	v = 3
	goto m
}
func Fn7754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, d, q, b, i, j, e, r, c, k, l, f, n, o, g, p int32
	h = 0
	if h < l4 {
		d = l4
	} else {
		d = h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = q - 1
	if d < b {
		i = d
	} else {
		i = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[188]))) = i
	j = 0
	if j < l3 {
		e = l3
	} else {
		e = j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r - 1
	if e < c {
		k = e
	} else {
		k = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189]))) = k
	l = 0
	if l < l2 {
		f = l2
	} else {
		f = l
	}
	if f < b {
		n = f
	} else {
		n = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190]))) = n
	o = 0
	if o < l1 {
		g = l1
	} else {
		g = o
	}
	if g < c {
		p = g
	} else {
		p = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[191]))) = p
	return
}
func Fn7785(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, c, e, f, k, l, g, h, n int32
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	e = 8590539
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = *(*int32)(unsafe.Add(b, _consts[192]))
	m.StepsLeft = a - 1
	Fn10554(m, f, 8458209, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10555(m, 10, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, h, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
d:
	e = l1
	goto e
}
func Fn7796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, J, d, j, K, L, N, v, g, p, w, k, O, P, x int32
	var Q, R, h, q, y, l, S, T, z, U, V, i, A, n, W, X int32
	var B, Y, C, Z, f, r, aa, ab, e, s, D, t, E, F, u, o int32
	var ac, G, ad, ae, H, af, ag, ah, ai int32
	I = m.G0
	c = I - 224
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if J&128 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ae&4194304 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn7788(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto g
	}
	v = j
	g = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	p = int32(uint32(d) >> 16)
	w = p & 255
	if base.B2i32(uint32(w-123) < 4294967238)|base.B2i32(uint32(w-91) < 6) == 0 {
		goto i
	}
	k = c + g
	O = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
	P = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(P)
	x = 15
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p&x)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&x)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(R)
	h = g + 4
j:
	q = int32(uint32(d) >> 8)
	y = q & 255
	if base.B2i32(uint32(y-123) < 4294967238)|base.B2i32(uint32(y-91) < 6) == 0 {
		goto k
	}
	l = h + c
	S = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	T = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(T)
	z = 15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q&z)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&z)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(V)
	i = h + 4
l:
	A = d & 255
	if base.B2i32(uint32(A-123) < 4294967238)|base.B2i32(uint32(A-91) < 6) == 0 {
		goto m
	}
	n = i + c
	W = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(W)
	X = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(X)
	B = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d&B)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(Y)
	C = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(C)%32))&B)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(Z)
	f = i + C
n:
	r = f + c
	if l1 == 0 {
		goto o
	}
	ab = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ab)
	e = -195
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = e + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if D == 0 {
		goto q
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if E == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if F == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(F)
	u = e + 3
	if u != 0 {
		e = u
		goto p
	}
	o = u + f + 197
c:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(ac)
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	K = 93
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(N)
	v = 91
	g = 4
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(p)
	h = g + 1
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(q)
	i = h + 1
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(d)
	f = i + 1
	goto n
o:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	goto t
q:
	o = e + f + 197
	goto c
s:
	o = e + f + 199
	goto c
r:
	o = e + f + 198
	goto c
a:
	m.StepsLeft = b
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if H != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn7788(m, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7812(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var e, f, d, c, h, i, g int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	if 7 < uint32(e) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch e - 1 {
	case 0:
		d = 10811744
		goto b
	case 1:
		goto c
	default:
	case 3:
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	if f == 0 {
		goto a
	}
	c = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d+h))))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(i)
	g = c + 1
	if uint32(g) < uint32(l1+f) {
		c = g
		goto e
	}
	goto a
d:
	d = 10812256
	goto b
c:
	d = 10812000
	goto b
}
func Fn7817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
	} else {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		if c&16 == 0 {
		} else {
			d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
			if d == 3 {
				if l2 != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(l1)+116))
					*(*int32)(unsafe.Add(a, uint32(l2))) = e
				} else {
				}
				if l4 == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l4))) = l1 + 120
				}
			} else {
				if l4 != 0 {
					*(*int32)(unsafe.Add(a, uint32(l4))) = l1 + 120
				} else {
				}
				if l2 == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l2))) = 0
				}
			}
			if l3 == 0 {
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
				*(*int32)(unsafe.Add(a, uint32(l3))) = f
			}
		}
	}
	return
}
func Fn7893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, d, e, f, g, h, c, j, k, l int32
	i = m.G0
	d = i - 16
	e = 16711935
	*(*int32)(unsafe.Add(b, uint32(d)+11)) = base.I32_rotr(l1, int32(24))&e | base.I32_rotr(l1&e, int32(8))
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+724))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+728))
	h = 5
	c = g + f*h - h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+11))
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == k {
		goto c
	}
	if uint32(g) < uint32(c) {
		c = c - 5
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	m.StepsLeft = a
	return l
}
func Fn7911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, f, i, j, k, l, n, o, g, p, e int32
	d = 0
	if l1 < d {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn7704(m, f, 2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	n = Fn7915(m, c, l<<1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p < l1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	e = 1
	goto a
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	goto e
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, g, j, h, i, d, k, l, f int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c < e {
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g <= c {
		f = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = j - c
	if h < l2 {
		goto b
	}
	i = l2
c:
	if g < i+c {
		goto d
	}
	d = i
e:
	if d < 0 {
		f = e
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + d
	f = d
a:
	return f
b:
	if h <= 0 {
		f = e
		goto a
	}
	i = h
	goto c
d:
	d = g - c
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, l1, k+c, d)
	goto g
}
func Fn7942(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var a, c, e, d float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(1)) != 0 {
		c = base.F64_mul(a, a)
		m.StepsLeft = b
		return base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_mul(c, float64(0.5))), c), float64(0.6666666666666666))
	}
	if base.F64_lt(a, float64(2)) != 0 {
		m.StepsLeft = b - 1
		e = Fn10526(m, base.F64_sub(float64(2), a), float64(3))
		b = m.StepsLeft
		d = base.F64_div(e, float64(6))
	} else {
		d = float64(0)
	}
	m.StepsLeft = b
	return d
}
func Fn7969(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, x, l, n, y, z, A, B, d, v, w, g, C, o, p, D float64
	var E, F, G, e, h, H, q, r, I, J, K, L, f float64
	var N, i, s, O, P, j, t, Q, R, k, u, S int32
	if base.F64_ne(l0, float64(0)) != 0 {
		c = base.F64_mul(l0, float64(3.141592653589793))
		N = m.G0
		i = N - 16
		m.G0 = i
		s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if uint32(s) <= 1072243195 {
			if uint32(s) < 1045430272 {
				d = c
			} else {
				m.StepsLeft = a - 1
				x = Fn10510(m, c, float64(0), 0)
				b = m.M
				a = m.StepsLeft
				d = x
			}
		} else {
			if 2146435072 <= uint32(s) {
				d = base.F64_sub(c, c)
			} else {
				m.StepsLeft = a - 1
				O = Fn10509(m, c, i)
				b = m.M
				a = m.StepsLeft
				l = *(*float64)(unsafe.Add(b, uint32(i)+8))
				n = *(*float64)(unsafe.Add(b, uint32(i)))
				switch O&3 - 1 {
				case 0:
					m.StepsLeft = a - 1
					z = Fn10508(m, n, l)
					b = m.M
					a = m.StepsLeft
					d = z
				case 1:
					m.StepsLeft = a - 1
					A = Fn10510(m, n, l, 1)
					b = m.M
					a = m.StepsLeft
					d = base.F64_neg(A)
				case 2:
					m.StepsLeft = a - 1
					B = Fn10508(m, n, l)
					b = m.M
					a = m.StepsLeft
					d = base.F64_neg(B)
				default:
					m.StepsLeft = a - 1
					y = Fn10510(m, n, l, 1)
					b = m.M
					a = m.StepsLeft
					d = y
				}
			}
		}
		m.G0 = i + 16
		v = base.F64_div(d, c)
	} else {
		v = float64(1)
	}
	w = base.F64_div(l0, l1)
	g = base.F64_mul(w, float64(6.283185307179586))
	P = m.G0
	j = P - 16
	m.G0 = j
	t = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if uint32(t) <= 1072243195 {
		if uint32(t) < 1044816030 {
			e = float64(1)
		} else {
			m.StepsLeft = a - 1
			C = Fn10508(m, g, float64(0))
			b = m.M
			a = m.StepsLeft
			e = C
		}
	} else {
		if 2146435072 <= uint32(t) {
			e = base.F64_sub(g, g)
		} else {
			m.StepsLeft = a - 1
			Q = Fn10509(m, g, j)
			b = m.M
			a = m.StepsLeft
			o = *(*float64)(unsafe.Add(b, uint32(j)+8))
			p = *(*float64)(unsafe.Add(b, uint32(j)))
			switch Q&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				E = Fn10510(m, p, o, 1)
				b = m.M
				a = m.StepsLeft
				e = base.F64_neg(E)
			case 1:
				m.StepsLeft = a - 1
				F = Fn10508(m, p, o)
				b = m.M
				a = m.StepsLeft
				e = base.F64_neg(F)
			case 2:
				m.StepsLeft = a - 1
				G = Fn10510(m, p, o, 1)
				b = m.M
				a = m.StepsLeft
				e = G
			default:
				m.StepsLeft = a - 1
				D = Fn10508(m, p, o)
				b = m.M
				a = m.StepsLeft
				e = D
			}
		}
	}
	m.G0 = j + 16
	h = base.F64_mul(w, float64(3.141592653589793))
	R = m.G0
	k = R - 16
	m.G0 = k
	u = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(u) <= 1072243195 {
		if uint32(u) < 1044816030 {
			f = float64(1)
		} else {
			m.StepsLeft = a - 1
			H = Fn10508(m, h, float64(0))
			b = m.M
			a = m.StepsLeft
			f = H
		}
	} else {
		if 2146435072 <= uint32(u) {
			f = base.F64_sub(h, h)
		} else {
			m.StepsLeft = a - 1
			S = Fn10509(m, h, k)
			b = m.M
			a = m.StepsLeft
			q = *(*float64)(unsafe.Add(b, uint32(k)+8))
			r = *(*float64)(unsafe.Add(b, uint32(k)))
			switch S&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				J = Fn10510(m, r, q, 1)
				b = m.M
				a = m.StepsLeft
				f = base.F64_neg(J)
			case 1:
				m.StepsLeft = a - 1
				K = Fn10508(m, r, q)
				b = m.M
				a = m.StepsLeft
				f = base.F64_neg(K)
			case 2:
				m.StepsLeft = a - 1
				L = Fn10510(m, r, q, 1)
				b = m.M
				a = m.StepsLeft
				f = L
			default:
				m.StepsLeft = a - 1
				I = Fn10508(m, r, q)
				b = m.M
				a = m.StepsLeft
				f = I
			}
		}
	}
	m.G0 = k + 16
	m.StepsLeft = a
	return base.F64_mul(base.F64_add(base.F64_mul(e, float64(0.07999999821186066)), base.F64_add(base.F64_mul(f, float64(0.5)), float64(0.41999998688697815))), v)
}
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, g, h, i, j, k, l, n, o, p, q, r, s, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	e = 1
	m.StepsLeft = a - 1
	g = Fn7773(m, c+12, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn7773(m, c+8, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn7773(m, c+4, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = n
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = o
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = p
	if l2 != 0 {
		goto c
	}
d:
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	q = Fn7773(m, c, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l1)+60)) = s
	goto d
}
func Fn8163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, d, p, q, g, h, i, r, j, e, s, t int32
	var u, v, f, w int32
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 10 {
		goto c
	}
	d = l0
d:
	m.StepsLeft = b - 1
	p = Fn4654(m, d, c+15)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if g == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return g ^ 1
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + 8
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 10 {
		goto g
	}
	j = d
	e = h
h:
	if e == 0 {
		goto i
	}
	if e == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	v = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	f = v
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn678(m, 2, 8497590, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = r
	goto h
i:
	f = 8510066
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = u + 16
	goto b
}
func Fn8206(m *base.Module, l0 int32, l1 int32) int32 {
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
					Fn8204(m, l0)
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
			Fn8204(m, l0)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967296
			y = 0
		}
	}
	m.StepsLeft = b
	return y
}
func Fn8209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, k, x, y, l, L, N, c, g, d, r, s, n, o, z, i int32
	var O, A, B, C, D, E, P, t, Q, F, u, R, S, e, h, f int32
	var v, w, p, q, G, j, T, H, I, J, U int32
	K = m.G0
	k = K - 16
	m.G0 = k
	x = 3
	y = l2 << (uint(x) % 32)
	l = int32(uint32(y) >> (uint(x) % 32))
	L = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if L != 0 {
		D = 1
	} else {
		N = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(N) >> 3)
		g = l1
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l) <= uint32(d) {
				D = 0
				break
			}
			r = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			s = l - d
			if r|base.B2i32(uint32(s) < uint32(c)) == 0 {
				n = g
				o = 0 - d
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l+o) {
						m.StepsLeft = a - 1
						Fn8201(m, l0, n, 0, c)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn8204(m, l0)
						b = m.M
						a = m.StepsLeft
						n = n + c
						o = o - c
						continue
					}
					break
					break
				}
				g = n
				d = 0 - o
				continue
			}
			z = c - r
			if uint32(s) < uint32(z) {
				i = s
			} else {
				i = z
			}
			m.StepsLeft = a - 1
			Fn8201(m, l0, g, r, i)
			b = m.M
			a = m.StepsLeft
			O = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			A = O + i
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = A
			B = g + i
			C = d + i
			if c != A {
				g = B
				d = C
				continue
			}
			m.StepsLeft = a - 1
			Fn8204(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			g = B
			d = C
			continue
			break
		}
	}
	E = y & 7
	if D|base.B2i32(E == 0) != 0 {
	} else {
		P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
		t = P << (uint(E) % 32)
		Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l))))
		F = int32(int64(t) | int64(Q))
		if uint32(t) <= 255 {
			*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(F)
		} else {
			*(*uint8)(unsafe.Add(b, uint32(k)+15)) = uint8(F)
			u = 1
			R = *(*int32)(unsafe.Add(b, uint32(l0)+208))
			if R != 0 {
			} else {
				S = *(*int32)(unsafe.Add(b, uint32(l0)+200))
				e = int32(uint32(S) >> 3)
				h = k + 15
				f = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(u) <= uint32(f) {
						break
					}
					v = *(*int32)(unsafe.Add(b, uint32(l0)+204))
					w = u - f
					if v|base.B2i32(uint32(w) < uint32(e)) == 0 {
						p = h
						q = 0 - f
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if uint32(e) <= uint32(u+q) {
								m.StepsLeft = a - 1
								Fn8201(m, l0, p, 0, e)
								b = m.M
								a = m.StepsLeft
								m.StepsLeft = a - 1
								Fn8204(m, l0)
								b = m.M
								a = m.StepsLeft
								p = p + e
								q = q - e
								continue
							}
							break
							break
						}
						h = p
						f = 0 - q
						continue
					}
					G = e - v
					if uint32(w) < uint32(G) {
						j = w
					} else {
						j = G
					}
					m.StepsLeft = a - 1
					Fn8201(m, l0, h, v, j)
					b = m.M
					a = m.StepsLeft
					T = *(*int32)(unsafe.Add(b, uint32(l0)+204))
					H = T + j
					*(*int32)(unsafe.Add(b, uint32(l0)+204)) = H
					I = h + j
					J = f + j
					if e != H {
						h = I
						f = J
						continue
					}
					m.StepsLeft = a - 1
					Fn8204(m, l0)
					b = m.M
					a = m.StepsLeft
					*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
					h = I
					f = J
					continue
					break
				}
			}
			U = int32(uint32(t) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(U)
		}
	}
	m.G0 = k + 16
	m.StepsLeft = a
	return
}
func Fn8250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, h, N, O, P, aN, aO, aP, aQ, aR, aS, aT, aU, Q, R, S int32
	var T, U, V, W, X, p, q, r, s, t, u, v, Y, Z, aa, ab int32
	var ac, ad, w, ae, j, af, ag, f, g, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, k, K, l, L, c, d, ah, ai, aj, ak int32
	var al, e, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, i, n, o, aV int32
	var aW, aX, aY, aZ int32
	var a0 int64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if aM != 0 {
		h = -32
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 0 {
				N = *(*int32)(unsafe.Add(a, uint32(l1+73+h+32)))
				O = 16711935
				*(*int32)(unsafe.Add(a, uint32(l1+h - -64))) = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
				h = h + 4
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn8249(m, l1)
		a = m.M
		b = m.StepsLeft
		P = 32
		m.StepsLeft = b - 1
		Fn10581(m, l1+P, P)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = a0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = aO
	q = aP
	r = aQ
	s = aR
	t = aS
	u = aT
	v = aU
	Y = S
	Z = T
	aa = U
	ab = V
	ac = W
	ad = X
	w = aN
	ae = Q
	j = 0
	af = R
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if j != 8 {
			ag = j << 11
			f = ag + 10851712
			g = ag + 10850688
			x = p
			y = q
			z = r
			A = s
			B = t
			C = u
			D = v
			E = Y
			F = Z
			G = aa
			H = ab
			I = ac
			J = ad
			k = -16
			K = w
			l = ae
			L = af
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if k != 0 {
					c = 255
					d = 2
					ah = *(*int32)(unsafe.Add(a, uint32(g+l&c<<(uint(d)%32))))
					ai = ah ^ L
					aj = *(*int32)(unsafe.Add(a, uint32(g+ai&c<<(uint(d)%32))))
					ak = aj ^ E
					al = *(*int32)(unsafe.Add(a, uint32(f+ak&c<<(uint(d)%32))))
					e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
					am = al ^ F
					an = *(*int32)(unsafe.Add(a, uint32(f+am&c<<(uint(d)%32))))
					ao = an ^ G
					ap = *(*int32)(unsafe.Add(a, uint32(g+ao&c<<(uint(d)%32))))
					aq = ap ^ H
					ar = *(*int32)(unsafe.Add(a, uint32(g+aq&c<<(uint(d)%32))))
					as = ar ^ I
					at = *(*int32)(unsafe.Add(a, uint32(f+as&c<<(uint(d)%32))))
					au = at ^ J
					av = *(*int32)(unsafe.Add(a, uint32(f+au&c<<(uint(d)%32))))
					aw = av ^ D
					ax = *(*int32)(unsafe.Add(a, uint32(g+aw&c<<(uint(d)%32))))
					ay = ax ^ C
					az = *(*int32)(unsafe.Add(a, uint32(g+ay&c<<(uint(d)%32))))
					aA = az ^ B
					aB = *(*int32)(unsafe.Add(a, uint32(f+aA&c<<(uint(d)%32))))
					aC = aB ^ A
					aD = *(*int32)(unsafe.Add(a, uint32(f+aC&c<<(uint(d)%32))))
					aE = aD ^ z
					aF = *(*int32)(unsafe.Add(a, uint32(g+aE&c<<(uint(d)%32))))
					aG = aF ^ y
					aH = *(*int32)(unsafe.Add(a, uint32(g+aG&c<<(uint(d)%32))))
					aI = aH ^ x
					aJ = *(*int32)(unsafe.Add(a, uint32(f+aI&c<<(uint(d)%32))))
					aK = aJ ^ (ah ^ K)
					aL = *(*int32)(unsafe.Add(a, uint32(f+aK&c<<(uint(d)%32))))
					x = base.I32_rotr(aL^aI, e)
					y = base.I32_rotr(aJ^aG, e)
					z = base.I32_rotr(aH^aE, e)
					A = base.I32_rotr(aF^aC, e)
					B = base.I32_rotr(aD^aA, e)
					C = base.I32_rotr(aB^ay, e)
					D = base.I32_rotr(az^aw, e)
					E = base.I32_rotr(an^ak, e)
					F = base.I32_rotr(ap^am, e)
					G = base.I32_rotr(ar^ao, e)
					H = base.I32_rotr(at^aq, e)
					I = base.I32_rotr(av^as, e)
					J = base.I32_rotr(ax^au, e)
					k = k + 4
					K = base.I32_rotr(aK, e)
					l = base.I32_rotr(l^aj^aL, e)
					L = base.I32_rotr(al^ai, e)
					continue
				}
				break
				break
			}
			p = x
			q = y
			r = z
			s = A
			t = B
			u = C
			v = D
			Y = E
			Z = F
			aa = G
			ab = H
			ac = I
			ad = J
			w = K
			ae = l
			j = j + 1
			af = L
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v ^ X
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u ^ W
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = t ^ V
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s ^ U
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r ^ T
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q ^ S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p ^ R
	*(*int32)(unsafe.Add(a, uint32(l1))) = w ^ Q
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 32 {
			n = l0 + i
			o = l1 + i
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aV)
			aW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
			*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(aW)
			aX = *(*int32)(unsafe.Add(a, uint32(o)))
			aY = int32(uint32(aX) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(aY)
			aZ = *(*int32)(unsafe.Add(a, uint32(o)))
			*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aZ)
			i = i + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(108))
	m.StepsLeft = b
	return
}
func Fn8255(m *base.Module, l0 int32, l1 int32) {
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
	Fn8256(m, l0, d)
	c = m.M
	a = m.StepsLeft
	m.G0 = d + 32
	m.StepsLeft = a
	return
}
func Fn8259(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8281(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, k, i, j, l, f, n, d int32
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4501(m, l1, 8595691, 4)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		d = e
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 10 {
		goto b
	}
	i = c
	j = g
c:
	if j&255 == 4 {
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn10345(m, f, 8192, 8680515, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = f
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	i = h + 8
	j = k
	goto c
d:
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	d = l
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn8429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, i, j, k, l, n, o, p, q, d, h, r, s, t int32
	var c int32
	_ = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	if f < 2 {
		goto c
	}
	g = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, int32(uint32(e)>>16)&255, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		c = g
		goto b
	}
	if f == 2 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, int32(uint32(e)>>8)&255, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		c = g
		goto b
	}
c:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == d {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	s = m.T0[h].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = d
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, d, e, h, i, j, k int32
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
		i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		if i < 0 {
			j = -1
		} else {
			j = i & 255
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = j
		k = 1
		b = b + k
		d = d + 4
		e = e - k
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var c, f, b, d, g, e, j, k, h int32
	c = l2
	f = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= b {
		goto d
	}
	d = b + (c - 1)
	g = 1
	e = d >> (uint(g) % 32)
	j = int32(*(*uint16)(unsafe.Add(i, uint32(l1+d&2147483646<<(uint(g)%32)))))
	if uint32(l0) < uint32(j) {
		goto e
	}
	k = int32(*(*uint16)(unsafe.Add(i, uint32(l1+(d<<1|2)))))
	if uint32(l0&65535) <= uint32(k) {
		h = e
		goto a
	}
	b = e + 1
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
	c = e
	f = b
	goto b
}
func Fn8548(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, i, j, k, l, n, o, p, q, r, s, t, e, f int32
	var u, v, w, c int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if g != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		c = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	v = m.T0[f].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
a:
	m.StepsLeft = b
	return c
c:
	d = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 27, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 40, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 66, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn8566(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, i, j, k, l, n, o, p, q, r, s, t, d, f int32
	var u, v, w, c int32
	_ = v
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if g != 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == d {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	v = m.T0[f].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = d
a:
	m.StepsLeft = b
	return c
c:
	e = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 27, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 40, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 66, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		c = e
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn8601(m *base.Module, l0 int32) int32 {
	var b, c, d, a int32
	b = l0 - 65
	if uint32(b&255) < 26 {
		a = b
	} else {
		if uint32((l0-97)&255) <= 25 {
			a = l0 - 71
		} else {
			c = 255
			if uint32((l0-48)&c) <= 9 {
				a = l0 + 4
			} else {
				d = l0 - 43
				if 2 < uint32(d&255) {
					a = c
				} else {
					a = int32(base.Ui32(int32(16531262)) >> (uint(d<<3&248) % 32))
				}
			}
		}
	}
	return a & 255
}
func Fn8675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var f, g, i, j, b, c, h, e, k, l int32
	f = 1
	g = l1 << (uint(f) % 32)
	i = int32(*(*uint16)(unsafe.Add(d, uint32(g)+uint32(_consts[195]))))
	j = int32(*(*uint16)(unsafe.Add(d, uint32(g)+uint32(_consts[196]))))
	b = i - f
	c = j
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b < c {
			break
		}
		h = int32(uint32(b+c) >> 1)
		e = h & 2147483646
		k = *(*int32)(unsafe.Add(d, uint32(h<<2|4)+uint32(_consts[197])))
		if uint32(k) < uint32(l0) {
			c = e + 2
			continue
		}
		l = *(*int32)(unsafe.Add(d, uint32(e<<2)+uint32(_consts[197])))
		if uint32(l) <= uint32(l0) {
			break
		}
		b = e - 2
		continue
		break
	}
	m.StepsLeft = a
	return base.B2i32(c <= b)
}
func Fn8686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, c, n, d, i, o, j, e, p, q, f, k, g int32
	l = l0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h) < uint32(c) {
		goto b
	}
	d = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(i^d) < uint32(c) {
		g = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	m.StepsLeft = b - 1
	e = Fn4995(m, o, 1, j, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if e == 0 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = q
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(l)
	g = 0
a:
	m.StepsLeft = b
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = h
	k = n
	goto d
c:
	m.StepsLeft = b
	return 0
}
func Fn8700(m *base.Module, l0 int32) {
	a := m.M
	var d, b int32
	var c, e int64
	d = 11569280
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	b = 0
	base.MemoryFill(m, l0+20, b, int32(44))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	e = 270582939649
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 11662016
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+123)) = b
	return
}
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var c, e, g, j, k, b, f, l, n, h, i int32
	if l2 < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(d, _consts[198]))
	b = l0
	f = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < f {
		goto d
	}
	if uint32(l1) < uint32(b) {
		goto e
	}
	h = b
f:
	i = h
g:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	c = l1
	e = l2
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= e {
		i = c
		goto g
	}
	if uint32(c) <= uint32(l0) {
		goto a
	}
	g = c - 1
	j = int32(*(*int8)(unsafe.Add(d, uint32(g))))
	c = g
	e = e + base.B2i32(-65 < j)
	goto h
d:
	if uint32(l1) <= uint32(b) {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	n = int32(*(*uint8)(unsafe.Add(d, uint32(k+l))))
	b = b + n
	f = f - 1
	goto c
e:
	h = l1
	goto f
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, f, h, i, j, k, d, l, e, n, c, o, p, q int32
	if l1 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	f = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = f
	if l1 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h == 0 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(b, _consts[201])) = uint8(i)
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn8702(m, l1+16, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn10345(m, 8524914, 8192, 8585820, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto f
	}
b:
	m.StepsLeft = a
	return 0
g:
	f = l1 + 16
	goto h
i:
	m.StepsLeft = a
	return 0
a:
	d = *(*int32)(unsafe.Add(b, _consts[199]))
	if d != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(b, _consts[200]))
	if e != 0 {
		goto l
	}
c:
	c = 8666661
d:
	o = 0
	*(*uint8)(unsafe.Add(b, _consts[201])) = uint8(o)
	m.StepsLeft = a - 1
	p = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn8702(m, c, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto i
j:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if l != 0 {
		c = d
		goto d
	}
	goto k
l:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n != 0 {
		c = e
		goto d
	}
	goto c
	goto c
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, j, k, l, e, n int32
	_ = k
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn327(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(f)
	d = int32(*(*uint8)(unsafe.Add(b, _consts[202])))
	if d != 0 {
		goto c
	}
	c = 11660000
d:
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g == 1 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	k = Fn4561(m, 12624152, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
g:
	if d != 0 {
		goto h
	}
	e = 11662672
i:
	m.StepsLeft = a - 1
	Fn1365(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
c:
	c = 11662672
	goto d
e:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	e = 11660000
	goto i
}
func Fn8837(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, n, e, o, f, p, q, g, h, i, r, s int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, _consts[204]))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	d = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != d {
		goto b
	}
	f = l0 + 48
	m.StepsLeft = a - 1
	p = Fn688(m, f, c+12, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	g = d
	h = f
d:
	i = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, g, i, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(k-4))) = s
	goto e
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		g = 0
		h = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn8858(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn709(m, e, 8513314, a)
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
	Fn8836(m, l0+16, j-56, k, f, base.B2i32(l == 1))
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
func Fn8877(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn8817(m, c-56)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8817(m, d-56)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4707(m, e, f)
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
	u = Fn4434(m, l0, l1)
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
func Fn8907(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, f, i, c, j, k, l, d, n, o, p int32
	_ = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-84)))
	c = f + i*40
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = 0
	m.StepsLeft = b - 1
	n = Fn114(m, k, l, c+32, 8501453, 11, l1, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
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
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn8908(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, f, g, j, k, c, l, n, o, d, p, q, r int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e-88)))
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(e-84)))
	c = f + k*40
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = 0
	m.StepsLeft = a - 1
	p = Fn114(m, n, o, c+36, 8501437, 11, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 0 {
		goto e
	}
f:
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
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8591515, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto f
}
func Fn8950(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, e, l, f, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn709(m, h, 8513353, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 5 <= uint32(d) {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(e-48)))
	if l == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e-24))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8644701, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8591515, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8957(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, f, l, n, g, o, d, p, q int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if j == -1 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c-80))))
	if f != 7 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c-88)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if n != 0 {
		goto e
	}
	g = 2
f:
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
g:
	o = *(*int32)(unsafe.Add(b, _consts[205]))
	d = 0
	m.StepsLeft = a - 1
	p = Fn114(m, c, o, d, 8410669, 6, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	g = 3
	goto f
}
func Fn8963(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k, l, n, o int32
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
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8960(m, d-120, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d-56)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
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
	goto b
	goto b
}
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, z, f, q, r, s, t, A, B, g, h, C, u, i, v int32
	var c, d, D, w, E, F, x, j, y, k, l, n, G, H, I, J int32
	var K, L, N, O, e int32
	_ = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn4428(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if p != 0 {
		e = p
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(o-104)))
	if q == f {
		e = f
		goto a
	}
	r = o - 120
	s = q + 44
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto f
	}
	g = t
g:
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if u == -1 {
		goto c
	}
	i = u + h
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == l1 {
		k = i
		goto d
	}
	c = i
	d = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(D != g) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != E {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn10583(m, d+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		k = c
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto c
	}
	j = x + h
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y != l1 {
		c = j
		d = y
		goto h
	}
	k = j
d:
	l = k
i:
	if l == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	e = N
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	A = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = B
	goto g
c:
	l = 0
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if H == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+60))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b
	return K
}
func Fn9095(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, k, l, n, o, p, q, g, r, s int32
	var t int32
	_, _ = o, s
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if d == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	j = Fn3139(m, d, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9096(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = g
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if r&2 == g {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn9097(m, l0, l1)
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
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8576671, e)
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
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	n = *(*int32)(unsafe.Add(b, _consts[206]))
	m.StepsLeft = a - 1
	o = Fn527(m, n, 0, 8625234, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9133(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, c, n, g, o, p, h int32
	_, _ = k, o
	m.StepsLeft = a - 1
	Fn4361(m, l0)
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
	o = Fn3120(m, c, g)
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
	k = Fn3120(m, e, 3)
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
func Fn9148(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, f, h, 0, i, g)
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
	r = Fn9149(m, p+j, q, k)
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
	Fn671(m, d, 2)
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
func Fn9158(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o, p int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[207]))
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
	if i == -1 {
		goto b
	}
	e = -64
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn9159(m, d+e, l+e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn9162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, E, f, F, G, H, r, I, s, J, t, u, g, K, L int32
	var j, N, O, c, v, P, Q, k, l, R, w, n, x, h, i, S int32
	var y, T, U, z, o, A, p, B, q, V, W, C, X, d int32
	_ = P
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn9151(m, e+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if N == -1 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto j
	}
	k = v
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l+(R|k)<<2)))
	if w == -1 {
		goto e
	}
	n = w + l
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == c {
		p = n
		goto f
	}
	h = n
	i = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(S != k) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != T {
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn10583(m, i+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		p = h
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == -1 {
		goto e
	}
	o = z + l
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A != c {
		h = o
		i = A
		goto l
	}
	p = o
f:
	B = p
m:
	q = base.B2i32(B != 0)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		d = q
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	d = q
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if F&4 != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s + (J|f)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto b
	}
	g = u + s
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == K {
		goto p
	}
q:
	t = g + 12
	goto o
r:
	d = base.B2i32(j != 0)
	goto a
c:
	goto r
b:
	j = 0
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G) <= uint32(f) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = H + f<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if I != 0 {
		j = r
		goto c
	}
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto c
	}
	goto q
d:
	m.StepsLeft = b
	return 0
i:
	d = 1
	goto a
j:
	m.StepsLeft = b - 1
	P = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Q
	goto k
e:
	B = 0
	goto m
}
func Fn9163(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, o, g, h, i, j, p, q, r, s, t int32
	var u, k int32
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
	Fn672(m, h, g, 0, j, i)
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
	s = Fn9162(m, q+-64, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[4]))
	if u == 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn671(m, d, d)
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
	if s != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
	goto f
g:
	k = 3
	goto h
}
func Fn9164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, e, l, n, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn709(m, h, 8508390, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-40)))
	f = n
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	e = Fn1721(m, d+-64)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if 0 <= e {
		f = e
		goto d
	}
	goto a
	goto a
}
func Fn9169(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
func Fn9182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, i, p, q, r, d, s, t, u, v, w, l, e, x int32
	var j, f, y, z, k, g, A, B, h int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	q = Fn709(m, o, 8633190, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == -1 {
		goto b
	}
	d = i + -64
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	u = Fn9155(m, d, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	if w != 0 {
		goto b
	}
	l = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x&4 != 0 {
		goto e
	}
	k = 8
	g = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == e {
		h = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	if B != 0 {
		goto d
	}
	k = k + 24
	g = g + 1
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(i-20))) = 0
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(i-16))) = h
	goto g
e:
	j = 8
	f = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == e {
		h = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+j))))
	if z == 0 {
		j = j + 16
		f = f + 1
		goto h
	}
	h = f
	goto a
d:
	h = g
	goto a
	goto d
}
func Fn9192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, f, g, r, s, h, t int32
	var u, e int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 8 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if l == o {
		goto d
	}
a:
	m.StepsLeft = b - 1
	p = Fn4434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return p
d:
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, _consts[207]))
	if g != r {
		e = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != g {
		e = f
		goto c
	}
	h = -64
	m.StepsLeft = b - 1
	t = Fn4591(m, c+h, d+h, 5074, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = t
c:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn9200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, e, l, n, o, p int32
	_ = o
	f = *(*int32)(unsafe.Add(b, _consts[209]))
	if f != 0 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h != 8 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0-12))))
	if i&2 == 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn4415(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8581311, c)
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
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = *(*int32)(unsafe.Add(b, uint32(k)+244))
	if e != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn4472(m, 8569473, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	o = Fn9150(m, l0+-64, d, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if l != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn9249(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, e, j, d, k, l, n, o int32
	_ = n
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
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
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-12)))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d-8)))
	if 0 <= l {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn9250(m, d-16, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
func Fn9264(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9262(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[4]))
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
	Fn4470(m, d, 8398084, d)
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
	n = *(*int32)(unsafe.Add(b, _consts[210]))
	m.StepsLeft = a - 1
	o = Fn506(m, n, 8560567, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, d, i, j, k, l, n, f, o, p int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0-4)))
	if e != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn3205(m, e, l0, h, c, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn4660(m, c, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = l
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto a
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k
	goto f
}
func Fn9277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = *(*int32)(unsafe.Add(b, _consts[211]))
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
	Fn3205(m, f, l0, d, c, 1, l1, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4685(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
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
	q = Fn9261(m, l0-16, l1, base.B2i32(l2 != 0))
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
func Fn9294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, c, n, f, g, h, i, o, p, q, j, k, r, s, d int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = e
		goto a
	}
	f = 16
	g = l1 + f
	h = l0 + f
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	o = *(*int32)(unsafe.Add(b, uint32(i-8)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	p = Fn9297(m, l2, i-16, h, g, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == -1 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = 0
	d = base.B2i32(k < j) - base.B2i32(j < k)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	r = Fn4702(m, h, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn9297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn114(m, g, h, l1+8, 8544784, 7, c, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[4]))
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
	o = Fn4660(m, c, 0)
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
	Fn4647(m, c)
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
func Fn9298(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9289(m, g, 1)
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
	o = Fn9292(m, n, c, e)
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
	Fn9299(m, l1, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9300(m, c)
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
	Fn670(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[206]))
	m.StepsLeft = a - 1
	r = Fn506(m, q, 8480526, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, d, j, k, l, n int32
	_ = k
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	g = Fn709(m, f, 8513353, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i & 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(n-12))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[206]))
	m.StepsLeft = b - 1
	k = Fn506(m, j, 8530124, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[4]))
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
	l = Fn9297(m, l2, f-16, l0, l1, c+12)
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
	o = Fn4702(m, l0, l1)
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
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[4]))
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
	l = Fn9297(m, l2, f-16, l0, l1, c+12)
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
	o = Fn4702(m, l1, l0)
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
func Fn9350(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, d, l, n, o, p, e, q, f, r int32
	_ = o
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn709(m, h, 8627875, c)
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
	m.StepsLeft = a - 1
	d = Fn4729(m, k, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	o = Fn95(m, n, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	f = q - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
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
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn9371(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, k, b, c, d, l, n, o, p, q, r, s, t, e int32
	var f, g, u int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if h&1 != 0 {
		i = *(*int32)(unsafe.Add(a, _consts[212]))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		k = *(*int32)(unsafe.Add(a, uint32(j)+232))
		b = *(*int32)(unsafe.Add(a, uint32(i+k*12)+8))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		d = b + c<<3
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if l != 0 {
			e = b
			f = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if n != 0 {
				e = b
				f = c
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
				p = *(*int32)(unsafe.Add(a, _consts[212]))
				q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
				r = *(*int32)(unsafe.Add(a, uint32(q)+232))
				s = *(*int32)(unsafe.Add(a, uint32(p+r*12)+8))
				t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
				e = s
				f = t
			}
		}
		g = e + f<<3 + 4
	} else {
		g = l0 + 56
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	return u
}
func Fn9384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, f, i, j, e, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if d == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if g&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if k&64 == 0 {
		goto d
	}
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	o = n & 65279
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(o)
	m.StepsLeft = b - 1
	Fn9553(m, c+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	i = Fn4987(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = i
		goto c
	}
f:
	m.StepsLeft = b
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	goto e
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, j, k, l, n, f, o, p, e int32
	_ = o
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	m.StepsLeft = a - 1
	h = Fn9382(m, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn9370(m, l1, 0, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n + f
	*(*int32)(unsafe.Add(b, uint32(c))) = l + f
	m.StepsLeft = a - 1
	o = Fn4445(m, l2, 4096, 8710053, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	e = l1
	goto b
}
func Fn9396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var g, b, n, c, h, i, d, e, f, j, k int32
	g = 0
	b = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == b {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(l, uint32(l0+b))))
	if n != 32 {
		c = b
		goto a
	}
	b = b + 1
	goto c
e:
	h = l1 - c
	if uint32(h) <= uint32(l1) {
		goto f
	}
	i = 0
g:
	d = i
	e = l0 + c
	f = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(l, uint32(e))))
	if j&248 != 48 {
		goto b
	}
	k = 1
	d = d - k
	e = e + k
	f = (j-48)&255 | f<<3
	goto h
a:
	goto e
d:
	c = l1
	goto a
f:
	i = h
	goto g
i:
	m.StepsLeft = a
	return f
b:
	goto i
}
func Fn9439(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, h, i, j, d, k, l, n, o, p, e int32
	f = m.G0
	a = f - 32
	m.G0 = a
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(g)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 15
	m.StepsLeft = c - 1
	i = Fn709(m, h, 8607202, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
c:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	d = 2
	k = *(*int32)(unsafe.Add(b, uint32(a)+28))
	l = *(*int32)(unsafe.Add(b, uint32(a)+20))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+15)))
	m.StepsLeft = c - 1
	o = Fn9556(m, k, l, a+24, a+16, n, d, 1)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto c
d:
	e = d
	goto e
}
func Fn9448(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, e, n, f, o, p, q int32
	_ = o
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn709(m, h, 8508390, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(d-l)))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[213]))
	f = 0
	m.StepsLeft = b - 1
	o = Fn527(m, n, f, 8424986, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9453(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, d, k, e, l, n, f int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(c-j)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if f&1048576 != 0 {
		goto c
	}
	if f&2097152 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[213]))
	e = 0
	m.StepsLeft = b - 1
	l = Fn527(m, k, e, 8424986, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4096
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8192
	m.StepsLeft = b
	return
}
func Fn9457(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, e, k, f, l, n, c, o, p int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(d-j)))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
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
b:
	k = *(*int32)(unsafe.Add(a, _consts[213]))
	f = 0
	m.StepsLeft = b - 1
	l = Fn527(m, k, f, 8424986, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var A, c, K, B, C, g, L, o, h, N, O, p, i, P, Q, j int32
	var q, D, E, r, F, d, e, s, R, G, k, t, S, T, l, u int32
	var U, V, f, v, w, H, W, X, x, y, I, Y, Z, z, J, aa int32
	var n int32
	A = -1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		n = A
		goto a
	}
	switch l2 {
	case 0:
		B = l1
		goto d
	default:
		q = l1
	case 2:
		goto i
	}
j:
	D = 0
	if q < D {
		n = A
		goto a
	}
	E = c + 32
	r = D
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = r
	F = 0
	if q <= r {
		n = F
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(e) < uint32(d) {
		goto l
	}
	s = e
m:
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	G = R & 4
	if G != 0 {
		goto n
	}
	l = e
	u = e*24 + 8
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == s {
		goto c
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U+u))))
	if V != 0 {
		f = l
		goto e
	}
	l = l + 1
	u = u + 24
	goto o
a:
	m.StepsLeft = a
	return n
d:
	C = 0
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if L&4 != 0 {
		goto p
	}
	p = 8
	i = C
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		j = g
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P+p))))
	if Q != 0 {
		goto r
	}
	p = p + 24
	i = i + 1
	goto q
i:
	K = *(*int32)(unsafe.Add(b, uint32(c)+24))
	B = K + l1
	goto d
s:
	q = B
	goto j
b:
	*(*int32)(unsafe.Add(b, uint32(c+32))) = j
	goto s
p:
	o = 8
	h = C
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == g {
		j = g
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+16))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N+o))))
	if O == 0 {
		o = o + 16
		h = h + 1
		goto t
	}
	j = h
	goto b
r:
	j = i
	goto b
f:
	if J != 0 {
		n = F
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l3)))
	r = aa + 1
	goto k
l:
	s = d
	goto m
c:
	J = -1
	goto f
e:
	if uint32(d) <= uint32(f) {
		goto c
	}
	if G != 0 {
		goto u
	}
	x = f
	y = f*24 + 32
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == d-1 {
		goto g
	}
	I = x + 1
	Y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+y))))
	if Z == 0 {
		x = I
		y = y + 24
		goto v
	}
	z = I
h:
	*(*int32)(unsafe.Add(b, uint32(E))) = z
	J = 0
	goto f
n:
	k = e
	t = e<<4 | 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == s {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+t))))
	if T != 0 {
		f = k
		goto e
	}
	k = k + 1
	t = t + 16
	goto w
g:
	z = d
	goto h
u:
	v = f
	w = f<<4 + 24
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == d-1 {
		goto g
	}
	H = v + 1
	W = *(*int32)(unsafe.Add(b, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+w))))
	if X == 0 {
		v = H
		w = w + 16
		goto x
	}
	z = H
	goto h
}
func Fn9530(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, e, l, n, o, d, p, q, r, h, s, i, t, u int32
	var v, f int32
	var j, w, x int64
	_ = p
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+106)))
	if n&2 == g {
		f = g
		goto b
	}
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	j = 1000000000
	m.StepsLeft = b - 1
	p = Fn10427(m, 0, j, d+8)
	a = m.M
	b = m.StepsLeft
	w = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = base.I64_div_u_s(w, j)
	m.G0 = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint32)(unsafe.Add(a, uint32(q)+4)) = uint32(x)
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	h = Fn9547(m, r, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 7, 8461360, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4930(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = h
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
}
func Fn9536(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, f, k, g, e, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[214])))
	if h == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4569(m, 12724152, 5376, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+176))
	*(*int32)(unsafe.Add(b, uint32(c)+176)) = g - 1
	if 0 < g {
		goto b
	}
	e = c
c:
	m.StepsLeft = a - 1
	Fn9538(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4568(m, c+36, 5375)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, _consts[4]))
	if j != 0 {
		e = d
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+176))
	*(*int32)(unsafe.Add(b, uint32(d)+176)) = f - 1
	if f <= 0 {
		e = d
		goto c
	}
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn9543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, g, h, p, i, q, r, c, s, t, u, j, v, k, w int32
	var l, n, f, x, y, e, z, A, B, C int32
	_ = B
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = h
	i = 0
	m.StepsLeft = b - 1
	Fn4504(m, h, 2, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = r
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s&4 != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (w|l1)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto b
	}
	f = n + k
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == x {
		goto i
	}
j:
	l = f + 12
	goto h
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	c = g
	goto f
a:
	m.StepsLeft = b
	return
k:
	if e != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	m.StepsLeft = b - 1
	B = Fn4550(m, A, l1, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
c:
	goto k
b:
	e = 0
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) <= uint32(l1) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = u + l1<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if v != 0 {
		e = j
		goto c
	}
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if y == 0 {
		e = f
		goto c
	}
	goto j
l:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto d
}
func Fn9552(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, e, i, c, j, k int32
	m.StepsLeft = b - 1
	Fn9539(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if e&65280 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if j&64 == 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, j, k, e, c, f, l int32
	m.StepsLeft = a - 1
	Fn9539(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	d = l2&-8 + 24
	if l3 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn4978(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 22
	c = j
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	f = c + 16
	if l2 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = c
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+f))) = uint8(l)
	goto c
d:
	m.StepsLeft = a - 1
	h = Fn4928(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 150
	c = h
	goto e
f:
	base.MemoryCopy(m, f, l0, l2)
	goto g
}
func Fn9581(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, d, f, c, l, n, g int32
	_ = j
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&268435456 != 0 {
		e = 12724476
	} else {
		e = 12724480
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	j = Fn718(m, l1, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = l0
	*(*int32)(unsafe.Add(a, uint32(d-12))) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		g = 6
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	m.StepsLeft = b
	return
}
func Fn9588(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, e, j, k, f, l, n, o, c, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if i == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d-32)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	if j == k {
		goto a
	}
	goto b
	goto b
}
func Fn9591(m *base.Module, l0 int32, l1 int32) {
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
	Fn9581(m, g, l1)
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[4]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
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
	l = *(*int32)(unsafe.Add(b, _consts[215]))
	if k == l {
		goto a
	}
	goto c
	goto c
}
func Fn9599(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn9600(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn9609(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[215]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn9613(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[4]))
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
		goto a
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[215]))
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
	Fn9614(m, l1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9620(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, j, c, k, l, e, n, o int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i-32)))
	c = *(*int32)(unsafe.Add(b, uint32(j)+192))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if k&64 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9621(m, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = d + 16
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
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = c - 48
	m.StepsLeft = a - 1
	Fn9621(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = a - 1
	Fn9622(m, e, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9634(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9641(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, e, n, o, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j-16)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if f&2097152 != 0 {
		goto c
	}
	if f&262141 == 128 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
f:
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
g:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[4]))
	if d != 0 {
		goto h
	}
i:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	m.StepsLeft = a
	return
h:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[215]))
	if k == l {
		goto f
	}
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	g = 3
	goto e
}
func Fn9646(m *base.Module, l0 int32, l1 int32) {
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
	Fn9603(m, l0, l1, n, o+1, l, 32, g)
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
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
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
	j = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn9649(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, d, f, p, q, g, r, h, s, t, u, i, v, w int32
	var c, e, x, y, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+68))
	c = w
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(e-63))&base.B2i32(e != 164) == 0 {
		goto f
	}
g:
	c = c + 28
	goto e
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	m.StepsLeft = b
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[215]))
	if p == q {
		goto a
	}
	goto j
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto k
	}
	i = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	m.StepsLeft = b
	return
k:
	i = 3
	goto l
m:
	if j != 0 {
		goto n
	}
	k = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
p:
	if e == 64 {
		goto q
	}
	j = 0
r:
	goto m
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if x == v+1 {
		goto p
	}
	goto g
q:
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = y
	goto r
n:
	k = 3
	goto o
}
func Fn9650(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, p, f, q, r, s int32
	var t, u, v, w int32
	_, _ = q, v
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn9651(m, l1, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if s != 11 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	v = Fn3201(m, l1, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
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
	d = *(*int32)(unsafe.Add(b, _consts[4]))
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
	k = *(*int32)(unsafe.Add(b, _consts[215]))
	if j == k {
		goto b
	}
	goto g
e:
	p = *(*int32)(unsafe.Add(b, _consts[215]))
	f = 0
	m.StepsLeft = a - 1
	q = Fn527(m, p, f, 8535992, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9651(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, k, l, n, o, p, c, f, q, r, d, g, s, h int32
	var t int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+68))
	c = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(f-63))&base.B2i32(f != 164) == 0 {
		goto d
	}
e:
	c = c + 28
	goto c
a:
	m.StepsLeft = b
	return -1
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if j&4 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn799(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
f:
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if h&65280 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
i:
	if f == 64 {
		goto j
	}
	d = 0
k:
	goto f
d:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q == o+1 {
		goto i
	}
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = r
	goto k
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	goto h
}
func Fn9682(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, c, e, p, q, f, r, s, g, t, d, h, i, u int32
	var j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&12582912 == 4194304 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = *(*int32)(unsafe.Add(b, uint32(g)+12))
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto e
	}
	h = d - 1
	i = h + (g + 16)
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if u != 92 {
		d = h
		goto d
	}
	j = i
f:
	if j != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
i:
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
j:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[4]))
	if e != 0 {
		goto k
	}
l:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8425164, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	m.StepsLeft = a
	return
k:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[215]))
	if p == q {
		goto i
	}
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	j = 0
	goto f
g:
	k = 3
	goto h
}
func Fn9690(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	i = *(*int32)(unsafe.Add(b, _consts[4]))
	if i != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = a - 1
	Fn4470(m, j, 8425164, j)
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
	w = *(*int32)(unsafe.Add(b, _consts[215]))
	if v == w {
		goto f
	}
	goto i
d:
	l = k + 16
	n = 8424028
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[7]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[7]))))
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
func Fn9711(m *base.Module, l0 int32, l1 int32) {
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
	Fn9603(m, l0, l1, n, 0, d, 16, h)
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
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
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
	k = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn9719(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	m.StepsLeft = a - 1
	o = Fn714(m, c)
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
	Fn9720(m, c, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9720(m, c, 0, l1)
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
e:
	d = *(*int32)(unsafe.Add(b, _consts[4]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8425164, e)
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
	j = *(*int32)(unsafe.Add(b, _consts[215]))
	if i == j {
		goto b
	}
	goto c
	goto c
}
func Fn9725(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9729(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn9730(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn9748(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n&268435539 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o&1 | 2
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	if j == k {
		goto e
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
}
func Fn9803(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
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
	l = *(*int32)(unsafe.Add(a, _consts[215]))
	if k == l {
		goto e
	}
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = o & 7927
	goto d
}
func Fn9821(m *base.Module, l0 int32, l1 int32) {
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
	Fn670(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8425164, i)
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
	s = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn9858(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, d, f, j, k, l, n, o, p, q, r int32
	_ = q
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn9696(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if k&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	p = *(*int32)(unsafe.Add(a, _consts[215]))
	m.StepsLeft = b - 1
	q = Fn527(m, p, 0, 8542857, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9874(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, f, k, g, l, n, o, p, q, r int32
	_ = q
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn9873(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	l = *(*int32)(unsafe.Add(a, uint32(g)+308))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	p = *(*int32)(unsafe.Add(a, _consts[215]))
	m.StepsLeft = b - 1
	q = Fn527(m, p, 0, 8542817, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9881(m *base.Module, l0 int32, l1 int32) {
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
	Fn4470(m, e, 8582804, e)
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
	Fn670(m)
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
func Fn9883(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n, o int32
	f = m.G0
	c = f - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if i&64 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
	e = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	m.StepsLeft = b - 1
	Fn9901(m, 12724872, 2, c+16, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn9902(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return l
b:
	d = 6
	goto c
d:
	e = 6
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn9912(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, j, d, k, l, g, n, e, o, p, h, q, r, i int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != -1 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	h = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	j = Fn10426(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	goto e
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn9934(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, g, k, l, n, o, p, h, q, d, r, c, s int32
	var t int32
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[216]))
	if i != 2 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[217]))
	if g == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[218]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 12724756, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto e
	}
c:
	d = -1
b:
	m.StepsLeft = b - 1
	Fn9935(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	*(*uint16)(unsafe.Add(a, _consts[219])) = uint16(c)
	*(*int32)(unsafe.Add(a, _consts[217])) = c
	*(*uint16)(unsafe.Add(a, _consts[220])) = uint16(c)
	*(*int64)(unsafe.Add(a, _consts[221])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[222])) = c
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[223])) = uint8(s)
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[225])) = c
	*(*int64)(unsafe.Add(a, _consts[226])) = 0
	t = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, _consts[228])) = t
	m.StepsLeft = b
	return d
d:
	f = 0
	m.StepsLeft = b - 1
	Fn10345(m, f, 2, 8492831, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
e:
	h = 0
	m.StepsLeft = b - 1
	Fn10345(m, h, 2, 8592154, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9938(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, i, f, j, k, l, n, e, o, p int32
	_ = o
	g = int32(*(*uint8)(unsafe.Add(a, _consts[225])))
	if g != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[229]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if h != 7 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(i) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn4533(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		e = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = n
c:
	m.StepsLeft = b - 1
	o = Fn4537(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	e = c
	goto c
b:
	m.StepsLeft = b
	return
}
func Fn9981(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, d, l, e, n, o, p, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn709(m, i, 8627875, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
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
	l = *(*int32)(unsafe.Add(b, _consts[216]))
	if l != d {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	p = Fn9963(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	f = 3
f:
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto c
d:
	e = 0
	m.StepsLeft = a - 1
	Fn10345(m, e, 2, 8492691, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = d
	goto g
e:
	f = 2
	goto f
}
func Fn9991(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, e, l, f, n, o, p, q, g, r int32
	var d int64
	_ = p
	h = m.G0
	c = h - 32
	m.G0 = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	e = Fn4501(m, k, 8541987, 19)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	m.StepsLeft = a - 1
	n = Fn2961(m, c+4)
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
	p = Fn9964(m, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn10345(m, g, 2, 8589345, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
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
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = l
	goto e
}
func Fn10003(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, b, e, f, i, j, k, g, l, n int32
	var o, p int64
	_ = l
	d = 0
	h = m.G0
	b = h - 672
	m.G0 = b
	e = b + 528
	base.MemoryFill(m, e, d, int32(144))
	f = *(*int32)(unsafe.Add(c, _consts[230]))
	if f == d {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn10672(m, f, e, 0)
	c = m.M
	a = m.StepsLeft
	if i == -1 {
		goto a
	}
	o = *(*int64)(unsafe.Add(c, _consts[231]))
	*(*int64)(unsafe.Add(c, uint32(b)+7)) = o
	p = *(*int64)(unsafe.Add(c, _consts[232]))
	*(*int64)(unsafe.Add(c, uint32(b))) = p
	m.StepsLeft = a - 1
	Fn10002(m, b|15, b+616)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn10596(m, b)
	c = m.M
	a = m.StepsLeft
	g = 1
	m.StepsLeft = a - 1
	l = Fn1359(m, b, k, g, g)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 672
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn10015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	if l5 != 16 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, _consts[233])))
	if d&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8503201, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	f = *(*int32)(unsafe.Add(b, _consts[216]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[234])))
	if h&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a - 1
	j = Fn335(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
}
func Fn10019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	if l5 != 16 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, _consts[233])))
	if d&1 == 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4470(m, c, 8503201, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	f = *(*int32)(unsafe.Add(b, _consts[216]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[234])))
	if h&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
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
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a - 1
	j = Fn327(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(j)
	m.StepsLeft = a
	return 0
}
func Fn10031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, d, c, h, f, i, j, k, l int32
	m.StepsLeft = a - 1
	e = Fn5407(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn4992(m, d, 1, 24)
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
	j = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	f = c + 16
	if d != 0 {
		goto e
	}
f:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	goto d
e:
	base.MemoryCopy(m, f, e, d)
	goto f
}
func Fn10042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, d, g, j, h, c, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if e != 0 {
		goto d
	}
e:
	f = l0 + 44
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if d != 0 {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	h = l0 + 12
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k == 1 {
		goto i
	}
b:
	h = c + 24
	goto h
d:
	m.StepsLeft = a - 1
	Fn10043(m, l2, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = a
	return
g:
	g = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if g != 0 {
		goto j
	}
k:
	f = d + 24
	goto f
j:
	m.StepsLeft = a - 1
	Fn10043(m, l2, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto k
a:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn10042(m, c, 1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn10044(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, j, c, d, k, f, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4547(m, g, l1, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if j == 1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(l)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	goto c
d:
	base.MemoryCopy(m, f, l2, c)
	goto e
}
func Fn10129(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o, p, q, r int32
	_ = h
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, q, l1)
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
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	h = Fn4445(m, c+12, 0, 8648804, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, j, e, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, o)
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
func Fn10131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o, p, q, r int32
	_ = h
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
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
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	m.StepsLeft = a - 1
	h = Fn4445(m, c+12, 0, 8663980, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, j, e, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, o)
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
func Fn10132(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, f, g, c, d, l, h, i, n, j, o, p, q, r, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if k != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	f = 0
	if f < e {
		goto e
	}
	g = f
f:
	c = g
g:
	m.StepsLeft = a - 1
	d = Fn4978(m, c+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 757932348
	h = d + 4
	if c != 0 {
		goto h
	}
i:
	i = c + 7
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(d+i))) = uint8(n)
	j = c + h
	o = int32(*(*uint8)(unsafe.Add(b, _consts[235])))
	*(*uint8)(unsafe.Add(b, uint32(j)+2)) = uint8(o)
	p = int32(*(*uint16)(unsafe.Add(b, _consts[236])))
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, q, d, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	c = 0
	goto g
e:
	g = e
	goto f
a:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, h, l1, c)
	goto i
}
func Fn10145(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, d, e, g, j, c, k, l, h, n, o int32
	f = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	if i != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = f
	e = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+248))
	if base.B2i32(254 < uint32(d))|base.B2i32(j <= d) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(g+e)))
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if k&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	h = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
a:
	d = d + 1
	e = e + 4
	goto d
e:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
f:
	m.StepsLeft = a
	return
}
func Fn10187(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, d, o, p, q int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	h = Fn709(m, f, 8633190, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	if h != -1 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		l = *(*int32)(unsafe.Add(a, uint32(k-280)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		d = *(*int32)(unsafe.Add(a, uint32(n)+36))
		o = *(*int32)(unsafe.Add(a, uint32(d)+36))
		p = *(*int32)(unsafe.Add(a, uint32(d)+16))
		q = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = o + p - q
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn10188(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, o, d, e, p, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn709(m, h, 8633190, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n-10))))
	if o == 1 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	d = 2
	e = 0
	m.StepsLeft = b - 1
	Fn10345(m, e, d, 8524527, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn10196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, f, g, d, l, n, o, p, q, h, r, s, t int32
	var e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l3 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	if j != 12725600 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	d = k
d:
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn4436(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	f = Fn4503(m, 12725600, l1)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if l3 != 0 {
		goto g
	}
h:
	d = g
	goto d
f:
	d = 0
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l3))) = 12725600
	goto h
e:
	if l2 == 2 {
		e = 1
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn10245(m, l0-16, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto i
	}
	if l2 == 1 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	h = base.B2i32(q != 1)
k:
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	e = 0
	goto b
j:
	m.StepsLeft = a - 1
	o = Fn4685(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = o
	goto k
}
func Fn10256(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, k, l, c, n, f, o, p, g, q, r, s, i, t, j int32
	var u, v, d int32
	e = 0
	if l0 == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	c = l
e:
	if c == 0 {
		d = e
		goto a
	}
	if c == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = n
g:
	if f == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if o&-2 != 4 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn5291(m, p, 8663987)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g < 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if r != 0 {
		goto j
	}
	j = g
k:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5322(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return -1
d:
	c = 0
	goto e
f:
	f = 0
	goto g
h:
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return -1
j:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn5291(m, s, 8761975)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i < 0 {
		d = -1
		goto a
	}
	j = g + i
	goto k
}
func Fn10376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[238]))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn1424(m, l1+16)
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
func Fn10377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = Fn4996(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[239])) = d
	*(*int32)(unsafe.Add(b, _consts[240])) = d
	e = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn331(m, l1, g)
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
	l = *(*int32)(unsafe.Add(b, _consts[159]))
	n = *(*int32)(unsafe.Add(b, uint32(l+140)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4464(m, 1, 8689039, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = -1
	goto e
}
func Fn10406(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10405(m)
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
	f = Fn10408(m, e+8)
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
func Fn10408(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, j, k, h, c, l, n, i, o, p, q int32
	_, _ = l, o
	d = 1
	if uint32(l0) <= uint32(d) {
		goto c
	}
	e = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	f = Fn10607(m, e)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto d
	}
	m.StepsLeft = a
	return f
c:
	e = d
	goto b
e:
	k = m.G0
	h = k - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(b, _consts[192]))
	m.StepsLeft = a - 1
	l = Fn10561(m, 8723418, 11, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = i
	m.StepsLeft = a - 1
	o = Fn5043(m, c, 8563205, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10555(m, 10, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(b, _consts[241]))
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10437(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, f int32
	m.StepsLeft = a - 1
	c = Fn10607(m, 40)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	d = Fn10607(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn10430(m, l0, d, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c
	goto b
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[119])) = e
	m.StepsLeft = a
	return 0
}
func Fn10439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var J, K, k, o, p, L, N, b, q, r, i, O, s, P, l, t int32
	var Q, c, u, v, j, R, w, S, n int32
	var e, T, U, V, W, x, g, y, z, A, B, C, X, Y, Z, f int64
	var aa, ab, ac, ad, D, h, E, F, G, H, I, ae, af, ag int64
	if l0 != -2 {
		goto c
	}
d:
	K = m.G0
	k = K - 16
	m.G0 = k
	m.StepsLeft = d - 1
	o = Fn10440(m, l1, k+12, 29503500, 29503504, 1)
	a = m.M
	d = m.StepsLeft
	p = -1
	if o == p {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[243]))
	N = m.G0
	b = N + -64
	m.G0 = b
	q = -1
	m.StepsLeft = d - 1
	r = Fn10432(m, o, (l3^q)&1, L, b)
	a = m.M
	d = m.StepsLeft
	if r != 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = e
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = e
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	g = 1000000000
	y = base.I64_div_u_s(x, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	A = base.I64_div_u_s(z, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+40))
	C = base.I64_div_u_s(B, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = C
	X = B - C*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(X)
	Y = z - A*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(Y)
	Z = x - y*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = i
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	s = (O - 2) & 255
	if 5 < uint32(s) {
		l = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = P
	l = i
a:
	m.G0 = b - -64
	t = l
g:
	m.G0 = k + 16
	m.StepsLeft = d
	return t
h:
	Q = m.G0
	c = Q + -64
	m.G0 = c
	u = -1
	m.StepsLeft = d - 1
	v = Fn10432(m, l0, (l3^u)&1, l1, c)
	a = m.M
	d = m.StepsLeft
	if v != 0 {
		goto i
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = f
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = f
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = j
	D = *(*int64)(unsafe.Add(a, uint32(c)+56))
	h = 1000000000
	E = base.I64_div_u_s(D, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+48))
	G = base.I64_div_u_s(F, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+40))
	I = base.I64_div_u_s(H, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = I
	ae = H - I*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(ae)
	af = F - G*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(af)
	ag = D - E*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(ag)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = j
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	w = (R - 2) & 255
	if 5 < uint32(w) {
		n = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = S
	n = j
b:
	m.G0 = c - -64
	m.StepsLeft = d
	return n
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 47 {
		goto h
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[119])) = 44
	t = p
	goto g
f:
	*(*int32)(unsafe.Add(a, _consts[119])) = r
	l = q
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[119])) = v
	n = u
	goto b
}
func Fn10452(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, e, f, k, l, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10440(m, l0, c+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[119])) = 44
		i = e
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[243]))
		m.StepsLeft = a - 1
		k = Fn10596(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = m.Wasi_snapshot_preview1.Path_unlink_file(m, d, f, k)
		b = m.M
		a = m.StepsLeft
		g = l & 65535
		if g != 0 {
			*(*int32)(unsafe.Add(b, _consts[119])) = g
			h = -1
		} else {
			h = 0
		}
		i = h
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return i
}
func Fn10453(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, e, f, k, l, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10440(m, l0, c+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[119])) = 44
		i = e
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[243]))
		m.StepsLeft = a - 1
		k = Fn10596(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = m.Wasi_snapshot_preview1.Path_create_directory(m, d, f, k)
		b = m.M
		a = m.StepsLeft
		g = l & 65535
		if g != 0 {
			*(*int32)(unsafe.Add(b, _consts[119])) = g
			h = -1
		} else {
			h = 0
		}
		i = h
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return i
}
func Fn10454(m *base.Module, l0 int32) int32 {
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
	i = Fn10440(m, l0, f+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	if i == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[243]))
	m.StepsLeft = a - 1
	d = Fn10436(m, i, o, 67117060)
	b = m.M
	a = m.StepsLeft
	if d == -1 {
		h = 0
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn10607(m, 40)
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
	q = Fn10426(m, d)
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
	*(*int32)(unsafe.Add(b, _consts[119])) = 44
	l = 0
	goto f
d:
	m.StepsLeft = a - 1
	g = Fn10607(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn10430(m, d, g, 4096, 0, c+28)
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
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	goto b
h:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn10608(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[119])) = j
	e = 0
	goto b
}
func Fn10484(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[119])) = 28
	return -1
c:
	if -2 < a {
		goto d
	}
	switch a&255 - 1 {
	case 0:
		b = 200809
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
d:
	b = a
e:
	return b
a:
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[244]))))
	if a != 0 {
		goto c
	}
	goto b
i:
	return 0
h:
	return 1
j:
	return 2147483647
g:
	return 65536
f:
	return 131072
}
func Fn10525(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a != b {
		goto b
	}
	g = l1
c:
	return g
a:
	return base.F64_add(l0, l1)
b:
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e == 0 {
		goto d
	}
	if base.B2i32(0 <= a^b)&base.B2i32(uint64(e) <= uint64(d)) == 0 {
		goto e
	}
	g = base.F64_reinterpret_i64(a + 1)
	goto c
d:
	if d == 0 {
		goto f
	}
	f = base.F64_copysign(float64(5e-324), l1)
g:
	return f
f:
	f = l1
	goto g
e:
	return base.F64_reinterpret_i64(a - 1)
}
func Fn10532(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	w := m.M
	var Z, g, l, x, y, aa, z, ab, A, B, C, ac, D, E int32
	var n, F, d, o, h, G, a, H, j, I, J, K, L, N, p, q float64
	var O, c, r, i, P, b, s, e, Q, R, S, T, U, t, V, W float64
	var X, k float64
	var u, v, Y int64
	Z = m.G0
	g = Z - 16
	m.G0 = g
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044381696 {
			k = l0
		} else {
			n = float64(0)
			x = 0
			u = base.I64_reinterpret_f64(l0)
			y = base.B2i32(uint64(u&9223372002495037440) < 4604249089280835585)
			if y == x {
				aa = base.B2i32(0 <= u)
				if 0 <= u {
					F = n
				} else {
					F = base.F64_neg(n)
				}
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), F))
				o = float64(0)
				z = aa
			} else {
				d = l0
				o = n
				z = x
			}
			h = base.F64_mul(d, d)
			G = base.F64_mul(d, h)
			a = base.F64_mul(h, h)
			H = base.F64_add(base.F64_mul(G, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), o)), o))
			j = base.F64_add(d, H)
			if y == 0 {
				I = base.F64_convert_i32_s(int32(1))
				J = base.F64_add(d, base.F64_sub(H, base.F64_div(base.F64_mul(j, j), base.F64_add(j, I))))
				K = base.F64_sub(I, base.F64_add(J, J))
				if z != 0 {
					L = K
				} else {
					L = base.F64_neg(K)
				}
				N = L
			} else {
				N = j
			}
			k = N
		}
	} else {
		if 2146435072 <= uint32(l) {
			k = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = f - 1
			ab = Fn10509(m, l0, g)
			w = m.M
			f = m.StepsLeft
			p = *(*float64)(unsafe.Add(w, uint32(g)))
			q = *(*float64)(unsafe.Add(w, uint32(g)+8))
			A = ab & 1
			B = 0
			v = base.I64_reinterpret_f64(p)
			C = base.B2i32(uint64(v&9223372002495037440) < 4604249089280835585)
			if C == B {
				ac = base.B2i32(0 <= v)
				if 0 <= v {
					O = q
				} else {
					O = base.F64_neg(q)
				}
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), O))
				r = float64(0)
				D = ac
			} else {
				c = p
				r = q
				D = B
			}
			i = base.F64_mul(c, c)
			P = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			s = base.F64_add(base.F64_mul(P, float64(0.3333333333333341)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), r)), r))
			e = base.F64_add(c, s)
			if C == 0 {
				E = 1
				Q = base.F64_convert_i32_s(E - A<<(uint(E)%32))
				R = base.F64_add(c, base.F64_sub(s, base.F64_div(base.F64_mul(e, e), base.F64_add(e, Q))))
				S = base.F64_sub(Q, base.F64_add(R, R))
				if D != 0 {
					T = S
				} else {
					T = base.F64_neg(S)
				}
				X = T
			} else {
				if A != 0 {
					U = base.F64_div(float64(-1), e)
					Y = -4294967296
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(U) & Y)
					V = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & Y)
					W = base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(t, base.F64_sub(s, base.F64_sub(V, c))), base.F64_add(base.F64_mul(t, V), float64(1)))), t)
				} else {
					W = e
				}
				X = W
			}
			k = X
		}
	}
	m.G0 = g + 16
	m.StepsLeft = f
	return k
}
func Fn10543(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, e, i, j, k, c, l, n, f int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d - 1 | d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != h {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&4 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = l + n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return c << 27 >> 31
a:
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 32
	m.StepsLeft = b
	return -1
}
func Fn10550(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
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
	*(*int32)(unsafe.Add(a, _consts[119])) = 28
	d = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	d = -1
	goto a
d:
	m.StepsLeft = b
	return 0
e:
	d = base.I64_extend_i32_s(g)
	goto a
}
func Fn10551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, c, h, l, n, o, i, p, j, q, k, r, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != c {
		goto d
	}
	i = f
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, p, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= j {
		e = j
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r | 32
	e = k
b:
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	h = g - c
	m.StepsLeft = b - 1
	l = Fn10551(m, l0, c, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if uint32(l) < uint32(h) {
		e = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn10559(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, e, f, q, g, h, i, j, r int32
	var c, d, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n&128 != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int64, int32) int64)(m, l0, 0, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if c < 0 {
		k = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		d = c
		goto f
	}
	i = h
	j = 20
g:
	r = *(*int32)(unsafe.Add(a, uint32(j+l0)))
	d = c + base.I64_extend_i32_s(r-i)
f:
	if d < 2147483648 {
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = 61
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == p {
		goto h
	}
	e = 2
i:
	f = e
	goto c
h:
	e = 1
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	i = g
	j = 4
	goto g
}
func Fn10568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 6094
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	m.StepsLeft = c - 1
	g = Fn5043(m, a, l2, l3)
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
func Fn10585(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var l, n, g, c, h, a, d, o, p, q, i, r, s, t, j, e int32
	var u, k, v int32
	if l2 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if l != 0 {
		goto c
	}
	t = l1
d:
	j = t
	e = 0
a:
	if uint32(e-65) < 26 {
		goto e
	}
	u = e
f:
	k = int32(*(*uint8)(unsafe.Add(f, uint32(j))))
	if uint32(k-65) < 26 {
		goto g
	}
	v = k
h:
	m.StepsLeft = b
	return u - v
b:
	m.StepsLeft = b
	return 0
c:
	n = 1
	g = l0 + n
	c = l1
	h = l2 - n
	a = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	o = 0
	if base.B2i32(d == o)|base.B2i32(h == o) != 0 {
		j = c
		e = a
		goto a
	}
	if a != d {
		goto j
	}
k:
	i = 1
	r = c + i
	s = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if s != 0 {
		g = g + i
		c = r
		h = h - i
		a = s
		goto i
	}
	t = r
	goto d
j:
	if uint32(a-65) < 26 {
		goto l
	}
	p = a
m:
	if uint32(d-65) < 26 {
		goto n
	}
	q = d
o:
	if p != q {
		j = c
		e = a
		goto a
	}
	goto k
l:
	p = a | 32
	goto m
n:
	q = d | 32
	goto o
e:
	u = e | 32
	goto f
g:
	v = k | 32
	goto h
}
func Fn10598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10618(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, h, i, e, c int32
	var d, j, k, f, g, q, l, r, n, o int64
	p = m.G0
	a = p - 16
	m.G0 = a
	if l1 != 0 {
		h = l1 >> 31
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		j = 0
		e = base.I32_clz(i)
		c = e + 81
		if c&64 != 0 {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		} else {
			if c == 0 {
				f = d
				g = j
			} else {
				k = base.I64_extend_i32_u(c)
				f = d << (uint(k) % 64)
				g = j<<(uint(k)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
		q = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			l = int64(-9223372036854775807 - 1)
		} else {
			l = 0
		}
		r = *(*int64)(unsafe.Add(b, uint32(a)))
		n = q ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | l
		o = r
	} else {
		n = 0
		o = 0
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	m.G0 = a + 16
	return
}
func Fn10625(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
func Fn10662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn670(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8425164, e)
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
	l = *(*int32)(unsafe.Add(a, _consts[215]))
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
func Fn10669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, k, l, e, n, f, o, p, g, q, r, s, i, t, j int32
	var u, v, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = l
d:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = n
f:
	if f == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 1 < uint32(o-l1) {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn5291(m, p, 8664280)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g < 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto g
	}
	j = g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5322(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = j
a:
	m.StepsLeft = b
	return c
c:
	e = 0
	goto d
e:
	f = 0
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn5291(m, s, 8761975)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	j = g + i
	goto h
}
func Fn10681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, d, i, f, j int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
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
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(j)
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, f, e, c)
	goto e
}
func Fn10683(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, f, p, g, c, q, h, r, i, j, k, l, s int32
	var t, d, n float64
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 5 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	d = Fn699(m, c, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		n = d
		goto b
	}
	i = h
	j = c
	k = 9
	l = 20
e:
	m.StepsLeft = a - 1
	Fn672(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_div(n, l3), l2)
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
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*float64)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
}
func Fn10723(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4954(m)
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
	n = *(*int64)(unsafe.Add(a, _consts[245]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[246]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = o
	m.StepsLeft = b - 1
	Fn320(m, c, l1)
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
	Fn4930(m, c)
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
	Fn670(m)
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
func Fn10724(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn4446(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn527(m, i, 0, 8625854, d)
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
	Fn4930(m, c)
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
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn10726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = l2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[155]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[155]))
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
func Fn10733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, i, j, k, c, l, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.B2i32(e != -1)&base.B2i32(e <= d) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if g&32 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	i = Fn5888(m, l0, l3, l1, l2, 3)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8489409, 8697718)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if l != 0 {
		goto a
	}
	h = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g & -33
	goto d
b:
	m.StepsLeft = b
	return
}
