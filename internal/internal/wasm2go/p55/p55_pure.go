package p55

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p49"
	"math"
	"unsafe"
)

func Fn134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, g, o, p, q, e, h, i, j, f, d, r, s, t int32
	var u, v, k, w, x, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if n&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	e = q
	h = g + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == p {
		goto b
	}
	if o != j {
		e = e + 4
		h = i
		goto d
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto e
	}
	if f&1 != 0 {
		goto f
	}
	if f&268435456 != 0 {
		goto g
	}
	d = 8437543
a:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 16
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	m.StepsLeft = b - 1
	Fn4466(m, k, 8622806, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = 8420919
	goto a
f:
	d = 8569804
	goto a
g:
	d = 8505365
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn153(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, f, l, n, g, o, p, d, q, r, h, s, t, u int32
	var e, v, w, i, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 2 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn155(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4563(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e != 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if x&2 == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, x, o, y, z, p, q, r, A, s, c, t, u, v int32
	var w, B, d, e, f, g, C, D, E, h, i, j, F int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, _consts[3]))
	z = *(*int32)(unsafe.Add(b, uint32(y)+84))
	p = l0 + 48
	q = 9
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r != 8 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(p)))
	s = A
g:
	if l == 1 {
		h = z
		goto a
	}
	c = l0 - -64
	t = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch u - 6 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if u == 1 {
		h = t
		goto a
	}
i:
	v = 2
	m.StepsLeft = a - 1
	w = Fn689(m, c, v)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if w != 0 {
		i = 0
		j = w
		goto c
	}
	d = v
	e = c
	f = q
	g = 35
d:
	m.StepsLeft = a - 1
	Fn672(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn176(m, l1, l0+16, s, i, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	i = 0
	j = h
	goto c
h:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	h = E
	goto a
j:
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	i = D
	j = t
	goto c
e:
	n = 1
	m.StepsLeft = a - 1
	Fn671(m, n, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = 0
		d = o
		e = k
		f = n
		g = o
		goto d
	}
b:
	m.StepsLeft = a
	return
f:
	if r == 1 {
		s = k
		goto g
	}
	d = 1
	e = p
	f = q
	g = 19
	goto d
}
func Fn264(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, i, j, k, l, n, f, h, e, o, p, q, r int32
	var s, t int64
	_, _ = l, q
	g = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i | 8192
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+196))
	s = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	m.StepsLeft = c - 1
	l = Fn771(m, l0, k, d+-16, 129, g, d+-48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if f != 0 {
		goto c
	}
d:
	m.G0 = b - -64
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	switch f - 13 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		e = 12
		goto a
	}
	e = int32(1) << (uint(f) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c - 1
	q = Fn771(m, l0, p, d+-32, 129, 0, d+-56)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
f:
	e = 1022
	goto a
e:
	e = 2097152
	goto a
}
func Fn281(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, r, i, g, j, k, l, s, h, n, t, e int32
	var u, f, v, w int32
	var x int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch r {
	case 0:
		f = 8580773
		goto a
	default:
	case 3:
		goto e
	}
	f = 8589903
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn4470(m, v, 8458907, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if i&1 != 0 {
		goto g
	}
	if i&2 != 0 {
		goto h
	}
	g = d + 192
	j = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if j&65280 == 0 {
		e = g
		goto c
	}
	if j&255 == 10 {
		goto i
	}
	h = g
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	e = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	f = 8485442
	goto a
h:
	f = 8466037
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		e = l
		goto c
	}
	h = l
	goto j
}
func Fn300(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var h, u, i, j, a, B, k, c, C, l, d, D, n, e, E, o int32
	var p, v, b, F, w, x, y, G, g, q, r, z, H, A, s, t int32
	_, _, _, _ = B, C, D, E
	h = l0 + 20
	u = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	i = h + u<<2
	j = i - 4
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
	if uint32(b) <= 10 {
		if uint32(h) < uint32(j) {
			F = *(*int32)(unsafe.Add(f, uint32(i-8)))
			w = F
		} else {
			w = 0
		}
		x = 11 - b
		s = int32(int64(a<<(uint(b+21)%32)) | int64(int32(uint32(w)>>(uint(x)%32))))
		t = int32(uint32(a) >> (uint(x) % 32))
	} else {
		if 2 <= u {
			y = i - 8
			G = *(*int32)(unsafe.Add(f, uint32(y)))
			g = G
			q = y
		} else {
			g = 0
			q = j
		}
		r = b - 11
		if r == 0 {
			s = g
			t = a
		} else {
			z = 43 - b
			if uint32(h) < uint32(q) {
				H = *(*int32)(unsafe.Add(f, uint32(q-4)))
				A = H
			} else {
				A = 0
			}
			s = int32(int64(g<<(uint(r)%32)) | int64(int32(uint32(A)>>(uint(z)%32))))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(g)>>(uint(z)%32))))
		}
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(s) | base.I64_extend_i32_u(t|1072693248)<<32)
}
func Fn446(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, i, j, f, g, k, r, h, s, t, d, u int32
	var v, l, w, x, y, e, z, A int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn709(m, o, 8480823, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	j = 12716208
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto h
	}
i:
	j = f + 32
	goto f
j:
	if h != 0 {
		goto k
	}
	l = 0
	m.StepsLeft = b - 1
	Fn4470(m, l, 8437167, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
c:
	goto j
g:
	h = 0
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k|base.B2i32(r != 1) != 0 {
		h = k
		goto c
	}
	goto i
k:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584154, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn448(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, y, c, q, r, s, z, A, t, B, e, f, g, h int32
	var C, D, u, E, F, v, i, j, w, G, k, l, x, d, H, I int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto h
	}
	if o == 0 {
		goto c
	}
	c = l0 + 48
	q = 32
	r = 9
	s = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 6 {
	case 0:
		goto i
	default:
		e = c
		f = r
		g = q
		h = s
	case 2:
		goto j
	}
d:
	m.StepsLeft = b - 1
	Fn672(m, f, h, 0, g, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584095, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if F != 0 {
		goto e
	}
	v = 12716208
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if i == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto n
	}
o:
	v = i + 32
	goto l
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if u != 0 {
		l = u
		goto b
	}
	goto c
h:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = 0
		f = p
		g = n
		h = n
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn3210(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 0 {
		l = t
		goto b
	}
	e = c
	f = r
	g = q
	h = s
	goto d
p:
	if k == 0 {
		goto f
	}
	l = k
	goto b
g:
	goto p
m:
	k = 0
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w|base.B2i32(G != 1) != 0 {
		k = w
		goto g
	}
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, k, l, n, o, p, q, r, s, t, u int32
	var f, v, w, x, y, z, A, B, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	if l3 != 0 {
		goto h
	}
c:
	g = 0
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	g = -1
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i&64 != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	d = 262
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	m.StepsLeft = b - 1
	Fn509(m, e, k, e, n, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto a
	}
	goto e
j:
	d = 6
	goto k
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+108))
	m.StepsLeft = b - 1
	Fn509(m, 0, q, 2, s, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if u != 0 {
		goto a
	}
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+104))
	m.StepsLeft = b - 1
	Fn509(m, w, x, 6, z, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn557(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, f, g, p, d, q, r, h, s, i, t, c, j int32
	var u, k, v int32
	_ = n
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch l - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn10545(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn661(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, d, e, u, f, j, k, g, v, l, w int32
	var x, y, z, A, h, n, o, i int32
	var B, C int64
	_ = v
	m.StepsLeft = b - 1
	c = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	s = Fn4988(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	if d < e {
		goto b
	}
	f = e - -64
	j = d + 1
	if j < f {
		goto c
	}
	k = j
d:
	g = f + (e^-1+k)&-64
	*(*int32)(unsafe.Add(a, _consts[9])) = g
	v = 12622600
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if w == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn4983(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
f:
	*(*int32)(unsafe.Add(a, _consts[10])) = h
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = n
	i = h + n<<2
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = i + 4
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	o = d
	i = u
	goto g
c:
	k = f
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn4984(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto f
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, O, P, Q, R, d, i, S, e, T, u, v, j, k int32
	var w, x, U, V, y, f, z, g, A, W, X, Y, l, n, B, Z int32
	var o, aa, C, D, E, ab, p, F, ac, q, r, G, ad, s, ae, H int32
	var I, J, af, t, K, ag, h, ah, ai int32
	L = m.G0
	c = L - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q == 8 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	h = l2
a:
	m.StepsLeft = b - 1
	ah = Fn705(m, l0, h, c+28, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return ah
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3 + 4
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3 + 8
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(R))) = l1
	i = l2 + 1
	if d == 0 {
		h = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == d {
		h = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if T&1 != 0 {
		goto j
	}
	y = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(f == d)
	if f == d {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto k
	}
	g = z
b:
	A = g
l:
	if A != 0 {
		h = i
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	if n == l {
		p = l
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Z == 1 {
		E = B
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn3189(m, n)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch aa - 1 {
	case 0:
		E = o
		goto f
	case 1:
		goto m
	default:
		p = l
	}
e:
	F = p
n:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	if r == q {
		t = q
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad == 1 {
		J = G
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn3189(m, r)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch ae - 1 {
	case 0:
		J = s
		goto h
	case 1:
		goto o
	default:
		t = q
	}
g:
	K = t
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	m.StepsLeft = b - 1
	Fn4466(m, 16, 8698691, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if u == 0 {
		goto q
	}
	v = u + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = v - 1
	w = 0
	x = base.B2i32(k != w)
	if k == w {
		g = x
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+288))
	V = *(*int32)(unsafe.Add(a, uint32(U+j)))
	if V != d {
		v = k
		j = j + 4
		goto r
	}
	g = x
	goto b
q:
	A = 0
	goto l
f:
	ab = *(*int32)(unsafe.Add(a, uint32(E)+8))
	p = ab + 16
	goto e
m:
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if C != 0 {
		goto s
	}
	D = 8496529
t:
	F = D
	goto n
s:
	D = C + 16
	goto t
h:
	af = *(*int32)(unsafe.Add(a, uint32(J)+8))
	t = af + 16
	goto g
o:
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if H != 0 {
		goto u
	}
	I = 8496529
v:
	K = I
	goto p
u:
	I = H + 16
	goto v
d:
	m.StepsLeft = b
	return 0
}
func Fn866(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, B, p, q, r, C, s, D, E, h, t, i, u, j int32
	var c, d, k, F, G, v, w, x, e, f, H, I, J, l, K, L int32
	var N, y, O, z, P, Q, R, S, T, U, A, V int32
	_ = T
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	if g == 0 {
		goto a
	}
	n = 80
	m.StepsLeft = b - 1
	o = Fn10588(m, g, n)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == n {
		goto f
	}
	p = 0
g:
	if p == 0 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if E != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h == 0 {
		goto a
	}
	t = 8616613
	i = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == i {
		e = t
		f = i
		goto c
	}
	j = h + 1
	c = t
	d = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 0 {
		goto k
	}
	if d == k {
		goto d
	}
	m.StepsLeft = b - 1
	F = Fn10497(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn10497(m, k)
	a = m.M
	b = m.StepsLeft
	if F == G {
		goto d
	}
	e = c
	f = d
c:
	m.StepsLeft = b - 1
	H = Fn10497(m, f)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	J = Fn10497(m, I)
	a = m.M
	b = m.StepsLeft
	if H-J != 0 {
		goto a
	}
	l = 0
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32))(m, l, l, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
l:
	m.StepsLeft = b - 1
	T = Fn4537(m, 12716056, l0, 12725952)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	m.StepsLeft = b
	return 0
a:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if N == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	z = O - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn4646(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	m.StepsLeft = b - 1
	R = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 775
	*(*int32)(unsafe.Add(a, _consts[18])) = R
	goto l
f:
	p = o
	goto g
h:
	q = 112
	m.StepsLeft = b - 1
	r = Fn10588(m, g, q)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C == q {
		goto m
	}
	s = 0
n:
	if s == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if D&1 == 0 {
		goto i
	}
	goto a
m:
	s = r
	goto n
o:
	e = w
	f = i
	goto c
k:
	e = c
	f = d
	goto c
d:
	v = 1
	w = c + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != 0 {
		j = j + v
		c = w
		d = x
		goto j
	}
	goto o
b:
	m.StepsLeft = b
	return 0
}
func Fn870(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var q, x, i, r, y, s, z, t, b, k, c, d, j, A, B, u int32
	var v, w, l, n, o, p, C, D, f, g, h int32
	_ = A
	q = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	m.StepsLeft = a - 1
	r = Fn4505(m)
	e = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(e, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(e, uint32(i))) = r
	s = *(*int32)(unsafe.Add(e, _consts[21]))
	z = *(*int32)(unsafe.Add(e, _consts[14]))
	if s != 0 {
		goto g
	}
	t = z
h:
	b = 0
	k = t
	c = q
	d = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto j
	}
d:
	m.StepsLeft = a - 1
	A = Fn4537(m, 12716056, l0, i)
	e = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = i + 16
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
g:
	t = s
	goto h
a:
	b = f
	k = k + 1
	c = g
	d = h
	goto i
b:
	C = *(*int32)(unsafe.Add(e, uint32(n)))
	m.StepsLeft = a - 1
	Fn873(m, r, C)
	e = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = l
	g = o
	h = p
	goto a
e:
	w = 1
	if d != 0 {
		f = b
		g = c
		h = w
		goto a
	}
	l = b
	n = 12725984
	o = c
	p = w
	goto b
k:
	v = 1
	if c == 0 {
		l = b
		n = 12725952
		o = v
		p = d
		goto b
	}
	f = b
	g = v
	h = d
	goto a
f:
	u = 1
	if b == 0 {
		l = u
		n = 12725968
		o = c
		p = d
		goto b
	}
	f = u
	g = c
	h = d
	goto a
j:
	j = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	switch j - 67 {
	case 0:
		goto e
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto f
	default:
	}
	switch j - 99 {
	case 0:
		goto e
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto f
	default:
	}
	if base.B2i32(j == 80)|base.B2i32(j == 112) != 0 {
		goto k
	}
	if j != 0 {
		f = b
		g = c
		h = d
		goto a
	}
	goto d
	goto d
}
func Fn888(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, j, n, h, o, k, l, p, q, e, f, r, s, t, c int32
	var u, v, w, i int32
	var x, y int64
	_ = w
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g <= 0 {
		h = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == d {
		h = d
		goto b
	}
	if g != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	o = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if o != 0 {
		goto e
	}
	k = 300
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if 0 < l {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	f = p - q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= 0 {
		i = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r+s, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto j
	}
	if c <= 0 {
		i = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + c
	w = 12623968
	y = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, _consts[25])) = y + base.I64_extend_i32_u(c)
	e = e + c
	f = f - c
	goto i
c:
	base.MemoryCopy(m, d, j, g)
	goto d
a:
	m.StepsLeft = b
	return i
e:
	k = 408
	goto f
g:
	x = *(*int64)(unsafe.Add(a, _consts[25]))
	if base.I64_extend_i32_u(l) < x {
		i = 0
		goto a
	}
	goto h
j:
	m.StepsLeft = b
	return 0
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, C, D, E, e, h, k, f, F, q, r, c, l, s, G, t int32
	var o, H, u, v, i, n, w, I, x, g, y, d, J, z, A, K int32
	var B, L, j, N, O int32
	_ = C
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(p) <= 5119 {
		goto e
	}
	e = p
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	F = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	q = h
	r = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn10582(m, q, F, r)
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
	G = Fn10583(m, k, c, s)
	b = m.M
	a = m.StepsLeft
	if G|0&base.B2i32(l < f) == 0 {
		goto b
	}
	t = 1
	q = c + t
	r = l - t
	goto g
e:
	m.StepsLeft = a - 1
	C = Fn888(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = E
		goto f
	}
	m.StepsLeft = a
	return 0
a:
	if g == 0 {
		goto j
	}
	y = 5119
	if uint32(y) <= uint32(g) {
		goto k
	}
	d = g
l:
	if d != 0 {
		goto m
	}
n:
	z = l1 + d
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(A)
	if c == A {
		j = d
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(z-1))))
	if K != 13 {
		j = d
		goto c
	}
	B = d - 1
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+B))) = uint8(L)
	j = B
c:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = N - j
	O = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = O + j
	m.StepsLeft = a
	return j
o:
	if c == 0 {
		goto p
	}
	o = c - h
	if l2 == 0 {
		g = o
		goto a
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	u = h
	v = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn10582(m, u, H, v)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto d
	}
	n = h - i + e
	if f < n {
		goto r
	}
	w = n
s:
	m.StepsLeft = a - 1
	I = Fn10583(m, k, i, w)
	b = m.M
	a = m.StepsLeft
	if I|1&base.B2i32(n < f) == 0 {
		goto d
	}
	x = 1
	u = i + x
	v = n - x
	goto q
b:
	goto o
h:
	s = f
	goto i
p:
	g = e
	goto a
t:
	if i == 0 {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	g = o
	goto a
d:
	goto t
r:
	w = f
	goto s
j:
	m.StepsLeft = a
	return 0
k:
	d = y
	goto l
m:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryCopy(m, l1, J, d)
	goto n
}
func Fn948(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, h, d, I, f, q, g, J, K, r, e, i, k, L, s, t int32
	var N, O, P, Q, R, S, T, U, V, u, W, c, X, Y, Z, aa int32
	var ab, v, l, w, n, x, y, o, z, A, B, ac, j, C, ad, ae int32
	var D, af, ag, E, p, ah, ai, F, G, aj int64
	_ = L
	H = m.G0
	h = H - 16
	m.G0 = h
	m.StepsLeft = b - 1
	d = Fn980(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	f = h + 8
	q = 0
	D = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if base.B2i32(D == 0) == q {
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if J != 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if af != 1 {
		u = 0
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(-9223372036854775807 - 1)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = W
a:
	if c != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	v = 0
	l = ab
	F = 0
	w = 0
j:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	n = 0
	G = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if G == 0 {
		j = n
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if x == 0 {
		j = n
		goto b
	}
	y = base.I32_wrap_i64(G)
	o = y<<4 + x + 8
	z = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z - 1
	if A <= 0 {
		j = n
		goto b
	}
	B = o - 16
	aj = *(*int64)(unsafe.Add(a, uint32(o-24)))
	if l0 <= aj {
		o = B
		z = A
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0 - ac
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if l != 0 {
		goto l
	}
	C = 8617990
m:
	m.StepsLeft = b - 1
	ad = Fn4987(m, C)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
		m.G0 = h + 16
		m.StepsLeft = b
		return d
	}
d:
	m.StepsLeft = b
	return 0
c:
	c = u
	goto a
n:
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	if l0 < ag {
		goto h
	}
	r = base.I32_wrap_i64(D) - 1
	E = *(*int64)(unsafe.Add(a, uint32(g+r<<3)))
	if l0 < E {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if N != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	P = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R-1))))
	c = P + S*20
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if g != 0 {
		goto n
	}
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(-9223372036854775807 - 1)
	m.StepsLeft = b - 1
	K = Fn940(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	c = K
	goto a
q:
	ah = *(*int64)(unsafe.Add(a, uint32(g+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+e))))
	u = T + V*20
	goto c
o:
	e = q
	i = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-e) < 2 {
		goto q
	}
	k = int32(uint32(e+i) >> 1)
	p = *(*int64)(unsafe.Add(a, uint32(g+k<<3)))
	L = base.B2i32(l0 < p)
	if l0 < p {
		goto s
	}
	s = i
t:
	if l0 < p {
		goto u
	}
	t = k
v:
	e = t
	i = s
	goto r
s:
	s = k
	goto t
u:
	t = e
	goto v
p:
	m.StepsLeft = b - 1
	O = Fn940(m, l1, l0, f)
	a = m.M
	b = m.StepsLeft
	c = O
	goto a
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Z
	l = X + Y
	F = ai
	w = aa
	goto j
l:
	C = l
	goto m
}
func Fn1040(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, g, d, r, s, A, e, B, t, f, h, i, j, u, k int32
	var l, n, o, C, D, v, w, p, E, F, x int32
	var q, G, y int64
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = z
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch g - 45 {
	case 0, 2:
		goto a
	case 1:
		goto e
	default:
	}
	if base.B2i32(g == 9)|base.B2i32(g == 32) != 0 {
		goto a
	}
e:
	d = 1
	r = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((r&223-65)&255) <= 25 {
		goto g
	}
	m.StepsLeft = a - 1
	e = Fn4986(m, 1, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	t = d - 1
	if t != 0 {
		goto h
	}
i:
	f = 9212752
	q = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	if h != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = a
	return q
a:
	x = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	c = x
	goto d
g:
	s = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	A = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	d = d + 1
	r = A
	goto f
b:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, e, c, t)
	goto i
k:
	m.StepsLeft = a - 1
	i = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn10596(m, h)
	b = m.M
	a = m.StepsLeft
	if e == h {
		goto l
	}
	if uint32(i) < uint32(j) {
		goto m
	}
	u = j
n:
	k = e
	l = h
	n = u
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto p
	}
	o = 1
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[26]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[26]))))
	if v == w {
		k = k + o
		l = l + o
		n = n - o
		goto o
	}
	p = v - w
c:
	if p == 0 {
		goto q
	}
	y = q
r:
	f = f + 12
	q = y
	goto j
l:
	p = 0
	goto c
m:
	u = i
	goto n
p:
	p = i - j
	goto c
q:
	E = *(*int32)(unsafe.Add(b, uint32(f+4)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	G = int64(*(*int32)(unsafe.Add(b, uint32(f+8))))
	y = G
	goto r
}
func Fn1156(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, w, c, x, l, y, j, z, A, n, o, B, p, d, C, q int32
	var r, D, E, k, s, F, t, G, e, f, g, h, H, u, v, I int32
	var J, K, L int32
	i = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	j = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, j, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	e = j
	f = n
	g = 4
	h = 9
b:
	m.StepsLeft = a - 1
	Fn672(m, h, f, 0, g, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	u = *(*int32)(unsafe.Add(b, _consts[27]))
	if u != 0 {
		goto h
	}
	v = 9192484
i:
	m.StepsLeft = a - 1
	I = Fn1048(m, p+16, t, c+12, v)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1155(m, l1, I, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
d:
	l = 2
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = i
		f = i
		g = i
		h = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C != 6 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	k = E
k:
	s = 16
	F = *(*int32)(unsafe.Add(b, uint32(k)+12))
	t = k + s
	m.StepsLeft = a - 1
	G = Fn10596(m, t)
	b = m.M
	a = m.StepsLeft
	if F == G {
		goto g
	}
	e = d
	f = 2
	g = s
	h = 9
	goto b
e:
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	p = A
	goto c
j:
	q = 2
	m.StepsLeft = a - 1
	r = Fn689(m, d, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r != 0 {
		k = r
		goto k
	}
	e = d
	f = q
	g = 16
	h = 9
	goto b
h:
	v = u
	goto i
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[28]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn672(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1066(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1163(m, d, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn671(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[28]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1168(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[28]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn672(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1066(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1166(m, d, e, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn671(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[28]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1172(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, f, g, c, l, n, e, o, p, h, i, q, r, s, t int32
	var u, v, w, j, x int32
	var y, z, A, B, C int64
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f - 8
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(e-20)))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int64)(unsafe.Add(a, uint32(j)+176))
	m.StepsLeft = b - 1
	Fn954(m, j, C)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1133(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(e-16)))
	m.StepsLeft = b - 1
	Fn956(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	h = e - 16
	z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if i != 0 {
		goto i
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	s = Fn4987(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint32)(unsafe.Add(a, uint32(c)+56)) = uint32(B)
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	goto b
e:
	y = *(*int64)(unsafe.Add(a, uint32(e-16)))
	m.StepsLeft = b - 1
	Fn955(m, c, y)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1173(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[29]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn672(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1066(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1172(m, d, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn671(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[29]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1187(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, c, h, s, i, t, d, u, j, k, v, w, l, n, o int32
	var p, x, y, e, z, A, f, B, C, D, q, E, F int32
	var G int64
	g = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	h = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != h {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	v = Fn696(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	l = d
	n = 9
	o = k
g:
	p = 0
	m.StepsLeft = b - 1
	Fn672(m, n, o, p, p, l)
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
	if 1000000 <= uint32(e) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if B == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn1066(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q-8)))
	G = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = y
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, i, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		l = g
		n = h
		o = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = j
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn682(m, z, 1, 8500368, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1133(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1192(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, c, k, t, l, u, d, v, n, o, w, p, e, q, x int32
	var y, g, h, i, j, z, r, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	_ = B
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		e = p
		goto c
	}
	r = 0
g:
	A = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	B = Fn718(m, l1, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	E = Fn1193(m, D-24, r, c+12)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = G
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8461360, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn672(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = k
		h = f
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	y = Fn10596(m, e+q)
	b = m.M
	a = m.StepsLeft
	if x == y {
		r = e
		goto g
	}
	g = 9
	h = d
	i = 1
	j = q
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, d, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	g = 9
	h = d
	i = n
	j = 16
	goto b
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, h, c, d, o, i, p, q, r, j, e, f, s, k, t int32
	var g int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l - 1 {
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
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto f
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn10596(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto g
	}
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(t)
	g = f
	goto a
c:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	q = Fn1145(m, u)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	c = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto i
	}
j:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(p)
	g = d
	goto a
b:
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, i, h, c)
	goto j
g:
	base.MemoryCopy(m, k, j, e)
	goto h
}
func Fn1239(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, d, E, F, G, e, H, I int32
	_, _, _, _, _, _, _ = j, p, u, y, B, E, H
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1240(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4544(m, l1, 8409814, 5, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1240(m, l, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4544(m, l1, 8414415, 7, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1240(m, r, s, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4544(m, l1, 8574407, 3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1241(m, w, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4544(m, l1, 8512017, 8, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c))) = A
	m.StepsLeft = a - 1
	B = Fn4544(m, l1, 8451868, 11, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+25)))
	if D != 0 {
		goto b
	}
	d = 2
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	E = Fn4544(m, l1, 8540985, 18, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+26)))
	if G != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	H = Fn4544(m, l1, 8541004, 16, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	d = 3
	goto c
d:
	e = 3
	goto e
}
func Fn1271(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, a int32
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
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		goto e
	}
	e = 0
f:
	if base.B2i32(uint32(l0-32) < 55264)|e != 0 {
		a = b
		goto a
	}
	a = base.B2i32(uint32(l0-65536) < 4294967294) & base.B2i32(uint32(l0-57344) < 1056768)
	goto a
d:
	if base.B2i32(l0 != 11)&base.B2i32(uint32(l0-9) < 5)|(base.B2i32(uint32(l0-32) < 95)|base.B2i32(uint32(l0-160) < 55136)) != 0 {
		a = b
		goto a
	}
	d = 65534
	if base.B2i32(l0&d == d)|base.B2i32(uint32(l0-1114112) < 4293910528) != 0 {
		a = 0
		goto a
	}
	return base.B2i32(uint32(l0-65008) < 4294967264)
b:
	if int32(1)<<(uint(l0)%32)&9728 != 0 {
		goto g
	}
	c = 0
h:
	if base.B2i32(uint32(l0-32) < 95)|c|base.B2i32(uint32(l0-160) < 55136) != 0 {
		a = b
		goto a
	}
	return base.B2i32(uint32(l0-57344) < 1056768)
g:
	c = base.B2i32(uint32(l0) <= 13)
	goto h
e:
	e = base.B2i32(uint32(l0) <= 13)
	goto f
}
func Fn1411(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, u, g, c, v, w, h, i, x, j, k, l, n, y, d int32
	var z, A, o, p, q, r, B, s, C, D, t int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto d
	}
	if e == 0 {
		goto e
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, c, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = 9
	k = c
	l = h
	n = 4
g:
	m.StepsLeft = a - 1
	Fn672(m, j, l, 0, n, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	q = p - 97
	if int32(1)<<(uint(q)%32)&2502657 != 0 {
		goto h
	}
	r = 0
i:
	if r == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	s = Fn1397(m, base.I32_extend8_s(p))
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	D = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if D&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
b:
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z == 1 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8470330, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, 0, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = 0
		j = f
		k = g
		l = 0
		n = g
		goto g
	}
a:
	m.StepsLeft = a
	return
e:
	o = 8613439
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	d = w
	goto b
m:
	o = d + 16
	goto c
h:
	r = base.B2i32(uint32(q) <= 21)
	goto i
j:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8708133, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	t = 6
	goto l
}
func Fn1450(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, c, w, h, i, x, d, y, j, k, l, n, o, z int32
	var p, q, A, r, s, t, e, f, B, C int32
	_ = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto f
	}
	if l1 != 1 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if v != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if w == 0 {
		goto c
	}
	h = c + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	if x == 0 {
		p = h
		q = i
		goto d
	}
	e = h
	f = i
a:
	m.StepsLeft = b - 1
	B = Fn1306(m, e, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if r != 0 {
		goto g
	}
	s = 15
h:
	if r != 0 {
		goto i
	}
	t = 8649060
j:
	e = t
	f = s
	goto a
d:
	m.StepsLeft = b - 1
	Fn635(m, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	if j != 0 {
		goto m
	}
	k = 15
n:
	if j != 0 {
		goto o
	}
	l = 8649060
p:
	e = l
	f = k
	goto a
q:
	n = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	if z != 0 {
		e = n
		f = o
		goto a
	}
	p = n
	q = o
	goto d
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if y != 0 {
		goto q
	}
	goto l
m:
	k = 8
	goto n
o:
	l = 8536367
	goto p
g:
	s = 8
	goto h
i:
	t = 8536367
	goto j
}
func Fn1463(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, h, s, i, d, t, j, u, v, k, l, n, o int32
	var w, x, e, y, f, p int32
	var z float64
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t&254 == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	u = Fn700(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto f
	}
	k = j
	l = d
	n = 9
	o = 22
g:
	m.StepsLeft = b - 1
	Fn672(m, n, k, 0, o, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(z)
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = x
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn671(m, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		k = i
		l = 0
		n = g
		o = i
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		p = f >> 31
		*(*int32)(unsafe.Add(a, uint32(l1))) = f ^ p - p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto a
}
func Fn1481(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, L, s, N, t, l, O, u, P, v, w, x, y, Q, z, i int32
	var R, n, d, g, b, A, B, j, C, D, E, e, F, G, o, H float64
	var p, f, I, k, J, S, T, q float64
	var h, K int64
	r = 1
	L = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if L != r {
		goto h
	}
	l = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if O == 5 {
		goto i
	}
	u = 1
	m.StepsLeft = a - 1
	n = Fn699(m, l, u)
	c = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if base.F64_eq(n, n) != 0 {
		d = n
		goto c
	}
	v = u
	w = l
	x = 9
	y = 20
j:
	m.StepsLeft = a - 1
	Fn672(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & 2047
	if uint32(z) <= 1023 {
		goto k
	}
	if uint32(z) <= 1048 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn10522(m, d)
	c = m.M
	a = m.StepsLeft
	q = base.F64_add(T, float64(0.6931471805599453))
d:
	*(*float64)(unsafe.Add(c, uint32(l1))) = q
	m.StepsLeft = a
	return
h:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	c = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto j
	}
b:
	m.StepsLeft = a
	return
i:
	R = *(*float64)(unsafe.Add(c, uint32(l)))
	d = R
	goto c
k:
	g = base.F64_add(d, float64(-1))
	b = base.F64_add(g, base.F64_sqrt(base.F64_add(base.F64_mul(g, g), base.F64_add(g, g))))
	A = float64(0)
	h = base.I64_reinterpret_f64(b)
	if h <= 4601133429810003967 {
		goto m
	}
	if uint64(h) <= 9218868437227405311 {
		goto e
	}
	k = b
a:
	q = k
	goto d
f:
	k = I
	goto a
g:
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	H = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	I = base.F64_add(base.F64_mul(F, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_add(H, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), G), H)))
	goto f
e:
	B = float64(1)
	j = base.F64_add(b, B)
	K = base.I64_reinterpret_f64(j)
	i = base.I32_wrap_i64(int64(uint64(K)>>32)) + 614242
	if 1074790399 < uint32(i) {
		goto n
	}
	C = base.F64_sub(b, base.F64_add(j, float64(-1)))
o:
	if uint32(i) <= 1129316351 {
		goto p
	}
	D = float64(0)
q:
	E = base.F64_convert_i32_s(int32(uint32(i)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(K&4294967295|base.I64_extend_i32_u(i&1048575+1072079006)<<32), float64(-1))
	F = E
	G = base.F64_add(base.F64_mul(E, float64(1.9082149292705877e-10)), D)
	goto g
m:
	if 13830554455654793216 <= uint64(h) {
		goto r
	}
	if uint32(base.I32_wrap_i64(int64(uint64(h)>>31))) < 2034237440 {
		goto s
	}
	if 13822319959671308288 <= uint64(h) {
		goto e
	}
	e = b
	F = A
	G = A
	goto g
r:
	if base.F64_eq(b, float64(-1)) != 0 {
		I = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	k = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
s:
	k = b
	goto a
n:
	C = base.F64_add(base.F64_sub(b, j), B)
	goto o
p:
	D = base.F64_div(C, j)
	goto q
l:
	J = float64(-1)
	m.StepsLeft = a - 1
	S = Fn10522(m, base.F64_add(base.F64_add(d, d), base.F64_div(J, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), J))))))
	c = m.M
	a = m.StepsLeft
	q = S
	goto d
}
func Fn1482(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, P, s, Q, t, k, R, u, S, v, w, x, y, T, z, h int32
	var U, l, n, d, A, B, b, C, D, i, E, F, G, e, H, I float64
	var o, J, p, f, K, j, q, L float64
	var N, g, O int64
	r = 1
	P = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if P != r {
		goto g
	}
	k = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if R == 5 {
		goto h
	}
	u = 1
	m.StepsLeft = a - 1
	l = Fn699(m, k, u)
	c = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if base.F64_eq(l, l) != 0 {
		n = l
		goto c
	}
	v = u
	w = k
	x = 9
	y = 20
i:
	m.StepsLeft = a - 1
	Fn672(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	d = base.F64_abs(n)
	N = base.I64_reinterpret_f64(n)
	z = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if uint32(z) <= 1021 {
		goto j
	}
	B = base.F64_div(d, base.F64_sub(float64(1), d))
	b = base.F64_add(B, B)
k:
	C = float64(0)
	g = base.I64_reinterpret_f64(b)
	if g <= 4601133429810003967 {
		goto l
	}
	if uint64(g) <= 9218868437227405311 {
		goto d
	}
	j = b
a:
	q = base.F64_mul(j, float64(0.5))
m:
	if N < 0 {
		goto n
	}
	L = q
o:
	*(*float64)(unsafe.Add(c, uint32(l1))) = L
	m.StepsLeft = a
	return
g:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto i
	}
b:
	m.StepsLeft = a
	return
h:
	U = *(*float64)(unsafe.Add(c, uint32(k)))
	n = U
	goto c
j:
	if uint32(z) < 991 {
		q = d
		goto m
	}
	A = base.F64_add(d, d)
	b = base.F64_add(A, base.F64_div(base.F64_mul(d, A), base.F64_sub(float64(1), d)))
	goto k
e:
	j = K
	goto a
f:
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	J = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	K = base.F64_add(base.F64_mul(H, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_add(J, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), I), J)))
	goto e
d:
	D = float64(1)
	i = base.F64_add(b, D)
	O = base.I64_reinterpret_f64(i)
	h = base.I32_wrap_i64(int64(uint64(O)>>32)) + 614242
	if 1074790399 < uint32(h) {
		goto p
	}
	E = base.F64_sub(b, base.F64_add(i, float64(-1)))
q:
	if uint32(h) <= 1129316351 {
		goto r
	}
	F = float64(0)
s:
	G = base.F64_convert_i32_s(int32(uint32(h)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(O&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32), float64(-1))
	H = G
	I = base.F64_add(base.F64_mul(G, float64(1.9082149292705877e-10)), F)
	goto f
l:
	if 13830554455654793216 <= uint64(g) {
		goto t
	}
	if uint32(base.I32_wrap_i64(int64(uint64(g)>>31))) < 2034237440 {
		goto u
	}
	if 13822319959671308288 <= uint64(g) {
		goto d
	}
	e = b
	H = C
	I = C
	goto f
t:
	if base.F64_eq(b, float64(-1)) != 0 {
		K = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	j = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
u:
	j = b
	goto a
p:
	E = base.F64_add(base.F64_sub(b, i), D)
	goto q
r:
	F = base.F64_div(E, i)
	goto s
n:
	L = base.F64_neg(q)
	goto o
}
func Fn1529(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, c, o, h, x, y, z, p, A, B, C, d, q, D, E, P int32
	var r, i, F, e, s, G, H, j, t, u, I, J, Q, v, k, K int32
	var f, w, L, N, g, l, n, R, S, T, U, V int32
	O = m.G0
	c = O - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	h = 16711935
	x = 8
	y = 24
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = base.I32_rotr(o&h, x) | base.I32_rotr(o, y)&h
	z = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.I32_rotr(z&h, x) | base.I32_rotr(z, y)&h
	p = 9385152
	A = 56
	B = int32(uint32(o)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	d = C - B
	q = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	D = 3
	E = q + d<<(uint(D)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = E
	P = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = P + base.B2i32(uint32(E) < uint32(q)) + int32(uint32(d)>>29)
	r = int32(uint32(q)>>(uint(D)%32)) & 63
	i = 64 - r
	if uint32(d) < uint32(i) {
		s = 0
		G = r
	} else {
		F = l1 + 28
		if i != 0 {
			base.MemoryCopy(m, r+F, p, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1531(m, l1, F)
		b = m.M
		a = m.StepsLeft
		e = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(d) <= uint32(e+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn1531(m, l1, p+e)
			b = m.M
			a = m.StepsLeft
			e = e - -64
			continue
			break
		}
		s = e
		G = 0
	}
	H = d - s
	if H != 0 {
		base.MemoryCopy(m, l1+G+28, p+s, H)
	} else {
	}
	j = 8
	t = c + j
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	I = 64
	J = u + I
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = J
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = Q + base.B2i32(uint32(J) < uint32(u)) + 0
	v = int32(uint32(u)>>3) & 63
	k = I - v
	if uint32(j) < uint32(k) {
		w = 0
		L = v
	} else {
		K = l1 + 28
		if k != 0 {
			base.MemoryCopy(m, v+K, t, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1531(m, l1, K)
		b = m.M
		a = m.StepsLeft
		f = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(f+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn1531(m, l1, t+f)
			b = m.M
			a = m.StepsLeft
			f = f - -64
			continue
			break
		}
		w = f
		L = 0
	}
	N = j - w
	if N != 0 {
		base.MemoryCopy(m, l1+L+28, t+w, N)
	} else {
	}
	g = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g != 20 {
			l = l0 + g
			n = l1 + g
			R = int32(*(*uint8)(unsafe.Add(b, uint32(n)+3)))
			*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(R)
			S = int32(*(*uint16)(unsafe.Add(b, uint32(n)+2)))
			*(*uint8)(unsafe.Add(b, uint32(l+1))) = uint8(S)
			T = *(*int32)(unsafe.Add(b, uint32(n)))
			U = int32(uint32(T) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(l+2))) = uint8(U)
			V = *(*int32)(unsafe.Add(b, uint32(n)))
			*(*uint8)(unsafe.Add(b, uint32(l+3))) = uint8(V)
			g = g + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn1551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, c, x, o, y, z, A, B, C, p, q, g, r, h, i int32
	var j, D, E, s, F, t int32
	var e, f, k, l, n, G, u, v int64
	d = 0
	e = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn3205(m, x, o, y, c, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 10 {
		goto c
	}
	p = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn4470(m, D, 8525321, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 8
	u = e
f:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = s
	v = u
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	t = 8
	v = e
	goto g
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C + 8
	goto d
e:
	r = 8
	if uint32(r) <= uint32(g) {
		goto h
	}
	h = g
i:
	j = q + 16
	k = e
	n = e
	i = j
	f = k
	l = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == base.I64_extend_i32_u(h)<<3 {
		s = h
		u = l
		goto f
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	k = f + 8
	n = G<<(uint(f)%64) + l
	i = j
	f = k
	l = n
	goto j
h:
	h = r
	goto i
}
func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, d, x, g, y, z, A, n, B, e, o, C, D, f, h int32
	var p, E, i, j, q, F, k, G, r, s, t, H, l, u, I, J int32
	var K, v, L int32
	w = m.G0
	c = w - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 6 {
		f = l1
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	if g&65280 != 0 {
		goto f
	}
	n = g
g:
	if n&255 == 6 {
		goto h
	}
	e = c + 16
	m.StepsLeft = b - 1
	o = Fn702(m, e, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		f = e
		h = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	v = e
i:
	m.StepsLeft = b - 1
	Fn4647(m, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p != 7 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn1579(m, h, J, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	if f != c+16 {
		goto j
	}
	v = f
	goto i
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	n = A
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = c + 16
	h = B
	goto b
a:
	m.StepsLeft = b
	return
k:
	if p != 1 {
		goto l
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	if j == i {
		l = i
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == 1 {
		t = q
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn3189(m, j)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G - 1 {
	case 0:
		t = k
		goto e
	case 1:
		goto m
	default:
		l = i
	}
d:
	u = l
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn4472(m, 8499523, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	Fn677(m, 2, 7, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	l = H + 16
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r != 0 {
		goto o
	}
	s = 8496529
p:
	u = s
	goto n
o:
	s = r + 16
	goto p
}
func Fn1591(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, z, c, A, B, j, k, C, d, D, l, e, E, F int32
	var n, o, G, f, H, p, q, r, I, J, s, t, u, v, w, x int32
	var y, K int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn689(m, c, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k == 0 {
		t = c
		u = j
		goto b
	}
	d = k
f:
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == 1 {
		goto g
	}
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E == 6 {
		goto h
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn689(m, e, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		t = e
		u = n
		goto b
	}
	f = o
i:
	H = *(*int32)(unsafe.Add(b, uint32(f)+12))
	p = f + 16
	q = H
j:
	m.StepsLeft = a - 1
	r = Fn1590(m, d+16, D, p, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	J = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if J&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn672(m, v, x, 0, y, w)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	i = 1
	m.StepsLeft = a - 1
	Fn671(m, i, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		v = i
		w = g
		x = g
		y = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	v = 9
	w = t
	x = u
	y = 4
	goto c
e:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	d = B
	goto f
g:
	l = 0
	p = l
	q = l
	goto j
h:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	f = F
	goto i
k:
	s = 6
	goto l
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, g, n, o, p, h, q, i, r, s, e, f, t int32
	var u, v, w, x, y, j, z int32
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 6 {
		e = l1
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if g&65280 != 0 {
		goto d
	}
	h = g
e:
	if h&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn702(m, c, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		e = c
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c
g:
	m.StepsLeft = b - 1
	Fn4647(m, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t != 7 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn1630(m, l0, f, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	if e != c {
		goto h
	}
	j = e
	goto g
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = p
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = c
	f = q
	goto b
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn677(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto c
}
func Fn1635(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, i, u, j, g, v, w, k, l, x, n, o, p, q, y int32
	var d, r, c, z, A, e, f, B, s, C int32
	h = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != h {
		goto c
	}
	g = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn689(m, g, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	n = k
	o = g
	p = 9
	q = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, p, n, 0, q, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	c = Fn4978(m, r&-8+24)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = A + 15
	f = c + 16
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 17 <= e+1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(C)
	m.StepsLeft = a
	return
c:
	i = 1
	m.StepsLeft = a - 1
	Fn671(m, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		n = j
		o = 0
		p = h
		q = j
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	d = w
	goto b
g:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e+d))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(B)
	s = 1
	e = e - s
	f = f + s
	goto f
}
func Fn1668(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, y, e, z, A, n, o, B, p, c, C, D, q, r int32
	var E, s, f, F, t, u, v, G, H, I, w, x, g, h, i, j int32
	var J int32
	k = 0
	l = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d) <= uint32(l) {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, e, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		w = n
		x = e
		goto c
	}
	p = o
g:
	c = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	q = 2
	m.StepsLeft = a - 1
	r = Fn689(m, c, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 0 {
		w = q
		x = c
		goto c
	}
	s = r
i:
	f = d - 2
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if F&8 != 0 {
		goto j
	}
	u = 16
	if f != 0 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = a - 1
	G = Fn1556(m, p+u, s+u, f, v, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -3 {
		goto m
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn672(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn671(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = k
		h = l
		i = k
		j = 0
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	g = w
	h = 9
	i = x
	j = 4
	goto b
f:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	p = A
	goto g
h:
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	s = D
	goto i
j:
	if f != 0 {
		goto n
	}
	t = 2
o:
	g = t
	h = 10
	i = c
	j = 0
	goto b
n:
	t = d
	goto o
k:
	v = l0 + 80
	goto l
m:
	m.StepsLeft = a - 1
	Fn10742(m, 8698557)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1711(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, u, h, v, d, w, x, i, y, z, e, A, j, k int32
	var B, C, D, f, l, E, F, G, H, n, o, p, q, r, s, I int32
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	i = 1
	m.StepsLeft = b - 1
	y = Fn696(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = d
		o = i
		goto c
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	k = 2
	m.StepsLeft = b - 1
	B = Fn696(m, e, c+8, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		n = e
		o = k
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = D
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f < l {
		goto j
	}
	m.StepsLeft = b - 1
	F = Fn1514(m, l, f, c+4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	s = 0
	m.StepsLeft = b - 1
	Fn672(m, r, q, s, s, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	h = 2
	m.StepsLeft = b - 1
	Fn671(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = g
		q = g
		r = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	p = n
	q = o
	r = 9
	goto d
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	f = j
	goto i
j:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8687664, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1721(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, r, s, j, t, u, v, w, c, d, f, g, k, x, l int32
	var n, y, o, z, h, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&64 == 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = u
	d = w
	f = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		p = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if g == 0 {
		h = d
		goto b
	}
	if g == 10 {
		goto g
	}
	l = c
	n = g
h:
	if n != 7 {
		h = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	o = Fn1721(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if o < 0 {
		goto i
	}
	h = o + d
b:
	c = c + (t<<1&8 ^ 24)
	d = h
	f = f - 1
	goto f
d:
	if e&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e | 32
		goto e
	}
	i = 0
	m.StepsLeft = b - 1
	Fn10345(m, i, 2, 8581762, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto j
	}
	j = 0
k:
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return 0
j:
	j = -1
	goto k
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q&64 == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return p
i:
	p = -1
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = x
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q & -97
	goto m
}
func Fn1801(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, r, d, k, s, l, t, n, u, v, c, o, p, q, w, e int32
	var x, y, z, A, B, C, f, g, h, i, D, E, F int32
	var G int64
	j = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != k {
		goto d
	}
	n = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 10 {
		goto e
	}
	c = n
f:
	o = 1
	p = 6
	q = 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 7 {
		f = p
		g = c
		h = q
		i = o
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 7 {
		goto b
	}
	f = p
	g = c
	h = q
	i = o
c:
	m.StepsLeft = b - 1
	Fn672(m, h, i, 0, f, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn1802(m, d+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Fn1800(m, d, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto g
d:
	l = 1
	m.StepsLeft = b - 1
	Fn671(m, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = 0
		g = j
		h = k
		i = j
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v + 8
	goto f
}
func Fn1820(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, f, p, g, h, q, i, j, k, l, r, c, d, s, t int32
	var u, v, n, w, x, y int32
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != e {
		goto d
	}
	h = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 7 {
		goto e
	}
	i = 1
	j = 9
	k = h
	l = 6
f:
	m.StepsLeft = b - 1
	Fn672(m, j, i, 0, l, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s&4 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != d {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != d {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if n&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	m.StepsLeft = b
	return
d:
	f = 1
	m.StepsLeft = b - 1
	Fn671(m, f, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	x = Fn4572(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto c
}
func Fn1877(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, u, b, v, k, w, l, x, y, n, z, A, o, e, p, q int32
	var f, g, h, i, j, B, r, C, s, t, D, E int32
	_ = D
	d = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = d
	if v != 2 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if x != 7 {
		goto d
	}
	y = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	n = l0 - -64
	m.StepsLeft = a - 1
	z = Fn707(m, n, b+80, b+60, b+56)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	o = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto f
	}
	p = 9
g:
	if e != 0 {
		goto h
	}
	q = 12
i:
	f = n
	g = p
	h = o
	i = e
	j = q
b:
	m.StepsLeft = a - 1
	Fn672(m, g, h, i, j, f)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	r = b + 60
	m.StepsLeft = a - 1
	Fn708(m, r)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = b + 8
	base.MemoryCopy(m, s, b+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	D = Fn1878(m, y, s, r, t, l1, t)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
c:
	k = 2
	m.StepsLeft = a - 1
	Fn671(m, k, k)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = 0
		f = l
		g = 1
		h = d
		i = d
		j = l
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	p = o
	goto g
h:
	q = 0
	goto i
}
func Fn1879(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, u, b, v, k, w, l, x, y, n, z, A, o, e, p, q int32
	var f, g, h, i, j, B, r, C, s, t, D, E int32
	_ = D
	d = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = d
	if v != 2 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if x != 7 {
		goto d
	}
	y = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	n = l0 - -64
	m.StepsLeft = a - 1
	z = Fn707(m, n, b+80, b+60, b+56)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	o = 2
	e = *(*int32)(unsafe.Add(c, uint32(b)+56))
	if e != 0 {
		goto f
	}
	p = 9
g:
	if e != 0 {
		goto h
	}
	q = 12
i:
	f = n
	g = p
	h = o
	i = e
	j = q
b:
	m.StepsLeft = a - 1
	Fn672(m, g, h, i, j, f)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	m.G0 = b + 128
	m.StepsLeft = a
	return
e:
	r = b + 60
	m.StepsLeft = a - 1
	Fn708(m, r)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = b + 8
	base.MemoryCopy(m, s, b+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	D = Fn1878(m, y, s, r, l1, t, t)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
c:
	k = 2
	m.StepsLeft = a - 1
	Fn671(m, k, k)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = 0
		f = l
		g = 1
		h = d
		i = d
		j = l
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	p = o
	goto g
h:
	q = 0
	goto i
}
func Fn1880(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, c, w, l, x, n, y, z, o, A, B, p, e, q, r int32
	var f, g, h, i, j, C, s, D, t, k, E, F, u int32
	d = 0
	v = m.G0
	c = v - 128
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	if w != 2 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	o = l0 - -64
	m.StepsLeft = a - 1
	A = Fn707(m, o, c+80, c+60, c+56)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	p = 2
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if e != 0 {
		goto f
	}
	q = 9
g:
	if e != 0 {
		goto h
	}
	r = 12
i:
	f = o
	g = q
	h = p
	i = e
	j = r
b:
	m.StepsLeft = a - 1
	Fn672(m, g, h, i, j, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	m.G0 = c + 128
	m.StepsLeft = a
	return
e:
	s = c + 60
	m.StepsLeft = a - 1
	Fn708(m, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = c + 8
	base.MemoryCopy(m, t, c+80, int32(48))
	k = 0
	m.StepsLeft = a - 1
	E = Fn1878(m, z, t, s, k, k, k)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		goto k
	}
	u = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto j
c:
	l = 2
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = 0
		f = n
		g = 1
		h = d
		i = d
		j = n
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	q = p
	goto g
h:
	r = 0
	goto i
k:
	u = 3
	goto l
}
func Fn1881(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, c, w, k, x, l, y, z, n, A, B, o, e, p, q int32
	var f, g, h, i, j, C, r, D, s, t, E, F, u int32
	d = 0
	v = m.G0
	c = v - 128
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	if w != 2 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	n = l0 - -64
	m.StepsLeft = a - 1
	A = Fn707(m, n, c+80, c+60, c+56)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	o = 2
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if e != 0 {
		goto f
	}
	p = 9
g:
	if e != 0 {
		goto h
	}
	q = 12
i:
	f = n
	g = p
	h = o
	i = e
	j = q
b:
	m.StepsLeft = a - 1
	Fn672(m, g, h, i, j, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	m.G0 = c + 128
	m.StepsLeft = a
	return
e:
	r = c + 60
	m.StepsLeft = a - 1
	Fn708(m, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = c + 8
	base.MemoryCopy(m, s, c+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	E = Fn1878(m, z, s, r, t, t, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	u = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto j
c:
	k = 2
	m.StepsLeft = a - 1
	Fn671(m, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		l = 0
		f = l
		g = 1
		h = d
		i = d
		j = l
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	p = o
	goto g
h:
	q = 0
	goto i
k:
	u = 2
	goto l
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, j, o, k, g, p, d, q, h, e, r, l, s, t, c int32
	var u, v, w, x, y, f int32
	if l2&64 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	j = Fn4575(m, n, l1)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	k = o
f:
	if k != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if q == 1 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn4986(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
i:
	if c == 0 {
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	v = Fn4548(m, g, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		f = c
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if x == 1 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	f = 0
j:
	m.G0 = d + 16
	if f == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
	m.StepsLeft = b
	return -1
e:
	k = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	m.StepsLeft = b
	return -1
h:
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20)))
	m.StepsLeft = b - 1
	e = Fn10607(m, h)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	l = 0
	if base.B2i32(r&3 == l)|base.B2i32(h == l) != 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), h)
c:
	c = e
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return -1
}
func Fn2010(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, f, u, g, h, v, w, c, x, y, z, A, i, j, k int32
	var l, n, o, p, B, C, q, D, r, E, F, s, G, d, H int32
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto c
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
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
	n = j
	o = k
	p = 1
j:
	m.StepsLeft = b - 1
	Fn672(m, n, p, 0, o, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = C - 4
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	s = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn671(m, f, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[35]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	j = 1
	goto g
h:
	k = 0
	goto i
k:
	r = 0
	m.StepsLeft = b - 1
	Fn4470(m, r, 8581648, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, c, d, q, r, s, t, u, f, g, v, h int32
	var w, x, y, i, z, A, B, j, k, C, D, E int32
	_, _ = o, A
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if l == 1 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	o = Fn506(m, n, 8472518, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 <= d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	g = -1
i:
	if g == 0 {
		goto b
	}
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = v
k:
	if h == 5 {
		goto l
	}
m:
	if c == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = y
o:
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	A = Fn506(m, z, 8506656, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(k == j)|base.B2i32(l1&65 != 1) != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(E)
c:
	m.StepsLeft = b
	return 0
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto q
	}
	f = 0
r:
	g = f
	goto i
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if q&1 != 0 {
		goto p
	}
	goto h
q:
	f = -1
	goto r
j:
	h = 3
	goto k
l:
	m.StepsLeft = b - 1
	w = Fn1996(m, c, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	goto m
n:
	i = 3
	goto o
}
func Fn2102(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, i, u, j, v, h, w, k, l, x, y, n, o, p, q int32
	var z, A, d, r, B, C, D, g, e, f, E, s, F int32
	t = m.G0
	c = t - 16
	m.G0 = c
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != i {
		goto d
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	x = Fn696(m, h, c+12, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	n = l
	o = h
	p = 9
g:
	q = 0
	m.StepsLeft = b - 1
	Fn672(m, p, n, q, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	if int32(base.Ui32(int32(2091007))>>(uint(d)%32))&1&base.B2i32(uint32(d) <= 20) == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[38])))
	g = D
c:
	m.StepsLeft = b - 1
	e = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = f + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(F)
	goto h
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = A
	goto b
d:
	j = 1
	m.StepsLeft = b - 1
	Fn671(m, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		n = 0
		o = 0
		p = i
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	d = k
	goto b
i:
	m.StepsLeft = b - 1
	r = Fn4575(m, 12710360, d)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(r)))
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		g = C
		goto c
	}
	g = 8507473
	goto c
j:
	base.MemoryCopy(m, s, g, e)
	goto k
}
func Fn2131(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, w, i, c, j, k, x, d, y, z, A, B, C, l int32
	var n, o, p, q, r, s, t, D, e, u, E, v, F, G, H int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto c
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, _consts[34]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if x != y {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = B
c:
	m.StepsLeft = a - 1
	u = Fn2132(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+88))
	m.StepsLeft = a - 1
	Fn80(m, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[39]))
	if v != G {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2129(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn672(m, q, r, 0, t, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn671(m, h, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		i = 0
		q = g
		r = h
		s = i
		t = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = 1
	n = *(*int32)(unsafe.Add(b, _consts[6]))
	if n != 0 {
		goto j
	}
	o = 9
k:
	if n != 0 {
		goto l
	}
	p = 15
m:
	q = o
	r = l
	s = j
	t = p
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto c
n:
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
h:
	z = *(*int32)(unsafe.Add(b, _consts[35]))
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z != A {
		goto n
	}
	goto i
j:
	o = l
	goto k
l:
	p = 0
	goto m
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, e, f, b, h, i, j, k, v, l, n, w, o, x, y, z int32
	var A, p, q, r, g, s, t, B, d int32
	u = m.G0
	e = u - 16
	m.G0 = e
	f = -1
	if l2 != 4097 {
		d = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		d = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if i != 0 {
		goto c
	}
	j = 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(b+j)))
	if uint32(h) < uint32(k) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		d = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn4930(m, t)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = f
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return d
c:
	j = 76
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto f
	}
	o = h
g:
	x = *(*int32)(unsafe.Add(a, uint32(v+o<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	Fn2191(m, b, x, y&1, e+12)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 1
	p = 4095
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	r = Fn10596(m, q)
	a = m.M
	c = m.StepsLeft
	if uint32(p) <= uint32(r) {
		goto h
	}
	g = r
i:
	if g != 0 {
		goto j
	}
k:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[40]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(s)
	d = 4097
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l != 0 {
		goto l
	}
	n = b + 48
m:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	o = w
	goto g
l:
	n = l + h<<2
	goto m
b:
	m.StepsLeft = c
	return 0
h:
	g = p
	goto i
j:
	base.MemoryCopy(m, l1, q, g)
	goto k
}
func Fn2264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, n, b, e, o, p, q, r, s, f, t, j, u, v, g, k int32
	var w, h, x, l, y, d int32
	var z, A int64
	i = 0
	n = m.G0
	b = n - 144
	m.G0 = b
	if base.B2i32(l1 == i)|base.B2i32(l2 == i) != 0 {
		d = 2
		goto a
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	if o == e {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	if p == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	if q == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	f = base.B2i32(s != 0)
b:
	if f != 1 {
		goto e
	}
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t|32 != 118 {
		goto c
	}
	d = 1
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
e:
	d = 10
	goto a
c:
	j = b + 96
	base.MemoryFill(m, j, int32(0), int32(44))
	u = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(u)
	v = 12079
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(v)
	g = l2 - l1
	if 39 < uint32(g) {
		d = 1
		goto a
	}
	k = j | 3
	if g != 0 {
		goto f
	}
g:
	w = 93
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(w)
	m.StepsLeft = c - 1
	h = Fn2249(m, b+12, b+96, g+b+100)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if h != 0 {
		d = h
		goto a
	}
	if l0 != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	Fn2250(m, b+12)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	d = h
	goto a
f:
	base.MemoryCopy(m, k, l1, g)
	goto g
d:
	m.StepsLeft = c
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	goto i
}
func Fn2267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, h, f, p, q, r, s, t, g, u, j, d, v, w, c int32
	var x, y, z, k, A, l, n, B, C, D, E, e int32
	i = 0
	o = m.G0
	h = o - 96
	m.G0 = h
	if base.B2i32(l0 == i)|base.B2i32(l1 == i) != 0 {
		e = 2
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	if p == f {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	if q == 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	if s == 0 {
		g = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	g = base.B2i32(t != 0)
b:
	if g != 1 {
		goto f
	}
	if uint32(l1) <= uint32(l0) {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u|32 == 118 {
		goto d
	}
	e = 1
a:
	m.G0 = h + 96
	m.StepsLeft = b
	return e
f:
	e = 10
	goto a
d:
	j = 3
	d = l1 - l0
	if 4294967290 < uint32(d) {
		e = j
		goto a
	}
	v = 9406752
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, v, d+5)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if c == 0 {
		e = j
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(y)
	z = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	k = c + 3
	if d != 0 {
		goto g
	}
h:
	A = 93
	*(*uint16)(unsafe.Add(a, uint32(k+d))) = uint16(A)
	l = h + 12
	m.StepsLeft = b - 1
	n = Fn2249(m, l, c, c+d+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9406752, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		e = n
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, k, l0, d)
	goto h
i:
	m.StepsLeft = b - 1
	Fn2250(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, c, e, l, n, f, o, p, h, q, g, i, r, s, t int32
	var u, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= 127 {
		goto e
	}
	if c&-128 == 63360 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(q) < uint32(g+i) {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = u + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	d = j
	goto c
j:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto j
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(c)
	goto b
f:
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
	m.StepsLeft = b
	return 1
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, r+i, h, g)
	goto i
}
func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, u, e, f, v, d, g, h, q, r, s int32
	var t, w, i, j, x, y, c int32
	b = l3
	if uint32(b) <= 127 {
		goto d
	}
	n = 255
	if b == 58853 {
		c = n
		goto a
	}
	if b == 8364 {
		goto e
	}
	if 65510 < uint32(b) {
		d = 65535
		goto b
	}
	if uint32(b) <= 40891 {
		goto f
	}
	if uint32(b) < 57344 {
		d = 65535
		goto b
	}
	if b == 65510 {
		d = 65535
		goto b
	}
	e = 12411008
	f = -114688
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+b<<1)))))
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
	w = t - 127
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(w)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + q
	j = g - t*s
	if uint32(j&r) <= 62 {
		goto g
	}
	y = j + 65
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
h:
	c = 2
a:
	return base.I32_extend8_s(c)
d:
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b)
	c = k
	goto a
e:
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + o
	u = 128
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	c = o
	goto a
f:
	if uint32(b-164) < 942 {
		goto i
	}
	if uint32(b) <= 7742 {
		d = 65535
		goto b
	}
	e = 12344704
	f = -15486
	goto c
i:
	e = 12342816
	f = -328
	goto c
g:
	x = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	goto h
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, u, h, v, c, i, j, k, w, l, n, o, p, x, q int32
	var r, y, z, d, A, B, s, C, D, e, E, t, F int32
	f = 0
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto f
	}
	c = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 6 {
		goto g
	}
	j = 1
	if i == j {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn689(m, c, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto d
	}
	l = 9
	n = c
	o = j
	p = 5
h:
	m.StepsLeft = b - 1
	Fn672(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if t&65280 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto b
d:
	m.StepsLeft = b - 1
	A = m.T0[l4].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	Fn790(m, C, s, l2, l3, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn786(m, y, r, l2, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		d = q
		goto d
	}
	goto c
f:
	h = 1
	m.StepsLeft = b - 1
	Fn671(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = g
		n = f
		o = f
		p = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, L, w, x, l, i, n, o, y, z, p, A, B, C, D int32
	var E, F, N, G, q, r, H, e, s, I, O, f, t, g, J, P int32
	var d, Q, j, u, R, h, v, K, S int32
	m.StepsLeft = a - 1
	k = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if L != 0 {
		goto f
	}
	m.StepsLeft = a
	return
b:
	h = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	switch v - 10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto h
	default:
	}
	if v == 0 {
		goto c
	}
h:
	h = h + 1
	goto g
f:
	if k == 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if w == 0 {
		goto j
	}
	x = 1
	l = c + x
	i = l2
	n = k - x
	o = w
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 0
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(n == y)|(base.B2i32(o != z)|base.B2i32(z == y)) != 0 {
		C = i
		D = o
		goto l
	}
	p = 1
	A = i + p
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if B != 0 {
		l = l + p
		i = A
		n = n - p
		o = B
		goto k
	}
	C = A
	D = 0
l:
	E = C
	F = D
m:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	G = F - N
n:
	if G != 0 {
		goto b
	}
	q = c + k
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(r == 9)|base.B2i32(r == 32) != 0 {
		goto p
	}
	if r != 58 {
		goto b
	}
	H = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch s - 10 {
	case 0, 3:
		goto d
	case 1, 2:
		goto s
	default:
	}
	if s == 0 {
		goto d
	}
s:
	e = e + 1
	goto r
i:
	G = 0
	goto n
j:
	E = l2
	F = 0
	goto m
p:
	q = q + 1
	goto o
t:
	if t != 0 {
		d = c
		goto e
	}
	g = c
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(l1) {
		d = g
		goto e
	}
	J = g - 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	switch P - 10 {
	case 0, 3:
		g = J
		goto u
	default:
		d = g
	}
e:
	m.StepsLeft = a - 1
	Q = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	j = Q + 1
	u = 0
	R = base.B2i32(j == u)
	if R == u {
		goto v
	}
w:
	if j == u {
		c = d
		goto a
	}
	base.MemoryCopy(m, d, f, j)
	c = d
	goto a
x:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(t == 9)|base.B2i32(t == 32) != 0 {
		H = f
		goto q
	}
	goto t
y:
	I = base.B2i32(s == 13)
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e+I))))
	f = e + (I + base.B2i32(O == 10))
	goto x
d:
	goto y
v:
	base.MemoryCopy(m, l0+(d-l1), l0+(f-l1), j)
	goto w
z:
	c = h + (K + base.B2i32(S == 10))
	goto a
A:
	K = base.B2i32(v == 13)
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h+K))))
	goto z
c:
	goto A
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, h, i, b, j, f, s, t, e, u, v, d, w, x, k, l int32
	var y, z, g, n, o, p, q int32
	r = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	f = j << 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 1 {
		goto a
	}
	m.StepsLeft = c - 1
	e = Fn4983(m, b, 1, f, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v & -513
	g = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g
	p = n + 1
	q = n
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*uint8)(unsafe.Add(a, uint32(o+q)+16)) = uint8(r)
	m.StepsLeft = c
	return
d:
	o = b
	p = i
	q = h
	goto e
a:
	m.StepsLeft = c - 1
	d = Fn4978(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x + 1
	if k != 0 {
		goto f
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		g = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z - 1
	g = d
	goto c
b:
	m.StepsLeft = c
	return
f:
	l = 16
	base.MemoryCopy(m, d+l, b+l, k)
	goto g
}
func Fn2847(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, c, s, l, t, f, u, v, n, o, w, g, p, x, h int32
	var i, j, k, y, z, A, q, B, C, d, D, E, F, G, H, I int32
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	f = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, f, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto b
	}
	h = 4
	i = f
	j = n
	k = 9
c:
	m.StepsLeft = a - 1
	Fn672(m, k, j, 0, h, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	z = *(*int32)(unsafe.Add(b, uint32(g)+12))
	A = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	q = Fn2845(m, A, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn2839(m, g+16, z, q, C, -1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	G = Fn1306(m, d+16, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	goto d
e:
	l = 2
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = e
		i = e
		j = e
		k = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 7 {
		goto g
	}
	h = 6
	i = p
	j = 2
	k = 9
	goto c
f:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	g = v
	goto b
}
func Fn2906(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, h, i, j, u, k, l, n, o, v, d int32
	var w, x, y, z, e, A, B, C, D, p, E, q, F, G int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	i = l0 + 48
	j = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == j {
		goto e
	}
	k = 14
	l = j
	n = i
	o = 1
f:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	d = Fn2898(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	if A != 1140 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn770(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn728(m, l1, 8492306, 12, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	p = d + 8
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if E != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn728(m, l1, 8441718, 7, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		k = h
		l = f
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn678(m, 1, 8402572, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	F = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = F + 1
	goto i
}
func Fn2909(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, v, o, h, p, q, w, f, r, s, t, u, i, j, k int32
	var l, x, y, d, e, n, z, A, B, C, D, E int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto f
	}
	if g == 0 {
		d = c
		e = c
		goto a
	}
	o = l0 + 48
	h = 7
	p = 9
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q != h {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(o)))
	f = w
h:
	r = 2
	s = 0
	if g != r {
		d = s
		e = f
		goto a
	}
	t = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if u == 7 {
		goto i
	}
	if u == 1 {
		d = s
		e = f
		goto a
	}
	i = t
	j = p
	k = r
	l = h
c:
	m.StepsLeft = a - 1
	Fn672(m, j, k, 0, l, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	n = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	if d != 0 {
		goto l
	}
d:
	E = *(*int32)(unsafe.Add(b, uint32(n)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
e:
	m.StepsLeft = a
	return
i:
	y = *(*int32)(unsafe.Add(b, uint32(t)))
	d = y
	e = f
	goto a
f:
	m.StepsLeft = a - 1
	Fn671(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = c
		j = 1
		k = c
		l = c
		goto c
	}
b:
	m.StepsLeft = a
	return
g:
	if q == 1 {
		f = 0
		goto h
	}
	i = o
	j = p
	k = 1
	l = h
	goto c
j:
	m.StepsLeft = a - 1
	A = Fn2900(m, n, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto e
	}
	goto k
l:
	m.StepsLeft = a - 1
	C = Fn2903(m, n, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto e
	}
	goto d
	goto d
}
func Fn2936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, y, k, z, e, A, B, l, n, C, o, p, q, r, D int32
	var s, t, f, g, u, E, h, c, F, d, G, v, w, x, H, I int32
	var J, K, L int32
	_ = K
	i = 0
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != j {
		goto f
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	l = 1
	m.StepsLeft = b - 1
	n = Fn689(m, e, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		s = n
		goto c
	}
	o = e
	p = 9
	q = l
	r = 4
h:
	m.StepsLeft = b - 1
	Fn672(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	t = 12716208
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto k
	}
l:
	t = f + 32
	goto i
f:
	k = 1
	m.StepsLeft = b - 1
	Fn671(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	s = B
	goto c
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	c = Fn413(m, s, h, 512)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if v&65280 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&15 != 8 {
		goto n
	}
	x = 0
o:
	if x == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4651(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 11 {
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn3201(m, l1, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	goto m
j:
	h = 0
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u|base.B2i32(E != 1) != 0 {
		h = u
		goto e
	}
	goto l
n:
	x = w & 128
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	goto d
}
func Fn2939(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, cp, z, ax, cq, ay, cr, A, cs, az, aA, ct, aB, cu, B, aC int32
	var aD, cv, U, V, W, X, cw, Y, aE, aF, k, d, e, cx, i, aG int32
	var Z, aH, cy, aI, C, q, aJ, cz, aa, aK, aL, aM, D, cA, aN, aO int32
	var ab, aP, cB, aQ, E, r, aR, cC, ac, aS, aT, aU, F, cD, aV, aW int32
	var ad, aX, cE, aY, G, s, aZ, cF, ae, a0, a1, a2, H, cG, a3, a4 int32
	var af, a5, cH, a6, I, t, a7, cI, ag, a8, a9, ba, cJ, bb, cK, bc int32
	var h, j, l, ah, bd, be, bf, bg, ai, bh, bi, bj, aj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, J, K, ak, al int32
	var am, bz, bA, cL, o, p, u, an, bB, ao, bC, bD, bE, bF, bG, bH int32
	var f, cM, bI, cN, bJ, cO, bK, cP, bL, cQ, bM, cR, bN, cS, bO, cT int32
	var cU, bP, bQ, bR, g, bS, ap, bT, cV, bU, L, v, bV, cW, aq, bW int32
	var bX, bY, N, cX, bZ, b0, ar, b1, cY, b2, O, w, b3, cZ, as, b4 int32
	var b5, b6, P, c0, b7, b8, at, b9, c1, ca, Q, x, cb, c2, au, cc int32
	var cd, ce, R, c3, cf, cg, av, ch, c4, ci, S, y, cj, c5, aw, ck int32
	var cl, cm, c6, b, n, cn, co int32
	_, _, _, _, _, _, _, _ = cz, cC, cF, cI, cW, cZ, c2, c5
	T = 0
	cp = m.G0
	z = cp - 16
	m.G0 = z
	ax = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cq != ax {
		goto l
	}
	A = l0 + 48
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cs != 6 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB != 0 {
		B = aB
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, 12))
	Y = 0
	aE = cu
n:
	if aE != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	m.G0 = z + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	Fn672(m, U, W, 0, X, V)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto i
	}
	goto h
l:
	ay = 1
	m.StepsLeft = c - 1
	Fn671(m, ay, ay)
	a = m.M
	c = m.StepsLeft
	cr = m.ExcPending
	if cr == 0 {
		U = ax
		V = T
		W = T
		X = T
		goto d
	}
i:
	m.StepsLeft = c
	return
g:
	aC = 16
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = c - 1
	cv = Fn10596(m, B+aC)
	a = m.M
	c = m.StepsLeft
	if aD == cv {
		Y = B
		aE = aD
		goto n
	}
	U = 9
	V = A
	W = 1
	X = aC
	goto d
m:
	az = 1
	m.StepsLeft = c - 1
	aA = Fn689(m, A, az)
	a = m.M
	c = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto i
	}
	if aA != 0 {
		B = aA
		goto g
	}
	U = 9
	V = A
	W = az
	X = 16
	goto d
q:
	cn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	co = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(cn, int32(24))&co | base.I32_rotr(cn&co, int32(8))
	goto h
o:
	aF = 16
	k = Y + aF
	d = z + 12
	e = 0
	cx = m.G0
	i = cx - aF
	switch e {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 5
	n = -1
b:
	if n == 1 {
		goto q
	}
	goto p
a:
	n = b
	goto b
s:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bb == 58 {
		goto t
	}
	bc = k
u:
	h = 0
	j = bc
	l = -1
	ah = bb
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = 0
	if base.B2i32(ah&255 == 58)&base.B2i32(l < bd) == bd {
		goto w
	}
	aj = 1
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(aj)%32)))) = uint16(bk)
	bl = j + aj
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bm == bk {
		goto x
	}
	if h != 7 {
		bP = bl
		bQ = h
		bR = bm
		goto j
	}
y:
	n = 0
	goto b
r:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	Z = aG - 48
	if 9 < uint32(Z) {
		b = e
		goto a
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32(aH-48) {
		goto z
	}
	if aG == 48 {
		b = e
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	aI = 48
	C = cy - aI
	q = 10
	aJ = Z*q + aH - aI
	cz = base.B2i32(uint32(C) < uint32(q))
	if uint32(C) < uint32(q) {
		goto A
	}
	aa = aJ
B:
	if 255 < uint32(aa) {
		b = e
		goto a
	}
	if uint32(C) < uint32(q) {
		goto C
	}
	aK = 2
D:
	aL = aa
	aM = aK
E:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aL)
	D = k + aM
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cA != 46 {
		b = e
		goto a
	}
	aN = D + 1
	aO = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	ab = aO - 48
	if 9 < uint32(ab) {
		b = e
		goto a
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32(aP-48) {
		goto F
	}
	if aO == 48 {
		b = e
		goto a
	}
	cB = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aQ = 48
	E = cB - aQ
	r = 10
	aR = ab*r + aP - aQ
	cC = base.B2i32(uint32(E) < uint32(r))
	if uint32(E) < uint32(r) {
		goto G
	}
	ac = aR
H:
	if 255 < uint32(ac) {
		b = e
		goto a
	}
	if uint32(E) < uint32(r) {
		goto I
	}
	aS = 2
J:
	aT = ac
	aU = aS
K:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aT)
	F = aU + aN
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cD != 46 {
		b = e
		goto a
	}
	aV = F + 1
	aW = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	ad = aW - 48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if 9 < uint32(aX-48) {
		goto L
	}
	if aW == 48 {
		b = e
		goto a
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	aY = 48
	G = cE - aY
	s = 10
	aZ = ad*s + aX - aY
	cF = base.B2i32(uint32(G) < uint32(s))
	if uint32(G) < uint32(s) {
		goto M
	}
	ae = aZ
N:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(G) < uint32(s) {
		goto O
	}
	a0 = 2
P:
	a1 = ae
	a2 = a0
Q:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(a1)
	H = a2 + aV
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cG != 46 {
		b = e
		goto a
	}
	a3 = H + 1
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	af = a4 - 48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	if uint32(a5-48) <= 9 {
		goto R
	}
	a9 = 1
	ba = af
S:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ba)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a9+a3))))
	n = base.B2i32(cJ == 0)
	goto b
z:
	aL = Z
	aM = 1
	goto E
A:
	aa = C + aJ*q
	goto B
C:
	aK = 3
	goto D
F:
	aT = ab
	aU = 1
	goto K
G:
	ac = E + aR*r
	goto H
I:
	aS = 3
	goto J
L:
	a1 = ad
	a2 = 1
	goto Q
M:
	ae = G + aZ*s
	goto N
O:
	a0 = 3
	goto P
R:
	if a4 == 48 {
		b = e
		goto a
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	a6 = 48
	I = cH - a6
	t = 10
	a7 = af*t + a5 - a6
	cI = base.B2i32(uint32(I) < uint32(t))
	if uint32(I) < uint32(t) {
		goto T
	}
	ag = a7
U:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(I) < uint32(t) {
		goto V
	}
	a8 = 2
W:
	a9 = a8
	ba = ag
	goto S
T:
	ag = I + a7*t
	goto U
V:
	a8 = 3
	goto W
t:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cK == 58 {
		bc = Y + 17
		goto u
	}
	n = 0
	goto b
X:
	g = 0
	bS = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	ap = bS - 48
	if 9 < uint32(ap) {
		b = g
		goto a
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bT-48) {
		goto Y
	}
	if bS == 48 {
		b = g
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bU = 48
	L = cV - bU
	v = 10
	bV = ap*v + bT - bU
	cW = base.B2i32(uint32(L) < uint32(v))
	if uint32(L) < uint32(v) {
		goto Z
	}
	aq = bV
aa:
	if 255 < uint32(aq) {
		b = g
		goto a
	}
	if uint32(L) < uint32(v) {
		goto ab
	}
	bW = 2
ac:
	bX = aq
	bY = bW
ad:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bX)
	N = p + bY
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cX != 46 {
		b = g
		goto a
	}
	bZ = N + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	ar = b0 - 48
	if 9 < uint32(ar) {
		b = g
		goto a
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if 9 < uint32(b1-48) {
		goto ae
	}
	if b0 == 48 {
		b = g
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	b2 = 48
	O = cY - b2
	w = 10
	b3 = ar*w + b1 - b2
	cZ = base.B2i32(uint32(O) < uint32(w))
	if uint32(O) < uint32(w) {
		goto af
	}
	as = b3
ag:
	if 255 < uint32(as) {
		b = g
		goto a
	}
	if uint32(O) < uint32(w) {
		goto ah
	}
	b4 = 2
ai:
	b5 = as
	b6 = b4
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b5)
	P = b6 + bZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c0 != 46 {
		b = g
		goto a
	}
	b7 = P + 1
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	at = b8 - 48
	if 9 < uint32(at) {
		b = g
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if 9 < uint32(b9-48) {
		goto ak
	}
	if b8 == 48 {
		b = g
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	ca = 48
	Q = c1 - ca
	x = 10
	cb = at*x + b9 - ca
	c2 = base.B2i32(uint32(Q) < uint32(x))
	if uint32(Q) < uint32(x) {
		goto al
	}
	au = cb
am:
	if 255 < uint32(au) {
		b = g
		goto a
	}
	if uint32(Q) < uint32(x) {
		goto an
	}
	cc = 2
ao:
	cd = au
	ce = cc
ap:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(cd)
	R = ce + b7
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c3 != 46 {
		b = g
		goto a
	}
	cf = R + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	av = cg - 48
	if 9 < uint32(av) {
		b = g
		goto a
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	if uint32(ch-48) <= 9 {
		goto aq
	}
	cl = 1
	cm = av
ar:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cm)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cf))))
	b = base.B2i32(c6 == 0)
	goto a
j:
	h = h + 1
	j = bP
	l = bQ
	ah = bR
	goto v
as:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	bP = ak + 1
	bQ = l
	bR = cU
	goto j
e:
	if u < 0 {
		goto f
	}
	bB = 1
	ao = i + u<<(uint(bB)%32)
	bC = (o-u)<<(uint(bB)%32) + 2
	if bC != 0 {
		goto at
	}
au:
	if 6 < o {
		goto f
	}
	bD = 1
	bE = 7 - o
	if bE <= bD {
		goto av
	}
	bF = bE
aw:
	bG = bF << 1
	if bG == 0 {
		goto f
	}
	base.MemoryFill(m, ao, int32(0), bG)
f:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	f = 8
	cM = bH<<(uint(f)%32) | int32(uint32(bH)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cM)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cN = bI<<(uint(f)%32) | int32(uint32(bI)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cN)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cO = bJ<<(uint(f)%32) | int32(uint32(bJ)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cO)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cP = bK<<(uint(f)%32) | int32(uint32(bK)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cP)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cQ = bL<<(uint(f)%32) | int32(uint32(bL)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cQ)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cR = bM<<(uint(f)%32) | int32(uint32(bM)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cR)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cS = bN<<(uint(f)%32) | int32(uint32(bN)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cS)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cT = bO<<(uint(f)%32) | int32(uint32(bO)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(cT)
	if an == 0 {
		goto X
	}
	n = 1
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(J)
	ak = j + K
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al == 0 {
		goto ax
	}
	am = 0
	if h == 7 {
		b = am
		goto a
	}
	if al == 58 {
		goto as
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(al != 46) != 0 {
		b = am
		goto a
	}
	bz = 1
	bA = h + bz
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bA&7<<(uint(bz)%32)))) = uint16(cL)
	o = bA
	p = j
	u = l
	an = am
	goto e
k:
	bo = 4
	bp = bn + ai<<(uint(bo)%32)
	bq = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	br = bq - 48
	if 10 <= uint32(br) {
		goto ay
	}
	bt = br
az:
	bu = bp<<(uint(bo)%32) + bt
	bv = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bw = bv - 48
	if 10 <= uint32(bw) {
		goto aA
	}
	by = bw
aB:
	J = bu<<4 + by
	K = 4
	goto c
aC:
	bn = bj - 87
	goto k
w:
	be = base.I32_extend8_s(ah)
	bf = be - 48
	if 10 <= uint32(bf) {
		goto aD
	}
	ai = bf
aE:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bi = bh - 48
	if uint32(bi) < 10 {
		bn = bi
		goto k
	}
	bj = bh | 32
	if uint32(bj-97) <= 5 {
		goto aC
	}
	J = ai
	K = 1
	goto c
aD:
	bg = be | 32
	if 5 < uint32(bg-97) {
		goto y
	}
	ai = bg - 87
	goto aE
x:
	o = h
	p = bl
	u = h
	an = aj
	goto e
aF:
	J = bu
	K = 3
	goto c
aG:
	J = bp
	K = 2
	goto c
ay:
	bs = bq | 32
	if 5 < uint32(bs-97) {
		goto aG
	}
	bt = bs - 87
	goto az
aA:
	bx = bv | 32
	if 5 < uint32(bx-97) {
		goto aF
	}
	by = bx - 87
	goto aB
ax:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = j
		u = l
		an = 1
		goto e
	}
	n = 0
	goto b
at:
	base.MemoryCopy(m, ao-o<<1+14, ao, bC)
	goto au
av:
	bF = bD
	goto aw
Y:
	bX = ap
	bY = 1
	goto ad
Z:
	aq = L + bV*v
	goto aa
ab:
	bW = 3
	goto ac
ae:
	b5 = ar
	b6 = 1
	goto aj
af:
	as = O + b3*w
	goto ag
ah:
	b4 = 3
	goto ai
ak:
	cd = at
	ce = 1
	goto ap
al:
	au = Q + cb*x
	goto am
an:
	cc = 3
	goto ao
aq:
	if cg == 48 {
		b = g
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	ci = 48
	S = c4 - ci
	y = 10
	cj = av*y + ch - ci
	c5 = base.B2i32(uint32(S) < uint32(y))
	if uint32(S) < uint32(y) {
		goto aH
	}
	aw = cj
aI:
	if 255 < uint32(aw) {
		b = g
		goto a
	}
	if uint32(S) < uint32(y) {
		goto aJ
	}
	ck = 2
aK:
	cl = ck
	cm = aw
	goto ar
aH:
	aw = S + cj*y
	goto aI
aJ:
	ck = 3
	goto aK
}
func Fn2945(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, e, l, J, n, K, h, L, o, p, N, O, q, r, s, t int32
	var P, Q, g, R, S, f, T, U, b, V, u, W, X, Y, v, w int32
	var x int32
	var d, y, i, z, j, A, B, C, D, E, F, G, H, k int64
	I = m.G0
	e = I - 16
	m.G0 = e
	l = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != l {
		goto e
	}
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto f
	}
	p = 1
	m.StepsLeft = c - 1
	N = Fn696(m, h, e+12, p)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	q = p
	r = h
	s = 9
h:
	t = 0
	m.StepsLeft = c - 1
	Fn672(m, s, q, t, t, r)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(g)
	T = 0
	U = m.G0
	b = U - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(T)
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 999999999 < uint32(u) {
		w = 28
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	if y < 0 {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn10414(m, b, y, b+20)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = 0
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = i - z&1
	if W|base.B2i32(j^z != i)|base.B2i32(j < i) != 0 {
		k = -1
		goto d
	}
	A = -1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	C = B + base.I64_extend_i32_u(u)
	D = 0
	E = base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) + j
	F = D - E&1
	if F < D {
		goto k
	}
	G = C
l:
	if F^E != 0 {
		goto m
	}
	H = G
n:
	k = H
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	m.StepsLeft = c - 1
	X = Fn10433(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (X|Y)&65535 != 0 {
		goto o
	}
	v = 0
p:
	w = v
j:
	m.G0 = b + 112
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto q
	}
	x = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = Q
	goto c
e:
	n = 1
	m.StepsLeft = c - 1
	Fn671(m, n, n)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		q = 0
		r = 0
		s = l
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	g = o
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	m.StepsLeft = c - 1
	Fn679(m, 1, 8402418, e)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	G = A
	goto l
m:
	H = A
	goto n
o:
	v = 58
	goto p
q:
	x = g
	goto r
}
func Fn2946(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, d, n, L, o, N, h, O, p, q, P, Q, r, s, t, u int32
	var R, S, g, T, U, e, v, w, x, V, b, W, y, X, Y, Z int32
	var z, i int32
	var f, A, j, B, k, C, D, E, F, G, H, I, J, l int64
	K = m.G0
	d = K - 16
	m.G0 = d
	n = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != n {
		goto e
	}
	h = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 4 {
		goto f
	}
	q = 1
	m.StepsLeft = c - 1
	P = Fn696(m, h, d+12, q)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	r = q
	s = h
	t = 9
h:
	u = 0
	m.StepsLeft = c - 1
	Fn672(m, t, r, u, u, s)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	U = m.G0
	e = U - 16
	m.G0 = e
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = 1000000
	x = base.I32_div_u_s(g, w)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(x)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = (g - x*w) * 1000
	f = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(v)
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(y) {
		i = 28
		goto j
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	if A < 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn10414(m, b, A, b+20)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = 0
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = j - B&1
	if X|base.B2i32(k^B != j)|base.B2i32(k < j) != 0 {
		l = -1
		goto d
	}
	C = -1
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	E = D + base.I64_extend_i32_u(y)
	F = 0
	G = base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(D))) + k
	H = F - G&1
	if H < F {
		goto k
	}
	I = E
l:
	if H^G != 0 {
		goto m
	}
	J = I
n:
	l = J
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	m.StepsLeft = c - 1
	Y = Fn10433(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (Y|Z)&65535 != 0 {
		goto o
	}
	z = 0
p:
	i = z
j:
	m.G0 = b + 112
	if i != 0 {
		goto q
	}
r:
	m.G0 = e + 16
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = S
	goto c
e:
	o = 1
	m.StepsLeft = c - 1
	Fn671(m, o, o)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		r = 0
		s = 0
		t = n
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	g = p
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	m.StepsLeft = c - 1
	Fn679(m, 1, 8402418, d)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	I = C
	goto l
m:
	J = C
	goto n
o:
	z = 58
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[48])) = i
	goto r
}
func Fn2968(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, g, u, h, v, e, w, x, i, j, y, k, l, n int32
	var o, z, p, A, B, q, C, d, r, D, s, E int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, e, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		p = j
		goto c
	}
	k = e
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
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	A = Fn328(m, p, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8625854, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	s = D - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	if s != 0 {
		goto b
	}
	if r&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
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
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	p = x
	goto c
g:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn3042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, F, c, p, q, g, d, h, e, i, r, G, H, j, s, t int32
	var u, k, l, I, J, K, v, w, L, N, O, n, x, y, z, P int32
	var Q, A, B, C, R, S, T, U, D, E, V, o int32
	f = 0
	F = m.G0
	c = F - 272
	m.G0 = c
	p = 8682370
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if q != 0 {
		goto d
	}
	u = p
e:
	k = u
	l = 0
b:
	m.StepsLeft = a - 1
	I = Fn10497(m, l)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	K = Fn10497(m, J)
	b = m.M
	a = m.StepsLeft
	if I-K != 0 {
		goto f
	}
	v = 7
g:
	w = l1 + v
	m.StepsLeft = a - 1
	L = Fn1424(m, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		o = f
		goto c
	}
	O = m.G0
	n = O - 16
	m.G0 = n
	m.StepsLeft = a - 1
	x = Fn10440(m, w, n+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	y = -1
	if x == y {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	P = Fn10596(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Q = m.Wasi_snapshot_preview1.Path_remove_directory(m, x, z, P)
	b = m.M
	a = m.StepsLeft
	A = Q & 65535
	if A != 0 {
		goto i
	}
	B = 0
j:
	C = B
k:
	m.G0 = n + 16
	if C < 0 {
		goto l
	}
	D = 1
	E = 0
	m.StepsLeft = a - 1
	Fn2994(m, D, E, E)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = D
c:
	m.G0 = c + 272
	m.StepsLeft = a
	return o
d:
	g = l1 + 1
	d = p
	h = 6
	e = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = 0
	if base.B2i32(i == r)|base.B2i32(h == r) != 0 {
		k = d
		l = e
		goto b
	}
	if e != i {
		goto n
	}
o:
	j = 1
	s = d + j
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if t != 0 {
		g = g + j
		d = s
		h = h - j
		e = t
		goto m
	}
	u = s
	goto e
n:
	m.StepsLeft = a - 1
	G = Fn10497(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	H = Fn10497(m, i)
	b = m.M
	a = m.StepsLeft
	if G != H {
		k = d
		l = e
		goto b
	}
	goto o
f:
	v = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, _consts[48])) = 44
	C = y
	goto k
i:
	*(*int32)(unsafe.Add(b, _consts[48])) = A
	B = -1
	goto j
l:
	R = *(*int32)(unsafe.Add(b, _consts[48]))
	m.StepsLeft = a - 1
	S = Fn824(m, R, c+16, 256)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = S
	m.StepsLeft = a - 1
	Fn3057(m, l0, l3, l2, 2, 1, 27, 8461360, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = f
	goto c
}
func Fn3050(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, c, n, o, p, h, i, f, g, j, q, k, e, r, s int32
	_, _ = o, r
	l = m.G0
	d = l - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1000 <= uint32(c) {
		goto a
	}
	if uint32(c) <= 7 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	i = c - 8
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(f) <= uint32(i) {
		goto c
	}
	k = h
d:
	e = k + i*12
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = e
	r = 12712332
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = s + 1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8494204, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 12712340
		p = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = p + 1
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	e = c*12 + 12712352
	goto e
c:
	if f != 0 {
		goto h
	}
	g = 8
i:
	m.StepsLeft = b - 1
	j = Fn4979(m, h, g*12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = g
	*(*int32)(unsafe.Add(a, _consts[54])) = j
	k = j
	goto d
h:
	g = f << 1
	goto i
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var z, a6, ar, as, t, a7, at, c, l, e, A, a8, au, B, V, C int32
	var a9, av, D, W, E, ba, X, F, Y, G, bb, aw, ax, g, h, u int32
	var ay, bc, H, Z, bd, az, aA, aB, aC, aa, aD, ab, n, o, I, aE int32
	var be, aF, aG, aH, aI, ac, aJ, ad, aK, aL, bf, d, p, f, J, bg int32
	var aM, K, ae, L, bh, aN, N, af, O, bi, ag, P, ah, Q, bj, aO int32
	var aP, i, j, v, aQ, bk, R, ai, bl, aR, aS, aT, aU, aj, aV, ak int32
	var q, r, S, aW, bm, aX, aY, s, bn, al, am, an, aZ, a0, a1, ao int32
	var a2, ap, bo, w, T, U, aq, bp, a3, a4, k, x, bq, br, bs, bt int32
	var a5, y int32
	z = 0
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	as = a6 - ar
	if uint32(as) < uint32(l1) {
		goto l
	}
	t = l1
m:
	if uint32(t) <= uint32(l2) {
		y = z
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	at = a7 + ar
	c = at + l2
	if l4 == 1 {
		goto n
	}
	aI = t - l2
	if uint32(aI) < uint32(l4) {
		y = z
		goto a
	}
	ac = t + at
	if base.B2i32(1023 < uint32(aI))&base.B2i32(9 <= uint32(l4)) == 0 {
		goto o
	}
	bo = m.G0
	w = bo - 1024
	m.G0 = w
	if uint32(ac-c) <= uint32(l4-1) {
		goto f
	}
	T = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 1024 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(T+w))) = l4 + 1
	T = T + 4
	goto p
a:
	m.StepsLeft = a
	return y
l:
	t = as
	goto m
n:
	l = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	e = t - l2
	A = 0
	if base.B2i32(c&3 == A)|base.B2i32(e == A) == A {
		goto r
	}
	g = c
	h = e
	u = base.B2i32(e != A)
d:
	if u == 0 {
		goto g
	}
	ay = l & 255
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bc)|base.B2i32(uint32(h) < 4) == 0 {
		goto s
	}
	aD = g
	ab = h
t:
	if ab == 0 {
		goto g
	}
	n = aD
	o = ab
b:
	I = n
	aE = o
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if l&255 == be {
		goto v
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		I = I + aF
		aE = aG
		goto u
	}
g:
	aH = 0
w:
	m.StepsLeft = a
	return aH
r:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == l&255 {
		goto x
	}
	au = 1
	B = e - au
	V = 0
	C = c + au
	if base.B2i32(C&3 == V)|base.B2i32(B == V) != 0 {
		g = C
		h = B
		u = base.B2i32(B != V)
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a9 == l&255 {
		n = C
		o = B
		goto b
	}
	av = 2
	D = e - av
	W = 0
	E = c + av
	if base.B2i32(E&3 == W)|base.B2i32(D == W) != 0 {
		g = E
		h = D
		u = base.B2i32(D != W)
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ba == l&255 {
		n = E
		o = D
		goto b
	}
	X = 3
	F = e - X
	Y = 0
	G = c + X
	if base.B2i32(G&X == Y)|base.B2i32(F == Y) != 0 {
		g = G
		h = F
		u = base.B2i32(F != Y)
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == l&255 {
		n = G
		o = F
		goto b
	}
	aw = 4
	ax = e - aw
	g = c + aw
	h = ax
	u = base.B2i32(ax != 0)
	goto d
x:
	n = c
	o = e
	goto b
s:
	H = g
	Z = h
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = *(*int32)(unsafe.Add(b, uint32(H)))
	az = bd ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		n = H
		o = Z
		goto b
	}
	aB = 4
	aC = H + aB
	aa = Z - aB
	if 3 < uint32(aa) {
		H = aC
		Z = aa
		goto y
	}
	aD = aC
	ab = aa
	goto t
v:
	aH = I
	goto w
o:
	aJ = l4 - 2
	ad = 1
	aK = ac - l4
	aL = l4 - ad
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l3+aL))))
	d = c
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aK) < uint32(d) {
		y = z
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	f = aK + ad - d
	J = 0
	if base.B2i32(d&3 == J)|base.B2i32(f == J) == J {
		goto A
	}
	i = d
	j = f
	v = base.B2i32(f != J)
e:
	if v == 0 {
		goto h
	}
	aQ = p & 255
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aQ == bk)|base.B2i32(uint32(j) < 4) == 0 {
		goto B
	}
	aV = i
	ak = j
C:
	if ak == 0 {
		goto h
	}
	q = aV
	r = ak
c:
	S = q
	aW = r
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if p&255 == bm {
		goto E
	}
	aX = 1
	aY = aW - aX
	if aY != 0 {
		S = S + aX
		aW = aY
		goto D
	}
h:
	s = 0
F:
	if s == 0 {
		y = z
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(s+aL))))
	if bf != bn {
		goto i
	}
	al = 0
	if aJ == al {
		ap = al
		goto j
	}
	am = l3 + ad
	an = s + 1
	aZ = aJ
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if a0 == a1 {
		goto H
	}
	ap = a0 - a1
j:
	if ap != 0 {
		goto i
	}
	m.StepsLeft = a
	return s
A:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bg == p&255 {
		goto I
	}
	aM = 1
	K = f - aM
	ae = 0
	L = d + aM
	if base.B2i32(L&3 == ae)|base.B2i32(K == ae) != 0 {
		i = L
		j = K
		v = base.B2i32(K != ae)
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bh == p&255 {
		q = L
		r = K
		goto c
	}
	aN = 2
	N = f - aN
	af = 0
	O = d + aN
	if base.B2i32(O&3 == af)|base.B2i32(N == af) != 0 {
		i = O
		j = N
		v = base.B2i32(N != af)
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bi == p&255 {
		q = O
		r = N
		goto c
	}
	ag = 3
	P = f - ag
	ah = 0
	Q = d + ag
	if base.B2i32(Q&ag == ah)|base.B2i32(P == ah) != 0 {
		i = Q
		j = P
		v = base.B2i32(P != ah)
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bj == p&255 {
		q = Q
		r = P
		goto c
	}
	aO = 4
	aP = f - aO
	i = d + aO
	j = aP
	v = base.B2i32(aP != 0)
	goto e
I:
	q = d
	r = f
	goto c
B:
	R = i
	ai = j
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = *(*int32)(unsafe.Add(b, uint32(R)))
	aR = bl ^ aQ*16843009
	aS = -2139062144
	if (16843008-aR|aR)&aS != aS {
		q = R
		r = ai
		goto c
	}
	aT = 4
	aU = R + aT
	aj = ai - aT
	if 3 < uint32(aj) {
		R = aU
		ai = aj
		goto J
	}
	aV = aU
	ak = aj
	goto C
E:
	s = S
	goto F
i:
	d = s + 1
	goto z
H:
	ao = 1
	a2 = aZ - ao
	if a2 != 0 {
		am = am + ao
		an = an + ao
		aZ = a2
		goto G
	}
	ap = al
	goto j
K:
	y = a5
	goto a
k:
	m.G0 = w + 1024
	goto K
f:
	a5 = 0
	goto k
q:
	U = l4
	aq = l3
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U != 0 {
		goto M
	}
	a4 = ac - l4
	k = c
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a4) < uint32(k) {
		goto f
	}
	x = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l4 == x {
		a5 = k
		goto k
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l3+x))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(k+x))))
	if bq == br {
		x = x + 1
		goto O
	}
	if k == a4 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(k+l4))))
	bt = *(*int32)(unsafe.Add(b, uint32(w+bs<<2)))
	k = k + bt
	goto N
M:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	*(*int32)(unsafe.Add(b, uint32(w+bp<<2))) = U
	a3 = 1
	U = U - a3
	aq = aq + a3
	goto L
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, d, k, c, l, n, o, h, i, p, q, e, r, s, t int32
	var u, v, w, x, y, f int32
	g = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == g {
		f = g
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	m.StepsLeft = b - 1
	c = Fn3155(m, l0, d+12, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, q, 8477598, l1&-9, 0, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	if l1&8 == 0 {
		goto c
	}
	if c != 0 {
		goto h
	}
c:
	if c != 0 {
		goto i
	}
d:
	f = e
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn3054(m, 8611321, l2, l1, 21, 8392308, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = g
	goto b
f:
	i = 0
	m.StepsLeft = b - 1
	Fn3057(m, c, l2, l1, 2, 1, 40, 8581180, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = i
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	s = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = s | 66
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	Fn3062(m, u, l2, 8392308)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	Fn3063(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, e, n, f, o, p, q, r, g, s, t, h, u, v int32
	var d, i, w, j, x int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = c - 1
	Fn3228(m, l0, l1, l3, b+44, b+40)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	m.StepsLeft = c - 1
	Fn678(m, l2, 8604013, b+16)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4930(m, d)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c - 1
	Fn678(m, l2, 8499493, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
	goto d
e:
	m.StepsLeft = c - 1
	Fn10608(m, d)
	a = m.M
	c = m.StepsLeft
	goto c
}
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, i, t, c, j, e, k, l, u, n, g, v, w int32
	var x, y, o, f, h, z, A, B, p, C, D, E int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = i
	j = i
i:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 10 {
		goto j
	}
	n = l0
	g = k
k:
	switch g {
	case 0:
		o = 8510066
		goto d
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	f = y
b:
	if uint32(e-132) < 4 {
		h = 8457090
		goto e
	}
	switch e - 85 {
	case 0, 3:
		goto f
	case 1, 2:
		goto g
	default:
	}
	if e == 94 {
		goto f
	}
	if e != 32 {
		goto g
	}
f:
	h = 8457051
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4470(m, 0, h, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if D != 0 {
		goto o
	}
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	j = s
	goto i
a:
	m.StepsLeft = b
	return
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	g = u
	goto k
d:
	f = o
	goto b
m:
	o = 8535465
	goto d
l:
	f = 8542427
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = x + 16
	goto b
g:
	h = 8457142
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+E)+8)) = 1
	goto p
}
func Fn3525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, q, r, f, l, c, n, s, g, o, t, u, d, v, w int32
	var x, y, e, z, h, A, B, i, p, C, D int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 0 {
		goto d
	}
	f = k
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 10 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + 8
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t == 0 {
		d = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn3520(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = o
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + B
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if p&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
d:
	m.StepsLeft = b - 1
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 12715888
		goto e
	}
b:
	m.StepsLeft = b
	return 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[56])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto g
f:
	if n != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3270(m, l, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
	goto a
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, d, C, D, E, F, G, H, I, J, c, k, r, K, s int32
	var l, t, h, i, L, u, N, O, v, n, w, o, p, P, Q, e int32
	var R, S, T, x, U, y, V, z, A, j, W, X, q, Y, Z, f int32
	B = m.G0
	g = B - 16
	m.G0 = g
	d = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 6:
		goto n
	}
	m.StepsLeft = b - 1
	G = Fn3266(m, l0, d, g+8, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	switch G - 4 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	f = 0
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = y + (V|e)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == -1 {
		goto s
	}
	j = A + y
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == W {
		goto t
	}
e:
	z = j + 12
	goto r
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k+(r|K)<<2)))
	if s == -1 {
		goto g
	}
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == c {
		o = l
		goto h
	}
	h = l
	i = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(L != r) != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != N {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn10583(m, i+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		o = h
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == -1 {
		goto g
	}
	n = v + k
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != c {
		h = n
		i = w
		goto u
	}
	o = n
h:
	p = o
v:
	if p != 0 {
		f = p
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn3255(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = P
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	d = F + 8
	goto k
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	c = E
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto d
o:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = J
	goto d
p:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = I
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	p = 0
	goto v
c:
	m.StepsLeft = b - 1
	Y = Fn3253(m, l0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = Y
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(S) <= uint32(e) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = T + e<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U == 0 {
		goto c
	}
	f = x
	goto a
w:
	if q != 0 {
		f = q
		goto a
	}
	goto c
j:
	goto w
s:
	q = 0
	goto j
t:
	X = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if X == 0 {
		q = j
		goto j
	}
	goto e
	goto e
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, h, t, u, d, v, w, i, x, y, e, z, j int32
	var A, k, B, C, D, f, E, l, F, n, G, H, I, g, J, o int32
	var K, p, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto e
	}
	h = c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 12 {
		goto g
	}
	i = d
h:
	m.StepsLeft = b - 1
	Fn3564(m, h, l0+t, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if E == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if J == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 56
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = w
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, d, w, h, x int32
	var y, i, l, z, A, j, B, n, C, o, D, E, F int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 12 {
		goto e
	}
	c = e
f:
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
	Fn4352(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
	goto f
a:
	m.StepsLeft = b - 1
	Fn4719(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = g
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, d, w, h, x int32
	var y, i, l, z, A, j, B, n, C, o, D, E, F int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 12 {
		goto e
	}
	c = e
f:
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
	Fn4352(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
	goto f
a:
	m.StepsLeft = b - 1
	Fn4721(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = g
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, q, r, E, d, h, s, F, t, i, u, f, g, G int32
	var v, H, I, w, j, x, k, y, e, J, l, K, L, z, N, O int32
	var P, A, Q, n, R, o, S, T, c, B, U int32
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(C+D)))
	if q == p {
		goto f
	}
	A = q
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, _consts[57]))
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(R-o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = o + n
	c = o
	B = p
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
f:
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(h+(s|F)<<2)))
	if t == -1 {
		goto a
	}
	i = t + h
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == d {
		k = i
		goto b
	}
	f = i
	g = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(G != s) != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != H {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn10583(m, g+16, d+16, v)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		k = f
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto a
	}
	j = w + h
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if x != d {
		f = j
		g = x
		goto j
	}
	k = j
b:
	y = k
k:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if l&1 != 0 {
		goto l
	}
	z = l
m:
	if z != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3282(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(O+P))) = e
	A = e
	goto g
a:
	y = 0
	goto k
l:
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	L = *(*int32)(unsafe.Add(a, uint32(K+l)))
	z = L
	goto m
e:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	S = Fn3225(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	c = S
	B = 262144
	goto i
}
func Fn3662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, e, n, o, g, p, q, r, i, j, s, h, k, t int32
	var f, u, v, w int32
	var x int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto e
	}
	if c == 0 {
		goto a
	}
	if e&65280 == 0 {
		f = d
		goto c
	}
	if e&255 != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if s == 0 {
		f = j
		goto c
	}
	h = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	f = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = x
a:
	m.StepsLeft = b - 1
	v = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return v
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if o&4097 != 0 {
		h = d
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&-1008 == 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, g, h, s, c, i, j, t, u, d, v, w, k int32
	var l, x, f, y, n, z, o, A, B int32
	var C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + r
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 12 {
		goto c
	}
	c = e
	i = g
d:
	if i&255 == 10 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = d
f:
	l = p + q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	c = h
	i = s
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, n, o, p, f, q, r, s, c, g, d, t, u, h int32
	var v, w, i, j int32
	var x int64
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	f = Fn3289(m, l0+4, n, e+12, o+p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g != 10 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	j = l1 + 28
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = r
	goto e
c:
	if g == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	i = d
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto g
}
func Fn3743(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, g, h, q, r, d, s, i, j, k, t, u, v, f, w int32
	var c, l, n, x, y, z, A, B, o, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q == 0 {
		goto e
	}
	d = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch s - 8 {
	case 0:
		k = e
		goto c
	default:
	case 2:
		goto g
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
e:
	m.StepsLeft = b - 1
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = 12715888
		goto f
	}
b:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, n, l, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	f = Fn4668(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	c = f
	l = f
	goto d
i:
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 6 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	l = u
	goto d
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if j != 8 {
		goto i
	}
	k = i + 8
	goto c
}
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, c, p, q, r, s, t, u, v, w, x, y, z, A int32
	var f, i, j, B, k, g, C, D, E, F, h, G, H, I, J, K int32
	var d, L, N, O, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p {
	case 0:
		goto f
	default:
		f = c
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 10:
		goto j
	}
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 10 {
		goto l
	}
	k = f
	g = i
m:
	if g == 0 {
		goto n
	}
	if g == 8 {
		goto o
	}
	m.StepsLeft = b - 1
	F = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	h = F
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8557714, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = O
p:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
b:
	if d == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = N + 28
	goto p
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = Fn4016(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto b
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if A != 0 {
		goto d
	}
	f = 12715888
	goto k
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = Fn4014(m, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = Fn4017(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = s
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	g = B
	goto m
n:
	h = 8510066
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = E + 16
	goto c
}
func Fn4022(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, n, e, G, i, h, f, H, I, o, J, K, p, j int32
	var q, L, r, g, s, t, u, v, w, x, y, z, A, N, O, B int32
	var k, C, D, l, P, Q, E, R int32
	var S int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(e) {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if O&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
a:
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(e) < uint32(B) {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto f
	}
	E = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return R | 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if H&1 == 0 {
		goto h
	}
i:
	o = i << 4
	J = *(*int32)(unsafe.Add(a, uint32(h)+44))
	K = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = J + K
	if f == p {
		goto j
	}
	g = b + o
	s = 0
	t = f - i
k:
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
	z = s | x
	A = t + 1
	if A != 0 {
		g = g - 16
		s = z
		t = A
		goto k
	}
	if z&65280 == 0 {
		goto b
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N | 524288
b:
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + f*28
	goto i
j:
	j = b + o + 41
	q = f - i
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 0 {
		goto l
	}
	r = q + 1
	if r != 0 {
		j = j - 16
		q = r
		goto m
	}
	goto b
d:
	k = e<<4 + b + 56
	C = e - B
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	D = C + 1
	if D != 0 {
		k = k + 16
		C = D
		goto n
	}
	goto e
f:
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	E = Q
	goto g
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, G, n, e, H, i, h, f, I, J, o, K, L, p int32
	var j, q, N, r, g, s, t, u, v, w, x, y, z, A, O, P int32
	var B, k, C, D, l, Q, R, E, S int32
	var T int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(H) < uint32(e) {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if P&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
a:
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(e) < uint32(B) {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto f
	}
	E = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return S | 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if I&1 == 0 {
		goto h
	}
i:
	o = i << 4
	K = *(*int32)(unsafe.Add(a, uint32(h)+44))
	L = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = K + L
	if f == p {
		goto j
	}
	g = b + o
	s = 0
	t = f - i
k:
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
	T = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = T
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = s | x
	A = t + 1
	if A != 0 {
		g = g - 16
		s = z
		t = A
		goto k
	}
	if z&65280 == 0 {
		goto b
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O | 524288
b:
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J + f*28
	goto i
j:
	j = b + o + 41
	q = f - i
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N != 0 {
		goto l
	}
	r = q + 1
	if r != 0 {
		j = j - 16
		q = r
		goto m
	}
	goto b
d:
	k = e<<4 + b + 56
	C = e - B
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	D = C + 1
	if D != 0 {
		k = k + 16
		C = D
		goto n
	}
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	E = R
	goto g
}
func Fn4035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, i, j, q, k, d, l, r, s, e, t, u, f, v int32
	var w, x, y, z, A, g, B, n, o, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 8 {
	case 0:
		k = c
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3488(m, c, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
f:
	m.StepsLeft = b - 1
	Fn4029(m, d, l, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto h
	}
	o = 0
i:
	m.StepsLeft = b - 1
	Fn3602(m, f, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l, 2, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 15 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 1
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if q != 8 {
		goto c
	}
	k = j + 8
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if B&33554431 != 0 {
		goto j
	}
	n = 0
k:
	o = n
	goto i
j:
	n = g
	goto k
}
func Fn4045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, i, j, q, k, d, l, r, s, e, t, u, f, v int32
	var w, x, y, z, g, A, n, o, B, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 8 {
	case 0:
		k = c
		goto d
	case 1:
		goto b
	case 2:
		goto e
	default:
	}
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn3488(m, c, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
f:
	m.StepsLeft = b - 1
	Fn4039(m, d, l, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto h
	}
	o = 0
i:
	m.StepsLeft = b - 1
	Fn3604(m, f, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l, 2, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 15 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 1
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if q != 8 {
		goto b
	}
	k = j + 8
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if A&33554431 != 0 {
		goto j
	}
	n = 0
k:
	o = n
	goto i
j:
	n = g
	goto k
}
func Fn4096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, j, k, l, y, z, h, e, n, A, o, c, p, q, B int32
	var r, i, C, D, E, F, s, f, G, H, I, t, J, u, K, L int32
	var g, N, O, v, P, w int32
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l == 0 {
		goto d
	}
	h = l
	e = k
e:
	switch h - 8 {
	case 0:
		t = e
		goto b
	default:
		o = h
		c = e
	case 2:
		goto f
	}
g:
	if o == 8 {
		t = c
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 10 {
		goto h
	}
	r = c
	i = p
i:
	switch i {
	case 0:
		s = 8510066
		goto c
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	F = Fn667(m, i)
	a = m.M
	b = m.StepsLeft
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4472(m, 8457024, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = I
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b - 1
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
		h = z
		e = 12715888
		goto e
	}
m:
	m.StepsLeft = b
	return 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + J
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	g = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	v = 262
p:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = P + 28
	goto n
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = A
	c = n + 8
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	i = B
	goto i
c:
	f = s
	goto a
k:
	s = 8535465
	goto c
j:
	f = 8542427
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = E + 16
	goto a
o:
	v = 6
	goto p
}
func Fn4130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, j, k, d, l, n, o, f, p, q, r, g, s int32
	var t, u, v int32
	var w int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if h&2 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 7 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8450502, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t&6 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8465011, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto h
}
func Fn4153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, g, t, u, v, h, w, i, j, x, k, c, l, n int32
	var o, y, f, p, z, d, A, q, B, C int32
	var D int64
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = s & -4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if t != 1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch u {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
a:
	m.StepsLeft = b - 1
	j = Fn3268(m, e+12, g, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if j != 0 {
		goto f
	}
	k = 12715888
g:
	c = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&65280 == 0 {
		d = c
		goto c
	}
	if l&255 == 10 {
		goto i
	}
	f = c
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	d = f
c:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(q))) = D
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return C + 28
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(w+g+4)))
	if i != 0 {
		c = i
		goto h
	}
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 1
	if uint32(h) < uint32(v&15-h) {
		goto a
	}
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	k = j
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = n + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if y == 0 {
		d = o
		goto c
	}
	f = o
	goto j
}
func Fn4368(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, g, o, p, h, q, r, e, s, f int32
	var t int32
	_, _ = q, r
	c = *(*int32)(unsafe.Add(a, _consts[62]))
	if c == -1 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if i&2 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[65]))
	k = *(*int32)(unsafe.Add(a, uint32(j+c<<2)))
	*(*int32)(unsafe.Add(a, _consts[62])) = k >> 1
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	t = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = l0
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if d != l {
		*(*int32)(unsafe.Add(a, _consts[63])) = d + 1
		f = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	o = Fn4979(m, n, g<<3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = 1
		*(*int32)(unsafe.Add(a, _consts[64])) = g << (uint(h) % 32)
		q = 12716508
		*(*int32)(unsafe.Add(a, _consts[65])) = o
		r = 12716512
		e = *(*int32)(unsafe.Add(a, _consts[63]))
		*(*int32)(unsafe.Add(a, _consts[63])) = e + h
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		s = *(*int32)(unsafe.Add(a, _consts[65]))
		*(*int32)(unsafe.Add(a, uint32(s+e<<2))) = l0
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn4371(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, f, l, g, n, o, p, q, d, r, h, s, t, u, v int32
	var e, w, i, x, y, z, A int32
	var j int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if k&4 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn708(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
d:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, g, h, i, j, p, e, k, q, d, r, s, t, l int32
	var u, v, w, x, n, y, z, A, B, C int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+248))
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4413(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if l1 != 0 {
		goto f
	}
	l = 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn3206(m, v, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&65280 == 0 {
		d = l1
		goto c
	}
	if h&255 == 10 {
		goto i
	}
	e = l1
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	d = e
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = t
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if p == 0 {
		d = j
		goto c
	}
	e = j
	goto j
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4419(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, g, h, i, j, k, q, e, l, r, d, s, t, u, v int32
	var n, w, x, f, y, z, o, A, B, C, D, E int32
	p = m.G0
	c = p - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+248))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4413(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&65280 == 0 {
		d = l1
		goto c
	}
	if i&255 == 10 {
		goto f
	}
	e = l1
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	d = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = 0
	m.StepsLeft = b - 1
	Fn3205(m, w, l0, x, f, n, c, f, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if q == 0 {
		d = k
		goto c
	}
	e = k
	goto g
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4433(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, k, l, n, h, i, o, A, p, B, q, e, C, r, s int32
	var t, g, f, u, D, v, E, F, d, w, x, j, G, y, H, I int32
	var J, K int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	if l == 0 {
		goto e
	}
	q = k
	e = l
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == e {
		goto a
	}
	if q&4 == 0 {
		goto g
	}
h:
	F = m.G0
	d = F - 32
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&4 != 0 {
		goto i
	}
	x = 8581714
j:
	if w&1 != 0 {
		goto k
	}
	j = x
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8549604, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto n
	}
o:
	m.G0 = d + 32
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K | 256
	goto d
e:
	n = 12716208
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto r
	}
s:
	n = h + 32
	goto p
t:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = B
	e = p
	goto f
b:
	goto t
q:
	p = 0
	goto b
r:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o|base.B2i32(A != 1) != 0 {
		p = o
		goto b
	}
	goto s
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto u
	}
	s = c
v:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = t
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto x
	}
	if e != g {
		goto y
	}
	v = 1
z:
	if v != 0 {
		goto a
	}
	goto h
u:
	s = r
	goto v
y:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = E
	goto w
x:
	f = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	if base.B2i32(f == u)|base.B2i32(t == f) != 0 {
		v = base.B2i32(f != u)
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = D
	goto A
i:
	x = 8540116
	goto j
k:
	j = 8606182
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8625139, d+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto o
	}
n:
	m.StepsLeft = b
	return 0
}
func Fn4441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, d, c, v, w, x, y, f, g, h, o, p, z, q, i, j int32
	var e, k, r, A, s, t, l, n int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if u != 0 {
		d = -1073741696
	} else {
		d = -2147483520
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == 0 {
		n = d | 536870912
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if w&4 != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(c)+20))
			y = *(*int32)(unsafe.Add(a, uint32(c)+16))
			f = x << 4
			g = y
			h = d | 2097152
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if f == 0 {
					n = h
					break
				}
				o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
				if o != 0 {
					p = int32(1024) << (uint(o) % 32)
				} else {
					p = 0
				}
				f = f - 16
				g = g + 16
				h = h | p
				continue
				break
			}
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(c)+20))
			q = *(*int32)(unsafe.Add(a, uint32(c)+16))
			i = z * 24
			j = q
			e = d
			k = q + 20
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if i == 0 {
					n = e
					break
				}
				r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
				if r != 0 {
					A = *(*int32)(unsafe.Add(a, uint32(k)))
					if A != 0 {
						s = 8388608
					} else {
						s = 4194304
					}
					t = int32(int64(int32(1024)<<(uint(r)%32))|int64(s)) | e
				} else {
					t = e
				}
				l = 24
				i = i - l
				j = j + l
				e = t
				k = k + l
				continue
				break
			}
		}
	}
	m.StepsLeft = b
	return n
}
func Fn4511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, f, p, g, h, q, r, s, t, i, j, k, l, u int32
	var v, w, x, e, y, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = d << 1
	if 33554432 <= uint32(d) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = g << 2
	j = t<<4 - i
	k = d<<5 | 8
	l = h + i
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn4980(m, l, k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
b:
	if e != 0 {
		goto f
	}
g:
	n = -1
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e - y<<2
	n = 0
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4925(m, l1, 8688086, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	r = Fn4985(m, h+g<<2, d<<5|8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto b
e:
	m.StepsLeft = b - 1
	u = Fn4994(m, l, k, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto b
}
func Fn4531(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, o, c, j, k, p, q, e, f, l, r, s, t, u, n int32
	var d, g, v int32
	h = *(*int32)(unsafe.Add(a, _consts[68]))
	i = h + l0*12
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = o
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if l0 != c {
			j = c * 12
			k = h + j
			p = *(*int32)(unsafe.Add(a, uint32(k)+8))
			*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
			q = *(*int32)(unsafe.Add(a, _consts[68]))
			e = q + j
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 4294967293 < uint32(f-1) {
			} else {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
				if l == 255 {
				} else {
					r = l - 1
					*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(r)
				}
			}
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			s = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if c != s {
				m.StepsLeft = b - 1
				Fn4531(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			t = *(*int32)(unsafe.Add(a, _consts[69]))
			if t-1 == c {
				u = *(*int32)(unsafe.Add(a, _consts[68]))
				n = 12
				d = c
				g = u + c*n - n
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if d == 0 {
						break
					}
					v = *(*int32)(unsafe.Add(a, uint32(g)))
					if v != 0 {
						break
					}
					d = d - 1
					g = g - 12
					continue
					break
				}
				*(*int32)(unsafe.Add(a, _consts[69])) = d
			} else {
			}
			c = p
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0
	m.StepsLeft = b
	return
}
func Fn4535(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, f, h, o, p, i, j, q, c, k, r, s, t, l, d int32
	var g, u int32
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	e = n + l0*12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f-1) {
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
		if h == 255 {
		} else {
			o = h - 1
			*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(o)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l0 != p {
		i = *(*int32)(unsafe.Add(a, _consts[68]))
		j = i + l0*12
		q = *(*int32)(unsafe.Add(a, uint32(j)+8))
		c = q
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if l0 != c {
				k = i + c*12
				r = *(*int32)(unsafe.Add(a, uint32(k)+8))
				*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
				m.StepsLeft = b - 1
				Fn4535(m, c)
				a = m.M
				b = m.StepsLeft
				c = r
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	} else {
	}
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	if s-1 == l0 {
		t = *(*int32)(unsafe.Add(a, _consts[68]))
		l = 12
		d = l0
		g = t + l0*l - l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			u = *(*int32)(unsafe.Add(a, uint32(g)))
			if u != 0 {
				break
			}
			d = d - 1
			g = g - 12
			continue
			break
		}
		*(*int32)(unsafe.Add(a, _consts[69])) = d
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, r, s, t, u, v, w, x, y, e int32
	var f, z, g, h, c, i, A, j, B, C int32
	var D int64
	_, _, _ = o, q, u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&12 != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < uint32(t) {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w&64 == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e * 24
	c = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = g + (i|A)<<2
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b
	return c
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4486(m, l1+16, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto d
e:
	if d&8 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto f
i:
	m.StepsLeft = b - 1
	o = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y & -17
	goto h
}
func Fn4571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, s, j, t, u, v, w, d, h, x, k, e int32
	var l, n, y, i, o, z, A, B, C, D, p, E int32
	f = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q&4 != 0 {
		goto e
	}
	d = f
	h = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(x) <= uint32(h) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	e = k + d
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if l != 12 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if y == 0 {
		goto b
	}
	i = n
h:
	o = *(*int32)(unsafe.Add(b, uint32(e+20)))
	if o != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(b, uint32(d+k+16)))
	m.StepsLeft = a - 1
	C = Fn4553(m, l0, B, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
j:
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	d = d + 24
	h = h + 1
	goto f
c:
	m.StepsLeft = a
	return
e:
	c = f
	g = 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(r) <= uint32(c) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	j = s + g
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if t == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn4553(m, l0, c, j-8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = c + 1
	g = g + 16
	goto k
a:
	m.StepsLeft = a
	return
g:
	if l != 0 {
		i = e
		goto h
	}
	goto b
i:
	m.StepsLeft = a - 1
	z = Fn4537(m, l0, o, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto j
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, h, u, i, j, v, k, l, w, n, f, x, o, y, d int32
	var z, A, B, p, C, q, D, r, s, g, E, F, c, G, H, I int32
	var J, K, L, N, O int32
	var P int64
	_ = N
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 10 {
		goto f
	}
	k = l1
	l = i
g:
	if l != 8 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	f = int32(uint32(n) >> 3)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if x != 0 {
		goto i
	}
j:
	d = l0 - 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = q + (D|f)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	g = s + q
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == E {
		goto m
	}
n:
	r = g + 12
	goto l
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8480674, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
	goto g
h:
	m.StepsLeft = b - 1
	Fn4472(m, 8425448, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	goto j
o:
	if c != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4595(m, n, d|1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4550(m, d, f, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
d:
	goto o
c:
	c = 0
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(f) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = B + f<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		c = p
		goto d
	}
	goto c
m:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == 0 {
		c = g
		goto d
	}
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn4647(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4632(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, o, p, c, q, d, i, r, e, s, t, j, k, u, v int32
	var w, x, y, f, l, z, A, n, B, C, D int32
	_, _, _, _, _ = s, u, x, z, B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 1023
	h = int32(uint32(g)>>10) & 1048575
	o = *(*int32)(unsafe.Add(a, _consts[70]))
	if 524288 <= uint32(o) {
		p = *(*int32)(unsafe.Add(a, _consts[71]))
		c = p + h<<2
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if q&-4 != l0 {
			d = c
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				i = d + 2097152
				r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
				if l0 != r&-4 {
					d = i
					continue
				}
				break
				break
			}
			e = i
		} else {
			e = c
		}
		s = 12715360
		t = *(*int32)(unsafe.Add(a, _consts[73]))
		j = 2
		k = 1
		*(*int32)(unsafe.Add(a, uint32(e))) = t<<(uint(j)%32) | k
		u = 12715376
		v = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, _consts[74])) = v - k
		w = *(*int32)(unsafe.Add(a, _consts[71]))
		*(*int32)(unsafe.Add(a, _consts[73])) = (e - w) >> (uint(j) % 32)
		m.StepsLeft = b
		return
	}
	x = 12715352
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	f = 2
	l = y + h<<(uint(f)%32)
	z = 12715360
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A<<(uint(f)%32) | n
	B = 12715376
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = C - n
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[73])) = (l - D) >> (uint(f) % 32)
	m.StepsLeft = b
	return
}
func Fn4697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e, I, k, o, p, f, q, g, J, r, s, t, u, h, K int32
	var L, v, w, x, N, O, l, c, d, n, y, z, i, A, j, P int32
	var B, C, D, E, Q, R, F, S, T, U, G, V int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4671(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 6 {
		goto e
	}
	v = h
	w = h
f:
	m.StepsLeft = b - 1
	x = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = v
	c = w
	d = x
	n = x
g:
	y = 16
	z = l + y
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = n + y
	j = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if z == A {
		goto h
	}
	P = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto i
	}
	B = j
j:
	m.StepsLeft = b - 1
	C = Fn10583(m, z, A, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto k
	}
	D = base.B2i32(uint32(j) < uint32(i)) - P
l:
	E = D
m:
	if c == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	F = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	G = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = h
	c = h
	d = 0
	n = O
	goto g
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I != 6 {
		v = e
		w = 0
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == e {
		goto n
	}
	o = 16
	p = e + o
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = k + o
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p == q {
		goto o
	}
	J = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto p
	}
	r = g
q:
	m.StepsLeft = b - 1
	s = Fn10583(m, p, q, r)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto r
	}
	t = base.B2i32(uint32(g) < uint32(f)) - J
s:
	u = t
t:
	m.StepsLeft = b
	return u
n:
	m.StepsLeft = b
	return 0
o:
	u = 0
	goto t
p:
	r = f
	goto q
r:
	t = s
	goto s
a:
	m.StepsLeft = b
	return 0
h:
	E = 0
	goto m
i:
	B = i
	goto j
k:
	D = C
	goto l
}
func Fn4698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, R, k, y, z, f, A, g, S, B, l, n, o, p, T int32
	var U, C, D, q, h, V, W, E, F, G, X, Y, r, c, d, s int32
	var H, I, i, J, j, Z, K, t, u, v, w, aa, ab, L, N, x int32
	var ac, ad, O, ae, af, ag, P, ah int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Q == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	h = Fn4671(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 6 {
		goto g
	}
	E = h
	F = h
h:
	m.StepsLeft = b - 1
	G = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = E
	c = F
	d = G
	s = G
i:
	H = 16
	I = r + H
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = s + H
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if I == J {
		goto j
	}
	Z = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto k
	}
	K = j
l:
	t = I
	u = J
	v = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto n
	}
	w = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[75]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[75]))))
	if L == N {
		t = t + w
		u = u + w
		v = v - w
		goto m
	}
	x = L - N
d:
	if c == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return x
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = h
	c = h
	d = 0
	s = Y
	goto i
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R != 6 {
		E = e
		F = 0
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == e {
		goto o
	}
	y = 16
	z = e + y
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = k + y
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z == A {
		goto p
	}
	S = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto q
	}
	B = g
r:
	l = z
	n = A
	o = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto t
	}
	p = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[75]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[75]))))
	if C == D {
		l = l + p
		n = n + p
		o = o - p
		goto s
	}
	q = C - D
e:
	m.StepsLeft = b
	return q
o:
	m.StepsLeft = b
	return 0
p:
	q = 0
	goto e
q:
	B = f
	goto r
t:
	q = base.B2i32(uint32(g) < uint32(f)) - S
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	x = 0
	goto d
k:
	K = i
	goto l
n:
	x = base.B2i32(uint32(j) < uint32(i)) - Z
	goto d
}
func Fn4704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, k, d, g, z, A, h, B, C, l, n, o, c, D, p, e int32
	var f, E, q, r, s, i, t, F, u, G, v, j int32
	var w, x float64
	y = m.G0
	k = 16
	d = y - k
	m.G0 = d
	g = l1 + k
	z = int32(*(*int8)(unsafe.Add(b, uint32(l1)+16)))
	if 57 < z {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = 0
	m.StepsLeft = a - 1
	B = Fn4653(m, g, A, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch B - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn4665(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if p == g {
		goto g
	}
	E = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto h
	}
	q = f
i:
	m.StepsLeft = a - 1
	r = Fn10583(m, p, g, q)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto j
	}
	s = base.B2i32(uint32(f) < uint32(e)) - E
k:
	i = s
l:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	u = F - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	v = 0
	j = base.B2i32(v < i) - base.B2i32(i < v)
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
f:
	w = *(*float64)(unsafe.Add(b, uint32(d)))
	x = base.F64_convert_i32_s(l0)
	if base.F64_gt(w, x) != 0 {
		goto n
	}
	n = 1
o:
	if base.F64_ne(w, x) != 0 {
		goto p
	}
	o = 0
q:
	j = o
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = base.B2i32(l < l0) - base.B2i32(l0 < l)
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	n = -1
	goto o
p:
	o = n
	goto q
g:
	i = 0
	goto l
h:
	q = e
	goto i
j:
	s = r
	goto k
m:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4705(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, k, d, g, A, B, h, C, D, E, l, n, o, p, c, F int32
	var q, e, f, G, r, s, t, i, u, H, v, I, w, j int32
	var x, y float64
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	g = l1 + k
	A = int32(*(*int8)(unsafe.Add(b, uint32(l1)+16)))
	if 57 < A {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = 0
	m.StepsLeft = a - 1
	C = Fn4653(m, g, B, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	switch C - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn4666(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if q == g {
		goto g
	}
	G = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto h
	}
	r = f
i:
	m.StepsLeft = a - 1
	s = Fn10583(m, q, g, r)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto j
	}
	t = base.B2i32(uint32(f) < uint32(e)) - G
k:
	i = t
l:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	v = H - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto b
	}
	if u&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	w = 0
	j = base.B2i32(w < i) - base.B2i32(i < w)
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
f:
	y = *(*float64)(unsafe.Add(b, uint32(d)))
	if base.F64_lt(l0, y) != 0 {
		goto n
	}
	o = 1
o:
	if base.F64_ne(l0, y) != 0 {
		goto p
	}
	p = 0
q:
	j = p
	goto c
e:
	E = *(*int32)(unsafe.Add(b, uint32(d)+12))
	x = base.F64_convert_i32_s(E)
	if base.F64_lt(l0, x) != 0 {
		goto r
	}
	l = 1
s:
	if base.F64_ne(l0, x) != 0 {
		goto t
	}
	n = 0
u:
	j = n
	goto c
a:
	m.StepsLeft = a
	return 0
r:
	l = -1
	goto s
t:
	n = l
	goto u
n:
	o = -1
	goto o
p:
	p = o
	goto q
g:
	i = 0
	goto l
h:
	r = e
	goto i
j:
	t = s
	goto k
m:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4730(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, q, c, r, l, n, o, f, p, s int32
	var t, u, v, w int32
	g = 16
	h = l0 + g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = h + e
	d = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	if uint32(j) < uint32(i) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if v&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[76]))))
	if k == q {
		d = d + 1
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4978(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	l = 16
	n = c + l
	o = d - l
	if o != 0 {
		goto f
	}
g:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = l0 + f
	if uint32(p) < uint32(i) {
		goto i
	}
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(e+n))) = uint8(u)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, n, h, o)
	goto g
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(t)
	f = f + 1
	goto h
c:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w + 1
	goto d
}
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, d, f, g, h, n, i, j, b, e, o, p, q, r, k int32
	l = m.G0
	d = l - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2-1) {
		goto a
	}
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 1024 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(f+d))) = l2 + 1
	f = f + 4
	goto c
b:
	m.G0 = d + 1024
	m.StepsLeft = a
	return k
a:
	k = 0
	goto b
d:
	g = l2
	h = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto f
	}
	j = l3 - l2
	b = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) < uint32(b) {
		goto a
	}
	e = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == e {
		k = b
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1+e))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(b+e))))
	if o == p {
		e = e + 1
		goto h
	}
	if b == j {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(b+l2))))
	r = *(*int32)(unsafe.Add(c, uint32(d+q<<2)))
	b = b + r
	goto g
f:
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	*(*int32)(unsafe.Add(c, uint32(d+n<<2))) = g
	i = 1
	g = g - i
	h = h + i
	goto e
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, q, d, f, g, n, o, p, c, i, j, k, l, r, s, t int32
	var u, v, h int32
	e = 0
	q = m.G0
	d = q - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2-1) {
		h = e
		goto a
	}
	f = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 1024 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f+d))) = l2 + 1
	f = f + 4
	goto b
a:
	m.G0 = d + 1024
	m.StepsLeft = a
	return h
c:
	g = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g - 1
	if !(n < 0) {
		v = int32(*(*uint8)(unsafe.Add(b, uint32(g+(l1-1)))))
		*(*int32)(unsafe.Add(b, uint32(d+v<<2))) = g
		g = n
		goto d
	}
	o = l3
	p = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = o - p
	if uint32(c) < uint32(l0) {
		h = e
		goto a
	}
	i = l2
	j = c
	k = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto g
	}
	l = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r == s {
		i = i - l
		j = j + l
		k = k + l
		goto f
	}
	if l0 == c {
		h = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	u = *(*int32)(unsafe.Add(b, uint32(d+t<<2)))
	o = c
	p = u
	goto e
g:
	h = c
	goto a
}
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, f, g, h, i, j, d, t, k, u, l, e, v, n, w int32
	var o, p, x, c, q int32
	if l0 == 0 {
		goto d
	}
	f = 16
	g = l1 + f
	h = l0 + f
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn4499(m, h, j, 8388871, 1, g, i)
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
	o = w - 1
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
f:
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = p
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn10608(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return q
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if r&64 != 0 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s + 1
	m.StepsLeft = a
	return l1
e:
	m.StepsLeft = a - 1
	d = Fn4499(m, h, j, 8707933, 1, g, i)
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
	l = u - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	if l != 0 {
		c = d
		goto a
	}
	if k&128 == 0 {
		p = d
		goto f
	}
	q = d
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn4771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, c, e, l int32
	var f int64
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 17592186044417
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if h&4 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = base.B2i32(g == 1)
	m.StepsLeft = b - 1
	Fn4504(m, l0+88, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, l0+132, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, l0+44, 8, 157, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10388308
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	if l1 == c {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	base.MemoryFill(m, l0+188, e, int32(52))
	base.MemoryFill(m, l0+244, e, int32(60))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = 0
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1073745920
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn4801(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, i, j, k, l, g, n, o, p, q, r, s, t int32
	var h, u, v, w int32
	_ = n
	e = 0
	if l0 == e {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch f - 68 {
	case 0:
		goto e
	case 1, 2:
		goto d
	case 3:
		goto f
	default:
	}
	if f != 132 {
		goto d
	}
	c = l0 + 12
	d = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(i) <= uint32(d) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4801(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = c + 4
	d = d + 1
	goto g
a:
	m.StepsLeft = a
	return
c:
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(h == 281)|base.B2i32(h == 542) != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	if v&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8388628, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn4803(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[80])) = q
	m.StepsLeft = a - 1
	Fn4802(m, 0, l0, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, _consts[80])) = s
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[80])) = l
	g = 0
	m.StepsLeft = a - 1
	n = Fn4800(m, g, l0, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, _consts[80])) = p
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn4816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, s, k, t, u, v, w, x, y, z, A, c, B, C, D int32
	var E, g, h, l, n, o, i, p, q, F, G, H, I, J, f, K int32
	var L, N, r, O, d int32
	j = -1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if s != 64 {
		d = j
		goto c
	}
	k = e + 8
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if t == 6 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	x = Fn4671(m, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = m.T0[w].(func(*base.Module, int32) int32)(m, x)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
e:
	m.StepsLeft = a - 1
	B = Fn4769(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = j
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, _consts[82])))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E != 20 {
		goto b
	}
	g = c + 16
	h = 8473964
	l = 20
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
	q = n - o
h:
	if q != 0 {
		goto b
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	H = 8
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(H)
	m.StepsLeft = a - 1
	I = Fn4819(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = I
	f = 0
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if K == 6 {
		d = f
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if L&64 != 0 {
		d = f
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)))
	r = N - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = f
c:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	u = Fn4751(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	i = 1
	p = l - i
	if p != 0 {
		g = g + i
		h = h + i
		l = p
		goto f
	}
	q = 0
	goto h
j:
	G = 1
	*(*uint8)(unsafe.Add(b, _consts[82])) = uint8(G)
	goto b
i:
	m.StepsLeft = a - 1
	Fn4464(m, 8192, 8601279, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, n, b, o, p, q, e, f, r, s, g, t, u, h, d int32
	var i, v, w, x, y, j, z, A int32
	_, _, _, _ = o, q, r, z
	k = l0
	l = l2
	n = m.G0
	b = n - 16
	m.G0 = b
	o = 12715576
	p = *(*int32)(unsafe.Add(a, _consts[83]))
	q = 12715580
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[83])) = e
	f = e + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 12715584
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = c - 1
	g = Fn4979(m, s, f*20)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = g
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	h = 20
	d = g + u*h
	*(*uint8)(unsafe.Add(a, uint32(d-4))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = p
	if l1 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i&6 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = *(*int32)(unsafe.Add(a, _consts[86]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+64))
	j = x
c:
	*(*int32)(unsafe.Add(a, uint32(d-h))) = j
	m.StepsLeft = c - 1
	z = Fn415(m, 12715448, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 16
		m.StepsLeft = c
		return
	}
b:
	m.StepsLeft = c
	return
a:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	j = -1
	goto c
}
func Fn4871(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, l, A, n, o, p, q, e, d, r, B, s, f int32
	var g, h, i, C, D, t, u, j, v, E, F, G, H, I int32
	var w, x int64
	y = m.G0
	c = y - 32
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if z&64 != 0 {
		goto c
	}
	n = l0
	o = l0 + 8
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + 16
	e = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d == B {
		goto f
	}
g:
	v = e + 8
	if uint32(v) < uint32(o) {
		e = v
		goto e
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = k + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l
	o = l + A<<3
	goto d
h:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	E = Fn4761(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	m.StepsLeft = b - 1
	G = Fn4761(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8624144, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = r + 16
	if s == q {
		goto i
	}
	f = s
	g = q
	h = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	i = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[75]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[75]))))
	if t == u {
		f = f + i
		g = g + i
		h = h - i
		goto j
	}
	j = t - u
b:
	if j == 0 {
		goto h
	}
	goto g
i:
	j = 0
	goto b
k:
	j = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn4996(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, c, n, A, B, f, C, o, p, h, D, E, F, G, q int32
	var r, s, t, e, i, g, u, v, H, w, x, j, y, k, z, I int32
	var J int32
	l = 2147483647
	if uint32(l) <= uint32(l0) {
		goto d
	}
	d = l0
e:
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	n = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(d) < uint32(n) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d
	r = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if r != -1 {
		e = r
		goto b
	}
	if uint32(d) < 1073741825 {
		e = 200
		goto b
	}
	s = 1073741824
	if s < d {
		goto h
	}
	t = d + s
i:
	k = t
c:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = k
	z = 0
j:
	m.StepsLeft = b
	return z
k:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if uint32(d) < uint32(n-A<<21) {
		z = -1
		goto j
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)+176))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = B ^ (f + 12) ^ C
	p = 16711935
	h = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	if h&2097151 != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D != h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = h
	m.StepsLeft = b - 1
	Fn4932(m, c, f, 2097152)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = F - 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q = G - 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = q
	if uint32(d) < uint32(q) {
		goto m
	}
	goto g
a:
	m.StepsLeft = b
	return 0
b:
	i = base.I32_div_u_s(d, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(e)*base.I64_extend_i32_u(i))>>32)) != 0 {
		k = 2147483647
		goto c
	}
	g = 100
	u = base.I32_div_u_s(e, g)
	v = d - i*g
	H = base.I32_div_u_s((e-u*g)*v&65535, g)
	w = u*v + H
	x = w + e*i
	if uint32(x) < uint32(w) {
		goto n
	}
	j = x
o:
	if 2147483647 <= uint32(j) {
		goto p
	}
	y = j
q:
	k = y
	goto c
h:
	t = 2147483647
	goto i
n:
	j = -1
	goto o
p:
	y = 2147483647
	goto q
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, g, h, k, t, i, l, u, n, c, j, o, v, p, q, w int32
	var f, r, x, s, d int32
	e = 0
	if l0 == e {
		goto b
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(l2 == l) != 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	n = u
	c = l2
	j = l0 + 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n & 255
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o != v {
		d = e
		goto a
	}
	if o != 0 {
		goto d
	}
e:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if w != 58 {
		d = e
		goto a
	}
	f = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1+f))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f+c+2))))
	if r != x {
		goto g
	}
	s = 1
	if r != 0 {
		f = f + s
		goto f
	}
	d = s
a:
	m.StepsLeft = a
	return d
b:
	if l1 == l2 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	g = l1
	h = l2
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if k == t {
		goto l
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 1
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
l:
	i = 1
	if k != 0 {
		g = g + i
		h = h + i
		goto k
	}
	d = i
	goto a
d:
	p = 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		n = q
		c = c + p
		j = j + p
		goto c
	}
	goto e
g:
	m.StepsLeft = a
	return 0
}
func Fn5047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, p, t, d, e, f, q, u, v, g, h, i, r, w, j, k int32
	var l, s, x, y, n, o int32
	if l1 == 0 {
		goto a
	}
	if uint32(l0) <= 65535 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = 0
	if base.B2i32(i == r)|base.B2i32(i <= r) != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = i - 1
	k = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(uint32(j+k) >> 1)
	s = w + l<<3
	x = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(l0) < uint32(x) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if uint32(l0) <= uint32(y) {
		goto e
	}
	n = j
	o = l + 1
f:
	if o <= n {
		j = n
		k = o
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = 0
	if base.B2i32(c == p)|base.B2i32(c <= p) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = c - 1
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(uint32(d+e) >> 1)
	q = t + f<<2
	u = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if l0 < u {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(q)+2)))
	if uint32(l0&65535) <= uint32(v) {
		goto i
	}
	g = d
	h = f + 1
j:
	if h <= g {
		d = g
		e = h
		goto g
	}
	goto a
h:
	g = f - 1
	h = e
	goto j
i:
	m.StepsLeft = a
	return 1
d:
	n = l - 1
	o = k
	goto f
e:
	m.StepsLeft = a
	return 1
}
func Fn5097(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, h, s, e, j, t, k, u, l, v, w, i, n, o, p int32
	var q, c, x, y, f, z, g int32
	r = m.G0
	d = r - 16
	m.G0 = d
	m.StepsLeft = b - 1
	h = Fn5098(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h&-1024 != 55296 {
		g = h
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if t != 92 {
		i = j
		goto c
	}
	k = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if u != 117 {
		i = k
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn5098(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l&-1024 == 56320 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = w
c:
	n = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 8420035
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = -1
	c = 0
	m.StepsLeft = b - 1
	x = Fn5494(m, c, c, c, c, c, 14, n, 3, c, p, o, c, i-o, 8735765, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= x {
		g = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn5484(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	g = h<<10 + l - 56613888
	goto b
}
func Fn5102(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, n, f, o, p, q, g, r, s, h, t, u, i, v int32
	var w, j, x, k, y, z, l, A, B, C int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l != 0 {
		goto i
	}
c:
	B = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto j
	}
	k = d
k:
	y = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
j:
	c = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n == 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(c+16)))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+4)))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, f, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	j = c + 20
	if uint32(j) < uint32(d+e*20) {
		c = j
		goto l
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = x
	goto k
a:
	m.StepsLeft = a
	return
m:
	r = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto n
o:
	t = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto p
i:
	m.StepsLeft = a - 1
	Fn5501(m, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5152(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, d, o, p, e, q, r, f, s, t, g, u, v, h int32
	var w, x, i, y, z, j, A, B, k, C, D, E, F int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto u
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto l
m:
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto n
o:
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto p
q:
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto r
s:
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto t
u:
	C = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, R, aD, c, aE, ac, ad, S, ae, af, ag, aF, g, ah, s, ai int32
	var aG, aj, t, aH, d, aI, ak, T, aJ, aK, D, U, k, e, E, n int32
	var aL, al, F, am, u, an, aM, aN, ao, V, o, v, G, ap, aO, aP int32
	var w, x, H, aq, h, aQ, ar, aR, aS, W, aT, X, aU, as, aV, i int32
	var at, Y, aW, aX, I, Z, l, f, J, p, aY, au, K, av, y, aw int32
	var aZ, a0, ax, aa, q, z, L, ay, a1, a2, A, B, N, az, j, a3 int32
	var aA, a4, ab, aB, aC, O, P, Q, a5, a6, a7 int32
	var C int64
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	R = -1
	aD = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	c = m.T0[aD].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
	aB = r
	aC = R
t:
	O = 0
	P = aB
	Q = aC
e:
	m.StepsLeft = b - 1
	Fn5152(m, O)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 == 0 {
		m.StepsLeft = b
		return Q
	}
a:
	m.StepsLeft = b
	return 0
s:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	ad = 8682406
	if base.B2i32(l0 == ac)|0 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn10596(m, ad)
	a = m.M
	b = m.StepsLeft
	if S <= 0 {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae == 0 {
		goto f
	}
	af = 0
	if af < S {
		goto v
	}
	ag = af
w:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	g = l0
	ah = ae
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah&255 != aF {
		goto i
	}
	if g == ad {
		goto y
	}
	s = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[90]))))
	if ai != aG {
		goto i
	}
	if s == ag-1 {
		goto A
	}
	if ai != 0 {
		s = s + 1
		goto z
	}
	t = g
b:
	if t == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	as = Fn5151(m, c, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if as != 0 {
		O = c
		P = r
		Q = as
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = 0
	if i == at {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y != 0 {
		goto C
	}
j:
	ab = r
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aB = ab
	aC = 0
	goto t
f:
	t = 0
	goto b
u:
	t = l0
	goto b
v:
	ag = S
	goto w
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aj != 0 {
		g = g + 1
		ah = aj
		goto x
	}
	goto f
y:
	t = g
	goto b
A:
	t = g
	goto b
B:
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	d = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if d == 0 {
		goto D
	}
	ak = 0
	if d == ak {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T != 0 {
		goto E
	}
l:
	m.StepsLeft = b - 1
	aS = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	W = aS + 1
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	X = m.T0[aT].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	if X == 0 {
		O = c
		P = d
		Q = R
		goto e
	}
	if W == 0 {
		ab = d
		goto k
	}
	base.MemoryCopy(m, X, d, W)
	ab = d
	goto k
D:
	O = c
	P = 0
	Q = R
	goto e
E:
	if T == 47 {
		goto F
	}
	D = d
	U = T
G:
	if U == 0 {
		h = D
		goto c
	}
	k = D
	e = D
	E = U
	n = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch E - 46 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
n:
	V = n + 1
J:
	o = k
	v = e + 1
	G = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto L
	}
	w = o
	x = v - 1
	H = V
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aq != 0 {
		k = w
		e = x
		E = aq
		n = H
		goto m
	}
	h = w
c:
	if 0|base.B2i32(uint32(d) < uint32(h)) != 0 {
		goto M
	}
	aQ = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aQ)
	ar = h + 1
N:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aR)
	goto l
F:
	aJ = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	D = d + 1
	U = aK
	goto G
H:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch al - 46 {
	case 0:
		goto O
	case 1:
		ao = 2
		goto o
	default:
	}
	if al == 0 {
		h = k
		goto c
	}
	goto n
I:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	e = e + 1
	E = aL
	goto m
o:
	w = k
	x = e + ao
	H = n
	goto g
O:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if F != 0 {
		goto P
	}
	am = 0
Q:
	if am != 0 {
		goto n
	}
	if 0 < n {
		goto R
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aN != 47 {
		V = n
		goto J
	}
	if F == 0 {
		h = k
		goto c
	}
	ao = 3
	goto o
P:
	am = base.B2i32(F != 47)
	goto Q
R:
	u = k - 2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = u + 1
	if uint32(d) < uint32(an) {
		goto T
	}
U:
	if F == 0 {
		goto V
	}
	w = an
	x = e + 3
	H = n - 1
	goto g
T:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aM != 47 {
		u = u - 1
		goto S
	}
	goto U
V:
	h = u + 1
	goto c
W:
	aP = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aP)
	w = o + 1
	x = v
	H = V
	goto g
L:
	if G == 47 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(G)
	ap = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = o + ap
	v = v + ap
	G = aO
	goto K
M:
	ar = h
	goto N
C:
	if Y == 47 {
		goto X
	}
	I = i
	Z = Y
Y:
	if Z == 0 {
		j = I
		goto d
	}
	l = I
	f = I
	J = Z
	p = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch J - 46 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
q:
	aa = p + 1
ab:
	q = l
	z = f + 1
	L = J
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto ad
	}
	A = q
	B = z - 1
	N = aa
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az != 0 {
		l = A
		f = B
		J = az
		p = N
		goto p
	}
	j = A
d:
	if 1|base.B2i32(uint32(i) < uint32(j)) != 0 {
		goto ae
	}
	a3 = 46
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(a3)
	aA = j + 1
af:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(a4)
	goto j
X:
	aW = 47
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	I = i + 1
	Z = aX
	goto Y
Z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch au - 46 {
	case 0:
		goto ag
	case 1:
		ax = 2
		goto r
	default:
	}
	if au == 0 {
		j = l
		goto d
	}
	goto q
aa:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	f = f + 1
	J = aY
	goto p
r:
	A = l
	B = f + ax
	N = p
	goto h
ag:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if K != 0 {
		goto ah
	}
	av = 0
ai:
	if av != 0 {
		goto q
	}
	if 0 < p {
		goto aj
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a0 != 47 {
		aa = p
		goto ab
	}
	if K == 0 {
		j = l
		goto d
	}
	ax = 3
	goto r
ah:
	av = base.B2i32(K != 47)
	goto ai
aj:
	y = l - 2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = y + 1
	if uint32(i) < uint32(aw) {
		goto al
	}
am:
	if K == 0 {
		goto an
	}
	A = aw
	B = f + 3
	N = p - 1
	goto h
al:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aZ != 47 {
		y = y - 1
		goto ak
	}
	goto am
an:
	j = y + 1
	goto d
ao:
	a2 = 47
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a2)
	A = q + 1
	B = z
	N = aa
	goto h
ad:
	if L == 47 {
		goto ao
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	ay = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	q = q + ay
	z = z + ay
	L = a1
	goto ac
ae:
	aA = j
	goto af
}
func Fn5225(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, g, p, y, q, d, z, r, s, h, i, t, A, u int32
	var e, v, c, B, w, j, C, D, k, E, F, G, x, l, H int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n <= 2 {
		goto e
	}
	r = n
f:
	if 9 < r {
		goto d
	}
g:
	s = 8396716
	if l1 == s {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	h = l1
	i = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != A {
		goto k
	}
	u = 1
	if t != 0 {
		h = h + u
		i = i + u
		goto j
	}
	e = 1
a:
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if v < c {
		goto l
	}
	if c <= 0 {
		goto m
	}
	if 536870911 < uint32(c) {
		goto n
	}
	w = 1
	j = int32(uint32(c+w)>>(uint(w)%32)) + c
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	D = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	k = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, j<<2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = k
	G = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	x = k
	l = G
q:
	*(*int32)(unsafe.Add(a, uint32(x+l<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	m.StepsLeft = b
	return
e:
	o = 8602613
	if l1 == o {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	f = l1
	g = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != y {
		goto u
	}
	q = 1
	if p != 0 {
		f = f + q
		g = g + q
		goto t
	}
	d = 1
c:
	if d != 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = z
	goto f
r:
	d = 1
	goto c
s:
	d = 0
	goto c
u:
	d = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	goto g
h:
	e = 1
	goto a
i:
	e = 0
	goto a
k:
	e = 0
	goto a
n:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	x = B
	l = v
	goto q
m:
	j = 10
	goto o
b:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn5235(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, X, k, v, Y, w, s, x, y, z, Z, aa, g, A, ab int32
	var l, ac, ad, B, ae, C, e, D, t, E, F, G, af, ag, h, H int32
	var ah, n, ai, aj, I, ak, J, f, K, u, L, N, O, al, am, i int32
	var P, an, o, ao, ap, Q, aq, R, j, p, r, S, T, U, V, W int32
	var ar, as, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if q == 0 {
		c = d
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(q)+52)))
	if X&1 != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(q)+16))
	if k == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(q)+20))
	if v == 0 {
		c = d
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Y != 0 {
		c = d
		goto a
	}
	w = 8616332
	if base.B2i32(k == 0)|0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn10596(m, w)
	b = m.M
	a = m.StepsLeft
	if s <= 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if x == 0 {
		goto e
	}
	y = 0
	if y < s {
		goto n
	}
	z = y
o:
	Z = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[94]))))
	g = k
	A = x
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(A&255)+uint32(_consts[94]))))
	if ab != aa {
		goto h
	}
	if g == w {
		goto q
	}
	l = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g+l))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[94]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[93]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[94]))))
	if ad != ae {
		goto h
	}
	if l == z-1 {
		goto s
	}
	if B != 0 {
		l = l + 1
		goto r
	}
	e = g
b:
	if e == 0 {
		c = d
		goto a
	}
	D = 8617253
	if base.B2i32(e == 0)|0 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn10596(m, D)
	b = m.M
	a = m.StepsLeft
	if t <= 0 {
		goto t
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if E == 0 {
		goto f
	}
	F = 0
	if F < t {
		goto u
	}
	G = F
v:
	af = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[94]))))
	h = e
	H = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(H&255)+uint32(_consts[94]))))
	if ah != ag {
		goto i
	}
	if h == D {
		goto x
	}
	n = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(h+n))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[94]))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[95]))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[94]))))
	if aj != ak {
		goto i
	}
	if n == G-1 {
		goto z
	}
	if I != 0 {
		n = n + 1
		goto y
	}
	f = h
c:
	if f == 0 {
		c = d
		goto a
	}
	K = 8664525
	if base.B2i32(f == 0)|0 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn10596(m, K)
	b = m.M
	a = m.StepsLeft
	if u <= 0 {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if L == 0 {
		goto g
	}
	N = 0
	if N < u {
		goto B
	}
	O = N
C:
	al = int32(*(*uint8)(unsafe.Add(b, _consts[96])))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[94]))))
	i = f
	P = L
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(P&255)+uint32(_consts[94]))))
	if an != am {
		goto j
	}
	if i == K {
		goto E
	}
	o = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(i+o))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao)+uint32(_consts[94]))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[96]))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[94]))))
	if ap != aq {
		goto j
	}
	if o == O-1 {
		goto G
	}
	if Q != 0 {
		o = o + 1
		goto F
	}
	j = i
d:
	if j == 0 {
		c = d
		goto a
	}
	p = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(p+(j+8)))))
	S = 255
	if base.B2i32(uint32((r-48)&S) < 10)|base.B2i32(uint32((r|32-97)&S) < 26) != 0 {
		goto k
	}
	T = r - 45
	if int32(1)<<(uint(T)%32)&8197 != 0 {
		goto I
	}
	U = 0
J:
	if base.B2i32(r == 95)|U != 0 {
		goto k
	}
	V = 0
	if p == V {
		c = V
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn5021(m, j+8, p)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto l
	}
	if W != 0 {
		c = W
		goto a
	}
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	c = 0
a:
	m.StepsLeft = a
	return c
e:
	e = 0
	goto b
m:
	e = k
	goto b
n:
	z = s
	goto o
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if C != 0 {
		g = g + 1
		A = C
		goto p
	}
	goto e
q:
	e = g
	goto b
s:
	e = g
	goto b
f:
	f = 0
	goto c
t:
	f = e
	goto c
u:
	G = t
	goto v
i:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if J != 0 {
		h = h + 1
		H = J
		goto w
	}
	goto f
x:
	f = h
	goto c
z:
	f = h
	goto c
g:
	j = 0
	goto d
A:
	j = f
	goto d
B:
	O = u
	goto C
j:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if R != 0 {
		i = i + 1
		P = R
		goto D
	}
	goto g
E:
	j = i
	goto d
G:
	j = i
	goto d
k:
	p = p + 1
	goto H
I:
	U = base.B2i32(uint32(T) <= 13)
	goto J
l:
	m.StepsLeft = a
	return 0
}
func Fn5237(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var K, o, p, L, at, N, c, au, O, q, r, P, av, Q, d, aw int32
	var R, s, t, S, ax, T, e, ay, U, u, v, V, az, W, f, aA int32
	var X, w, x, Y, aB, Z, g, aC, aa, y, z, ab, aD, ac, h, aE int32
	var ad, A, B, ae, aF, af, i, aG, ag, C, D, ah, aH, ai, j, aI int32
	var aj, E, F, ak, aJ, al, k, aK, am, G, H, an, aL, ao, l, aM int32
	var ap, I, J, aq, aN, ar, n, as, aO int32
	K = 8401444
	if K == l0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	o = K
	p = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if L != at {
		goto o
	}
	N = 1
	if L != 0 {
		o = o + N
		p = p + N
		goto n
	}
	c = 1
a:
	if c != 0 {
		goto p
	}
	O = 8570492
	if O == l0 {
		goto q
	}
	if l0 == 0 {
		goto r
	}
	q = O
	r = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if P != av {
		goto t
	}
	Q = 1
	if P != 0 {
		q = q + Q
		r = r + Q
		goto s
	}
	d = 1
b:
	if d != 0 {
		goto u
	}
	R = 8519678
	if R == l0 {
		goto v
	}
	if l0 == 0 {
		goto w
	}
	s = R
	t = l0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if S != ax {
		goto y
	}
	T = 1
	if S != 0 {
		s = s + T
		t = t + T
		goto x
	}
	e = 1
c:
	if e != 0 {
		goto z
	}
	U = 8461683
	if U == l0 {
		goto A
	}
	if l0 == 0 {
		goto B
	}
	u = U
	v = l0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if V != az {
		goto D
	}
	W = 1
	if V != 0 {
		u = u + W
		v = v + W
		goto C
	}
	f = 1
d:
	if f != 0 {
		goto E
	}
	X = 8602612
	if X == l0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	w = X
	x = l0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if Y != aB {
		goto I
	}
	Z = 1
	if Y != 0 {
		w = w + Z
		x = x + Z
		goto H
	}
	g = 1
e:
	if g != 0 {
		goto J
	}
	aa = 8396415
	if aa == l0 {
		goto K
	}
	if l0 == 0 {
		goto L
	}
	y = aa
	z = l0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ab != aD {
		goto N
	}
	ac = 1
	if ab != 0 {
		y = y + ac
		z = z + ac
		goto M
	}
	h = 1
f:
	if h != 0 {
		goto O
	}
	ad = 8410787
	if ad == l0 {
		goto P
	}
	if l0 == 0 {
		goto Q
	}
	A = ad
	B = l0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ae != aF {
		goto S
	}
	af = 1
	if ae != 0 {
		A = A + af
		B = B + af
		goto R
	}
	i = 1
g:
	if i != 0 {
		goto T
	}
	ag = 8557413
	if ag == l0 {
		goto U
	}
	if l0 == 0 {
		goto V
	}
	C = ag
	D = l0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ah != aH {
		goto X
	}
	ai = 1
	if ah != 0 {
		C = C + ai
		D = D + ai
		goto W
	}
	j = 1
h:
	if j != 0 {
		goto Y
	}
	aj = 8602613
	if aj == l0 {
		goto Z
	}
	if l0 == 0 {
		goto aa
	}
	E = aj
	F = l0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ak != aJ {
		goto ac
	}
	al = 1
	if ak != 0 {
		E = E + al
		F = F + al
		goto ab
	}
	k = 1
i:
	if k != 0 {
		goto ad
	}
	am = 8396716
	if am == l0 {
		goto ae
	}
	if l0 == 0 {
		goto af
	}
	G = am
	H = l0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if an != aL {
		goto ah
	}
	ao = 1
	if an != 0 {
		G = G + ao
		H = H + ao
		goto ag
	}
	l = 1
j:
	if l != 0 {
		goto ai
	}
	ap = 8509412
	if ap == l0 {
		goto aj
	}
	if l0 == 0 {
		goto ak
	}
	I = ap
	J = l0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aq != aN {
		goto am
	}
	ar = 1
	if aq != 0 {
		I = I + ar
		J = J + ar
		goto al
	}
	n = 1
k:
	if n != 0 {
		goto an
	}
	as = 10451000
ao:
	aO = *(*int32)(unsafe.Add(b, uint32(as)+4))
	m.StepsLeft = a
	return aO
l:
	c = 1
	goto a
m:
	c = 0
	goto a
o:
	c = 0
	goto a
p:
	au = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a
	return au
q:
	d = 1
	goto b
r:
	d = 0
	goto b
t:
	d = 0
	goto b
u:
	aw = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a
	return aw
v:
	e = 1
	goto c
w:
	e = 0
	goto c
y:
	e = 0
	goto c
z:
	ay = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a
	return ay
A:
	f = 1
	goto d
B:
	f = 0
	goto d
D:
	f = 0
	goto d
E:
	aA = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a
	return aA
F:
	g = 1
	goto e
G:
	g = 0
	goto e
I:
	g = 0
	goto e
J:
	aC = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a
	return aC
K:
	h = 1
	goto f
L:
	h = 0
	goto f
N:
	h = 0
	goto f
O:
	aE = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a
	return aE
P:
	i = 1
	goto g
Q:
	i = 0
	goto g
S:
	i = 0
	goto g
T:
	aG = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a
	return aG
U:
	j = 1
	goto h
V:
	j = 0
	goto h
X:
	j = 0
	goto h
Y:
	aI = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a
	return aI
Z:
	k = 1
	goto i
aa:
	k = 0
	goto i
ac:
	k = 0
	goto i
ad:
	aK = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a
	return aK
ae:
	l = 1
	goto j
af:
	l = 0
	goto j
ah:
	l = 0
	goto j
ai:
	aM = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a
	return aM
aj:
	n = 1
	goto k
ak:
	n = 0
	goto k
am:
	n = 0
	goto k
an:
	as = 10450992
	goto ao
}
func Fn5247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var e, g, p, y, q, a, d, h, f, r, z, s, t, u, v, i int32
	var j, k, w, l, n, o, x int32
	e = 0
	if base.B2i32(l4 == e)|(base.B2i32(l1 == e)|base.B2i32(l2 == e)) == e {
		goto c
	}
	x = -1
d:
	m.StepsLeft = c
	return x
c:
	if l3 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l4)))
	if p <= 0 {
		j = l3
		k = l1
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	q = l3 + p
	a = l3
	d = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = l1 + d
	if uint32(l1+y) <= uint32(h) {
		l = a
		n = d
		o = -3
		goto b
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if f < 0 {
		goto g
	}
	s = a
	t = f
h:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(t)
	u = 1
	v = d + u
	i = s + u
	if uint32(i) < uint32(q) {
		a = i
		d = v
		goto f
	}
	j = i
	k = l1 + v
a:
	w = k - l1
	l = j
	n = w
	o = w
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	*(*int32)(unsafe.Add(b, uint32(l4))) = l - l3
	x = o
	goto d
e:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l4))) = g
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	m.StepsLeft = c
	return g
g:
	r = -2
	if f&r != -62 {
		l = a
		n = d
		o = r
		goto b
	}
	if q-a < 2 {
		j = a
		k = h
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = a + 1
	t = z&63 | f<<6
	goto h
}
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, u, f, v, d, w, c, x, o, h, p, e, i, y, q, z int32
	var g, A, B, r, C, D, E, F, G, H, I, J, j, K, L, N int32
	var k, s, O, l int32
	var t int64
	n = 0
	u = m.G0
	f = u - 16
	m.G0 = f
	if l0 != 0 {
		goto h
	}
	d = n
i:
	w = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, 28)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		l = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	if l1 != 0 {
		goto j
	}
k:
	l = c
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return l
h:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = v
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn5332(m, l0, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	goto c
j:
	o = f + 12
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(o == h) != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if p == 58 {
		goto b
	}
	e = h
	i = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto e
	}
	if i != 58 {
		goto m
	}
	q = l1 + e + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = e
	g = q
n:
	if g == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	G = Fn5506(m, d, l1, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = G
	m.StepsLeft = a - 1
	I = Fn5506(m, d, g, -1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
q:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	K = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if K != 0 {
		s = j
		goto f
	}
	goto d
f:
	if s == 0 {
		goto d
	}
	goto k
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	s = k
	goto f
r:
	m.StepsLeft = a - 1
	L = Fn5506(m, d, l1, -1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = L
	goto g
b:
	g = 0
	goto n
e:
	goto b
m:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e+(l1+1)))))
	e = e + 1
	i = y
	goto l
o:
	if d != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	A = Fn5022(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
	goto g
p:
	m.StepsLeft = a - 1
	C = Fn5021(m, l1, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = C
	m.StepsLeft = a - 1
	E = Fn5022(m, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
	goto q
}
func Fn5374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, k, h, e, l, n, f, o, p, q, r, s, t, u, v int32
	var i, d, j, w, x, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g < c {
		goto d
	}
	if c <= 0 {
		goto e
	}
	if 536870911 < uint32(c) {
		goto f
	}
	h = 1
	e = int32(uint32(c+h)>>(uint(h)%32)) + c
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, e<<2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6013(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, j, w, x, 23, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(i+d<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	m.StepsLeft = b
	return d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = k
	d = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = f
	d = v
	goto c
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 != 0 {
		goto i
	}
	goto b
e:
	e = 4
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6013(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
}
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, b, j, e, k, f, l, g, n, o, p, q, r, s int32
	var d int64
	if l0 != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	b = m.T0[i].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	if l1 != 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[107]))
	if o == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	if p == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h != 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn5394(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = c - 1
	e = Fn5022(m, l1)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto c
	}
	goto g
h:
	m.StepsLeft = c - 1
	f = Fn5022(m, l2)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if f == 0 {
		goto c
	}
	goto i
j:
	m.StepsLeft = c - 1
	g = Fn5022(m, l3)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if g == 0 {
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	goto m
n:
	m.StepsLeft = c
	return b
o:
	m.StepsLeft = c
	return b
}
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, f, g, k, l, n, o, e, h, p, q, r, s, t int32
	var u int32
	var d int64
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5506(m, g, l1, -1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if e == 0 {
		goto c
	}
	if l2 != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	if q == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	if r == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	n = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto h
c:
	m.StepsLeft = b - 1
	Fn5395(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
i:
	m.StepsLeft = b - 1
	h = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	if h == 0 {
		goto c
	}
	goto j
k:
	m.StepsLeft = b
	return c
l:
	m.StepsLeft = b
	return c
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, k, w, x, o, l, p, e, q, f, y, r, s, n int32
	var t, g, h, i, z, A, j int32
	var d int64
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	c = m.T0[u].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if c != 0 {
		goto g
	}
	k = 12486676
	if l0 != 0 {
		goto h
	}
	g = k
	h = l2
	i = 0
a:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	j = i
b:
	m.StepsLeft = b
	return j
f:
	m.StepsLeft = b
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o == 0 {
		goto i
	}
	l = 0
	p = -1
	if l2 == l {
		n = p
		goto d
	}
	e = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		n = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q != 0 {
		goto k
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		e = s
		goto j
	}
	n = 0
d:
	t = n
l:
	if t != 0 {
		j = l
		goto b
	}
	g = k
	h = l2
	i = l
	goto a
m:
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	if w == 0 {
		j = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	if x == 0 {
		j = c
		goto b
	}
	g = 12717928
	h = c
	i = c
	goto a
c:
	m.StepsLeft = b
	return 0
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto m
i:
	g = k
	h = l2
	i = 0
	goto a
k:
	f = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) < uint32(f+20) {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(uint32(y) < uint32(l2)) {
		t = 1
		goto l
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		f = r
		goto n
	}
	goto e
	goto e
}
func Fn5416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, h, b, i, f, j, k, l, n, o, p, q int32
	var e int64
	m.StepsLeft = c - 1
	d = Fn5414(m, l0, l1, l2, 0)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	if l3 != 0 {
		goto f
	}
g:
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c - 1
	Fn5395(m, d)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
h:
	m.StepsLeft = c - 1
	Fn5395(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	m.StepsLeft = c - 1
	f = Fn5022(m, l3)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	goto g
}
func Fn5434(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, h, i, j, b, k, l, n, o, p, q, r, e, f int32
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch g - 14 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto c
	}
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto h
	}
i:
	if e != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
c:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn5425(m, l0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto l
	}
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l0 == h {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	goto n
l:
	m.StepsLeft = c
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 2 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == o {
		goto p
	}
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != l0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto g
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l != l0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	goto b
p:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	goto k
}
func Fn5538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, G, H, k, I, J, K, l, L, n, N, O, P, o, Q, R int32
	var p, q, r, d, S, s, t, u, T, U, ar, V, as, W, c, e int32
	var at, f, au, X, Y, Z, aa, ab, ac, ad, v, w, ae, af, ag, ah int32
	var g, x, ai, aj, ak, al, y, z, am, an, A, B, C, ao, ap, D int32
	var E, F, aq, av, aw, ax, h, i, ay int32
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(l1 == j) != 0 {
		i = j
		goto a
	}
	if l2 != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if G != 0 {
		goto f
	}
	l = 5
g:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[109]))))
	if L == 255 {
		goto c
	}
	n = l
	N = L
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = N & 255 << 3
	P = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[110])))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(o == 0)|base.B2i32(o != Q) != 0 {
		s = o
		t = Q
		goto d
	}
	R = 1
	p = P + R
	q = l1 + R
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if d == 0 {
		s = d
		t = r
		goto d
	}
	S = 1
	if d == r {
		p = p + S
		q = q + S
		goto i
	}
	s = d
	t = r
d:
	if s-t == 0 {
		goto j
	}
	if n <= 62 {
		goto k
	}
	u = 0
l:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[109]))))
	if T != 255 {
		n = u
		N = T
		goto h
	}
c:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if U != 0 {
		goto m
	}
n:
	W = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == W {
		i = W
		goto a
	}
	e = 0
	at = m.G0
	f = at - 16
	m.G0 = f
	if base.B2i32(c == e)|base.B2i32(l1 == e) != 0 {
		h = e
		goto b
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if au == 0 {
		h = e
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = base.I32_rotl(X, int32(15))
	Z = X ^ 15104
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aa != 0 {
		goto o
	}
	ag = Y
	ah = Z
p:
	g = ah * 9
	x = base.I32_rotl(ag+g, int32(7)) * 5
	if l2 == 0 {
		A = x
		B = g
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ai == 0 {
		A = x
		B = g
		goto e
	}
	aj = ai
	ak = x
	al = g
	y = l2 + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = (al + aj&255) * 9
	am = base.I32_rotl(z+ak, int32(7)) * 5
	an = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if an != 0 {
		aj = an
		ak = am
		al = z
		y = y + 1
		goto q
	}
	A = am
	B = z
e:
	C = 0
	ao = B * 9
	ap = 5
	D = base.I32_rotl(A+ao, int32(7)) * ap
	E = D ^ ao + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	aq = F ^ E + base.I32_rotl(F, ap)
	m.StepsLeft = a - 1
	av = Fn5107(m, c, l1, l2, C, aq^F+base.I32_rotl(aq, int32(24)), f+12)
	b = m.M
	a = m.StepsLeft
	aw = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if aw == C {
		h = C
		goto b
	}
	ax = *(*int32)(unsafe.Add(b, uint32(av)+16))
	h = ax
b:
	m.G0 = f + 16
	i = h
a:
	m.StepsLeft = a
	return i
j:
	ay = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[111])))
	m.StepsLeft = a
	return ay
f:
	H = G
	k = l1 + 1
	I = 5381
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = I*33 + H&255
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K != 0 {
		H = K
		k = k + 1
		I = J
		goto r
	}
	l = J & 63
	goto g
k:
	u = n + 1
	goto l
m:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	m.StepsLeft = a - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, ar, l1, l2)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto s
	}
	if V != 0 {
		i = V
		goto a
	}
	goto n
s:
	m.StepsLeft = a
	return 0
o:
	ab = aa
	ac = Y
	ad = Z
	v = l1 + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = (ad + ab&255) * 9
	ae = base.I32_rotl(w+ac, int32(7)) * 5
	af = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if af != 0 {
		ab = af
		ac = ae
		ad = w
		v = v + 1
		goto t
	}
	ag = ae
	ah = w
	goto p
}
func Fn5540(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, k, f, l, n, g, o, p, q, r, d, s int32
	var t int32
	var u, v, w, x, y, z int64
	e = 0
	if l0 == e {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch j - 1 {
	case 0, 8:
		goto e
	case 1, 2:
		d = c
		goto b
	case 3:
		goto f
	default:
	case 7:
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	m.StepsLeft = b
	return c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	g = Fn5534(m, 0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b
	return c
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	f = Fn5022(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if f == 0 {
		goto c
	}
	m.StepsLeft = b
	return c
}
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, V, j, W, D, X, E, p, F, Y, k, d, Z, G, H, e int32
	var t, I, u, J, v, K, L, g, h, i, N, w, q, O, f, l int32
	var x, aa, y, P, z, c, Q, R, ab, A, ac, ad, n, ae, r, af int32
	var ag, ah, B, C, S, ai, T, o, aj, ak, U, al int32
	s = 0
	if l2 == s {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch V - 1 {
	case 0, 8:
		goto l
	default:
	}
b:
	m.StepsLeft = b
	return 0
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W <= 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if D != 0 {
		goto m
	}
	E = s
n:
	p = 0
	F = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = *(*int32)(unsafe.Add(a, uint32(Y+p)))
	d = 0
	if k == d {
		c = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z != 9 {
		goto p
	}
	m.StepsLeft = b - 1
	G = Fn5451(m, k)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		e = G
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H == 0 {
		c = d
		goto a
	}
	e = H
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(t) {
		c = d
		goto a
	}
	I = int32(1) << (uint(t) % 32)
	if I&408 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if v == 0 {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K == 0 {
		c = d
		goto a
	}
	Q = v
	R = K
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	A = ab<<8 | R
h:
	if A == E {
		goto s
	}
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	E = X<<8 | D
	goto n
i:
	goto b
d:
	U = F + 1
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if U < al {
		p = p + 4
		F = U
		goto o
	}
	goto i
a:
	A = c
	goto h
p:
	e = k
	goto g
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		c = d
		goto a
	}
	g = L
	h = d
	i = 2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 1 < uint32(N-3) {
		f = h
		l = i
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if w == 0 {
		f = h
		l = i
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if q == 0 {
		f = h
		l = i
		goto e
	}
	if i == 1 {
		goto u
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if O != 0 {
		goto v
	}
	f = q
	l = 1
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == 0 {
		goto k
	}
	switch N - 5 {
	case 0, 9:
		goto k
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aa != 17 {
		g = x
		h = f
		i = l
		goto j
	}
k:
	if g == e {
		c = f
		goto a
	}
	y = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if P != 0 {
		g = P
		h = f
		i = l
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z == 0 {
		c = f
		goto a
	}
	if z != e {
		y = z
		goto w
	}
	c = f
	goto a
q:
	if I&6 != 0 {
		goto t
	}
	if t != 18 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		c = d
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J == 0 {
		c = d
		goto a
	}
	Q = u
	R = J
	goto r
v:
	c = O<<8 | q
	goto a
u:
	A = q<<8 + h
	goto h
s:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+p)))
	m.StepsLeft = b - 1
	n = Fn5441(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	if n == 0 {
		goto x
	}
	if l2 == n {
		goto y
	}
	if l2 == 0 {
		goto z
	}
	if n == 0 {
		goto A
	}
	B = l2
	C = n
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if S != ai {
		goto C
	}
	T = 1
	if S != 0 {
		B = B + T
		C = C + T
		goto B
	}
	o = 1
c:
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	if o != 0 {
		goto D
	}
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+132))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn5484(m, af, 0, ag, 12, r+136)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
y:
	o = 1
	goto c
z:
	o = 0
	goto c
A:
	o = 0
	goto c
C:
	o = 0
	goto c
D:
	if l3 != 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
}
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, e, q, d, r, s, f, j, k, t, u, g, h, v int32
	var w, x, y, l, i, z, A, n int32
	o = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	switch l0 - 5 {
	case 0, 3:
		goto d
	default:
	}
e:
	f = 0
	if l1 == f {
		g = f
		h = f
		goto b
	}
	j = f
	k = l1
f:
	m.StepsLeft = a - 1
	t = Fn5022(m, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = j
	h = t
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	if g != 0 {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	if l3 != 0 {
		goto k
	}
	i = l2
l:
	if i != 0 {
		goto m
	}
	n = 0
n:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = l5
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5484(m, e, e, e, 20, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	d = Fn5634(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if s == 0 {
		g = d
		h = 0
		goto b
	}
	j = d
	k = d
	goto f
g:
	v = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	x = Fn5022(m, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto j
k:
	i = l3
	goto l
m:
	m.StepsLeft = a - 1
	z = Fn5022(m, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
	goto n
}
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, c, u, g, h, v, w, i, x, y, j, k, f, l int32
	var z, A, n, o, p, q, r, e, B, C, D int32
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5486(m, c+136)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 13
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	i = Fn5022(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = i
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = y - j
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = l
	z = *(*int32)(unsafe.Add(a, uint32(f)+128))
	A = *(*int32)(unsafe.Add(a, uint32(f)+132))
	n = l
	o = j
	p = k
	q = z
	r = A
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	e = 0
	m.StepsLeft = b - 1
	B = Fn5494(m, r, e, q, e, n, 13, l1, 2, e, l3, o, e, p, l2, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	n = h
	o = g
	p = u - g
	q = 0
	r = h
	goto e
a:
	m.StepsLeft = b
	return
}
func Fn5708(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, c, q, h, r, i, s, t, u, d, j, v, e, w, k int32
	var l, x, n, y, z, A, B, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if g != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 10
	p = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = c
	if c != 0 {
		d = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto c
	}
	i = 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, h, i, t, 19, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v <= j {
		goto e
	}
	o = d
	f = j
f:
	*(*int32)(unsafe.Add(a, uint32(o+f<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = r
	goto d
e:
	m.StepsLeft = b - 1
	e = Fn5513(m, d, 4, l0+92, 10)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
		B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		o = e
		f = B
		goto f
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == k {
		goto g
	}
	n = k
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, l, n, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = x
	goto h
}
func Fn5740(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, o, ap, e, z, p, aq, ar, as, A, q, B, C, D, r, E int32
	var F, j, at, G, H, au, I, J, h, K, c, L, s, av, aw, ax int32
	var N, t, O, P, Q, u, R, S, k, ay, T, U, az, V, W, f int32
	var X, Y, d, Z, v, aA, aB, aC, aa, w, ab, ac, ad, x, ae, af int32
	var l, aD, ag, ah, aE, ai, aj, g, ak, n, aF, al, am, aG, an, ao int32
	var i int32
	if l0 == 0 {
		i = -1
		goto a
	}
	y = 1
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+50)))
	if o&y != 0 {
		i = y
		goto a
	}
	if o&2 != 0 {
		i = 0
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch ap + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto u
	case 1, 4:
		al = o
		goto m
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto e
	default:
		i = -1
	case 18:
		goto v
	case 19, 20, 21:
		goto w
	}
a:
	m.StepsLeft = a
	return i
n:
	*(*uint16)(unsafe.Add(b, uint32(l0)+50)) = uint16(ao)
	i = an
	goto a
e:
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+50)))
	an = 0
	ao = aG | 2
	goto n
m:
	am = 1
	an = am
	ao = al | am
	goto n
i:
	switch n {
	case 0:
		goto e
	case 1:
		goto x
	default:
		i = n
		goto a
	}
w:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if Y == 0 {
		i = 1
		goto a
	}
	d = Y
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = -1
		goto b
	}
	Z = 1
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	if v&Z != 0 {
		g = Z
		goto b
	}
	if v&2 != 0 {
		g = 0
		goto b
	}
	aA = *(*int32)(unsafe.Add(b, uint32(d)))
	switch aA + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto z
	case 1, 4:
		ag = v
		goto o
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto f
	default:
		g = -1
	case 18:
		goto A
	case 19, 20, 21:
		goto B
	}
b:
	if g != 1 {
		n = g
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if ak != 0 {
		d = ak
		goto y
	}
	i = 1
	goto a
v:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if K == 0 {
		goto e
	}
	c = K
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		f = -1
		goto c
	}
	L = 1
	s = int32(*(*uint16)(unsafe.Add(b, uint32(c)+50)))
	if s&L != 0 {
		f = L
		goto c
	}
	if s&2 != 0 {
		f = 0
		goto c
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)))
	switch av + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto D
	case 1, 4:
		T = s
		goto p
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto g
	default:
		f = -1
	case 18:
		goto E
	case 19, 20, 21:
		goto F
	}
c:
	if f != 0 {
		n = f
		goto i
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if X != 0 {
		c = X
		goto C
	}
	goto e
u:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == 0 {
		h = -1
		goto d
	}
	z = 1
	p = int32(*(*uint16)(unsafe.Add(b, uint32(e)+50)))
	if p&z != 0 {
		h = z
		goto d
	}
	if p&2 != 0 {
		h = 0
		goto d
	}
	aq = *(*int32)(unsafe.Add(b, uint32(e)))
	switch aq + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto G
	case 1, 4:
		G = p
		goto q
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto h
	default:
		h = -1
	case 18:
		goto H
	case 19, 20, 21:
		goto I
	}
d:
	n = h
	goto i
r:
	*(*uint16)(unsafe.Add(b, uint32(e)+50)) = uint16(J)
	h = I
	goto d
h:
	au = int32(*(*uint16)(unsafe.Add(b, uint32(e)+50)))
	I = 0
	J = au | 2
	goto r
q:
	H = 1
	I = H
	J = G | H
	goto r
j:
	switch j {
	case 0:
		goto h
	case 1:
		goto J
	default:
		h = j
		goto d
	}
I:
	D = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if D == 0 {
		h = 1
		goto d
	}
	r = D
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn5740(m, r)
	b = m.M
	a = m.StepsLeft
	if E != 1 {
		j = E
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(r)+32))
	if F != 0 {
		r = F
		goto K
	}
	h = 1
	goto d
H:
	A = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if A == 0 {
		goto h
	}
	q = A
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn5740(m, q)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		j = B
		goto j
	}
	C = *(*int32)(unsafe.Add(b, uint32(q)+32))
	if C != 0 {
		q = C
		goto L
	}
	goto h
G:
	ar = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	as = Fn5740(m, ar)
	b = m.M
	a = m.StepsLeft
	j = as
	goto j
J:
	at = int32(*(*uint16)(unsafe.Add(b, uint32(e)+50)))
	G = at
	goto q
s:
	*(*uint16)(unsafe.Add(b, uint32(c)+50)) = uint16(W)
	f = V
	goto c
g:
	az = int32(*(*uint16)(unsafe.Add(b, uint32(c)+50)))
	V = 0
	W = az | 2
	goto s
p:
	U = 1
	V = U
	W = T | U
	goto s
k:
	switch k {
	case 0:
		goto g
	case 1:
		goto M
	default:
		f = k
		goto c
	}
F:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if Q == 0 {
		f = 1
		goto c
	}
	u = Q
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn5740(m, u)
	b = m.M
	a = m.StepsLeft
	if R != 1 {
		k = R
		goto k
	}
	S = *(*int32)(unsafe.Add(b, uint32(u)+32))
	if S != 0 {
		u = S
		goto N
	}
	f = 1
	goto c
E:
	N = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if N == 0 {
		goto g
	}
	t = N
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn5740(m, t)
	b = m.M
	a = m.StepsLeft
	if O != 0 {
		k = O
		goto k
	}
	P = *(*int32)(unsafe.Add(b, uint32(t)+32))
	if P != 0 {
		t = P
		goto O
	}
	goto g
D:
	aw = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	ax = Fn5740(m, aw)
	b = m.M
	a = m.StepsLeft
	k = ax
	goto k
M:
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(c)+50)))
	T = ay
	goto p
t:
	*(*uint16)(unsafe.Add(b, uint32(d)+50)) = uint16(aj)
	g = ai
	goto b
f:
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	ai = 0
	aj = aE | 2
	goto t
o:
	ah = 1
	ai = ah
	aj = ag | ah
	goto t
l:
	switch l {
	case 0:
		goto f
	case 1:
		goto P
	default:
		g = l
		goto b
	}
B:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if ad == 0 {
		g = 1
		goto b
	}
	x = ad
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = Fn5740(m, x)
	b = m.M
	a = m.StepsLeft
	if ae != 1 {
		l = ae
		goto l
	}
	af = *(*int32)(unsafe.Add(b, uint32(x)+32))
	if af != 0 {
		x = af
		goto Q
	}
	g = 1
	goto b
A:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if aa == 0 {
		goto f
	}
	w = aa
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn5740(m, w)
	b = m.M
	a = m.StepsLeft
	if ab != 0 {
		l = ab
		goto l
	}
	ac = *(*int32)(unsafe.Add(b, uint32(w)+32))
	if ac != 0 {
		w = ac
		goto R
	}
	goto f
z:
	aB = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	aC = Fn5740(m, aB)
	b = m.M
	a = m.StepsLeft
	l = aC
	goto l
P:
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	ag = aD
	goto o
x:
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+50)))
	al = aF
	goto m
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, c, l, n, e, o, p, f, q, r, s, g, t int32
	var u, h, v int32
	i = m.G0
	d = i - 16
	m.G0 = d
	if l3 == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s != 4 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn5719(m, l3, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+112)) = h
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	l = Fn5494(m, c, j, k, c, c, 19, 1, 2, c, l1, c, c, c, 8727951, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if 0 <= l {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5484(m, e, e, e, 19, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 35 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5711(m, l3, f, 1, 8741414, l1, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
e:
	g = 0
	m.StepsLeft = b - 1
	Fn5711(m, l3, g, 1, 8729061, l1, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
}
func Fn5761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, o, j, g, p, q, h, r, k, s, l, t, d, u, e int32
	var v, w, n, f int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i < c {
		goto e
	}
	if c <= 0 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto g
	}
	j = 1
	g = int32(uint32(c+j)>>(uint(j)%32)) + c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, g<<2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6013(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(n+f<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l1
	m.StepsLeft = b
	return f
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = o
	f = i
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = h
	f = w
	goto c
j:
	e = 0
	m.StepsLeft = b - 1
	Fn5484(m, e, e, e, 1, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto k
	}
	d = 0
	m.StepsLeft = b - 1
	Fn5484(m, d, d, d, 1, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	goto b
f:
	g = 10
	goto h
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn6013(m, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, e, q, r, h, s, t, u, f, i, g, v, w, j, k int32
	var c, x, y, z, A, B, C, l, n, o, D int32
	d = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	if l0 != 0 {
		goto c
	}
	f = d
	i = d
	g = 0
d:
	if g|f == 0 {
		goto e
	}
	j = g
	k = i
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l8
	c = 0
	m.StepsLeft = b - 1
	x = Fn5487(m, f, j, k, l0, l1, 16, l2, l3, c, c, l4, l5, l6, c, c, l7, l8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= x {
		goto b
	}
	if l0 != 0 {
		goto g
	}
	l = 0
	n = d
	o = 0
h:
	m.StepsLeft = b - 1
	Fn5484(m, o, n, l, 16, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 2 {
		goto b
	}
	if l3 != 1 {
		goto i
	}
	h = 12
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	f = s
	i = t
	g = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	h = 8
	goto j
e:
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	w = *(*int32)(unsafe.Add(a, _consts[112]))
	j = w
	k = v
	goto f
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = A
	n = B
	o = C
	goto h
}
func Fn5846(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, s, d, t, j, k, l, u, v, w, x, n, y int32
	var z, A, B, C, o, D, E, e, f, g, h, F, p, G, H, I int32
	var J int32
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	Fn5832(m, c+12, l0, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if j != 0 {
		goto f
	}
	if d != 0 {
		f = i
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn5036(m, 0, 8695286)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
c:
	f = e
	g = e
b:
	h = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, 3035, l1, h, 8755775, t, g, h, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto g
	}
h:
	if f != 0 {
		goto i
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	D = Fn5036(m, o, 8695286)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto c
f:
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if k == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	u = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5036(m, u, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5036(m, w, 8388869)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		o = n
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn5036(m, n, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto c
j:
	l = 0
	if d != 0 {
		f = l
		g = d
		goto b
	}
	o = l
	goto e
g:
	G = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	goto h
i:
	I = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, k, a, l, n, h, i, o, e, d, p, f, q, j, r, s int32
	_ = l
	g = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = g
	m.StepsLeft = c - 1
	l = Fn5831(m, a+44, g, l2)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	e = l2
f:
	d = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if l5 != 0 {
		goto g
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	m.StepsLeft = c - 1
	Fn5839(m, l0, e, l1, 2, d, f, f, 8755708, a)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if j != 0 {
		goto h
	}
c:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l4
	if l3 != 0 {
		goto i
	}
	i = l2
j:
	m.StepsLeft = c - 1
	Fn5839(m, l0, i, l1, 2, h, l4, 0, 8754704, a+32)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	i = l3
	goto j
e:
	e = l3
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	m.StepsLeft = c - 1
	Fn5839(m, l0, e, l1, 2, d, l5, 0, 8754587, a+16)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, j)
	b = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, d, q, f, r, c, e, l, s, n, h, t, u, i, v int32
	var w, j, o, g, x int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	c = k
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l < e {
		goto e
	}
	if 0 < e {
		goto f
	}
	h = l1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	i = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, h<<2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = w
	o = i
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(o+j<<2))) = l2
	m.StepsLeft = b
	return 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c = d
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	f = 0
	m.StepsLeft = b - 1
	Fn5484(m, f, f, f, 16, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return -1
b:
	g = 0
	m.StepsLeft = b - 1
	Fn5484(m, g, g, g, 16, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = l
	o = s
	goto h
f:
	if 536870911 < uint32(e) {
		goto b
	}
	n = 1
	h = int32(uint32(e+n)>>(uint(n)%32)) + e
	goto g
}
func Fn5863(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0, 3:
		a = 8487532
		goto a
	case 1:
		goto b
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 23:
		goto o
	case 24:
		goto p
	case 25:
		goto q
	default:
	}
	switch l0 - 2000 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
c:
	a = 8414850
a:
	return a
s:
	return 8488396
r:
	return 8567403
b:
	return 8687351
o:
	return 8412006
n:
	return 8411982
m:
	return 8412033
p:
	return 8556792
g:
	return 8691244
f:
	return 8692077
e:
	return 8692054
l:
	return 8491537
j:
	return 8487219
k:
	return 8487196
i:
	return 8491558
q:
	return 8541725
h:
	return 8491517
d:
	return 8487246
}
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, g, r, h, s, t, c, u, v, w, x, y, i, z int32
	var A, d, B, C, j, D, E, F, k, G, l, H, I, n, e, J int32
	var f, K, L, N int32
	m.StepsLeft = a - 1
	o = Fn5022(m, 8707931)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = q - 1000
	if uint32(g) <= 11 {
		goto c
	}
	h = 8466954
d:
	m.StepsLeft = a - 1
	s = Fn5036(m, o, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5036(m, s, 8569931)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch l3 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		i = c
	}
g:
	m.StepsLeft = a - 1
	z = Fn5036(m, i, 8503028)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
h:
	if l4 != 0 {
		goto i
	}
	j = d
j:
	m.StepsLeft = a - 1
	D = Fn5036(m, j, 8707930)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = F - 1000
	if uint32(k) <= 11 {
		goto k
	}
	l = 8466954
l:
	m.StepsLeft = a - 1
	H = Fn5036(m, D, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l5 != 0 {
		goto m
	}
	n = 8707931
n:
	m.StepsLeft = a - 1
	e = Fn5036(m, H, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5848(m, l0, 1717, l1, 0, e, f, f, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[114])))
	h = r
	goto d
e:
	m.StepsLeft = a - 1
	x = Fn5036(m, c, 8481286)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto g
f:
	m.StepsLeft = a - 1
	v = Fn5036(m, c, 8503039)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto h
i:
	m.StepsLeft = a - 1
	B = Fn5036(m, d, 8481283)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto j
k:
	G = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[114])))
	l = G
	goto l
m:
	n = 8547486
	goto n
o:
	L = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, c, s, t, u, v, f, g, d, h, i, j, k int32
	var w, x, y, z, A, l, B, C, D, n, E, F, e, G, H, I int32
	var J, K int32
	m.StepsLeft = a - 1
	o = Fn5022(m, 8723656)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn5036(m, o, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5036(m, q, 8756649)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = 2
	g = u + v<<(uint(f)%32)
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if j == h {
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5036(m, x, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5036(m, z, 8388869)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		n = l
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn5036(m, l, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
f:
	m.StepsLeft = a - 1
	Fn5823(m, l0, f, 1877, h, i, c, e, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	if c != 0 {
		goto g
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	E = Fn5036(m, n, 8695286)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto f
e:
	if d == 0 {
		goto h
	}
	k = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, 1877, k, i, c, d, l3, l4, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	n = 0
	goto b
g:
	J = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, s, h, t, i, e, k, u, v, w, x, l, y int32
	var z, A, n, d, B, o, C, D, f, j, E, F, G, p, H, I int32
	g = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	Fn5832(m, c+12, l0, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn5036(m, s, 8755777)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	i = 0
	if l2 == i {
		n = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if k == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn5022(m, 8389038)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5036(m, u, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5036(m, w, 8388869)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		o = l
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn5036(m, l, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
g:
	j = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, i, i, h, f, j, j, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto h
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	C = Fn5036(m, o, 8695286)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto g
b:
	d = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, d, d, h, n, d, d, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
f:
	if e != 0 {
		n = e
		goto b
	}
	o = 0
	goto c
h:
	H = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6004(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, p, g, d, a, h, i, q, e, r, s, t, u, j, k, v int32
	var b, l, w, x, y, z, n, o, A int32
	f = 1
	p = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	g = p & 15
	if uint32(g) <= uint32(f) {
		goto a
	}
	d = g
b:
	a = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if a <= 0 {
		goto c
	}
	b = a - 1
	l = 100
	w = base.I32_div_u_s(b, l)
	x = base.I32_div_u_s(b, int32(400))
	y = base.I32_rem_u_s(a, l)
	if a&3 == 0 {
		goto d
	}
e:
	z = base.I32_rem_u_s(a, int32(400))
	if z != 0 {
		goto f
	}
	n = 10466528
g:
	o = n
h:
	A = *(*int32)(unsafe.Add(c, uint32(o+d<<2-4)))
	return int32(uint32(b)>>2) - w + x + b*365 + A
a:
	d = f
	goto b
c:
	h = 0
	i = h - a
	q = base.I32_rem_u_s(i, int32(100))
	e = a + 1
	r = base.I32_div_s(e, int32(400))
	s = base.I32_div_s(e, int32(-100))
	t = base.I32_div_s(e, int32(4))
	if a&3 == h {
		goto i
	}
j:
	u = base.I32_rem_u_s(i, int32(400))
	if u != 0 {
		goto k
	}
	j = 10466528
l:
	k = j
m:
	v = *(*int32)(unsafe.Add(c, uint32(k+d<<2-4)))
	return v + (t + a*365 + s + r)
i:
	if q != 0 {
		k = 10466528
		goto m
	}
	goto j
k:
	j = 10466576
	goto l
d:
	if y != 0 {
		o = 10466528
		goto h
	}
	goto e
f:
	n = 10466576
	goto g
}
func Fn6025(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, i, e, f, g, c, j, k, l, n, h int32
	_ = i
	a = l1
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(a < b) != 0 {
		h = b
		goto a
	}
	if 128 <= uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(a)
	h = 1
a:
	return h
c:
	i = base.B2i32(uint32(a) < 2048)
	if uint32(a) < 2048 {
		goto d
	}
	if uint32(a) < 65536 {
		goto e
	}
	if 1114111 < uint32(a) {
		h = 0
		goto a
	}
	e = 240
	f = 18
	g = 1
	c = 12
b:
	j = e | int32(uint32(a)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(j)
	k = int32(uint32(a)>>(uint(c)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(k)
	if uint32(a) < 2048 {
		goto f
	}
	l = int32(uint32(a)>>(uint(c-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+2)) = uint8(l)
	if g == 0 {
		goto g
	}
	n = int32(uint32(a)>>(uint(c-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+3)) = uint8(n)
	return l0 + 4 - l0
d:
	e = 192
	f = 6
	g = b
	c = 0
	goto b
e:
	e = 224
	f = 12
	g = b
	c = 6
	goto b
f:
	return l0 + 2 - l0
g:
	return l0 + 3 - l0
}
func Fn6036(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, e, g, f, q, r, h, s, i, t, u, j, k int32
	var v, l, w, x, y int32
	var d int64
	n = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	b = m.T0[n].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967297
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	if base.B2i32(e == g)|base.B2i32(b == g) != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + q
e:
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = c - 1
	h = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32))(m, k)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto j
	}
c:
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn5265(m, l0)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c
	return b
g:
	m.StepsLeft = c
	return b
h:
	t = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[t].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn5265(m, l)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, O, P, w, j, k, g, x, y, h, l, z, A, e, n, o int32
	var p, B, C, q, f, D, E, F, G, r, H, I, s, Q, R, i int32
	var S, J, t, K, L, N, u, v, T, U, V, c int32
	_ = S
	d = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l1 == O {
		c = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if N == 2147483647 {
		c = d
		goto a
	}
	u = N
	v = L
d:
	T = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if u < T {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(U+u*20)))
	c = V
a:
	m.StepsLeft = b
	return c
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	w = *(*int32)(unsafe.Add(a, uint32(P)+24))
	j = base.I32_rotl(w, int32(15))
	k = w ^ 15104
	g = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l1 + g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y == 0 {
		e = j
		n = k
		goto b
	}
	h = (k + y) * 9
	l = base.I32_rotl(h+j, int32(7)) * 5
	if g == -2 {
		e = l
		n = h
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if z == 0 {
		e = l
		n = h
		goto b
	}
	A = (h + z) * 9
	j = base.I32_rotl(A+l, int32(7)) * 5
	k = A
	g = g + 2
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if f == 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = (f - 1) & C
	F = D + E<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		c = d
		goto a
	}
	r = F
	H = E
	I = G
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(s == 2147483647)|base.B2i32(C != I) == 0 {
		goto h
	}
i:
	i = H + 1
	S = base.B2i32(i == f)
	if i == f {
		goto j
	}
	J = i
k:
	if i == f {
		goto l
	}
	t = r + 8
m:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 0 {
		r = t
		H = J
		I = K
		goto g
	}
	c = d
	goto a
n:
	o = e ^ n + base.I32_rotl(e, int32(14))
	p = e ^ o + base.I32_rotl(o, int32(26))
	B = p ^ o + base.I32_rotl(p, int32(5))
	C = B ^ p + base.I32_rotl(B, int32(24)) | -2147483648
	goto f
b:
	goto n
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	R = *(*int32)(unsafe.Add(a, uint32(Q+s<<3)))
	if R == l1 {
		u = s
		v = q
		goto d
	}
	goto i
j:
	J = 0
	goto k
l:
	t = D
	goto m
}
func Fn6075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, I, h, j, J, d, x, k, l, y, K, e, z, A, B, C int32
	var n, D, o, L, N, p, f, q, E, F, G, H, O, r, c, P int32
	var s, Q, R, t, i, S, T, U, V, W, u, v, w int32
	g = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == g {
		w = g
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J != 38 {
		w = g
		goto c
	}
	d = j + 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	if x&524288 != 0 {
		goto g
	}
	k = 50000
h:
	l = int32(uint32(x)>>15) & 4
	y = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	z = (y - l&1) & 58
	A = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if A < y {
		goto i
	}
	C = A & 255
	if z == C {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	n = C
j:
	D = 2
	o = int32(uint32(l)>>(uint(D)%32)) & 1
	if l&D != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	N = Fn6069(m, n, o)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		c = d
		goto a
	}
l:
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(k) < uint32(p) {
		goto f
	}
	f = d + p
	q = k - p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= E {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	G = Fn5039(m, f, e+12)
	b = m.M
	a = m.StepsLeft
	if G < 0 {
		c = f
		goto a
	}
	H = G
o:
	m.StepsLeft = a - 1
	O = Fn6068(m, H, o)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(q) < uint32(r) {
		goto f
	}
	f = f + r
	q = q - r
	goto m
c:
	m.G0 = h + 16
	m.StepsLeft = a
	return w
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	w = v
	goto c
p:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if T != 59 {
		goto q
	}
	u = c + 1
	v = s
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(h))) = 8741761
	i = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, 1, 68, 3, i, i, i, i, 8461360, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	u = t
	v = g
	goto d
g:
	k = 10000000
	goto h
r:
	if c == 0 {
		goto s
	}
	if c == d {
		t = d
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn5021(m, d, c-d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if s != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	t = c
	goto e
a:
	m.G0 = e + 16
	goto r
i:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	B = Fn5039(m, d, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= B {
		n = B
		goto j
	}
	c = d
	goto a
k:
	m.StepsLeft = a - 1
	L = Fn6068(m, n, o)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto l
	}
	c = d
	goto a
f:
	c = 0
	goto a
n:
	F = E & 255
	if z == F {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	H = F
	goto o
s:
	m.StepsLeft = a - 1
	Fn6018(m, l0, 110, 8554245)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		t = d
		goto e
	}
b:
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a - 1
	Fn6018(m, l0, 23, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	u = c
	v = g
	goto d
}
func Fn6095(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, d, v int32
	var w, x, y, e, z, f, A, B, g int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if h&2 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if i != -554844497 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	p = Fn5506(m, o, 8509289, 3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	s = Fn5506(m, r, 8443007, 5)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = s
	u = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	d = Fn5506(m, u, 8568525, 36)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if x == 0 {
		goto d
	}
	if d != 0 {
		goto g
	}
d:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if z&524288 != 0 {
		goto h
	}
	f = 100000000
i:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if B != 0 {
		goto k
	}
	g = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = A&-5 | g
	goto f
b:
	m.StepsLeft = b
	return
h:
	f = 0
	goto i
k:
	g = 4
	goto l
}
func Fn6153(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, d, i, j, k, e, f, l, n, o, p, q, g, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	if l0 == 0 {
		goto e
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)))
	if h != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(c, uint32(b)+4))
	switch p - 2 {
	case 0:
		goto g
	case 1, 8, 12, 14, 16:
		goto c
	default:
	case 3, 10:
		goto d
	case 15:
		goto h
	}
	v = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6153(m, v)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(c, uint32(b)+44))
	m.StepsLeft = a - 1
	Fn6153(m, x)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5434(m, b)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6155(m, b)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6156(m, b)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = z
	goto b
e:
	m.StepsLeft = a
	return
f:
	d = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5434(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if j != 1 {
		b = d
		goto b
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)))
	e = *(*int32)(unsafe.Add(c, uint32(k)+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if f != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(c, uint32(b)+32))
	m.StepsLeft = a - 1
	Fn5467(m, n, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		b = d
		goto b
	}
a:
	m.StepsLeft = a
	return
i:
	l = int32(*(*uint8)(unsafe.Add(c, uint32(f)+24)))
	if l&254 != 0 {
		b = d
		goto b
	}
	goto j
c:
	t = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6153(m, t)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
g:
	g = *(*int32)(unsafe.Add(c, uint32(b)+32))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if r != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5353(m, g, b)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn6154(m, b)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6361(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, k, b, l, n, o, p, e, q, r, f, g, s, h, i, d int32
	var t, u, v, w int32
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(j)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	n = Fn709(m, l, 8607192, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if p != 0 {
		goto c
	}
	e = 8
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	if f == 0 {
		goto e
	}
	h = f
f:
	i = 0
	m.StepsLeft = c - 1
	d = Fn6342(m, i, r, q, e, i, h)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	w = v | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(w)
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 9
	goto d
e:
	m.StepsLeft = c - 1
	g = Fn3163(m)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = g
	h = g
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6391(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, g, o, p, q, f, r, d, e, s, h int32
	var t, u, v, w, x int32
	_ = v
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[116]))
	switch j {
	case 0:
		goto a
	case 1:
		goto c
	default:
	}
d:
	m.StepsLeft = a - 1
	k = Fn6353(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	g = Fn6382(m, 8493629, 23, n, 112)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn1320(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[117]))
	if f == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if r == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(d+h))) = uint8(t)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	u = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	v = Fn1323(m, c, u, 112)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, _consts[116])) = 16384
	goto d
b:
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, h, f, d)
	goto f
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, h, e, i, f, n, o, p, q, c, g, j, r int32
	var k int64
	l = m.G0
	d = l - 16
	m.G0 = d
	h = l0 + 27
	k = base.I64_extend_i32_u(h) + base.I64_extend_i32_u(l1)
	if uint64(k) < 4294967296 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4466(m, j, 8688021, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = base.I32_wrap_i64(k) & -8
	if l2 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[118]))
	if i == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(256-f) < uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = e + f
	c = f + i
	g = 2
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn4978(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = p
	g = 1
	goto c
e:
	m.StepsLeft = b - 1
	n = Fn4928(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		g = 1
		goto c
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, j, d, k, f, l, n, o, p, q, g, r, s, t int32
	var h, u int32
	m.StepsLeft = b - 1
	c = Fn4978(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l2 != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(j)
	m.StepsLeft = b - 1
	d = Fn4978(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if l4 != 0 {
		goto f
	}
g:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l4))) = uint8(l)
	m.StepsLeft = b - 1
	n = Fn6516(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, e, l1, l2)
	goto e
f:
	base.MemoryCopy(m, f, l3, l4)
	goto g
}
func Fn6570(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, g, h, e, i, j, r, d, k, s, t, f, u int32
	var l, v, w, n, x, y, z int32
	var A int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if p != 1 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = 1
	h = q + g
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	A = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	i = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if i == 0 {
		goto a
	}
	j = l0 + 72
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	k = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if k == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if s != 2 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	n = t
f:
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, d, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto e
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if base.B2i32(f != 10610752)&base.B2i32(f != 10610824) != 0 {
		n = f
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	l = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if l == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn7586(m, l, j, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
}
func Fn6617(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, v, o, h, p, i, j, w, x, q, g, y, r, s, z int32
	var e, c, A, B, C, t, k, u, l, n, D int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch x - 9 {
	case 0, 4:
		goto g
	default:
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = z
a:
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn6615(m, l0, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if C == 1 {
		goto h
	}
i:
	k = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(k)+24))
	if u != 0 {
		c = u
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if d == l {
		goto k
	}
	if l != 0 {
		k = l
		goto j
	}
	n = 0
	m.StepsLeft = a - 1
	Fn4470(m, n, 8686027, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	c = n
	goto b
f:
	v = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if v == 1 {
		goto l
	}
m:
	h = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if p != 0 {
		e = p
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if d == i {
		goto o
	}
	if i != 0 {
		h = i
		goto n
	}
	j = 0
	m.StepsLeft = a - 1
	Fn4470(m, j, 8686027, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	e = j
	goto a
l:
	o = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if o != 0 {
		e = o
		goto a
	}
	goto m
o:
	e = 0
	goto a
c:
	m.StepsLeft = a
	return
g:
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if q == 0 {
		goto e
	}
	g = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if y == 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if r != 0 {
		g = r
		goto p
	}
e:
	s = 0
r:
	e = s
	goto a
q:
	s = g
	goto r
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a
	return
d:
	goto s
h:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t != 0 {
		c = t
		goto b
	}
	goto i
k:
	c = 0
	goto b
}
func Fn6629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, c, n, o, v, e, p, w, q, r, h, x, k, y, d int32
	var i, l, s, j, z, A, t, f, B, C int32
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == g {
		e = g
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == 0 {
		e = g
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(o)))
	e = v
d:
	p = 0
	if base.B2i32(e == p)|base.B2i32(l1 < p) != 0 {
		f = g
		goto a
	}
	m.StepsLeft = a - 1
	Fn6611(m, c+8, l0, e, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q != 0 {
		k = q
		goto c
	}
	r = e + 12
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(r)))
	if h == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if x == 1 {
		k = h
		goto c
	}
	r = h + 24
	goto f
a:
	m.StepsLeft = a - 1
	Fn6606(m, l0, f, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = k
	i = y
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(d == l)|base.B2i32(i <= l) == l {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	if d == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if A == 1 {
		goto l
	}
	t = 0
m:
	f = t
	goto a
g:
	k = 0
	goto c
j:
	s = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if j != 0 {
		goto o
	}
p:
	d = j
	i = i - 1
	goto i
o:
	z = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if z != 1 {
		s = j
		goto n
	}
	goto p
k:
	f = 0
	goto a
l:
	t = d
	goto m
h:
	m.StepsLeft = a - 1
	Fn6612(m, l0, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, i, j, k, l, n, o, p, q, r, f, s, t, u, g int32
	var v, w, c, x, y, z, A, B, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if h != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, i, j, 13)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if q&16 == 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if s&1 != 0 {
		goto g
	}
	g = f
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	A = Fn6743(m, l0, 8686459, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3421
	d = l1
	goto b
d:
	if e != 45 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3422
	m.StepsLeft = b
	return l1 + 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = u
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, j, f, k, l, n, g, o, p, c, q, r, s int32
	var t, u, v, w, x, y, z int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	Fn6730(m, u, w, 16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return l2
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, y, l1, 47)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3462
	m.StepsLeft = b
	return l1
d:
	if d != 62 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = h | 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if i&16 == 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if k&1 != 0 {
		goto g
	}
	g = f
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = n
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto c
}
func Fn6938(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, n, o, p, q, r, s, t, u, v, w, x, f int32
	var y, c, g, z, A, B, C, D, E, F, G, H, d, I, h int32
	var i int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= uint32(j) {
		goto b
	}
c:
	m.StepsLeft = b - 1
	f = Fn6937(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn6931(m, H, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	if d != 0 {
		goto e
	}
f:
	h = d
g:
	m.StepsLeft = b
	return h
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l0 == k {
		goto h
	}
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = i
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2356(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn2356(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn6655(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	Fn6655(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn6655(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	Fn6655(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = f
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	goto f
}
func Fn6955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, p, c, q, e, r, s, t, u, v, w, x, j, y, f int32
	var k, z, g, A, h, B, l, C, n, D, E, F, G, H, I, o int32
	var J int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	c = p
b:
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch r - 9 {
	case 0, 4:
		goto g
	default:
		f = e
		k = d
	case 2:
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn6950(m, l0, f, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(b, uint32(h)+8))
	l = B + 1
	if l != 0 {
		goto j
	}
	n = h
k:
	D = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	E = Fn7213(m, n, g, D, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn5434(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
m:
	if k != 0 {
		goto n
	}
d:
	m.StepsLeft = a
	return o
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
c:
	o = -1
	goto m
o:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
h:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	v = Fn6514(m, u+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	j = Fn5414(m, x, v, 8396716, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	f = j
	k = 1
	goto i
g:
	m.StepsLeft = a - 1
	Fn6548(m, 13, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
j:
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = l
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = C
	goto k
l:
	m.StepsLeft = a - 1
	Fn5395(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = a - 1
	Fn5395(m, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, p, h, q, g, c, d, l, n, y, r, s, t, e, z int32
	var A, B, C, D, u, v, w, o, x, f, E, F, G, H, I, i int32
	j = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(k) < uint32(p) {
		i = j
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = h + k
	g = h
	c = p
	d = h
	l = k
	n = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(q) {
		goto f
	}
	if base.B2i32(c == 0)|base.B2i32(q-d != c) != 0 {
		i = j
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l2 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	I = Fn10583(m, d, x, c)
	b = m.M
	a = m.StepsLeft
	i = base.B2i32(I == 0)
a:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 1
f:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = y - 9
	s = 0
	if base.B2i32(23 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&8388635 == s) == s {
		goto h
	}
	v = c
	w = d
i:
	o = 1
	g = g + o
	c = v
	d = w
	l = l - o
	n = n + o
	goto e
h:
	if n-d != c {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	D = Fn10583(m, d, t, c)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(l) < uint32(u) {
		i = j
		goto a
	}
	v = u
	w = g + 1
	goto i
j:
	e = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != c {
		goto l
	}
m:
	if base.B2i32(uint32(c) <= uint32(e)) == 0 {
		goto c
	}
	goto b
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d+e))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[120]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(t+e))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[120]))))
	if A == C {
		e = e + 1
		goto k
	}
	goto m
g:
	f = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != c {
		goto o
	}
d:
	m.StepsLeft = a
	return base.B2i32(uint32(c) <= uint32(f))
o:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d+f))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E)+uint32(_consts[120]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(x+f))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[120]))))
	if F == H {
		f = f + 1
		goto n
	}
	goto d
	goto d
}
func Fn7026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, l, e, n, z, A, B, o, C, D, p, E, F int32
	var i, f, G, H, I, q, J, K, g, j, r, s, L, N, h, O int32
	var k, t, P, Q, R, S, u, T, v, w, U, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn7037(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	o = c + 8
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	p = Fn6994(m, l1, o, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
	v = p
h:
	m.StepsLeft = b
	return v
d:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = c
	goto j
b:
	w = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = w
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+51)) = uint8(V)
	m.StepsLeft = b
	return w
g:
	F = 10779248
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+f-1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[120]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[120]))))
	J = *(*int32)(unsafe.Add(a, _consts[121]))
	K = base.I32_rem_u_s(H*(q*q)+f, J)
	g = K<<4 + 10779264
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == j {
		h = j
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f == s {
		goto l
	}
	if uint32(f) < uint32(s) {
		h = j
		goto c
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g = F + N<<4
	goto k
n:
	if h != 0 {
		goto o
	}
	k = 0
p:
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch t - 5 {
	case 0, 1, 8, 9, 10, 11, 13, 14, 15, 19, 23, 24, 30, 31, 32, 33, 34, 35, 36:
		goto q
	default:
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = u
	goto h
c:
	goto n
l:
	m.StepsLeft = b - 1
	L = Fn2579(m, r, i, f)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto m
	}
	h = g
	goto c
o:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = O
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	R = Fn6991(m, P, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, g, l, n, o, c, p, h, q, r, s, t, u, d, v int32
	var w, x, y, z, A, e, B, i, C, j, D, E, F int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k != 18 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch h - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if h == 18 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+51)) = uint8(j)
	m.StepsLeft = b
	return j
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+52))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = E
	m.StepsLeft = b
	return 1
b:
	switch e {
	case 0:
		i = 1
		goto e
	default:
		goto d
	case 2:
		goto j
	}
i:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch w - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto d
	}
h:
	m.StepsLeft = b - 1
	s = Fn7030(m, l0, c, 3594)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto b
g:
	m.StepsLeft = b - 1
	q = Fn7026(m, l0, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto b
l:
	m.StepsLeft = b - 1
	z = Fn7029(m, l0, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
k:
	m.StepsLeft = b - 1
	x = Fn7028(m, l0, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
e:
	m.StepsLeft = b
	return i
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	i = 1
	goto e
}
func Fn7029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, c, x, y, l, e, n, z, A, B, C, D, o, E, F int32
	var j, f, G, H, I, p, J, K, g, k, q, r, L, N, i, O int32
	var h, s, P, Q, R, t, u, S, T, U, V, W, X, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	o = Fn6994(m, l1, c+8, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	v = o
g:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return 0
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if n != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = c
	goto i
f:
	F = 10781584
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j+f-1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[120]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[120]))))
	J = *(*int32)(unsafe.Add(a, _consts[122]))
	K = base.I32_rem_u_s(H*(p*p)+f, J)
	g = K<<4 + 10781600
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == k {
		i = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f == r {
		goto k
	}
	if uint32(f) < uint32(r) {
		i = k
		goto b
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g = F + N<<4
	goto j
m:
	if i != 0 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	T = Fn7062(m, l0, l1, h+20, 3594, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = t
	goto g
b:
	goto m
k:
	m.StepsLeft = b - 1
	L = Fn2579(m, q, j, f)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto l
	}
	i = g
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = O
	goto o
p:
	s = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = s
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+51)) = uint8(Q)
	m.StepsLeft = b
	return s
q:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b
	return W
}
func Fn7058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, d, k, l, n, o, g, p, q, e, h, r, s, t int32
	var u, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(f) < uint32(i) {
		c = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j + f
	d = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d == k {
		goto d
	}
e:
	switch d - 21 {
	case 0:
		e = 22
		goto b
	case 1, 3, 5:
		goto f
	case 2:
		goto g
	case 4:
		goto h
	case 6:
		goto c
	default:
	}
	if d != 2 {
		c = l1
		goto a
	}
g:
	e = 24
b:
	m.StepsLeft = b - 1
	h = Fn7108(m, l0, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = s + 1
	m.StepsLeft = b
	return l1
a:
	m.StepsLeft = b
	return c
c:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3605
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = u
	c = l0 + 48
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if l == 0 {
		goto c
	}
	goto e
h:
	e = 26
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if n == 0 {
		c = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = o - 4
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if d != p {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = q - 1
	m.StepsLeft = b
	return l1
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	m.StepsLeft = b
	return 0
}
func Fn7062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, d, p, q, r, f, s, t, u, v, g, h, w, x, i, b int32
	var j, y, k, l, n int32
	var e int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if o == 2 {
		goto c
	}
	n = 0
d:
	m.StepsLeft = c
	return n
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = r - 4
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 24 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t - 1
a:
	m.StepsLeft = c - 1
	Fn7053(m, l0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(v) <= uint32(g+52) {
		goto e
	}
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3606
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3607
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	l = j
g:
	n = l
	goto d
b:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	h = Fn7063(m, l0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	if h != 0 {
		l = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = x
	goto f
}
func Fn7071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, k, l, s, t, u, n, v, o, w, p, q, x, y, z int32
	var A, e, f, i, j, g, h, r, B, C, D, E int32
	d = l2
	b = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch k - 9 {
	case 0, 1:
		f = d
		i = b
		goto b
	case 2:
		g = d
		h = b
		goto e
	case 3:
		goto h
	case 4:
		goto i
	default:
	}
	if k == 32 {
		f = d
		i = b
		goto b
	}
	g = d
	h = b
e:
	*(*int32)(unsafe.Add(c, uint32(l1)+56)) = 10
	r = h - g
	if 0 < r {
		goto j
	}
f:
	m.StepsLeft = a - 1
	D = Fn7068(m, l0, l1, h)
	c = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
c:
	m.StepsLeft = a
	return 0
b:
	j = i + 1
	if uint32(j) < uint32(l3) {
		d = f
		b = j
		goto g
	}
	g = f
	h = j
	goto e
d:
	f = e + 1
	i = e
	goto b
h:
	q = b - d
	if 0 <= q {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	A = 10
	*(*uint8)(unsafe.Add(c, uint32(z-1))) = uint8(A)
	e = b
	goto d
i:
	l = b - d
	if 0 <= l {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	n = 1
	v = 10
	*(*uint8)(unsafe.Add(c, uint32(u-n))) = uint8(v)
	o = b + n
	if uint32(l3) <= uint32(o) {
		e = b
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if w == 10 {
		goto o
	}
	p = b
p:
	e = p
	goto d
m:
	m.StepsLeft = a - 1
	s = Fn7066(m, l0, d, l+1)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	goto n
a:
	m.StepsLeft = a
	return 0
o:
	p = o
	goto p
k:
	m.StepsLeft = a - 1
	x = Fn7066(m, l0, d, q+1)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	goto l
j:
	m.StepsLeft = a - 1
	B = Fn7066(m, l0, g, r)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn7074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, c, f, g, l, h, n, i, j, o, p, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	c = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if uint32(l3) <= uint32(c) {
		goto c
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if f < 0 {
		goto d
	}
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))))
	if n != 0 {
		goto a
	}
	if f != 92 {
		goto e
	}
	i = l2 + 2
	if uint32(l3) <= uint32(i) {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(13 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&13312 == 0) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 4
	m.StepsLeft = b - 1
	o = Fn7076(m, l0, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	d = o
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn7067(m, e+12, l3)
	a = m.M
	b = m.StepsLeft
	if g != 2097151 {
		goto g
	}
	h = 1
h:
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
g:
	m.StepsLeft = b - 1
	l = Fn7077(m, g)
	a = m.M
	b = m.StepsLeft
	h = l
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
f:
	m.StepsLeft = b
	return 0
}
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, n, o, p, q, r, g, h, s int32
	var t, u, v, w, x, y, z, A, B int32
	_ = w
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	k = Fn709(m, j, 8632699, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto c
	}
	f = d
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q < 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = g - 16
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn718(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn6601(m, h, y-16, 0, z, A, 10610776)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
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
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	f = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8523107, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8523107, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7165(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, k, l, n, f, g, h, o, p, q, r, s, t, u, v int32
	var i, w, j, x, y, z, e int32
	d = m.G0
	b = d + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -12
	m.StepsLeft = c - 1
	l = Fn709(m, k, 8461373, d+-48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	i = Fn7154(m, g, r, t, u, v, d+-17)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if x != 1 {
		e = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = j
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8623891, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	e = 2
	goto c
}
func Fn7171(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, n, o, p, e, f, q, r, s, t, g, h, u, v, w int32
	var i, x, y, j, k, l, z, A, B, C, D int32
	d = m.G0
	c = d + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d + -5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8608562, d+-32)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != y {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	C = *(*int32)(unsafe.Add(a, uint32(e-12)))
	m.StepsLeft = b - 1
	Fn7132(m, i, B, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d+-48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if j != 0 {
		goto g
	}
c:
	l = 10786296
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 8, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k != 0 {
		l = k
		goto h
	}
	goto c
	goto c
}
func Fn7187(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, G, u, H, e, c, I, o, f, J, v, w, p, q, x, y int32
	var K, L, z, g, A, h, B, N, r, s, O, P, Q, R, t, C int32
	var S, D, E, T, i, j, k, l, n, U, F, V int32
	d = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[124]))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	t = c
h:
	C = 1
	if t == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(b, uint32(t)+4))
	i = 0
	j = e
	k = C
	l = S + 16
	n = 3
a:
	m.StepsLeft = a - 1
	Fn672(m, n, k, l, i, j)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn7186(m, l0, O, F)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	u = 2
	m.StepsLeft = a - 1
	Fn671(m, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
b:
	m.StepsLeft = a
	return
j:
	D = 2
	m.StepsLeft = a - 1
	E = Fn689(m, s, D)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if E != 0 {
		F = E
		goto d
	}
	i = 4
	j = s
	k = D
	l = d
	n = 9
	goto a
g:
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		r = o
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if f == c {
		r = o
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto k
	}
	z = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto l
	}
	h = A
c:
	B = h
m:
	if B == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)))
	r = N
e:
	s = l0 - -64
	O = *(*int32)(unsafe.Add(b, uint32(r-8)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if P != 6 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(b, uint32(s)))
	F = Q
	goto d
n:
	R = *(*int32)(unsafe.Add(b, _consts[124]))
	t = R
	goto h
k:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto o
	}
	w = v + 1
	p = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = w - 1
	x = 0
	y = base.B2i32(q != x)
	if q == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+p)))
	if L != c {
		w = q
		p = p + 4
		goto p
	}
	h = y
	goto c
o:
	B = 0
	goto m
i:
	i = 18
	j = e
	k = C
	l = d
	n = 9
	goto a
}
func Fn7199(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, s, k, e, l, t, u, v, f, w, x, n, g, y int32
	var z, A, c, B, C, D, o, h, p, i, j, E int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = k - 16
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if l == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l)))
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	n = x + 8
	m.StepsLeft = a - 1
	g = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a - 1
	Fn7198(m, n, g, f, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = A
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7198(m, n, g, c, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if D != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		c = o
		goto b
	}
d:
	h = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if p != 0 {
		c = p
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if f == i {
		goto h
	}
	if i != 0 {
		h = i
		goto g
	}
	j = 0
	m.StepsLeft = a - 1
	Fn4470(m, j, 8686027, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = j
	goto b
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	t = *(*int32)(unsafe.Add(b, uint32(k)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
h:
	c = 0
	goto b
}
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, E, d, c, e, F, G, f, H, q, r, k, l, s, t, I int32
	var J, u, g, v, h, w, K, x, y, L, z, i, N, O, P, Q int32
	var n, R, S, T, U, V, A, B, W, C, j, X, Y, Z, aa, o int32
	var ab, D int32
	p = 0
	E = m.G0
	d = E - 48
	m.G0 = d
	c = l0
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == e {
		D = p
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch F - 6 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A == 10 {
		goto k
	}
	C = c
	j = A
l:
	if j == 0 {
		goto m
	}
	if j == 8 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn667(m, j)
	a = m.M
	b = m.StepsLeft
	o = aa
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	m.StepsLeft = b - 1
	Fn678(m, e+1, 8499153, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	D = -1
h:
	m.G0 = d + 48
	m.StepsLeft = b
	return D
b:
	c = c + 16
	e = e + 1
	goto g
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if 0 <= T {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, e+1, 8522786, d+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if f == l2 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if H&1 != 0 {
		goto o
	}
	u = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == l2)
	if g == l2 {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto p
	}
	h = v
c:
	w = h
q:
	if w != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x == 10 {
		goto r
	}
	z = c
	i = x
s:
	if i == 0 {
		goto t
	}
	if i == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn667(m, i)
	a = m.M
	b = m.StepsLeft
	n = Q
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	m.StepsLeft = b - 1
	Fn678(m, e+1, 8499153, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto v
	}
	r = q + 1
	k = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = r - 1
	s = 0
	t = base.B2i32(l != s)
	if l == s {
		h = t
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+k)))
	if J != l2 {
		r = l
		k = k + 4
		goto w
	}
	h = t
	goto c
v:
	w = 0
	goto q
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	i = L
	goto s
t:
	n = 8510066
	goto f
u:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = P + 16
	goto f
a:
	m.StepsLeft = b
	return 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	j = W
	goto l
m:
	o = 8510066
	goto d
n:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = Z + 16
	goto d
}
func Fn7288(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, c, ad, ae, af, d, e, ag, z, f, g, A, B, C, h, D int32
	var E, i, j, F, G, H, k, I, J, K, L, N, l, n, o, p int32
	var ah, ai, O, P, q, aj, Q, R, S, r, s, t, u, ak, al, T int32
	var U, v, am, w, x, V, W, X, y, Y, Z, aa, ab int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	ae = Fn709(m, ad, 8626356, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	if ae != -1 {
		goto g
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(e)+12))
	switch ag {
	case 0:
		goto b
	default:
	case 3:
		goto i
	}
a:
	aa = 0
j:
	if aa != 0 {
		goto k
	}
	ab = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ab
	goto h
c:
	aa = 1
	goto j
b:
	K = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if K == 3 {
		goto m
	}
	Q = K
n:
	if Q != 4 {
		goto a
	}
	R = d + 16
	S = 8544485
	if R == S {
		goto o
	}
	r = R
	s = S
	t = 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto q
	}
	u = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[75]))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+uint32(_consts[75]))))
	if T == U {
		r = r + u
		s = s + u
		t = t - u
		goto p
	}
	v = T - U
d:
	if v != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if am != 3 {
		goto a
	}
	w = e + 16
	x = 8679787
	V = 3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W == X {
		goto s
	}
	Z = W - X
t:
	if Z == 0 {
		goto c
	}
	goto a
i:
	z = e + 16
	f = z
	g = 8679787
	A = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == C {
		goto v
	}
	E = B - C
w:
	if E == 0 {
		goto b
	}
	i = z
	j = 8679733
	F = 3
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == H {
		goto y
	}
	J = G - H
z:
	if J != 0 {
		goto a
	}
	goto b
v:
	h = 1
	D = A - h
	if D != 0 {
		f = f + h
		g = g + h
		A = D
		goto u
	}
	E = 0
	goto w
y:
	k = 1
	I = F - k
	if I != 0 {
		i = i + k
		j = j + k
		F = I
		goto x
	}
	J = 0
	goto z
m:
	L = d + 16
	N = 8635385
	if L == N {
		goto A
	}
	l = L
	n = N
	o = 3
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto C
	}
	p = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[75]))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[75]))))
	if O == P {
		l = l + p
		n = n + p
		o = o - p
		goto B
	}
	q = O - P
e:
	if q == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)+12))
	Q = aj
	goto n
A:
	q = 0
	goto e
C:
	q = 0
	goto e
o:
	v = 0
	goto d
q:
	v = 0
	goto d
s:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto r
	}
	Z = 0
	goto t
k:
	ab = 3
	goto l
}
func Fn7302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, T, j, u, U, v, V, l, w, x, y, z, W, A, n, X int32
	var B, f, C, D, Y, Z, aa, ab, k, d, E, g, F, ac, ad, ae int32
	var af, G, e, H, ag, ah, ai, aj, ak, al, I, J, am, o, p, an int32
	var q, ao, K, c, h, r, s, L, ap, N, i, O, P, Q, R, S int32
	var aq int32
	t = 0
	T = m.G0
	j = T - 16
	m.G0 = j
	u = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != u {
		goto l
	}
	l = l0 + 48
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		f = w
		goto e
	}
	n = A
n:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X != 0 {
		goto o
	}
	B = 0
p:
	f = B
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if D == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	k = 0
	d = ab
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch E - 9 {
	case 0, 4:
		goto r
	case 1, 3:
		goto g
	case 2, 5:
		c = k
		goto a
	default:
	}
	if E != 1 {
		goto g
	}
	g = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if F == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	ad = Fn5025(m, ac, 0)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+36))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	h = af
i:
	if f == h {
		goto t
	}
	if f == 0 {
		goto u
	}
	if h == 0 {
		goto v
	}
	r = f
	s = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L != ap {
		goto x
	}
	N = 1
	if L != 0 {
		r = r + N
		s = s + N
		goto w
	}
	i = 1
b:
	if i != 0 {
		goto y
	}
	O = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
j:
	m.G0 = j + 16
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn672(m, Q, S, 0, P, R)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	goto j
l:
	v = 1
	m.StepsLeft = b - 1
	Fn671(m, v, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		P = 0
		Q = u
		R = t
		S = t
		goto k
	}
d:
	m.StepsLeft = b
	return
m:
	y = 1
	if x == y {
		f = w
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn689(m, l, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if z != 0 {
		n = z
		goto n
	}
	P = 5
	Q = 9
	R = l
	S = y
	goto k
o:
	B = n + 16
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, j)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto j
A:
	h = c
	goto i
a:
	goto A
r:
	m.StepsLeft = b - 1
	K = Fn5451(m, d)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		d = K
		goto f
	}
	c = k
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q == 0 {
		c = k
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ao == 1 {
		d = q
		goto f
	}
	c = k
	goto a
h:
	G = g + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if e != 0 {
		goto C
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == o {
		c = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if an == 1 {
		g = p
		goto s
	}
	c = o
	goto a
c:
	G = e + 24
	goto B
C:
	H = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if H == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	ah = Fn6525(m, H, ag)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	al = Fn5025(m, ak, 8443007)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != 0 {
		goto D
	}
E:
	h = 0
	goto i
D:
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if am != 0 {
		c = J
		goto a
	}
	goto E
t:
	i = 1
	goto b
u:
	i = 0
	goto b
v:
	i = 0
	goto b
x:
	i = 0
	goto b
y:
	O = 3
	goto z
}
func Fn7361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, o, f, p, h, d, e, q, j, k, l, r, c, s, n int32
	var t int32
	var u int64
	g = 0
	if l0 == g {
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	f = o
a:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if h != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	m.StepsLeft = b
	return n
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
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	d = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(k)
	m.StepsLeft = b
	return k
f:
	base.MemoryCopy(m, j, h, d)
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
}
func Fn7424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, e, n, o, p, d, q, r, s, t, u int32
	var f, v, g, w, x, y, z, A, B int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8666661
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	j = Fn709(m, i, 8478611, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	e = Fn5241(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8528569, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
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
	m.StepsLeft = b - 1
	Fn5245(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	d = Fn5401(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	s = Fn5022(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = s
	u = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	f = Fn7626(m, l1, u, d, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 10784316
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(w)
	m.StepsLeft = b - 1
	x = Fn6538(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	goto b
}
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var B, p, q, d, c, r, s, t, f, g, h, i, j, u, v, C int32
	var w, k, l, e, n, D, o, E, x, y, z, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = l2 - B
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) < uint32(q) {
		d = p
	} else {
		d = q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		if uint32(d) < uint32(c) {
			f = c
		} else {
			f = d
		}
		g = t + c<<2
		h = r
		i = f - c
		j = s
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if i == 0 {
				y = h
				z = f
				A = j
				break
			}
			u = 1
			v = *(*int32)(unsafe.Add(a, uint32(g)))
			C = base.B2i32(v == 10)
			if v == 10 {
				w = u
			} else {
				w = j + u
			}
			g = g + 4
			h = h + C
			i = i - 1
			j = w
			continue
			break
		}
	} else {
		if uint32(d) < uint32(c) {
			k = c
		} else {
			k = d
		}
		l = r
		e = c
		n = s
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if e == k {
				y = l
				z = k
				A = n
				break
			}
			D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			o = int32(*(*int8)(unsafe.Add(a, uint32(D+e))))
			E = base.B2i32(o&255 == 10)
			if o&255 == 10 {
				x = 1
			} else {
				x = n + base.B2i32(-65 < o)
			}
			l = l + E
			e = e + 1
			n = x
			continue
			break
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	m.StepsLeft = b
	return
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, i, R, j, f, r, b, d, s, x, y, z, t, S, A, T int32
	var U, B, k, e, n, u, V, W, C, D, X, E, F, Y, o, v int32
	var Z, aa, G, ab, H, ac, g, ad, l, w, I, ae, J, K, L, af int32
	var h, N, O, p, ag, P, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, q int32
	Q = m.G0
	i = Q - 16
	m.G0 = i
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	j = l1 + l2
	f = l1
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = f
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if r == j {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = i + 12
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	e = k & 255
	if 0 <= k {
		N = e
		goto i
	}
	if uint32(k) <= 4294967263 {
		goto o
	}
	if uint32(k) <= 4294967279 {
		goto p
	}
	if 4294967284 < uint32(k) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e & 7
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == o {
		goto q
	}
	switch e - 240 {
	case 0:
		goto r
	default:
		g = 3
	case 4:
		goto s
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ad
	w = g
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(j) <= uint32(l) {
		goto u
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -64 <= I {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I&63 | ae<<6
	J = 1
	K = l + J
	L = w - J
	if L != 0 {
		l = K
		w = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = af
j:
	if uint32(p) <= 1114111 {
		goto w
	}
	P = -1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ah, f, r-f)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	if aj != 0 {
		q = P
		goto d
	}
	if p == 3145727 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, am, 8388622, 3)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	if ao != 0 {
		q = P
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = aq
	goto k
d:
	m.G0 = i + 16
	m.StepsLeft = c
	return q
g:
	q = 0
	goto d
m:
	if f == j {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, ar, f, j-f)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	if at == 0 {
		goto g
	}
	q = -1
	goto d
e:
	p = 2097151
	goto j
a:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(O)
	goto e
i:
	p = N
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	N = 3145727
	goto i
n:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if y == x {
		g = s
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(t) < uint32(y) {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(S) < uint32(t) {
		goto a
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z + A
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t&63 | U<<6
	g = s - A
	goto c
o:
	if uint32(k) < 4294967234 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e & 31
	g = 1
	goto c
h:
	g = 2
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e & 15
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == n {
		goto y
	}
	if e != 237 {
		goto z
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -97 < E {
		goto a
	}
	F = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n + F
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E&31 | Y<<6
	g = F
	goto c
y:
	u = 2
	if e == 237 {
		W = 40832
		*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(W)
		h = u
		goto b
	}
	if e != 224 {
		h = u
		goto b
	}
	V = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(V)
	h = u
	goto b
z:
	if e != 224 {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((C - -64)&255) < 224 {
		goto a
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n + D
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C&63 | X<<6
	g = D
	goto c
q:
	v = 3
	switch e - 240 {
	case 0:
		goto A
	default:
		h = v
		goto b
	case 4:
	}
	aa = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(aa)
	h = v
	goto b
A:
	Z = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(Z)
	h = v
	goto b
s:
	H = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -113 < H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H&15 | ac<<6
	goto h
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((G - -64)&255) < 208 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G&63 | ab<<6
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	h = w
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	goto a
w:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = ag
	goto l
f:
	m.StepsLeft = c
	return 0
x:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = 14
	goto g
}
func Fn7566(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, s, b, t, u, v, f, g, d, w, j, k, h, l, x, i int32
	var n, y, o, z, A, B, p, C, D, q, r, E, F, G, H, I int32
	_ = H
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	m.StepsLeft = c - 1
	u = Fn709(m, t, 8478744, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto d
	}
	g = 1
	m.StepsLeft = c - 1
	d = Fn6067(m, f, -1, g)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(d == 0)|base.B2i32(f == d) != 0 {
		i = g
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 58 {
		goto e
	}
	l = d
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	i = base.B2i32(x&255 != 0)
c:
	n = i
g:
	if n != 0 {
		goto h
	}
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B != 0 {
		goto i
	}
	p = o
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto k
	}
	q = 0
l:
	m.StepsLeft = c - 1
	r = Fn5397(m, o, z, p, q)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = c - 1
	H = Fn7626(m, l1, G, r, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	n = -1
	goto g
e:
	j = 1
	k = d + j
	m.StepsLeft = c - 1
	h = Fn6067(m, k, -1, j)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(h == 0)|base.B2i32(k == h) != 0 {
		i = g
		goto c
	}
	l = h
	goto f
h:
	m.StepsLeft = c - 1
	Fn6548(m, 14, 1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	p = A
	goto j
k:
	q = C
	goto l
m:
	m.StepsLeft = c - 1
	Fn6548(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, i, e, u, v, d, w, f, g, x, j, k int32
	var h, l, n, y, z, o, p, A, B, C, D int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn709(m, r, 8483211, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	d = Fn6182(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(d == 0) != 0 {
		goto c
	}
	f = e - v
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = 1
	if uint32(j) < uint32(x-j) {
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	h = k & 255
	l = 0
	if base.B2i32(h == l)|base.B2i32(l2 == h) == l {
		goto e
	}
	z = k&65280 | l2
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(z)
	o = 2
	if base.B2i32(h == o)|base.B2i32(l2 != o) != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if p == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn7426(m, A, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn7586(m, d, l1, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8548302, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	if l2 == 2 {
		goto f
	}
	n = 8564682
g:
	m.StepsLeft = b - 1
	Fn678(m, 1, n, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	n = 8564725
	goto g
}
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, q, d, A, r, s, B, C, i, j, D, t, k, u, e int32
	var f, E, v, F, G, w, l, x, n, o, H, g, I, y, J, K int32
	var L, N, O, P, p, Q, R, S, h int32
	_ = B
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 - 8
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A != d {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if r != 0 {
		y = r
		goto i
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto j
	}
	i = s
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(D|i)<<2)))
	if t == -1 {
		goto e
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == l1 {
		n = k
		goto f
	}
	e = k
	f = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(E != i) != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v != F {
		goto g
	}
	m.StepsLeft = b - 1
	G = Fn10583(m, f+16, l1+16, v)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		n = e
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto e
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != l1 {
		e = l
		f = x
		goto l
	}
	n = l
f:
	o = n
m:
	if o != 0 {
		goto n
	}
	g = 0
o:
	if l3 != 0 {
		goto p
	}
q:
	if g == 0 {
		goto c
	}
	y = g
i:
	if l2 == 2 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0-16, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		p = 0
	}
h:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = p
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b - 1
	R = Fn4436(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = base.B2i32(R != 0)
	goto b
j:
	m.StepsLeft = b - 1
	B = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = C
	goto k
e:
	o = 0
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	g = H
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	goto q
r:
	h = 1
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	h = 0
	goto b
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	p = base.B2i32(P != 1)
	goto h
u:
	m.StepsLeft = b - 1
	N = Fn4685(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = N
	goto h
}
func Fn7656(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, d, o, e, j, k, p, q, c, f, r, s, g, h, l int32
	if l1&524 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	d = Fn4978(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = 16
	k = d + j
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = e
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f) {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+(i+j)))))
	h = 0
	if base.B2i32(l1&8 != e)&base.B2i32(126 < uint32(g))|base.B2i32(base.B2i32(l1&4 == e)|base.B2i32(31 < uint32(g)) == h)|base.B2i32(base.B2i32(l1&512 == e)|base.B2i32(g != 96) == h) == h {
		goto f
	}
	l = c
g:
	c = l
	f = f + 1
	goto d
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(r)
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(g)
	l = c + 1
	goto g
}
func Fn7675(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var g, r, h, i, s, t, x, u, j, k, l, c, n, o, d, f int32
	var p, v, w, y, q, a int32
	g = 0
	r = l0 + 16
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = r + h
	if h != 0 {
		goto e
	}
	j = i
f:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if k == 46 {
		a = g
		goto a
	}
	l = l1 & 1048576
	if l != 0 {
		goto g
	}
h:
	c = l0 + 17
	n = 1
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = c - 1
	d = base.B2i32(uint32(j) <= uint32(o))
	if uint32(j) <= uint32(o) {
		a = d
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if f == 46 {
		goto j
	}
	if 63 < uint32(n&255) {
		a = d
		goto a
	}
	if l == 0 {
		goto b
	}
	if f == 45 {
		goto k
	}
c:
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 26) == 0 {
		a = d
		goto a
	}
b:
	q = n + 1
d:
	c = c + 1
	n = q
	goto i
a:
	m.StepsLeft = e
	return a
e:
	s = i - 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	x = base.B2i32(t == 46)
	if 253 < uint32(h-x) {
		a = g
		goto a
	}
	if t == 46 {
		goto l
	}
	u = i
m:
	j = u
	goto f
l:
	u = s
	goto m
g:
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 26) == 0 {
		a = g
		goto a
	}
	goto h
j:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if p == 46 {
		a = d
		goto a
	}
	v = 1
	if l == 0 {
		q = v
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-2))))
	if base.B2i32(uint32(w-48) < 10)|base.B2i32(uint32(w|32-97) < 26) == 0 {
		a = d
		goto a
	}
	if base.B2i32(uint32(p-48) < 10)|base.B2i32(uint32(p|32-97) < 26) != 0 {
		q = v
		goto d
	}
	a = d
	goto a
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, s, t, u, f, v, w, x, y, z, A, i, B, C, D, E int32
	var F, e, c, G, H, j, I, d, k, l, b, g, n, o, h, p int32
	var q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if l2 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if s < l2 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if l1 < t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if u < l1 {
		goto a
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if l2 < v {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if w < l2 {
		e = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if l1 < x {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if y < l1 {
		e = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if z != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D+l2<<2)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1))))
	e = F
b:
	c = e
e:
	if c == l3 {
		goto a
	}
	if l4 != 0 {
		goto f
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	j = 2
	I = *(*int32)(unsafe.Add(a, uint32(H+l2<<(uint(j)%32))))
	d = 255
	k = l3 & d
	l = (c&d - k) * l4
	b = 8
	g = 128
	n = int32(uint32(l3)>>(uint(b)%32)) & d
	o = (int32(uint32(c)>>(uint(b)%32))&d - n) * l4
	h = 16
	p = int32(uint32(l3)>>(uint(h)%32)) & d
	q = (int32(uint32(c)>>(uint(h)%32))&d - p) * l4
	*(*int32)(unsafe.Add(a, uint32(I+l1<<(uint(j)%32)))) = (l+l>>(uint(b)%32)+g)>>(uint(b)%32) + k + (o+n<<(uint(b)%32)+o>>(uint(b)%32)+g)&-256 + (int32(uint32(q+int32(uint32(q)>>(uint(b)%32))+g)>>(uint(b)%32))+p)<<(uint(h)%32)
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	i = 2
	B = *(*int32)(unsafe.Add(a, uint32(A+l2<<(uint(i)%32))))
	C = *(*int32)(unsafe.Add(a, uint32(B+l1<<(uint(i)%32))))
	c = C
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	if c == G {
		goto a
	}
	goto c
	goto c
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, f, g, h, i, o, j, k, p, l, c, d, n, t, u int32
	var v, q, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if l4 < e {
	} else {
		s = *(*int32)(unsafe.Add(b, uint32(l1)))
		if s+e <= l4 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
			g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
			h = l2 + g
			if base.B2i32(l2 < 0)^base.B2i32(h < g) != 0 {
				i = h>>31 ^ -2147483648
			} else {
				i = h
			}
			if l2 < i {
				o = i
			} else {
				o = l2
			}
			j = l3 + f
			if base.B2i32(l3 < 0)^base.B2i32(j < f) != 0 {
				k = j>>31 ^ -2147483648
			} else {
				k = j
			}
			if l3 < k {
				p = k
			} else {
				p = l3
			}
			l = l3
			c = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c == p-l3 {
					break
				}
				d = l2
				n = (l4 - e) * (f * g)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if d != o {
						t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
						u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
						v = int32(*(*uint8)(unsafe.Add(b, uint32(t+c*u+n))))
						if v != 0 {
							m.StepsLeft = a - 1
							Fn7725(m, l0, d, l, l5)
							b = m.M
							a = m.StepsLeft
						} else {
						}
						q = 1
						d = d + q
						n = n + q
						continue
					}
					break
					break
				}
				r = 1
				l = l + r
				c = c + r
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn7743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, at, u, au, v, w, av, aw, ax, ay, az, aA, V, aB, aC, aD int32
	var aE, aF, k, d, aG, aH, W, aI, x, X, aJ, aK, aL, aM, F, G int32
	var H, I, J, Y, aN, l, Z, aa, ab, ac, e, f, i, n, o, aO int32
	var aP, aQ, ad, aR, ae, aS, af, aT, ag, K, L, p, ah, y, z, A int32
	var N, B, O, P, Q, R, ai, aU, q, aj, ak, al, am, g, h, j int32
	var r, s, aV, aW, aX, an, aY, ao, aZ, ap, a0, aq, S, T, t, ar int32
	var C, D, E, U, as int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	if b == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = base.I32_rem_s(l1, at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = base.I32_rem_s(l2, au)
	w = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if v < av {
		k = w
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	if aw < v {
		k = w
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	if u < ax {
		k = w
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	if ay < u {
		k = w
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if az != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+v<<2)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+u))))
	k = aF
a:
	d = k
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if d == aG {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if aI != 0 {
		goto j
	}
	if W != 0 {
		goto k
	}
	B = b + d<<2
	O = *(*int32)(unsafe.Add(a, uint32(B+16)))
	P = *(*int32)(unsafe.Add(a, uint32(B+1040)))
	Q = *(*int32)(unsafe.Add(a, uint32(B+2064)))
	R = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	ai = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if aU == ai {
		goto l
	}
	U = P<<8 + O<<16 + Q + R<<24
d:
	as = U
m:
	m.StepsLeft = c
	return as
f:
	m.StepsLeft = c
	return -1
g:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	V = 2
	aB = *(*int32)(unsafe.Add(a, uint32(aA+v<<(uint(V)%32))))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+u<<(uint(V)%32))))
	d = aC
	goto h
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	m.StepsLeft = c
	return aH
j:
	if W != 0 {
		as = d
		goto m
	}
	x = b + d<<2
	X = 16
	aJ = *(*int32)(unsafe.Add(a, uint32(x+X)))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139])))
	aL = *(*int32)(unsafe.Add(a, uint32(x+1040)))
	aM = *(*int32)(unsafe.Add(a, uint32(x+2064)))
	m.StepsLeft = c
	return aJ<<(uint(X)%32) + aK<<24 + aL<<8 + aM
k:
	F = 255
	G = int32(uint32(d)>>16) & F
	H = int32(uint32(d)>>8) & F
	I = d & F
	J = int32(uint32(d)>>24) & 127
	Y = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if aN == Y {
		goto n
	}
	N = H<<8 + G<<16 + I + J<<24
e:
	m.StepsLeft = c
	return N
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = 0
	if Z < l {
		goto o
	}
	aa = Z
p:
	ab = -1
	ac = l0 + 6200
	e = ac
	f = Y
	i = ab
	n = ab
	o = 260100
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != aa {
		goto r
	}
	if i == -1 {
		goto s
	}
	L = i
t:
	p = L << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+p))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(l0+16)))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(l0+2064)))) = I
	*(*int32)(unsafe.Add(a, uint32(p+ac))) = J
	*(*int32)(unsafe.Add(a, uint32(p+(l0+3088)))) = 0
	ah = L
u:
	N = ah
	goto e
o:
	aa = l
	goto p
b:
	e = e + 4
	f = f + 1
	i = y
	n = z
	o = A
	goto q
r:
	aO = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if aO != 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if f == aP {
		y = i
		z = n
		A = o
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ad = aQ - H
	aR = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	ae = aR - G
	aS = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	af = aS - I
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = aT - J
	K = ad*ad + ae*ae + af*af + ag*ag
	if o <= K {
		y = i
		z = n
		A = o
		goto b
	}
	if K != 0 {
		y = i
		z = f
		A = K
		goto b
	}
	N = f
	goto e
v:
	y = f
	z = n
	A = o
	goto b
s:
	if l == 256 {
		ah = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	L = l
	goto t
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = 0
	if aj < q {
		goto w
	}
	ak = aj
x:
	al = -1
	am = l0 + 6200
	g = am
	h = ai
	j = al
	r = al
	s = 260100
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h != ak {
		goto z
	}
	if j == -1 {
		goto A
	}
	T = j
B:
	t = T << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+t))) = P
	*(*int32)(unsafe.Add(a, uint32(t+(l0+16)))) = O
	*(*int32)(unsafe.Add(a, uint32(t+(l0+2064)))) = Q
	*(*int32)(unsafe.Add(a, uint32(t+am))) = R
	*(*int32)(unsafe.Add(a, uint32(t+(l0+3088)))) = 0
	ar = T
C:
	U = ar
	goto d
w:
	ak = q
	goto x
c:
	g = g + 4
	h = h + 1
	j = C
	r = D
	s = E
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if aV != 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if h == aW {
		C = j
		D = r
		E = s
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	an = aX - P
	aY = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	ao = aY - O
	aZ = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	ap = aZ - Q
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = a0 - R
	S = an*an + ao*ao + ap*ap + aq*aq
	if s <= S {
		C = j
		D = r
		E = s
		goto c
	}
	if S != 0 {
		C = j
		D = h
		E = S
		goto c
	}
	U = h
	goto d
D:
	C = h
	D = r
	E = s
	goto c
A:
	if q == 256 {
		ar = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + 1
	T = q
	goto B
}
func Fn7821(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, e, f, d, g, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_ = j
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7889(m, c, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+220)))
	if i&2 != 0 {
		goto d
	}
e:
	e = c + 288
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto f
	}
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+396))
	m.StepsLeft = a - 1
	Fn7779(m, c, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+396)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(c)+392))
	m.StepsLeft = a - 1
	Fn7779(m, c, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+400))
	m.StepsLeft = a - 1
	Fn7779(m, c, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+404))
	m.StepsLeft = a - 1
	Fn7779(m, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+400)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+392)) = 0
	v = *(*int32)(unsafe.Add(b, uint32(c)+728))
	m.StepsLeft = a - 1
	Fn7779(m, c, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+728)) = 0
	x = *(*int32)(unsafe.Add(b, uint32(c)+580))
	m.StepsLeft = a - 1
	Fn7779(m, c, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+580)) = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)+420))
	m.StepsLeft = a - 1
	Fn7779(m, c, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+420)) = 0
	m.StepsLeft = a - 1
	Fn7778(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	j = Fn6317(m, c+232)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	d = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn7779(m, c, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto g
	}
	goto c
	goto c
}
func Fn7954(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, g, h, b, i, j, c, k, l float64
	if base.F64_gt(l0, float64(2)) != 0 {
		l = float64(0)
	} else {
		d = float64(0)
		if base.F64_le(l0, d) != 0 {
			e = d
		} else {
			e = base.F64_mul(base.F64_mul(l0, base.F64_mul(l0, l0)), float64(6))
		}
		f = float64(0)
		a = base.F64_add(l0, float64(2))
		if base.F64_le(a, f) != 0 {
			g = f
		} else {
			g = base.F64_mul(a, base.F64_mul(a, a))
		}
		h = float64(0)
		b = base.F64_add(l0, float64(1))
		if base.F64_le(b, h) != 0 {
			i = h
		} else {
			i = base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), float64(4))
		}
		j = float64(0)
		c = base.F64_add(l0, float64(-1))
		if base.F64_le(c, j) != 0 {
			k = j
		} else {
			k = base.F64_mul(base.F64_mul(c, base.F64_mul(c, c)), float64(4))
		}
		l = base.F64_mul(base.F64_sub(base.F64_add(e, base.F64_sub(g, i)), k), float64(0.1666666716337204))
	}
	return l
}
func Fn7966(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, I, p, q, J, K, L, N, d, D, e, O, r, s, P float64
	var Q, R, S, f, E, g, T, t, u, U, V, W, X, h, F, G float64
	var i, Y, v, w, Z, aa, ab, ac, j, H, x float64
	var ad, k, y, ae, af, l, z, ag, ah, n, A, ai, aj, o, B, ak int32
	C = float64(0)
	if base.F64_lt(l0, float64(-3)) != 0 {
		x = C
		goto e
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(l0, float64(3)) == 0 {
		x = C
		goto e
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto g
	}
	F = float64(1)
h:
	G = base.F64_div(l0, float64(3))
	if base.F64_ne(G, float64(0)) != 0 {
		goto i
	}
	H = float64(1)
j:
	x = base.F64_mul(F, H)
e:
	m.StepsLeft = a
	return x
f:
	c = base.F64_mul(l0, float64(-3.141592653589793))
	ad = m.G0
	k = ad - 16
	m.G0 = k
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto k
	}
	if 2146435072 <= uint32(y) {
		goto l
	}
	m.StepsLeft = a - 1
	ae = Fn10509(m, c, k)
	b = m.M
	a = m.StepsLeft
	p = *(*float64)(unsafe.Add(b, uint32(k)+8))
	q = *(*float64)(unsafe.Add(b, uint32(k)))
	switch ae&3 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	m.StepsLeft = a - 1
	J = Fn10510(m, q, p, 1)
	b = m.M
	a = m.StepsLeft
	d = J
a:
	m.G0 = k + 16
	D = base.F64_div(l0, float64(-3))
	if base.F64_ne(D, float64(0)) != 0 {
		goto p
	}
	E = float64(1)
q:
	m.StepsLeft = a
	return base.F64_mul(base.F64_div(d, c), E)
k:
	if uint32(y) < 1045430272 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn10510(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	d = I
	goto a
l:
	d = base.F64_sub(c, c)
	goto a
o:
	m.StepsLeft = a - 1
	N = Fn10508(m, q, p)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(N)
	goto a
n:
	m.StepsLeft = a - 1
	L = Fn10510(m, q, p, 1)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(L)
	goto a
m:
	m.StepsLeft = a - 1
	K = Fn10508(m, q, p)
	b = m.M
	a = m.StepsLeft
	d = K
	goto a
p:
	e = base.F64_mul(D, float64(3.141592653589793))
	af = m.G0
	l = af - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto r
	}
	if 2146435072 <= uint32(z) {
		goto s
	}
	m.StepsLeft = a - 1
	ag = Fn10509(m, e, l)
	b = m.M
	a = m.StepsLeft
	r = *(*float64)(unsafe.Add(b, uint32(l)+8))
	s = *(*float64)(unsafe.Add(b, uint32(l)))
	switch ag&3 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	m.StepsLeft = a - 1
	P = Fn10510(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	f = P
b:
	m.G0 = l + 16
	E = base.F64_div(f, e)
	goto q
r:
	if uint32(z) < 1045430272 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn10510(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	f = O
	goto b
s:
	f = base.F64_sub(e, e)
	goto b
v:
	m.StepsLeft = a - 1
	S = Fn10508(m, s, r)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(S)
	goto b
u:
	m.StepsLeft = a - 1
	R = Fn10510(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(R)
	goto b
t:
	m.StepsLeft = a - 1
	Q = Fn10508(m, s, r)
	b = m.M
	a = m.StepsLeft
	f = Q
	goto b
g:
	g = base.F64_mul(l0, float64(3.141592653589793))
	ah = m.G0
	n = ah - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto w
	}
	if 2146435072 <= uint32(A) {
		goto x
	}
	m.StepsLeft = a - 1
	ai = Fn10509(m, g, n)
	b = m.M
	a = m.StepsLeft
	t = *(*float64)(unsafe.Add(b, uint32(n)+8))
	u = *(*float64)(unsafe.Add(b, uint32(n)))
	switch ai&3 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = a - 1
	U = Fn10510(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	h = U
c:
	m.G0 = n + 16
	F = base.F64_div(h, g)
	goto h
w:
	if uint32(A) < 1045430272 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn10510(m, g, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	h = T
	goto c
x:
	h = base.F64_sub(g, g)
	goto c
A:
	m.StepsLeft = a - 1
	X = Fn10508(m, u, t)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(X)
	goto c
z:
	m.StepsLeft = a - 1
	W = Fn10510(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(W)
	goto c
y:
	m.StepsLeft = a - 1
	V = Fn10508(m, u, t)
	b = m.M
	a = m.StepsLeft
	h = V
	goto c
i:
	i = base.F64_mul(G, float64(3.141592653589793))
	aj = m.G0
	o = aj - 16
	m.G0 = o
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(B) {
		goto C
	}
	m.StepsLeft = a - 1
	ak = Fn10509(m, i, o)
	b = m.M
	a = m.StepsLeft
	v = *(*float64)(unsafe.Add(b, uint32(o)+8))
	w = *(*float64)(unsafe.Add(b, uint32(o)))
	switch ak&3 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	m.StepsLeft = a - 1
	Z = Fn10510(m, w, v, 1)
	b = m.M
	a = m.StepsLeft
	j = Z
d:
	m.G0 = o + 16
	H = base.F64_div(j, i)
	goto j
B:
	if uint32(B) < 1045430272 {
		j = i
		goto d
	}
	m.StepsLeft = a - 1
	Y = Fn10510(m, i, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	j = Y
	goto d
C:
	j = base.F64_sub(i, i)
	goto d
F:
	m.StepsLeft = a - 1
	ac = Fn10508(m, w, v)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(ac)
	goto d
E:
	m.StepsLeft = a - 1
	ab = Fn10510(m, w, v, 1)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(ab)
	goto d
D:
	m.StepsLeft = a - 1
	aa = Fn10508(m, w, v)
	b = m.M
	a = m.StepsLeft
	j = aa
	goto d
}
func Fn8027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, f, q, r, s, t, u, v, h, w, x, y, z, A int32
	var b, i, B, j, C, k, D, E, F, G, l, H, I, n, J, o int32
	var K, p, L, N, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g - 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if e < q {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if r < e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if d < s {
		b = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if t < d {
		b = f
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if u != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y+e<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+d))))
	b = A
c:
	i = b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != C {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D == k {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	switch F {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
a:
	return i
d:
	return -1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<(uint(h)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(w+d<<(uint(h)%32))))
	i = x
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = E + 1
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = N + 2
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p < L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	c = 1
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = I + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n < J {
		goto a
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	c = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = G + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l < H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	c = 4
	goto b
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, t, g, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D int32
	e = 12717112
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[141])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0-23))))
	if k != 0 {
		goto b
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-7))))
	if t != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (B - i) >> 4
	m.StepsLeft = b - 1
	C = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
b:
	f = *(*int32)(unsafe.Add(a, _consts[141]))
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	if f == l {
		goto f
	}
	c = f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	q = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	r = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	s = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = s + 16
	goto c
f:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[141]))
		c = o
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[141]))
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	if g == u {
		goto h
	}
	d = g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	h = 16
	y = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	z = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	A = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = A + h
	goto e
h:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[141]))
	d = w
	goto i
}
func Fn8048(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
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
	Fn726(m, l1, 8495145, 10, 8691927)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8408928, 16, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409000, 16, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8408909, 18, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409182, 12, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409170, 11, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409092, 12, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409105, 11, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409117, 11, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409079, 12, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409093, 11, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409195, 12, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8409017, 16, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn723(m, l1, 8408772, 32, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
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
}
func Fn8086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, e, v, w, x, i, y, j, z, k, A, B, l, n, C int32
	var o, h, D, E, F, G, p, f, H, q, r, I, s, t, J, K int32
	var g, L, c int32
	d = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4986(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 4157
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4158
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4159
	c = g
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch v - 6 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 10 {
		goto i
	}
	o = l0
	h = l
j:
	switch h {
	case 0:
		p = 8510066
		goto d
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	G = Fn667(m, h)
	a = m.M
	b = m.StepsLeft
	f = G
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn678(m, l1, 8499341, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto b
e:
	m.StepsLeft = b - 1
	J = Fn8085(m, s, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto b
n:
	q = 0
	m.StepsLeft = b - 1
	r = Fn3160(m, k, 8607238, 8, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r == 0 {
		c = d
		goto b
	}
	s = r
	t = 1
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = j + 16
	m.StepsLeft = b - 1
	A = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	if z == A {
		goto n
	}
	m.StepsLeft = b - 1
	Fn678(m, l1, 8447607, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = d
	goto b
h:
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	x = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	i = Fn86(m, l0, 8508221, w, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	s = i
	t = 0
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = C
	goto j
d:
	f = p
	goto c
l:
	p = 8535465
	goto d
k:
	f = 8542427
	goto c
m:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = F + 16
	goto c
}
func Fn8180(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, l, g, e, h, f, i, n, t, u, o, v, d, p, q int32
	var w, x, y, r, j, s, z, A int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 16 {
			break
		}
		j = l0 + c
		s = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
		*(*uint8)(unsafe.Add(b, uint32(j+16))) = uint8(s)
		z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
		A = s ^ z
		*(*uint8)(unsafe.Add(b, uint32(j+32))) = uint8(A)
		c = c + 1
		continue
		break
	}
	k = 0
	g = k
	h = k
	l = g
	e = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(e&255) <= 17 {
			f = 0
			i = l
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if f != 48 {
					n = l0 + f
					t = int32(*(*uint8)(unsafe.Add(b, uint32(i&255)+uint32(_consts[143]))))
					u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
					o = t ^ u
					*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(o)
					f = f + 1
					i = o
					continue
				}
				break
				break
			}
			g = i + e
			h = e + 1
			l = g
			e = h
			continue
		}
		break
		break
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	d = 0
	p = v
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 16 {
			q = d + (l0 + 48)
			w = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
			x = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
			y = int32(*(*uint8)(unsafe.Add(b, uint32(x^p&255)+uint32(_consts[143]))))
			r = w ^ y
			*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(r)
			d = d + 1
			p = r
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn8247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, g, d, p, i, q, r, s, j, e, h, k, t, l, f int32
	var u, v, w, x, y, z, n int32
	var B, C, A int64
	o = 0
	B = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+68)))
	C = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+64)))
	A = 32
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = base.I64_rotr(B|C<<(uint(A)%64)+base.I64_extend_i32_u(l2)<<3, A)
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + c
	if uint32(g) <= 31 {
		if l2 == 0 {
			n = g
		} else {
			base.MemoryCopy(m, l0+c+73, l1, l2)
			n = g
		}
	} else {
		d = g & 31
		if c != 0 {
			p = l0 + 73
			i = 32 - c
			if i != 0 {
				base.MemoryCopy(m, c+p, l1, i)
			} else {
			}
			q = i
			r = p
			s = 0
		} else {
			q = o
			r = o
			s = 1
		}
		e = s
		k = q
		l = r
		j = e
		h = k
		t = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if j == 0 {
				f = -32
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f != 0 {
						u = *(*int32)(unsafe.Add(b, uint32(t+f+32)))
						v = 16711935
						*(*int32)(unsafe.Add(b, uint32(l0+f - -64))) = base.I32_rotr(u&v, int32(8)) | base.I32_rotr(u, int32(24))&v
						f = f + 4
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn8249(m, l0)
				b = m.M
				a = m.StepsLeft
				w = 32
				m.StepsLeft = a - 1
				Fn10581(m, l0+w, w)
				b = m.M
				a = m.StepsLeft
				e = 1
				j = e
				continue
			}
			x = h + 32
			if uint32(x) <= uint32(l2) {
				e = 0
				k = x
				l = l1 + h
				j = e
				h = k
				t = l
				continue
			}
			break
			break
		}
		y = l0 + 73
		if d != 0 {
			base.MemoryCopy(m, y, l1+h, d)
		} else {
		}
		z = 32 - d
		if z != 0 {
			base.MemoryFill(m, y+d, int32(0), z)
		} else {
		}
		n = d
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(n)
	m.StepsLeft = a
	return
}
func Fn8254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, g, e, s, j, t, u, v, k, f, h, l, w, n, G int32
	var i, c, o, x, y, z, H, p, A, B, C, D, E, F, q int32
	var I int64
	r = 0
	I = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = I + base.I64_extend_i32_u(l2)<<3
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + d
	if uint32(g) <= 31 {
		if l2 == 0 {
			q = g
		} else {
			base.MemoryCopy(m, l0+d+73, l1, l2)
			q = g
		}
	} else {
		e = g & 31
		if d != 0 {
			s = l0 + 73
			j = 32 - d
			if j != 0 {
				base.MemoryCopy(m, d+s, l1, j)
			} else {
			}
			t = j
			u = s
			v = 0
		} else {
			t = r
			u = r
			v = 1
		}
		f = v
		l = t
		n = u
		k = f
		h = l
		w = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k == 0 {
				G = m.G0
				i = G - 32
				m.G0 = i
				c = -32
				o = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if c != 0 {
						x = 32
						y = *(*int32)(unsafe.Add(b, uint32(w+c+x)))
						*(*int32)(unsafe.Add(b, uint32(c+i+x))) = y
						z = l0 + c - -64
						H = *(*int32)(unsafe.Add(b, uint32(z)))
						p = H + o
						A = y + p
						*(*int32)(unsafe.Add(b, uint32(z))) = A
						if p != 0 {
							B = 0
						} else {
							B = o
						}
						if uint32(A) < uint32(p) {
							C = 1
						} else {
							C = B
						}
						c = c + 4
						o = C
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn8256(m, l0, i)
				b = m.M
				a = m.StepsLeft
				m.G0 = i + 32
				f = 1
				k = f
				continue
			}
			D = h + 32
			if uint32(D) <= uint32(l2) {
				f = 0
				l = D
				n = l1 + h
				k = f
				h = l
				w = n
				continue
			}
			break
			break
		}
		E = l0 + 73
		if e != 0 {
			base.MemoryCopy(m, E, l1+h, e)
		} else {
		}
		F = 32 - e
		if F != 0 {
			base.MemoryFill(m, E+e, int32(0), F)
		} else {
		}
		q = e
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(q)
	m.StepsLeft = a
	return
}
func Fn8298(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, l, h, i, j, n int32
	var d, k int64
	e = 0
	base.MemoryFill(m, l0, e, int32(88))
	if l1 == e {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4501(m, l1, 8595691, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 10 {
		goto b
	}
	h = c
	i = f
c:
	if i == 4 {
		goto d
	}
	j = 0
	m.StepsLeft = b - 1
	Fn10345(m, j, 8192, 8680515, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6983438078262162902
	k = 7046029288634856825
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	m.StepsLeft = b
	return
d:
	d = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d - 4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d + 6983438078262162902
	k = d + 7046029288634856825
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = l
	goto c
e:
	m.StepsLeft = b
	return
}
func Fn8309(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, l, e, n, g, J, d, o, f, K, L, p, N, O, P, k int32
	var q, Q, R, i, h, r, s, t, u, v, S int32
	var w, T, j, U, V, x, y, W, X, z, Y, A, Z, aa, ab, c int64
	var B, C, D, E, F, G, H int64
	_ = O
	I = m.G0
	l = -64
	e = I + l
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if n != 0 {
		g = n
	} else {
		g = l1 - l
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(w) {
		J = m.G0
		d = J + -64
		m.G0 = d
		o = 64
		base.MemoryCopy(m, e, l1, o)
		f = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(o) <= uint32(f) {
			K = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(d))) = K
			L = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			p = l1 + 256
			N = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			O = Fn8315(m, e, d, L, p, int32(uint32(f-1)>>6), g, N)
			a = m.M
			b = m.StepsLeft
			P = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			q = p + P + -64
		} else {
			k = 64 - f
			if k != 0 {
				base.MemoryCopy(m, d, l1+f+448, k)
			} else {
			}
			if f != 0 {
				base.MemoryCopy(m, k+d, l1+256, f)
			} else {
			}
			q = d
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		m.StepsLeft = b - 1
		Fn8322(m, e, q, g+Q-7)
		a = m.M
		b = m.StepsLeft
		m.G0 = d - -64
		T = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		R = m.G0
		i = R - 16
		m.G0 = i
		j = T * -7046029288634856825
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 64 {
				r = g + 11 + h
				s = 8
				U = *(*int64)(unsafe.Add(a, uint32(r+s)))
				t = e + h
				V = *(*int64)(unsafe.Add(a, uint32(t+s)))
				x = U ^ V
				y = 0
				W = *(*int64)(unsafe.Add(a, uint32(r)))
				X = *(*int64)(unsafe.Add(a, uint32(t)))
				z = W ^ X
				m.StepsLeft = b - 1
				Fn10625(m, i, x, y, z, y)
				a = m.M
				b = m.StepsLeft
				Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
				j = Y ^ x*z + j
				h = h + 16
				continue
			}
			break
			break
		}
		m.G0 = i + 16
		A = (int64(uint64(j)>>37) ^ j) * 1609587791953885689
		c = int64(uint64(A)>>32) ^ A
	} else {
		u = l1 + 256
		v = base.I32_wrap_i64(w)
		S = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if S != 0 {
			Z = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			m.StepsLeft = b - 1
			aa = Fn8312(m, u, v, Z, 10879296)
			a = m.M
			b = m.StepsLeft
			c = aa
		} else {
			m.StepsLeft = b - 1
			ab = Fn8312(m, u, v, 0, g)
			a = m.M
			b = m.StepsLeft
			c = ab
		}
	}
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = c<<(uint(B)%64) | c&C<<(uint(D)%64) | (c&E<<(uint(F)%64) | c&G<<(uint(H)%64)) | (int64(uint64(c)>>(uint(H)%64))&G | int64(uint64(c)>>(uint(F)%64))&E | (int64(uint64(c)>>(uint(D)%64))&C | int64(uint64(c)>>(uint(B)%64))))
	m.G0 = e - -64
	m.StepsLeft = b
	return
}
func Fn8386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, f, s, t, u, v, w, g, d, h, i, x, e, j int32
	var y, z, A, B, k, C, D, E, F, G, l, H, I, J, n, K int32
	var o, L, p int32
	_ = u
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn8385(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = l0 - 12
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4364(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 16
	d = c - g
	h = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	i = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0-i)))
	*(*int32)(unsafe.Add(a, uint32(c-i))) = x
	e = c - 12
	m.StepsLeft = b - 1
	j = Fn8360(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, k, C, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+36))
	m.StepsLeft = b - 1
	n = Fn4986(m, 1, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-4))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if o == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if p == 0 {
		goto b
	}
	base.MemoryCopy(m, n, o, p)
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	u = Fn506(m, t, 8403633, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn8361(m, l, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return c
}
func Fn8400(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, j, d, k, l, b, n, f, o, p, q, r, s, g, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if i&1 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[145]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	b = Fn4990(m, (k-int32(uint32(l^-1)>>30)&1)<<4+48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	if b != 0 {
		goto e
	}
	g = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if b != 0 {
		h = 0
		goto g
	}
h:
	h = -1
g:
	m.StepsLeft = c
	return h
b:
	m.StepsLeft = c - 1
	e = Fn4506(m)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	o = *(*int32)(unsafe.Add(a, uint32(d)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	m.StepsLeft = c - 1
	Fn4368(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if q&64 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10388308
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b+s<<4+40))) = 0
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	g = 776
	goto f
}
func Fn8456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, h, o, p, d, e, f, g, i, q, r, s, t int32
	var u, v, j, w, x int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	h = l1 << 2
	m.StepsLeft = c - 1
	o = Fn8421(m, l2, b+12, b+8, h)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	d = l0
	e = l1
	f = h - 4
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = x
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	m.StepsLeft = c - 1
	Fn8668(m, -1, 4508, l2)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c - 1
	u = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
f:
	j = 4
	d = d + j
	e = e - 1
	f = f - j
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 4
	goto f
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, i, n, o, d, e, f, g, h, p, q, r, s int32
	var t, u, v, w int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	i = l1 << 1
	m.StepsLeft = c - 1
	n = Fn8421(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	d = l0
	e = l1
	f = i - 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(h) <= 65535 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	m.StepsLeft = c - 1
	Fn8668(m, h, 4513, l2)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	m.StepsLeft = c - 1
	t = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
f:
	d = d + 4
	e = e - 1
	f = f - 2
	goto c
e:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 2
	goto f
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, v, l, n, d, c, b, o, w, x, p, y, z, q, r int32
	var s, g, t, u, A, f, h, i, B int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = v & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			o = -1
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			p = w<<16 | x<<24
			y = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			q = p | (y | z<<8)
			if 4294965248 <= uint32(q-57344) {
				r = o
			} else {
				r = q
			}
			if 1114112 <= uint32(p) {
				s = o
			} else {
				s = r
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		t = 0
		if base.B2i32(g&3 == t)|base.B2i32(uint32(j) <= uint32(b)) == t {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = u + A
			h = b + 4
			i = u
		} else {
			f = n
			h = b
			i = g
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn8464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, v, l, n, d, c, b, o, w, x, p, y, z, q, r int32
	var s, g, t, u, A, f, h, i, B int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = v & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			o = -1
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			p = w<<24 | x<<16
			y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			q = p | (y | z<<8)
			if 4294965248 <= uint32(q-57344) {
				r = o
			} else {
				r = q
			}
			if 1114112 <= uint32(p) {
				s = o
			} else {
				s = r
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		t = 0
		if base.B2i32(g&3 == t)|base.B2i32(uint32(j) <= uint32(b)) == t {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = u + A
			h = b + 4
			i = u
		} else {
			f = n
			h = b
			i = g
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn8663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, h, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, c, A int32
	f = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if base.B2i32(d == 63)|base.B2i32(e != 1) == f {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = 0
	switch e - 1 {
	case 0:
		goto c
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = f
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = e
	A = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = A + 1
	m.StepsLeft = a
	return c
c:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = 63
	goto c
h:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
	goto a
i:
	m.StepsLeft = a - 1
	s = Fn8664(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = s
	goto a
d:
	c = -1
	goto a
f:
	if l0 == -1 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn8662(m, l1, 8686487)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if 0 <= q {
		goto i
	}
	goto d
g:
	if l0 != -1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
	goto a
j:
	m.StepsLeft = a - 1
	h = Fn8662(m, l1, 8399583)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn8664(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g < 0 {
		c = g
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn8662(m, l1, 8664704)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn8698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, g, l, h, n, e, d, o, p, i, q int32
	var j int64
	f = *(*int32)(unsafe.Add(a, _consts[146]))
	if f != 0 {
		goto d
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, _consts[147])) = j
	*(*int64)(unsafe.Add(a, _consts[148])) = j
	*(*int32)(unsafe.Add(a, _consts[149])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[150]))
	if c != 0 {
		goto f
	}
g:
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(e)
	*(*uint16)(unsafe.Add(a, _consts[152])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[153])) = e
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(e)
	d = *(*int32)(unsafe.Add(a, _consts[155]))
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int64)(unsafe.Add(a, _consts[146])) = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[150])) = 0
	goto g
j:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	i = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[155])) = 0
	goto i
}
func Fn8699(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, e, l, n, o, p, q, r, s int32
	var t int32
	_ = l
	f = m.G0
	c = f - 352
	m.G0 = c
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8408891
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = 8594288
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+80)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8511281
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8550564
	m.StepsLeft = a - 1
	Fn1396(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8491703
	j = int32(*(*uint8)(unsafe.Add(b, _consts[156])))
	if j != 0 {
		goto b
	}
	d = 8593894
c:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+36)) = 8589934595
	e = c + 96
	m.StepsLeft = a - 1
	l = Fn880(m, e, 256, 8603209, c+32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8494732
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8686231
	m.StepsLeft = a - 1
	Fn1394(m, 1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1449(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 352
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	d = 8594288
	goto c
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, h, o, f, g, p, i, j, k, c, d, q, l, r, s int32
	var t, u, v, w int32
	if l2 != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a
	return n
d:
	h = l0 + 16
	o = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	f = o & 7
	if f != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn8743(m, h, e, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(l3 == 11238336)|base.B2i32(uint32(l1) < uint32(e)) != 0 {
		goto d
	}
	goto c
e:
	g = l1 * f
	if uint32(e) <= uint32(g) {
		goto f
	}
	i = h + g
	j = l2 * f
	k = e - g
	if uint32(j) < uint32(k) {
		goto g
	}
	c = k
h:
	if 2 <= uint32(c) {
		goto i
	}
	if c == 0 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = *(*int32)(unsafe.Add(b, uint32(t<<2)+uint32(_consts[157])))
	m.StepsLeft = a
	return u
f:
	p = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a
	return p
g:
	c = j
	goto h
i:
	m.StepsLeft = a - 1
	d = Fn4981(m, c, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto k
	}
l:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l))) = uint8(r)
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
k:
	base.MemoryCopy(m, l, i, c)
	goto l
j:
	s = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a
	return s
}
func Fn8768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var p, b, g, q, r, h, i, s, t, u, j, d, k, v, l, w int32
	var x, y, n, e, o, z, A, f int32
	p = m.G0
	b = p - 544
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+540)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	g = *(*int32)(unsafe.Add(c, uint32(l2)+40))
	if g != 0 {
		goto e
	}
	h = b + 16
	i = 8
	s = *(*int32)(unsafe.Add(c, uint32(l2)+32))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+540, h, i, b+i)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = t + 1
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = j - 1
	if k == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(c, uint32(d)))
	if A != -1 {
		j = k
		d = d + 4
		goto f
	}
c:
	f = 0
d:
	m.G0 = b + 544
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a - 1
	q = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = q
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(c, uint32(b)+540))
	if v == 0 {
		f = 1
		goto d
	}
	l = b + 16
	w = *(*int32)(unsafe.Add(c, uint32(l2)+32))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+540, l, 128, b+8)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x + 1
	e = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n - 1
	if o == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(c, uint32(e)))
	if z != -1 {
		n = o
		e = e + 4
		goto g
	}
	goto c
	goto c
}
func Fn8857(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, c, B, C, D, l, E, F, e, G, H, I, n, J, i int32
	var K, L, N, o, O, f, d, P, p, q, j, k, r, s, Q, R int32
	var t, g, u, h, v, w, S, x, T, y int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741824 <= uint32(B) {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		e = l
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn4383(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
c:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c-29))))
	if G&1 != 0 {
		goto f
	}
	n = c - 56
	J = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	i = Fn4508(m, J+1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4571(m, i, e, 303)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c-47))))
	if N != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = *(*int32)(unsafe.Add(b, _consts[158]))
	if f != d {
		goto i
	}
	x = d
j:
	m.StepsLeft = a - 1
	Fn8813(m, x, 8561274, 7, i, n)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = i
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	C = Fn4381(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto c
f:
	m.StepsLeft = a - 1
	H = Fn4533(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = H
	goto k
g:
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	O = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(o))) = O + 1
	goto h
i:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if P&1 != 0 {
		goto l
	}
	t = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(g == d)
	if g == d {
		h = u
		goto b
	}
	if g != 0 {
		t = g
		goto m
	}
	h = u
b:
	v = h
n:
	if v&1 != 0 {
		goto o
	}
	w = 12722640
p:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	x = S
	goto j
l:
	p = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if p == 0 {
		goto q
	}
	q = p + 1
	j = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(f)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	if R != d {
		q = k
		j = j + 4
		goto r
	}
	h = s
	goto b
q:
	v = 0
	goto n
o:
	w = 12722636
	goto p
}
func Fn8861(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, o, f, d, A, B, C, D, p, E, q, F, G, H, I int32
	var r, s, J, K, t, L, g, e, k, N, u, h, l, O, P, i int32
	var n, Q, R, j, S, v, T, U, w, x, y, V, W, X int32
	_ = W
	z = m.G0
	c = z - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = o - 56
	m.StepsLeft = a - 1
	d = Fn8817(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	C = Fn709(m, B, 8513353, c+16)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if p < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8860(m, f)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = q - 1
	if q <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	F = Fn8817(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn8862(m, f, F)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	V = *(*int32)(unsafe.Add(b, _consts[159]))
	m.StepsLeft = a - 1
	W = Fn527(m, V, 0, 8560534, c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
h:
	r = o - 36
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == -1 {
		goto i
	}
	t = s
j:
	L = *(*int32)(unsafe.Add(b, _consts[68]))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	e = *(*int32)(unsafe.Add(b, uint32(L+t*12+4)))
	if uint32(e) < uint32(g) {
		goto k
	}
	k = e
l:
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = N & 4
	if u == 0 {
		goto m
	}
	i = e
	n = e<<4 | 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == k {
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q+n))))
	if R != 0 {
		j = i
		goto e
	}
	i = i + 1
	n = n + 16
	goto n
i:
	m.StepsLeft = a - 1
	Fn8831(m, d, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(r)))
	t = K
	goto j
f:
	if y != 3 {
		goto b
	}
	goto c
k:
	k = g
	goto l
d:
	y = 3
	goto f
e:
	S = base.B2i32(uint32(g) <= uint32(j))
	if uint32(g) <= uint32(j) {
		goto o
	}
	v = 2
p:
	if S|u != 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)+16))
	U = *(*int32)(unsafe.Add(b, uint32(T+j*24)+20))
	if U != 0 {
		goto r
	}
	w = 2
s:
	x = w
t:
	y = x
	goto f
m:
	h = e
	l = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == k {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+16))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O+l))))
	if P != 0 {
		j = h
		goto e
	}
	h = h + 1
	l = l + 24
	goto u
o:
	v = 3
	goto p
q:
	x = v
	goto t
r:
	w = 1
	goto s
}
func Fn8863(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, C, D, E, s, t, F, G, u, H, k, d, l, I int32
	var v, g, n, J, K, h, o, L, N, i, w, e, O, x, P, f int32
	var y, z, A, Q, p, B, R, j, S int32
	var T int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 56
	m.StepsLeft = b - 1
	c = Fn8817(m, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto g
	}
	s = q - 36
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto h
	}
	u = t
i:
	H = *(*int32)(unsafe.Add(a, _consts[68]))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(H+u*12+4)))
	if uint32(d) < uint32(k) {
		goto j
	}
	l = d
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = I & 4
	if v != 0 {
		goto l
	}
	h = d
	o = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+o))))
	if N != 0 {
		i = h
		goto d
	}
	h = h + 1
	o = o + 24
	goto m
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn8831(m, c, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	u = G
	goto i
c:
	if e == 0 {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if O != 12 {
		f = e
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if P != 0 {
		f = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
j:
	l = k
	goto k
b:
	e = 0
	goto c
d:
	if uint32(k) <= uint32(i) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != 0 {
		goto o
	}
	e = w + i*24
	goto c
l:
	g = d
	n = d<<4 | 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+n))))
	if K != 0 {
		i = g
		goto d
	}
	g = g + 1
	n = n + 16
	goto p
o:
	e = w + i<<4
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y&65280 == 0 {
		j = f
		goto f
	}
	if y&255 == 10 {
		goto q
	}
	p = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
	j = p
f:
	T = *(*int64)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
	m.StepsLeft = b
	return
q:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if Q == 0 {
		j = A
		goto f
	}
	p = A
	goto r
}
func Fn8929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, d, q, r, s, t, h, u, v, c, w, e, x, i, y int32
	var j, z, k, l, A, B, C, D, n, E, o, f int32
	m.StepsLeft = b - 1
	Fn8930(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(h)+64))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if i&65280 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(j)+64))
	k = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if k != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	n = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n
h:
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if E != 0 {
		goto i
	}
	o = 0
j:
	f = o
c:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	g = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		f = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		f = g
		goto c
	}
	goto e
f:
	l = l0 + 48
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, j, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4647(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	goto g
i:
	o = -1
	goto j
}
func Fn9048(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, h, o, p, j, q, r, c, s, i, f, g, t, k, u int32
	var v, w, x, y, z, l, A, d int32
	e = 0
	n = m.G0
	h = n - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch p {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
		d = e
	}
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
d:
	r = 47
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(r)
	m.StepsLeft = b - 1
	c = Fn9027(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = l0 - -64
	m.StepsLeft = b - 1
	f = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	w = Fn4499(m, c+16, v, h+15, 1, i, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = e
	goto a
c:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8576671, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		d = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	k = g + 16
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(u)
	d = e
	goto a
f:
	base.MemoryCopy(m, k, i, f)
	goto g
}
func Fn9073(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, c, o, p, q, r, s, g, h, i, t, u, e int32
	var f, v, j, w int32
	k = m.G0
	d = k - 4096
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-4148)))
	if o != 1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c-4104))))
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn9048(m, c-4168)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto c
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(c-4156)))
	if g == 0 {
		goto f
	}
	i = g
g:
	m.StepsLeft = b - 1
	t = Fn1419(m, i+16, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(w)
c:
	m.G0 = d + 4096
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	if h == 0 {
		goto d
	}
	i = h
	goto g
h:
	base.MemoryCopy(m, j, d, e)
	goto i
}
func Fn9130(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, p, q, r, f, s, t, u, g, e, v, h, i int32
	var j, w, x, y, k, z, l, A, B int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	p = Fn709(m, o, 8513353, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if r == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t < 0 {
		goto d
	}
	g = l0 + 16
	e = d - 4168
	m.StepsLeft = a - 1
	Fn9095(m, g, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h + 1
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j <= i {
		k = j
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn9097(m, g, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		h = i
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = y
f:
	if k <= 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d-4144))))
	if z&2 != 0 {
		goto b
	}
	l = d - 4088
	A = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = A + 1
	m.StepsLeft = a - 1
	Fn9096(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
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
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8576671, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, i, t, u, j, g, v, d, w, k, x, y, l, z, A int32
	var n, o, B, p, h, C, D, E, F, q, e, G, H, I, r, J int32
	var f int32
	_, _ = t, x
	s = m.G0
	c = s - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if i != 0 {
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	f = r
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
e:
	t = 12723276
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	j = 1
	*(*int32)(unsafe.Add(a, _consts[160])) = u + j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	d = c + 16
	m.StepsLeft = b - 1
	Fn3205(m, i, l1 - -64, v, d, j, c+32, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = -1
	x = 12723276
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = y - 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l != 6 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	f = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	if l == 0 {
		f = k
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 10 {
		goto g
	}
	p = d
	h = n
h:
	switch h {
	case 0:
		q = 8510066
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
	F = Fn667(m, h)
	a = m.M
	b = m.StepsLeft
	e = F
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4472(m, 8590221, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = k
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	h = B
	goto h
d:
	e = q
	goto c
j:
	q = 8535465
	goto d
i:
	e = 8542427
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = E + 16
	goto c
}
func Fn9170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, r, x, y, z, A, s, B, e, k, d, l, C, t, g int32
	var n, D, E, h, o, F, G, i, u, j, f, H, p, v, I, q int32
	var J, K int32
	var L int64
	w = m.G0
	c = w - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	y = Fn709(m, x, 8389199, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	if A != 0 {
		goto f
	}
	e = r + -64
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if uint32(d) < uint32(k) {
		goto g
	}
	l = d
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = C & 4
	if t != 0 {
		goto i
	}
	h = d
	o = d*24 + 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o))))
	if G != 0 {
		i = h
		goto e
	}
	h = h + 1
	o = o + 24
	goto j
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	s = 0
	m.StepsLeft = b - 1
	Fn4470(m, s, 8581311, s)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
d:
	if j == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = *(*int32)(unsafe.Add(a, uint32(p)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	if v&65280 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
g:
	l = k
	goto h
c:
	j = 0
	goto d
e:
	if uint32(k) <= uint32(i) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t != 0 {
		goto n
	}
	j = u + i*24
	goto d
i:
	g = d
	n = d<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+n))))
	if E != 0 {
		i = g
		goto e
	}
	g = g + 1
	n = n + 16
	goto o
n:
	j = u + i<<4
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	goto m
}
func Fn9232(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, f, n, o, g, p, q, r, s, t, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _ = r, y, E, L
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 24
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	g = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	r = Fn4551(m, g, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	v = Fn4508(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4551(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn4385(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn4594(m, G, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	L = Fn4551(m, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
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
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = d + 8
	m.StepsLeft = b - 1
	y = Fn4551(m, x, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if A != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = C
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto g
}
func Fn9253(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, p, q, r, j, s, t, u, v, w, x, y, z, d, g int32
	var f, k, A, l, B, h, C, i, n, D, o, E int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4385(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	j = e - 16
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if 0 <= t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn9250(m, j, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = y
	g = z
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4566(m, c)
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
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	k = d + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 0 {
		goto f
	}
	o = f
g:
	d = d + (x<<1&8 ^ 24)
	g = g - 1
	f = o
	goto d
f:
	l = 4
	B = *(*int32)(unsafe.Add(a, uint32(d+l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(e-12)))
	i = C + f<<(uint(l)%32)
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if n&65280 != 0 {
		goto h
	}
i:
	o = f + 1
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto i
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, l, n, o, e, p, q, r, s, t, c, u, g int32
	var v, w, x, d, y, h, z, A, B, C int32
	var D, E int64
	_ = r
	if l1 == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn9262(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o != 0 {
		goto b
	}
	e = l
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) <= uint32(e) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = t + e<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if u != 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = E
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8398084, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = k
	goto e
f:
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	r = Fn506(m, q, 8560567, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = D
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4646(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn9344(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, d, s, t, u, h, v, w, x, e, i int32
	var y, j, k, f, g, l, z, A, B, C, D, E int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	q = Fn709(m, p, 8607182, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 34, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if j == 0 {
		goto b
	}
	k = 0
	f = k
	g = k
	l = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(g) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	A = *(*int32)(unsafe.Add(a, uint32(z+f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn9343(m, i, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	f = f + 4
	g = g + 1
	l = D
	goto f
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = x
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	h = Fn9342(m, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, d, q, r, s, h, t, u, v, e, i int32
	var w, j, f, g, x, y, z, A, B int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8607182, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch q - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 34, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = 0
	f = j
	g = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if uint32(x) <= uint32(g) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+292))
	z = *(*int32)(unsafe.Add(a, uint32(y+f)))
	m.StepsLeft = b - 1
	Fn9343(m, i, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = f + 8
	g = g + 1
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e = v
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	h = Fn9342(m, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, f, n, g, o, p, q, h, r, s, t, u int32
	var v, d, w, x, y, e int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if i == 2 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	h = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = h
	if h == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	d = 2
	w = v | d
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(w)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	y = x | d
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e
	m.StepsLeft = b
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	k = Fn3143(m, j, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	q = p << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(q)
	goto e
h:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	m.StepsLeft = b - 1
	s = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	m.StepsLeft = b
	return -1
}
func Fn9479(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, ah, ai, C, aj, ak, o, D, al, E, am, an, F, d int32
	var G, ao, ap, p, q, aq, H, r, I, g, h, ar, J, as, at, K int32
	var s, L, t, u, au, av, N, aw, ax, O, i, f, ay, P, Q, v int32
	var w, R, S, az, aA, T, j, U, k, V, aB, W, e, X, aC, aD int32
	var x, y, aE, Y, z, Z, l, n, aF, aa, aG, aH, ab, A, ac, B int32
	var ad, ae int32
	_, _, _ = am, ao, aC
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	ah = Fn709(m, ag, 8632701, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	o = C - ak
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto k
	}
	F = D + 36
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto l
	}
	p = G
m:
	q = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(q+(aq|p)<<2)))
	if H == -1 {
		goto d
	}
	r = H + q
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I == d {
		t = r
		goto e
	}
	g = r
	h = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ar != p) != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != as {
		goto f
	}
	m.StepsLeft = b - 1
	at = Fn10583(m, h+16, d+16, J)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		t = g
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == -1 {
		goto d
	}
	s = K + q
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if L != d {
		g = s
		h = L
		goto n
	}
	t = s
e:
	u = t
o:
	if u != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+32))
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	if i == f {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ay&1 != 0 {
		goto q
	}
	T = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(j == f)
	if j == f {
		k = U
		goto b
	}
	if j != 0 {
		T = j
		goto r
	}
	k = U
b:
	V = k
s:
	if V != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
k:
	al = *(*int32)(unsafe.Add(a, _consts[162]))
	E = 0
	m.StepsLeft = b - 1
	am = Fn527(m, al, E, 8424986, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto a
l:
	m.StepsLeft = b - 1
	ao = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = ap
	goto m
d:
	u = 0
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+106)))
	if av&4 != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	ax = Fn9373(m, N+16, aw)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto u
	}
	O = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
u:
	O = 2
	goto v
g:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	W = aB + 80
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto w
	}
	x = X
x:
	y = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(y+(aE|x)<<2)))
	if Y == -1 {
		goto h
	}
	z = Y + y
	Z = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Z == e {
		B = z
		goto i
	}
	l = z
	n = Z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aF != x) != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != aG {
		goto j
	}
	m.StepsLeft = b - 1
	aH = Fn10583(m, n+16, e+16, aa)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		B = l
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab == -1 {
		goto h
	}
	A = ab + y
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac != e {
		l = A
		n = ac
		goto y
	}
	B = A
i:
	ad = B
z:
	if ad != 0 {
		goto A
	}
	ae = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto a
q:
	P = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if P == 0 {
		goto C
	}
	Q = P + 1
	v = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = Q - 1
	R = 0
	S = base.B2i32(w != R)
	if w == R {
		k = S
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aA = *(*int32)(unsafe.Add(a, uint32(az+v)))
	if aA != f {
		Q = w
		v = v + 4
		goto D
	}
	k = S
	goto b
C:
	V = 0
	goto s
w:
	m.StepsLeft = b - 1
	aC = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = aD
	goto x
h:
	ad = 0
	goto z
A:
	ae = 3
	goto B
}
func Fn9527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, d, b, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, e, f, g, h, F, i, j, k, G, l, H, I, n int32
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	s = Fn3139(m, p, q+r, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	v = Fn3130(m, u, l1, l2)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != l2 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+104))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = D - E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < e {
		goto c
	}
	i = f
	j = g
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = G
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l)+106)))
	I = H | 2
	*(*uint16)(unsafe.Add(a, uint32(l)+106)) = uint16(I)
	n = l2
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return n
a:
	m.StepsLeft = c
	return 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = c - 1
	Fn3058(m, l0, 0, 2, 1, 4, 8715612, d)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = h
	j = F
	goto d
}
func Fn9533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, r, s, h, i, t, u, f, j, v, w, k, l int32
	var x, y, c, z, A, n, B, C, g, D, E, F, d int32
	o = m.G0
	e = o - 16
	m.G0 = e
	p = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if l1 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 4 {
		goto f
	}
	f = h
g:
	if f == 3 {
		goto h
	}
	k = f
i:
	if k == 2 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	y = Fn10572(m, l1+16)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(y != 0)
c:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(c)
	if l5 == 1 {
		goto l
	}
	if s == 13 {
		goto m
	}
	n = q
n:
	if (n^-1|c)&1 == 0 {
		d = -1
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C == 13 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(c)
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
e:
	c = 0
	goto c
b:
	c = 1
	goto c
f:
	i = 4
	m.StepsLeft = b - 1
	t = Fn4695(m, l1+16, i, 8535465, i)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = u
	goto g
h:
	j = 3
	m.StepsLeft = b - 1
	v = Fn4695(m, l1+16, j, 8446402, j)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = w
	goto i
j:
	l = 2
	m.StepsLeft = b - 1
	x = Fn4695(m, l1+16, l, 8495766, l)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto b
	}
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != 13 {
		*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(c)
		goto d
	}
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(c)
	goto d
m:
	n = p
	goto n
o:
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(c)
	D = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if D != 1 {
		d = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if E&8 != 0 {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn4569(m, 12724104, 5373, e+15)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		d = g
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn9605(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, h, o, p, i, q, r, s, t, u, e, v, w int32
	var f, x, d, y, j, z, g, A, B int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if e&1 != 0 {
		goto g
	}
	f = e
h:
	if f != 0 {
		g = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	d = Fn4533(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	g = d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4571(m, A, g, 303)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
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
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto j
	}
k:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8425164, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	if o == p {
		goto d
	}
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto d
g:
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	w = *(*int32)(unsafe.Add(a, uint32(v+e)))
	f = w
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(z+j))) = d
	g = d
	goto c
}
func Fn9652(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, f, g, q, r, h, s, t, u, v, i, w int32
	var x, y, z, d, e, A, j, B, k, C, D int32
	_ = w
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn9651(m, c, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y != 11 {
		e = 2
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	if base.B2i32(d == 2)|base.B2i32(d == 65)|base.B2i32(d == 517) != 0 {
		e = 3
		goto c
	}
	e = 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[169]))
	if q == r {
		goto a
	}
	goto h
f:
	v = *(*int32)(unsafe.Add(a, _consts[169]))
	i = 0
	m.StepsLeft = b - 1
	w = Fn527(m, v, i, 8535992, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9708(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, c, f, o, p, g, q, r, h, s, t, u, v, w int32
	var x, d, y, i, j, k, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if c == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if r == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 11 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if i&65280 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&15 != 8 {
		goto h
	}
	k = 0
i:
	if k == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4651(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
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
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	if f != 0 {
		goto k
	}
l:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	if o == p {
		goto b
	}
	goto l
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8490001, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	w = Fn713(m, c, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	goto g
h:
	k = j & 128
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	m.StepsLeft = b
	return
}
func Fn9738(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, D, g, h, p, E, F, q, G, r, d, s, H int32
	var I, i, j, J, t, k, u, e, f, K, v, L, N, w, l, x int32
	var n, o, y, O, P, Q, z, R, S, T, U, V int32
	_ = H
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	C = Fn709(m, B, 8627875, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if h == 0 {
		goto h
	}
	r = h + 88
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto i
	}
	i = s
j:
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(J|i)<<2)))
	if t == -1 {
		goto c
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == d {
		n = k
		goto d
	}
	e = k
	f = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(K != i) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != L {
		goto e
	}
	m.StepsLeft = b - 1
	N = Fn10583(m, f+16, d+16, v)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		n = e
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto c
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != d {
		e = l
		f = x
		goto k
	}
	n = l
d:
	o = n
l:
	if o == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if O&4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto o
	}
p:
	q = 0
	m.StepsLeft = b - 1
	Fn4470(m, q, 8425164, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, _consts[169]))
	if E == F {
		goto a
	}
	goto p
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g-24))))
	if Q == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(g-32)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, R, 2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
i:
	m.StepsLeft = b - 1
	H = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = I
	goto j
c:
	o = 0
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P != h {
		goto f
	}
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn9740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, c, o, p, q, f, r, s, g, h, t, i, d int32
	var u, v, j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	l = Fn718(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 == 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(e-16))) = c
	*(*int32)(unsafe.Add(a, uint32(e-12))) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 != 0 {
		goto f
	}
	i = l0
g:
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = j
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	goto c
d:
	g = 6
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i = t
	goto g
h:
	j = 6
	goto i
}
func Fn9747(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, p, c, C, e, q, D, E, r, F, G, H, I, J, s, K int32
	var t, u, L, N, f, d, v, O, P, i, j, Q, w, k, x, g int32
	var h, R, y, S, T, z, l, A, n, o, U, V, W int32
	_ = O
	B = m.G0
	p = 16
	c = B - p
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(C-p)))
	if e == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	H = Fn709(m, G, 8627875, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if J&1 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if s == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	t = *(*int32)(unsafe.Add(a, uint32(K+s)))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn711(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto k
	}
	i = v
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(Q|i)<<2)))
	if w == -1 {
		goto e
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == d {
		n = k
		goto f
	}
	g = k
	h = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(R != i) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y != S {
		goto g
	}
	m.StepsLeft = b - 1
	T = Fn10583(m, h+16, d+16, y)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		n = g
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto e
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != d {
		g = l
		h = A
		goto m
	}
	n = l
f:
	o = n
n:
	if o == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn9745(m, U, V, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if q != 0 {
		goto p
	}
q:
	r = 0
	m.StepsLeft = b - 1
	Fn4470(m, r, 8425164, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, _consts[169]))
	if D == E {
		goto b
	}
	goto q
a:
	m.StepsLeft = b
	return
c:
	f = e + 132
	goto d
i:
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u != 0 {
		f = u
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	O = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = P
	goto l
e:
	o = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9749(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, e, d, g, p, q, h, r, s, i, t, u, v int32
	var w, x, j, y, z, f, A, B, C, k, D int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if d == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&268435539 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if i != 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	y = Fn718(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 256
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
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
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto j
	}
k:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[169]))
	if p == q {
		goto a
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t&1 | 2
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(e-32)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
l:
	j = 3
	goto m
h:
	k = 3
	goto i
}
func Fn9767(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, c, n, F, G, o, H, p, I, q, J, r, i, K, s int32
	var e, L, t, u, j, k, v, w, N, O, x, f, y, g, z, P int32
	var d, Q, R, S, T, U, V, W, h, X, Y, A, B, C, D, Z int32
	_ = R
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if c == l {
		goto f
	}
	p = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != p {
		goto g
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c != e {
		goto h
	}
	d = s
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q < 0 {
		goto j
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if U&64 != 0 {
		goto l
	}
	h = d
m:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n != 0 {
		goto n
	}
o:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8425164, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, _consts[169]))
	if F == G {
		goto b
	}
	goto o
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn672(m, B, D, A, 0, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	A = r
	B = p
	C = l
	D = r
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = Y + 16
	B = 3
	C = i
	D = 1
	goto e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto p
	}
	x = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(f == c)
	if f == c {
		g = y
		goto c
	}
	if f != 0 {
		x = f
		goto q
	}
	g = y
c:
	z = g
r:
	if z == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	d = P
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto s
	}
	u = t + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = u - 1
	v = 0
	w = base.B2i32(k != v)
	if k == v {
		g = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		u = k
		j = j + 4
		goto t
	}
	g = w
	goto c
s:
	z = 0
	goto r
j:
	m.StepsLeft = b - 1
	R = Fn4378(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T < 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	V = Fn4372(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto m
}
func Fn9772(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, c, g, o, p, h, q, r, s, t, e, f int32
	var u, v, i, w, x, y, z, A, B, C, D, E, F int32
	_ = E
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if uint32(u) <= uint32(f) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+292))
	i = v + e
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	y = Fn3219(m, w, x, 6)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9581(m, y, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+292))
	D = *(*int32)(unsafe.Add(a, uint32(C+e)))
	m.StepsLeft = b - 1
	E = Fn4537(m, B, D, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = e + 8
	f = f + 1
	goto f
b:
	m.G0 = d + 16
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
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	if o == p {
		goto b
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
}
func Fn9832(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, h, p, f, q, r, s, t, u, g, v, i int32
	var d, e, w, j, x int32
	_ = t
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8627875, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	f = Fn4502(m, 12622680, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4647(m, g+32)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	d = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto d
	}
e:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h-16))) = f
	*(*int64)(unsafe.Add(a, uint32(h-12))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	t = Fn527(m, s, 0, 8406245, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, j, i, d)
	goto e
}
func Fn9837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, h, q, r, i, s, t, u, j, v, w int32
	var d, f, x, e, y, z, A, B, C, D, E, k int32
	_ = D
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	j = *(*int32)(unsafe.Add(a, _consts[171]))
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = w
	f = v * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if x == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if z != g {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9621(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	D = Fn4537(m, B, C, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	k = 24
	d = d + k
	f = f - k
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto h
	}
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8425164, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, _consts[169]))
	if q == r {
		goto b
	}
	goto d
	goto d
}
func Fn9846(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, h, r, i, f, s, t, g, u, v, w, x int32
	var j, k, d, e, y, l, z int32
	_ = w
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	p = Fn709(m, o, 8627875, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 12712716
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	t = Fn10589(m, s, r+16)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		i = f
		goto c
	}
	g = f + 8
e:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	d = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h-16))) = g
	*(*int64)(unsafe.Add(a, uint32(h-12))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = 0
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	w = Fn527(m, v, 0, 8406240, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn9855(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, U, A, V, W, X, Y, Z, aa, ab, ac, c, B, p int32
	var q, r, C, ad, s, j, D, f, t, E, F, u, v, w, G, ae int32
	var x, k, H, g, y, I, J, af, h, z, l, K, L, N, O, P int32
	var Q, R, i, n, o, ag, ah, ai, aj, ak, e, al, am, an int32
	var ao, ap int64
	_ = X
	S = m.G0
	d = S - 112
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A-24))))
	if V != 10 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if Z == 0 {
		goto g
	}
h:
	c = d + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c))) = -1167088121787636991
	B = 32
	p = A - B
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = r + B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad + base.B2i32(uint32(C) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	j = 64 - s
	if uint32(q) < uint32(j) {
		goto i
	}
	D = d + 48
	if j != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1531(m, c, D)
	a = m.M
	b = m.StepsLeft
	f = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f+63) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1531(m, c, p+f)
	a = m.M
	b = m.StepsLeft
	f = f - -64
	goto l
a:
	m.G0 = d + 112
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	W = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	X = Fn506(m, W, 8425750, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	aa = Fn1513(m, 12724497, 16, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == -1 {
		goto a
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(ac)
	goto h
n:
	u = 12724497
	v = 16
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = w + 128
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae + base.B2i32(uint32(G) < uint32(w)) + 0
	x = int32(uint32(w)>>3) & 63
	k = 64 - x
	if uint32(v) < uint32(k) {
		goto o
	}
	H = d + 48
	if k != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1531(m, c, H)
	a = m.M
	b = m.StepsLeft
	g = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(g+63) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1531(m, c, u+g)
	a = m.M
	b = m.StepsLeft
	g = g - -64
	goto r
c:
	F = q - t
	if F != 0 {
		goto t
	}
u:
	goto n
i:
	t = 0
	E = s
	goto c
j:
	base.MemoryCopy(m, s+D, p, j)
	goto k
m:
	t = f
	E = 0
	goto c
t:
	base.MemoryCopy(m, c+E+28, p+t, F)
	goto u
v:
	af = m.G0
	h = af - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = 16711935
	K = 8
	L = 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_rotr(z&l, K) | base.I32_rotr(z, L)&l
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.I32_rotr(N&l, K) | base.I32_rotr(N, L)&l
	O = 56
	P = int32(uint32(z)>>3) & 63
	if uint32(P) < uint32(O) {
		goto w
	}
	Q = 120
x:
	m.StepsLeft = b - 1
	Fn1528(m, c, 9385152, Q-P)
	a = m.M
	b = m.StepsLeft
	R = 8
	m.StepsLeft = b - 1
	Fn1528(m, c, h+R, R)
	a = m.M
	b = m.StepsLeft
	i = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 20 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn10581(m, c, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	m.StepsLeft = b - 1
	e = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ap
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	goto a
d:
	J = v - y
	if J != 0 {
		goto A
	}
B:
	goto v
o:
	y = 0
	I = x
	goto d
p:
	base.MemoryCopy(m, x+H, u, k)
	goto q
s:
	y = g
	I = 0
	goto d
A:
	base.MemoryCopy(m, c+I+28, u+y, J)
	goto B
w:
	Q = O
	goto x
z:
	n = d + i
	o = c + i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(ak)
	i = i + 4
	goto y
}
func Fn9876(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, F, u, G, e, c, H, f, I, g, J, v, w, j, k int32
	var x, y, K, L, z, h, A, i, B, N, l, C, O, n, o, p int32
	var q, r, P, D, E, Q, R, s, S, T int32
	d = 0
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != t {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	l = c
h:
	C = 1
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 3
	o = e
	p = C
	q = O + 16
	r = 0
c:
	m.StepsLeft = b - 1
	Fn672(m, n, p, q, r, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	D = f - 32
	E = f - 12
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if Q != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	T = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	m.StepsLeft = b
	return
f:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		n = t
		o = d
		p = d
		q = d
		r = 0
		goto c
	}
d:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g == c {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto k
	}
	z = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(h == c)
	if h == c {
		i = A
		goto b
	}
	if h != 0 {
		z = h
		goto l
	}
	i = A
b:
	B = i
m:
	if B != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[173]))
	l = N
	goto h
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto n
	}
	w = v + 1
	j = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		i = y
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	L = *(*int32)(unsafe.Add(a, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto o
	}
	i = y
	goto b
n:
	B = 0
	goto m
i:
	n = 9
	o = e
	p = C
	q = d
	r = 18
	goto c
j:
	m.StepsLeft = b - 1
	Fn4647(m, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn9928(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, d, p, e, f, q, r, g, s, t, u int32
	var v, w, x, h, y, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8627875, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[174]))
	if o != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[175]))
	if e == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if r == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, _consts[177]))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12724756, t, c+12, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y&64 != 0 {
		goto g
	}
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	m.StepsLeft = b - 1
	Fn4470(m, d, 8532919, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8471724, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn10345(m, g, 2, 8501832, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	i = 6
	goto h
}
func Fn9932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, e, q, f, g, r, s, h, t, i, u, v int32
	var j, w, d, x, y, z, A, B, C, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[174]))
	if p != 2 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[175]))
	if f == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if s == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32) int32)(m, 12724756)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto i
	}
	k = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8532919, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8471724, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 0
	m.StepsLeft = b - 1
	Fn10345(m, h, 2, 8701039, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn9940(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v&64 != 0 {
		goto k
	}
	j = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto b
k:
	j = 6
	goto l
g:
	y = *(*int32)(unsafe.Add(a, _consts[178]))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A + 16
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8690186, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	k = 6
	goto j
}
func Fn9940(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, f, u, v, w, j, c, x, l, g, d, k, h, i, n int32
	var y, o, p, q, r, z, A, s int32
	e = 0
	t = m.G0
	f = t - 256
	m.G0 = f
	u = *(*int32)(unsafe.Add(b, _consts[180]))
	m.StepsLeft = a - 1
	v = Fn1513(m, f, u, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto b
	}
	s = e
c:
	m.G0 = f + 256
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, _consts[180]))
	m.StepsLeft = a - 1
	c = Fn4978(m, j&-8+24)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	l = -1
	g = int32(*(*int8)(unsafe.Add(b, _consts[181])))
	d = e
	k = e
	h = f
	i = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = c + i
	if i == j {
		A = 0
		*(*uint8)(unsafe.Add(b, uint32(n+16))) = uint8(A)
		s = c
		goto c
	}
	if d < g {
		goto e
	}
	o = d
	p = k
	q = h
f:
	r = p & 65535
	z = int32(*(*uint8)(unsafe.Add(b, uint32(r&int32(int64(l<<(uint(g)%32))^int64(l)))+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(b, uint32(n+16))) = uint8(z)
	d = o - g
	k = int32(uint32(r) >> (uint(g) % 32))
	h = q
	i = i + 1
	goto d
e:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = d + 8
	p = int32(int64(k) | int64(y<<(uint(d)%32)))
	q = h + 1
	goto f
}
func Fn10022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, k, f, l, n, o, p, q, g, r, h, s, t, u int32
	var i, c int32
	j = m.G0
	e = 16
	d = j - e
	m.G0 = d
	if l5 != e {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[183])))
	if k&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8503201, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	n = *(*int32)(unsafe.Add(b, _consts[174]))
	if n == 2 {
		goto e
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = -1
	goto a
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	r = Fn10596(m, l1+16)
	b = m.M
	a = m.StepsLeft
	if g != r {
		goto f
	}
	if g != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
	i = 0
j:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = i
	c = 0
	goto a
f:
	h = -1
	if l5 == 8 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8447601, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = h
	goto a
g:
	m.StepsLeft = a - 1
	Fn10345(m, 8490734, 8192, 8585420, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto h
i:
	i = l1 + 16
	goto j
}
func Fn10045(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, u, v, e, w, g, h, x, i, j, k, y int32
	var l, n, d, z, o, f, p, A, B, C, D, E, F int32
	q = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 14
	m.StepsLeft = b - 1
	u = Fn709(m, t, 8608506, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if w == 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-72)))
	if i != 0 {
		goto f
	}
g:
	k = 0
	m.StepsLeft = b - 1
	Fn4470(m, k, 8576524, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(e-68)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	m.StepsLeft = b - 1
	C = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.StepsLeft = b - 1
	Fn10046(m, p, E, base.B2i32(B == 2), l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto d
	}
	d = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		goto j
	}
d:
	f = 0
l:
	if f != 0 {
		p = f
		goto c
	}
	goto h
e:
	g = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if g != 0 {
		goto i
	}
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8576524, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		p = j
		goto c
	}
	goto g
k:
	f = d
	goto l
}
func Fn10046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, v, k, f, w, l, c, n, g, o, h, i, p, x, q int32
	var e, y, z, A, r, s, B, C, D, E, F, t, j, G int32
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v != 1 {
		goto b
	}
	k = l0 + 48
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f != 0 {
		goto g
	}
	if l2 == 0 {
		goto e
	}
	l = l0 + 44
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if n == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(n)+8))
	o = 8680781
	if g == o {
		goto i
	}
	if g == 0 {
		goto j
	}
	h = g
	i = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if p != x {
		goto l
	}
	q = 1
	if p != 0 {
		h = h + q
		i = i + q
		goto k
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	z = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if z != 0 {
		goto m
	}
	r = 8762000
n:
	m.StepsLeft = a - 1
	s = Fn6188(m, c, d+15)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10044(m, l3, r, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	if D != 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	l = c + 24
	goto h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn10043(m, l3, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		k = f
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	if l1 == 0 {
		goto b
	}
	t = l0 + 12
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(t)))
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10046(m, j, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = j + 24
	goto o
i:
	e = 1
	goto d
j:
	e = 0
	goto d
l:
	e = 0
	goto d
m:
	A = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = A
	goto n
}
func Fn10070(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, f, n, d, g, o, h, p, q, r, s, i int32
	var t int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto h
	}
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn6187(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4647(m, l0+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto g
n:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto i
o:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	m.StepsLeft = b - 1
	Fn4647(m, l0+48)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto k
l:
	m.StepsLeft = b - 1
	Fn5545(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto m
}
func Fn10120(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, h, i, x, e, y, z, j, k, A, l, f, B, n int32
	var o, C, D, p, q, r, s, t, u, v, E, F, g, G int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn689(m, e, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	p = e
	q = j
	r = 4
f:
	s = 9
	t = r
	u = p
	v = q
g:
	m.StepsLeft = a - 1
	Fn672(m, s, v, 0, t, u)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn10110(m, l1, l, g, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = F
	goto b
d:
	i = 1
	m.StepsLeft = a - 1
	Fn671(m, i, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = i
		t = 0
		u = d
		v = d
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h == 1 {
		g = 0
		goto b
	}
	f = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B == 4 {
		goto j
	}
	o = 2
	m.StepsLeft = a - 1
	C = Fn696(m, f, c+12, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	p = f
	q = o
	r = 0
	goto f
e:
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	l = z
	goto c
j:
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	g = n
	goto b
}
func Fn10121(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, i, v, j, w, f, x, k, l, y, z, n, o, p, q int32
	var A, B, r, s, C, g, h, d, e, D, t, E int32
	u = m.G0
	c = u - 16
	m.G0 = c
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto c
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	y = Fn696(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	n = l
	o = f
	p = 9
f:
	q = 0
	m.StepsLeft = b - 1
	Fn672(m, p, n, q, q, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	s = r - 260
	if uint32(s) <= 151 {
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	h = 8633206
k:
	m.StepsLeft = b - 1
	d = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(E)
	goto g
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = B
	goto b
c:
	j = 1
	m.StepsLeft = b - 1
	Fn671(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = 0
		o = 0
		p = i
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	r = k
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[184])))
	g = C
	goto i
j:
	h = g
	goto k
l:
	base.MemoryCopy(m, t, h, d)
	goto m
}
func Fn10213(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, g, i, q, r, h, d, s, t, u, v int32
	var w, e, f, x, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8513353, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = -1
	if g == 0 {
		e = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if d == 0 {
		e = h
		goto a
	}
	switch r - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		e = h
	}
a:
	f = e
d:
	if f == -1 {
		goto j
	}
	if f != 0 {
		goto k
	}
	j = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8609894, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = v
	goto d
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+276))
	f = int32(uint32(u)>>2) & 1
	goto d
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if s != 0 {
		e = 1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+104))
	f = base.B2i32(t != 0)
	goto d
j:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8389435, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
k:
	j = 3
	goto l
}
func Fn10257(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, q, r, f, s, h, t, u, n, v, i, w, j, x int32
	var y, z, A, B, o, p, C, D, E, F, G, H, I, J, K, L int32
	var d, e, g int32
	k = 0
	if l0 == k {
		goto e
	}
	c = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(l)))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	f = r
h:
	if f == 0 {
		g = c
		goto c
	}
	if f == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+8))
	h = s
j:
	if h == 0 {
		g = c
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	switch t - 7 {
	case 0:
		i = c
		goto d
	case 1:
		goto k
	case 2, 3:
		goto l
	case 4, 5:
		goto m
	case 6, 7, 8:
		goto n
	case 9:
		goto o
	default:
		g = c
	}
c:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return -1
g:
	f = 0
	goto h
i:
	h = 0
	goto j
b:
	if 0 <= d {
		c = d + e
		goto f
	}
	g = -1
	goto c
o:
	m.StepsLeft = a - 1
	K = Fn10258(m, l0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	e = c
	goto b
n:
	m.StepsLeft = a - 1
	I = Fn10263(m, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	e = c
	goto b
m:
	m.StepsLeft = a - 1
	G = Fn10262(m, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	e = c
	goto b
l:
	m.StepsLeft = a - 1
	E = Fn10261(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	e = c
	goto b
d:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn5291(m, w, 8664280)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if y != 0 {
		goto p
	}
	o = j
	p = i
q:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5322(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = o
	e = p
	goto b
k:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	n = Fn5291(m, u, 8614305)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n < 0 {
		goto r
	}
	i = n + c
	goto d
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return -1
p:
	if j < 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	A = Fn5291(m, z, 8761975)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = A
	p = j + i
	goto q
s:
	m.StepsLeft = a
	return -1
}
func Fn10265(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, t, j, u, v, e, w, f, x, k, y, z, g, A, h int32
	var B, l, C, n, D, o, E, p, F, G, q, H, I, r, J, K int32
	var s, L, c int32
	i = 0
	d = -1
	if base.B2i32(l0 == i)|base.B2i32(l1 == i) != 0 {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
e:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = w
g:
	if f == 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch x - 1 {
	case 0:
		o = i
		goto c
	case 1:
		goto h
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
d:
	e = 0
	goto e
f:
	f = 0
	goto g
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn5291(m, E, 8724185)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if p < 0 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn5291(m, G, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if q < 0 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn5291(m, I, 8664587)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if r < 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	s = Fn5260(m, K, 1, l0+28)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if s < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	c = o + p + q + r + s
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
j:
	if g == 0 {
		c = d
		goto a
	}
	if g == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = A
l:
	if h == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if B != 2 {
		c = d
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5260(m, C, l, l0+28)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	o = n
	goto c
i:
	g = 0
	goto j
k:
	h = 0
	goto l
b:
	m.StepsLeft = b
	return 0
}
func Fn10288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, e, f, s, t, g, u int32
	var v, w, h, x, y, z, A, i int32
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if l == 8 {
		goto d
	}
	d = 0
e:
	m.StepsLeft = c - 1
	o = Fn710(m, k, d, 8454009, b+16)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if e == 0 {
		goto f
	}
	if l3 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = 0
	m.StepsLeft = c - 1
	u = Fn10729(m, t, g, g)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if v == 8 {
		goto g
	}
	h = 2
h:
	m.StepsLeft = c - 1
	Fn679(m, h, 8500683, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	d = l0 + 16
	goto e
a:
	m.StepsLeft = c
	return
f:
	f = 0
	m.StepsLeft = c - 1
	Fn4470(m, f, 8424944, f)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	z = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto i
	}
	i = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
g:
	h = 1
	goto h
i:
	i = 2
	goto j
}
func Fn10314(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, b, j, k, l, f, n, o, p, q, g, h, r, s, t int32
	var u, v, w, i int32
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-36))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -16
	if k == 8 {
		goto c
	}
	f = e
d:
	m.StepsLeft = d - 1
	n = Fn710(m, j, f, 8718361, b)
	a = m.M
	d = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = d - 1
	v = Fn10278(m, g, s, t, u)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b - -64
	m.StepsLeft = d
	return
c:
	f = l0 + 16
	goto d
a:
	m.StepsLeft = d
	return
e:
	h = 0
	m.StepsLeft = d - 1
	Fn4470(m, h, 8424944, h)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	i = 2
	goto g
}
func Fn10346(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, e, o, c, p, q, r, s, t, f, u int32
	var v, g, w, x, y, h, z int32
	var A, B int64
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	k = Fn709(m, j, 8513353, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4665(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(q)
	A = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	r = int32(*(*uint16)(unsafe.Add(a, _consts[188])))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn319(m, c, e, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	f = 2
	goto e
}
func Fn10480(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, j, k, b, p, q, e, r, f, g, s, t, l, n, u, v int32
	var w, h, i, o, x, y, a int32
	d = 53
	j = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	b = 7
	p = base.I32_rem_u_s(k+6, b)
	q = base.I32_div_u_s(j-p+b, b)
	e = k - j
	r = base.I32_rem_u_s(e+369, b)
	f = q + base.B2i32(uint32(r) < 3)
	if f != d {
		goto d
	}
	w = base.I32_rem_u_s(e+371, int32(7))
	switch w - 3 {
	case 0:
		goto e
	case 1:
		a = d
		goto a
	default:
	}
b:
	a = 1
a:
	return a
d:
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	s = base.I32_rem_u_s(e+6, int32(7))
	switch s - 4 {
	case 0:
	case 1:
		goto f
	default:
		a = g
		goto a
	}
c:
	return 53
f:
	t = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	l = base.I32_rem_s(t, int32(400))
	if l&3 != 1 {
		a = g
		goto a
	}
	n = (l + 1899) & 65535
	u = base.I32_rem_u_s(n, int32(400))
	v = base.I32_rem_u_s(n, int32(100))
	if v != 0 {
		goto c
	}
	if u != 0 {
		a = g
		goto a
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	if 2147481747 < h {
		goto g
	}
	i = h
h:
	if i&3 != 0 {
		goto b
	}
	o = i + 1900
	x = base.I32_rem_s(o, int32(400))
	y = base.I32_rem_s(o, int32(100))
	if base.B2i32(x == 0)|y != 0 {
		a = d
		goto a
	}
	goto b
g:
	i = h - 2000
	goto h
}
func Fn10500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var t, k, l, c, f, n, o, d, g, i, p, u, q, r, s, j int32
	var h, v, w, x, b int32
	if l0 == 14 {
		goto d
	}
	l = 65535
	c = l0 & l
	f = l0 >> 16
	if base.B2i32(c != l)|base.B2i32(5 < f) == 0 {
		goto e
	}
	d = 8762000
	switch f - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = d
	case 3:
		goto h
	case 4:
		goto i
	}
a:
	m.StepsLeft = a
	return b
d:
	t = *(*int32)(unsafe.Add(e, uint32(l1)))
	if t != 0 {
		goto j
	}
	k = 8637728
k:
	m.StepsLeft = a
	return k
j:
	k = 8666661
	goto k
e:
	n = *(*int32)(unsafe.Add(e, uint32(l1+f<<2)))
	if n != 0 {
		goto l
	}
	o = 8647525
m:
	m.StepsLeft = a
	return o
l:
	o = n + 8
	goto m
c:
	v = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
	if v == 0 {
		b = h
		goto a
	}
	w = *(*int32)(unsafe.Add(e, uint32(l1+f<<2)))
	m.StepsLeft = a - 1
	x = Fn10499(m, h, w)
	e = m.M
	a = m.StepsLeft
	b = x
	goto a
b:
	if c != 0 {
		goto n
	}
	j = g
o:
	if f == 1 {
		b = j
		goto a
	}
	h = j
	goto c
i:
	if 3 < uint32(c) {
		b = d
		goto a
	}
	g = 11743696
	goto b
h:
	if c == 0 {
		h = d
		goto c
	}
	b = d
	goto a
g:
	if 49 < uint32(c) {
		b = d
		goto a
	}
	g = 11743376
	goto b
f:
	if 1 < uint32(c) {
		b = d
		goto a
	}
	g = 11743360
	goto b
n:
	i = g
	p = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn10596(m, i)
	e = m.M
	a = m.StepsLeft
	q = 1
	r = u + i + q
	s = p - q
	if s != 0 {
		i = r
		p = s
		goto p
	}
	j = r
	goto o
}
func Fn10533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, q, k, c, l, n, o, p, r, s, b int32
	var d int32
	e = 0
	if l0 == e {
		d = e
		goto c
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[189]))
	if h != 0 {
		goto e
	}
	i = 29503808
	*(*int32)(unsafe.Add(a, _consts[189])) = i
	j = i
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		b = 1
		goto b
	}
	k = f - 194
	if 50 < uint32(k) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[190])))
	l = 6
	if base.B2i32(c<<(uint(l1*l-l)%32) < 0)&base.B2i32(uint32(l1) <= 3) != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	o = int32(uint32(n) >> 3)
	if 7 < uint32(o-16|(o+c>>26)) {
		goto a
	}
	p = n - 128 | c<<6
	if 0 <= p {
		b = 2
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 63 < uint32(r-128) {
		goto a
	}
	if 0 <= p<<6 {
		b = 3
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 63 < uint32(s-128) {
		goto a
	}
	b = 4
b:
	d = b
c:
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[48])) = 25
	b = -1
	goto b
d:
	d = base.B2i32(g != 0)
	goto c
e:
	j = h
	goto f
}
func Fn10552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, x, e, y, z, n, f, c, o, A, B, g int32
	var C, h, p, D, q, r, s, t, u, v, w, E int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto c
	}
	u = i
	v = 32
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | v
	m.StepsLeft = b
	return u
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - base.B2i32(k != 0)
	if l != 0 {
		goto e
	}
	n = l2
	f = k
	c = 0
f:
	if base.B2i32(f == 0)|base.B2i32(1 < uint32(n)) != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, o, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g <= 0 {
		r = g
		s = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + g
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + p
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(D)
	q = c + p
h:
	m.StepsLeft = b
	return q
b:
	if r != 0 {
		goto i
	}
	t = 16
j:
	u = s
	v = t
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, x, l1, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e <= 0 {
		r = e
		s = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = l2 - e
	f = z
	c = e
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	q = c
	goto h
i:
	t = 32
	goto j
}
func Fn10627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, e, n, i, x, y, z, o, A, B, C, f, p, D, E, R int32
	var q, j, F, g, r, G, H, k, s, t, I, J, S, u, l, K int32
	var h, v, L, N, c, w, d, T, O, U, V, W, X, P int32
	Q = m.G0
	e = Q - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	i = 16711935
	x = 8
	y = 24
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = base.I32_rotr(n&i, x) | base.I32_rotr(n, y)&i
	z = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = base.I32_rotr(z&i, x) | base.I32_rotr(z, y)&i
	o = 10823328
	A = 56
	B = int32(uint32(n)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	f = C - B
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	D = 3
	E = p + f<<(uint(D)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = E
	R = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = R + base.B2i32(uint32(E) < uint32(p)) + int32(uint32(f)>>29)
	q = int32(uint32(p)>>(uint(D)%32)) & 63
	j = 64 - q
	if uint32(f) < uint32(j) {
		r = 0
		G = q
	} else {
		F = l1 + 40
		if j != 0 {
			base.MemoryCopy(m, q+F, o, j)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8185(m, l1, F)
		b = m.M
		a = m.StepsLeft
		g = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8185(m, l1, o+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		r = g
		G = 0
	}
	H = f - r
	if H != 0 {
		base.MemoryCopy(m, l1+G+40, o+r, H)
	} else {
	}
	k = 8
	s = e + k
	t = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	I = 64
	J = t + I
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = J
	S = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = S + base.B2i32(uint32(J) < uint32(t)) + 0
	u = int32(uint32(t)>>3) & 63
	l = I - u
	if uint32(k) < uint32(l) {
		v = 0
		L = u
	} else {
		K = l1 + 40
		if l != 0 {
			base.MemoryCopy(m, u+K, s, l)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8185(m, l1, K)
		b = m.M
		a = m.StepsLeft
		h = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(k) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8185(m, l1, s+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		v = h
		L = 0
	}
	N = k - v
	if N != 0 {
		base.MemoryCopy(m, l1+L+40, s+v, N)
	} else {
	}
	c = l0
	w = int32(uint32(l2+3) >> 2)
	d = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if w != 0 {
			T = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(T)
			O = 1
			U = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+O))) = uint8(U)
			V = *(*int32)(unsafe.Add(b, uint32(d)))
			W = int32(uint32(V) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(W)
			X = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(X)
			P = 4
			c = c + P
			w = w - O
			d = d + P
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
func Fn10635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, l, e, d, f, g, n, o, p, q, r, s int32
	var t, u int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	m.StepsLeft = c - 1
	k = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	e = l0
	d = l1 - 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(g) <= uint32(l4) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	m.StepsLeft = c - 1
	Fn8668(m, g, l3, l2)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	m.StepsLeft = c - 1
	r = Fn8421(m, l2, b+12, b+8, d)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
f:
	e = e + 4
	d = d - 1
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
	goto f
}
func Fn10644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, z, e, A, B, j, k, C, f, g, l, n, o, D int32
	var p, q, r, s, t, u, v, E, F, d, w, G, H, x, I, J int32
	var y int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn689(m, e, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	p = e
	q = j
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	m.StepsLeft = a - 1
	Fn672(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	w = Fn8721(m, d, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
j:
	F = *(*int32)(unsafe.Add(b, uint32(g)))
	d = F
	goto b
d:
	i = 1
	m.StepsLeft = a - 1
	Fn671(m, i, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		s = i
		t = c
		u = c
		v = c
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h == 1 {
		d = c
		goto b
	}
	g = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		d = c
		goto b
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn689(m, g, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto b
	}
	p = g
	q = n
	r = 5
	goto f
e:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	f = B
	goto c
h:
	H = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	x = Fn8757(m, l2, f+16, H, w)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	J = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if J&64 != 0 {
		goto k
	}
	y = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y
	goto i
k:
	y = 6
	goto l
}
func Fn10668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, c, l, g, n, o, p, q, r, e, s, t, h, i, u int32
	var j, v, d int32
	k = m.G0
	f = 16
	c = k - f
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	if l1 != f {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, _consts[183])))
	if l&1 == 0 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8503201, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	o = *(*int32)(unsafe.Add(b, _consts[174]))
	if o == 2 {
		goto f
	}
	if l1 == 8 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if q&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = -1
	goto b
d:
	m.StepsLeft = a - 1
	e = Fn10580(m, l0+16, c+12, 10)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != l7 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 0
	if base.B2i32(h == i)|base.B2i32(uint32(e-l5) < uint32(l4)) == i {
		goto i
	}
e:
	j = 0
	m.StepsLeft = a - 1
	Fn10345(m, j, 2, l3, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = -1
	goto b
g:
	m.StepsLeft = a - 1
	Fn10345(m, 8490734, 8192, l6, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
j:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	d = 0
	goto b
i:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if u == 0 {
		goto j
	}
	goto e
	goto e
}
func Fn10676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, t, H, u, I, v, d, c, J, j, e, K, w, x, k, l int32
	var y, z, L, N, A, f, B, g, C, O, h, D, P, Q, R, S int32
	var n, E, T, o, p, q, r, s, U, F, V, G, W, X, Y, Z int32
	var aa, ab int32
	i = 0
	t = 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H != t {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, uint32(l3)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J == 8 {
		goto f
	}
	n = c
g:
	E = 1
	if n == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = E
	p = 3
	q = d
	r = T + 16
	s = 0
c:
	m.StepsLeft = a - 1
	Fn672(m, p, o, r, s, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(b, uint32(l2)))
	if F != 0 {
		goto j
	}
	G = V
k:
	m.StepsLeft = a - 1
	W = Fn718(m, l1, G)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return
e:
	u = 1
	m.StepsLeft = a - 1
	Fn671(m, u, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		v = 0
		o = v
		p = t
		q = i
		r = i
		s = v
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		h = j
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if e == c {
		h = j
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if K&1 != 0 {
		goto n
	}
	A = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto b
	}
	if f != 0 {
		A = f
		goto o
	}
	g = B
b:
	C = g
p:
	if C == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)))
	h = O
d:
	D = h - 8
	P = *(*int32)(unsafe.Add(b, uint32(D)))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn1133(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
q:
	S = *(*int32)(unsafe.Add(b, uint32(l3)))
	n = S
	goto g
n:
	w = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if w == 0 {
		goto r
	}
	x = w + 1
	k = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = x - 1
	y = 0
	z = base.B2i32(l != y)
	if l == y {
		g = z
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(e)+288))
	N = *(*int32)(unsafe.Add(b, uint32(L+k)))
	if N != c {
		x = l
		k = k + 4
		goto s
	}
	g = z
	goto b
r:
	C = 0
	goto p
h:
	o = E
	p = 9
	q = d
	r = i
	s = 18
	goto c
j:
	G = F
	goto k
l:
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(D)))
	m.StepsLeft = a - 1
	aa = Fn975(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y-8))) = aa
	goto m
}
func Fn10695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, d, f, q, r, s, j, e, t, k, g, l, u, h, n int32
	var v, w, x, i, y, z, A, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 127 {
		goto f
	}
	s = base.I32_rem_u_s(d, l3)
	j = 12
	e = l4 + s*j + j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == d {
		g = e
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != 0 {
		e = l4 + k*12
		goto g
	}
	g = 0
h:
	if g == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(z)
b:
	c = c + 4
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return o
j:
	o = 15
	goto c
e:
	m.StepsLeft = b
	return 0
a:
	goto j
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(d)
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		o = 1
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(h+n) {
		goto a
	}
	if h != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+n, l, h)
	goto l
}
func Fn10709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, f, w, g, h, x, y, d, z, A, B, C, i, j, k int32
	var l, n, o, p, D, c, E, q, F, G, H, r, I, s, t, J int32
	var K, u, L int32
	e = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != e {
		goto c
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, _consts[6]))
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
	l = k
	n = j
	o = h
	p = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, n, p, 0, l, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	F = Fn3129(m, c, 14, q, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
	s = 2
	if l2 != 0 {
		goto l
	}
	t = 1
m:
	m.StepsLeft = a - 1
	J = Fn3129(m, c, 14, t, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	m.StepsLeft = a - 1
	Fn3053(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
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
	w = m.ExcPending
	if w == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	y = *(*int32)(unsafe.Add(b, _consts[34]))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[35]))
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
f:
	j = 1
	goto g
h:
	k = 0
	goto i
k:
	m.StepsLeft = a - 1
	Fn3053(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn10345(m, r, 2, 8718545, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
l:
	t = s
	goto m
n:
	u = s
	goto o
}
func Fn10721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, o, p, f, i, q, r, c, s, t, u, j, k, v int32
	var w, g, x, l, y, n, z, A, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = 12715888
a:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s == 7 {
		goto f
	}
	k = l3
g:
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
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	if h == 2 {
		goto h
	}
	e = l0 + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 10 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	c = p + 8
	goto a
h:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	c = q + 8
	goto a
c:
	m.StepsLeft = b
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u != 0 {
		goto i
	}
	j = l2
j:
	k = j
	goto g
i:
	j = l3
	goto j
}
