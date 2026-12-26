package p32

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p26"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32) {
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
	Fn4337(m, c+24)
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
	Fn4321(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn2833(m, c)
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
	Fn4321(m, e)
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
	Fn4610(m, c)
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
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn2636(m, f)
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
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn104(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn136(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, f, B, C, o, d, c, D, E, F, G, H, h, I, i, J int32
	var j, K, k, e, p, q, r, s, l, t, u, v, n, w, x, L int32
	var g, y, N, O, P, z, Q, R, S, T, U int32
	_, _, _, _ = F, O, R, T
	A = m.G0
	f = A - 16
	m.G0 = f
	if l1 != 1 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = C
f:
	c = d + 16
	D = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	if D == 1 {
		goto g
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H == 0 {
		goto h
	}
	h = d + 17
	if h&3 == 0 {
		e = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		g = h
		goto b
	}
	i = d + 18
	if i&3 == 0 {
		e = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	j = d + 19
	if j&3 == 0 {
		e = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	k = d + 20
	if k&3 != 0 {
		g = k
		goto b
	}
	e = k
a:
	p = e - 5
	q = e - 4
i:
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
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if L != 0 {
		v = x
		n = n + w
		goto j
	}
	g = x
b:
	y = g - c
k:
	N = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, y)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
l:
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	if Q == 1 {
		goto m
	}
	m.StepsLeft = a - 1
	T = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 8478573, 8)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto c
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o == 0 {
		goto l
	}
	d = o
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	E = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 8534731, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
h:
	y = 0
	goto k
m:
	m.StepsLeft = a - 1
	R = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 8534797, 15)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, f, n, o, p, c, q, r, s, g, t, u, v int32
	var d, w, x, h, y, i int32
	var z, A int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j == 0 {
		goto a
	}
	e = 11253624
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[4])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	i = (y - h) >> 4
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	i = 1
	goto f
b:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if f == n {
		goto g
	}
	c = f
h:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = r + 16
	goto c
g:
	m.StepsLeft = b - 1
	Fn4333(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		c = p
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if g == t {
		goto j
	}
	d = g
k:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4333(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	d = v
	goto k
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, o, p, h, q, r, s, i, e, f, t, j, u, v int32
	var w, k, x, l, y, z, A, B, g, C int32
	_ = y
	d = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	Fn4111(m, p, h, q, c+16, d, d, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if s != 8 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+252))
	if f == 0 {
		goto b
	}
	if f != 51 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != t {
		goto c
	}
b:
	j = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if u != 0 {
		g = j
		goto d
	}
	if l0 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k = w
f:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 16
	l = 0
	m.StepsLeft = b - 1
	y = Fn2795(m, l, l, 8438278, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = j
d:
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return g
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	A = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, c+16, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto d
e:
	k = l0
	goto f
}
func Fn279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, q, r, s, i, j, k, f, g, l, t, u, n, v int32
	var w, h, x, y, z, A, o, B, C, D, E, e int32
	p = m.G0
	c = p - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if q == 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if j == i {
		goto f
	}
	k = j + 1
	f = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = k - 1
	l = 0
	if g == l {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+284))
	u = *(*int32)(unsafe.Add(a, uint32(t+f)))
	if u != s {
		k = g
		f = f + 4
		goto g
	}
h:
	n = base.B2i32(g != l)
i:
	if n == 0 {
		e = -1
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	if v == 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	if w == 0 {
		goto l
	}
m:
	h = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if x&64 != 0 {
		e = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if y != 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A + o
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8558155, c+o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if C == 0 {
		e = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 16
	m.StepsLeft = b - 1
	Fn2796(m, 8488844, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if r == 0 {
		goto b
	}
	goto e
f:
	n = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = 61
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = 62
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if z != 0 {
		e = h
		goto a
	}
	goto o
c:
	m.StepsLeft = b
	return 0
}
func Fn300(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+192))
	s = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	m.StepsLeft = c - 1
	l = Fn2894(m, l0, k, d+-16, 129, g, d+-48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+304))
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
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+88))
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c - 1
	q = Fn2894(m, l0, p, d+-32, 129, 0, d+-56)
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
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, f, g, h, i, j, b, k int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn304(m, 20)
	a = m.M
	d = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		switch h + -64 {
		case 0:
			b = l1 + 20
		case 1:
			b = l1 + 20
		default:
			b = l1 + 4
		}
	} else {
		if l2 != 0 {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		} else {
			if l3 == 0 {
				b = 11252084
			} else {
				j = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
				switch j + -64 {
				case 0:
					b = l3 + 20
				case 1:
					b = l3 + 20
				default:
					b = l3 + 4
				}
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	m.StepsLeft = d
	return c
}
func Fn323(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, G, H, r, f, s, c, g, I, J, t, h, u, K, aa, L int32
	var v, N, w, i, x, O, ab, P, j, Q, y, R, z, k, A, d int32
	var l, S, T, B, n, C, U, ac, V, D, W, E, o, F, X, ad int32
	var Y, p, Z, q int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch e + -64 {
	case 0, 1:
		q = 24
		goto a
	case 2:
		goto d
	default:
	}
	if e != 3 {
		goto e
	}
d:
	q = 12
a:
	m.StepsLeft = a
	return q
e:
	if e&128 != 0 {
		goto f
	}
	y = 8
	R = int32(uint32(e) >> (uint(y) % 32))
	z = R
	k = R<<2 + y
	A = l0 + y
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		q = k
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(A)))
	if d != 0 {
		goto h
	}
	Z = k
i:
	z = z - 1
	k = Z
	A = A + 4
	goto g
f:
	G = 12
	H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = H
	f = H<<2 + G
	s = l0 + G
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		q = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(s)))
	if c != 0 {
		goto k
	}
	Q = f
l:
	r = r - 1
	f = Q
	s = s + 4
	goto j
k:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch g + -64 {
	case 0, 1:
		j = 24
		goto b
	case 2:
		goto m
	default:
	}
	if g != 3 {
		goto n
	}
m:
	j = 12
b:
	Q = j + f
	goto l
n:
	if g&128 != 0 {
		goto o
	}
	v = 8
	N = int32(uint32(g) >> (uint(v) % 32))
	w = N
	i = N<<2 + v
	x = c + v
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		j = i
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(x)))
	if O != 0 {
		goto q
	}
	P = i
r:
	w = w - 1
	i = P
	x = x + 4
	goto p
o:
	I = 12
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = J
	h = J<<2 + I
	u = c + I
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		j = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(u)))
	if K != 0 {
		goto t
	}
	L = h
u:
	t = t - 1
	h = L
	u = u + 4
	goto s
t:
	m.StepsLeft = a - 1
	aa = Fn323(m, K)
	b = m.M
	a = m.StepsLeft
	L = aa + h
	goto u
q:
	m.StepsLeft = a - 1
	ab = Fn323(m, O)
	b = m.M
	a = m.StepsLeft
	P = ab + i
	goto r
h:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch l + -64 {
	case 0, 1:
		p = 24
		goto c
	case 2:
		goto v
	default:
	}
	if l != 3 {
		goto w
	}
v:
	p = 12
c:
	Z = p + k
	goto i
w:
	if l&128 != 0 {
		goto x
	}
	D = 8
	W = int32(uint32(l) >> (uint(D) % 32))
	E = W
	o = W<<2 + D
	F = d + D
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		p = o
		goto c
	}
	X = *(*int32)(unsafe.Add(b, uint32(F)))
	if X != 0 {
		goto z
	}
	Y = o
A:
	E = E - 1
	o = Y
	F = F + 4
	goto y
x:
	S = 12
	T = *(*int32)(unsafe.Add(b, uint32(d)+8))
	B = T
	n = T<<2 + S
	C = d + S
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		p = n
		goto c
	}
	U = *(*int32)(unsafe.Add(b, uint32(C)))
	if U != 0 {
		goto C
	}
	V = n
D:
	B = B - 1
	n = V
	C = C + 4
	goto B
C:
	m.StepsLeft = a - 1
	ac = Fn323(m, U)
	b = m.M
	a = m.StepsLeft
	V = ac + n
	goto D
z:
	m.StepsLeft = a - 1
	ad = Fn323(m, X)
	b = m.M
	a = m.StepsLeft
	Y = ad + o
	goto A
}
func Fn328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, j, ae, k, af, A, l, ag, q, d, B, C, D, E int32
	var r, F, G, H, s, I, J, ah, f, g, ai, K, aj, ak, L, al int32
	var am, n, an, o, ao, N, p, ap, t, e, O, P, Q, R, u, S int32
	var T, U, v, V, W, aq, h, i, w, X, x, ar, y, as, Y, at int32
	var z, Z, aa, ab, au, av int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l0&3 == 0 {
		d = l0
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == 0 {
		goto f
	}
	j = l0 + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		f = j
		goto b
	}
	k = l0 + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af == 0 {
		f = k
		goto b
	}
	A = 3
	l = l0 + A
	if l&A == 0 {
		d = l
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		f = l
		goto b
	}
	q = l0 + 4
	if q&3 != 0 {
		f = q
		goto b
	}
	d = q
a:
	B = d - 5
	C = d - 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	r = C + D
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = r
		goto g
	}
	H = E
	s = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah != 0 {
		H = J
		s = s + I
		goto h
	}
	f = J
b:
	g = f - l0
i:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	if g != 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = g
	L = 0
	m.StepsLeft = b - 1
	Fn329(m, c+8, l1, L, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	if l2&3 == 0 {
		e = l2
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am == 0 {
		goto l
	}
	n = l2 + 1
	if n&3 == 0 {
		e = n
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if an == 0 {
		h = n
		goto d
	}
	o = l2 + 2
	if o&3 == 0 {
		e = o
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ao == 0 {
		h = o
		goto d
	}
	N = 3
	p = l2 + N
	if p&N == 0 {
		e = p
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ap == 0 {
		h = p
		goto d
	}
	t = l2 + 4
	if t&3 != 0 {
		h = t
		goto d
	}
	e = t
c:
	O = e - 5
	P = e - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	u = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = u
		goto m
	}
	U = R
	v = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aq != 0 {
		U = W
		v = v + V
		goto n
	}
	h = W
d:
	i = h - l2
o:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		goto p
	}
	y = i
q:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, y)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = y
	Z = Y
	aa = at
r:
	if i != 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+z)+16)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = z
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return av
f:
	g = 0
	goto i
e:
	m.StepsLeft = b
	return 0
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	base.MemoryCopy(m, K+aj+16, l0, g)
	goto k
l:
	i = 0
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = X + i
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(x) < uint32(ar) {
		z = x
		Z = w
		aa = X
		goto r
	}
	y = x
	goto q
s:
	base.MemoryCopy(m, Z+aa+16, l2, i)
	goto t
}
func Fn354(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, h, o, p, i, q, j, f, d, k, e, g, r, l, s int32
	var t, u, v, w int32
	_ = o
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[10]))
	if h != 0 {
		goto d
	}
	j = l0
	f = l0 + l1
e:
	d = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(f) {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, _consts[10]))
	if u != 0 {
		goto g
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	o = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+12, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(c)+12))
		q = *(*int32)(unsafe.Add(b, uint32(c)+8))
		j = i
		f = i + q
		goto e
	}
b:
	m.StepsLeft = a
	return
f:
	k = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if k == 32 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn353(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = d + 1
	goto a
h:
	e = d + 1
	g = f - 1 - d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn353(m, 32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == 0 {
		goto j
	}
	l = 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if s == 32 {
		e = e + l
		g = g - l
		goto i
	}
	d = e
	goto a
j:
	d = e
	goto a
g:
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4610(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, j, k, h, l, n, d, o, i int32
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	f = 255
	g = 0
	if base.B2i32(base.B2i32(uint32((e-97)&f) < 26)|base.B2i32(e == 95) == g)&base.B2i32(25 < uint32((e-65)&f)) == g {
		goto c
	}
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, _consts[12]))
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	d = Fn4609(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(i)
	m.StepsLeft = a
	return i
c:
	c = c + 1
	goto b
d:
	j = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	Fn2776(m, j, 8442716, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, 262, 0, l1, c, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	base.MemoryCopy(m, d+16, l1, c)
	goto h
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, s, t, g, j, u, K, v, L, N, c, O, k, P int32
	var l, Q, w, n, R, o, f, x, y, z, A, p, B, C, D, q int32
	var E, F, S, h, G, T, U, H, r, V, I, J int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = 0
	if base.B2i32(d == s)|base.B2i32(d == l2&255) == s {
		goto e
	}
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	T = Fn4620(m, i, e-i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	H = e - 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = H + 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V == l2&255 {
		H = r
		goto g
	}
	I = T
	J = r
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = J
	m.StepsLeft = a
	return I
e:
	t = e + 1
	if base.B2i32(d != 39)&base.B2i32(d != 34) != 0 {
		e = t
		goto c
	}
	g = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	u = 0
	if base.B2i32(j == u)|base.B2i32(d == j) != u {
		e = g + base.B2i32(j != 0)
		goto c
	}
	if j == 92 {
		goto j
	}
k:
	v = 1
l:
	g = v + g
	goto i
j:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if K == d {
		v = 2
		goto l
	}
	goto k
f:
	m.StepsLeft = a - 1
	L = Fn4619(m, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&3 == 0 {
		f = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O == 0 {
		goto m
	}
	k = c + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if P == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		h = l
		goto b
	}
	w = 3
	n = c + w
	if n&w == 0 {
		f = n
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if R == 0 {
		h = n
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto b
	}
	f = o
a:
	x = f - 5
	y = f - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 4
	A = x + z
	p = y + z
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = p
		goto n
	}
	D = A
	q = p
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	F = D + E
	S = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if S != 0 {
		D = F
		q = q + E
		goto o
	}
	h = F
b:
	G = h - c
p:
	I = L
	J = G + c
	goto h
d:
	m.StepsLeft = a
	return 0
m:
	G = 0
	goto p
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn6130(m, q, F, r)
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
	G = Fn6131(m, k, c, s)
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
	C = Fn406(m, l0)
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
	i = Fn6130(m, u, H, v)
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
	I = Fn6131(m, k, i, w)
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
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, j, k, l, f, n, c, o, d, g, h, p, q, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	q = p & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(q)
	return 0
b:
	g = l1 + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = g
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 < l1 {
		d = c
		goto b
	}
	if uint32(c) < uint32(0-l1) {
		goto a
	}
	d = c
	goto b
d:
	if l1 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	h = l1
	goto c
e:
	if !(l1 < 0) {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
		k = j & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(k)
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = l + l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e) < uint32(0-l1) {
		goto a
	}
	d = e
	goto b
}
func Fn459(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, f, g, c, h, i, a, u, v, j, w, d, k, x, y, l int64
	var n, o, p, q, r, z, s, t, A int64
	e = 86400
	f = base.I64_div_s(l0, e)
	g = f + (l0-f*e)>>63
	c = g + 719468
	if c < 0 {
		h = g + 573372
	} else {
		h = c
	}
	i = base.I64_div_s(h, int64(146097))
	a = i*-146097 + c
	u = base.I64_div_u_s(a, int64(36524))
	v = base.I64_div_u_s(a, int64(146096))
	j = 1460
	w = base.I64_div_u_s(a, j)
	d = u + a - (v + w)
	k = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(b, uint32(l1))) = k + i*400
	x = base.I64_div_u_s(d, j)
	y = base.I64_div_u_s(d, int64(36500))
	l = a - x + y + k*-365
	n = 5
	o = 2
	p = l*n + o
	q = 153
	r = base.I64_div_u_s(p, q)
	z = base.I64_div_u_s(r*q+o, n)
	*(*int64)(unsafe.Add(b, uint32(l3))) = l - z + 1
	if uint64(p) < 1530 {
		s = 3
	} else {
		s = -9
	}
	t = s + r
	*(*int64)(unsafe.Add(b, uint32(l2))) = t
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = A + base.I64_extend_i32_u(base.B2i32(t < 3))
	return
}
func Fn467(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var n, y, z, A, d, o, p, B, q, r, s, c int64
	var t, aa, C, D, E, e, F, G, u, f, H, I, J, ab, K, g int32
	var ac, L, h, N, O, v, i, P, Q, R, ad, S, j, ae, T, k int32
	var U, V, w, l, W, X, Y, af, Z, ag, x int32
	n = 0
	y = 4294967296
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch aa - 43 {
	case 0:
		z = y
		goto c
	default:
		D = t
		A = y
	case 2:
		goto d
	}
e:
	d = -9999999
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = E + e
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 48 {
		goto g
	}
	K = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = F + K
	e = e + K
	goto f
c:
	C = t + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	D = C
	A = z
	goto e
d:
	z = -4294967296
	goto c
a:
	m.StepsLeft = a
	return c
h:
	if o == -9999999 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ac != 58 {
		x = g
		r = n
		s = n
		goto b
	}
	L = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	h = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L + h
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if O != 48 {
		goto j
	}
	S = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = N + S
	h = h + S
	goto i
g:
	u = 0
	f = e
	H = G
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = (H - 48) & 255
	if uint32(I) <= 9 {
		goto l
	}
	if f != 0 {
		goto m
	}
	o = -9999999
n:
	goto h
l:
	J = f + (E + 1)
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	u = u*10 + I
	f = f + 1
	H = ab
	goto k
m:
	o = base.I64_extend_i32_s(u)
	goto n
b:
	if x == D {
		c = d
		goto a
	}
	c = A * (r + o*4294963696 - s) >> 32
	goto a
o:
	if p == -9999999 {
		c = d
		goto a
	}
	B = p * 4294967236
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae != 58 {
		x = j
		r = B
		s = n
		goto b
	}
	T = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = T
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if V != 48 {
		goto q
	}
	Z = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = U + Z
	k = k + Z
	goto p
j:
	v = 0
	i = h
	P = O
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = (P - 48) & 255
	if uint32(Q) <= 9 {
		goto s
	}
	if i != 0 {
		goto t
	}
	p = -9999999
u:
	goto o
s:
	R = i + (g + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = R
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	v = v*10 + Q
	i = i + 1
	P = ad
	goto r
t:
	p = base.I64_extend_i32_s(v)
	goto u
v:
	if q == -9999999 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = ag
	r = B
	s = q
	goto b
q:
	w = 0
	l = k
	W = V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = (W - 48) & 255
	if uint32(X) <= 9 {
		goto x
	}
	if l != 0 {
		goto y
	}
	q = -9999999
z:
	goto v
x:
	Y = l + (j + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = Y
	af = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	w = w*10 + X
	l = l + 1
	W = af
	goto w
y:
	q = base.I64_extend_i32_s(w)
	goto z
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, x, aa, ab, ac, ad, g, ae, h, af, y, i, ag, n, c int32
	var z, A, B, C, o, D, E, F, p, G, H, ah, e, I, q, J int32
	var K, L, ai, aj, j, ak, k, al, N, l, am, r, d, O, P, Q int32
	var R, s, S, T, U, t, V, W, an, f, u, ao, v, ap, aq, w int32
	var ar, as, at, au int32
	var X int64
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = 20
	*(*int32)(unsafe.Add(a, uint32(Y+Z*x))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(aa+ab*x)+4)) = l2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l3&3 == 0 {
		c = l3
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ad == 0 {
		goto e
	}
	g = l3 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ae == 0 {
		e = g
		goto b
	}
	h = l3 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 0 {
		e = h
		goto b
	}
	y = 3
	i = l3 + y
	if i&y == 0 {
		c = i
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == 0 {
		e = i
		goto b
	}
	n = l3 + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	c = n
a:
	z = c - 5
	A = c - 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto f
	}
	F = C
	p = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah != 0 {
		F = H
		p = p + G
		goto g
	}
	e = H
b:
	I = e - l3
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = I + q
	K = J + 1
	m.StepsLeft = b - 1
	L = Fn4611(m, ac, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
	if l3&3 == 0 {
		d = l3
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aj == 0 {
		goto j
	}
	j = l3 + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak == 0 {
		f = j
		goto d
	}
	k = l3 + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		f = k
		goto d
	}
	N = 3
	l = l3 + N
	if l&N == 0 {
		d = l
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am == 0 {
		f = l
		goto d
	}
	r = l3 + 4
	if r&3 != 0 {
		f = r
		goto d
	}
	d = r
c:
	O = d - 5
	P = d - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	s = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = s
		goto k
	}
	U = R
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an != 0 {
		U = W
		t = t + V
		goto l
	}
	f = W
d:
	u = f - l3
m:
	if u != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = base.I64_extend_i32_u(K)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+J))) = uint8(v)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = 20
	*(*int32)(unsafe.Add(a, uint32(ap+aq*w)+8)) = q
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(ar+as*w)+12)) = v
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(at+au*w)+16)) = v
	X = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = X + 1
	m.StepsLeft = b
	return base.I32_wrap_i64(X)
e:
	I = 0
	goto h
i:
	m.StepsLeft = b
	return 0
j:
	u = 0
	goto m
n:
	base.MemoryCopy(m, q+L, l3, u)
	goto o
}
func Fn478(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, e, o, f, p, g, q, h, r, i, s, j, t int32
	var k, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if k != 0 {
		goto s
	}
b:
	m.StepsLeft = b - 1
	Fn4610(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto p
q:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn465(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn516(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, d, w, c, W, i, X, j, Y, x, k, Z, q, e, y, z int32
	var A, B, r, C, D, E, s, F, G, aa, g, H, ab, l, ac, n int32
	var ad, I, o, ae, t, f, J, K, L, N, u, O, P, Q, v, R int32
	var S, af, h, T, U, ag, ah, ai, aj, ak, al, p, am, an, ao, ap int32
	var aq int32
	_ = ai
	V = m.G0
	d = V - 48
	m.G0 = d
	w = *(*int32)(unsafe.Add(b, _consts[14]))
	if w != 0 {
		goto g
	}
	c = 8449684
h:
	if c != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	ak = Fn4619(m, 8573073)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = ak
j:
	am = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if am == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = p
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8435481, d+16)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn4610(m, p)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = a
	return
g:
	c = w + 16
	goto h
i:
	if l0&3 == 0 {
		e = l0
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if W == 0 {
		goto l
	}
	i = l0 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		g = i
		goto c
	}
	j = l0 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		g = j
		goto c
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
		goto c
	}
	q = l0 + 4
	if q&3 != 0 {
		g = q
		goto c
	}
	e = q
b:
	y = e - 5
	z = e - 4
m:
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
		goto m
	}
	E = B
	s = r
n:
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
		goto n
	}
	g = G
c:
	H = g - l0
o:
	if c&3 == 0 {
		f = c
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab == 0 {
		goto p
	}
	l = c + 1
	if l&3 == 0 {
		f = l
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ac == 0 {
		h = l
		goto e
	}
	n = c + 2
	if n&3 == 0 {
		f = n
		goto d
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
		goto d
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
d:
	J = f - 5
	K = f - 4
q:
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
		goto q
	}
	Q = N
	v = u
r:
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
		goto r
	}
	h = S
e:
	T = h - c
s:
	m.StepsLeft = a - 1
	U = Fn4609(m, H+T+128)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = ah
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = l0
	m.StepsLeft = a - 1
	ai = Fn6114(m, U, 8573149, d+32)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = U
	goto j
l:
	H = 0
	goto o
p:
	T = 0
	goto s
a:
	m.StepsLeft = a
	return
k:
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	an = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	Fn6104(m, an, 8435309, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn522(m *base.Module, l0 int32, l1 int32) {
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
	if v == 0 {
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
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if x == 0 {
		p = h
		q = i
		goto d
	}
	e = h
	f = i
a:
	m.StepsLeft = b - 1
	B = Fn2229(m, e, f)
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
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	if r != 0 {
		goto g
	}
	s = 15
h:
	if r != 0 {
		goto i
	}
	t = 8534797
j:
	e = t
	f = s
	goto a
d:
	m.StepsLeft = b - 1
	Fn354(m, p, q)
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
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	if j != 0 {
		goto m
	}
	k = 15
n:
	if j != 0 {
		goto o
	}
	l = 8534797
p:
	e = l
	f = k
	goto a
q:
	n = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, _consts[18]))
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
	l = 8478573
	goto p
g:
	s = 8
	goto h
i:
	t = 8478573
	goto j
}
func Fn550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, i, f, g, j, k, l, n, o, r, p, s, h int32
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(e|32 == 120)
	if i == 0 {
		goto e
	}
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if i == 0 {
		goto a
	}
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 6) == 0 {
		goto b
	}
	if e|32 != 120 {
		goto a
	}
	l = 16
	n = f
f:
	m.StepsLeft = b - 1
	o = Fn6128(m, n, c+12, l)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(s != 59)|base.B2i32(1114111 < o) != 0 {
		h = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	h = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	h = -1
	goto c
d:
	if 9 < uint32(base.I32_extend8_s(j)-48) {
		goto b
	}
	l = 10
	n = k
	goto f
e:
	j = e
	k = d
	goto d
a:
	j = g
	k = f
	goto d
g:
	m.StepsLeft = b
	return 0
}
func Fn551(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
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
d:
	h = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(h)
	i = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(i)
	return 2
e:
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
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, i, j, k, H, l, n, o, p, W, X, I, J, q, r, s int32
	var t, K, u, v, w, x, Y, Z, L, N, y, O, e, g, c, h int32
	var z, A, P, B, C, D, E, aa, ab, Q, R, F, S, T, U, d int32
	var ac, ad, f int32
	var V, ae, af float32
	G = 9184304
	i = 8513777
	m.StepsLeft = a - 1
	j = Fn6144(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn6144(m, l0)
	b = m.M
	a = m.StepsLeft
	if i == l0 {
		goto g
	}
	if uint32(j) < uint32(k) {
		goto h
	}
	H = k
i:
	l = i
	n = l0
	o = H
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto k
	}
	p = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[19]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[19]))))
	if I == J {
		l = l + p
		n = n + p
		o = o - p
		goto j
	}
	q = I - J
b:
	if q == 0 {
		f = G
		goto a
	}
	r = 8405533
	m.StepsLeft = a - 1
	s = Fn6144(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn6144(m, l0)
	b = m.M
	a = m.StepsLeft
	if r == l0 {
		goto l
	}
	if uint32(s) < uint32(t) {
		goto m
	}
	K = t
n:
	u = r
	v = l0
	w = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		goto p
	}
	x = 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[19]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[19]))))
	if L == N {
		u = u + x
		v = v + x
		w = w - x
		goto o
	}
	y = L - N
c:
	if y == 0 {
		f = G
		goto a
	}
	V = base.F32_convert_i32_s(l1)
	O = 0
	e = O
	g = O
	c = 9164224
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h != 0 {
		goto r
	}
	if e != 0 {
		f = g
		goto a
	}
	d = 9184320
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if ac == 0 {
		goto t
	}
	af = *(*float32)(unsafe.Add(b, uint32(d+8)))
	if base.F32_eq(V, af) != 0 {
		goto u
	}
d:
	d = d + 16
	goto s
e:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return f
g:
	q = 0
	goto b
h:
	H = j
	goto i
k:
	q = j - k
	goto b
l:
	y = 0
	goto c
m:
	K = s
	goto n
p:
	y = s - t
	goto c
r:
	m.StepsLeft = a - 1
	z = Fn6144(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn6144(m, h)
	b = m.M
	a = m.StepsLeft
	if l0 == h {
		goto v
	}
	if uint32(z) < uint32(A) {
		goto w
	}
	P = A
x:
	B = l0
	C = h
	D = P
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto z
	}
	E = 1
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[19]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[19]))))
	if Q == R {
		B = B + E
		C = C + E
		D = D - E
		goto y
	}
	F = Q - R
f:
	if F == 0 {
		goto A
	}
	T = e
	U = g
B:
	e = T
	g = U
	c = c + 16
	goto q
v:
	F = 0
	goto f
w:
	P = z
	goto x
z:
	F = z - A
	goto f
A:
	if base.B2i32(l1 == -1)&base.B2i32(e == 0) != 0 {
		goto e
	}
	ae = *(*float32)(unsafe.Add(b, uint32(c+8)))
	if base.F32_eq(ae, V) != 0 {
		goto e
	}
	if e != 0 {
		goto C
	}
	S = c
D:
	T = 1
	U = S
	goto B
C:
	S = g
	goto D
t:
	f = 0
	goto a
u:
	ad = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if ad == l2 {
		f = d
		goto a
	}
	goto d
	goto d
}
func Fn605(m *base.Module, l0 int32, l1 int32) int64 {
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
	e = Fn4618(m, 1, d)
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
	f = 9182528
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
	Fn4610(m, e)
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
	i = Fn6144(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn6144(m, h)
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
	v = int32(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[19]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[19]))))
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
func Fn634(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, i, e, o, p, q, r, s, t, j, u, f, v, g, d int32
	var w, k, x, y, z, A, h, l, B, C, D int32
	n = m.G0
	c = n - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	if i == 0 {
		goto d
	}
	e = i
e:
	m.StepsLeft = b - 1
	Fn566(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8507718
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8401080
	m.StepsLeft = b - 1
	Fn569(m, 2, c - -64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8552901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8455429
	m.StepsLeft = b - 1
	Fn569(m, 2, c+48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8455477
	m.StepsLeft = b - 1
	Fn569(m, 2, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8482071
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	if t != 0 {
		goto f
	}
	j = 8466028
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn569(m, 2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[22]))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, _consts[23]))
	if g == 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 0 {
		h = g
		goto c
	}
b:
	h = 8533576
c:
	l = h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8485022
	m.StepsLeft = b - 1
	Fn569(m, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn568(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn521(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	e = 9004296
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 8465958
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 0 {
		h = f
		goto c
	}
	goto i
j:
	m.StepsLeft = b - 1
	d = Fn4426(m, 11164772, 8485008, 14)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 6 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn473(m, k+16, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z + 16
	goto k
}
func Fn662(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, f, s, g, t, h, u, i, v int32
	var w, j, x, y, k, z, A, l, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn660(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2631(m, c, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-d))))
	*(*uint8)(unsafe.Add(a, uint32(c-d))) = uint8(q)
	e = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = r
	f = 7
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0-f))))
	*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(s)
	g = 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-g))))
	*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(t)
	h = 28
	u = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	*(*int32)(unsafe.Add(a, uint32(c-h))) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if i != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if j != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn490(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-32))) = v
	goto c
d:
	m.StepsLeft = b - 1
	x = Fn490(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-24))) = x
	goto e
f:
	m.StepsLeft = b - 1
	z = Fn490(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-20))) = z
	goto g
h:
	m.StepsLeft = b - 1
	B = Fn493(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = B
	goto i
}
func Fn702(m *base.Module, l0 int32) {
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
	if k != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 16
	r = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	Fn4551(m, r, 8436481, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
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
	if e == 2 {
		d = f
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = l + 16
	h = *(*int32)(unsafe.Add(b, _consts[24]))
	if e != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	i = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = o + i
	m.StepsLeft = a - 1
	Fn4551(m, h, 8436586, c+i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn4551(m, h, 8436707, c+32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn728(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, d, h, v, i, w, e, x, j, k, y, z, l, n, o int32
	var p, A, q, r, B, C, c, D, E, s, t, F, G, H, I, f int32
	var J int32
	g = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto d
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	j = 1
	k = d + 12
	m.StepsLeft = b - 1
	y = Fn2829(m, e, k, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		q = k
		goto b
	}
	l = 9
	n = e
	o = j
	p = 4
f:
	m.StepsLeft = b - 1
	Fn2807(m, l, o, 0, p, n)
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
b:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	c = d + 4
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[26])) = C
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	s = 16
	t = l0 + s
	m.StepsLeft = b - 1
	F = Fn727(m, t, r+s, B)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[27])) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[26])) = I
	if F == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = h
		n = g
		o = g
		p = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	q = e
	goto b
g:
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	goto h
}
func Fn732(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, o, n, q, r, p)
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
	D = Fn642(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn731(m, d, e)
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
	Fn2806(m, t, t)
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
	v = *(*int32)(unsafe.Add(b, uint32(f)+268))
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
	K = *(*int32)(unsafe.Add(b, uint32(f)+284))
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
func Fn740(m *base.Module, l0 int32, l1 int32) {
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
	Fn462(m, j, C)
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
	Fn702(m, l)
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
	Fn464(m, c, v)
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
	s = Fn4619(m, r)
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
	Fn463(m, c, y)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, o, n, q, r, p)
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
	D = Fn642(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn740(m, d, e)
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
	Fn2806(m, t, t)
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
	v = *(*int32)(unsafe.Add(b, uint32(f)+268))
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
	K = *(*int32)(unsafe.Add(b, uint32(f)+284))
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
func Fn743(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[30]))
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
	l = Fn2838(m, i, g, 8463605, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto d
	}
e:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	g = l0 + f
	goto c
a:
	m.StepsLeft = c
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn744(m, o, p, q, r, s)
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
	goto e
}
func Fn757(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, c, r, s, t, h, u, v, w, i, j, d, x, y, z int32
	var A, B, f, e, k, l, n, C, D, E int32
	var o, F, p int64
	q = m.G0
	g = 16
	c = q - g
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if s == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	u = Fn2838(m, r, h, 8526769, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	j = i - 8
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn486(m, d, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	f = B
g:
	e = c + 8
	o = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if uint64(o-2147483648) <= 18446744069414584319 {
		goto h
	}
	if e != 0 {
		goto i
	}
	p = o
j:
	l = base.I32_wrap_i64(p)
k:
	n = l
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = l0 + g
	goto d
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn702(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	f = d
	goto g
h:
	k = 0
	if e == k {
		l = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	n = 0
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	F = *(*int64)(unsafe.Add(a, uint32(f)+176))
	p = F
	goto j
m:
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn4551(m, D, 8443261, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn807(m *base.Module, l0 int32, l1 int32) {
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
	Fn808(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4459(m, l1, 8401593, 5, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn808(m, l, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4459(m, l1, 8403488, 7, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn808(m, r, s, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4459(m, l1, 8498334, 3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn809(m, w, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4459(m, l1, 8465268, 8, c)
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
	B = Fn4459(m, l1, 8424945, 11, c)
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
	E = Fn4459(m, l1, 8481320, 18, c)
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
	H = Fn4459(m, l1, 8481339, 16, c)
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
func Fn812(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, ad, e, f, x, y, z, g, A, B, h, i, C, D, E, j int32
	var F, G, k, l, H, I, J, n, K, L, o, p, N, O, P, q int32
	var Q, R, S, r, s, T, U, V, t, W, X, c, u, v, Y, Z int32
	var aa, w, ab, ac int32
	var ae int64
	d = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch ad - 3 {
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
	u = l0 + 16
	v = 8481320
	Y = 18
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Z == aa {
		goto k
	}
	ac = Z - aa
l:
	m.StepsLeft = a
	return base.B2i32(ac == 0)
h:
	S = 16
	r = l0 + S
	s = 8481339
	T = S
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if U == V {
		goto n
	}
	X = U - V
o:
	c = base.B2i32(X == 0)
	goto a
g:
	o = l0 + 16
	p = 8424945
	N = 11
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O == P {
		goto q
	}
	R = O - P
r:
	if R == 0 {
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
	k = l0 + 16
	l = 8498334
	H = 3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I == J {
		goto t
	}
	L = I - J
u:
	if L == 0 {
		goto b
	}
	c = d
	goto a
e:
	h = l0 + 16
	i = 8403488
	C = 7
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == E {
		goto w
	}
	G = D - E
x:
	if G == 0 {
		goto b
	}
	c = d
	goto a
d:
	e = l0 + 16
	f = 8401593
	x = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == z {
		goto z
	}
	B = y - z
A:
	if B != 0 {
		c = d
		goto a
	}
	goto b
z:
	g = 1
	A = x - g
	if A != 0 {
		e = e + g
		f = f + g
		x = A
		goto y
	}
	B = 0
	goto A
w:
	j = 1
	F = C - j
	if F != 0 {
		h = h + j
		i = i + j
		C = F
		goto v
	}
	G = 0
	goto x
t:
	n = 1
	K = H - n
	if K != 0 {
		k = k + n
		l = l + n
		H = K
		goto s
	}
	L = 0
	goto u
q:
	q = 1
	Q = N - q
	if Q != 0 {
		o = o + q
		p = p + q
		N = Q
		goto p
	}
	R = 0
	goto r
n:
	t = 1
	W = T - t
	if W != 0 {
		r = r + t
		s = s + t
		T = W
		goto m
	}
	X = 0
	goto o
k:
	w = 1
	ab = Y - w
	if ab != 0 {
		u = u + w
		v = v + w
		Y = ab
		goto j
	}
	ac = 0
	goto l
}
func Fn824(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, h, i, j, u, f, k, v, w, x, l, n, o, p int32
	var y, z, d, A, q, g, r, s, B, C int32
	_ = B
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		q = e
		goto c
	}
	f = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k == 6 {
		goto f
	}
	if k == 1 {
		d = 0
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn2829(m, f, c+12, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto g
	}
	l = 9
	n = f
	o = 1
	p = 5
h:
	m.StepsLeft = a - 1
	Fn2807(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto j
	}
	s = 4
k:
	m.StepsLeft = a - 1
	B = Fn2276(m, s, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto i
c:
	g = q
	r = 0
	goto d
a:
	if d == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	g = d + 16
	r = A
	goto d
f:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	d = z
	goto a
e:
	i = 1
	j = 0
	m.StepsLeft = a - 1
	Fn2806(m, j, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		l = i
		n = e
		o = j
		p = 0
		goto h
	}
b:
	m.StepsLeft = a
	return
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = x
	goto a
l:
	q = 0
	goto c
j:
	s = 2
	goto k
}
func Fn852(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, p, g, q, h, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != f {
		goto d
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	s = Fn2826(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
	n = 22
g:
	m.StepsLeft = b - 1
	Fn2807(m, l, j, 0, n, k)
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
	if w == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_ceil(z)
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn2806(m, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	m.StepsLeft = b - 1
	y = Fn4360(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, p, g, q, h, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != f {
		goto d
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	s = Fn2826(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
	n = 22
g:
	m.StepsLeft = b - 1
	Fn2807(m, l, j, 0, n, k)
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
	if w == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_floor(z)
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn2806(m, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	m.StepsLeft = b - 1
	y = Fn4360(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn861(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, E, e, F, r, G, k, H, s, I, J, l, K, t, L, N int32
	var u, n, v, w, i, f, j, x, y, z, A, B, C, O int32
	var P, g, d, Q, R, S, h, T, o, c float64
	var D, p int64
	q = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != 2 {
		goto f
	}
	k = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 5 {
		goto g
	}
	s = 1
	m.StepsLeft = a - 1
	I = Fn2825(m, k, e+8, s)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		x = k
		y = s
		goto c
	}
h:
	l = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if K != 5 {
		goto i
	}
	u = l
j:
	g = *(*float64)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	d = *(*float64)(unsafe.Add(b, uint32(e)+8))
	if base.F64_eq(g, g)&base.F64_eq(d, d) == 0 {
		goto k
	}
	D = base.I64_reinterpret_f64(g)
	n = base.I32_wrap_i64(int64(uint64(D) >> 32))
	v = base.I32_wrap_i64(D)
	if n-1072693248|v == 0 {
		goto l
	}
	w = int32(uint32(n)>>30) & 2
	p = base.I64_reinterpret_f64(d)
	i = w | base.I32_wrap_i64(int64(uint64(p)>>63))
	f = base.I32_wrap_i64(int64(uint64(p)>>32)) & 2147483647
	if f|base.I32_wrap_i64(p) == 0 {
		goto m
	}
	j = n & 2147483647
	if j|v == 0 {
		goto n
	}
	if j == 2146435072 {
		goto o
	}
	if base.B2i32(f != 2146435072)&base.B2i32(uint32(f) <= uint32(j+67108864)) == 0 {
		goto p
	}
	if w != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	S = Fn6058(m, base.F64_abs(base.F64_div(d, g)))
	b = m.M
	a = m.StepsLeft
	h = S
s:
	switch i - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
		o = h
	}
d:
	c = o
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
w:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2807(m, C, B, 0, z, A)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto w
f:
	r = 2
	m.StepsLeft = a - 1
	Fn2806(m, r, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		z = 0
		A = q
		B = q
		C = 1
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	z = 20
	A = x
	B = y
	C = 9
	goto e
g:
	P = *(*float64)(unsafe.Add(b, uint32(k)))
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = P
	goto h
i:
	t = 2
	m.StepsLeft = a - 1
	L = Fn2825(m, l, e, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		x = l
		y = t
		goto c
	}
	u = e
	goto j
k:
	c = base.F64_add(d, g)
	goto a
l:
	m.StepsLeft = a - 1
	Q = Fn6058(m, d)
	b = m.M
	a = m.StepsLeft
	c = Q
	goto a
m:
	switch i - 2 {
	case 0:
		goto x
	case 1:
	default:
		o = d
		goto d
	}
	c = float64(-3.141592653589793)
	goto a
x:
	c = float64(3.141592653589793)
	goto a
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
y:
	T = *(*float64)(unsafe.Add(b, uint32(i<<3)+uint32(_consts[33])))
	o = T
	goto d
o:
	if f != 2146435072 {
		goto y
	}
	R = *(*float64)(unsafe.Add(b, uint32(i<<3)+uint32(_consts[34])))
	c = R
	goto a
p:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
q:
	if uint32(f+67108864) < uint32(j) {
		h = float64(0)
		goto s
	}
	goto r
v:
	c = base.F64_add(base.F64_add(h, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
u:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(h, float64(-1.2246467991473532e-16)))
	goto a
t:
	c = base.F64_neg(h)
	goto a
}
func Fn889(m *base.Module, l0 int32, l1 int32) {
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
	if n == 4 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn2823(m, l1, d+12, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = r
d:
	if f != 0 {
		goto e
	}
	e = 1
f:
	m.StepsLeft = a - 1
	c = Fn4609(m, e&8+24)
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
	*(*uint8)(unsafe.Add(b, uint32(e+c+16))) = uint8(j)
	g = f
	h = e + 15
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g&15)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(b, uint32(h+c))) = uint8(t)
	k = int32(uint32(g) >> 4)
	if k != 0 {
		g = k
		h = h - 1
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
h:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	f = i
	goto d
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2808(m, 1, 0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
e:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto f
}
func Fn893(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, an, c, ao, D, ap, n, aq, E, ar, as, o, at, F, au, av int32
	var G, H, p, I, J, K, L, q, h, N, O, P, r, i, Q, R int32
	var s, S, T, j, U, V, W, X, Y, Z, aw int32
	var ax, k, d, aa, ab, f float64
	var g, t, e, ac, ad, ae, af, u, ag, ah, ai, v, w, x, aj, ak int64
	var y, z, l, A, al, B, am int64
	C = 0
	an = m.G0
	c = an - 16
	m.G0 = c
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ao != 2 {
		goto g
	}
	n = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aq == 5 {
		goto h
	}
	E = 1
	m.StepsLeft = a - 1
	ar = Fn2825(m, n, c+8, E)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		U = n
		V = E
		goto c
	}
i:
	o = l0 - -64
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if at != 5 {
		goto j
	}
	G = o
k:
	k = *(*float64)(unsafe.Add(b, uint32(G)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	d = *(*float64)(unsafe.Add(b, uint32(c)+8))
	g = base.I64_reinterpret_f64(k)
	t = g << 1
	if base.B2i32(t == 0)|base.F64_ne(k, k) == 0 {
		goto l
	}
m:
	aa = base.F64_mul(d, k)
	f = base.F64_div(aa, aa)
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
n:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2807(m, Z, Y, 0, W, X)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto n
g:
	D = 2
	m.StepsLeft = a - 1
	Fn2806(m, D, D)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		W = 0
		X = C
		Y = C
		Z = 1
		goto d
	}
b:
	m.StepsLeft = a
	return
c:
	W = 20
	X = U
	Y = V
	Z = 9
	goto d
h:
	ax = *(*float64)(unsafe.Add(b, uint32(n)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = ax
	goto i
j:
	F = 2
	m.StepsLeft = a - 1
	au = Fn2825(m, o, c, F)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		U = o
		V = F
		goto c
	}
	G = c
	goto k
o:
	ac = e << 1
	if uint64(ac) <= uint64(t) {
		goto p
	}
	I = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if p == 0 {
		goto q
	}
	h = p
	u = e&4503599627370495 | 4503599627370496
r:
	if I == 0 {
		goto s
	}
	i = I
	v = g&4503599627370495 | 4503599627370496
t:
	if i < h {
		goto u
	}
	y = u
	s = h
v:
	z = y - v
	if z < 0 {
		l = y
		goto e
	}
	if z != 0 {
		l = z
		goto e
	}
	f = base.F64_mul(d, float64(0))
	goto a
l:
	e = base.I64_reinterpret_f64(d)
	H = 2047
	p = base.I32_wrap_i64(int64(uint64(e)>>52)) & H
	if p != H {
		goto o
	}
	goto m
p:
	if ac == t {
		goto w
	}
	ab = d
x:
	f = ab
	goto a
w:
	ab = base.F64_mul(d, float64(0))
	goto x
q:
	J = 0
	ad = e << 12
	if 0 <= ad {
		goto y
	}
	q = J
z:
	h = q
	u = e << (uint(base.I64_extend_i32_u(1-q)) % 64)
	goto r
y:
	ae = ad
	K = J
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K - 1
	af = ae << 1
	if 0 <= af {
		ae = af
		K = L
		goto A
	}
	q = L
	goto z
s:
	N = 0
	ag = g << 12
	if 0 <= ag {
		goto B
	}
	r = N
C:
	i = r
	v = g << (uint(base.I64_extend_i32_u(1-r)) % 64)
	goto t
B:
	ah = ag
	O = N
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = O - 1
	ai = ah << 1
	if 0 <= ai {
		ah = ai
		O = P
		goto D
	}
	r = P
	goto C
u:
	w = u
	Q = h
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w - v
	if x < 0 {
		aj = w
		goto f
	}
	if x != 0 {
		aj = x
		goto f
	}
	f = base.F64_mul(d, float64(0))
	goto a
F:
	y = ak
	s = i
	goto v
f:
	ak = aj << 1
	R = Q - 1
	if i < R {
		w = ak
		Q = R
		goto E
	}
	goto F
e:
	if uint64(l) <= 4503599627370495 {
		goto G
	}
	B = l
	j = s
H:
	if 0 < j {
		goto I
	}
	am = int64(uint64(B) >> (uint(base.I64_extend_i32_u(1-j)) % 64))
J:
	f = base.F64_reinterpret_i64(e&int64(-9223372036854775807-1) | am)
	goto a
G:
	A = l
	S = s
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = S - 1
	al = A << 1
	if uint64(A) < 2251799813685248 {
		A = al
		S = T
		goto K
	}
	B = al
	j = T
	goto H
I:
	am = B - 4503599627370496 | base.I64_extend_i32_u(j)<<52
	goto J
}
func Fn895(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, c, s, g, t, d, u, h, v, w, e, x, i, y, z int32
	var j, k, l, n, o, p, q, A int32
	var B, C, D, E float64
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 2 {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 5 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	v = Fn2825(m, d, c+8, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		k = d
		l = h
		goto b
	}
f:
	e = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x != 5 {
		goto g
	}
	j = e
h:
	C = *(*float64)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	D = *(*float64)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	E = Fn6078(m, D, C)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l1))) = E
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2807(m, q, p, 0, n, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
d:
	g = 2
	m.StepsLeft = a - 1
	Fn2806(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = 0
		o = f
		p = f
		q = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	n = 20
	o = k
	p = l
	q = 9
	goto c
e:
	B = *(*float64)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = B
	goto f
g:
	i = 2
	m.StepsLeft = a - 1
	y = Fn2825(m, e, c, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		k = e
		l = i
		goto b
	}
	j = c
	goto h
}
func Fn911(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, g, o, p, q, r, s, h, d, t, i, j, f int32
	var u int32
	var v, e, w int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g-4)))
	p = *(*int32)(unsafe.Add(a, uint32(g-8)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	j = d + 16
	f = j
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == base.I64_extend_i32_u(i)<<3 {
		goto e
	}
	w = int64(uint64(v) >> (uint(e&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	f = f + 1
	e = e + 8
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(u)
	goto a
	goto a
}
func Fn914(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, c, f, n, o, p, g, q, r, e, s, t, u int32
	var v, h, w, x, y, z, A, B, i, C, D, E int32
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 8
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(n) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != 0 {
		e = g
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn2533(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	m.StepsLeft = b - 1
	s = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	x = *(*int32)(unsafe.Add(a, uint32(c-4)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, x, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4458(m, D, 8422674, 8, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	o = Fn78(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto c
f:
	i = 0
	m.StepsLeft = b - 1
	Fn2776(m, i, 8507217, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn917(m *base.Module, l0 int32, l1 int32) {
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
	p = 9193888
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
		Fn919(m, l1, F)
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
			Fn919(m, l1, p+e)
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
		Fn919(m, l1, K)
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
			Fn919(m, l1, t+f)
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
func Fn939(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, x, o, y, z, A, B, C, p, q, g, r, h, i int32
	var j, D, E, s, F, t int32
	var d, e, k, l, n, G, u, v int64
	f = 0
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn4111(m, x, o, y, c, f, f, f)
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
	D = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn4551(m, D, 8471818, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 8
	u = d
f:
	m.StepsLeft = b - 1
	Fn4337(m, c)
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
	v = d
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
	k = d
	n = d
	i = j
	e = k
	l = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == base.I64_extend_i32_u(h)<<3 {
		s = h
		u = l
		goto f
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	k = e + 8
	n = G<<(uint(e)%64) + l
	i = j
	e = k
	l = n
	goto j
h:
	h = r
	goto i
}
func Fn956(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, d, e, g, s, h, t, u, v, i, w, j, x, k, l int32
	var y, z, f, n, o, p, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	t = Fn4393(m, e, d)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
b:
	m.G0 = b + 32
	n = 0 - f
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = base.B2i32(uint32(p) < uint32(o)) - base.B2i32(uint32(o) < uint32(p))
g:
	m.StepsLeft = c
	return q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	y = Fn4392(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = x
	l = 4
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto k
	}
	i = 262
l:
	k = d
	l = i
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s < g {
		goto m
	}
	h = -1
n:
	f = h
	goto b
m:
	h = 1
	goto n
a:
	m.StepsLeft = c
	return 0
k:
	i = 6
	goto l
h:
	j = 6
	goto i
f:
	q = n
	goto g
}
func Fn957(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	s = Fn4393(m, e, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
f:
	if f != 0 {
		g = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.B2i32(uint32(p) < uint32(o)) - base.B2i32(uint32(o) < uint32(p))
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	x = Fn4392(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = w
	n = 4
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto j
	}
	j = 262
k:
	l = d
	n = j
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < h {
		goto l
	}
	i = -1
m:
	g = i
	goto b
l:
	i = 1
	goto m
a:
	m.StepsLeft = c
	return 0
j:
	j = 6
	goto k
g:
	k = 6
	goto h
}
func Fn959(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, o, p, q, r, s, c, f, d, g, j, t, k, l, u int32
	var v, w, h, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e&64 == 0 {
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = q
	f = r
	d = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return d
b:
	if e&32 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e | 32
		goto c
	}
	i = 0
	m.StepsLeft = a - 1
	Fn5906(m, i, 2, 8502164, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
h:
	m.StepsLeft = a
	return 0
e:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if g == 0 {
		h = d
		goto a
	}
	if g == 10 {
		goto i
	}
	k = c
	l = g
j:
	if l != 7 {
		h = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	v = Fn959(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	h = v + d
a:
	c = c + (p<<1&8 ^ 24)
	f = f - 1
	d = h
	goto d
i:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	k = j + 8
	l = t
	goto j
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = n & -97
	goto g
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, r, k, s, l, t, u, c, n, o, p, v, d, w, x int32
	var y, z, A, B, e, f, g, h, C, D, q, E int32
	i = 0
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != j {
		goto d
	}
	l = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 10 {
		goto e
	}
	c = l
f:
	n = 1
	o = 6
	p = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 7 {
		e = o
		f = c
		g = p
		h = n
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4449(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 7 {
		goto a
	}
	e = o
	f = c
	g = p
	h = n
c:
	m.StepsLeft = b - 1
	Fn2807(m, g, h, 0, e, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != 0 {
		goto g
	}
	q = 340
h:
	m.StepsLeft = b - 1
	Fn4503(m, D, q, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
d:
	k = 1
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = 0
		f = i
		g = j
		h = i
		goto c
	}
b:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	c = u + 8
	goto f
g:
	q = 339
	goto h
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, c, k, r, l, n, s, t, e, o, p, u, v, f, g int32
	var h, i, w, x, j, y int32
	d = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k&-2 != 2 {
		goto e
	}
	l = l0 - -64
	n = 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if s != 7 {
		goto f
	}
	if k == 2 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch t - 2 {
	case 0:
		goto h
	case 1:
		e = 1
		goto c
	default:
	}
	o = 3
	p = l0 + 80
	m.StepsLeft = a - 1
	u = Fn2819(m, p, c+15, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto i
	}
	f = p
	g = n
	h = o
	i = 2
d:
	m.StepsLeft = a - 1
	Fn2807(m, g, h, 0, i, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1011(m, l1, l0+48, l, j&1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
i:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	j = x
	goto b
e:
	m.StepsLeft = a - 1
	Fn2806(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = d
		g = 1
		h = d
		i = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	f = l
	g = n
	h = 2
	i = 6
	goto d
g:
	j = 0
	goto b
c:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(e)
	j = e
	goto b
h:
	e = 0
	goto c
}
func Fn1024(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn4449(m, e)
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
	Fn2807(m, h, i, 0, f, g)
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
	Fn1025(m, d+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Fn1023(m, d, c)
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
	Fn2806(m, l, l)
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
func Fn1094(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, i, j, k, r, l, n, o, s, d, t, u, p, v, w int32
	var e, f, g, h, x, y, z, A, B int32
	var C int64
	_ = A
	q = m.G0
	c = q - 32
	m.G0 = c
	i = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto d
	}
	n = l0 + 48
	o = 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 7 {
		e = i
		f = n
		g = o
		h = 6
		goto c
	}
	if j == 1 {
		goto b
	}
	d = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if t == 4 {
		goto e
	}
	p = 2
	m.StepsLeft = a - 1
	v = Fn2822(m, d, c+28, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = p
	f = d
	g = o
	h = 0
c:
	m.StepsLeft = a - 1
	Fn2807(m, g, e, 0, h, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1025(m, c+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = C
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	A = Fn1093(m, c+8, n, z, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	k = 1
	m.StepsLeft = a - 1
	Fn2806(m, k, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = 0
		e = l
		f = 0
		g = k
		h = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = u
	goto b
}
func Fn1101(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn2832(m, n, b+80, b+60, 0, b+56)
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
	Fn2807(m, g, h, i, j, f)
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
	Fn2833(m, r)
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
	D = Fn1102(m, y, s, r, t, l1, t)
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
	Fn2806(m, k, k)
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
func Fn1103(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn2832(m, n, b+80, b+60, 0, b+56)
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
	Fn2807(m, g, h, i, j, f)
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
	Fn2833(m, r)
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
	D = Fn1102(m, y, s, r, l1, t, t)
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
	Fn2806(m, k, k)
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
func Fn1160(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, u, g, v, d, w, x, h, y, z, e, A, i, j int32
	var B, C, D, k, E, l, F, G, n, o, p, q, r, s, H int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = b - 1
	y = Fn2829(m, d, c+12, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = d
		o = h
		goto b
	}
f:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 6 {
		goto g
	}
	j = 2
	m.StepsLeft = b - 1
	B = Fn2829(m, e, c+8, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		n = e
		o = j
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 16
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	if F == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	G = Fn6137(m, E+l, k+l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2807(m, s, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
d:
	g = 2
	m.StepsLeft = b - 1
	Fn2806(m, g, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = 0
		q = f
		r = f
		s = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	p = 4
	q = n
	r = o
	s = 9
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = i
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[37])) = 28034768
	goto j
}
func Fn1182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, H, c, I, n, t, o, p, u, v, J, i, w, K, j int32
	var x, L, N, O, y, z, P, Q, g, q, h, A, r, s, B, C int32
	var R, k, D, S, l, E, T, U, V, F, G, W, X, e, Y, Z int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	d = Fn4609(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	c = d + 16
	if f != 0 {
		goto e
	}
f:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(f+c))) = uint8(I)
	if l2 == 1 {
		goto g
	}
	if l2 <= 0 {
		goto h
	}
	q = l2 - 1
	h = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 0
	if h == A {
		goto j
	}
	r = c + h
	s = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = s + (r - 1)
	if uint32(B) < uint32(c) {
		goto l
	}
	C = s - 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if R == 47 {
		s = C
		goto k
	}
	k = C
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = k + r
	if uint32(c) <= uint32(D) {
		goto n
	}
	U = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(U)
	e = 1
a:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	if uint32(h) <= uint32(e) {
		goto d
	}
	if q != 0 {
		q = q - 1
		h = e
		goto i
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, c, l1+16, f)
	goto f
h:
	m.StepsLeft = a - 1
	Fn2810(m, 2, 8554538, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	m.StepsLeft = a
	return
g:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	t = 0
	if n == t {
		goto o
	}
	o = c + n
	p = t
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = p + (o - 1)
	if uint32(u) < uint32(c) {
		goto q
	}
	v = p - 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if J == 47 {
		p = v
		goto p
	}
	i = v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = i + o
	if uint32(c) <= uint32(w) {
		goto s
	}
	N = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(N)
	g = 1
b:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	goto d
o:
	g = 0
	goto b
q:
	Q = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(Q)
	g = 1
	goto b
t:
	y = n + j
	z = 1
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(c+y+z))) = uint8(P)
	g = y + z
	goto b
u:
	O = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(O)
	g = 1
	goto b
s:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if K != 47 {
		i = i - 1
		goto r
	}
	j = i
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = j + o
	if uint32(x) < uint32(c) {
		goto u
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if L != 47 {
		goto t
	}
	j = j - 1
	goto v
j:
	e = 0
	goto a
l:
	X = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(X)
	e = 1
	goto a
w:
	F = h + l
	G = 1
	W = 0
	*(*uint8)(unsafe.Add(b, uint32(c+F+G))) = uint8(W)
	e = F + G
	goto a
x:
	V = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(V)
	e = 1
	goto a
n:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if S != 47 {
		k = k - 1
		goto m
	}
	l = k
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = l + r
	if uint32(E) < uint32(c) {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if T != 47 {
		goto w
	}
	l = l - 1
	goto y
}
func Fn1183(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, f, p, q, r, h, i, j, s, t, u, e, g int32
	var v, k, w, l, x int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if f&65280 != 0 {
		goto d
	}
	h = f
e:
	if h&255 == 6 {
		goto f
	}
	j = b + 16
	m.StepsLeft = c - 1
	s = Fn2830(m, j, b+12, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j
	g = u
b:
	m.StepsLeft = c - 1
	Fn1182(m, l0, g, 1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != b+16 {
		goto h
	}
	l = e
i:
	m.StepsLeft = c - 1
	Fn4337(m, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = b + 32
	m.StepsLeft = c
	return
g:
	k = b + 16
	m.StepsLeft = c - 1
	Fn2808(m, 1, 4, k)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = k
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l1
	g = d
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = r
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = b + 16
	g = i
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn1194(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, H, c, I, n, J, d, K, L, o, N, O, e, P, p, q int32
	var Q, R, r, s, f, t, S, u, g, h, i, v, w, x, j, y int32
	var k, z, A, B, C, D, E, F, G, T int32
	l = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if I != 2 {
		goto e
	}
	d = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = a - 1
	N = Fn2829(m, d, c+12, o)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		B = d
		C = o
		goto b
	}
g:
	e = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if P != 6 {
		goto h
	}
	r = e
i:
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	f = *(*int32)(unsafe.Add(b, uint32(s)+12))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	S = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if uint32(f) <= uint32(S) {
		goto j
	}
	A = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = A
l:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2807(m, G, F, 0, D, E)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
e:
	n = 2
	m.StepsLeft = a - 1
	Fn2806(m, n, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		D = 0
		E = l
		F = l
		G = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	D = 4
	E = B
	F = C
	G = 9
	goto c
f:
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = L
	goto g
h:
	p = 2
	q = c + 8
	m.StepsLeft = a - 1
	Q = Fn2829(m, e, q, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		B = e
		C = p
		goto b
	}
	r = q
	goto i
j:
	u = 16
	g = 0
	if f == g {
		k = g
		goto d
	}
	h = t + u
	i = s + u
	v = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if w == x {
		goto n
	}
	k = w - x
d:
	if k != 0 {
		goto o
	}
	z = 3
p:
	A = z
	goto k
n:
	j = 1
	y = v - j
	if y != 0 {
		h = h + j
		i = i + j
		v = y
		goto m
	}
	k = g
	goto d
o:
	z = 2
	goto p
}
func Fn1212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, s, f, t, g, d, u, h, i, v, w, j, k, l int32
	var n, x, y, o, z, p, q, A, B, C int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != e {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = b - 1
	v = Fn2829(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	j = i
	k = d
	l = 9
	n = 4
f:
	m.StepsLeft = b - 1
	Fn2807(m, l, j, 0, n, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch z {
	case 0:
		p = 8504044
		goto h
	case 1:
		goto i
	default:
	}
	p = 8510827
h:
	q = 0
	m.StepsLeft = b - 1
	Fn5906(m, q, 8192, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto g
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = y
	goto b
c:
	f = 1
	m.StepsLeft = b - 1
	Fn2806(m, f, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		j = g
		k = 0
		l = e
		n = g
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn1213(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, d, t, h, i, u, v, j, k, l, n int32
	var w, x, e, o, y, z, p, A int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	u = Fn2822(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	j = i
	k = d
	l = 9
f:
	n = 0
	m.StepsLeft = a - 1
	Fn2807(m, l, j, n, n, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	if 256 <= uint32(e) {
		goto h
	}
	p = e
i:
	A = *(*int32)(unsafe.Add(b, uint32(p&255<<2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	goto g
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn2806(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = 0
		k = 0
		l = f
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	e = h
	goto b
h:
	o = 0
	m.StepsLeft = a - 1
	Fn5906(m, o, 8192, 8552024, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	p = z
	goto i
}
func Fn1230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, f, s, g, t, h, d, u, i, j, v, w, k, l, n int32
	var o, x, y, e, z, A, p, B, C, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != f {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	v = Fn2829(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	k = j
	l = d
	n = 9
	o = 4
g:
	m.StepsLeft = b - 1
	Fn2807(m, n, k, 0, o, l)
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
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	p = Fn1231(m, e)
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
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = y
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn2806(m, g, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		k = h
		l = 0
		n = f
		o = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	e = i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
i:
	q = 6
	goto j
}
func Fn1302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, c, g, h, i, s, t, e, j, k, u, v, l, n, o int32
	var p, w, x, f, y, q, z int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto d
	}
	if g == 0 {
		f = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch t - 2 {
	case 0:
		goto e
	case 1:
		e = 1
		goto b
	default:
	}
	j = 1
	k = l0 + 48
	m.StepsLeft = b - 1
	u = Fn2819(m, k, c+15, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u != 0 {
		goto f
	}
	l = 9
	n = j
	o = k
	p = 2
g:
	m.StepsLeft = b - 1
	Fn2807(m, l, n, 0, p, o)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	y = *(*int32)(unsafe.Add(a, _consts[40]))
	if f&1 != 0 {
		goto i
	}
	q = 12
j:
	z = *(*int32)(unsafe.Add(a, uint32(y+q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto h
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	f = x
	goto a
d:
	h = 1
	i = 0
	m.StepsLeft = b - 1
	Fn2806(m, i, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		l = h
		n = i
		o = d
		p = 0
		goto g
	}
c:
	m.StepsLeft = b
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	f = e
	goto a
e:
	e = 0
	goto b
i:
	q = 144
	goto j
}
func Fn1390(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, f, r, N, s, O, n, P, t, u, Q, R, v, w, x, y int32
	var S, T, g, z, U, V, W, c, X, j, Y, k, Z, A, l, aa int32
	var o, d, B, C, D, E, p, F, G, H, q, I, J, ab, h, e int32
	var i, ac, K, ad int32
	L = m.G0
	f = L - 16
	m.G0 = f
	r = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != r {
		goto f
	}
	n = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 4 {
		goto g
	}
	u = 1
	m.StepsLeft = b - 1
	Q = Fn2822(m, n, f+12, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto h
	}
	v = u
	w = n
	x = 9
i:
	y = 0
	m.StepsLeft = b - 1
	Fn2807(m, x, v, y, y, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
j:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	if int32(base.Ui32(int32(2091007))>>(uint(g)%32))&1&base.B2i32(uint32(g) <= 20) == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[41])))
	c = W
e:
	if c&3 == 0 {
		d = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X == 0 {
		goto l
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Y == 0 {
		h = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		h = k
		goto b
	}
	A = 3
	l = c + A
	if l&A == 0 {
		d = l
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa == 0 {
		h = l
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto b
	}
	d = o
a:
	B = d - 5
	C = d - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	p = C + D
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = p
		goto m
	}
	H = E
	q = p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 0 {
		H = J
		q = q + I
		goto n
	}
	h = J
b:
	e = h - c
o:
	m.StepsLeft = b - 1
	i = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	K = i + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+K))) = uint8(ad)
	goto j
h:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = T
	goto d
f:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		v = 0
		w = 0
		x = r
		goto i
	}
c:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	g = t
	goto d
k:
	m.StepsLeft = b - 1
	z = Fn4488(m, 11246776, g)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(z)))
		V = *(*int32)(unsafe.Add(a, uint32(U)))
		c = V
		goto e
	}
	c = 8462229
	goto e
l:
	e = 0
	goto o
p:
	base.MemoryCopy(m, K, c, e)
	goto q
}
func Fn1399(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, o, i, p, c, q, r, s, t, u, v, w, x, y, z int32
	var A, e, B, C, D, E, f, j, d, g, F, G, H, I, J, K int32
	var k, l, L, N int32
	_, _, _, _ = r, t, H, J
	h = 0
	m.StepsLeft = a - 1
	n = Fn2391(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n&255 != 81 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn1403(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn1403(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn1400(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	x = Fn1400(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	m.StepsLeft = a - 1
	z = Fn2397(m, l0, 24, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1403(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e == 0 {
		goto d
	}
	f = e
e:
	if 256 < uint32(f) {
		goto b
	}
	j = f
	d = h
	g = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	i = 0
	m.StepsLeft = a - 1
	Fn5906(m, i, 2, 8562156, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	C = Fn2387(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = E
	goto e
g:
	m.StepsLeft = a - 1
	F = Fn2391(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn2391(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn2391(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = F + 1
	if k < d {
		goto h
	}
	l = k
i:
	L = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = L
	d = l
	g = g + 1
	goto f
h:
	l = d
	goto i
}
func Fn1423(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, v, i, c, j, k, w, d, x, y, z, A, B, l int32
	var n, o, p, q, r, s, C, e, t, D, u, E, F int32
	_ = E
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto b
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, _consts[42]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if w != x {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = A
b:
	m.StepsLeft = a - 1
	t = Fn1420(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	u = 0
	m.StepsLeft = a - 1
	E = Fn2397(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2807(m, p, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn2806(m, h, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		p = g
		q = h
		r = i
		s = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	if l != 0 {
		goto j
	}
	n = 9
k:
	if l != 0 {
		goto l
	}
	o = 15
m:
	p = n
	q = o
	r = j
	s = 1
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto b
n:
	m.StepsLeft = a - 1
	Fn2809(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
h:
	y = *(*int32)(unsafe.Add(b, _consts[43]))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y != z {
		goto n
	}
	goto i
j:
	n = 1
	goto k
l:
	o = 0
	goto m
}
func Fn1459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, k, f, l, n, o, c, p, q, r, s, t, u, g int32
	var h, v, d, w int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if i&83 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn2846(m, l2, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2867(m, l2, 8398061, 7)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(u)+184))
	if g != 0 {
		goto g
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn2866(m, l2, 8398061, 7, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = c + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4337(m, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn4111(m, g, h, v, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, D, i, d, j, k, E, F, l, G, H, I, J, K, L int32
	var aA, N, O, P, Q, n, e, o, p, R, S, q, T, U, V, W int32
	var X, Y, aB, Z, aa, ab, ac, r, f, s, t, ad, ae, u, af, ag int32
	var ah, ai, aj, ak, aC, al, am, an, ao, ap, v, g, w, x, aq, ar int32
	var y, as, at, au, av, aw, ax, aD, ay, h, aE, aF, aG, aH, c, aI int32
	var az, aJ, aK, z int32
	var A, aL int64
	B = 8447624
	if l1 == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C == 0 {
		goto e
	}
	D = 1
	i = l0 + D
	d = B
	j = l1 - D
	k = C
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(j == E)|(base.B2i32(k != F)|base.B2i32(F == E)) != 0 {
		I = d
		J = k
		goto g
	}
	l = 1
	G = d + l
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if H != 0 {
		i = i + l
		d = G
		j = j - l
		k = H
		goto f
	}
	I = G
	J = 0
g:
	K = I
	L = J
h:
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	N = L - aA
i:
	if N == 0 {
		h = 9205688
		goto a
	}
	O = 8447620
	if l1 == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if P == 0 {
		goto k
	}
	Q = 1
	n = l0 + Q
	e = O
	o = l1 - Q
	p = P
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(o == R)|(base.B2i32(p != S)|base.B2i32(S == R)) != 0 {
		V = e
		W = p
		goto m
	}
	q = 1
	T = e + q
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U != 0 {
		n = n + q
		e = T
		o = o - q
		p = U
		goto l
	}
	V = T
	W = 0
m:
	X = V
	Y = W
n:
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = Y - aB
o:
	if Z == 0 {
		h = 9205724
		goto a
	}
	aa = 8394711
	if l1 == 0 {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ab == 0 {
		goto q
	}
	ac = 1
	r = l0 + ac
	f = aa
	s = l1 - ac
	t = ab
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(s == ad)|(base.B2i32(t != ae)|base.B2i32(ae == ad)) != 0 {
		ah = f
		ai = t
		goto s
	}
	u = 1
	af = f + u
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ag != 0 {
		r = r + u
		f = af
		s = s - u
		t = ag
		goto r
	}
	ah = af
	ai = 0
s:
	aj = ah
	ak = ai
t:
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	al = ak - aC
u:
	if al == 0 {
		h = 9205760
		goto a
	}
	am = 0
	an = 8474546
	if l1 == am {
		goto v
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ao == 0 {
		goto w
	}
	ap = 1
	v = l0 + ap
	g = an
	w = l1 - ap
	x = ao
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 0
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(w == aq)|(base.B2i32(x != ar)|base.B2i32(ar == aq)) != 0 {
		au = g
		av = x
		goto y
	}
	y = 1
	as = g + y
	at = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if at != 0 {
		v = v + y
		g = as
		w = w - y
		x = at
		goto x
	}
	au = as
	av = 0
y:
	aw = au
	ax = av
z:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	ay = ax - aD
A:
	if ay != 0 {
		z = am
		goto c
	}
	h = 9205796
a:
	if l4 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aG = Fn4588(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = aG
C:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = A
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = A
	aI = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(aI)
	aL = int64(*(*int32)(unsafe.Add(b, _consts[44])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	az = Fn2377(m, h, c, l4, 8558101)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if az != 0 {
		z = az
		goto c
	}
	if l4 != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
E:
	z = 0
c:
	m.StepsLeft = a
	return z
d:
	N = 0
	goto i
e:
	K = B
	L = 0
	goto h
j:
	Z = 0
	goto o
k:
	X = O
	Y = 0
	goto n
p:
	al = 0
	goto u
q:
	aj = aa
	ak = 0
	goto t
v:
	ay = 0
	goto A
w:
	aw = an
	ax = 0
	goto z
B:
	m.StepsLeft = a - 1
	aE = Fn4614(m, 32)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		c = aE
		goto C
	}
b:
	m.StepsLeft = a
	return 0
D:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto E
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, d, x, i, y, q, R, f, S, z, T, r, U, V, j, c int32
	var W, k, X, l, Y, A, n, Z, s, e, B, C, D, E, t, F int32
	var G, H, u, I, J, aa, g, K, ab, ac, L, ad, ae, af, ag, N int32
	var ah, ai, aj, O, o, v, ak, h, al, P, am, w, an, ao, p int32
	_ = ab
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 0
	x = 8388841
	i = d + 28
	if l1 != 0 {
		q = l1
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(i)))
	if y != 0 {
		q = y
		goto f
	}
	j = 0
d:
	c = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto j
	}
	m.G0 = d + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	R = Fn6151(m, q, x)
	b = m.M
	a = m.StepsLeft
	f = R + q
	S = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if S == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	T = Fn6139(m, f, x)
	b = m.M
	a = m.StepsLeft
	r = T + f
	U = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if U != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	j = f
	goto d
k:
	z = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = z
	j = z
	goto d
l:
	V = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(V)
	*(*int32)(unsafe.Add(b, uint32(i))) = r + 1
	j = f
	goto d
j:
	if c&3 == 0 {
		e = c
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W == 0 {
		goto m
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		g = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Y == 0 {
		g = l
		goto c
	}
	A = 3
	n = c + A
	if n&A == 0 {
		e = n
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if Z == 0 {
		g = n
		goto c
	}
	s = c + 4
	if s&3 != 0 {
		g = s
		goto c
	}
	e = s
b:
	B = e - 5
	C = e - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto n
	}
	H = E
	u = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aa != 0 {
		H = J
		u = u + I
		goto o
	}
	g = J
c:
	K = g - c
p:
	m.StepsLeft = a - 1
	ab = Fn195(m, c, c, K)
	b = m.M
	a = m.StepsLeft
	if l2 == 0 {
		goto g
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	m.StepsLeft = a - 1
	L = Fn537(m, c, 0, ac&1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if L != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = c
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8559888, d+16)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	if l3 == 0 {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	m.StepsLeft = a - 1
	N = Fn537(m, c, 0, ag&1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if N != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8559888, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	O = 8388841
	o = d + 28
	v = *(*int32)(unsafe.Add(b, uint32(o)))
	if v != 0 {
		goto s
	}
	p = 0
e:
	c = p
	goto i
m:
	K = 0
	goto p
a:
	m.StepsLeft = a
	return
q:
	m.StepsLeft = a - 1
	Fn542(m, l0+8, L)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
r:
	m.StepsLeft = a - 1
	Fn542(m, l0+20, N)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
s:
	m.StepsLeft = a - 1
	ak = Fn6151(m, v, O)
	b = m.M
	a = m.StepsLeft
	h = ak + v
	al = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if al == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	am = Fn6139(m, h, O)
	b = m.M
	a = m.StepsLeft
	w = am + h
	an = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if an != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	p = h
	goto e
t:
	P = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = P
	p = P
	goto e
u:
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ao)
	*(*int32)(unsafe.Add(b, uint32(o))) = w + 1
	p = h
	goto e
}
func Fn1502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, K, d, u, L, v, N, g, O, w, x, P, Q, R, c, y int32
	var S, h, T, i, U, j, V, k, W, n, e, z, A, B, C, o int32
	var D, E, F, p, G, H, X, f, I, q, r, s, t, Y, Z, J int32
	var aa int32
	l = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	u = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != u {
		goto f
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto g
	}
	x = 1
	m.StepsLeft = a - 1
	P = Fn2829(m, g, d+28, x)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+28))
	c = R
i:
	if c == 0 {
		goto d
	}
	y = 16
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + y
	if h&3 == 0 {
		e = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		goto j
	}
	i = c + 17
	if i&3 == 0 {
		e = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		f = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		f = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if W == 0 {
		f = k
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		f = n
		goto b
	}
	e = n
a:
	z = e - 5
	A = e - 4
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
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X != 0 {
		F = H
		p = p + G
		goto l
	}
	f = H
b:
	I = f - h
m:
	if S == I {
		goto d
	}
	q = 9
	r = g
	s = 1
	t = y
e:
	m.StepsLeft = a - 1
	Fn2807(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
n:
	m.G0 = d + 32
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	Z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if Z&64 != 0 {
		goto o
	}
	J = 262
p:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = J
	m.StepsLeft = a - 1
	Fn1503(m, l0, l1, l2, d+8)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto n
f:
	v = 1
	m.StepsLeft = a - 1
	Fn2806(m, v, v)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		q = u
		r = l
		s = l
		t = l
		goto e
	}
c:
	m.StepsLeft = a
	return
g:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = w
	c = w
	goto i
h:
	q = 9
	r = g
	s = x
	t = 16
	goto e
j:
	I = 0
	goto m
o:
	J = 6
	goto p
}
func Fn1521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l int64
	var n, o, p, d, q, r, s, t, u, v, c, w, e, f int32
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
a:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l
	f = 1
e:
	m.StepsLeft = b
	return f
c:
	o = 9206484
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
d:
	u = 9206484
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if c == 0 {
		f = 0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
}
func Fn1541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aj, o, h, p, c, ak, L, N, q, al, O, r, am, s, t int32
	var an, P, ao, i, ap, d, aq, ar, as, at, au, av, aw, ax, u, ay int32
	var Q, R, az, S, v, aA, T, U, w, aB, x, y, aC, V, aD, j int32
	var aE, e, aF, W, aG, aH, aI, aJ, aK, aL, aM, z, aN, X, Y, aO int32
	var Z, A, aP, aa, ab, B, aQ, C, D, aR, ac, aS, k, aT, f, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, E, a2, ad, ae, a3, af, F, a4, ag int32
	var ah, G, a5, H, I, a6, ai, a7, l, a8, n, a9, ba, bb, bc, bd int32
	var be, bf, J, bg, g int32
	K = 0
	aj = m.G0
	o = aj - 16
	m.G0 = o
	h = 1
	if base.B2i32(l0 == K)|base.B2i32(l1 == K)|base.B2i32(uint32(l2) <= uint32(l1)) != 0 {
		g = h
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(p)
	c = o + 12
	if uint32(l2) <= uint32(l1) {
		i = p
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = ak - 48
	switch L {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3, 4, 5, 6, 7, 8, 9:
		goto y
	default:
		i = p
	}
b:
	d = i
f:
	if base.B2i32(d == 0)|base.B2i32(uint32(l2) <= uint32(d)) != 0 {
		g = h
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq != 46 {
		g = h
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ar - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
C:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ay)
	Q = d + 1
	R = 0
	if uint32(l2) <= uint32(Q) {
		j = R
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = az - 48
	switch S {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9:
		goto G
	default:
		j = R
	}
c:
	e = j
g:
	if base.B2i32(e == 0)|base.B2i32(uint32(l2) <= uint32(e)) != 0 {
		g = h
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF != 46 {
		g = h
		goto a
	}
	W = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aG - W {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aN)
	X = e + 1
	Y = 0
	if uint32(l2) <= uint32(X) {
		k = Y
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = aO - 48
	switch Z {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3, 4, 5, 6, 7, 8, 9:
		goto O
	default:
		k = Y
	}
d:
	f = k
h:
	if base.B2i32(f == 0)|base.B2i32(uint32(l2) <= uint32(f)) != 0 {
		g = h
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aU != 46 {
		g = h
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aV - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
S:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a2)
	ad = f + 1
	ae = 0
	if uint32(l2) <= uint32(ad) {
		l = ae
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = a3 - 48
	switch af {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3, 4, 5, 6, 7, 8, 9:
		goto W
	default:
		l = ae
	}
e:
	n = l
i:
	if n != l2 {
		g = h
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a9 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
aa:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bg)
	g = 0
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
n:
	m.StepsLeft = b - 1
	ap = Fn1543(m, c, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
y:
	m.StepsLeft = b - 1
	Fn1540(m, c, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn1543(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	i = ao
	goto b
ab:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = am - 48
	switch s {
	case 0, 1, 2, 3, 4:
		goto ac
	case 5:
		goto ad
	case 6, 7, 8, 9:
		goto ae
	default:
		i = r
		goto b
	}
o:
	d = l2
	goto f
x:
	m.StepsLeft = b - 1
	Fn1540(m, c, 2)
	a = m.M
	b = m.StepsLeft
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto ab
	}
	goto o
w:
	N = 1
	m.StepsLeft = b - 1
	Fn1540(m, c, N)
	a = m.M
	b = m.StepsLeft
	q = l1 + N
	if uint32(l2) <= uint32(q) {
		goto o
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = (al - 48) & 255
	if 9 < uint32(O) {
		i = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto n
v:
	m.StepsLeft = b - 1
	Fn1540(m, c, 0)
	a = m.M
	b = m.StepsLeft
	d = l1 + 1
	goto f
ae:
	m.StepsLeft = b - 1
	Fn1540(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	d = l1 + 2
	goto f
ad:
	m.StepsLeft = b - 1
	Fn1540(m, c, 5)
	a = m.M
	b = m.StepsLeft
	t = l1 + 2
	if uint32(l2) <= uint32(t) {
		i = l2
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = (an - 48) & 255
	if 5 < uint32(P) {
		i = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, P)
	a = m.M
	b = m.StepsLeft
	d = l1 + 3
	goto f
ac:
	m.StepsLeft = b - 1
	Fn1540(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	goto n
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto C
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = av + (aw*10 + ax*100)
	goto j
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = at + au*10
	goto j
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = as
	goto j
p:
	m.StepsLeft = b - 1
	aE = Fn1543(m, c, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = aE
	goto g
G:
	m.StepsLeft = b - 1
	Fn1540(m, c, S&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn1543(m, c, d+2, l2)
	a = m.M
	b = m.StepsLeft
	j = aD
	goto c
af:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = aB - 48
	switch x {
	case 0, 1, 2, 3, 4:
		goto ag
	case 5:
		goto ah
	case 6, 7, 8, 9:
		goto ai
	default:
		j = w
		goto c
	}
q:
	e = l2
	goto g
F:
	U = 2
	m.StepsLeft = b - 1
	Fn1540(m, c, U)
	a = m.M
	b = m.StepsLeft
	w = d + U
	if uint32(w) < uint32(l2) {
		goto af
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn1540(m, c, 1)
	a = m.M
	b = m.StepsLeft
	v = d + 2
	if uint32(l2) <= uint32(v) {
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = (aA - 48) & 255
	if 9 < uint32(T) {
		j = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, T)
	a = m.M
	b = m.StepsLeft
	goto p
D:
	m.StepsLeft = b - 1
	Fn1540(m, c, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn1540(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn1540(m, c, 5)
	a = m.M
	b = m.StepsLeft
	y = d + 3
	if uint32(l2) <= uint32(y) {
		j = l2
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = (aC - 48) & 255
	if 5 < uint32(V) {
		j = y
		goto c
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, V)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn1540(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	goto p
k:
	*(*uint8)(unsafe.Add(a, uint32(l0+W))) = uint8(z)
	goto K
J:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aK + (aL*10 + aM*100)
	goto k
I:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aI + aJ*10
	goto k
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aH
	goto k
r:
	m.StepsLeft = b - 1
	aT = Fn1543(m, c, e+3, l2)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto h
O:
	m.StepsLeft = b - 1
	Fn1540(m, c, Z&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn1543(m, c, e+2, l2)
	a = m.M
	b = m.StepsLeft
	k = aS
	goto d
aj:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = aQ - 48
	switch C {
	case 0, 1, 2, 3, 4:
		goto ak
	case 5:
		goto al
	case 6, 7, 8, 9:
		goto am
	default:
		k = B
		goto d
	}
s:
	f = l2
	goto h
N:
	ab = 2
	m.StepsLeft = b - 1
	Fn1540(m, c, ab)
	a = m.M
	b = m.StepsLeft
	B = e + ab
	if uint32(B) < uint32(l2) {
		goto aj
	}
	goto s
M:
	m.StepsLeft = b - 1
	Fn1540(m, c, 1)
	a = m.M
	b = m.StepsLeft
	A = e + 2
	if uint32(l2) <= uint32(A) {
		goto s
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = (aP - 48) & 255
	if 9 < uint32(aa) {
		k = A
		goto d
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, aa)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn1540(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f = e + 2
	goto h
am:
	m.StepsLeft = b - 1
	Fn1540(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	f = e + 3
	goto h
al:
	m.StepsLeft = b - 1
	Fn1540(m, c, 5)
	a = m.M
	b = m.StepsLeft
	D = e + 3
	if uint32(l2) <= uint32(D) {
		k = l2
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ac = (aR - 48) & 255
	if 5 < uint32(ac) {
		k = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, ac)
	a = m.M
	b = m.StepsLeft
	f = e + 4
	goto h
ak:
	m.StepsLeft = b - 1
	Fn1540(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	goto r
l:
	*(*uint8)(unsafe.Add(a, uint32(l0+2))) = uint8(E)
	goto S
R:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aZ + (a0*10 + a1*100)
	goto l
Q:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aX + aY*10
	goto l
P:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aW
	goto l
t:
	m.StepsLeft = b - 1
	a8 = Fn1543(m, c, f+3, l2)
	a = m.M
	b = m.StepsLeft
	n = a8
	goto i
W:
	m.StepsLeft = b - 1
	Fn1540(m, c, af&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn1543(m, c, f+2, l2)
	a = m.M
	b = m.StepsLeft
	l = a7
	goto e
an:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = a5 - 48
	switch H {
	case 0, 1, 2, 3, 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 9:
		goto aq
	default:
		l = G
		goto e
	}
u:
	n = l2
	goto i
V:
	ah = 2
	m.StepsLeft = b - 1
	Fn1540(m, c, ah)
	a = m.M
	b = m.StepsLeft
	G = f + ah
	if uint32(G) < uint32(l2) {
		goto an
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn1540(m, c, 1)
	a = m.M
	b = m.StepsLeft
	F = f + 2
	if uint32(l2) <= uint32(F) {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = (a4 - 48) & 255
	if 9 < uint32(ag) {
		l = F
		goto e
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto t
T:
	m.StepsLeft = b - 1
	Fn1540(m, c, 0)
	a = m.M
	b = m.StepsLeft
	n = f + 2
	goto i
aq:
	m.StepsLeft = b - 1
	Fn1540(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	n = f + 3
	goto i
ap:
	m.StepsLeft = b - 1
	Fn1540(m, c, 5)
	a = m.M
	b = m.StepsLeft
	I = f + 3
	if uint32(l2) <= uint32(I) {
		l = l2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ai = (a6 - 48) & 255
	if 5 < uint32(ai) {
		l = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn1540(m, c, ai)
	a = m.M
	b = m.StepsLeft
	n = f + 4
	goto i
ao:
	m.StepsLeft = b - 1
	Fn1540(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	goto t
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(J)
	goto aa
Z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bd + (be*10 + bf*100)
	goto m
Y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bb + bc*10
	goto m
X:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = ba
	goto m
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	switch d - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn1554(m, l0, l1+1)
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
	Fn1554(m, l0, l2)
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
	switch e - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn1554(m, l0, l1+2)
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
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if uint32(l2) <= uint32(b) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch g - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto e
	default:
	case 25:
		goto f
	case 31:
		goto g
	}
	m.StepsLeft = a - 1
	Fn1554(m, l0, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
g:
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(i)+12)) = b
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = b + 1
	*(*int32)(unsafe.Add(c, uint32(j)+16)) = e
	m.StepsLeft = a - 1
	k = Fn1562(m, l0, e, l2)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a - 1
	Fn1554(m, l0, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	b = b + 1
	goto c
e:
	m.StepsLeft = a - 1
	d = Fn1558(m, l0, b, l2)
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
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, g, h, q, r, s, t, u, i, d, c, v, w, x, k int32
	var e, y, l, z, A, B, C, n, D, E, F, o, f int32
	j = 0
	p = m.G0
	g = p - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		f = 2
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	i = base.B2i32(u != 0)
c:
	if i != 1 {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		k = c
		goto f
	default:
		e = d
	case 4:
		goto k
	}
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
h:
	f = 10
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9206484, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	if l1 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	m.StepsLeft = b - 1
	E = Fn1514(m, l0+56, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto o
	}
	o = 3
p:
	f = o
	goto a
j:
	e = 1
	goto b
f:
	c = k + 1
	goto i
k:
	if l2-c < 3 {
		e = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch w - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch x - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		k = c + 2
		goto f
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
l:
	f = 0
	goto a
m:
	m.StepsLeft = b - 1
	n = Fn1533(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if n != 0 {
		f = n
		goto a
	}
	goto n
o:
	o = 0
	goto p
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, g, h, q, r, s, t, u, i, d, c, v, w, x, k int32
	var e, y, l, z, A, B, C, n, D, E, F, o, f int32
	j = 0
	p = m.G0
	g = p - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		f = 2
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	i = base.B2i32(u != 0)
c:
	if i != 1 {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		k = c
		goto f
	default:
		e = d
	case 4:
		goto k
	}
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
h:
	f = 10
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9206484, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	if l1 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	m.StepsLeft = b - 1
	E = Fn1514(m, l0 - -64, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto o
	}
	o = 3
p:
	f = o
	goto a
j:
	e = 1
	goto b
f:
	c = k + 1
	goto i
k:
	if l2-c < 3 {
		e = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch w - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch x - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		k = c + 2
		goto f
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
l:
	f = 0
	goto a
m:
	m.StepsLeft = b - 1
	n = Fn1533(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if n != 0 {
		f = n
		goto a
	}
	goto n
o:
	o = 0
	goto p
}
func Fn1630(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 194727 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 65517 {
		goto c
	}
	if uint32(l0) < 131210 {
		a = 65535
		goto a
	}
	if uint32(l0) < 172369 {
		goto d
	}
	if uint32(l0) < 194708 {
		a = 65535
		goto a
	}
	if l0 == 194727 {
		a = 65535
		goto a
	}
	b = 10929488
	c = -389416
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-167) < 939 {
		goto e
	}
	if uint32(l0) < 8211 {
		a = 65535
		goto a
	}
	if uint32(l0) < 40882 {
		goto f
	}
	if uint32(l0) <= 64011 {
		a = 65535
		goto a
	}
	b = 10844144
	c = -128024
	goto b
e:
	b = 10776912
	c = -334
	goto b
f:
	b = 10778800
	c = -16422
	goto b
d:
	b = 10847168
	c = -262420
	goto b
}
func Fn1661(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var l, c, b, d, s, a, g, h, t, n, o, p, i, q, j, k int32
	var u, r int32
	l = 0
	if l0 != 59335 {
		goto c
	}
	r = 7457
d:
	m.StepsLeft = e
	return r
c:
	c = 207
	b = l
	d = l
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto e
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[50])))
	if uint32(g) < uint32(l0) {
		goto f
	}
	if uint32(l0) < uint32(g) {
		goto g
	}
	n = a
	o = g
h:
	j = o
	k = n
b:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[51])))
	r = u + l0 - j
	goto d
g:
	p = 0
	i = a - 1
	if i == p {
		c = p
		b = a
		goto a
	}
	q = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[50])))
	if uint32(l0) < uint32(q) {
		c = i
		b = a
		goto a
	}
	j = q
	k = i
	goto b
e:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[50])))
	n = b
	o = s
	goto h
f:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[50])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto b
}
func Fn1725(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var n, c, b, d, s, a, g, h, t, o, p, q, i, r, j, k int32
	var u, l int32
	n = 0
	if base.B2i32(uint32(l0-39419) < 149581)|base.B2i32(1237575 < uint32(l0)) != 0 {
		l = 2097151
		goto b
	}
	if l0 == 7457 {
		l = 59335
		goto b
	}
	c = 207
	b = n
	d = n
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto d
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[51])))
	if uint32(g) < uint32(l0) {
		goto e
	}
	if uint32(l0) < uint32(g) {
		goto f
	}
	o = a
	p = g
g:
	j = p
	k = o
c:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[50])))
	l = u + l0 - j
b:
	m.StepsLeft = e
	return l
f:
	q = 0
	i = a - 1
	if i == q {
		c = q
		b = a
		goto a
	}
	r = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[51])))
	if uint32(l0) < uint32(r) {
		c = i
		b = a
		goto a
	}
	j = r
	k = i
	goto c
d:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[51])))
	o = b
	p = s
	goto g
e:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[51])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto c
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, e, o, p, q, r, c, s, t, i, f, u, j, k int32
	var v, l, w, x, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	if uint32(g) < uint32(h+l1+6) {
		goto a
	}
	f = h
b:
	if l3 == 0 {
		goto c
	}
	k = f
d:
	if l1 != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	l = v + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53]))) = l + 1
	w = 46
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(n)
	m.StepsLeft = b
	return n
a:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	e = l1 + (g-d)<<2 + 6
	if l2 == d {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn1608(m, d, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	c = q
i:
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = e + c
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54]))) = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	i = c + (t - s)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53]))) = i
	f = i
	goto b
g:
	m.StepsLeft = b - 1
	o = Fn1607(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto i
	}
h:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return 2
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 757952120
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	j = u + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53]))) = j
	k = j
	goto d
e:
	base.MemoryCopy(m, k, l0, l1)
	goto f
}
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, p, q, h, i, r, s, t, f, c, g, u, v, j, w int32
	var x, k, l, n, y, o int32
	d = l0
	e = l1 - l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(d) < uint32(l1) {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[55]))))
			if l4&q != 0 {
				h = e + 2
			} else {
				h = e
			}
			d = d + 1
			e = h
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	i = Fn1837(m, l2, l3, e+1)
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
			if uint32(f) < uint32(l1) {
				g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))))
				if l4&u != 0 {
					v = 37
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
					j = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[56])))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(w)
					x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
					*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
					k = c + 3
				} else {
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
					k = c + 1
				}
				f = f + 1
				c = k
				continue
			}
			break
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
func Fn1864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var f, l, n, g, o, h, a int64
	var i, t, u, j, p, q, r, k, s, e, v, b int32
	f = 0
	if uint32(l1) <= uint32(l0) {
		goto c
	}
	i = l0 + 1
	if uint32(l1) <= uint32(i) {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if t != 48 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(i))))
	if u|32 != 120 {
		goto d
	}
	j = l0 + 2
	l = 16
	p = 10107264
e:
	q = 20
	if uint32(l1) <= uint32(j) {
		b = q
		a = f
		goto a
	}
	r = j
	k = q
	s = p
	n = l
f:
	e = r
	g = f
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(e) {
		b = k
		a = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	o = int64(*(*uint8)(unsafe.Add(d, uint32(s+v))))
	if o == 255 {
		goto h
	}
	h = n*g + o
	if uint64(h) < 4294967296 {
		e = e + 1
		g = h
		goto g
	}
	b = k
	a = h
a:
	*(*int64)(unsafe.Add(d, uint32(l2))) = a
	m.StepsLeft = c
	return b
c:
	b = 1
	a = f
	goto a
b:
	r = l0
	k = 0
	s = 10109728
	n = 10
	goto f
d:
	j = i
	l = 8
	p = 10110368
	goto e
h:
	b = 1
	a = 0
	goto a
}
func Fn1942(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, K, e, u, L, v, N, g, O, w, x, P, Q, R, c, y int32
	var S, h, T, i, U, j, V, k, W, n, d, z, A, B, C, o int32
	var D, E, F, p, G, H, X, f, I, q, r, s, t, Y, Z, J int32
	var aa int32
	l = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	u = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != u {
		goto f
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto g
	}
	x = 1
	m.StepsLeft = a - 1
	P = Fn2829(m, g, e+12, x)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = R
i:
	if c == 0 {
		goto d
	}
	y = 16
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + y
	if h&3 == 0 {
		d = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		goto j
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		f = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		f = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if W == 0 {
		f = k
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
a:
	z = d - 5
	A = d - 4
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
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X != 0 {
		F = H
		p = p + G
		goto l
	}
	f = H
b:
	I = f - h
m:
	if S == I {
		goto d
	}
	q = 9
	r = g
	s = 1
	t = y
e:
	m.StepsLeft = a - 1
	Fn2807(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
n:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	J = 0
	m.StepsLeft = a - 1
	Fn1903(m, l0, l1, c, Z-8, 1, J, J)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto n
f:
	v = 1
	m.StepsLeft = a - 1
	Fn2806(m, v, v)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		q = u
		r = l
		s = l
		t = l
		goto e
	}
c:
	m.StepsLeft = a
	return
g:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = w
	c = w
	goto i
h:
	q = 9
	r = g
	s = x
	t = 16
	goto e
j:
	I = 0
	goto m
}
func Fn1943(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, d, q, r, s, h, t int32
	var u, i, v, w, x, y, z, A, B, C int32
	_, _ = y, B
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(e-4)))
	f = 0
	g = e - 8
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, f, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	t = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn4461(m, i, 8467930, 3, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4465(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn4465(m, A, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	Fn1939(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	h = 6
	goto f
}
func Fn1953(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, N, e, u, v, O, g, P, w, x, Q, R, S, c, y, T int32
	var h, U, i, V, j, W, k, X, n, d, z, A, B, C, o, D int32
	var E, F, p, G, H, Y, f, I, q, r, s, t, Z, aa, J, K int32
	var L, ab int32
	l = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto f
	}
	g = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P == 6 {
		goto g
	}
	x = 1
	m.StepsLeft = a - 1
	Q = Fn2829(m, g, e+12, x)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = S
i:
	if c == 0 {
		goto d
	}
	y = 16
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + y
	if h&3 == 0 {
		d = h
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if U == 0 {
		goto j
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		f = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
a:
	z = d - 5
	A = d - 4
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
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Y != 0 {
		F = H
		p = p + G
		goto l
	}
	f = H
b:
	I = f - h
m:
	if T == I {
		goto d
	}
	q = 9
	r = 1
	s = g
	t = y
e:
	m.StepsLeft = a - 1
	Fn2807(m, q, r, 0, t, s)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
n:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	J = 1
	K = 0
	if u != J {
		goto o
	}
	L = K
p:
	m.StepsLeft = a - 1
	Fn1903(m, l0, l1, c, aa-8, J, K, L)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto n
f:
	v = 1
	m.StepsLeft = a - 1
	Fn2806(m, v, 2)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		q = v
		r = l
		s = l
		t = l
		goto e
	}
c:
	m.StepsLeft = a
	return
g:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = w
	c = w
	goto i
h:
	q = 9
	r = x
	s = g
	t = 16
	goto e
j:
	I = 0
	goto m
o:
	L = l0 - -64
	goto p
}
func Fn2053(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, u, d, i, v, j, w, e, x, k, l, y, z, n, o, p int32
	var q, A, r, s, B, c, f, g, C, D, t int32
	h = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	i = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != i {
		goto c
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 6 {
		goto d
	}
	k = 1
	l = d + 12
	m.StepsLeft = a - 1
	y = Fn2829(m, e, l, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		r = l
		goto b
	}
	n = e
	o = 9
	p = k
	q = 4
e:
	m.StepsLeft = a - 1
	Fn2807(m, o, p, 0, q, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	B = *(*int32)(unsafe.Add(b, uint32(s)+12))
	c = -1
	f = s + 16
	g = B
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c ^ -1
	goto f
c:
	j = 1
	m.StepsLeft = a - 1
	Fn2806(m, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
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
	r = e
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	D = *(*int32)(unsafe.Add(b, uint32((C^c)&255<<2)+uint32(_consts[57])))
	t = 1
	c = D ^ int32(uint32(c)>>8)
	f = f + t
	g = g - t
	goto g
}
func Fn2055(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, Q, j, R, o, f, u, v, w, x, p, q, y int32
	var z, A, B, S, T, U, V, g, W, k, X, l, Y, n, Z, r int32
	var d, C, D, E, F, s, G, H, I, t, J, K, aa, h, e, i int32
	var ab, L, ac int32
	N = m.G0
	c = N - 272
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 0 {
		goto f
	}
	Q = m.G0
	j = Q - 400
	m.G0 = j
	m.StepsLeft = b - 1
	R = Fn6022(m, j+10)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		p = -1
		goto c
	}
	o = 65
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+(j+75)))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+f))) = uint8(u)
	if u == 0 {
		w = f
		goto h
	}
	v = f + 1
	if o != v {
		f = v
		goto g
	}
	w = o
h:
	if w != o {
		p = 0
		goto c
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+81-1))) = uint8(x)
	p = x
c:
	m.G0 = j + 400
	if p != 0 {
		goto i
	}
	g = c + 16
	if g&3 == 0 {
		d = g
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if W == 0 {
		goto j
	}
	k = c + 17
	if k&3 == 0 {
		d = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		h = k
		goto b
	}
	l = c + 18
	if l&3 == 0 {
		d = l
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		h = l
		goto b
	}
	n = c + 19
	if n&3 == 0 {
		d = n
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 0 {
		h = n
		goto b
	}
	r = c + 20
	if r&3 != 0 {
		h = r
		goto b
	}
	d = r
a:
	C = d - 5
	D = d - 4
k:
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
		goto k
	}
	I = F
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa != 0 {
		I = K
		t = t + J
		goto l
	}
	h = K
b:
	e = h - g
m:
	m.StepsLeft = b - 1
	i = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	L = i + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e+L))) = uint8(ac)
e:
	m.G0 = c + 272
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto e
	}
d:
	m.StepsLeft = b
	return
i:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	if y == 0 {
		goto p
	}
	A = y
q:
	if uint32(q) <= 76 {
		goto r
	}
	B = 0
s:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[59]))))
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.StepsLeft = b - 1
	U = Fn6051(m, S+10414028, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8434572, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
p:
	z = 28034768
	*(*int32)(unsafe.Add(a, _consts[37])) = z
	A = z
	goto q
r:
	B = q
	goto s
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, L, g, e)
	goto o
}
func Fn2063(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, e, f, n, w, c, x, o, p, y, z, q, g, A, r int32
	var h, i, j, k, B, s, C, t, l, D, E, u int32
	d = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == d {
		goto e
	}
	c = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 6 {
		q = c
		goto b
	}
	o = 1
	p = e + 12
	m.StepsLeft = a - 1
	y = Fn2829(m, c, p, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		q = p
		goto b
	}
	h = 9
	i = o
	j = c
	k = 4
c:
	m.StepsLeft = a - 1
	Fn2807(m, h, i, 0, k, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
f:
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	C = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if g != 0 {
		goto g
	}
	t = 0
h:
	m.StepsLeft = a - 1
	l = Fn2064(m, s+16, C, t, g, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	E = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if E&64 != 0 {
		goto i
	}
	u = 262
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto d
e:
	n = 1
	m.StepsLeft = a - 1
	Fn2806(m, n, -1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = n
		i = d
		j = d
		k = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	g = f - 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if A&8 == 0 {
		goto f
	}
	if g != 0 {
		goto k
	}
	r = 1
l:
	h = 11
	i = r
	j = c
	k = 0
	goto c
k:
	r = f
	goto l
g:
	t = l0 - -64
	goto h
i:
	u = 6
	goto j
}
func Fn2069(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, c, v, k, w, e, l, x, n, o, y, z, p, q, A int32
	var f, g, h, i, B, r, C, D, s, E, F, j, G, H, I, t int32
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 2 {
		goto e
	}
	e = l0 + 48
	l = 6
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == l {
		goto f
	}
	n = 1
	o = c + 12
	m.StepsLeft = a - 1
	y = Fn2829(m, e, o, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		p = o
		goto b
	}
	f = e
	g = 4
	h = n
	i = 9
c:
	m.StepsLeft = a - 1
	Fn2807(m, i, h, 0, g, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	C = *(*int32)(unsafe.Add(b, uint32(r)+12))
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	s = Fn2070(m, D, c+8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn2064(m, r+16, C, s, F, -1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	I = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if I&64 != 0 {
		goto h
	}
	t = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	goto d
e:
	k = 2
	m.StepsLeft = a - 1
	Fn2806(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		f = d
		g = d
		h = d
		i = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	q = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 7 {
		goto g
	}
	f = q
	g = l
	h = 2
	i = 9
	goto c
f:
	p = e
	goto b
h:
	t = 6
	goto i
}
func Fn2071(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, f, g, n, v, c, w, o, p, x, y, q, h, z, r int32
	var i, j, k, l, A, s, B, t, d, C, D, E, F, G int32
	e = 0
	u = m.G0
	f = u - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == e {
		goto e
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		q = c
		goto b
	}
	o = 1
	p = f + 12
	m.StepsLeft = a - 1
	x = Fn2829(m, c, p, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		q = p
		goto b
	}
	i = 9
	j = o
	k = c
	l = 4
c:
	m.StepsLeft = a - 1
	Fn2807(m, i, j, 0, l, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return
f:
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	B = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if h != 0 {
		goto g
	}
	t = 0
h:
	m.StepsLeft = a - 1
	d = Fn2064(m, s+16, B, t, h, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	E = Fn2229(m, d+16, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	goto d
e:
	n = 1
	m.StepsLeft = a - 1
	Fn2806(m, n, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = n
		j = e
		k = e
		l = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	h = g - 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if z&8 == 0 {
		goto f
	}
	if h != 0 {
		goto i
	}
	r = 1
j:
	i = 11
	j = r
	k = c
	l = 0
	goto c
i:
	r = g
	goto j
g:
	t = l0 - -64
	goto h
}
func Fn2130(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, t, h, i, j, k, l, n, o, p, u, v, c, q int32
	var r, w, d, x, y, z, s, A int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto d
	}
	if f == 0 {
		c = e
		goto a
	}
	i = l0 + 48
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == j {
		goto e
	}
	if k == 1 {
		c = e
		goto a
	}
	l = 9
	n = i
	o = j
	p = 1
f:
	m.StepsLeft = b - 1
	Fn2807(m, l, p, 0, o, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	if q == 0 {
		goto g
	}
	d = q
h:
	if c != 0 {
		goto i
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
j:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	c = v
	goto a
d:
	g = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		l = g
		n = h
		o = e
		p = h
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	r = Fn2418(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = r
	d = r
	goto h
i:
	m.StepsLeft = b - 1
	x = Fn2123(m, d, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == -1 {
		goto j
	}
	goto c
	goto c
}
func Fn2132(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, j, k, 0, l, i)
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
	n = Fn2418(m)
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
	Fn2806(m, 0, 2)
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
	A = Fn2123(m, n, e)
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
	C = Fn2126(m, n, d)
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
func Fn2153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, B, C, o, D, E, F, G, H, I, J, K, p, L, f, N int32
	var c, O, g, P, h, Q, q, i, R, j, d, r, s, t, u, k int32
	var v, w, x, l, y, z, S, e, A, T, U, V int32
	n = *(*int32)(unsafe.Add(b, _consts[61]))
	if n != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[62]))
	if o != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn4476(m, 11248212)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11248348)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2405(m, 8447549)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2405(m, 8446967)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2405(m, 8446972)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1305(m, 11172828, 1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[63]))
	if p != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn120(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = -48
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11246732)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11246776)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4476(m, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(b, _consts[61]))
		m.StepsLeft = a - 1
		Fn6156(m, C)
		b = m.M
		a = m.StepsLeft
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn4476(m, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	Fn6156(m, E)
	b = m.M
	a = m.StepsLeft
	goto g
h:
	m.StepsLeft = a - 1
	Fn6156(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[63])) = 0
	goto i
k:
	N = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[64])))
	c = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if c&3 == 0 {
		d = c
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O == 0 {
		goto l
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if P == 0 {
		e = g
		goto c
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Q == 0 {
		e = h
		goto c
	}
	q = 3
	i = c + q
	if i&q == 0 {
		d = i
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if R == 0 {
		e = i
		goto c
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto c
	}
	d = j
b:
	r = d - 5
	s = d - 4
m:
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
		goto m
	}
	x = u
	l = k
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if S != 0 {
		x = z
		l = l + y
		goto n
	}
	e = z
c:
	A = e - c
o:
	m.StepsLeft = a - 1
	Fn4474(m, 11164924, c, A)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = f + 8
	goto j
l:
	A = 0
	goto o
}
func Fn2167(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, f, l, J, n, K, h, L, o, p, N, O, q, r, s, t int32
	var P, Q, g, R, S, e, T, U, b, V, u, W, X, Y, v, w int32
	var x int32
	var d, y, i, z, j, A, B, C, D, E, F, G, H, k int64
	I = m.G0
	f = I - 16
	m.G0 = f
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
	N = Fn2822(m, h, f+12, p)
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
	Fn2807(m, s, q, t, t, r)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	S = m.G0
	e = S - 16
	m.G0 = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(g)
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
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(u) {
		w = 28
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	if y < 0 {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn5971(m, b, y, b+20)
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
	X = Fn5989(m, b - -64, b+24, 1, b+60)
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
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto q
	}
	x = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = Q
	goto c
e:
	n = 1
	m.StepsLeft = c - 1
	Fn2806(m, n, n)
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
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	g = o
	goto c
i:
	m.StepsLeft = c - 1
	Fn2810(m, 1, 8555421, 0)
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
func Fn2176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, f, n, g, d, h, o, i, p, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	if c == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[67])) = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	i = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
d:
	m.StepsLeft = b - 1
	Fn4337(m, 11252712)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2183(m *base.Module, l0 int32) {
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
	if uint32(n) <= uint32(f) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4337(m, i+g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4610(m, i)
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
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4321(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn2833(m, c)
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
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4321(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2636(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn2636(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2192(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, o, G, p, H, q, g, I, r, s, J, K, t, u, v int32
	var w, L, N, c, x, y, O, P, h, i, Q, z, j, A, e, f int32
	var R, B, S, T, C, k, D, l, n, E, U, V, W, X, Y, Z int32
	var aa int32
	_, _ = O, Z
	F = m.G0
	d = F - 16
	m.G0 = d
	o = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != o {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	s = 1
	m.StepsLeft = b - 1
	J = Fn2829(m, g, d+12, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto i
	}
	t = s
	u = g
	v = 9
	w = 4
j:
	m.StepsLeft = b - 1
	Fn2807(m, v, t, 0, w, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto l
	}
	h = y
m:
	i = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = *(*int32)(unsafe.Add(a, uint32(i+(Q|h)<<2)))
	if z == -1 {
		goto d
	}
	j = z + i
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if A == c {
		l = j
		goto e
	}
	e = j
	f = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(R != h) != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != S {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn6131(m, f+16, c+16, B)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		l = e
		goto e
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == -1 {
		goto d
	}
	k = C + i
	D = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if D != c {
		e = k
		f = D
		goto n
	}
	l = k
e:
	n = l
o:
	if n == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(E)+36)))
	if U&1 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[71]))
	if V != 0 {
		goto p
	}
a:
	goto k
i:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = N
	goto c
g:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, p, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		q = 0
		t = q
		u = 0
		v = o
		w = q
		goto j
	}
b:
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	c = r
	goto c
l:
	m.StepsLeft = b - 1
	O = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = P
	goto m
d:
	n = 0
	goto o
p:
	m.StepsLeft = b - 1
	W = Fn116(m, E, 16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Z = Fn4472(m, Y, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, c, f, g, q, h, r, s, i, j, t, u, k, l, d int32
	var v, w, n, x, y, o, z int32
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(e)
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f-3) <= 4294967293 {
		goto e
	}
	h = l0 + 48
	if f == 1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch r - 2 {
	case 0:
		goto b
	case 1:
		goto f
	default:
	}
	i = 2
	j = l0 - -64
	m.StepsLeft = a - 1
	t = Fn2819(m, j, c+15, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	k = j
	l = 9
	d = i
h:
	m.StepsLeft = a - 1
	Fn2807(m, l, d, 0, d, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4532(m, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
d:
	m.StepsLeft = a - 1
	n = Fn4529(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	y = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if y&64 != 0 {
		goto i
	}
	o = 262
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	goto c
g:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if w != 1 {
		goto b
	}
	goto d
e:
	g = 1
	m.StepsLeft = a - 1
	Fn2806(m, g, 2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = 0
		l = g
		d = e
		goto h
	}
a:
	m.StepsLeft = a
	return
f:
	s = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(s)
	goto d
i:
	o = 6
	goto j
}
func Fn2200(m *base.Module, l0 int32) {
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
	if uint32(l) <= uint32(e) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4337(m, h+f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = e + 1
	f = f + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4610(m, h)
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
	i = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4321(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn2833(m, l0)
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
	j = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4321(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2636(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn2636(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2203(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, t, b, u, g, h, v, i, j, w, x, f, k, l, n, o int32
	var p, q, r, y, s, z, A int32
	var d int64
	e = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(c, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+64)) = d
	u = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	g = 1
	if u != g {
		goto c
	}
	j = l0 + 48
	m.StepsLeft = a - 1
	w = Fn2832(m, j, b+16, b - -64, 0, b+12)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if f != 0 {
		goto e
	}
	k = 9
f:
	if f != 0 {
		goto g
	}
	l = 12
h:
	n = j
	o = k
	p = f
	q = 1
	r = l
i:
	m.StepsLeft = a - 1
	Fn2807(m, o, q, p, r, n)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	m.G0 = b + 96
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(c, _consts[72]))
	if s != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn2833(m, b - -64)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
c:
	h = 1
	m.StepsLeft = a - 1
	Fn2806(m, h, h)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		n = i
		o = g
		p = e
		q = e
		r = i
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	k = 2
	goto f
g:
	l = 0
	goto h
k:
	m.StepsLeft = a - 1
	Fn86(m, s, b - -64, 853)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2204(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, f, w, x, y, z, A, B, C, D, g, h, i, E, q int32
	var j, k, l, r, s, t, n, u, o, F, G, H, I, J, K, v int32
	var L, p, N, b int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if w&4 == d {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if x&4 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y != z {
		b = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A != B {
		b = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C != D {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g == h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != E {
		b = d
		goto a
	}
	q = 16
	j = 0
	if i == j {
		o = j
		goto d
	}
	k = g + q
	l = h + q
	r = i
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == t {
		goto f
	}
	o = s - t
d:
	if o == 0 {
		goto b
	}
	b = d
a:
	m.StepsLeft = c
	return b
b:
	v = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if L != v {
		b = v
		goto a
	}
	p = 0
	m.StepsLeft = c - 1
	Fn4551(m, p, 8500774, p)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	b = p
	goto a
c:
	if e != f {
		b = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != G {
		b = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H != I {
		b = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J != K {
		b = d
		goto a
	}
	goto b
f:
	n = 1
	u = r - n
	if u != 0 {
		k = k + n
		l = l + n
		r = u
		goto e
	}
	o = j
	goto d
g:
	m.StepsLeft = c
	return 0
}
func Fn2205(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, Z, e, C, aa, D, ab, g, ac, E, F, ad, ae, af, c, G int32
	var ag, h, ah, i, ai, j, aj, k, ak, o, d, H, I, J, K, p int32
	var L, N, O, q, P, Q, al, f, R, r, s, t, u, am, v, S int32
	var an, ao, w, x, ap, T, y, U, l, n, aq, V, ar, as, W, z int32
	var X, A, Y int32
	_ = an
	B = 0
	Z = m.G0
	e = Z - 16
	m.G0 = e
	C = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != C {
		goto j
	}
	g = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 6 {
		goto k
	}
	F = 1
	m.StepsLeft = b - 1
	ad = Fn2829(m, g, e+12, F)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	if ad == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = af
m:
	if c == 0 {
		goto e
	}
	G = 16
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = c + G
	if h&3 == 0 {
		d = h
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ah == 0 {
		goto n
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai == 0 {
		f = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj == 0 {
		f = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ak == 0 {
		f = k
		goto b
	}
	o = c + 20
	if o&3 != 0 {
		f = o
		goto b
	}
	d = o
a:
	H = d - 5
	I = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	p = I + J
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = p
		goto o
	}
	O = K
	q = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if al != 0 {
		O = Q
		q = q + P
		goto p
	}
	f = Q
b:
	R = f - h
q:
	if ag == R {
		goto e
	}
	r = 1
	s = 9
	t = g
	u = G
f:
	m.StepsLeft = b - 1
	Fn2807(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	if v == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto s
	}
	w = S
t:
	x = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(ap|w)<<2)))
	if T == -1 {
		goto g
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == c {
		A = y
		goto h
	}
	l = y
	n = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aq != w) != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != ar {
		goto i
	}
	m.StepsLeft = b - 1
	as = Fn6131(m, n+16, c+16, V)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		A = l
		goto h
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == -1 {
		goto g
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != c {
		l = z
		n = X
		goto u
	}
	A = z
h:
	Y = A
v:
	if Y != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	D = 1
	m.StepsLeft = b - 1
	Fn2806(m, D, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		r = 0
		s = C
		t = B
		u = B
		goto f
	}
d:
	m.StepsLeft = b
	return
k:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	c = E
	goto m
l:
	r = F
	s = 9
	t = g
	u = 16
	goto f
n:
	R = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	m.StepsLeft = b - 1
	an = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = ao
	goto t
g:
	Y = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, w, o, e, j, k, x, h, p, f, y, l, n, q int32
	var r, c, i, z, A, s, d, B, C, D, E, F, G, t, H int32
	_, _ = C, E
	u = m.G0
	g = u - 16
	m.G0 = g
	if l3 == 2 {
		goto e
	}
	if l1 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if G != 0 {
		goto f
	}
	t = l4
g:
	m.StepsLeft = b - 1
	Fn2208(m, l0, l1, l2, l3, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	v = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 775
	*(*int32)(unsafe.Add(a, _consts[75])) = v
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j <= 47 {
		goto h
	}
i:
	h = e + 16
	p = g + 12
	f = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = base.B2i32(y == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		d = f
		goto a
	}
	q = k - l
	r = 10
	if base.B2i32(r < q)|base.B2i32(q == r)&base.B2i32(51 <= n) != 0 {
		d = f
		goto a
	}
	c = n - 48
	i = l + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if k == i {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	s = (A - 48) & 255
	if 9 < uint32(s) {
		d = f
		goto a
	}
	c = c*10 + s
	i = i + 1
	goto j
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	E = Fn4453(m, o, e, 11247744)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
h:
	if j != 45 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((x-58)&255) < 246 {
		goto c
	}
	goto i
l:
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	C = Fn4467(m, o, B, 11247744)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto d
a:
	goto l
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 45 {
		goto m
	}
	if c < 0 {
		d = f
		goto a
	}
n:
	d = 1
	goto a
m:
	if c-1 < 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - c
	goto n
f:
	t = 11247744
	goto g
}
func Fn2231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, q, r, s, i, t, u, v, j, k, w, e, x, l, f int32
	var n, y, z, g, A, o, p, d int32
	var B, C int64
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if q&32 == h {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		d = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j & k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w&k | j&1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&1 == 0 {
		g = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o & p
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g&p | o&1
	d = l
	goto a
f:
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == e {
		d = e
		goto a
	}
	l = e
	goto b
e:
	m.StepsLeft = b - 1
	r = Fn2232(m, c, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	switch r - 1 {
	case 0:
	case 1:
		d = 1
		goto a
	default:
		goto f
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		l = i
		goto b
	}
	d = i
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn2266(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn2837(m, h, 8476363, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto c
	}
d:
	m.G0 = b + 80
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if k != 0 {
		goto e
	}
f:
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
	goto d
e:
	m.StepsLeft = c - 1
	Fn4337(m, 11249096)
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
	goto f
}
func Fn2293(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, l, n, d, i, e, g, o, f, j, k, p int32
	if l0 == 0 {
		goto c
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 58 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 47 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if n != 47 {
		goto a
	}
	d = c + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if i == 0 {
		goto b
	}
	if i == 64 {
		goto g
	}
	d = d + 1
	goto f
c:
	m.StepsLeft = a
	return 8581403
a:
	c = c + 1
	goto d
b:
	m.StepsLeft = a
	return l0
e:
	if h == 0 {
		goto b
	}
	goto a
g:
	e = 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + e
	if base.B2i32(uint32(g) < uint32(d))&base.B2i32(uint32(e-3) <= 2) != 0 {
		goto i
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = f + g
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f+d))))
	if k != 0 {
		goto k
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(p)
	goto b
i:
	o = 46
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(o)
	e = e + 1
	goto h
k:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	f = f + 1
	goto j
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, d, q, r, s, t, e, u, h, i, j, k, v, w, x int32
	var y, f, z, g, l, n, A, B, C int32
	var D, o int64
	_ = u
	m.StepsLeft = b - 1
	c = Fn2298(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn2301(m, d, 0)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e = t & 61440
	u = base.B2i32(e == 4096)
	if e == 4096 {
		goto d
	}
	h = 0
e:
	i = 0
	if e != 8192 {
		goto f
	}
	j = i
g:
	if e == 4096 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s&-35 | h | k
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v&32 == 0 {
		goto j
	}
	if l3 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = m.G0
	f = y - 16
	m.G0 = f
	m.StepsLeft = b - 1
	z = m.Wasi_snapshot_preview1.Fd_tell(m, x, f+8)
	a = m.M
	b = m.StepsLeft
	g = z & 65535
	if g != 0 {
		goto l
	}
	D = *(*int64)(unsafe.Add(a, uint32(f)+8))
	o = D
m:
	m.G0 = f + 16
	n = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n
	if n != -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	if A != 70 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B | 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C & -33
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
d:
	h = 2
	goto e
f:
	j = 32
	goto g
h:
	k = i
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	w = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w | 1
	m.StepsLeft = b
	return c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	m.StepsLeft = b
	return c
l:
	if g == 76 {
		goto n
	}
	l = g
o:
	*(*int32)(unsafe.Add(a, _consts[58])) = l
	o = -1
	goto m
n:
	l = 70
	goto o
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, Z, e, z, A, n, f, o, g, p, B, aa, ab, q, C, D int32
	var E, r, s, ac, ad, ae, F, t, af, ag, ah, u, G, H, c, ai int32
	var i, aj, j, ak, I, k, al, v, d, J, K, L, N, w, O, P int32
	var Q, x, R, S, am, h, T, an, U, V, W, ao, ap, aq, ar, X int32
	var Y, as, y int32
	l = 0
	Z = m.G0
	e = Z - 272
	m.G0 = e
	z = 8556296
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if A != 0 {
		goto f
	}
	E = z
g:
	r = E
	s = 0
d:
	m.StepsLeft = a - 1
	ac = Fn6049(m, s)
	b = m.M
	a = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	ae = Fn6049(m, ad)
	b = m.M
	a = m.StepsLeft
	if ac-ae != 0 {
		goto h
	}
	F = 7
i:
	t = l1 + F
	m.StepsLeft = a - 1
	af = Fn2287(m, t)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		y = l
		goto e
	}
	ah = m.G0
	u = ah - 16
	m.G0 = u
	m.StepsLeft = a - 1
	G = Fn5994(m, t, u+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	H = -1
	if G == H {
		goto j
	}
	c = *(*int32)(unsafe.Add(b, _consts[83]))
	if c&3 == 0 {
		d = c
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ai == 0 {
		goto k
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aj == 0 {
		h = i
		goto c
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ak == 0 {
		h = j
		goto c
	}
	I = 3
	k = c + I
	if k&I == 0 {
		d = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if al == 0 {
		h = k
		goto c
	}
	v = c + 4
	if v&3 != 0 {
		h = v
		goto c
	}
	d = v
b:
	J = d - 5
	K = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	w = K + L
	O = *(*int32)(unsafe.Add(b, uint32(w)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = w
		goto l
	}
	Q = N
	x = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	am = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if am != 0 {
		Q = S
		x = x + R
		goto m
	}
	h = S
c:
	T = h - c
n:
	m.StepsLeft = a - 1
	an = m.Wasi_snapshot_preview1.Path_remove_directory(m, G, c, T)
	b = m.M
	a = m.StepsLeft
	U = an & 65535
	if U != 0 {
		goto o
	}
	V = 0
p:
	W = V
q:
	m.G0 = u + 16
	if W < 0 {
		goto r
	}
	X = 1
	Y = 0
	m.StepsLeft = a - 1
	Fn1988(m, X, Y, Y)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = X
e:
	m.G0 = e + 272
	m.StepsLeft = a
	return y
f:
	n = l1 + 1
	f = z
	o = 6
	g = A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	B = 0
	if base.B2i32(p == B)|base.B2i32(o == B) != 0 {
		r = f
		s = g
		goto d
	}
	if g != p {
		goto t
	}
u:
	q = 1
	C = f + q
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if D != 0 {
		n = n + q
		f = C
		o = o - q
		g = D
		goto s
	}
	E = C
	goto g
t:
	m.StepsLeft = a - 1
	aa = Fn6049(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ab = Fn6049(m, p)
	b = m.M
	a = m.StepsLeft
	if aa != ab {
		r = f
		s = g
		goto d
	}
	goto u
h:
	F = l
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, _consts[58])) = 44
	W = H
	goto q
k:
	T = 0
	goto n
o:
	*(*int32)(unsafe.Add(b, _consts[58])) = U
	V = -1
	goto p
r:
	ao = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	ap = Fn1487(m, ao, e+16, 256)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = ap
	m.StepsLeft = a - 1
	Fn5907(m, t, 8435481, e)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = l
	goto e
}
func Fn2333(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, f, t, g, h, u, v, c, w, x, y, z, i, j, k int32
	var l, n, o, p, A, d, B, q, C, D, r, E, F int32
	_ = E
	e = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != e {
		goto c
	}
	h = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 9 {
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
	l = k
	n = j
	o = h
	p = 1
j:
	m.StepsLeft = b - 1
	Fn2807(m, n, p, 0, l, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if B&128 != 0 {
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if D&1 != 0 {
		goto l
	}
	r = 67
m:
	m.StepsLeft = b - 1
	E = Fn2379(m, d, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn2806(m, f, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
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
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == y {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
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
	q = 0
	m.StepsLeft = b - 1
	Fn5906(m, q, 2, 8505152, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
l:
	r = 83
	goto m
}
func Fn2335(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, e, q, f, g, r, s, c, t, u, v, w, h, i, j int32
	var k, l, n, o, x, y, z, A, B int32
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != d {
		goto c
	}
	g = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = b - 1
	Fn2807(m, l, o, 0, k, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	z = *(*int32)(unsafe.Add(a, uint32(y)+80))
	m.StepsLeft = b - 1
	Fn4131(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	B = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
c:
	e = 1
	m.StepsLeft = b - 1
	Fn2806(m, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
}
func Fn2338(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, e, r, f, g, s, t, c, u, v, w, x, h, i, j int32
	var k, l, n, o, y, z, p, A, B int32
	d = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != d {
		goto c
	}
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto f
	}
	i = 14
g:
	if h != 0 {
		goto h
	}
	j = 9
i:
	k = i
	l = j
	n = g
	o = 1
j:
	m.StepsLeft = b - 1
	Fn2807(m, l, o, 0, k, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	p = Fn2391(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p == -1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(p&255<<2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
c:
	e = 1
	m.StepsLeft = b - 1
	Fn2806(m, e, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	i = 0
	goto g
h:
	j = 1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn2348(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, g, h, o, e, p, q, i, j, r, s, t, k, l int32
	var f, u int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto a
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch p - 1 {
	case 0:
		i = d
		goto b
	default:
	case 3:
		goto f
	}
	j = 1
	m.StepsLeft = b - 1
	r = Fn2822(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		k = 9
		l = e
		f = j
		goto d
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if t == -1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 63
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2807(m, k, f, 0, f, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	goto i
e:
	h = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		k = h
		l = 0
		f = d
		goto d
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	i = q
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[86])) = 63
	goto h
}
func Fn2374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, j, ai, k, aj, F, l, ak, s, f, G, H, I, J, t int32
	var K, L, N, u, O, P, al, h, n, Q, c, v, i, d, R, am int32
	var an, ao, ap, aq, ar, as, at, e, S, g, au, T, w, av, U, x int32
	var aw, V, y, ax, W, z, ay, X, A, az, Y, Z, aA, B, aa, aB int32
	var ab, ac, o, aC, C, aD, aE, D, p, ad, aF, ae, aG, aH, aI, q int32
	var E, aJ, r, aK, aL, aM, aN, aO, aP, af, aQ int32
	_ = ag
	ag = 11252860
	if l0&3 == 0 {
		f = l0
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah == 0 {
		goto k
	}
	j = l0 + 1
	if j&3 == 0 {
		f = j
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ai == 0 {
		h = j
		goto b
	}
	k = l0 + 2
	if k&3 == 0 {
		f = k
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj == 0 {
		h = k
		goto b
	}
	F = 3
	l = l0 + F
	if l&F == 0 {
		f = l
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ak == 0 {
		h = l
		goto b
	}
	s = l0 + 4
	if s&3 != 0 {
		h = s
		goto b
	}
	f = s
a:
	G = f - 5
	H = f - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	t = H + I
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = t
		goto l
	}
	N = J
	u = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if al != 0 {
		N = P
		u = u + O
		goto m
	}
	h = P
b:
	n = h - l0
n:
	Q = 0
	c = 5381
	v = Q
	i = Q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + v
	R = n + i
	if 8 <= uint32(R) {
		goto p
	}
	g = l0 - i
	switch R - 1 {
	case 0:
		goto q
	case 1:
		X = c
		A = g
		goto d
	case 2:
		goto r
	case 3:
		V = c
		y = g
		goto e
	case 4:
		goto s
	case 5:
		T = c
		w = g
		goto f
	case 6:
		goto t
	default:
		B = c
	}
u:
	aa = *(*int32)(unsafe.Add(a, _consts[87]))
	aB = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = aa + (aB|B)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto w
	}
	o = ac + aa
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if C == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aD != n {
		goto c
	}
	m.StepsLeft = b - 1
	aE = Fn6131(m, C+16, l0, n)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		D = o
		goto g
	}
c:
	ab = o + 12
	goto v
k:
	n = 0
	goto n
x:
	if D == 0 {
		goto y
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, _consts[43]))
	if ad != aF {
		goto z
	}
	if l1 != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return 0
p:
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	S = 8
	c = am + (an+(ao+(ap+(aq+(ar+(as+(at+c*e)*e)*e)*e)*e)*e)*e)*e
	v = v + S
	i = i - S
	goto o
h:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	B = aA + Y*33
	goto u
d:
	az = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Y = az + X*33
	Z = A + 1
	goto h
i:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	X = ay + W*33
	A = z + 1
	goto d
e:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	W = ax + V*33
	z = y + 1
	goto i
j:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	V = aw + U*33
	y = x + 1
	goto e
f:
	av = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	U = av + T*33
	x = w + 1
	goto j
t:
	au = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	T = au + c*33
	w = l0 - i + 1
	goto f
q:
	Y = c
	Z = g
	goto h
r:
	W = c
	z = g
	goto i
s:
	U = c
	x = g
	goto j
g:
	goto x
w:
	D = 0
	goto g
y:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b
	return 1
A:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	aG = *(*int32)(unsafe.Add(a, _consts[89]))
	aH = *(*int32)(unsafe.Add(a, _consts[90]))
	aI = *(*int32)(unsafe.Add(a, _consts[91]))
	q = aH
	E = aI
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aO = Fn4133(m, aN, ad)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto E
	}
	af = aO
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+80)) = af
	goto B
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if aJ == 0 {
		goto G
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aK == ae {
		aL = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
		af = r
		goto F
	}
G:
	q = q + (aG<<1&8 ^ 24)
	E = E - 1
	goto C
E:
	m.StepsLeft = b
	return 0
}
func Fn2399(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, c, x, y, l, z, A, B, n, C, D, o, f, p, q int32
	var r, h, E, s, t, i, j, F, G, H, d, e, I, J, K, u int32
	var v, w int32
	_, _ = F, J
	k = 0
	g = m.G0
	c = g + -8192
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if y != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	z = Fn2388(m, l0, 9, l, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	n = Fn2370(m, l0, B, 0, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[92])))
	o = D
	f = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 2147483647
	q = o - f
	if uint32(p) <= uint32(q) {
		goto d
	}
	r = q
e:
	m.StepsLeft = a - 1
	h = Fn2229(m, f+n, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 0
	if s < h {
		goto f
	}
	t = s
g:
	i = t + f
	j = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[92])))
	if h <= 0 {
		goto h
	}
	if uint32(i) < uint32(j) {
		o = j
		f = i
		goto c
	}
h:
	m.StepsLeft = a - 1
	F = Fn2397(m, l0, j, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2371(m, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = i
i:
	m.G0 = c - -8192
	m.StepsLeft = a
	return w
b:
	d = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn2385(m, l0, c, 8192)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < e {
		goto k
	}
	if d != 0 {
		goto l
	}
	u = e
m:
	if e != 0 {
		goto n
	}
	v = d
o:
	w = v
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	r = p
	goto e
f:
	t = h
	goto g
k:
	m.StepsLeft = a - 1
	J = Fn2229(m, c, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = d + e
	goto j
l:
	u = d
	goto m
n:
	v = u
	goto o
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	a := m.M
	var cC, cK, c5, cD, cL, cM, aq, c6, c7, c8, c9, b, cN, g, i, ar int32
	var cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p, q, r int32
	var s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B, C, D int32
	var E, F, G, H, I, J, K, L, aN, cg, cO, aO, aP, ch, aQ, aR int32
	var ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d, cj int32
	var a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var cn, cF, cP, cQ, cR, cS, cT, cU, cG, bi, da, db, dc, dd, c, cV int32
	var h, N, bj, cH, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, co, O, P, cp, Q, cq, R, S int32
	var T, U, V, W, X, Y, Z, aa, bE, ab, ac, cr, ad, cs, ae, ct int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, bF, cu, cW, bG, bH int32
	var cv, bI, bJ, cw, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, e, cx, bX, cy, bY, cz, bZ, cA, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, cB, cI, cX, cY, cZ, c0, c1, c2, c3, c4, cJ int32
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = (cC + l2) & 536870911
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5 + base.B2i32(uint32(cK) < uint32(cC)) + int32(uint32(l2)>>29)
	cD = cC & 63
	if cD != 0 {
		goto b
	}
	cG = l1
	bi = l2
c:
	if uint32(bi) < 64 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = cG
	cV = bi & -64
	h = dc
	N = db
	bj = da
	cH = dd
e:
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
	O = base.I32_rotl(bk+(cH+(h&(N^bj)^bj))-680876936, co) + h
	P = base.I32_rotl(bj+bm+(O&(h^N)^N)-389564586, bo) + O
	cp = 17
	Q = base.I32_rotl(N+bn+(P&(O^h)^h)+606105819, cp) + P
	cq = 22
	R = base.I32_rotl(h+bp+(Q&(O^P)^O)-1044525330, cq) + Q
	S = base.I32_rotl(O+br+(R&(P^Q)^P)-176418897, co) + R
	T = base.I32_rotl(P+bt+(S&(R^Q)^Q)+1200080426, bo) + S
	U = base.I32_rotl(bu+Q+(T&(R^S)^R)-1473231341, cp) + T
	V = base.I32_rotl(R+bv+(U&(S^T)^S)-45705983, cq) + U
	W = base.I32_rotl(S+bw+(V&(T^U)^T)+1770035416, co) + V
	X = base.I32_rotl(T+bx+(W&(V^U)^U)-1958414417, bo) + W
	Y = base.I32_rotl(by+U+(X&(V^W)^V)-42063, cp) + X
	Z = base.I32_rotl(V+bz+(Y&(W^X)^W)-1990404162, cq) + Y
	aa = base.I32_rotl(W+bA+(Z&(X^Y)^X)+1804603682, co) + Z
	bE = base.I32_rotl(X+bB+(aa&(Z^Y)^Y)-40341101, bo) + aa
	ab = base.I32_rotl(bC+Y+(bE&(Z^aa)^Z)-1502002290, cp) + bE
	ac = base.I32_rotl(Z+bD+(ab&(aa^bE)^aa)+1236535329, cq) + ab
	cr = 5
	ad = base.I32_rotl(aa+bm+((ac^ab)&bE^ab)-165796510, cr) + ac
	cs = 9
	ae = base.I32_rotl(bE+bu+((ad^ac)&ab^ac)-1069501632, cs) + ad
	ct = 14
	af = base.I32_rotl(bz+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
	ag = base.I32_rotl(ac+bk+((ae^af)&ad^ae)-373897302, bs) + af
	ah = base.I32_rotl(ad+bt+((ag^af)&ae^af)-701558691, cr) + ag
	ai = base.I32_rotl(ae+by+((ah^ag)&af^ag)+38016083, cs) + ah
	aj = base.I32_rotl(bD+af+((ai^ah)&ag^ah)-660478335, ct) + ai
	ak = base.I32_rotl(ag+br+((ai^aj)&ah^ai)-405537848, bs) + aj
	al = base.I32_rotl(ah+bx+((ak^aj)&ai^aj)+568446438, cr) + ak
	am = base.I32_rotl(ai+bC+((al^ak)&aj^ak)-1019803690, cs) + al
	an = base.I32_rotl(bp+aj+((am^al)&ak^al)-187363961, ct) + am
	ao = base.I32_rotl(ak+bw+((am^an)&al^am)+1163531501, bs) + an
	ap = base.I32_rotl(al+bB+((ao^an)&am^an)-1444681467, cr) + ao
	bF = base.I32_rotl(am+bn+((ap^ao)&an^ao)-51403784, cs) + ap
	cu = base.I32_rotl(bv+an+((bF^ap)&ao^ap)+1735328473, ct) + bF
	cW = bF ^ cu
	bG = base.I32_rotl(ao+bA+(ap&cW^bF)-1926607734, bs) + cu
	bH = base.I32_rotl(ap+bt+(cW^bG)-378558, bl) + bG
	cv = 11
	bI = base.I32_rotl(bF+bw+(bG^cu^bH)-2022574463, cv) + bH
	bJ = base.I32_rotl(bz+cu+(bH^bG^bI)+1839030562, bq) + bI
	cw = 23
	bK = base.I32_rotl(bG+bC+(bH^bI^bJ)-35309556, cw) + bJ
	bL = base.I32_rotl(bH+bm+(bK^(bI^bJ))-1530992060, bl) + bK
	bM = base.I32_rotl(bI+br+(bK^bJ^bL)+1272893353, cv) + bL
	bN = base.I32_rotl(bv+bJ+(bL^bK^bM)-155497632, bq) + bM
	bO = base.I32_rotl(bK+by+(bL^bM^bN)-1094730640, cw) + bN
	bP = base.I32_rotl(bL+bB+(bO^(bM^bN))+681279174, bl) + bO
	bQ = base.I32_rotl(bM+bk+(bO^bN^bP)-358537222, cv) + bP
	bR = base.I32_rotl(bp+bN+(bP^bO^bQ)-722521979, bq) + bQ
	bS = base.I32_rotl(bO+bu+(bP^bQ^bR)+76029189, cw) + bR
	bT = base.I32_rotl(bP+bx+(bS^(bQ^bR))-640364487, bl) + bS
	bU = base.I32_rotl(bQ+bA+(bS^bR^bT)-421815835, cv) + bT
	bV = base.I32_rotl(bD+bR+(bT^bS^bU)+530742520, bq) + bU
	bW = base.I32_rotl(bS+bn+(bT^bU^bV)-995338651, cw) + bV
	e = -1
	cx = 6
	bX = base.I32_rotl(bT+bk+(bW|(bU^e)^bV)-198630844, cx) + bW
	cy = 10
	bY = base.I32_rotl(bU+bv+(bX|(bV^e)^bW)+1126891415, cy) + bX
	cz = 15
	bZ = base.I32_rotl(bC+bV+(bY|(bW^e)^bX)-1416354905, cz) + bY
	cA = 21
	b0 = base.I32_rotl(bW+bt+(bZ|(bX^e)^bY)-57434055, cA) + bZ
	b1 = base.I32_rotl(bX+bA+(b0|(bY^e)^bZ)+1700485571, cx) + b0
	b2 = base.I32_rotl(bY+bp+(b1|(bZ^e)^b0)-1894986606, cy) + b1
	b3 = base.I32_rotl(by+bZ+(b2|(b0^e)^b1)-1051523, cz) + b2
	b4 = base.I32_rotl(b0+bm+(b3|(b1^e)^b2)-2054922799, cA) + b3
	b5 = base.I32_rotl(b1+bw+(b4|(b2^e)^b3)+1873313359, cx) + b4
	b6 = base.I32_rotl(b2+bD+(b5|(b3^e)^b4)-30611744, cy) + b5
	b7 = base.I32_rotl(bu+b3+(b6|(b4^e)^b5)-1560198380, cz) + b6
	b8 = base.I32_rotl(b4+bB+(b7|(b5^e)^b6)+1309151649, cA) + b7
	b9 = base.I32_rotl(b5+br+(b8|(b6^e)^b7)-145523070, cx) + b8
	cB = base.I32_rotl(b6+bz+(b9|(b7^e)^b8)-1120210379, cy) + b9
	cI = base.I32_rotl(bn+b7+(cB|(b8^e)^b9)+718787259, cz) + cB
	cX = h + cI + base.I32_rotl(b8+bx+(cI|(b9^e)^cB)-343485551, cA)
	cY = cI + N
	cZ = cB + bj
	c0 = b9 + cH
	c1 = -64
	c2 = c - c1
	c3 = cV + c1
	if c3 != 0 {
		c = c2
		cV = c3
		h = cX
		N = cY
		bj = cZ
		cH = c0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c0
	c4 = c2
	cJ = bi & 63
f:
	if cJ == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c4, cJ)
a:
	m.StepsLeft = f
	return
b:
	cL = l0 + 24
	cM = cL + cD
	aq = 64 - cD
	if uint32(l2) < uint32(aq) {
		goto g
	}
	if aq != 0 {
		goto h
	}
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = cL
	cN = 64
	g = c8
	i = c7
	ar = c6
	cE = c9
j:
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
	j = base.I32_rotl(as+(cE+(g&(i^ar)^ar))-680876936, ca) + g
	k = base.I32_rotl(ar+au+(j&(g^i)^i)-389564586, aw) + j
	cb = 17
	l = base.I32_rotl(i+av+(k&(j^g)^g)+606105819, cb) + k
	cc = 22
	n = base.I32_rotl(g+ax+(l&(j^k)^j)-1044525330, cc) + l
	o = base.I32_rotl(j+az+(n&(k^l)^k)-176418897, ca) + n
	p = base.I32_rotl(k+aB+(o&(n^l)^l)+1200080426, aw) + o
	q = base.I32_rotl(aC+l+(p&(n^o)^n)-1473231341, cb) + p
	r = base.I32_rotl(n+aD+(q&(o^p)^o)-45705983, cc) + q
	s = base.I32_rotl(o+aE+(r&(p^q)^p)+1770035416, ca) + r
	t = base.I32_rotl(p+aF+(s&(r^q)^q)-1958414417, aw) + s
	u = base.I32_rotl(aG+q+(t&(r^s)^r)-42063, cb) + t
	v = base.I32_rotl(r+aH+(u&(s^t)^s)-1990404162, cc) + u
	w = base.I32_rotl(s+aI+(v&(t^u)^t)+1804603682, ca) + v
	aM = base.I32_rotl(t+aJ+(w&(v^u)^u)-40341101, aw) + w
	x = base.I32_rotl(aK+u+(aM&(v^w)^v)-1502002290, cb) + aM
	y = base.I32_rotl(v+aL+(x&(w^aM)^w)+1236535329, cc) + x
	cd = 5
	z = base.I32_rotl(w+au+((y^x)&aM^x)-165796510, cd) + y
	ce = 9
	A = base.I32_rotl(aM+aC+((z^y)&x^y)-1069501632, ce) + z
	cf = 14
	B = base.I32_rotl(aH+x+((A^z)&y^z)+643717713, cf) + A
	C = base.I32_rotl(y+as+((A^B)&z^A)-373897302, aA) + B
	D = base.I32_rotl(z+aB+((C^B)&A^B)-701558691, cd) + C
	E = base.I32_rotl(A+aG+((D^C)&B^C)+38016083, ce) + D
	F = base.I32_rotl(aL+B+((E^D)&C^D)-660478335, cf) + E
	G = base.I32_rotl(C+az+((E^F)&D^E)-405537848, aA) + F
	H = base.I32_rotl(D+aF+((G^F)&E^F)+568446438, cd) + G
	I = base.I32_rotl(E+aK+((H^G)&F^G)-1019803690, ce) + H
	J = base.I32_rotl(ax+F+((I^H)&G^H)-187363961, cf) + I
	K = base.I32_rotl(G+aE+((I^J)&H^I)+1163531501, aA) + J
	L = base.I32_rotl(H+aJ+((K^J)&I^J)-1444681467, cd) + K
	aN = base.I32_rotl(I+av+((L^K)&J^K)-51403784, ce) + L
	cg = base.I32_rotl(aD+J+((aN^L)&K^L)+1735328473, cf) + aN
	cO = aN ^ cg
	aO = base.I32_rotl(K+aI+(L&cO^aN)-1926607734, aA) + cg
	aP = base.I32_rotl(L+aB+(cO^aO)-378558, at) + aO
	ch = 11
	aQ = base.I32_rotl(aN+aE+(aO^cg^aP)-2022574463, ch) + aP
	aR = base.I32_rotl(aH+cg+(aP^aO^aQ)+1839030562, ay) + aQ
	ci = 23
	aS = base.I32_rotl(aO+aK+(aP^aQ^aR)-35309556, ci) + aR
	aT = base.I32_rotl(aP+au+(aS^(aQ^aR))-1530992060, at) + aS
	aU = base.I32_rotl(aQ+az+(aS^aR^aT)+1272893353, ch) + aT
	aV = base.I32_rotl(aD+aR+(aT^aS^aU)-155497632, ay) + aU
	aW = base.I32_rotl(aS+aG+(aT^aU^aV)-1094730640, ci) + aV
	aX = base.I32_rotl(aT+aJ+(aW^(aU^aV))+681279174, at) + aW
	aY = base.I32_rotl(aU+as+(aW^aV^aX)-358537222, ch) + aX
	aZ = base.I32_rotl(ax+aV+(aX^aW^aY)-722521979, ay) + aY
	a0 = base.I32_rotl(aW+aC+(aX^aY^aZ)+76029189, ci) + aZ
	a1 = base.I32_rotl(aX+aF+(a0^(aY^aZ))-640364487, at) + a0
	a2 = base.I32_rotl(aY+aI+(a0^aZ^a1)-421815835, ch) + a1
	a3 = base.I32_rotl(aL+aZ+(a1^a0^a2)+530742520, ay) + a2
	a4 = base.I32_rotl(a0+av+(a1^a2^a3)-995338651, ci) + a3
	d = -1
	cj = 6
	a5 = base.I32_rotl(a1+as+(a4|(a2^d)^a3)-198630844, cj) + a4
	ck = 10
	a6 = base.I32_rotl(a2+aD+(a5|(a3^d)^a4)+1126891415, ck) + a5
	cl = 15
	a7 = base.I32_rotl(aK+a3+(a6|(a4^d)^a5)-1416354905, cl) + a6
	cm = 21
	a8 = base.I32_rotl(a4+aB+(a7|(a5^d)^a6)-57434055, cm) + a7
	a9 = base.I32_rotl(a5+aI+(a8|(a6^d)^a7)+1700485571, cj) + a8
	ba = base.I32_rotl(a6+ax+(a9|(a7^d)^a8)-1894986606, ck) + a9
	bb = base.I32_rotl(aG+a7+(ba|(a8^d)^a9)-1051523, cl) + ba
	bc = base.I32_rotl(a8+au+(bb|(a9^d)^ba)-2054922799, cm) + bb
	bd = base.I32_rotl(a9+aE+(bc|(ba^d)^bb)+1873313359, cj) + bc
	be = base.I32_rotl(ba+aL+(bd|(bb^d)^bc)-30611744, ck) + bd
	bf = base.I32_rotl(aC+bb+(be|(bc^d)^bd)-1560198380, cl) + be
	bg = base.I32_rotl(bc+aJ+(bf|(bd^d)^be)+1309151649, cm) + bf
	bh = base.I32_rotl(bd+az+(bg|(be^d)^bf)-145523070, cj) + bg
	cn = base.I32_rotl(be+aH+(bh|(bf^d)^bg)-1120210379, ck) + bh
	cF = base.I32_rotl(av+bf+(cn|(bg^d)^bh)+718787259, cl) + cn
	cP = g + cF + base.I32_rotl(bg+aF+(cF|(bh^d)^cn)-343485551, cm)
	cQ = cF + i
	cR = cn + ar
	cS = bh + cE
	cT = -64
	cU = cN + cT
	if cU != 0 {
		b = b - cT
		cN = cU
		g = cP
		i = cQ
		ar = cR
		cE = cS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cS
	cG = l1 + aq
	bi = l2 - aq
	goto c
g:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, cM, l1, l2)
	m.StepsLeft = f
	return
h:
	base.MemoryCopy(m, cM, l1, aq)
	goto i
d:
	c4 = cG
	cJ = bi
	goto f
}
func Fn2439(m *base.Module, l0 int32, l1 int32) {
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
	if g&4194304 != 0 {
		goto c
	}
	if g&16777216 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		goto a
	}
	if i&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = e + 4
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(h+l<<3) {
		goto f
	}
	if g&1048576 != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	r = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = r
	m.StepsLeft = a - 1
	Fn2439(m, d+8, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = f + 8
		goto e
	}
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn6156(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn2450(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0:
		a = 379
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto b
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17, 47:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 20:
		goto t
	default:
	}
	if l0 == 53 {
		goto b
	}
	if l0 == 170 {
		goto u
	}
o:
	return 1437
a:
	return a
c:
	a = 1452
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 1451
k:
	return 1450
j:
	return 1449
i:
	return 1448
u:
	return 1447
t:
	return 85
s:
	return 84
r:
	return 1446
q:
	return 1445
p:
	return 1444
b:
	return 1443
h:
	return 1442
g:
	return 1441
f:
	return 1440
e:
	return 1439
l:
	return 1438
d:
	return 380
}
func Fn2452(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, i, j, c, s, t, k, l, n, o, u, v, d, w int32
	var f, x, y, g, z, e, A, B, p, C, D int32
	h = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if q&8 != 0 {
		goto d
	}
	i = h
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if s != 0 {
		goto f
	}
	k = h
g:
	if j != 0 {
		goto h
	}
	l = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = c + 48
	u = *(*int32)(unsafe.Add(a, uint32(c)+216))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if v&4 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.MemoryCopy(m, d, o, int32(152))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if x&64 != 0 {
		g = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	g = d
b:
	m.StepsLeft = b - 1
	Fn4111(m, g, k, u, l1, j, l, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = r
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+200))
	k = t
	goto g
h:
	l = l0 + 48
	goto i
j:
	g = o
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, e, v, w, f, g, x, n, h, i, j, o, p, q, k int32
	var r, l, y, s, z, A, c, B, C, D, E, t, F int32
	u = m.G0
	d = u - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, _consts[8]))
	f = *(*int32)(unsafe.Add(b, uint32(w)+80))
	if f != l4 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(b, uint32(e)+60))
	c = y
b:
	m.StepsLeft = a - 1
	B = Fn2455(m, e, l2, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	if l2 != 0 {
		goto j
	}
	t = c
k:
	m.StepsLeft = a - 1
	Fn2456(m, l0, e+48, c, t, l2)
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
	v = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	c = v
	goto b
g:
	c = 0
	goto b
d:
	m.StepsLeft = a - 1
	s = Fn4116(m, l4)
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
	Fn4545(m, 2, 8496753, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	goto c
h:
	g = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	x = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != x {
		goto d
	}
	n = 16
	h = 0
	if g == h {
		l = h
		goto e
	}
	i = l4 + n
	j = f + n
	o = g
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p == q {
		goto m
	}
	l = p - q
e:
	if l != 0 {
		goto d
	}
	goto i
m:
	k = 1
	r = o - k
	if r != 0 {
		i = i + k
		j = j + k
		o = r
		goto l
	}
	l = h
	goto e
a:
	m.StepsLeft = a
	return
j:
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	E = *(*int32)(unsafe.Add(b, uint32(D)+16))
	t = E
	goto k
}
func Fn2500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, d, k, g, l, n, h, c, q, e, r, i, f, s int32
	var t int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o&1 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 88 <= uint32(k-g) {
		goto c
	}
	l = 104
	n = k - d
	if uint32(n) <= uint32(l) {
		goto d
	}
	h = n
e:
	m.StepsLeft = b - 1
	c = Fn4609(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[93])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 104
	e = c + 16
g:
	base.MemoryCopy(m, e, l0, int32(88))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r | 33554432
	i = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
a:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	j = Fn4614(m, 88)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		base.MemoryCopy(m, j, l0, int32(88))
		i = j
		goto h
	}
f:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 88
	e = g
	goto g
d:
	h = l
	goto e
}
func Fn2539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, V, z, W, A, B, X, Y, l, n, Z, C, o, D, f, g int32
	var aa, E, ab, ac, F, p, G, q, r, ad, ae, e, h, H, I, s int32
	var t, J, af, K, c, ag, L, i, N, O, u, ah, ai, v, aj, ak int32
	var w, P, Q, j, R, S, k, T, x, U, d int32
	_ = X
	y = 0
	V = m.G0
	z = V - 16
	m.G0 = z
	W = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if W != 0 {
		goto j
	}
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ad != 0 {
		d = y
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ae == 0 {
		d = y
		goto a
	}
	d = -1
a:
	m.G0 = z + 16
	m.StepsLeft = b
	return d
l:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h&14 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	if H == 0 {
		goto m
	}
	c = H
n:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ag == c {
		goto c
	}
	if h&8 != 0 {
		goto o
	}
p:
	if h&4 != 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+32))
	w = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if c == 0 {
		goto r
	}
	P = 1
	if w == c {
		x = P
		goto d
	}
	Q = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if c != j {
		goto t
	}
	R = 0
u:
	if R != 0 {
		Q = j
		goto s
	}
	if j != 0 {
		x = P
		goto d
	}
	S = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if k != 0 {
		goto w
	}
	T = 0
x:
	if T != 0 {
		S = k
		goto v
	}
	x = base.B2i32(k != 0)
d:
	U = x
y:
	if U == 0 {
		goto e
	}
c:
	d = e
	goto a
j:
	A = l0 + 84
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto z
	}
	l = B
A:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(Z|l)<<2)))
	if C == -1 {
		goto f
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == l1 {
		q = o
		goto g
	}
	f = o
	g = D
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(aa != l) != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != ab {
		goto h
	}
	m.StepsLeft = b - 1
	ac = Fn6131(m, g+16, l1+16, E)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		q = f
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F == -1 {
		goto f
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != l1 {
		f = p
		g = G
		goto B
	}
	q = p
g:
	r = q
C:
	if r != 0 {
		goto l
	}
	goto k
z:
	m.StepsLeft = b - 1
	X = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Y
	goto A
f:
	r = 0
	goto C
e:
	d = -1
	goto a
m:
	I = 11252760
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	if s == 0 {
		goto E
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto F
	}
G:
	I = s + 32
	goto D
H:
	c = K
	goto n
i:
	goto H
E:
	K = 0
	goto i
F:
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J|base.B2i32(af != 1) != 0 {
		K = J
		goto i
	}
	goto G
o:
	if base.B2i32(c == 0)|base.B2i32(c == l0) != 0 {
		goto b
	}
	L = l0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if c != i {
		goto J
	}
	N = 0
K:
	if N != 0 {
		L = i
		goto I
	}
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn4428(m, c+84, l1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ah&4 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ai == c {
		v = u
		goto L
	}
b:
	v = 0
L:
	if v != 0 {
		goto M
	}
	if h&1 != 0 {
		goto c
	}
	goto p
J:
	N = i
	goto K
M:
	d = v
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aj != l0 {
		d = 0
		goto a
	}
	goto e
r:
	U = 0
	goto y
t:
	R = j
	goto u
w:
	T = base.B2i32(w != k)
	goto x
}
func Fn2590(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4468(m, 11253576, int32(uint32(l0)>>3))
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&3 == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4429(m, f, g, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	q = Fn4464(m, f, e, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	s = Fn4464(m, f, l1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = f | 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	l = Fn4464(m, e&-4, l1, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2635(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, g, o, p, h, q, r, e, s, f int32
	var t int32
	_, _ = q, r
	c = *(*int32)(unsafe.Add(a, _consts[95]))
	if c == -1 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if i&2 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	k = *(*int32)(unsafe.Add(a, uint32(j+c<<2)))
	*(*int32)(unsafe.Add(a, _consts[95])) = k >> 1
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = l0
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	if d != l {
		*(*int32)(unsafe.Add(a, _consts[96])) = d + 1
		f = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	o = Fn4611(m, n, g<<3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = 1
		*(*int32)(unsafe.Add(a, _consts[97])) = g << (uint(h) % 32)
		q = 11253020
		*(*int32)(unsafe.Add(a, _consts[98])) = o
		r = 11253024
		e = *(*int32)(unsafe.Add(a, _consts[96]))
		*(*int32)(unsafe.Add(a, _consts[96])) = e + h
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		s = *(*int32)(unsafe.Add(a, _consts[98]))
		*(*int32)(unsafe.Add(a, uint32(s+e<<2))) = l0
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn2654(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2652(m, c)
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
	if j == 0 {
		goto f
	}
	g = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn2646(m, c)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if B == 0 {
		goto c
	}
	h = e + 56
	o = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if o&65280 == 0 {
		f = h
		goto d
	}
	if o&255 == 10 {
		goto h
	}
	i = h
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
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto g
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
	goto i
}
func Fn2655(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2652(m, c)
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
	if j == 0 {
		goto f
	}
	g = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn2646(m, c)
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
	if o&255 == 10 {
		goto h
	}
	i = h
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
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto g
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
	goto i
}
func Fn2660(m *base.Module, l0 int32, l1 int32) {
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
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn4430(m)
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
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		j = 6
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
e:
	j = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	A = Fn4453(m, x, z, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = 16
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	t = Fn4521(m, g+h, r, 8550478, 2, i+h, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto e
}
func Fn2691(m *base.Module, l0 int32) {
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
		m.G0 = b + 32
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	m.StepsLeft = c - 1
	e = Fn2630(m, 11250568)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	l = k | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	if f != 0 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	*(*int32)(unsafe.Add(a, _consts[100])) = l0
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
	Fn2675(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = n
	goto c
}
func Fn2702(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, f, n, o, p, c, q, r, s, g, t int32
	var h, u, v int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if l&1 == 0 {
		goto d
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8397725, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[101]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if p&2 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391962, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto b
f:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2712(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, c, d, h, e, i, r, f, j, s, k, t, l int32
	var u, v, w, g, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n | 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = p
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(d == 0)
	if d == 0 {
		g = h
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if e == 0 {
		goto b
	}
	if e == 10 {
		goto d
	}
	f = c
	j = e
e:
	if j != 7 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if s == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if t&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn2712(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if v == 0 {
		g = h
		goto a
	}
b:
	c = c + (o<<1&8 ^ 24)
	d = d - 1
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x & -33
	m.StepsLeft = b
	return g
a:
	goto h
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	f = i + 8
	j = r
	goto e
f:
	l = 0
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8394139, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = l
		goto a
	}
g:
	m.StepsLeft = b
	return 0
}
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, p, G, q, r, H, s, g, I, J, K, L, t int32
	var d, N, O, P, h, u, v, Q, R, i, j, S, w, k, x, e int32
	var f, T, y, U, V, z, l, A, n, o, B, W, X, Y, C, Z int32
	var aa, ab, ac int32
	_ = Q
	D = m.G0
	c = D - 16
	m.G0 = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch E - 6 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 10 {
		goto m
	}
	s = l1
	g = q
n:
	switch g {
	case 0:
		t = 8464064
		goto d
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	L = Fn2802(m, g)
	a = m.M
	b = m.StepsLeft
	d = L
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	u = h + 84
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto r
	}
	i = v
s:
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(S|i)<<2)))
	if w == -1 {
		goto f
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == l2 {
		n = k
		goto g
	}
	e = k
	f = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(T != i) != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if y != U {
		goto h
	}
	m.StepsLeft = b - 1
	V = Fn6131(m, f+16, l2+16, y)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		n = e
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == -1 {
		goto f
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != l2 {
		e = l
		f = A
		goto t
	}
	n = l
g:
	o = n
u:
	if o == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if W&4 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	h = P
	goto e
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	p = Fn4116(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if p != 0 {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
c:
	m.StepsLeft = b
	return
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	g = H
	goto n
d:
	d = t
	goto b
p:
	t = 8477836
	goto d
o:
	d = 8481809
	goto b
q:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = K + 16
	goto b
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y != 8 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, l2, 2, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
r:
	m.StepsLeft = b - 1
	Q = Fn4509(m, l2)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = R
	goto s
f:
	o = 0
	goto u
v:
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X != h {
		goto i
	}
	goto w
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
}
func Fn2729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, f, p, q, r, h, i, j, s, t, u, e, g int32
	var v, k, w, l, x int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if o == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if f&65280 != 0 {
		goto d
	}
	h = f
e:
	if h&255 == 6 {
		goto f
	}
	j = b + 16
	m.StepsLeft = c - 1
	s = Fn2830(m, j, b+12, 2)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j
	g = u
b:
	m.StepsLeft = c - 1
	Fn2728(m, l0, l1, g)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != b+16 {
		goto h
	}
	l = e
i:
	m.StepsLeft = c - 1
	Fn4337(m, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = b + 32
	m.StepsLeft = c
	return
g:
	k = b + 16
	m.StepsLeft = c - 1
	Fn2808(m, 2, 4, k)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = k
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l2
	g = d
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = r
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = b + 16
	g = i
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn2733(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, f, p, q, r, h, i, j, s, t, u, e, g int32
	var v, k, w, l, x int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if f&65280 != 0 {
		goto d
	}
	h = f
e:
	if h&255 == 6 {
		goto f
	}
	j = b + 16
	m.StepsLeft = c - 1
	s = Fn2830(m, j, b+12, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j
	g = u
b:
	m.StepsLeft = c - 1
	Fn2732(m, l0, g, 1, 8, 3)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != b+16 {
		goto h
	}
	l = e
i:
	m.StepsLeft = c - 1
	Fn4337(m, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = b + 32
	m.StepsLeft = c
	return
g:
	k = b + 16
	m.StepsLeft = c - 1
	Fn2808(m, 1, 4, k)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = k
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l1
	g = d
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = r
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = b + 16
	g = i
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn2743(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, p, q, r, f, s, t, d, u, g int32
	var v, w, x, h, y, z, e, A, B, C int32
	var D, E int64
	_, _, _, _, _ = n, r, v, x, B
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if l != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	if q == 0 {
		goto d
	}
	r = 11252944
	f = *(*int32)(unsafe.Add(a, _consts[106]))
	if f <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	t = *(*int32)(unsafe.Add(a, _consts[108]))
	d = s + t*(f-1)
f:
	if d != 0 {
		goto g
	}
	g = -1
h:
	*(*int32)(unsafe.Add(a, _consts[109])) = g
	v = 11252944
	w = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = w - 1
	x = 11252960
	h = *(*int32)(unsafe.Add(a, _consts[105]))
	if h <= 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	z = *(*int32)(unsafe.Add(a, _consts[111]))
	e = y + z*(h-1)
j:
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[103])) = A
	*(*int64)(unsafe.Add(a, _consts[104])) = E
	B = 11252960
	C = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = C - 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	n = 11252920
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto m
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	goto k
e:
	d = 0
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = u
	goto h
i:
	e = 0
	goto j
}
func Fn2753(m *base.Module, l0 int32, l1 int32) {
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
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[101]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	if l&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn4449(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	c = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391962, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto a
}
func Fn2754(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, F, G, H, I, J, q, K, L, c, N, j, O, k int32
	var P, r, l, Q, n, e, s, t, u, v, o, w, x, y, p, z int32
	var A, R, h, f, i, S, B, T, g, U, V, W, X, C int32
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	F = Fn2837(m, E, 8446267, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != -1 {
		goto d
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	q = Fn4488(m, 11252012, J)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c = L
g:
	if c != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	X = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = X
	C = g
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto e
f:
	c = 0
	goto g
h:
	if c&3 == 0 {
		e = c
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N == 0 {
		goto j
	}
	j = c + 1
	if j&3 == 0 {
		e = j
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		h = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if P == 0 {
		h = k
		goto b
	}
	r = 3
	l = c + r
	if l&r == 0 {
		e = l
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Q == 0 {
		h = l
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		h = n
		goto b
	}
	e = n
a:
	s = e - 5
	t = e - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	o = t + u
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = o
		goto k
	}
	y = v
	p = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if R != 0 {
		y = A
		p = p + z
		goto l
	}
	h = A
b:
	f = h - c
m:
	m.StepsLeft = b - 1
	i = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	B = i + 16
	if f != 0 {
		goto n
	}
o:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(T)
	C = i
	goto i
j:
	f = 0
	goto m
n:
	base.MemoryCopy(m, B, c, f)
	goto o
}
func Fn2781(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, h, d, B, i, C, j, D, E, F, G, H int32
	var k, I, l, e, J, n, K, o, L, N, p, O, P, Q, q, f int32
	var R, r, S, s, T, U, V, W, X, Y, Z, t, g, aa, u, ab int32
	var v, ac, ad, w, ae, af int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d = *(*int32)(unsafe.Add(a, _consts[114]))
	if h != d {
		goto d
	}
	j = d
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+108))
	m.StepsLeft = b - 1
	G = Fn2912(m, j, D, F, 1, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if base.B2i32(k == 1)|base.B2i32(k == 6) == 0 {
		goto f
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	f = *(*int32)(unsafe.Add(a, _consts[114]))
	if q != f {
		goto h
	}
	s = f
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+104))
	m.StepsLeft = b - 1
	W = Fn2912(m, s, T, V, 1, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	switch Y - 1 {
	case 0, 3:
		goto b
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	g = *(*int32)(unsafe.Add(a, _consts[114]))
	if t != g {
		goto j
	}
	v = g
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	Fn2909(m, v, ac, w+16, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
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
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	B = Fn4407(m, h, d)
	a = m.M
	b = m.StepsLeft
	if B&1 != 0 {
		goto l
	}
	i = 11250216
m:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C
	goto e
l:
	i = 11250092
	goto m
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e = *(*int32)(unsafe.Add(a, _consts[114]))
	if l != e {
		goto n
	}
	o = e
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(N)+108))
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn2909(m, o, L, p+16, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
n:
	m.StepsLeft = b - 1
	J = Fn4407(m, l, e)
	a = m.M
	b = m.StepsLeft
	if J&1 != 0 {
		goto p
	}
	n = 11250216
q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K
	goto o
p:
	n = 11250092
	goto q
h:
	m.StepsLeft = b - 1
	R = Fn4407(m, q, f)
	a = m.M
	b = m.StepsLeft
	if R&1 != 0 {
		goto r
	}
	r = 11250216
s:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S
	goto i
r:
	r = 11250092
	goto s
j:
	m.StepsLeft = b - 1
	aa = Fn4407(m, t, g)
	a = m.M
	b = m.StepsLeft
	if aa&1 != 0 {
		goto t
	}
	u = 11250216
u:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ab
	goto k
t:
	u = 11250092
	goto u
}
func Fn2793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, f, o, g, C, h, i, p, q, r, j, s, t, k, l int32
	var u, v, w, n, x, y, d, e, D, E, z, A, F int32
	B = m.G0
	c = B - 16
	m.G0 = c
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o != 0 {
		f = o
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	C = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch C - 5 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d&2 != 0 {
		goto g
	}
	if d&1 != 0 {
		goto h
	}
	if d&268435456 != 0 {
		goto i
	}
	e = 8416206
a:
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	z = 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = E + z
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = D + z
	if d&268435456 != 0 {
		goto j
	}
	A = 8509866
k:
	m.StepsLeft = a - 1
	Fn4547(m, 1, A, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
f:
	k = g + 16
	l = 8452239
	u = 9
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if v == w {
		goto n
	}
	y = v - w
o:
	if y == 0 {
		goto c
	}
	goto b
e:
	h = g + 16
	i = 8439661
	p = 5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q == r {
		goto q
	}
	t = q - r
r:
	if t != 0 {
		goto b
	}
	goto c
q:
	j = 1
	s = p - j
	if s != 0 {
		h = h + j
		i = i + j
		p = s
		goto p
	}
	t = 0
	goto r
n:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto m
	}
	y = 0
	goto o
g:
	e = 8406510
	goto a
h:
	e = 8495796
	goto a
i:
	e = 8461127
	goto a
j:
	A = 8433264
	goto k
l:
	m.StepsLeft = a
	return 0
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, d, q, f, g, r, s, h, t, e, u, v, i, w int32
	var j, k, x, y, z, l, A, n, B int32
	_ = u
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[101]))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 1 {
		goto d
	}
	h = g
e:
	m.StepsLeft = b - 1
	t = Fn4101(m, h, l1)
	a = m.M
	b = m.StepsLeft
	e = t
f:
	m.StepsLeft = b - 1
	u = Fn4525(m, c+28, l2, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	i = 8581403
h:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if e != 0 {
		goto i
	}
	j = 8581403
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if e != 0 {
		goto k
	}
	k = 8581403
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	m.StepsLeft = b - 1
	Fn4551(m, l0, 8430089, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4610(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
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
	e = 0
	goto f
d:
	m.StepsLeft = b - 1
	s = Fn4095(m, f)
	a = m.M
	b = m.StepsLeft
	h = s
	goto e
g:
	i = 8563825
	goto h
i:
	j = 8564965
	goto j
k:
	k = e
	goto l
m:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	switch d - 4 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	if uint32(d) <= 2 {
		goto h
	}
	if d != 3 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4607182418800017408
b:
	e = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	e = 0
	goto c
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn4410(m, j, c+12, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if f != 5 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n == 0 {
		goto b
	}
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(i)
	goto b
d:
	m.StepsLeft = b
	return 0
i:
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(l)
	goto j
h:
	g = 1
	if d == g {
		goto k
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	e = g
	goto c
k:
	m.StepsLeft = b - 1
	o = Fn2818(m, 8410742, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if o == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, l, n, o, p, c, q, r, g, s, t, h, u int32
	var v, w, i, f int32
	var x int64
	j = m.G0
	d = j - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(e) <= 5 {
		goto e
	}
	if e != 8 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	g = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
g:
	f = base.B2i32(g == 0)
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	f = 0
	goto d
e:
	if e == 1 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn4354(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = 1
	goto d
h:
	m.StepsLeft = b - 1
	k = Fn2818(m, 8472906, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 6 {
		goto j
	}
	goto i
a:
	m.StepsLeft = b
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto g
k:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, Q, R, S, d, i, T, e, U, v, w, j, k int32
	var x, y, V, W, z, f, A, g, B, X, Y, Z, l, n, C, aa int32
	var o, ab, D, E, F, ac, p, G, ad, q, r, H, ae, s, af, I int32
	var J, K, ag, t, L, u, ah, h, ai, aj int32
	N = m.G0
	c = N - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if Q == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R == 8 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	h = l2
a:
	m.StepsLeft = b - 1
	ai = Fn2835(m, l0, h, c+28, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return ai
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3 + 4
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3 + 8
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = l1
	i = l2 + 1
	if d == 0 {
		h = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if e == d {
		h = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if U&1 != 0 {
		goto j
	}
	z = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(f == d)
	if f == d {
		g = A
		goto b
	}
	if f != 0 {
		z = f
		goto k
	}
	g = A
b:
	B = g
l:
	if B != 0 {
		h = i
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	if n == l {
		p = l
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa == 1 {
		F = C
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn4095(m, n)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ab - 1 {
	case 0:
		F = o
		goto f
	case 1:
		goto m
	default:
		p = l
	}
e:
	G = p
n:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	if r == q {
		t = q
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ae == 1 {
		K = H
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn4095(m, r)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch af - 1 {
	case 0:
		K = s
		goto h
	case 1:
		goto o
	default:
		t = q
	}
g:
	L = t
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	u = 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad + u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + u
	m.StepsLeft = b - 1
	Fn4547(m, u, 8562855, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if v == 0 {
		goto q
	}
	w = v + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		g = y
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+284))
	W = *(*int32)(unsafe.Add(a, uint32(V+j)))
	if W != d {
		w = k
		j = j + 4
		goto r
	}
	g = y
	goto b
q:
	B = 0
	goto l
f:
	ac = *(*int32)(unsafe.Add(a, uint32(F)+8))
	p = ac + 16
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if D != 0 {
		goto s
	}
	E = 8456567
t:
	G = E
	goto n
s:
	E = D + 16
	goto t
h:
	ag = *(*int32)(unsafe.Add(a, uint32(K)+8))
	t = ag + 16
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if I != 0 {
		goto u
	}
	J = 8456567
v:
	L = J
	goto p
u:
	J = I + 16
	goto v
d:
	m.StepsLeft = b
	return 0
}
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, k, O, l, P, v, n, Q, p, d, w, x, y, z int32
	var q, A, B, C, r, D, E, R, h, e, i, S, F, T, G, s int32
	var U, H, j, V, t, u, I, J, f, o, W, X, K, g, Y, Z int32
	var aa, ab, ac int32
	_, _ = Z, ab
	L = m.G0
	c = L - 32
	m.G0 = c
	if l3&3 == 0 {
		d = l3
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if N == 0 {
		goto g
	}
	k = l3 + 1
	if k&3 == 0 {
		d = k
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O == 0 {
		h = k
		goto c
	}
	l = l3 + 2
	if l&3 == 0 {
		d = l
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if P == 0 {
		h = l
		goto c
	}
	v = 3
	n = l3 + v
	if n&v == 0 {
		d = n
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q == 0 {
		h = n
		goto c
	}
	p = l3 + 4
	if p&3 != 0 {
		h = p
		goto c
	}
	d = p
b:
	w = d - 5
	x = d - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	q = x + y
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = q
		goto h
	}
	C = z
	r = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if R != 0 {
		C = E
		r = r + D
		goto i
	}
	h = E
c:
	e = h - l3
j:
	m.StepsLeft = b - 1
	i = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	F = i + 16
	if e != 0 {
		goto k
	}
l:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < s {
		goto d
	}
	if s <= 47 {
		goto m
	}
n:
	H = c + 28
	j = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	t = base.B2i32(V == 45)
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1+t))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		g = j
		goto a
	}
	I = l2 - t
	J = 10
	if base.B2i32(J < I)|base.B2i32(I == J)&base.B2i32(51 <= u) != 0 {
		g = j
		goto a
	}
	f = u - 48
	o = t + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	if l2 == o {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	K = (X - 48) & 255
	if 9 < uint32(K) {
		g = j
		goto a
	}
	f = f*10 + K
	o = o + 1
	goto o
g:
	e = 0
	goto j
e:
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, F, l3, e)
	goto l
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	ab = Fn4459(m, G, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	goto f
m:
	if s != 45 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((U-58)&255) < 246 {
		goto d
	}
	goto n
q:
	if g == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Z = Fn4467(m, G, Y, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	goto f
a:
	goto q
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W == 45 {
		goto r
	}
	if f < 0 {
		g = j
		goto a
	}
s:
	g = 1
	goto a
r:
	if f-1 < 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0 - f
	goto s
}
func Fn2855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, t, l, u, n, i, v, o, g, w, j, k, p, q int32
	var d, h, x, y, r, e, z, A, B, C, D int32
	_, _ = A, C
	s = m.G0
	c = s - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn4609(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if l4 != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < i {
		goto b
	}
	if i <= 47 {
		goto g
	}
h:
	o = c + 28
	g = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.B2i32(w == 45)
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1+j))))
	if base.B2i32(k == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = g
		goto a
	}
	p = l2 - j
	q = 10
	if base.B2i32(q < p)|base.B2i32(p == q)&base.B2i32(51 <= k) != 0 {
		e = g
		goto a
	}
	d = k - 48
	h = j + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if l2 == h {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	r = (y - 48) & 255
	if 9 < uint32(r) {
		e = g
		goto a
	}
	d = d*10 + r
	h = h + 1
	goto i
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, l, l3, l4)
	goto f
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	C = Fn4459(m, n, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto d
g:
	if i != 45 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((v-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	A = Fn4467(m, n, z, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto d
a:
	goto k
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 45 {
		goto l
	}
	if d < 0 {
		e = g
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - d
	goto m
}
func Fn2931(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	if j == 0 {
		goto d
	}
	h = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&4096 == 0 {
		goto f
	}
	o = 8559021
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if h == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = B + 16
	q = 8569694
i:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = p
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c+i))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A + i
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8426785, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[101]))
	d = s
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if t == 8 {
		goto l
	}
	if e != 0 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = x
	goto k
c:
	h = k
	goto e
b:
	k = 0
	goto c
o:
	k = g
	goto c
a:
	goto o
l:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = u
	goto a
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w != 0 {
		g = 0
		goto a
	}
	goto n
f:
	if l&128 != 0 {
		goto p
	}
	n = 8559034
q:
	o = n
	goto g
p:
	n = 8391640
	goto q
h:
	p = 8581403
	q = 8484771
	goto i
j:
	m.StepsLeft = b
	return
}
func Fn2943(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn2941(m, k, l, c+28)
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
	Fn4545(m, g, 8523164, c)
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
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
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
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn2970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, l, g, d, i, n, j, k, o, e, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h&1 == 0 {
		goto b
	}
	c = h & -2
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 1 {
		goto c
	}
	g = c + 8
	d = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + 4
	if uint32(g+f<<2) <= uint32(d) {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 != n {
		d = i
		goto d
	}
e:
	j = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	k = 4
	o = *(*int32)(unsafe.Add(b, uint32(g+j<<2)))
	*(*int32)(unsafe.Add(b, uint32(i-k))) = o
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(e) < uint32(k) {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p != e<<2 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e << 1
	m.StepsLeft = a - 1
	q = Fn4611(m, c, e<<3+8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = q | 1
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return
	}
f:
	m.StepsLeft = a
	return
}
func Fn3070(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e != n {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4398(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if q != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return v
	}
c:
	m.StepsLeft = b
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3080(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e != n {
		c = 1
		goto a
	}
	if uint32(e) < 4 {
		c = 0
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4398(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o ^ 1
a:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if q != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return v
	}
c:
	m.StepsLeft = b
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3125(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3127(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3125(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3128(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3125(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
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
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3125(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3130(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3125(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3125(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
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
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3132(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3125(m, l0, l1, d, c)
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
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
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
func Fn3133(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3125(m, l0, l1, d, c)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn2986(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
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
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3125(m, l0, l1, d, c)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn2986(m, l0, g)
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
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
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
func Fn3137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3136(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3138(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3136(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3139(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3136(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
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
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3140(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3136(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3141(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3136(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3136(m, l0, l1, d, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn2986(m, l0, g)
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
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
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
func Fn3143(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3136(m, l0, l1, d, c)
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
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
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
func Fn3144(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3136(m, l0, l1, d, c)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn2986(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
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
func Fn3145(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3136(m, l0, l1, d, c)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn2986(m, l0, g)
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
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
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
func Fn3156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, c, n, o, g, p, q, r, s, i, t, f, u, e int32
	var v, j, w, x, y, h, z, A int32
	var B, C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		h = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto d
	}
	f = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = B
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p != 0 {
		goto g
	}
	i = g + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if t == 0 {
		h = i
		goto b
	}
	f = i
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn2967(m, c, d, 2, int32(uint32(r)>>31))
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	switch j - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 6:
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn2959(m, l0, c, d+8, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch o - 4 {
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
	y = Fn4468(m, l0, e)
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
	s = Fn4457(m, l0, g)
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
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn4361(m, l1)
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
		o = 8464064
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
	y = Fn2802(m, g)
	a = m.M
	b = m.StepsLeft
	f = y
b:
	if uint32(e-132) < 4 {
		h = 8431083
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
	h = 8431045
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, h, d)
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
	Fn4610(m, c)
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
	o = 8477836
	goto d
l:
	f = 8481809
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = x + 16
	goto b
g:
	h = 8431134
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+E)+8)) = 1
	goto p
}
func Fn3246(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		d = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn3243(m, f, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = l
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
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[116])))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = d
	goto e
d:
	if k != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, g, p, q, d, r, s, t, e, u, h, v, i int32
	var w, x, y, f, z, j, A, k, B, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto d
	}
	g = c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn3287(m, g, l0+p, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if u == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3289(m *base.Module, l0 int32, l1 int32) int32 {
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
	if r == 12 {
		goto d
	}
	g = c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 11252440
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w == 12 {
		goto h
	}
	k = d
i:
	m.StepsLeft = b - 1
	Fn3287(m, g, j, k, l1, l0)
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
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, C)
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
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, H)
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
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
	goto e
f:
	j = i
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x
	goto i
}
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[117]))
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(R-o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = o + n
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
	r = *(*int32)(unsafe.Add(a, _consts[119]))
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
	I = Fn6131(m, g+16, d+16, v)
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
	Fn2975(m, e)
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
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	L = *(*int32)(unsafe.Add(a, uint32(K+l)))
	z = L
	goto m
e:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	S = Fn2920(m, n)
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
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, l, g, n, o, c, p, q, r, h, s, t int32
	var i, u, v, w int32
	var x, y int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 10 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e))) = c
a:
	m.StepsLeft = b - 1
	v = Fn3383(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return v
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if k == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if t == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	goto a
e:
	m.StepsLeft = b - 1
	Fn4605(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3403(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn2982(m, l0+4, n, e+12, o+p)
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
	d = Fn4588(m)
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
func Fn3452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, e, o, p, f, h, i, q, g, r, s, c, j, t, u int32
	var v, w, x, k, y, z, A, l, B, C int32
	_ = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 6 {
		goto d
	}
	i = d
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	j = q
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if t&10 != 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if u&16 == 0 {
		goto h
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = x
i:
	m.StepsLeft = b - 1
	Fn4473(m, k, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C + 28
j:
	m.StepsLeft = b - 1
	g = Fn4358(m, f)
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
d:
	if e == 0 {
		goto k
	}
	f = d
	h = e
l:
	if h&255 != 6 {
		goto j
	}
	i = f
	goto e
k:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
		f = 11252440
		h = p
		goto l
	}
a:
	m.StepsLeft = b
	return 0
g:
	k = 11252608
	goto i
h:
	m.StepsLeft = b - 1
	v = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3468(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2963(m, g, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = 11252440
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
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	f = Fn4358(m, d)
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
	Fn2957(m, l0)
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
func Fn3469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, c, r, s, g, i, j, t, k, l, u, n, h, v, w int32
	var x, y, o, e, z, A, B, C, D, p, E, F, G, f int32
	var H int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto f
	}
	n = c
	h = k
g:
	switch h {
	case 0:
		o = 8464064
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
	y = Fn2802(m, h)
	a = m.M
	b = m.StepsLeft
	e = y
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8457563, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+12)) = -1
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if C != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if E != 1 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	f = F
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
e:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	if i&65280 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	f = l1 + 28
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = u
	goto g
c:
	e = o
	goto a
i:
	o = 8477836
	goto c
h:
	e = 8481809
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = x + 16
	goto a
d:
	m.StepsLeft = b
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto b
}
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3508(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3508(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3529(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3532(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3529(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3610(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3610(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3647(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch q - 8 {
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
	Fn4551(m, k, 8414865, k)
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
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	o = f
f:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, E)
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
	Fn2768(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn2797(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2769(m)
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
	j = z - 1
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
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	goto h
}
func Fn3711(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn2982(m, l0+4, p, f+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto e
	}
	if g&65280 == 0 {
		e = d
		goto b
	}
	if g&255 == 10 {
		goto f
	}
	h = d
g:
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
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w + 28
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if x == 0 {
		e = k
		goto b
	}
	h = k
	goto g
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn2802(m, g)
	a = m.M
	b = m.StepsLeft
	h = F
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8489454, e)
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
	J = Fn3742(m, H, I)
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
	Fn2956(m, l0)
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
	f = 11252440
	goto k
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = Fn3740(m, u, v)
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
	s = Fn3743(m, q, r)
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
	h = 8464064
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = E + 16
	goto c
}
func Fn3748(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)+64))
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
	B = *(*int32)(unsafe.Add(a, uint32(d)+56))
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
	*(*int32)(unsafe.Add(a, _consts[101])) = b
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
	K = *(*int32)(unsafe.Add(a, uint32(h)+56))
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
	P = *(*int32)(unsafe.Add(a, _consts[120]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	E = Q
	goto g
}
func Fn3761(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch h - 8 {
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
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3201(m, c, g, l1, l0)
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
	Fn3755(m, d, k, e, l1, l0)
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
	Fn3325(m, f, y, l1, l0)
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
func Fn3771(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch h - 8 {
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
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn3201(m, c, g, l1, l0)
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
	Fn3765(m, d, k, e, l1, l0)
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
	Fn3327(m, f, x, l1, l0)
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
func Fn3775(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn4361(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto f
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, f+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c+16, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, n, b, o, d, p, q, f, r, s, g, h, t, i, j int32
	var k int32
	var u, v int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 12 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = v
	j = t
	k = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = j
	m.StepsLeft = c
	return l1 + 28
a:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 10 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = g
	j = 778
	k = h
	goto b
c:
	m.StepsLeft = c - 1
	d = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
		u = *(*int64)(unsafe.Add(a, uint32(b)))
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		g = d
		goto d
	}
	m.StepsLeft = c
	return 0
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, g, e, k, h, l, n, d, o, p, f, q, i int32
	var r int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	m.StepsLeft = c
	return l1 + 28
c:
	m.StepsLeft = c - 1
	d = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	f = d
	goto a
b:
	if g != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
		f = e
		goto a
	}
d:
	m.StepsLeft = c
	return 0
}
func Fn3786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, f, k, d, l, n, o, p, g, q, e, r, s int32
	var t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+124))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(i+j<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	o = Fn4452(m, n, l, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4165(m, v, c, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
a:
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if g != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4164(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = d + 16
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto f
}
func Fn3794(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto d
	}
	d = l & 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if d != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
g:
	m.StepsLeft = b - 1
	x = Fn2986(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
c:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
h:
	if d == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if w == 1 {
		k = i
		goto g
	}
	j = i
	goto b
e:
	if g == 34 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = d | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if d != c {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if w != 1 {
		k = i
		goto a
	}
	l = i
f:
	m.StepsLeft = b - 1
	y = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return y
	}
b:
	m.StepsLeft = b
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return k
g:
	if d == c {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if x == 1 {
		l = j
		goto f
	}
	k = j
	goto a
d:
	if g == 34 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == c {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = h
	m.StepsLeft = b
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3815(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e == 10 {
		goto c
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 34 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if o != 1 {
		c = g
		goto a
	}
	j = g
f:
	m.StepsLeft = b - 1
	s = Fn2986(m, l0, j)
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
	if h == 18 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	c = l1 + 28
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if n == 1 {
		goto b
	}
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
e:
	if f != 18 {
		goto j
	}
	m.StepsLeft = b
	return l1 + 56
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if q == 1 {
		j = i
		goto f
	}
	c = i
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3834(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if n&16 != 0 {
		goto c
	}
d:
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
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	h = Fn3828(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + t
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto f
}
func Fn3840(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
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
	if f&65280 != 0 {
		goto d
	}
	g = f
e:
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
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	k = Fn3828(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = r
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto g
}
func Fn3857(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4551(m, g, 8423900, g)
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
	Fn4551(m, e, 8438557, e)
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
func Fn3912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, c, k, s, g, t, u, e, v, w, x, y, l, n int32
	var z, o, h, A, B, C, D, p, f, E, F, i, j, G int32
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto b
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto i
	}
	o = c
	h = l
j:
	switch h {
	case 0:
		p = 8464064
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
	D = Fn2802(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4553(m, 8457621, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + F
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return G + 28
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	c = x + 8
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		i = g
		j = 6
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	i = g
	j = 262
	goto e
c:
	m.StepsLeft = b
	return 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = z
	goto j
d:
	f = p
	goto a
l:
	p = 8477836
	goto d
k:
	f = 8481809
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto a
}
func Fn3916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, f, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, h, J, K, i, c, L, j, d, N, O int32
	var P, k, l, Q, g, R, n, S, o, T, U, V int32
	var W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 10 {
		goto d
	}
	f = e
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch s - 1 {
	case 0:
		goto f
	case 1, 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	default:
		i = 0
	}
n:
	c = i
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + L
	if c != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(O)
	W = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	P = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	k = d
	l = 262
p:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if R == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	o = S - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r + 8
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	I = Fn4143(m, H)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	if I != 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+188))
	i = K
	goto n
l:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c = G
	goto a
k:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+180))
	c = E
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+116))
	c = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+176))
	c = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+172))
	c = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+168))
	c = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+164))
	c = u
	goto a
q:
	J = *(*int32)(unsafe.Add(a, uint32(h)+184))
	c = J
	goto a
o:
	k = c
	l = 6
	goto p
b:
	m.StepsLeft = b
	return 0
}
func Fn3918(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3920(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
d:
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if r != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	w = Fn2986(m, l0, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return w
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	o = Fn3919(m, n, e, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if v == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = g
	m.StepsLeft = b
	return l1 + 28
k:
	g = 3
	goto l
g:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3926(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3920(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
d:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	x = Fn2986(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	p = Fn3919(m, o, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if w == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
	m.StepsLeft = b
	return l1 + 28
k:
	g = 3
	goto l
g:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3930(m *base.Module, l0 int32, l1 int32) int32 {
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
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch (s<<7 | int32(uint32(s)>>1)) & 255 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 5:
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = l1 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if ae != 1 {
		r = F
		goto d
	}
	G = F
p:
	m.StepsLeft = b - 1
	af = Fn2986(m, l0, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	r = af
d:
	m.StepsLeft = b
	return r
f:
	if q == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	E = l1 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if ac == 1 {
		G = E
		goto p
	}
	r = E
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + (Y|h)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto a
	}
	i = D + B
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == Z {
		goto s
	}
g:
	C = i + 12
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if S == 0 {
		e = 11252440
		goto c
	}
	goto t
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Q + 8
	goto c
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		goto u
	}
	j = t
v:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(L|j)<<2)))
	if u == -1 {
		goto h
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == d {
		o = l
		goto i
	}
	f = l
	g = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(N != j) != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != O {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn6131(m, g+16, d+16, w)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		o = f
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto h
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != d {
		f = n
		g = y
		goto w
	}
	o = n
i:
	z = o
x:
	q = z
	goto f
u:
	m.StepsLeft = b - 1
	J = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = K
	goto v
h:
	z = 0
	goto x
e:
	m.StepsLeft = b
	return 0
y:
	q = p
	goto f
b:
	goto y
a:
	p = 0
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) <= uint32(h) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = W + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if X != 0 {
		p = A
		goto b
	}
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		p = i
		goto b
	}
	goto g
	goto g
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4398(m, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if r != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if u != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	w = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return w
	}
c:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if v == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, e, f, n, g, o, h, p, q, r, s, t, u, i int32
	var j, v, w, x, k int32
	d = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(d) <= uint32(e) {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch p & 3 {
	case 0:
		goto f
	case 1:
		i = d
		goto g
	default:
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if v == 1 {
		goto h
	}
	k = j
i:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return l1 + 28
d:
	if e != 10 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if 2 <= uint32(n) {
		goto b
	}
	g = f + 8
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r&4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	w = Fn2986(m, l0, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = w
	goto i
}
func Fn4117(m *base.Module, l0 int32) int32 {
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
func Fn4127(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, j, B, c, f, s, e, k, t, C, u, l, v, g, h int32
	var D, w, E, F, x, n, y, o, d, p, G, H, I, J, K, i int32
	var z, A int32
	var L, N int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if r != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(q)+76))
	c = l0 + 48
	f = B
	s = r << 2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(t|C)<<2)))
	if u == -1 {
		goto a
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == e {
		o = l
		goto b
	}
	g = l
	h = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(D != t) != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != E {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn6131(m, h+16, e+16, w)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		o = g
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto a
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != e {
		g = n
		h = y
		goto h
	}
	o = n
b:
	d = o
i:
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	J = Fn4455(m, j, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	i = J
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	z = 4
	A = s - z
	if A != 0 {
		c = c + 16
		f = f + z
		s = A
		goto g
	}
	goto f
a:
	d = 0
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G != 12 {
		N = *(*int64)(unsafe.Add(a, uint32(d)+4))
		*(*int64)(unsafe.Add(a, uint32(c+4))) = N
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		i = d
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	i = d
	goto d
k:
	m.StepsLeft = b
	return
}
func Fn4137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, g, d, h, x, V, y, W, z, A, i, B, X, C, j int32
	var Y, k, l, D, Z, n, aa, E, F, G, ab, o, H, ac, ad, p int32
	var e, q, I, ae, J, af, K, L, r, N, ag, O, s, ah, t, u int32
	var P, ai, v, aj, Q, R, S, ak, w, T, al, am, an, ao, f int32
	U = m.G0
	c = U - 48
	m.G0 = c
	if l0 == 0 {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad != 9 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn4134(m, am, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = an
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
m:
	g = 0
	if l1 == g {
		f = g
		goto a
	}
	d = c + 44
	h = *(*int32)(unsafe.Add(a, _consts[101]))
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V != 1 {
		goto p
	}
	A = x
q:
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d != 0 {
		goto r
	}
s:
	if i == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = X + 16
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if l == k {
		o = k
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Z == 1 {
		G = D
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn4095(m, l)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aa - 1 {
	case 0:
		G = n
		goto g
	case 1:
		goto t
	default:
		o = k
	}
f:
	H = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4553(m, 8507823, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 8581403
	goto e
h:
	C = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	j = C
	goto e
o:
	if d != 0 {
		goto h
	}
	goto c
v:
	if d == 0 {
		goto c
	}
	goto h
p:
	m.StepsLeft = b - 1
	y = Fn4095(m, h)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 1
	if uint32(z) < uint32((W-z)&255) {
		goto v
	}
	A = y
	goto q
r:
	if i != 0 {
		goto w
	}
	B = 8581403
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8550478
	goto x
g:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ab + 16
	goto f
t:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if E != 0 {
		goto y
	}
	F = 8456567
z:
	H = F
	goto u
y:
	F = E + 16
	goto z
b:
	m.StepsLeft = b
	return 0
n:
	p = 0
	if l1 == p {
		f = p
		goto a
	}
	e = c + 44
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	if q == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae != 1 {
		goto B
	}
	L = I
C:
	r = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if e != 0 {
		goto D
	}
E:
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ag + 16
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	if u == t {
		w = t
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ai == 1 {
		S = P
		goto k
	}
	m.StepsLeft = b - 1
	v = Fn4095(m, u)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aj - 1 {
	case 0:
		S = v
		goto k
	case 1:
		goto F
	default:
		w = t
	}
j:
	T = w
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	Fn4553(m, 8493182, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 8581403
	goto i
l:
	O = 8581403
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	s = O
	goto i
A:
	if e != 0 {
		goto l
	}
	goto d
H:
	if e == 0 {
		goto d
	}
	goto l
B:
	m.StepsLeft = b - 1
	J = Fn4095(m, q)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 1
	if uint32(K) < uint32((af-K)&255) {
		goto H
	}
	L = J
	goto C
D:
	if r != 0 {
		goto I
	}
	N = 8581403
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8550478
	goto J
k:
	ak = *(*int32)(unsafe.Add(a, uint32(S)+8))
	w = ak + 16
	goto j
F:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Q != 0 {
		goto K
	}
	R = 8456567
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn4168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, e, p, q, r, h, s, f, t, i, u, j, v, d int32
	var k, w, l, x, n, y int32
	g = l1 + 4
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = 0
	e = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(g+o<<3) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	h = 1
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn4521(m, 8563934, h, c+16, s, 8563825, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	j = u - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		d = f
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
b:
	m.StepsLeft = a - 1
	k = Fn4170(m, l0, d, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	n = x - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return k
e:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	q = Fn4170(m, c, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		e = e + 8
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	d = c
	goto b
g:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	d = f
	goto b
h:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return k
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn4521(m, h, j, 8388841, 1, g, i)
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
	Fn4610(m, l0)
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
	Fn6156(m, l0)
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
	d = Fn4521(m, h, j, 8564927, 1, g, i)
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
func Fn4177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, i, d, j, k, l, c, e, n int32
	var f int64
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 17592186044417
	h = *(*int32)(unsafe.Add(a, _consts[124]))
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
	Fn4429(m, l0+84, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4429(m, l0+128, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4429(m, l0+40, 8, 1473, d)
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
func Fn4186(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, f, k, c, g, h, o, p, l, q, n, i, j, r int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
	} else {
		f = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(f) <= uint32(k) {
			c = f
		} else {
			c = k
		}
		g = e + 8
		h = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != c<<1 {
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				p = *(*int32)(unsafe.Add(a, uint32(g)))
				l = h + 2
				*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(o) | int64(int32(uint32(p)>>19)&192<<(uint(l)%32)))
				g = g + 16
				h = l
				continue
			}
			break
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
					j = j - 1
					continue
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, c, C, D, d, E, e, r, s, j, f, k, t, F, u int32
	var l, v, n, g, o, w, G, x, h, p, H, I, J, K, y, L int32
	var i, q, N, z, O int32
	_ = I
	A = l2
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(A)
	m.StepsLeft = a - 1
	Fn4191(m, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4192(m, l1, c+31)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if E != 64 {
		goto c
	}
	i = d
d:
	q = *(*int32)(unsafe.Add(b, uint32(i)+8))
	N = *(*int32)(unsafe.Add(b, uint32(i)+12))
	z = *(*int32)(unsafe.Add(b, uint32(i)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	if z&65280 != 0 {
		goto e
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch e + -64 {
	case 0, 1:
		h = 24
		goto b
	case 2:
		goto g
	default:
	}
	if e != 3 {
		goto h
	}
g:
	h = 12
b:
	m.StepsLeft = a - 1
	p = Fn4609(m, h+8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn324(m, d, p+8)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(p))) = 115964116993
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 267
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn325(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn305(m, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	i = y
	goto d
h:
	if e&128 != 0 {
		goto i
	}
	l = 8
	v = int32(uint32(e) >> (uint(l) % 32))
	n = v
	g = v<<2 + l
	o = d + l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		h = g
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(o)))
	if w != 0 {
		goto k
	}
	x = g
l:
	n = n - 1
	g = x
	o = o + 4
	goto j
i:
	r = 12
	s = *(*int32)(unsafe.Add(b, uint32(d)+8))
	j = s
	f = s<<2 + r
	k = d + r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		h = f
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(k)))
	if t != 0 {
		goto n
	}
	u = f
o:
	j = j - 1
	f = u
	k = k + 4
	goto m
n:
	m.StepsLeft = a - 1
	F = Fn323(m, t)
	b = m.M
	a = m.StepsLeft
	u = F + f
	goto o
k:
	m.StepsLeft = a - 1
	G = Fn323(m, w)
	b = m.M
	a = m.StepsLeft
	x = G + g
	goto l
e:
	O = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = O + 1
	goto f
}
func Fn4221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(b, _consts[125]))
	m.StepsLeft = a - 1
	x = Fn4361(m, k)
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
	B = Fn4175(m, c)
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
	D = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E != 20 {
		goto b
	}
	g = c + 16
	h = 8443680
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
	I = Fn4224(m, c)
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
	Fn4610(m, c)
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
	u = Fn4157(m, k)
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
	*(*uint8)(unsafe.Add(b, _consts[126])) = uint8(G)
	goto b
i:
	m.StepsLeft = a - 1
	Fn4545(m, 8192, 8511505, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, d, D, E, F, G int32
	var H, j, I, g, h, k, l, n, i, o, p, J, q, f, e, r int32
	var K, L, s, N, O, P, Q int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4219(m, c+8, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 1 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if x == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4354(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if l3 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn4182(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	F = Fn4175(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		q = 2
		goto g
	}
	if l2 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 20 {
		goto b
	}
	g = j + 16
	h = 8443680
	k = 20
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l == n {
		goto i
	}
	p = l - n
j:
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8511505, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	q = 4
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if f == 173 {
		goto k
	}
	e = 3
l:
	switch l2 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	z = Fn4301(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto f
i:
	i = 1
	o = k - i
	if o != 0 {
		g = g + i
		h = h + i
		k = o
		goto h
	}
	p = 0
	goto j
k:
	e = 1
	goto l
q:
	Q = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
	goto c
p:
	P = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(P)
	goto c
o:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	O = N + e*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(O)
	goto c
n:
	L = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(L)
	goto c
m:
	K = e + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(K)
	goto c
}
func Fn4242(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = 11252188
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	q = 11252192
	e = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[127])) = e
	f = e + 1
	*(*int32)(unsafe.Add(a, _consts[128])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 11252196
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = c - 1
	g = Fn4611(m, s, f*20)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = g
	u = *(*int32)(unsafe.Add(a, _consts[128]))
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
	w = *(*int32)(unsafe.Add(a, _consts[130]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+60))
	j = x
c:
	*(*int32)(unsafe.Add(a, uint32(d-h))) = j
	m.StepsLeft = c - 1
	z = Fn60(m, 11252060, b)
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
func Fn4260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, e, x, f, d, g, y, q, h, r, z, s, t, i, j int32
	var k, l, A, B, u, v, n, C, D, E, o, p int32
	w = m.G0
	c = w - 16
	m.G0 = c
	e = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x&e != 0 {
		p = e
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = 0
	d = e
	g = l2 + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) <= uint32(f) {
		p = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if h == 0 {
		o = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if z != 3 {
		goto c
	}
	s = r + 16
	t = 8407513
	if s == t {
		goto g
	}
	i = s
	j = t
	k = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto i
	}
	l = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[131]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[131]))))
	if u == v {
		i = i + l
		j = j + l
		k = k - l
		goto h
	}
	n = u - v
d:
	if n != 0 {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if C == 287 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	m.StepsLeft = b - 1
	Fn4275(m, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 1 {
		o = d
		goto b
	}
j:
	o = 0
b:
	f = f + 1
	d = o
	g = g + 4
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	p = 0
	goto a
g:
	n = 0
	goto d
i:
	n = 0
	goto d
k:
	m.StepsLeft = b
	return 0
}
func Fn4274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, l, n, e, f, u, v, w, o, d, x, p, g, h, i int32
	var j, y, z, q, r, k, A, B, C int32
	var D, E, s int64
	t = m.G0
	c = t - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 16
	e = l0 + 4
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(u-1) {
		goto e
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	A = Fn4167(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8405357, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if v&8 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if d != x {
		goto b
	}
	p = o + 16
	if p == n {
		goto h
	}
	g = p
	h = n
	i = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	j = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[131]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[131]))))
	if q == r {
		g = g + j
		h = h + j
		i = i - j
		goto i
	}
	k = q - r
c:
	if k == 0 {
		goto f
	}
b:
	e = e + 8
	f = f + 1
	goto d
g:
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	m.StepsLeft = b - 1
	Fn4272(m, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	k = 0
	goto c
j:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
}
func Fn4275(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, w, d, x, e, y, z, A, q, B, C, f, g, h int32
	var D, r, i, j, k, s, t, u, l, v, n, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((o-513)&65535) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if w != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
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
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if B != 4 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C != 1936287860 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != g {
		goto d
	}
e:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(E)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	if o&64 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn327(m, c, 2687, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != D {
		goto a
	}
	r = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + r
	k = g + r
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto h
	}
	n = t - u
c:
	if n != 0 {
		goto a
	}
	goto e
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	n = i
	goto c
f:
	m.StepsLeft = b
	return
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, p, d, e, q, r, s, f, g, h, t int32
	var u, v, i int32
	if l2 == 0 {
		goto c
	}
	l = 55
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(c)
	if c == 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(d)
	e = l3 + 8
	if d == 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(g)
	h = l1 + 8
	if g == 1 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	m.StepsLeft = b
	return l0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	k = 54
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
	goto a
d:
	m.StepsLeft = b - 1
	n = Fn4184(m, l1+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	q = Fn4184(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = q
	goto f
g:
	m.StepsLeft = b - 1
	t = Fn4184(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = t
	goto h
}
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, p, q, r, e, f, s, t, u, g, h int32
	var i, v, w, x, j int32
	m.StepsLeft = b - 1
	c = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	o = 55
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(o)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	f = l2 + 8
	if e == 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	i = l0 + 8
	if h == 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	n = 54
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(n)
	goto b
d:
	m.StepsLeft = b - 1
	p = Fn4184(m, l0+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	goto b
e:
	m.StepsLeft = b - 1
	s = Fn4184(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto f
g:
	m.StepsLeft = b - 1
	v = Fn4184(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto h
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, q, f, r, s, g, h, t, u, c, v, i, w int32
	var x, y, j, z, k, l, n, A, B int32
	_, _ = q, A
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(base.B2i32(uint32(d-512) < 4)|base.B2i32(uint32(d-768) < 3) == 0)&base.B2i32(1 < uint32((d-263)&65535)) != 0 {
		goto a
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	if o < 0 {
		goto a
	}
	e = l1 + 8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, _consts[132]))
	if l0 == p {
		goto a
	}
	q = 11252420
	f = *(*int32)(unsafe.Add(a, _consts[132]))
	if f <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[133]))
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	g = r + s*(f-1)
d:
	h = *(*int32)(unsafe.Add(a, _consts[130]))
	t = *(*int32)(unsafe.Add(a, uint32(h)+64))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + u*28
	v = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(i)
	if i == 1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	j = y
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if k == 263 {
		goto g
	}
	l = 0
h:
	if k == 264 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z | n
	A = 11252420
	B = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = B - 1
	goto b
a:
	m.StepsLeft = b
	return
c:
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4184(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		j = w
		goto f
	}
	m.StepsLeft = b
	return
g:
	l = 2
	goto h
i:
	n = 1
	goto j
}
func Fn4301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, p, b, q, d, e, r, s, t, f, g, h, u, v, w int32
	var i, j, x, y, z, k, A, B, l int32
	_, _ = x, z
	n = l1
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(n)
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
	e = l2 + 8
	if d == 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 != 0 {
		goto d
	}
e:
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	x = Fn60(m, 11252352, b+4)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 11252352
	k = *(*int32)(unsafe.Add(a, _consts[136]))
	if k <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[137]))
	B = *(*int32)(unsafe.Add(a, _consts[138]))
	l = A + B*(k-1)
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c - 1
	r = Fn4184(m, e)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = r
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(g)
	h = l3 + 8
	if g == 1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	goto e
j:
	m.StepsLeft = c - 1
	u = Fn4184(m, h)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
	goto k
f:
	j = 4
	m.StepsLeft = c - 1
	Fn6223(m, l0, b+j, j)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	l = 0
	goto i
}
func Fn4328(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, l, e, n, o, f, p, c, q, h, r, i, j, s int32
	var t int32
	_ = s
	d = *(*int32)(unsafe.Add(a, _consts[139]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	if e != n {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4322(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[142]))
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	if f == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = f + 1
	c = f
a:
	q = *(*int32)(unsafe.Add(a, _consts[140]))
	h = 2
	*(*int32)(unsafe.Add(a, uint32(q+c<<(uint(h)%32)))) = l0 | h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 524288
	if uint32(i) <= uint32(c) {
		goto f
	}
	j = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r&1023 | j<<10
	s = 11253768
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = t + 1
e:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[140]))
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[139])) = int32(uint32(l) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[142])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	j = c&524287 | i
	goto g
}
func Fn4334(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, g, k, e, l, n, f, o, c, p, q, h, i, r, s int32
	_ = r
	d = *(*int32)(unsafe.Add(a, _consts[139]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	if e != l {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4322(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[142]))
	o = *(*int32)(unsafe.Add(a, _consts[143]))
	if f == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = f + 1
	c = f
a:
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 524288
	if uint32(h) <= uint32(c) {
		goto f
	}
	i = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q&-1073740801 + i<<10
	r = 11253768
	s = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = s + 1
e:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	g = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[139])) = int32(uint32(k) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[142])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	i = c&524287 | h
	goto g
}
func Fn4375(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, g, h, d, n, o, p, q, r, s, t, u, v int32
	var w, e, x int32
	var f, y, i float64
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	default:
	}
k:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 1
a:
	goto l
j:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	c = x + 8
	goto c
b:
	m.StepsLeft = a
	return e
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	e = base.B2i32(w != 0)
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+20))
	s = *(*int32)(unsafe.Add(b, uint32(r)+72))
	if s == 50 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn4376(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto m
	}
	m.StepsLeft = a
	return t
g:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a
	return base.B2i32(p != 0)
f:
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
e:
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto n
	}
	i = f
o:
	if base.F64_ne(i, float64(0)) != 0 {
		goto a
	}
	goto k
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return base.B2i32(k != 0)
n:
	m.StepsLeft = a - 1
	Fn4353(m, 18)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		y = *(*float64)(unsafe.Add(b, uint32(c)))
		i = y
		goto o
	}
m:
	m.StepsLeft = a
	return 0
}
func Fn4394(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn4343(m, g, A, d+12, d, h, h, h)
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
	c = Fn4355(m, l0)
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
	r = Fn6131(m, p, g, q)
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4395(m *base.Module, l0 float64, l1 int32) int32 {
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
	C = Fn4343(m, g, B, d+12, d, h, h, h)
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
	c = Fn4356(m, l0)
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
	s = Fn6131(m, q, g, r)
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
	Fn4610(m, c)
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
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, c, l, d, n, e, o, p, f, q, g, r, s int32
	if l0 == l1 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h&64 == 0 {
		goto e
	}
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if j&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	c = Fn4504(m, l0, l1, 2696, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = n - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e == 0 {
		goto i
	}
	if d&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4321(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	if g == 0 {
		goto j
	}
	if f&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4321(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = i + 1
	goto f
g:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + 1
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn4336(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn4336(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn4418(m *base.Module, l0 int32) int32 {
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
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[144]))))
	if k == q {
		d = d + 1
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4609(m, e&-8+24)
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
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[144]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(t)
	f = f + 1
	goto h
c:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w + 1
	goto d
}
func Fn4422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4440(m *base.Module, l0 int32) {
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
	if o&128 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn4609(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
c:
	i = n<<2 + h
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
	if uint32(f) < uint32(u) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if w&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	p = Fn4614(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = p
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	k = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	c = c + 16
	f = f + 1
	d = d + 24
	goto d
f:
	m.StepsLeft = b - 1
	Fn6156(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn4494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == h {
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
	if k != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = t + f*24
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
i:
	m.StepsLeft = b
	return 2
e:
	d = c
	i = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h {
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
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return 1
}
func Fn4550(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, f, g, k, q, h, c, l, r, n, s, d, o, t int32
	var p, u, v, w int32
	e = 0
	i = *(*int32)(unsafe.Add(b, _consts[145]))
	if i == e {
		goto d
	}
	j = i
	f = e
	g = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, _consts[146]))
	if uint32(j) <= uint32(f) {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(k+g)))
	c = *(*int32)(unsafe.Add(b, uint32(h)+8))
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l&64 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	n = r - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	if n != 0 {
		goto a
	}
	if l&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	p = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn4610(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[145]))
	j = w
	f = f + 1
	g = g + 4
	goto e
d:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4610(m, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int64)(unsafe.Add(b, _consts[145])) = 0
		goto d
	}
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
h:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn4552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, r, s, H, t, d, I, J, K, L, g, N, O, h, i int32
	var P, u, j, k, l, v, w, x, n, y, o, z, Q, A, B, R int32
	var C, e, S, T, U, V, p, W, D, E, X, F, f, Y, Z, aa int32
	var ab, q, ac int32
	G = m.G0
	c = G - 48
	m.G0 = c
	switch l2 - 3 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 10 {
		goto j
	}
	F = l1
	f = D
k:
	if f == 0 {
		goto l
	}
	if f == 8 {
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn2802(m, f)
	a = m.M
	b = m.StepsLeft
	q = ab
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn4553(m, 8430943, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(O)+116))
	if h != l0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4551(m, z, 8414674, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 10 {
		goto p
	}
	t = l1
	d = r
q:
	if d == 0 {
		goto r
	}
	if d == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	L = Fn2802(m, d)
	a = m.M
	b = m.StepsLeft
	g = L
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4553(m, 8389475, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	d = H
	goto q
r:
	g = 8464064
	goto d
s:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = K + 16
	goto d
a:
	m.StepsLeft = b
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A == 10 {
		goto t
	}
	C = l1
	e = A
u:
	if e == 0 {
		goto v
	}
	if e == 8 {
		goto w
	}
	m.StepsLeft = b - 1
	V = Fn2802(m, e)
	a = m.M
	b = m.StepsLeft
	p = V
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn4553(m, 8430906, c+32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != P {
		goto e
	}
	u = 16
	j = 0
	if i == j {
		o = j
		goto g
	}
	k = l0 + u
	l = h + u
	v = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto y
	}
	o = w - x
g:
	if o != 0 {
		goto e
	}
	goto o
y:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto x
	}
	o = j
	goto g
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	e = R
	goto u
v:
	p = 8464064
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = U + 16
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	f = X
	goto k
l:
	q = 8464064
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = aa + 16
	goto c
}
func Fn4625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, c, e, f, u, v, w, k, x, l, y, n, o, g, z int32
	var A, h, B, j, i, p, q, C, D, E, F, r, G, H, I, J int32
	var K, s, L int32
	_ = I
	t = m.G0
	d = t - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[40]))
	if l0 != 0 {
		goto e
	}
	j = 0
	i = 0
f:
	if uint32(l1) <= uint32(i) {
		goto d
	}
	p = l1 - i
	q = *(*int32)(unsafe.Add(a, uint32(c)+148))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(p) <= uint32(q-C) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if D == 0 {
		goto g
	}
d:
	if j != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	r = Fn4617(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	I = Fn4464(m, H, int32(uint32(r)>>3), d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = K + (l1 - i)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	m.G0 = d + 16
	m.StepsLeft = b
	return r
g:
	m.StepsLeft = b - 1
	Fn4571(m, c, 8559299, q, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+220))
	f = int32(uint32(l0) >> 3)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u&4 != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = l + (y|f)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto b
	}
	g = o + l
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == z {
		goto l
	}
m:
	n = g + 12
	goto k
n:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	j = h
	i = B
	goto f
c:
	goto n
b:
	h = 0
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(v) <= uint32(f) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = w + f<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if x != 0 {
		h = k
		goto c
	}
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if A == 0 {
		h = g
		goto c
	}
	goto m
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	Fn4471(m, E, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var t, e, n, u, d, o, v, w, x, c, y, z, p, i, q, j int32
	var f, k, A, l, g, h, B, C, D, r, s, E, F int32
	t = m.G0
	e = t - 16
	m.G0 = e
	n = l0 + 20
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != l2 {
		goto c
	}
	if l2 == 32 {
		goto a
	}
	c = 128
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 256 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+int32(uint32(c)>>3))+512)))
	if int32(uint32(z)>>(uint(c&7)%32))&1 != 0 {
		goto e
	}
f:
	c = c + 1
	goto d
c:
	o = d + n
	v = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d+(l1+u+512)))))
	x = v | w
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(x)
	d = d + 1
	goto b
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	p = e + 10
	i = 0
	q = *(*int32)(unsafe.Add(b, _consts[147]))
	if i < q {
		goto g
	}
	j = i
h:
	f = i
	k = 10181840
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != j {
		goto j
	}
	l = j
k:
	g = c
	h = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < h {
		goto m
	}
	C = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[148])))
	D = C | g
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(D)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+10)))
	s = n + int32(uint32(r)>>3)
	E = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	F = int32(int64(E) | int64(int32(1)<<(uint(r&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(F)
	goto f
g:
	j = q
	goto h
n:
	f = f + 1
	k = k + 4
	goto i
j:
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	if A < c {
		goto n
	}
	l = f
	goto k
m:
	B = g&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(p+h))) = uint8(B)
	g = int32(uint32(g) >> 6)
	h = h - 1
	goto l
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, j, k, f, g, h, i, b, c int32
	d = l0 - 6
	if 5 < uint32(d) {
		goto b
	}
	e = d << 2
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	f = j
	g = base.B2i32(k&l3 == 0)
c:
	if g != 0 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	i = l1 + 4
	if 11 < uint32(l0) {
		c = i
		goto a
	}
	b = int32(1) << (uint(l0) % 32)
	if b&192 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 196621
	return l1 + 8
b:
	f = -2145910768
	g = 1
	goto c
d:
	h = l2 & 131072
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 2145910784
	return l1 + 4
a:
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 458752
	c = l1 + 8
	goto a
g:
	if b&768 != 0 {
		goto h
	}
	if b&3072 == 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 589824
	return l1 + 8
}
func Fn4771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var i, o, A, U, B, e, C, D, p, j, q, k, r, E, V, W int32
	var F, X, f, G, H, Y, Z, aa, I, s, J, ab, ac, ad, ae, t int32
	var u, c, d, K, g, L, N, v, l, w, n, x, O, af, ag, P int32
	var ah, h, Q, R, ai, aj, ak, S, y, T, al, am, z int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if i != 0 {
		goto b
	}
	t = l1
c:
	u = l1 + l2
	c = u - t
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = d + 16
	if uint32(K) <= uint32(u) {
		goto e
	}
	if uint32(u) <= uint32(d) {
		goto f
	}
	if c == 0 {
		z = c
		goto a
	}
	base.MemoryCopy(m, l0 - -64, d, c)
	z = c
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(z)
f:
	m.StepsLeft = a
	return
b:
	o = l0 - -64
	A = o + i
	if uint32(l2+i) <= 15 {
		goto g
	}
	B = 16 - i
	if B != 0 {
		goto h
	}
i:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 16 {
		goto k
	}
	s = l0 + e
	J = int32(*(*uint8)(unsafe.Add(b, uint32(o+e))))
	*(*uint8)(unsafe.Add(b, uint32(s+16))) = uint8(J)
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ac = J ^ ab
	*(*uint8)(unsafe.Add(b, uint32(s+32))) = uint8(ac)
	e = e + 1
	goto j
g:
	if l2 != 0 {
		goto l
	}
m:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	z = U + l2
	goto a
l:
	base.MemoryCopy(m, A, l1, l2)
	goto m
h:
	base.MemoryCopy(m, A, l1, B)
	goto i
n:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(ae)
	t = l1 - ad + 16
	goto c
k:
	C = 0
	p = C
	q = C
	D = p
	j = q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j&255) <= 17 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	f = 0
	G = X
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 16 {
		goto r
	}
	goto n
p:
	k = 0
	r = D
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 48 {
		p = r + j
		q = j + 1
		D = p
		j = q
		goto o
	}
	E = l0 + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r&255)+uint32(_consts[151]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	F = V ^ W
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(F)
	k = k + 1
	r = F
	goto s
r:
	H = f + (l0 + 48)
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(o+f))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z^G&255)+uint32(_consts[151]))))
	I = Y ^ aa
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(I)
	f = f + 1
	G = I
	goto q
e:
	g = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 16 {
		goto u
	}
	y = l0 + g
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d+g))))
	*(*uint8)(unsafe.Add(b, uint32(y+16))) = uint8(T)
	al = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	am = T ^ al
	*(*uint8)(unsafe.Add(b, uint32(y+32))) = uint8(am)
	g = g + 1
	goto t
v:
	c = c - 16
	d = K
	goto d
u:
	L = 0
	v = L
	w = L
	N = v
	l = w
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l&255) <= 17 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	h = 0
	Q = ah
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 16 {
		goto z
	}
	goto v
x:
	n = 0
	x = N
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 48 {
		v = x + l
		w = l + 1
		N = v
		l = w
		goto w
	}
	O = l0 + n
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x&255)+uint32(_consts[151]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	P = af ^ ag
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(P)
	n = n + 1
	x = P
	goto A
z:
	R = h + (l0 + 48)
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(d+h))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj^Q&255)+uint32(_consts[151]))))
	S = ai ^ ak
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	h = h + 1
	Q = S
	goto y
}
func Fn4797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, aC, c, d, f, g, u, h, l, T, i, n, v, aD, w, x int32
	var U, V, y, W, X, Y, z, o, Z, aa, A, p, ab, ac, ad, B int32
	var C, D, E, ae, af, ag, aE, ah, e, ai, j, q, F, aF, G, H int32
	var aj, ak, I, al, am, an, J, r, ao, ap, K, s, aq, ar, as, L int32
	var N, O, P, at, au, av, aG, Q, R, k, S, aw, t, aH, ax, ay int32
	var az, aA int32
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if aB != 0 {
		aA = 1
	} else {
		aC = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(aC) >> 3)
		d = l1
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(f) {
				aA = 0
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			u = l2 - f
			if g|base.B2i32(uint32(u) < uint32(c)) == 0 {
				h = d
				l = 0 - f
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l2+l) {
						T = int32(uint32(c) >> 3)
						i = l0
						n = h
						v = T - 1
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if 0 <= v {
								aD = *(*int32)(unsafe.Add(b, uint32(i)))
								w = *(*int32)(unsafe.Add(b, uint32(n)))
								x = 1
								U = 572662306
								V = 3
								y = (int32(uint32(w)>>(uint(x)%32))^w)&U*V ^ w
								W = 2
								X = 202116108
								Y = 5
								z = (int32(uint32(y)>>(uint(W)%32))^y)&X*Y ^ y
								o = 4
								Z = 15728880
								aa = 17
								A = (int32(uint32(z)>>(uint(o)%32))^z)&Z*aa ^ z
								p = 8
								ab = 65280
								ac = 257
								ad = (int32(uint32(A)>>(uint(p)%32))^A)&ab*ac ^ A
								B = *(*int32)(unsafe.Add(b, uint32(n+o)))
								C = (int32(uint32(B)>>(uint(x)%32))^B)&U*V ^ B
								D = (int32(uint32(C)>>(uint(W)%32))^C)&X*Y ^ C
								E = (int32(uint32(D)>>(uint(o)%32))^D)&Z*aa ^ D
								ae = (int32(uint32(E)>>(uint(p)%32))^E)&ab*ac ^ E
								af = 16
								*(*int32)(unsafe.Add(b, uint32(i))) = aD ^ (ad&65535 | ae<<(uint(af)%32))
								ag = i + o
								aE = *(*int32)(unsafe.Add(b, uint32(ag)))
								*(*int32)(unsafe.Add(b, uint32(ag))) = aE ^ (ae&-65536 | int32(uint32(ad)>>(uint(af)%32)))
								i = i + p
								n = n + p
								v = v - x
								continue
							}
							break
							break
						}
						m.StepsLeft = a - 1
						Fn4792(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn4796(m, l0)
						b = m.M
						a = m.StepsLeft
						h = h + c
						l = l - c
						continue
					}
					break
					break
				}
				d = h
				f = 0 - l
				continue
			}
			ah = c - g
			if uint32(u) < uint32(ah) {
				e = u
			} else {
				e = ah
			}
			if g == 0 {
				ai = int32(uint32(e) >> 3)
				j = l0
				q = d
				F = ai - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if 0 <= F {
						aF = *(*int32)(unsafe.Add(b, uint32(j)))
						G = *(*int32)(unsafe.Add(b, uint32(q)))
						H = 1
						aj = 572662306
						ak = 3
						I = (int32(uint32(G)>>(uint(H)%32))^G)&aj*ak ^ G
						al = 2
						am = 202116108
						an = 5
						J = (int32(uint32(I)>>(uint(al)%32))^I)&am*an ^ I
						r = 4
						ao = 15728880
						ap = 17
						K = (int32(uint32(J)>>(uint(r)%32))^J)&ao*ap ^ J
						s = 8
						aq = 65280
						ar = 257
						as = (int32(uint32(K)>>(uint(s)%32))^K)&aq*ar ^ K
						L = *(*int32)(unsafe.Add(b, uint32(q+r)))
						N = (int32(uint32(L)>>(uint(H)%32))^L)&aj*ak ^ L
						O = (int32(uint32(N)>>(uint(al)%32))^N)&am*an ^ N
						P = (int32(uint32(O)>>(uint(r)%32))^O)&ao*ap ^ O
						at = (int32(uint32(P)>>(uint(s)%32))^P)&aq*ar ^ P
						au = 16
						*(*int32)(unsafe.Add(b, uint32(j))) = aF ^ (as&65535 | at<<(uint(au)%32))
						av = j + r
						aG = *(*int32)(unsafe.Add(b, uint32(av)))
						*(*int32)(unsafe.Add(b, uint32(av))) = aG ^ (at&-65536 | int32(uint32(as)>>(uint(au)%32)))
						j = j + s
						q = q + s
						F = F - H
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn4792(m, l0, ai, d+e&-8, 0, e&7)
				b = m.M
				a = m.StepsLeft
			} else {
				Q = d
				R = int32(uint32(g) >> 3)
				k = e
				S = g & 7
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if k == 0 {
						break
					}
					aw = 8 - S
					if uint32(aw) < uint32(k) {
						t = aw
					} else {
						t = k
					}
					m.StepsLeft = a - 1
					Fn4792(m, l0, R, Q, S, t)
					b = m.M
					a = m.StepsLeft
					Q = Q + t
					R = R + 1
					k = k - t
					S = 0
					continue
					break
				}
			}
			aH = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			ax = aH + e
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = ax
			ay = d + e
			az = f + e
			if c != ax {
				d = ay
				f = az
				continue
			}
			m.StepsLeft = a - 1
			Fn4796(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			d = ay
			f = az
			continue
			break
		}
	}
	m.StepsLeft = a
	return aA
}
func Fn4849(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, f, d, j, l, n, o, v, k, p, q, r, e int32
	var g, h, w, x, y, z, A int32
	var i, B, C, D, E, F int64
	s = m.G0
	c = s - 32
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if t != 0 {
		u = m.G0
		f = u - 32
		m.G0 = f
		d = -32
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d != 0 {
				l = 32
				n = *(*int32)(unsafe.Add(a, uint32(l1+73+d+l)))
				*(*int32)(unsafe.Add(a, uint32(d+f+l))) = n
				o = l1 + d - -64
				v = *(*int32)(unsafe.Add(a, uint32(o)))
				k = v + j
				p = n + k
				*(*int32)(unsafe.Add(a, uint32(o))) = p
				if k != 0 {
					q = 0
				} else {
					q = j
				}
				if uint32(p) < uint32(k) {
					r = 1
				} else {
					r = q
				}
				d = d + 4
				j = r
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn4848(m, l1, f)
		a = m.M
		b = m.StepsLeft
		m.G0 = f + 32
	} else {
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn4848(m, l1, c)
	a = m.M
	b = m.StepsLeft
	C = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn4848(m, l1, c)
	a = m.M
	b = m.StepsLeft
	e = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 32 {
			g = l0 + e
			h = l1 + e
			w = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(h)))
			y = int32(uint32(x) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(y)
			z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
			*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(z)
			A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
			*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(A)
			e = e + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, u, d, e, G, f, g, H, h, v, w, I, J, n, o int32
	var i, j, x, y, p, q, K, r, s, k, l, z, A, t int32
	var B, L, N, O, C, D, P, Q, R, E int64
	F = m.G0
	c = F + -64
	m.G0 = c
	u = 64
	base.MemoryCopy(m, l0, l1, u)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+512))
	if uint32(u) <= uint32(d) {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+520))
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		G = *(*int32)(unsafe.Add(a, uint32(l1)+536))
		f = l1 + 256
		g = int32(uint32(d-1) >> 6)
		H = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		h = G - e
		if uint32(h) <= uint32(g) {
			m.StepsLeft = b - 1
			Fn4913(m, l0, f, l2+e<<3, h)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn4914(m, l0, l2+H)
			a = m.M
			b = m.StepsLeft
			v = g - h
			m.StepsLeft = b - 1
			Fn4913(m, l0, f+h<<6, l2, v)
			a = m.M
			b = m.StepsLeft
			w = v
		} else {
			m.StepsLeft = b - 1
			Fn4913(m, l0, f, l2+e<<3, g)
			a = m.M
			b = m.StepsLeft
			w = e + g
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		I = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		n = f + I + -64
		o = l2 + J - 7
		i = l0
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if j != 8 {
				x = 1
				y = l0 + (j^x)<<3
				B = *(*int64)(unsafe.Add(a, uint32(n)))
				L = *(*int64)(unsafe.Add(a, uint32(y)))
				*(*int64)(unsafe.Add(a, uint32(y))) = B + L
				N = *(*int64)(unsafe.Add(a, uint32(i)))
				O = *(*int64)(unsafe.Add(a, uint32(o)))
				C = B ^ O
				*(*int64)(unsafe.Add(a, uint32(i))) = N + C&4294967295*int64(uint64(C)>>32)
				p = 8
				n = n + p
				o = o + p
				i = i + p
				j = j + x
				continue
			}
			break
			break
		}
	} else {
		q = 64 - d
		if q != 0 {
			base.MemoryCopy(m, c, l1+d+448, q)
		} else {
		}
		if d != 0 {
			base.MemoryCopy(m, c+q, l1+256, d)
		} else {
		}
		K = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		r = c
		s = l2 + K - 7
		k = l0
		l = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if l != 8 {
				z = 1
				A = l0 + (l^z)<<3
				D = *(*int64)(unsafe.Add(a, uint32(r)))
				P = *(*int64)(unsafe.Add(a, uint32(A)))
				*(*int64)(unsafe.Add(a, uint32(A))) = D + P
				Q = *(*int64)(unsafe.Add(a, uint32(k)))
				R = *(*int64)(unsafe.Add(a, uint32(s)))
				E = D ^ R
				*(*int64)(unsafe.Add(a, uint32(k))) = Q + E&4294967295*int64(uint64(E)>>32)
				t = 8
				r = r + t
				s = s + t
				k = k + t
				l = l + z
				continue
			}
			break
			break
		}
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn4982(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, i, c, n, j, d, e, f, g, o, p, q, r, k, h, s int32
	var t, u, v, w int32
	l = m.G0
	i = 2096
	c = l - i
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[152]))
	j = *(*int32)(unsafe.Add(b, _consts[153]))
	d = c + 48
	e = n * 24
	f = j
	g = j + 20
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(s)
	m.StepsLeft = a - 1
	Fn566(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8507718
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8401067
	m.StepsLeft = a - 1
	Fn569(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8423224
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 48
	m.StepsLeft = a - 1
	Fn569(m, 2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn568(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 2096
	m.StepsLeft = a
	return
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if o != 0 {
		goto d
	}
	k = d
e:
	h = 24
	d = k
	e = e - h
	f = f + h
	g = g + h
	goto b
d:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = p + 16
	m.StepsLeft = a - 1
	q = Fn397(m, d, c+i-d, 8569409, c+32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = q + d
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn5054(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, k, p, G, H, q, I, J, r, c, K, h, L, i int32
	var N, s, j, O, l, d, t, u, v, w, n, x, y, z, o, A int32
	var B, P, f, e, g, Q, C, R int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if k == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 1 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto i
	}
j:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	m.StepsLeft = b
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	if G == H {
		goto h
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		goto k
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		f = j
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	t = d - 5
	u = d - 4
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P != 0 {
		z = B
		o = o + A
		goto m
	}
	f = B
b:
	e = f - c
n:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(R)
	m.StepsLeft = b
	return
k:
	e = 0
	goto n
o:
	base.MemoryCopy(m, C, c, e)
	goto p
}
func Fn5061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, g, d, p, q, h, i, r, e, s, t int32
	var j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	l = Fn2846(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c-12))) = l0
	if l2 != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		o = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c-32))) = f
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		h = 6
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
		h = 262
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		j = 6
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
		j = 262
	}
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = j
	m.StepsLeft = b
	return
}
func Fn5090(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn5089(m, c, f)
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
	Fn4336(m, C)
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
	Fn2805(m)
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
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	if q == r {
		goto a
	}
	goto h
f:
	v = *(*int32)(unsafe.Add(a, _consts[154]))
	i = 0
	m.StepsLeft = b - 1
	w = Fn2795(m, v, i, 8478282, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5097(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, e, q, r, f, s, t, g, u, v, h int32
	var i, w, x, j int32
	var k, y, z int64
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 1 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	i = Fn5096(m, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x&64 != 0 {
		goto f
	}
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	if e != 0 {
		goto h
	}
i:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	if q == r {
		goto a
	}
	goto i
e:
	k = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(int64(uint64(k)>>32)) & -3
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	m.StepsLeft = b - 1
	g = Fn5096(m, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v&64 != 0 {
		goto j
	}
	h = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
j:
	h = 6
	goto k
f:
	j = 6
	goto g
}
func Fn5145(m *base.Module, l0 int32, l1 int32) {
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
	Fn4341(m, l1)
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
	Fn2805(m)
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
	Fn4551(m, g, 8408976, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	if o == p {
		goto b
	}
	goto l
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8453499, h)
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
	w = Fn2841(m, c, u, v)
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
func Fn5170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, F, G, H, g, o, I, J, p, K, q, L, c, N int32
	var r, O, P, h, i, Q, s, j, t, e, f, R, u, S, T, v int32
	var k, w, l, x, y, U, V, n, z, A, B, W, C, X int32
	var Y int64
	_ = O
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	F = Fn2837(m, E, 8523688, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if g == 0 {
		goto g
	}
	q = g + 40
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn4417(m, L, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto h
	}
	h = r
i:
	i = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i+(Q|h)<<2)))
	if s == -1 {
		goto c
	}
	j = s + i
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == c {
		l = j
		goto d
	}
	e = j
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(R != h) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != S {
		goto e
	}
	m.StepsLeft = b - 1
	T = Fn6131(m, f+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		l = e
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	k = v + i
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w != c {
		e = k
		f = w
		goto j
	}
	l = k
d:
	x = l
k:
	if x != 0 {
		goto l
	}
	y = 0
	U = *(*int32)(unsafe.Add(a, _consts[156]))
	if g != U {
		n = y
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != 8 {
		n = y
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	n = base.B2i32(Y == 7308057374787985247)
f:
	if n != 0 {
		goto m
	}
	z = 2
n:
	A = z
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	if B&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o != 0 {
		goto q
	}
r:
	p = 0
	m.StepsLeft = b - 1
	Fn4551(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
q:
	I = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = *(*int32)(unsafe.Add(a, _consts[154]))
	if I == J {
		goto a
	}
	goto r
h:
	m.StepsLeft = b - 1
	O = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = P
	goto i
c:
	x = 0
	goto k
l:
	A = 3
	goto o
m:
	z = 3
	goto n
p:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn5176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, c, o, p, q, f, r, s, g, h, t, i, d int32
	var u, v, j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	l = Fn2846(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	c = Fn4587(m)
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
func Fn5183(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn2837(m, G, 8523688, c)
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
	s = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if s == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	t = *(*int32)(unsafe.Add(a, uint32(K+s)))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn2839(m, e)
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
	T = Fn6131(m, h+16, d+16, y)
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
	Fn5181(m, U, V, l1)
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
	Fn4551(m, r, 8408976, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, _consts[154]))
	if D == E {
		goto b
	}
	goto q
a:
	m.StepsLeft = b
	return
c:
	f = e + 128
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
	O = Fn4509(m, d)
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
func Fn5203(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, H, c, k, I, J, l, K, n, L, o, N, p, g, O, q int32
	var r, d, P, s, t, h, i, u, v, Q, R, w, e, x, f, y int32
	var S, z, A, B, C, T, D, E, F, G, U int32
	j = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(H-16)))
	if c == j {
		goto f
	}
	n = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != n {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 8 {
		goto c
	}
	q = 2
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	d = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if c != d {
		goto h
	}
	z = r
i:
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if 0 <= A {
		goto j
	}
	B = 3
k:
	if uint32(A) <= 1073741823 {
		goto l
	}
	C = B
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = C
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto n
	}
o:
	l = 0
	m.StepsLeft = a - 1
	Fn4551(m, l, 8408976, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	I = *(*int32)(unsafe.Add(b, uint32(k)+16))
	J = *(*int32)(unsafe.Add(b, _consts[154]))
	if I == J {
		goto d
	}
	goto o
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2807(m, F, G, D, 0, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
g:
	o = 1
	m.StepsLeft = a - 1
	Fn2806(m, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	D = p
	E = j
	F = n
	G = p
	goto e
c:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	D = T + 16
	E = g
	F = 3
	G = 1
	goto e
h:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	w = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = base.B2i32(e == c)
	if e == c {
		f = x
		goto b
	}
	if e != 0 {
		w = e
		goto q
	}
	f = x
b:
	y = f
r:
	if y == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	z = S
	goto i
p:
	s = *(*int32)(unsafe.Add(b, uint32(d)+268))
	if s == 0 {
		goto s
	}
	t = s + 1
	h = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 0
	v = base.B2i32(i != u)
	if i == u {
		f = v
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+284))
	R = *(*int32)(unsafe.Add(b, uint32(Q+h)))
	if R != c {
		t = i
		h = h + 4
		goto t
	}
	f = v
	goto b
s:
	y = 0
	goto r
j:
	B = q
	goto k
l:
	C = q
	goto m
}
func Fn5207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, c, g, n, o, h, p, q, r, s, e, f int32
	var t, u, v, w, x, y, z, A, B, C int32
	_ = B
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	if n == o {
		goto a
	}
	goto g
e:
	m.StepsLeft = b - 1
	r = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	e = 0
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(t) <= uint32(f) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+284))
	v = *(*int32)(unsafe.Add(a, uint32(u+e)))
	m.StepsLeft = b - 1
	Fn5018(m, v, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+284))
	z = *(*int32)(unsafe.Add(a, uint32(y+e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	B = Fn4453(m, x, A, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = e + 4
	f = f + 1
	goto h
}
func Fn5208(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, g, l, n, h, o, p, q, r, e, f, s, t int32
	var u, d, v, w, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(s) <= uint32(e) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = *(*int32)(unsafe.Add(a, uint32(t+f)))
	d = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn2861(m, l1, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = e + 1
	f = f + 4
	goto f
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto h
}
func Fn5210(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, g, l, n, h, o, p, q, r, e, f, s, t int32
	var d, u, v, w int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(s) <= uint32(e) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+288))
	d = *(*int32)(unsafe.Add(a, uint32(t+f)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn2861(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = e + 1
	f = f + 8
	goto f
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto h
}
func Fn5217(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, k, p, G, H, q, I, J, r, c, K, h, L, i int32
	var N, s, j, O, l, d, t, u, v, w, n, x, y, z, o, A int32
	var B, P, f, e, g, Q, C, R int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if k == 0 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+320))
	if r == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		goto h
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		f = j
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	t = d - 5
	u = d - 4
i:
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
		goto i
	}
	z = w
	o = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P != 0 {
		z = B
		o = o + A
		goto j
	}
	f = B
b:
	e = f - c
k:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(R)
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
g:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto n
	}
o:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	m.StepsLeft = b
	return
n:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	if G == H {
		goto e
	}
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
h:
	e = 0
	goto k
l:
	base.MemoryCopy(m, C, c, e)
	goto m
}
func Fn5219(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[154]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn5225(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, l, n, g, o, h, c, p, q, d, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	if l == n {
		goto e
	}
	goto h
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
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
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5245(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, u, v, j, w, x, k, y, l, n, z, o, p int32
	var q, r, A, B, C, d, s, D, E, t, F, g, e, G, H, I int32
	var J, K, L int32
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if c == h {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto f
	}
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto g
	}
	o = 1
	p = 18
	q = n
	r = 9
h:
	m.StepsLeft = b - 1
	Fn2807(m, r, o, 0, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[154]))
	if u == v {
		goto b
	}
	goto j
a:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(f-12)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == s {
		g = d
		goto c
	}
	if d != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	t = Fn4428(m, s+84, E)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	g = F
c:
	e = g
n:
	if e == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&16 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	Fn2776(m, H, 8424327, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	k = 2
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	o = l
	p = l
	q = h
	r = 1
	goto h
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5246(m, e, J, c+8, f-32, K, l0 - -64)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&4 != 0 {
		g = d
		goto c
	}
	goto l
m:
	e = 0
	goto n
}
func Fn5270(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	j = *(*int32)(unsafe.Add(a, _consts[158]))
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
	z = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if z != g {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5060(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	D = Fn4453(m, B, C, c)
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
	Fn2805(m)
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
	Fn4551(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	if q == r {
		goto b
	}
	goto d
	goto d
}
func Fn5282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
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
e:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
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
	s = d - 5
	t = d - 4
k:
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
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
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
e:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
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
	s = d - 5
	t = d - 4
k:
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
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5284(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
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
e:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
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
	s = d - 5
	t = d - 4
k:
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
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5285(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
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
e:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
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
	s = d - 5
	t = d - 4
k:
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
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5294(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, p, d, g, q, r, h, s, t, u, e, f, i int32
	var v, w, x, y, j, z, k, A, B, C, D int32
	_, _ = A, C
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(p-16)))
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	t = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	e = 0
	f = 32
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	v = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if uint32(v) <= uint32(e) {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	x = Fn143(m, c, i, e, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	k = *(*int32)(unsafe.Add(b, uint32(z+f)))
	if k != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	C = Fn4465(m, j, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = e + 1
	f = f + 24
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, _consts[6]))
	if g != 0 {
		goto h
	}
i:
	h = 0
	m.StepsLeft = a - 1
	Fn4551(m, h, 8408976, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(g)+16))
	r = *(*int32)(unsafe.Add(b, _consts[154]))
	if q == r {
		goto b
	}
	goto i
g:
	m.StepsLeft = a - 1
	A = Fn4455(m, j, k, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5302(m *base.Module, l0 int32, l1 int32) {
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
	if j != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+304))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	switch e - 13 {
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
	Fn5078(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	if n == o {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
h:
	d = 1022
	goto b
g:
	d = 2097152
	goto b
}
func Fn5305(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, p, g, q, r, s, t, u, v, e, d int32
	var w, h, i, j, x, y int32
	_ = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 11 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+48))
	w = *(*int32)(unsafe.Add(a, uint32(e)+52))
	h = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if h&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&15 != 8 {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4341(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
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
b:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	if o == p {
		goto a
	}
	goto k
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	t = Fn4107(m, c, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 0 {
		goto a
	}
	goto f
g:
	j = i & 128
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	m.StepsLeft = b
	return
}
func Fn5314(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[154]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, y, z, W, X, g, h, Y, A, i, B, e, f, Z int32
	var C, aa, ab, D, j, E, k, F, G, l, c, ac, H, n, o, p int32
	var I, J, K, q, L, r, s, ad, N, t, u, v, O, P, Q, w int32
	var R, x, ae, af, S, ag, ah, ai, aj, ak, T int32
	_, _ = W, ah
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = V + 84
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto i
	}
	g = z
j:
	h = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h+(Y|g)<<2)))
	if A == -1 {
		goto c
	}
	i = A + h
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B == l1 {
		k = i
		goto d
	}
	e = i
	f = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(Z != g) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != aa {
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn6131(m, f+16, l1+16, C)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		k = e
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == -1 {
		goto c
	}
	j = D + h
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if E != l1 {
		e = j
		f = E
		goto k
	}
	k = j
d:
	F = k
l:
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(G)+192))
	if l1 == l {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c == ac {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if l1 == s {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if c != ad {
		goto a
	}
	N = 16
	t = 0
	if c == t {
		x = t
		goto f
	}
	u = l1 + N
	v = s + N
	O = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P == Q {
		goto p
	}
	x = P - Q
f:
	if x != 0 {
		goto a
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + S
	*(*int32)(unsafe.Add(a, uint32(d))) = af + S
	ag = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	ah = Fn2795(m, ag, 0, 8427971, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	T = 11252440
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return T
a:
	m.StepsLeft = b - 1
	aj = Fn2558(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto g
	}
	T = aj
	goto q
i:
	m.StepsLeft = b - 1
	W = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = X
	goto j
c:
	F = 0
	goto l
m:
	H = 16
	n = 0
	if c == n {
		r = n
		goto h
	}
	o = l1 + H
	p = l + H
	I = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J == K {
		goto s
	}
	r = J - K
h:
	if r == 0 {
		goto b
	}
	goto n
s:
	q = 1
	L = I - q
	if L != 0 {
		o = o + q
		p = p + q
		I = L
		goto r
	}
	r = n
	goto h
p:
	w = 1
	R = O - w
	if R != 0 {
		u = u + w
		v = v + w
		O = R
		goto o
	}
	x = t
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn5375(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn2533(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
c:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c-37))))
	if G&1 != 0 {
		goto f
	}
	n = c + -64
	J = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	i = Fn4431(m, J+1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4484(m, i, e, 117)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c-55))))
	if N != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = *(*int32)(unsafe.Add(b, _consts[159]))
	if f != d {
		goto i
	}
	x = d
j:
	m.StepsLeft = a - 1
	Fn5331(m, x, 8491329, 7, i, n)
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
	Fn2805(m)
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
	C = Fn78(m, c)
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
	H = Fn4449(m, e)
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
	w = 11255708
p:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	x = S
	goto j
l:
	p = *(*int32)(unsafe.Add(b, uint32(f)+268))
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
	Q = *(*int32)(unsafe.Add(b, uint32(f)+284))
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
	w = 11255704
	goto p
}
func Fn5379(m *base.Module, l0 int32, l1 int32) {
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
	f = o + -64
	m.StepsLeft = a - 1
	d = Fn5335(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	C = Fn2837(m, B, 8466404, c+16)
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
	Fn5378(m, f)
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
	F = Fn5335(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5380(m, f, F)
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
	V = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	W = Fn2795(m, V, 0, 8490915, c)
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
	r = o - 44
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == -1 {
		goto i
	}
	t = s
j:
	L = *(*int32)(unsafe.Add(b, _consts[161]))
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
	Fn5349(m, d, f)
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
func Fn5381(m *base.Module, l0 int32, l1 int32) {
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
	r = q + -64
	m.StepsLeft = b - 1
	c = Fn5335(m, r)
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
	s = q - 44
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto h
	}
	u = t
i:
	H = *(*int32)(unsafe.Add(a, _consts[161]))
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
	Fn2805(m)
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
	Fn5349(m, c, r)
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
func Fn5386(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5335(m, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto f
	}
	r = i - 44
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto g
	}
	t = s
h:
	G = *(*int32)(unsafe.Add(a, _consts[161]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(G+t*12+4)))
	if uint32(d) < uint32(j) {
		goto i
	}
	k = d
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = H & 4
	if u != 0 {
		goto k
	}
	g = d
	n = d*24 + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+n))))
	if L != 0 {
		h = g
		goto d
	}
	g = g + 1
	n = n + 24
	goto l
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn5349(m, c, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	t = F
	goto h
c:
	if e == 0 {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 12 {
		goto n
	}
	y = e
	o = w
o:
	if o == 10 {
		goto p
	}
	z = o
q:
	switch z - 7 {
	case 0:
		p = 3
		goto e
	case 1:
		goto r
	default:
	}
	p = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b
	return
i:
	k = j
	goto j
b:
	e = 0
	goto c
d:
	if uint32(j) <= uint32(h) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto s
	}
	e = v + h*24
	goto c
k:
	f = d
	l = d<<4 | 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == k {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+l))))
	if J != 0 {
		h = f
		goto d
	}
	f = f + 1
	l = l + 16
	goto t
s:
	e = v + h<<4
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	y = x
	o = N
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	z = P
	goto q
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i-40))))
	if Q&4 != 0 {
		goto u
	}
	A = 3
v:
	p = A
	goto e
u:
	A = 2
	goto v
}
func Fn5429(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, f, p, g, d, h, q, i, r, e, s int32
	var t, u int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn2837(m, l, 8522103, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 6 <= uint32(f) {
		goto d
	}
	g = k - 32
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g+u<<2))) = e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8405130, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto g
}
func Fn5446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, d, q, r, s, t, h, u, v, c, w, e, x, i, y int32
	var j, z, k, l, A, B, C, D, n, E, o, f int32
	m.StepsLeft = b - 1
	Fn5447(m, l0)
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
	Fn4337(m, l)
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
func Fn5447(m *base.Module, l0 int32) {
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
	if j != 0 {
		goto e
	}
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o&-2 != 2 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 0 {
		goto i
	}
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0+88)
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
e:
	m.StepsLeft = b - 1
	Fn4337(m, l0+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4337(m, l0+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5493(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, c, k, f, l, n, o, p, q, r, s, e, t int32
	var g, u int32
	_ = r
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if k == -1 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c-39))))
	if n&1 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8507004, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 16
	q = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	r = Fn2795(m, q, 0, 8559127, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5511(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, h, r, s, t, u, i, v, w, c, x int32
	var e, y, j, z, A, f, k, B, C, D, E, l int32
	m.StepsLeft = b - 1
	Fn5447(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn241(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	l = -1
d:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+252))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, f, c, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	m.StepsLeft = b - 1
	Fn5445(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto f
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, i, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j == 0 {
		goto d
	}
	if c != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn241(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if C != 0 {
		goto e
	}
	f = 0
f:
	m.StepsLeft = b
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if e != 0 {
		goto g
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 2 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+64))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if A == 0 {
		goto c
	}
	goto a
g:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n != 0 {
		goto a
	}
	goto c
e:
	f = -1
	goto f
}
func Fn5551(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, c, q, g, r, s, h, t, e, u, i, v, w, x, y int32
	var f, j, k, d, l, z, n, A int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c-4144)))
	h = c - 4120
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = t + 1
	e = c - 4104
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5548(m, c-4168)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if s&4096 == 0 {
		goto g
	}
	i = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if v != 46 {
		f = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if w == 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if x != 46 {
		f = i
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	f = base.B2i32(y == 0)
c:
	j = f
i:
	if j != 0 {
		goto f
	}
g:
	k = c - 4152
	d = *(*int32)(unsafe.Add(b, uint32(k)))
	if d != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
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
e:
	g = 0
	m.StepsLeft = a - 1
	Fn4551(m, g, 8499515, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	j = 1
	goto i
j:
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	n = z - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto k
l:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn5565(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, h, D, c, E, i, F, j, G, q, k, H, n, d, r int32
	var s, t, u, o, v, w, x, p, y, z, I, f, e, g, J, A int32
	var K, L, N, l, O, P int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(h-4144)))
	if D&3840 == 256 {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn5564(m, h-4168)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != -1 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	c = h - 4104
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G == 0 {
		f = j
		goto b
	}
	q = 3
	k = c + q
	if k&q == 0 {
		d = k
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H == 0 {
		f = k
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
a:
	r = d - 5
	s = d - 4
i:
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
		goto i
	}
	x = u
	p = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I != 0 {
		x = z
		p = p + y
		goto j
	}
	f = z
b:
	e = f - c
k:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	A = g + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+A))) = uint8(K)
	m.StepsLeft = b
	return
h:
	e = 0
	goto k
l:
	base.MemoryCopy(m, A, c, e)
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(h-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if O&64 == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, E, l, q, F, G, c, H, i, I, j, J, r, k int32
	var K, n, e, s, t, u, v, o, w, x, y, p, z, A, L, g int32
	var f, h, N, B, O int32
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l-4124)))
	if q != 0 {
		goto f
	}
	c = l - 4104
	if c&3 == 0 {
		e = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		goto g
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		g = j
		goto b
	}
	r = 3
	k = c + r
	if k&r == 0 {
		e = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K == 0 {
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
	s = e - 5
	t = e - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	o = t + u
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = o
		goto h
	}
	y = v
	p = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if L != 0 {
		y = A
		p = p + z
		goto i
	}
	g = A
b:
	f = g - c
j:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	B = h + 16
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(O)
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto d
	}
c:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l - 4104
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 16
	m.StepsLeft = b - 1
	F = Fn4528(m, 0, 8426969, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto d
g:
	f = 0
	goto j
k:
	base.MemoryCopy(m, B, c, f)
	goto l
}
func Fn5645(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, f, g, o, p, q, h, r, s, t int32
	var u, v, w, x, y, z, A, i int32
	_ = v
	j = m.G0
	c = j - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	l = Fn2837(m, k, 8466404, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = d - 4128
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if p < 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	r = Fn2388(m, f, 10, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	z = Fn2398(m, x, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4551(m, g, 8499515, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(b, uint32(d-4152)))
	*(*int32)(unsafe.Add(b, uint32(c))) = t + 16
	u = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	v = Fn2795(m, u, 0, 8433130, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = 2
	goto g
}
func Fn5646(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, n, o, p, q, f, r, s, t, g, e, u, h, i int32
	var j, v, w, x, k, y, z int32
	l = m.G0
	c = l - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	o = Fn2837(m, n, 8466404, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if q == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s < 0 {
		goto d
	}
	g = l0 + 16
	e = d - 4168
	m.StepsLeft = a - 1
	Fn5611(m, g, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	h = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h + 1
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i < j {
		goto f
	}
	if j <= 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d-4144))))
	if x&2 != 0 {
		goto a
	}
	k = d - 4088
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(k))) = y + 1
	m.StepsLeft = a - 1
	Fn5612(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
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
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8499515, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
d:
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = a - 1
	v = Fn5613(m, g, e, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != -1 {
		h = i
		goto e
	}
	goto a
	goto a
}
func Fn5687(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn2837(m, w, 8389030, c)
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
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if uint32(d) < uint32(k) {
		goto f
	}
	l = d
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = z & 4
	if s != 0 {
		goto h
	}
	h = d
	o = d*24 + 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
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
	goto i
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
c:
	if j == 0 {
		goto j
	}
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
	if u&65280 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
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
	if s != 0 {
		goto m
	}
	j = t + i*24
	goto c
h:
	g = d
	n = d<<4 | 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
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
	goto n
m:
	j = t + i<<4
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
	goto l
}
func Fn5715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, c, z, d, A, B, C, j, D, k, E, l, n int32
	var e, F, G, f, H, o, I, J, p, h, q, r, s, K, i, t int32
	var L, g, N, u int32
	var O int64
	_ = I
	if l1 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if w&1 == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	x = Fn2562(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.StepsLeft = b
	return x
g:
	c = l0 + -64
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (E|d)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto a
	}
	e = n + k
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == F {
		goto j
	}
k:
	l = e + 12
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return u
l:
	if f == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = p + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q&65280 == 0 {
		g = h
		goto f
	}
	if q&255 == 10 {
		goto n
	}
	i = h
o:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	g = i
f:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	u = l3
	goto e
b:
	goto l
a:
	f = 0
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(d) {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = C + d<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 0 {
		f = j
		goto b
	}
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G == 0 {
		f = e
		goto b
	}
	goto k
m:
	if l2 == 3 {
		u = 11252440
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[164]))
	o = 0
	m.StepsLeft = b - 1
	I = Fn2795(m, H, o, 8496615, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if K == 0 {
		g = s
		goto f
	}
	i = s
	goto o
}
func Fn5723(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, l, n, o, p, e, f, b, q, i, g, r, j, s, t int32
	var h, u int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	n = Fn2837(m, l, 8389030, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-40)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	b = Fn4587(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if j&65280 != 0 {
		goto d
	}
	h = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u + 1
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto g
}
func Fn5771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, p, q, r, j, s, t, u, v, w, x, d, g, e, k int32
	var y, l, z, h, A, i, n, B, o, C int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn2535(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	j = f - 16
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn5768(m, j, t)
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
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4479(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
f:
	k = d + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y != 0 {
		goto g
	}
	o = e
h:
	d = d + (v<<1&8 ^ 24)
	g = g - 1
	e = o
	goto e
g:
	l = 4
	z = *(*int32)(unsafe.Add(a, uint32(d+l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(f-12)))
	i = A + e<<(uint(l)%32)
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if n&65280 != 0 {
		goto i
	}
j:
	o = e + 1
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	goto j
}
func Fn5860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, d, v, w, x, h, y, z, A, i, B int32
	var C, j, f, k, D, l, n, E, o, g, F, G, H, I, p, e int32
	var J int32
	q = m.G0
	c = q - 32
	m.G0 = c
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 27
	m.StepsLeft = b - 1
	t = Fn2837(m, s, 8515522, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 6 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 10 {
		goto h
	}
	o = d
	g = l
i:
	switch g {
	case 0:
		p = 8464064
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
	I = Fn2802(m, g)
	a = m.M
	b = m.StepsLeft
	e = I
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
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
	B = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	j = i
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f == 0 {
		goto b
	}
	k = 0
	m.StepsLeft = b - 1
	Fn5328(m, l1, f, k, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = f
	goto m
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	i = A
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	h = Fn5861(m, w, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h != 0 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	g = E
	goto i
d:
	e = p
	goto c
k:
	p = 8477836
	goto d
j:
	e = 8481809
	goto c
l:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = H + 16
	goto c
}
func Fn5862(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, t, g, h, u, i, f, v, w, x int32
	var y, j, e, z, A, B, k, C, D, E, l, F, G, n, H int32
	o = m.G0
	c = o - 32
	m.G0 = c
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 27
	m.StepsLeft = b - 1
	r = Fn2837(m, q, 8515522, c+16)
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
	switch t - 6 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 10 {
		goto h
	}
	i = d
	f = g
i:
	switch f {
	case 0:
		j = 8464064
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
	y = Fn2802(m, f)
	a = m.M
	b = m.StepsLeft
	e = y
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458630, c)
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
	F = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	n = 1
	m.StepsLeft = b - 1
	Fn5329(m, l1, l, n, n)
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
	l = E
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	k = Fn5861(m, A, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	f = u
	goto i
d:
	e = j
	goto c
k:
	j = 8477836
	goto d
j:
	e = 8481809
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = x + 16
	goto c
}
func Fn5929(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, N, O, P, f, g, h, i, ax, ay, Q, R, j, az, k, S int32
	var T, l, n, o, p, aA, aB, U, V, q, aC, r, W, X, s, t int32
	var u, v, aD, aE, Y, Z, w, aF, aa, ab, ac, x, y, z, A, aG int32
	var aH, ad, ae, B, aI, af, ag, C, D, E, F, aJ, aK, ah, ai, G int32
	var H, e, I, aj, ak, al, aL, am, an, ao, ap, aq, J, ar, as, at int32
	var au, aM, av, K, L, aw, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if N == 2 {
		goto i
	}
	k = N
j:
	if k == 3 {
		goto k
	}
	r = k
l:
	if r == 4 {
		goto m
	}
	aa = r
n:
	if aa != 6 {
		goto b
	}
	ab = l0 + 16
	ac = 8435700
	if ab == ac {
		goto o
	}
	x = ab
	y = ac
	z = 6
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto q
	}
	A = 1
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+uint32(_consts[131]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(aG)+uint32(_consts[131]))))
	if ad == ae {
		x = x + A
		y = y + A
		z = z - A
		goto p
	}
	B = ad - ae
c:
	if B == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aI != 6 {
		goto b
	}
	af = l0 + 16
	ag = 8398429
	if af == ag {
		goto s
	}
	C = af
	D = ag
	E = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto u
	}
	F = 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+uint32(_consts[131]))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+uint32(_consts[131]))))
	if ah == ai {
		C = C + F
		D = D + F
		E = E - F
		goto t
	}
	G = ah - ai
d:
	if G == 0 {
		c = d
		goto a
	}
b:
	H = l0 + 16
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = H + 1
	I = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	aj = I & 255
	if base.B2i32(aj == 32)|base.B2i32(4294967290 < uint32(I-14)) != 0 {
		H = e
		goto v
	}
	ak = 1
	switch aj - 43 {
	case 0:
		al = ak
		goto e
	default:
	case 2:
		goto w
	}
	am = e - 1
	an = I
	ao = ak
x:
	ap = 0
	aq = an - 48
	if uint32(aq) <= 9 {
		goto y
	}
	K = ap
z:
	if ao != 0 {
		goto A
	}
	L = K
B:
	if 2 < uint32(L&255) {
		goto C
	}
	aw = L
D:
	c = aw
a:
	m.StepsLeft = a
	return c & 255
i:
	O = l0 + 16
	P = 8456007
	if O == P {
		goto E
	}
	f = O
	g = P
	h = 2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto G
	}
	i = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[131]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[131]))))
	if Q == R {
		f = f + i
		g = g + i
		h = h - i
		goto F
	}
	j = Q - R
f:
	if j == 0 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = az
	goto j
E:
	j = 0
	goto f
G:
	j = 0
	goto f
k:
	S = l0 + 16
	T = 8421599
	if S == T {
		goto H
	}
	l = S
	n = T
	o = 3
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto J
	}
	p = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[131]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[131]))))
	if U == V {
		l = l + p
		n = n + p
		o = o - p
		goto I
	}
	q = U - V
g:
	if q == 0 {
		c = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = aC
	goto l
H:
	q = 0
	goto g
J:
	q = 0
	goto g
m:
	W = l0 + 16
	X = 8477836
	if W == X {
		goto K
	}
	s = W
	t = X
	u = 4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto M
	}
	v = 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[131]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[131]))))
	if Y == Z {
		s = s + v
		t = t + v
		u = u - v
		goto L
	}
	w = Y - Z
h:
	if w == 0 {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aa = aF
	goto n
K:
	w = 0
	goto h
M:
	w = 0
	goto h
o:
	B = 0
	goto c
q:
	B = 0
	goto c
r:
	c = 2
	goto a
s:
	G = 0
	goto d
u:
	G = 0
	goto d
e:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	am = e
	an = aL
	ao = al
	goto x
w:
	al = 0
	goto e
y:
	J = am + 1
	ar = aq
	as = ap
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 10
	au = as*at - ar
	aM = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	av = aM - 48
	if uint32(av) < uint32(at) {
		J = J + 1
		ar = av
		as = au
		goto N
	}
	K = au
	goto z
A:
	L = 0 - K
	goto B
C:
	aw = 1
	goto D
}
func Fn6021(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, s, t, u, e, l, c, f, g, n int32
	var o, v, h, p, q, r int64
	i = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = v + base.I64_extend_i32_s(j-k)
	if base.B2i32(base.B2i32(o == 0) == i)&base.B2i32(o <= h) == i {
		goto b
	}
	e = j
	l = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h + base.I64_extend_i32_s(l-e)
	m.StepsLeft = b
	return -1
d:
	p = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if q == 0 {
		g = f
		goto a
	}
	r = q - p
	if base.I64_extend_i32_s(f-c) <= r {
		g = f
		goto a
	}
	g = c + base.I32_wrap_i64(r)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = p + base.I64_extend_i32_s(n-c)
	if uint32(c) <= uint32(n) {
		goto e
	}
f:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	d = Fn6094(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if 0 <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = t
	l = u
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(d)
	goto f
}
func Fn6031(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var z, e, b, aZ, k, l, A, Y, n, Z, B, f, C, D, aa, ab int32
	var ac, E, ad, c, a0, ae, h, i, F, G, af, ag, ah, H, ai, aj int32
	var I, J, K, L, a1, ak, al, a2, o, p, q, r, a3, am, an, a4 int32
	var d, ao, ap, aq, s, ar, a5, t, N, as, a6, u, O, at, a7, v int32
	var au, g, av, aw, P, ax, Q, ay, az, w, a8, R, aA, aB, aC, aD int32
	var aE, x, a9, aF, aG, ba, aH, S int32
	var aI, y, T, aJ, aK, U, aL, bb, bc, bd, aM, aN, aO, be, aP, aQ int64
	var aR, aS, V, aT, W, aU, aV, X, aW, aX, bf, bg, bh, bi, bj, bk int64
	var aY int64
	z = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	aI = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 12 <= uint32(l) {
		goto f
	}
	B = l
	y = aI
g:
	f = k + 12
	if uint64(y-2) <= 136 {
		goto h
	}
	T = y - 100
	aJ = 400
	aK = base.I64_div_s(T, aJ)
	U = T - aK*aJ
	ad = base.I32_wrap_i64(U)
	if U < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	F = z
	G = 1
l:
	if f != 0 {
		H = G
		ai = F
		aj = z
		goto a
	}
	I = G
	J = F
	K = z
b:
	aL = T*31536000 + base.I64_extend_i32_s(K+(J*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aK))*97)-I)*86400 + 946771200
m:
	L = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[165])))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 != 0 {
		goto n
	}
	ak = L
o:
	if 1 < B {
		goto p
	}
	al = L
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	q = e + -52
	r = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if q != 0 {
		goto v
	}
w:
	if r != 0 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != a4 {
		goto z
	}
	aM = 0
A:
	if 0 <= an {
		goto B
	}
	aN = 0
C:
	aO = bd + (aL + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a2-1)*86400 + bb*3600 + bc*60) - (aN + base.I64_extend_i32_s(am))
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if r != 0 {
		goto J
	}
K:
	be = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aP = aO + be
	d = e + -48
	ao = 0
	ap = -1
	if uint64(aP-67908586878892801) < 18310926899920143615 {
		S = ap
		goto c
	}
	aQ = aP - 951868800
	aR = 86400
	aS = base.I64_div_s(aQ, aR)
	V = aQ - aS*aR
	aT = 63
	W = V>>(uint(aT)%64) + aS
	aU = 146097
	aV = base.I64_div_s(W, aU)
	X = W - aV*aU
	aq = base.I32_wrap_i64(X)
	if X < 0 {
		goto L
	}
	s = aq
M:
	ar = 36524
	a5 = base.I32_div_u_s(s, ar)
	if uint32(s-146096) < uint32(ar) {
		goto N
	}
	t = a5
O:
	N = t*-36524 + s
	as = 1461
	a6 = base.I32_div_s(N, as)
	if uint32(N-36525) < uint32(as) {
		goto P
	}
	u = a6
Q:
	O = u*-1461 + N
	at = 365
	a7 = base.I32_div_s(O, at)
	if uint32(O-1460) < uint32(at) {
		goto R
	}
	v = a7
S:
	au = 31
	g = v*-365 + O
	if au <= g {
		goto T
	}
	az = g
	w = ao
U:
	a8 = base.B2i32(9 < uint32(w))
	aW = (X>>(uint(aT)%64)+aV)*400 + base.I64_extend_i32_s(u<<2+t*100+v) + base.I64_extend_i32_u(a8)
	if uint64(aW-2147483548) < 18446744069414584320 {
		S = ap
		goto c
	}
	R = 0
	aA = 306
	if g < aA {
		goto V
	}
	aB = g - aA
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	aX = base.I64_rem_s(W+3, int64(7))
	aC = base.I32_wrap_i64(aX)
	if aX < 0 {
		goto X
	}
	aD = aC
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az + 1
	aE = base.I32_wrap_i64(V)
	if V < 0 {
		goto Z
	}
	x = aE
aa:
	a9 = base.I32_div_u_s(x, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aW) + 100
	aF = 60
	aG = base.I32_div_u_s(x, aF)
	ba = base.I32_rem_u_s(aG, aF)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	if 9 < uint32(w) {
		goto ab
	}
	aH = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + w
	*(*int32)(unsafe.Add(a, uint32(d))) = x - aG*60
	S = 0
c:
	if 0 <= S {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 61
	aY = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return aY
f:
	A = 12
	Y = base.I32_div_s(l, A)
	n = l - Y*A
	if n < 0 {
		goto af
	}
	Z = n
ag:
	B = Z
	y = base.I64_extend_i32_s(Y+n>>31) + aI
	goto g
af:
	Z = n + A
	goto ag
h:
	C = base.I32_wrap_i64(y)
	D = (C - 68) >> 2
	if C&3 == 0 {
		goto ah
	}
	if f == 0 {
		E = D
		goto d
	}
	ab = D
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	E = ab
d:
	aL = base.I64_extend_i32_s(C*31536000 + E*86400 + 2087447296)
	goto m
ah:
	aa = D - 1
	if f == 0 {
		E = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = H
	J = ai
	K = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		I = ah
		J = h
		K = af
		goto b
	}
	H = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a0 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a0
	i = ae
e:
	if i != 0 {
		goto aj
	}
	F = h
	G = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = L + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 10415750
	goto y
z:
	aM = base.I64_extend_i32_s(a3 - am)
	goto A
B:
	aN = aM
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = 10415750
	goto K
L:
	s = aq + 146097
	goto M
N:
	t = 3
	goto O
P:
	u = 24
	goto Q
R:
	v = 3
	goto S
T:
	av = g
	aw = au
	P = ao
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	ax = P + 1
	Q = av - aw
	ay = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[166]))))
	if ay <= Q {
		av = Q
		aw = ay
		P = ax
		goto an
	}
	az = Q
	w = ax
	goto U
V:
	aB = g + base.B2i32(v == R)&(base.B2i32(t == R)|base.B2i32(u != R)) + 59
	goto W
X:
	aD = aC + 7
	goto Y
Z:
	x = aE + 86400
	goto aa
ab:
	aH = -10
	goto ac
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	aY = aO
	goto ae
}
func Fn6032(m *base.Module, l0 int32) int32 {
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
func Fn6063(m *base.Module, l0 float64) float64 {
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
	if uint32(k) <= 1072243195 {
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
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			C = Fn6061(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch C&3 - 1 {
			case 0:
				e = base.F64_mul(a, a)
				v = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(v, float64(0.16666666666666632)))))
			case 1:
				w = float64(1)
				d = base.F64_mul(a, a)
				x = base.F64_mul(d, float64(0.5))
				y = base.F64_sub(w, x)
				z = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(y, base.F64_add(base.F64_sub(base.F64_sub(w, y), x), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(z, z), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 2:
				f = base.F64_mul(a, a)
				A = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(A, float64(0.16666666666666632))))
			default:
				r = float64(1)
				c = base.F64_mul(a, a)
				s = base.F64_mul(c, float64(0.5))
				t = base.F64_sub(r, s)
				u = base.F64_mul(c, c)
				g = base.F64_add(t, base.F64_add(base.F64_sub(base.F64_sub(r, t), s), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn6072(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, d, q, r, n, s, t, u, v, g, w, E, e, x, y, o int32
	var F, G, z, H, A int32
	var b, p, B, h, f, C, I, J, K, L, i, j, N, O, k, l int64
	D = m.G0
	d = D - 32
	m.G0 = d
	q = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	r = 32767
	n = q & r
	if n == r {
		k = l1
		l = l2
		goto b
	}
	if n == 0 {
		goto d
	}
	A = 16382
	*(*int32)(unsafe.Add(a, uint32(l3))) = n - A
	k = l1
	l = l2&281474976710655 | base.I64_extend_i32_u(q&32768|A)<<48
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = d + 32
	m.StepsLeft = c
	return
d:
	b = 0
	p = l2 & 9223372036854775807
	B = 9223090561878065152
	if p == B {
		goto e
	}
	s = base.B2i32(uint64(B) < uint64(p))
f:
	if s != 0 {
		v = 1
		goto g
	}
	if l1|b|(p|0) == 0 {
		goto h
	}
	if 0 <= l2&b {
		goto i
	}
	if l2 == b {
		goto j
	}
	u = base.B2i32(b < l2)
k:
	if u != 0 {
		goto l
	}
	v = base.B2i32(l1^b|(l2^b) != 0)
g:
	g = v
a:
	if g == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn6168(m, d, l1, l2, 0, 4645181540655955968)
	a = m.M
	c = m.StepsLeft
	w = d + 16
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	f = *(*int64)(unsafe.Add(a, uint32(d)+8))
	E = m.G0
	e = E - 32
	m.G0 = e
	x = base.I32_wrap_i64(int64(uint64(f) >> 48))
	y = 32767
	o = x & y
	if o == y {
		i = h
		j = f
		goto c
	}
	if o == 0 {
		goto n
	}
	z = 16382
	*(*int32)(unsafe.Add(a, uint32(l3))) = o - z
	i = h
	j = f&281474976710655 | base.I64_extend_i32_u(x&32768|z)<<48
c:
	*(*int64)(unsafe.Add(a, uint32(w))) = i
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = j
	m.G0 = e + 32
	N = *(*int64)(unsafe.Add(a, uint32(d)+24))
	O = *(*int64)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H - 120
	k = O
	l = N
	goto b
e:
	s = base.B2i32(l1 != b)
	goto f
h:
	g = 0
	goto a
i:
	if l2 == b {
		goto o
	}
	t = base.B2i32(l2 < b)
p:
	if t != 0 {
		goto q
	}
	g = base.B2i32(l1^b|(l2^b) != 0)
	goto a
o:
	t = base.B2i32(uint64(l1) < uint64(b))
	goto p
q:
	g = -1
	goto a
j:
	u = base.B2i32(uint64(b) < uint64(l1))
	goto k
l:
	g = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = l1
	l = l2
	goto b
n:
	C = 0
	m.StepsLeft = c - 1
	F = Fn6161(m, h, f, C, C)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		m.StepsLeft = c - 1
		Fn6168(m, e, h, f, 0, 4645181540655955968)
		a = m.M
		c = m.StepsLeft
		I = *(*int64)(unsafe.Add(a, uint32(e)))
		J = *(*int64)(unsafe.Add(a, uint32(e)+8))
		m.StepsLeft = c - 1
		Fn6072(m, e+16, I, J, l3)
		a = m.M
		c = m.StepsLeft
		K = *(*int64)(unsafe.Add(a, uint32(e)+24))
		L = *(*int64)(unsafe.Add(a, uint32(e)+16))
		G = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = G - 120
		i = L
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = h
	j = f
	goto c
}
func Fn6082(m *base.Module, l0 float64) float64 {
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
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			y = Fn6061(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch y&3 - 1 {
			case 0:
				o = float64(1)
				b = base.F64_mul(a, a)
				p = base.F64_mul(b, float64(0.5))
				q = base.F64_sub(o, p)
				r = base.F64_mul(b, b)
				g = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 1:
				f = base.F64_mul(a, a)
				s = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(s, float64(0.16666666666666632)))))
			case 2:
				t = float64(1)
				c = base.F64_mul(a, a)
				u = base.F64_mul(c, float64(0.5))
				v = base.F64_sub(t, u)
				w = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(v, base.F64_add(base.F64_sub(base.F64_sub(t, v), u), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(w, w), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			default:
				e = base.F64_mul(a, a)
				n = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(n, float64(0.16666666666666632))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, r, n, s, o, f, t, u, v, p, w, c, x int32
	var q, g, y, z, A, B, h, d, i, C int32
	_ = u
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = k - 1 | k
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = e + r
	n = 0
e:
	if n != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	o = s
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(o-f) < uint32(l1) {
		goto g
	}
	p = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if base.B2i32(l1 == p)|base.B2i32(w < p) != 0 {
		h = l0
		d = l1
		i = f
		goto b
	}
	c = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+l1)-1))))
	if x == 10 {
		goto i
	}
	q = c - 1
	if l1+q != 0 {
		c = q
		goto h
	}
	h = l0
	d = l1
	i = f
b:
	if d != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + d
a:
	m.StepsLeft = b
	return
c:
	o = j
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l | 32
	n = -1
	goto e
g:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return
	}
l:
	m.StepsLeft = b
	return
i:
	g = l1 + c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto l
	}
	if uint32(z) < uint32(g) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	h = l0 + g
	d = 0 - c
	i = B
	goto b
j:
	base.MemoryCopy(m, i, h, d)
	goto k
}
func Fn6139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, c, o, T, e, z, A, U, g, B, h, C, D, i, E, d int32
	var p, F, q, G, H, I, r, s, J, t, K, j, L, f, k, u int32
	var v, N, V, O, P, Q, w, x, W, y, R, l int32
	var n int64
	S = m.G0
	c = S - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o != 0 {
		goto f
	}
g:
	e = base.I32_extend8_s(o)
	z = e & 255
	if z != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	U = Fn6144(m, l0)
	b = m.M
	a = m.StepsLeft
	k = U + l0
c:
	l = k
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return l - l0
i:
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
f:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if T != 0 {
		goto i
	}
	goto g
a:
	k = f
	goto c
b:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	F = -2139062144
	if (16843008-p|p)&F != F {
		t = d
		goto e
	}
	q = d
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
	K = t - 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		f = j
		goto a
	}
	if L != e&255 {
		K = j
		goto m
	}
	f = j
	goto a
n:
	g = l0 + 1
	if g&3 == 0 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(B == 0)|base.B2i32(B == e&255) != 0 {
		f = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(C == 0)|base.B2i32(C == e&255) != 0 {
		f = h
		goto a
	}
	D = 3
	i = l0 + D
	if i&D == 0 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(E == 0)|base.B2i32(E == e&255) != 0 {
		f = i
		goto a
	}
	d = l0 + 4
	goto b
h:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto r
	}
	if A != e&255 {
		goto n
	}
	k = l0
	goto c
r:
	k = l0
	goto c
o:
	d = g
	goto b
p:
	d = h
	goto b
q:
	d = i
	goto b
}
func Fn6144(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var v, e, w, f, x, k, g, y, h, b, l, n, o, p, i, q int32
	var r, s, j, t, u, z, d int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if v == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if w == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if x == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if y == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	b = h
a:
	l = b - 5
	n = b - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto d
	}
	s = p
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if z != 0 {
		s = u
		j = j + t
		goto e
	}
	d = u
b:
	m.StepsLeft = a
	return d - l0
c:
	m.StepsLeft = a
	return 0
}
func Fn6151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, c, e, u, f, g, n, v, o, p, q, h, i, w, j, r int32
	var k, l, s, x int32
	var d int64
	t = m.G0
	c = t - 32
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if e == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if u != 0 {
		goto c
	}
	l = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = l + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if x == e {
		l = s
		goto d
	}
	m.StepsLeft = a
	return s - 1
b:
	m.StepsLeft = a
	return 0
c:
	f = l1 + 1
	g = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = c + int32(uint32(g)>>3)&28
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	o = 1
	*(*int32)(unsafe.Add(b, uint32(n))) = int32(int64(v) | int64(o<<(uint(g)%32)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if p != 0 {
		f = f + o
		g = p
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		k = l0
		goto a
	}
	h = l0
	i = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(i)>>3)&28)))
	if int32(uint32(w)>>(uint(i)%32))&1 == 0 {
		k = h
		goto a
	}
	j = h + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r != 0 {
		h = j
		i = r
		goto f
	}
	k = j
a:
	m.StepsLeft = a
	return k - l0
}
func Fn6161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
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
	if l0|l2|(b|c) == 0 {
		goto f
	}
	if 0 <= l1&l3 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	h = base.B2i32(l3 < l1)
i:
	if h != 0 {
		goto j
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	return 0
g:
	if l1 == l3 {
		goto k
	}
	g = base.B2i32(l1 < l3)
l:
	if g != 0 {
		goto m
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
k:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto l
m:
	return -1
h:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto i
j:
	return -1
}
func Fn6165(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var n, h, a, i, o, p, q, j, k, r, s, d, e, f int64
	var t, b, l, g int32
	n = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	h = base.I64_reinterpret_f64(l1)
	a = h & 4503599627370495
	i = int64(uint64(h)>>52) & 2047
	if base.B2i32(i == n) == 0 {
		if i != 2047 {
			d = i + 15360
			e = int64(uint64(a) >> 4)
			f = a << 60
		} else {
			d = 32767
			e = int64(uint64(a) >> 4)
			f = a << 60
		}
	} else {
		if a == 0 {
			o = 0
			d = o
			e = n
			f = o
		} else {
			p = 0
			l = base.I32_wrap_i64(base.I64_clz(a))
			g = l + 49
			if g&64 != 0 {
				j = 0
				k = a << (uint(base.I64_extend_i32_u(l+-15)) % 64)
			} else {
				if g == 0 {
					j = a
					k = p
				} else {
					q = base.I64_extend_i32_u(g)
					j = a << (uint(q) % 64)
					k = p<<(uint(q)%64) | int64(uint64(a)>>(uint(base.I64_extend_i32_u(64-g))%64))
				}
			}
			*(*int64)(unsafe.Add(c, uint32(b))) = j
			*(*int64)(unsafe.Add(c, uint32(b)+8)) = k
			r = *(*int64)(unsafe.Add(c, uint32(b)+8))
			s = *(*int64)(unsafe.Add(c, uint32(b)))
			d = base.I64_extend_i32_u(15372 - l)
			e = r ^ 281474976710656
			f = s
		}
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = h&int64(-9223372036854775807-1) | d<<48 | e
	m.G0 = b + 16
	return
}
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, e, w, f, g, x, y, c, z, A, B, C, h, i, j int32
	var k, l, n, o, D, p, q, E, F, r, G, s, t, H, I, u int32
	d = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != d {
		goto c
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[6]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn2807(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	q = 0
	m.StepsLeft = a - 1
	E = Fn2388(m, p, 14, q, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	s = 2
	if l2 != 0 {
		goto l
	}
	t = 1
m:
	m.StepsLeft = a - 1
	H = Fn2388(m, p, 14, t, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn2806(m, e, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	y = *(*int32)(unsafe.Add(b, _consts[42]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[43]))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2809(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	r = 0
	m.StepsLeft = a - 1
	Fn5906(m, r, 2, 8568248, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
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
func Fn6222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3447(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = 11252440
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
	Fn4336(m, z)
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
func Fn6256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, t, H, u, I, v, d, c, J, j, e, K, w, x, k, l int32
	var y, z, L, N, A, f, B, g, C, O, h, D, P, Q, R, S int32
	var n, E, T, o, p, q, r, s, U, F, V, G, W, X, Y, Z int32
	var aa, ab int32
	_ = W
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
	Fn2807(m, p, o, r, s, q)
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
	W = Fn2846(m, l1, G)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(D)))
	m.StepsLeft = a - 1
	aa = Fn490(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y-8))) = aa
	m.StepsLeft = a
	return
e:
	u = 1
	m.StepsLeft = a - 1
	Fn2806(m, u, u)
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
		goto l
	}
	A = e
m:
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
		goto m
	}
	g = B
b:
	C = g
n:
	if C == 0 {
		goto o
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
	Fn702(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
o:
	S = *(*int32)(unsafe.Add(b, uint32(l3)))
	n = S
	goto g
l:
	w = *(*int32)(unsafe.Add(b, uint32(e)+268))
	if w == 0 {
		goto p
	}
	x = w + 1
	k = 0
q:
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
	L = *(*int32)(unsafe.Add(b, uint32(e)+284))
	N = *(*int32)(unsafe.Add(b, uint32(L+k)))
	if N != c {
		x = l
		k = k + 4
		goto q
	}
	g = z
	goto b
p:
	C = 0
	goto n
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
}
