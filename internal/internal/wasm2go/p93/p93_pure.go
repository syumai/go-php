package p93

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p87"
	"unsafe"
)

func Fn135(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = 8473262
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
	Fn4501(m, k, 8792023, c)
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
	d = 8447944
	goto a
f:
	d = 8707302
	goto a
g:
	d = 8589963
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn178(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn690(m, c, v)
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
	Fn673(m, f, d, 0, g, e)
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
	Fn177(m, l1, l0+16, s, i, j)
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
	Fn672(m, n, 2)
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
func Fn301(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn449(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, f, h, 0, g, e)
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
	Fn4499(m, 8192, 8730351, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if F != 0 {
		goto e
	}
	v = 13689600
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
	Fn672(m, 0, p)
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
	t = Fn3245(m, A)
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
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn510(m, e, k, e, n, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn510(m, 0, q, 2, s, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u != 0 {
		goto a
	}
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+104))
	m.StepsLeft = b - 1
	Fn510(m, w, x, 6, z, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn558(m *base.Module, l0 int32) {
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
	n = Fn18532(m, e)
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
	Fn4966(m, d)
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
	Fn4966(m, i)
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn662(m *base.Module, l0 int32) {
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
	c = Fn4988(m)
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
	s = Fn5024(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	e = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int32)(unsafe.Add(a, _consts[7])) = g
	v = 13595992
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if w == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn5019(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = h
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = n
	i = h + n<<2
g:
	*(*int32)(unsafe.Add(a, _consts[10])) = i + 4
	*(*int32)(unsafe.Add(a, _consts[6])) = o + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	o = d
	i = u
	goto g
c:
	k = f
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn5020(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto f
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ah = Fn706(m, l0, h, c+28, 0)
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
	n = *(*int32)(unsafe.Add(a, _consts[11]))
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
	o = Fn3224(m, n)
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
	r = *(*int32)(unsafe.Add(a, _consts[11]))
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
	s = Fn3224(m, r)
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
	Fn4501(m, 16, 8919598, c)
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
	D = 8578421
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
	I = 8578421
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
func Fn875(m *base.Module, l0 int32) int32 {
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
	r = Fn4540(m)
	e = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(e, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(e, uint32(i))) = r
	s = *(*int32)(unsafe.Add(e, _consts[12]))
	z = *(*int32)(unsafe.Add(e, _consts[13]))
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
	A = Fn4572(m, 13689448, l0, i)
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
	Fn878(m, r, C)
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
	n = 13712816
	o = c
	p = w
	goto b
k:
	v = 1
	if c == 0 {
		l = b
		n = 13712784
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
		n = 13712800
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
func Fn893(m *base.Module, l0 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if o != 0 {
		goto e
	}
	k = 300
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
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
	t = *(*int32)(unsafe.Add(a, _consts[16]))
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
	w = 13597360
	y = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, _consts[17])) = y + base.I64_extend_i32_u(c)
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
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	if base.I64_extend_i32_u(l) < x {
		i = 0
		goto a
	}
	goto h
j:
	m.StepsLeft = b
	return 0
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn18571(m, q, F, r)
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
	G = Fn18572(m, k, c, s)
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
	C = Fn893(m, l0)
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
	i = Fn18571(m, u, H, v)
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
	I = Fn18572(m, k, i, w)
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
func Fn953(m *base.Module, l0 int64, l1 int32) int32 {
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
	d = Fn985(m)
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
	C = 8786453
m:
	m.StepsLeft = b - 1
	ad = Fn5023(m, C)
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
	K = Fn945(m, l1, l0, 0)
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
	O = Fn945(m, l1, l0, f)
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
func Fn1045(m *base.Module, l0 int32, l1 int32) int64 {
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
	e = Fn5022(m, 1, d)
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
	f = 9443760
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
	Fn4966(m, e)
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
	i = Fn18585(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn18585(m, h)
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
	v = int32(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[18]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[18]))))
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
	c = *(*int32)(unsafe.Add(b, _consts[19]))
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
	Fn673(m, o, n, q, r, p)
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
	D = Fn1071(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1171(m, d, e, 1)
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
	Fn672(m, t, t)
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
	N = *(*int32)(unsafe.Add(b, _consts[19]))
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
func Fn1177(m *base.Module, l0 int32, l1 int32) {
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
	Fn959(m, j, C)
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
	Fn1138(m, l)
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
	Fn961(m, c, v)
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
	s = Fn5023(m, r)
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
	Fn960(m, c, y)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1192(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn697(m, d, c+12, k)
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
	Fn673(m, n, o, p, p, l)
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
	q = Fn1071(m, f)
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
	Fn672(m, i, i)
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
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn683(m, z, 1, 8583777, c)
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
	Fn1138(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1197(m *base.Module, l0 int32, l1 int32) {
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
	A = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	B = Fn719(m, l1, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	E = Fn1198(m, D-24, r, c+12)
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
	Fn18325(m, 0, 2, 8515931, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4966(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4682(m, l1)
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
	Fn673(m, g, i, 0, j, h)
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
	Fn672(m, l, l)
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
	y = Fn18585(m, e+q)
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
	o = Fn690(m, d, n)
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
func Fn1205(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn18585(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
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
	q = Fn1150(m, u)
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
	c = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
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
func Fn1244(m *base.Module, l0 int32, l1 int32) {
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
	Fn1245(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4579(m, l1, 8430246, 5, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1245(m, l, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4579(m, l1, 8437804, 7, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1245(m, r, s, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4579(m, l1, 8713483, 3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1246(m, w, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4579(m, l1, 8602400, 8, c)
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
	B = Fn4579(m, l1, 8499833, 11, c)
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
	E = Fn4579(m, l1, 8650110, 18, c)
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
	H = Fn4579(m, l1, 8650142, 16, c)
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
func Fn1276(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1416(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn690(m, c, h)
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
	Fn673(m, j, l, 0, n, k)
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
	s = Fn1402(m, base.I32_extend8_s(p))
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
	Fn680(m, 1, 8531136, 0)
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
	Fn672(m, 0, f)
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
	o = 8777243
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
	Fn680(m, 1, 8932416, 0)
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
func Fn1534(m *base.Module, l0 int32, l1 int32) {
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
	p = 9616160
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
		Fn1536(m, l1, F)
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
			Fn1536(m, l1, p+e)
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
		Fn1536(m, l1, K)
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
			Fn1536(m, l1, t+f)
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
func Fn1596(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn690(m, c, j)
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
	o = Fn690(m, e, n)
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
	r = Fn1595(m, d+16, D, p, q)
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
	Fn673(m, v, x, 0, y, w)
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
	Fn672(m, i, 2)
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
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn703(m, c, 1)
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
	Fn678(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c
g:
	m.StepsLeft = b - 1
	Fn4682(m, j)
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
	Fn1635(m, l0, f, x)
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
	Fn678(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto c
}
func Fn1640(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn690(m, g, k)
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
	Fn673(m, p, n, 0, q, o)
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
	c = Fn5014(m, r&-8+24)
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
	Fn672(m, i, i)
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
func Fn1673(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn690(m, e, n)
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
	r = Fn690(m, c, q)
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
	G = Fn1561(m, p+u, s+u, f, v, l1)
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
	Fn673(m, h, g, 0, j, i)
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
	Fn672(m, 2, -1)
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
	Fn18820(m, 8919464)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1806(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn4568(m, e)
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
	Fn673(m, h, i, 0, f, g)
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
	Fn1807(m, d+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Fn1805(m, d, c)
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
	Fn672(m, l, l)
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
func Fn1825(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, j, i, 0, l, k)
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
	Fn672(m, f, f)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	x = Fn4607(m, c)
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
func Fn1882(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn708(m, n, b+80, b+60, b+56)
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
	Fn673(m, g, h, i, j, f)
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
	Fn709(m, r)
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
	D = Fn1883(m, y, s, r, t, l1, t)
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
	Fn672(m, k, k)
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
func Fn1884(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn708(m, n, b+80, b+60, b+56)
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
	Fn673(m, g, h, i, j, f)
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
	Fn709(m, r)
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
	D = Fn1883(m, y, s, r, l1, t, t)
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
	Fn672(m, k, k)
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
func Fn1885(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn708(m, o, c+80, c+60, c+56)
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
	Fn673(m, g, h, i, j, f)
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
	Fn709(m, s)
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
	E = Fn1883(m, z, t, s, k, k, k)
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
	Fn672(m, l, l)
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
func Fn1886(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn708(m, n, c+80, c+60, c+56)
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
	Fn673(m, g, h, i, j, f)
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
	Fn709(m, r)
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
	E = Fn1883(m, z, s, r, t, t, 1)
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
	Fn672(m, k, k)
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
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4610(m, n, l1)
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
	s = Fn5022(m, 1, 20)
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
	v = Fn4583(m, g, l1, d)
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
	Fn4966(m, c)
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
	e = Fn18597(m, h)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return -1
}
func Fn2028(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	o = Fn507(m, n, 8535482, 0)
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
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	A = Fn507(m, z, 8593635, i)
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
	w = Fn2001(m, c, d, l1, l0)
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
func Fn2137(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn697(m, h, c+12, l)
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
	Fn673(m, p, n, q, q, o)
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
	D = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[25])))
	g = D
c:
	m.StepsLeft = b - 1
	e = Fn18585(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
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
	Fn672(m, j, j)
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
	r = Fn4610(m, 13683752, d)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(r)))
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		g = C
		goto c
	}
	g = 8595297
	goto c
j:
	base.MemoryCopy(m, s, g, e)
	goto k
}
func Fn2166(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(b, _consts[26]))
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
	u = Fn2167(m, e)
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
	G = *(*int32)(unsafe.Add(b, _consts[27]))
	if v != G {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2164(m, 0)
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
	Fn673(m, q, r, 0, t, s)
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
	Fn672(m, h, g)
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
	n = *(*int32)(unsafe.Add(b, _consts[4]))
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
	Fn679(m, 1, 8701848, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
h:
	z = *(*int32)(unsafe.Add(b, _consts[28]))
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
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	if o == e {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if p == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	if q == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[32]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[33]))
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
	h = Fn2284(m, b+12, b+96, g+b+100)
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
	Fn2285(m, b+12)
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
func Fn2302(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	if p == f {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	if q == 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	if s == 0 {
		g = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[33]))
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
	v = 9638752
	w = *(*int32)(unsafe.Add(a, _consts[29]))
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(y)
	z = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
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
	n = Fn2284(m, l, c, c+d+4)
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
	D = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9638752, c)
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
	Fn2285(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = 13112560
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
	e = 13046256
	f = -15486
	goto c
i:
	e = 13044368
	f = -328
	goto c
g:
	x = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	goto h
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	k = Fn690(m, c, 1)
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
	Fn673(m, l, o, 0, p, n)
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
	Fn795(m, C, s, l2, l3, d)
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
	Fn791(m, y, r, l2, l3)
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
	Fn672(m, h, h)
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
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, L, w, x, l, i, n, o, y, z, p, A, B, C, D int32
	var E, F, N, G, q, r, H, e, s, I, O, f, t, g, J, P int32
	var d, Q, j, u, R, h, v, K, S int32
	m.StepsLeft = a - 1
	k = Fn18585(m, l2)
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
	Q = Fn18585(m, f)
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
func Fn2882(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn690(m, f, n)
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
	Fn673(m, k, j, 0, h, i)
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
	q = Fn2880(m, A, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn2874(m, g+16, z, q, C, -1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, q)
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
	G = Fn1311(m, d+16, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, d)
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
	Fn672(m, l, l)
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
func Fn2974(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, U, W, 0, X, V)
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
	Fn672(m, ay, ay)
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
	cv = Fn18585(m, B+aC)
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
	aA = Fn690(m, A, az)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 5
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
func Fn3003(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn690(m, e, i)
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
	Fn673(m, l, n, 0, o, k)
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
	A = Fn329(m, p, c+12)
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
	Fn4499(m, 2, 8795111, c)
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
	Fn4966(m, d)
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
	Fn672(m, h, h)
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
	Fn18598(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn3085(m *base.Module) {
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
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1000 <= uint32(c) {
		goto a
	}
	if uint32(c) <= 7 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[40]))
	i = c - 8
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(f) <= uint32(i) {
		goto c
	}
	k = h
d:
	e = k + i*12
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	r = 13685724
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = s + 1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8574070, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 13685732
		p = *(*int32)(unsafe.Add(a, _consts[38]))
		*(*int32)(unsafe.Add(a, _consts[38])) = p + 1
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	e = c*12 + 13685744
	goto e
c:
	if f != 0 {
		goto h
	}
	g = 8
i:
	m.StepsLeft = b - 1
	j = Fn5015(m, h, g*12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = g
	*(*int32)(unsafe.Add(a, _consts[40])) = j
	k = j
	goto d
h:
	g = f << 1
	goto i
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, c, I, ah, ai, aj, ak, al, am, J, an, ao, ap int32
	var j, z, K, L, N, A, l, O, P, B, n, Q, R, S, C, o int32
	var T, d, e, k, f, aq, p, q, D, E, U, F, V, W, G, r int32
	var s, t, g, h, i, u, v, X, Y, H, Z, aa, ab, w, x, ar int32
	var as, y int32
	var ac int64
	_ = as
	if l2 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	af = Fn4999(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	c = af
h:
	I = 0
	base.MemoryFill(m, c+8, I, int32(136))
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(base.B2i32(l2 != I))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if ai == 1 {
		goto i
	}
j:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn18585(m, l2)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	al = Fn95(m, l2, aj, c, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	ad = Fn4964(m, 144)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		c = ad
		goto h
	}
c:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 4
	goto j
e:
	if l2 != 0 {
		goto k
	}
	J = 13187436
l:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	ao = Fn82(m, c, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	j = c + 66
	z = 15
	if (j^l3)&3 != 0 {
		goto m
	}
	K = 0
	if base.B2i32(l3&3 == K)|0 == K {
		goto n
	}
	d = l3
	e = z
	k = 1
	f = j
b:
	if k == 0 {
		w = d
		x = f
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(aq == 0)|base.B2i32(uint32(e) < 4) != 0 {
		r = d
		s = f
		t = e
		goto f
	}
	p = d
	q = f
	D = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	U = -2139062144
	if (16843008-E|E)&U != U {
		g = p
		h = q
		i = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	F = 4
	V = q + F
	W = p + F
	G = D - F
	if 3 < uint32(G) {
		p = W
		q = V
		D = G
		goto o
	}
	r = W
	s = V
	t = G
f:
	if t == 0 {
		w = r
		x = s
		goto d
	}
	g = r
	h = s
	i = t
a:
	u = g
	v = h
	X = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Y)
	if Y == 0 {
		w = u
		x = v
		goto d
	}
	H = 1
	Z = v + H
	aa = u + H
	ab = X - H
	if ab != 0 {
		u = aa
		v = Z
		X = ab
		goto p
	}
	w = aa
	x = Z
d:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ar)
	m.StepsLeft = b - 1
	as = Fn18585(m, w)
	a = m.M
	b = m.StepsLeft
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = y
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	m.StepsLeft = b
	return c
k:
	J = 13187440
	goto l
m:
	r = l3
	s = j
	t = z
	goto f
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	if L == 0 {
		goto q
	}
	N = 14
	A = c + 67
	l = l3 + 1
	if base.B2i32(l&3 == 0)|0 != 0 {
		d = l
		e = N
		k = 1
		f = A
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(O)
	if O == 0 {
		g = l
		h = A
		i = N
		goto a
	}
	P = 13
	B = c + 68
	n = l3 + 2
	if base.B2i32(n&3 == 0)|0 != 0 {
		d = n
		e = P
		k = 1
		f = B
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
	if Q == 0 {
		g = n
		h = B
		i = P
		goto a
	}
	R = 12
	S = 3
	C = c + 69
	o = l3 + S
	if base.B2i32(o&S == 0)|0 != 0 {
		d = o
		e = R
		k = 1
		f = C
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(T)
	if T == 0 {
		g = o
		h = C
		i = R
		goto a
	}
	d = l3 + 4
	e = 11
	k = 1
	f = c + 70
	goto b
q:
	g = l3
	h = j
	i = z
	goto a
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn3190(m, l0, d+12, l1)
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
	e = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, q, 8542940, l1&-9, 0, l2)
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
	Fn3089(m, 8774729, l2, l1, 21, 8393965, 0)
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
	Fn3092(m, c, l2, l1, 2, 1, 40, 8726880, i)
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
	Fn3097(m, u, l2, 8393965)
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
	Fn3098(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn4707(m, l1)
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
		o = 8599186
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
	y = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	f = y
b:
	if uint32(e-132) < 4 {
		h = 8509031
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
	h = 8508992
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4505(m, 0, h, d)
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
	Fn4966(m, c)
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
	o = 8641412
	goto d
l:
	f = 8654103
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = x + 16
	goto b
g:
	h = 8509083
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+E)+8)) = 1
	goto p
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = Fn3301(m, l0, d, g+8, l2)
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
	O = Fn18572(m, i+16, c+16, u)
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
	P = Fn3290(m, l0, c)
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
	Y = Fn3288(m, l0, e)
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
func Fn3621(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4387(m, f, 0, l1, l0)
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
	Fn4681(m, D)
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
	Fn4755(m, g)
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
func Fn3627(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4387(m, f, 0, l1, l0)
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
	Fn4681(m, D)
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
	Fn4757(m, g)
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
func Fn3692(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[44]))
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(R-o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = o + n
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
	r = *(*int32)(unsafe.Add(a, _consts[46]))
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
	I = Fn18572(m, g+16, d+16, v)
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
	Fn3317(m, e)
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
	K = *(*int32)(unsafe.Add(a, _consts[47]))
	L = *(*int32)(unsafe.Add(a, uint32(K+l)))
	z = L
	goto m
e:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	S = Fn3260(m, n)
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
func Fn3712(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4990(m)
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
	Fn4681(m, A)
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
func Fn3713(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn3324(m, l0+4, n, e+12, o+p)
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
	d = Fn4990(m)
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
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3305(m, g, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = 13689280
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	f = Fn4704(m, d)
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
	Fn3299(m, l0)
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
func Fn4131(m *base.Module, l0 int32, l1 int32) int32 {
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
		s = 8599186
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
	F = Fn668(m, i)
	a = m.M
	b = m.StepsLeft
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4507(m, 8508965, d)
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
	Fn3305(m, j, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
		h = z
		e = 13689280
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
	s = 8641412
	goto c
j:
	f = 8654103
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
func Fn4406(m *base.Module, l0 int32) {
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
	Fn4682(m, c+24)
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
	Fn4665(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn709(m, c)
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
	Fn4665(m, e)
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
	Fn4966(m, c)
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
	Fn4665(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn4404(m, f)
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
	Fn4404(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn4404(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4468(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[49]))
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
	x = 8727657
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
	Fn4505(m, 0, 8667245, d)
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
	n = 13689600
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
	x = 8647839
	goto j
k:
	j = 8762428
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8794356, d+16)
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
func Fn4476(m *base.Module, l0 int32) int32 {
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
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, b, j, k, l, f, n, g, h, o, p, q, e int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, l2, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) <= uint32(l1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = o
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	p = Fn5024(m, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	e = d
	goto a
}
func Fn4546(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn5016(m, l, k, j)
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
	Fn4961(m, l1, 8905074, c)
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
	r = Fn5021(m, h+g<<2, d<<5|8)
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
	u = Fn5030(m, l, k, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto b
}
func Fn4566(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, o, c, j, k, p, q, e, f, l, r, s, t, u, n int32
	var d, g, v int32
	h = *(*int32)(unsafe.Add(a, _consts[51]))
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
			q = *(*int32)(unsafe.Add(a, _consts[51]))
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
				Fn4566(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			t = *(*int32)(unsafe.Add(a, _consts[52]))
			if t-1 == c {
				u = *(*int32)(unsafe.Add(a, _consts[51]))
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
				*(*int32)(unsafe.Add(a, _consts[52])) = d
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
func Fn4570(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, f, h, o, p, i, j, q, c, k, r, s, t, l, d int32
	var g, u int32
	n = *(*int32)(unsafe.Add(a, _consts[51]))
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
		i = *(*int32)(unsafe.Add(a, _consts[51]))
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
				Fn4570(m, c)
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
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	if s-1 == l0 {
		t = *(*int32)(unsafe.Add(a, _consts[51]))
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
		*(*int32)(unsafe.Add(a, _consts[52])) = d
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = Fn4588(m, l0, B, i)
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
	u = Fn4588(m, l0, c, j-8)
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
	z = Fn4572(m, l0, o, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto j
}
func Fn4667(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, o, p, c, q, d, i, r, e, s, t, j, k, u, v int32
	var w, x, y, f, l, z, A, n, B, C, D int32
	_, _, _, _, _ = s, u, x, z, B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 1023
	h = int32(uint32(g)>>10) & 1048575
	o = *(*int32)(unsafe.Add(a, _consts[53]))
	if 524288 <= uint32(o) {
		p = *(*int32)(unsafe.Add(a, _consts[54]))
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
				r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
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
		s = 13688752
		t = *(*int32)(unsafe.Add(a, _consts[56]))
		j = 2
		k = 1
		*(*int32)(unsafe.Add(a, uint32(e))) = t<<(uint(j)%32) | k
		u = 13688768
		v = *(*int32)(unsafe.Add(a, _consts[57]))
		*(*int32)(unsafe.Add(a, _consts[57])) = v - k
		w = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, _consts[56])) = (e - w) >> (uint(j) % 32)
		m.StepsLeft = b
		return
	}
	x = 13688744
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	f = 2
	l = y + h<<(uint(f)%32)
	z = 13688752
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A<<(uint(f)%32) | n
	B = 13688768
	C = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = C - n
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[56])) = (l - D) >> (uint(f) % 32)
	m.StepsLeft = b
	return
}
func Fn4733(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4707(m, l0)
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
	x = Fn4707(m, l1)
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
	C = Fn18572(m, z, A, B)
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
	Fn4966(m, c)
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
	Fn4966(m, d)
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
	s = Fn18572(m, p, q, r)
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
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4707(m, l0)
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
	G = Fn4707(m, l1)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[58]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[58]))))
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
	Fn4966(m, c)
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
	Fn4966(m, d)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[58]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[58]))))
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
func Fn4741(m *base.Module, l0 float64, l1 int32) int32 {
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
	C = Fn4688(m, g, B, d+12, d, h, h, h)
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
	c = Fn4702(m, l0)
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
	s = Fn18572(m, q, g, r)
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
	Fn4966(m, c)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn4534(m, 8924624, h, c+16, s, 8924471, h)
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
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
b:
	m.StepsLeft = a - 1
	k = Fn4800(m, l0, d, 0)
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
	Fn4966(m, d)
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
	q = Fn4800(m, c, p, 1)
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
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	d = f
	goto b
h:
	m.StepsLeft = a - 1
	Fn18598(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return k
}
func Fn4807(m *base.Module, l0 int32, l1 int32) {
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if h&4 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = base.B2i32(g == 1)
	m.StepsLeft = b - 1
	Fn4539(m, l0+88, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4539(m, l0+132, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4539(m, l0+44, 8, 157, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10620308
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
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	x = Fn4707(m, k)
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
	B = Fn4805(m, c)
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
	D = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E != 20 {
		goto b
	}
	g = c + 16
	h = 8538155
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
	I = Fn4855(m, c)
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
	Fn4966(m, c)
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
	u = Fn4787(m, k)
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
	*(*uint8)(unsafe.Add(b, _consts[61])) = uint8(G)
	goto b
i:
	m.StepsLeft = a - 1
	Fn4499(m, 8192, 8754376, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4875(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = 13688968
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	q = 13688972
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[62])) = e
	f = e + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 13688976
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = c - 1
	g = Fn5015(m, s, f*20)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = g
	u = *(*int32)(unsafe.Add(a, _consts[63]))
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
	w = *(*int32)(unsafe.Add(a, _consts[65]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+64))
	j = x
c:
	*(*int32)(unsafe.Add(a, uint32(d-h))) = j
	m.StepsLeft = c - 1
	z = Fn416(m, 13688840, b)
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
func Fn4907(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn4797(m, c+16, 0)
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
	G = Fn4797(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8793361, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[58]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[58]))))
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
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5138(m *base.Module, l0 int32, l1 int32) {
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
	B = *(*int32)(unsafe.Add(b, _consts[66]))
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
	y = *(*int32)(unsafe.Add(b, _consts[66]))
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
	v = *(*int32)(unsafe.Add(b, _consts[66]))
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
	r = *(*int32)(unsafe.Add(b, _consts[66]))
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
	t = *(*int32)(unsafe.Add(b, _consts[66]))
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
	Fn5537(m, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5188(m *base.Module, l0 int32) {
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
	E = *(*int32)(unsafe.Add(a, _consts[66]))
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
	l = *(*int32)(unsafe.Add(a, _consts[66]))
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
	o = *(*int32)(unsafe.Add(a, _consts[66]))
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
	q = *(*int32)(unsafe.Add(a, _consts[66]))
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
	s = *(*int32)(unsafe.Add(a, _consts[66]))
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
	u = *(*int32)(unsafe.Add(a, _consts[66]))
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
	w = *(*int32)(unsafe.Add(a, _consts[66]))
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
	y = *(*int32)(unsafe.Add(a, _consts[66]))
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
	A = *(*int32)(unsafe.Add(a, _consts[66]))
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
	C = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, h, b, i, f, j, k, l, n, o, p, q int32
	var e int64
	m.StepsLeft = c - 1
	d = Fn5450(m, l0, l1, l2, 0)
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
	Fn5431(m, d)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
h:
	m.StepsLeft = c - 1
	Fn5431(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	h = *(*int32)(unsafe.Add(a, _consts[67]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10697384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	m.StepsLeft = c - 1
	f = Fn5058(m, l3)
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
	k = *(*int32)(unsafe.Add(a, _consts[68]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[69]))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn5470(m *base.Module, l0 int32) {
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
	Fn5461(m, l0)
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
func Fn5574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[70]))))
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
	P = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[71])))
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
	T = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[70]))))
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
	av = Fn5143(m, c, l1, l2, C, aq^F+base.I32_rotl(aq, int32(24)), f+12)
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
	ay = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[72])))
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
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn5522(m, c+136)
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
	i = Fn5058(m, w)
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
	B = Fn5530(m, r, e, q, e, n, 13, l1, 2, e, l3, o, e, p, l2, d)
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
	Fn5555(m, l0)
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
func Fn5744(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn5520(m, h, i, t, 19, 0)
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
	e = Fn5549(m, d, 4, l0+92, 10)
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
	Fn5520(m, l, n, z, 19, 0)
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
func Fn5776(m *base.Module, l0 int32) int32 {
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
	E = Fn5776(m, r)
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
	B = Fn5776(m, q)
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
	as = Fn5776(m, ar)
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
	R = Fn5776(m, u)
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
	O = Fn5776(m, t)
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
	ax = Fn5776(m, aw)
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
	ae = Fn5776(m, x)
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
	ab = Fn5776(m, w)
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
	aC = Fn5776(m, aB)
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
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = Fn5755(m, l3, l2)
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
	j = *(*int32)(unsafe.Add(a, _consts[73]))
	k = *(*int32)(unsafe.Add(a, _consts[74]))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	l = Fn5530(m, c, j, k, c, c, 19, 1, 2, c, l1, c, c, c, 8956213, d)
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
	Fn5520(m, e, e, e, 19, e)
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
	Fn5747(m, l3, f, 1, 8970599, l1, f)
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
	Fn5747(m, l3, g, 1, 8957323, l1, g)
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
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	l = Fn5867(m, a+44, g, l2)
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
	Fn5875(m, l0, e, l1, 2, d, f, f, 8986331, a)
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
	Fn5875(m, l0, i, l1, 2, h, l4, 0, 8985327, a+32)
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
	Fn5875(m, l0, e, l1, 2, d, l5, 0, 8985210, a+16)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(b, _consts[66]))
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
func Fn5897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[75]))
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
	p = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn5520(m, f, f, f, 16, f)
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
	Fn5520(m, g, g, g, 16, g)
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
func Fn5899(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0, 3:
		a = 8561022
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
	a = 8438338
a:
	return a
s:
	return 8562008
r:
	return 8703957
b:
	return 8904211
o:
	return 8434533
n:
	return 8434509
m:
	return 8434560
p:
	return 8678916
g:
	return 8909266
f:
	return 8910682
e:
	return 8910659
l:
	return 8568969
j:
	return 8560627
k:
	return 8560604
i:
	return 8568990
q:
	return 8653023
h:
	return 8568949
d:
	return 8560736
}
func Fn5995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, g, r, h, s, t, c, u, v, w, x, y, i, z int32
	var A, d, B, C, j, D, E, F, k, G, l, H, I, n, e, J int32
	var f, K, L, N int32
	m.StepsLeft = a - 1
	o = Fn5058(m, 8932006)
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
	h = 8526006
d:
	m.StepsLeft = a - 1
	s = Fn5072(m, o, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5072(m, s, 8707484)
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
	z = Fn5072(m, i, 8587432)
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
	D = Fn5072(m, j, 8932005)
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
	l = 8526006
l:
	m.StepsLeft = a - 1
	H = Fn5072(m, D, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l5 != 0 {
		goto m
	}
	n = 8932006
n:
	m.StepsLeft = a - 1
	e = Fn5072(m, H, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5884(m, l0, 1717, l1, 0, e, f, f, f)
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
	r = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[76])))
	h = r
	goto d
e:
	m.StepsLeft = a - 1
	x = Fn5072(m, c, 8549142)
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
	v = Fn5072(m, c, 8587443)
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
	B = Fn5072(m, d, 8549139)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto j
k:
	G = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[76])))
	l = G
	goto l
m:
	n = 8664162
	goto n
o:
	L = *(*int32)(unsafe.Add(b, _consts[66]))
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
func Fn6011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, c, s, t, u, v, f, g, d, h, i, j, k int32
	var w, x, y, z, A, l, B, C, D, n, E, F, e, G, H, I int32
	var J, K int32
	m.StepsLeft = a - 1
	o = Fn5058(m, 8951523)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn5072(m, o, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5072(m, q, 8987272)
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
	x = Fn5058(m, 8389500)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5072(m, x, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5072(m, z, 8389331)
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
	C = Fn5072(m, l, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
f:
	m.StepsLeft = a - 1
	Fn5859(m, l0, f, 1877, h, i, c, e, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, _consts[66]))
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
	E = Fn5072(m, n, 8915154)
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
	Fn5859(m, l0, 2, 1877, k, i, c, d, l3, l4, k)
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
	J = *(*int32)(unsafe.Add(b, _consts[66]))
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
func Fn6061(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6072(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, e, g, f, q, r, h, s, i, t, u, j, k int32
	var v, l, w, x, y int32
	var d int64
	n = *(*int32)(unsafe.Add(a, _consts[67]))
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
	r = *(*int32)(unsafe.Add(a, _consts[77]))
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
	x = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn5301(m, l0)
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
	t = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn5301(m, l)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6189(m *base.Module, l0 int32) {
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
	Fn6189(m, v)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(c, uint32(b)+44))
	m.StepsLeft = a - 1
	Fn6189(m, x)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5470(m, b)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6191(m, b)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6192(m, b)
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
	Fn5470(m, b)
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
	Fn5503(m, n, b)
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
	Fn6189(m, t)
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
	Fn5389(m, g, b)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn6190(m, b)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, c, k, l, h, n, j, s, o, p, t, e int32
	var g, i, f int64
	q = m.G0
	d = q - 128
	m.G0 = d
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = d + 128
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	c = 0
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c << 2
	l = k + (d - -64)
	h = *(*int32)(unsafe.Add(b, uint32(l)))
	if 16 <= h {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d+k)))
	*(*int32)(unsafe.Add(b, uint32(l))) = h + 1
	if n == 0 {
		e = c
		f = g
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(n+h<<2)))
	if j == 0 {
		e = c
		f = g
		goto a
	}
	i = base.I64_extend_i32_s(h) | g&-16
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < s-1 {
		goto f
	}
	if l1 == 0 {
		e = c
		f = i
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int64, int32, int32))(m, i, j, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	e = c
	f = i
a:
	if 0 <= e {
		c = e
		g = f
		goto d
	}
	goto c
e:
	e = c - 1
	f = int64(uint64(g) >> 4)
	goto a
f:
	o = c + 1
	p = o << 2
	*(*int32)(unsafe.Add(b, uint32(d+p))) = j
	*(*int32)(unsafe.Add(b, uint32(d - -64 + p))) = 0
	e = o
	f = i << 4
	goto a
g:
	m.StepsLeft = a
	return
}
func Fn6391(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var i, e, c, f, j, g, k, l, n int32
	var o, t, d, u, v, w, h, p, q, x, r, s int64
	if l1 == 0 {
		goto a
	}
	i = l1 & 3
	if uint32(l1) < 4 {
		goto b
	}
	e = 0
	o = -3750763034362895579
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l0 + e
	t = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = 1099511628211
	u = int64(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	v = int64(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c+3))))
	h = ((((o^t)*d^u)*d^v)*d ^ w) * d
	f = e + 4
	if l1&-4 != f {
		e = f
		o = h
		goto c
	}
	if i == 0 {
		s = h
		goto d
	}
	j = f
	p = h
e:
	g = l0 + j
	q = p
	k = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int64(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = (q ^ x) * 1099511628211
	l = 1
	n = k - l
	if n != 0 {
		g = g + l
		q = r
		k = n
		goto f
	}
	s = r
d:
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return -3750763034362895579
b:
	j = 0
	p = -3750763034362895579
	goto e
}
func Fn6407(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, n, o, d, p, q, r, s, t, u, c, v, f, w, l int32
	var e, g, h, x, y, z, i, A, B, C, D, E, F int32
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(0 <= j)&base.B2i32(j != k) != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = m.G0
	d = o - 16
	m.G0 = d
	m.StepsLeft = b - 1
	p = Fn11751(m, 13691892, 3109)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = k & -32769
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	c = Fn6238(m, u, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
b:
	m.G0 = d + 16
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[82]))
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	l = w
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= e {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(e < h) != 0 {
		i = h
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x <= e {
		i = 0
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+e<<2)))
	i = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, A, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	l = -1
	goto h
}
func Fn6562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, e, u, R, v, S, w, T, U, V, W, x, X, y, Y, g int32
	var c, Z, z, A, B, C, D, l, E, i, j, aa, n, o, ab, h int32
	var F, p, G, H, d, I, ac, J, q, r, K, s, L, N, t, k int32
	var O, P, ad, ae, af, ag, ah, ai, f int32
	_ = ae
	Q = m.G0
	e = Q - 16
	m.G0 = e
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn6563(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	w = u
f:
	m.StepsLeft = a - 1
	T = Fn6558(m, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
c:
	g = 0
	m.StepsLeft = a - 1
	c = Fn6543(m, g, g, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c <= 0 {
		f = g
		goto b
	}
	if c < 0 {
		goto g
	}
	z = 2
	if uint32(c) < 128 {
		l = z
		goto h
	}
	A = z
	B = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = A + 1
	D = int32(uint32(B) >> 8)
	if D != 0 {
		A = C
		B = D
		goto i
	}
	l = C
h:
	if c^2147483647 <= l {
		goto j
	}
	E = c + l
k:
	i = E
l:
	if i < 0 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn11736(m, i, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j
	n = e + 12
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	ab = 6
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(ab)
	h = o + 1
	if 128 <= c {
		goto m
	}
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(n))) = o + 2
n:
	ad = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	ae = Fn6543(m, ad, c, l0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = j
	m.StepsLeft = a - 1
	ag = Fn6546(m, 0, e+8, i)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = ag
	goto b
o:
	V = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if uint32(V-48) < 10 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, x, 8609161)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11734(m, 8, 103, y, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		f = x
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	v = Fn6564(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v == 0 {
		goto o
	}
	w = v
	goto f
g:
	i = -1
	goto l
j:
	E = -1
	goto k
m:
	F = 0
	p = 1
	G = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	d = F + H
	I = int32(uint32(G) >> 8)
	if I != 0 {
		F = d
		p = p + H
		G = I
		goto p
	}
	ac = d | 128
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(ac)
	if d&3 != 0 {
		goto q
	}
	L = c
	N = d
r:
	if 3 <= uint32(d-1) {
		goto s
	}
d:
	*(*int32)(unsafe.Add(b, uint32(n))) = d + h + 1
	goto n
q:
	J = 0
	q = c
	r = J
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(r+(d+h)))) = uint8(q)
	K = int32(uint32(q) >> 8)
	s = r - 1
	if J-p&3 != s {
		q = K
		r = s
		goto t
	}
	L = K
	N = d + s
	goto r
s:
	t = L
	k = N - 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 16711935
	*(*int32)(unsafe.Add(b, uint32(k+h))) = base.I32_rotr(t, int32(24))&O | base.I32_rotr(t&O, int32(8))
	P = 4
	if P < k+3 {
		t = 0
		k = k - P
		goto u
	}
	goto d
	goto d
}
func Fn6584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, au, i, av, f, aw, r, d, ax, s, c, F, G, H, I, j int32
	var ay, az, J, K, h, L, t, aA, N, O, P, u, v, aB, w, Q int32
	var R, k, l, n, o, aC, S, aD, aE, T, aF, U, e, aG, V, x int32
	var W, X, g, Y, aH, Z, y, z, aa, A, ab, ac, B, p, ad, ae int32
	var aI, aJ, aK, aL, af, aM, ag, ah, ai, aj, ak, al, am, C, an, ao int32
	var ap, aq, ar, q, as, at, D int32
	_, _ = ax, aJ
	E = 0
	au = m.G0
	i = au - 16
	m.G0 = i
	av = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = av
	m.StepsLeft = a - 1
	f = Fn6586(m, l0, E, i+12, l2)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if f == -1 {
		D = E
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if l3 == -1 {
		goto g
	}
	d = l3
h:
	ax = base.B2i32(f == -2)
	if f == -2 {
		goto i
	}
	s = 0
j:
	if f == -2 {
		goto k
	}
	c = f
l:
	if l1 == 0 {
		goto c
	}
	F = r + 3
	if int32(1)<<(uint(F)%32)&1572865 != 0 {
		goto m
	}
	G = 0
n:
	if G == 0 {
		goto o
	}
p:
	aI = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	aJ = Fn6586(m, l0, aI, i+12, l2)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f == -2 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = aM + f
c:
	ag = r + 3
	if int32(1)<<(uint(ag)%32)&1572865 != 0 {
		goto r
	}
	ah = 0
s:
	if ah != 0 {
		D = c
		goto b
	}
	if c < 0 {
		goto t
	}
	ai = 1
	if 31 <= d {
		goto u
	}
	C = ai
v:
	if s == 2 {
		goto w
	}
	an = C + 1
	if uint32(c) < 128 {
		q = an
		goto d
	}
	ao = an
	ap = c
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = ao + 1
	ar = int32(uint32(ap) >> 8)
	if ar != 0 {
		ao = aq
		ap = ar
		goto x
	}
	q = aq
d:
	if c^2147483647 <= q {
		goto y
	}
	as = c + q
z:
	at = as
A:
	D = at
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return D
a:
	m.StepsLeft = a
	return 0
g:
	d = r
	goto h
i:
	s = 2
	goto j
k:
	c = 0
	goto l
m:
	G = base.B2i32(uint32(F) <= 20)
	goto n
o:
	if f == -2 {
		goto B
	}
	H = 0
C:
	I = l4&192 | H
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d <= 30 {
		goto D
	}
	az = I | 31
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(az)
	J = -1
	K = d
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = J + 1
	L = int32(uint32(K) >> 7)
	if L != 0 {
		J = h
		K = L
		goto E
	}
	t = h + j
	aA = d & 127
	*(*uint8)(unsafe.Add(b, uint32(t+1))) = uint8(aA)
	if h == 0 {
		goto e
	}
	N = h & 3
	if N != 0 {
		goto F
	}
	Q = d
	R = h
G:
	if uint32(h) < 4 {
		goto e
	}
	k = Q
	l = R - 3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + j
	o = 128
	aC = int32(uint32(k)>>14) | o
	*(*uint8)(unsafe.Add(b, uint32(n+2))) = uint8(aC)
	S = 3
	aD = int32(uint32(k)>>7) | o
	*(*uint8)(unsafe.Add(b, uint32(n+S))) = uint8(aD)
	aE = int32(uint32(k)>>21) | o
	*(*uint8)(unsafe.Add(b, uint32(n+1))) = uint8(aE)
	T = int32(uint32(k) >> 28)
	aF = T | o
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(aF)
	U = 4
	if U < l+S {
		k = T
		l = l - U
		goto H
	}
e:
	e = t + 2
I:
	if s == 2 {
		goto J
	}
	if 128 <= c {
		goto K
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(l1))) = e + 1
f:
	goto p
B:
	H = 32
	goto C
D:
	ay = I | d&31
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ay)
	e = j + 1
	goto I
F:
	O = 0
	P = d
	u = O
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(uint32(P) >> 7)
	aB = v | 128
	*(*uint8)(unsafe.Add(b, uint32(u+t))) = uint8(aB)
	w = u - 1
	if O-N != w {
		P = v
		u = w
		goto L
	}
	Q = v
	R = h + w
	goto G
J:
	aG = 128
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(aG)
	*(*int32)(unsafe.Add(b, uint32(l1))) = e + 1
	goto f
K:
	V = 0
	x = 1
	W = c
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	g = V + X
	Y = int32(uint32(W) >> 8)
	if Y != 0 {
		V = g
		x = x + X
		W = Y
		goto M
	}
	aH = g | 128
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(aH)
	if g&3 != 0 {
		goto N
	}
	ab = c
	ac = g
O:
	if 3 <= uint32(g-1) {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g + e + 1
	goto f
N:
	Z = 0
	y = c
	z = Z
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(z+(g+e)))) = uint8(y)
	aa = int32(uint32(y) >> 8)
	A = z - 1
	if Z-x&3 != A {
		y = aa
		z = A
		goto R
	}
	ab = aa
	ac = g + A
	goto O
P:
	B = ab
	p = ac - 3
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 16711935
	*(*int32)(unsafe.Add(b, uint32(p+e))) = base.I32_rotr(B, int32(24))&ad | base.I32_rotr(B&ad, int32(8))
	ae = 4
	if ae < p+3 {
		B = 0
		p = p - ae
		goto S
	}
	goto Q
q:
	aL = 0
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*uint16)(unsafe.Add(b, uint32(af))) = uint16(aL)
	*(*int32)(unsafe.Add(b, uint32(l1))) = af + 2
	goto c
r:
	ah = base.B2i32(uint32(ag) <= 20)
	goto s
t:
	at = -1
	goto A
u:
	aj = d
	ak = ai
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = ak + 1
	am = int32(uint32(aj) >> 7)
	if am != 0 {
		aj = am
		ak = al
		goto T
	}
	C = al
	goto v
w:
	q = C + 3
	goto d
y:
	as = -1
	goto z
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, u, v, l, e, f, g, n, o, p, w, x, q, h, r, s int32
	var i, y, z, A, B, j, t, C, k, b int32
	d = 0
	if l1 == d {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(v-l) < uint32(l1) {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l1) <= uint32(f-l) {
		goto b
	}
	if uint32(f) < uint32(l1) {
		goto d
	}
	g = f
e:
	n = g << 1
	if uint32(n) <= 256 {
		goto f
	}
	o = n
g:
	if g < 0 {
		goto h
	}
	p = o
i:
	m.StepsLeft = c - 1
	w = Fn6646(m, e, p)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	if w == 0 {
		b = d
		goto a
	}
b:
	if l2 == 0 {
		b = 1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto k
	}
	i = q
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if y&1 != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = i + B
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	t = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C&t == 0 {
		b = t
		goto a
	}
	k = j - l1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	b = 1
a:
	m.StepsLeft = c
	return b
d:
	g = l1
	goto e
f:
	o = 256
	goto g
h:
	p = -1
	goto i
j:
	m.StepsLeft = c
	return 0
k:
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == h {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		k = h
		goto c
	}
	i = s
	goto l
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = i + z - A
	goto n
}
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, c, q, r, s, g, t, h, u, v, w, i, x, y int32
	var j, z, A, B, e, f, C, D, E, k, F, G, H, l, I, J int32
	var n, K int32
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto e
	}
	if l2 != 1 {
		goto f
	}
	f = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = base.I32_rem_u_s(f, D)
	k = C + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(H)
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8578668)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11734(m, 36, l, n, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	l = 786691
	goto c
e:
	l = 142
	goto c
f:
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = base.I32_rem_u_s(c, r)
	g = q + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = l1 + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = t ^ u
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = base.I32_rem_u_s(c+i, x)
	j = w + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	B = z ^ A
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(B)
	e = c + 2
	if l2&-2 != e {
		c = e
		goto h
	}
	if l2&1 == 0 {
		goto b
	}
	f = e
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn6757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, e, o, c, p, q, r, s, t, f, g, u, h, v int32
	var i, j, w, x, y, z, k, A, B, C, D, E int32
	d = 0
	if l0 == d {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11737(m, 20, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414706)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 218, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 1
	if l1 != 0 {
		goto e
	}
	f = d
	g = 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)+108))
	i = v
h:
	m.StepsLeft = a - 1
	j = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, g, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	if j != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414706)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 524294, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6758(m, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = q + 1
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = s
	g = t
	goto f
g:
	i = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = x + 1
	m.StepsLeft = a
	return c
}
func Fn6818(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.M
	var k, d, l, f, a, n, o, b, t, p, q, g, h, i, c, r int32
	var e, s int32
	k = 2147483647
	if uint32(k) <= uint32(l0) {
		goto c
	}
	d = l0
d:
	l = *(*int32)(unsafe.Add(j, uint32(l1)))
	f = l & 10519
	if f == l {
		goto e
	}
	a = f | 8192
f:
	if a&1 != 0 {
		goto g
	}
	b = a
h:
	if b&2 != 0 {
		goto i
	}
	g = b
j:
	if uint32(l0) < 128 {
		goto k
	}
	h = g & 16367
l:
	if 255 < uint32(l0) {
		goto m
	}
	i = h
n:
	if 65535 < uint32(l0) {
		goto o
	}
	c = i
p:
	if c&8192 == 0 {
		goto q
	}
	r = c & 8191
	if 1114111 < uint32(l0) {
		e = r
		goto a
	}
	if l0&2095104 != 55296 {
		s = c
		goto b
	}
	e = r
a:
	if e != 0 {
		s = e
		goto b
	}
	return -1
c:
	d = k
	goto d
e:
	a = f
	goto f
g:
	if uint32(d-48) < 10 {
		goto r
	}
	n = a & 10518
s:
	if l0 == 32 {
		goto t
	}
	o = n
u:
	b = o
	goto h
r:
	n = a
	goto s
t:
	o = a
	goto u
i:
	if uint32(d) <= 127 {
		goto v
	}
	p = 0
w:
	if p != 0 {
		goto x
	}
	q = b & 16381
y:
	g = q
	goto j
v:
	t = int32(*(*uint16)(unsafe.Add(j, uint32(d<<1)+uint32(_consts[83]))))
	p = base.B2i32(2048&t != 0)
	goto w
x:
	q = b
	goto y
b:
	*(*int32)(unsafe.Add(j, uint32(l1))) = s
	return 1
k:
	h = g
	goto l
m:
	i = h & 16379
	goto n
o:
	c = i & 14335
	goto p
q:
	e = c
	goto a
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, j, r, s, e, t, g, h, u, v, w, i, x int32
	var y, d, f, z, A, B, k, C, D, E, F, G, H, I, l, J int32
	var n int32
	_ = p
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	p = Fn11696(m, 64)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6268(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	e = Fn6258(m, s, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[84]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(e < h) != 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u <= e {
		i = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<2)))
	i = w
c:
	d = i
d:
	if l0 != 0 {
		goto e
	}
	f = c + 8
f:
	if d != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	H = Fn6816(m, f, l1, l2, l3, G&10246)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
h:
	if l <= 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	n = J
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	x = Fn6570(m, c+12, 10727232, 28, 20, 3195)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto d
e:
	f = l0
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, _consts[85]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&2 != 0 {
		goto k
	}
	k = A
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	E = Fn6817(m, f, l1, l2, l3, z&k, C, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = E
	goto h
k:
	k = -1
	goto l
i:
	n = 0
	goto j
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, z, d, j, k, A, B, C, l, D, t, u, n, o, E int32
	var F, G, p, H, f, g, h, I, J, K, L, N, v, O, P, w int32
	var Q, q, e, r, R, S, T, i, U, x, y int32
	s = 0
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
i:
	if f == 0 {
		goto c
	}
	w = d + 1
	if c == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q
k:
	if q <= w {
		goto c
	}
	e = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(c == r)|base.B2i32(e < r) != 0 {
		i = r
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= e {
		i = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S+e<<2)))
	i = T
d:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U + x
	y = e + x
	if q != y {
		e = y
		goto l
	}
c:
	m.StepsLeft = b
	return 1
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = z
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if l2 == -1 {
		goto o
	}
	t = 0
	u = base.B2i32(l2 == t)
	if d == t {
		f = u
		g = s
		goto b
	}
	n = d - 1
	o = 0
	if base.B2i32(c == o)|base.B2i32(n < o) != 0 {
		p = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= n {
		p = 0
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	p = G
e:
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = u
	g = H + 1
b:
	m.StepsLeft = b - 1
	h = Fn6666(m, 13225436, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn6854(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
m:
	d = -1
	goto n
o:
	if d == 0 {
		f = 1
		g = s
		goto b
	}
	j = d - 1
	k = 0
	if base.B2i32(c == k)|base.B2i32(j < k) != 0 {
		l = k
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= j {
		l = 0
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+j<<2)))
	l = C
f:
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = 0
	g = D
	goto b
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	m.StepsLeft = b - 1
	J = Fn6255(m, c, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8393345)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11734(m, 11, 524303, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto q
j:
	q = -1
	goto k
}
func Fn6909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, by, aj, bz, bA, bB, bC, bD, ak, bE, z, A, B, bF, al, bG int32
	var C, l, am, an, ao, D, ap, aq, E, F, ar, as, G, H, at, I int32
	var J, au, K, L, av, aw, ax, ay, az, aA, aB, aC, bH, N, aD, aE int32
	var O, aF, P, Q, aG, R, S, aH, T, U, aI, aJ, e, aK, bI, aL int32
	var V, bJ, bK, aM, bL, bM, aN, bN, n, bO, aO, bP, aP, bQ, aQ, W int32
	var aR, aS, bR, c, o, p, bS, bT, f, g, d, X, Y, aT, aU, h int32
	var i, aV, aW, Z, aX, aY, aa, aZ, a0, a1, a2, a3, ab, bU, a4, a5 int32
	var ac, a6, ad, a7, a8, a9, ba, bb, q, bc, bV, r, bd, be, ae, af int32
	var s, bf, bg, bW, t, bh, bi, bX, u, bj, bk, bl, bm, j, bn, bY int32
	var v, bo, ag, ah, w, bp, bq, bZ, x, br, bs, b0, y, bt, bu, bv int32
	var k, ai, bw int32
	if l0 == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bA == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8545027)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 115, ak, ak)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8545027)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 786690, aj, aj)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
j:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = A - 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bF&4 != 0 {
		goto k
	}
	if A == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(bH+B<<2)))
	aD = 0
	aE = 16
	O = int32(uint32(N) >> (uint(aE) % 32))
	if O != 0 {
		goto m
	}
	aF = aD
n:
	if O != 0 {
		goto o
	}
	P = N
p:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto q
	}
	aG = 0
r:
	if Q != 0 {
		goto s
	}
	R = P
t:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto u
	}
	aH = 0
v:
	if S != 0 {
		goto w
	}
	T = R
x:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto y
	}
	aI = 0
z:
	if U != 0 {
		goto A
	}
	aJ = T
B:
	e = B<<5 | base.B2i32(N != aD) | aF | aG | aH | aI + base.B2i32(1 < uint32(aJ))
d:
	if e == 1 {
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bI | 4
	aL = -100
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 0
	m.StepsLeft = b - 1
	bJ = Fn6906(m, 2, l0, e+1, V, V, l2)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		bw = V
		goto E
	}
	aM = aL + 1
	if aM == 0 {
		goto F
	}
	if e < 0 {
		goto c
	}
	n = int32(uint32(e) >> 5)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bO <= n {
		goto c
	}
	aO = e & 31
	if aO == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = bP + n<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bQ & int32(int64(aQ<<(uint(aO)%32))^int64(aQ))
c:
	W = 0
	if l1 != 0 {
		goto H
	}
	aR = W
I:
	if aR == 0 {
		goto J
	}
	bR = m.G0
	c = bR - 16
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bS&4 == 0 {
		goto K
	}
L:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < g {
		goto M
	}
	d = g
N:
	if d <= 0 {
		q = W
		goto O
	}
	X = p
	Y = o
	aT = d
	aU = W
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = h ^ i
	aW = 31
	Z = (h - i ^ i | aV ^ h) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aX = -1
	aY = Z ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aa = (i ^ (h ^ (i - h) | aV)) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	aZ = aa ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = 1
	a1 = aZ&(Z|aU&aY) | aa&a0
	a2 = 4
	a3 = aT - a0
	if a3 != 0 {
		X = X + a2
		Y = Y + a2
		aT = a3
		aU = a1
		goto P
	}
	q = a1
O:
	if f <= g {
		j = q
		goto e
	}
	bc = f - d
	if bc&1 != 0 {
		goto Q
	}
	ae = q
	af = d
R:
	if bc == 1 {
		j = ae
		goto e
	}
	s = p + af<<2
	bf = f - af
	bg = ae
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW != 0 {
		goto T
	}
	t = -1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	bh = -1
	bi = t ^ bh
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	bX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bX != 0 {
		goto V
	}
	u = bh
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	bj = u ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	bk = 1
	bl = bj&bk | u&(bi&bk|bg&t)
	bm = bf - 2
	if bm != 0 {
		s = s + 8
		bf = bm
		bg = bl
		goto S
	}
	j = bl
e:
	if g <= f {
		k = j
		goto b
	}
	bn = g - d
	if bn&1 != 0 {
		goto X
	}
	ag = d
	ah = j
Y:
	if bn == 1 {
		k = ah
		goto b
	}
	w = o + ag<<2
	bp = g - ag
	bq = ah
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bZ != 0 {
		goto aa
	}
	x = -1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	br = -1
	bs = x ^ br
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	b0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if b0 != 0 {
		goto ac
	}
	y = br
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	bt = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = bt | y&(bs|bq&x)
	bv = bp - 2
	if bv != 0 {
		w = w + 8
		bp = bv
		bq = bu
		goto Z
	}
	k = bu
b:
	ai = k
f:
	if 0 <= ai {
		aL = aM
		goto D
	}
	bw = 1
E:
	m.StepsLeft = b
	return bw
h:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(bB == 0) == 0 {
		goto j
	}
	goto i
k:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < al {
		goto ae
	}
	aB = z
af:
	if A != 0 {
		goto ag
	}
	aC = 0
ah:
	e = aC
	goto d
ae:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = bG
	l = B
	am = z
	an = al
	ao = z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto aj
	}
	D = -1
ak:
	ap = 0
	aq = 16
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = int32(uint32(E) >> (uint(aq) % 32))
	if F != 0 {
		goto al
	}
	ar = ap
am:
	as = 0
	if F != 0 {
		goto an
	}
	G = E
ao:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto ap
	}
	at = as
aq:
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto at
	}
	au = 0
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto ax
	}
	av = 0
ay:
	if L != 0 {
		goto az
	}
	aw = K
aA:
	if l != 0 {
		goto aB
	}
	ax = ar | base.B2i32(E != as) | at | au | av + base.B2i32(1 < uint32(aw))
aC:
	ay = (D^-1)&32 + am + ax
	az = 1
	aA = an - az
	if aA != 0 {
		C = C + 4
		l = l - az
		am = ay
		an = aA
		ao = D
		goto ai
	}
	aB = ay
	goto af
aj:
	D = ao
	goto ak
al:
	ar = aq
	goto am
an:
	G = F
	goto ao
ap:
	at = 8
	goto aq
ar:
	I = H
	goto as
at:
	au = 4
	goto au
av:
	K = J
	goto aw
ax:
	av = 2
	goto ay
az:
	aw = L
	goto aA
aB:
	ax = ap
	goto aC
ag:
	aC = aB
	goto ah
l:
	e = 0
	goto d
m:
	aF = aE
	goto n
o:
	P = O
	goto p
q:
	aG = 8
	goto r
s:
	R = Q
	goto t
u:
	aH = 4
	goto v
w:
	T = S
	goto x
y:
	aI = 2
	goto z
A:
	aJ = U
	goto B
C:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	m.StepsLeft = b
	return 1
F:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8545027)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 113, aN, aN)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto c
H:
	aR = l0
	goto I
J:
	aS = 0
	ai = base.B2i32(l1 == aS) - base.B2i32(l0 == aS)
	goto f
aD:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = ab - bU
	if a4 != 0 {
		k = a4
		goto b
	}
	a5 = ab<<2 - 4
	ac = a5 + o
	a6 = ab + 1
	ad = p + a5
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 - 1
	if a7 <= 0 {
		goto aF
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = 4
	if a9 == a8 {
		ac = ac - ba
		a6 = a7
		ad = ad - ba
		goto aE
	}
	if uint32(a8) < uint32(a9) {
		goto aG
	}
	bb = -1
aH:
	k = bb
	goto b
K:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bT&4 == 0 {
		goto aD
	}
	goto L
M:
	d = f
	goto N
aF:
	ai = 0
	goto f
aG:
	bb = 1
	goto aH
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(p+d<<2)))
	if bV != 0 {
		goto aI
	}
	r = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	bd = r ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	be = 1
	ae = bd&be | r&q
	af = d + be
	goto R
aI:
	r = 0
	goto aJ
T:
	t = 0
	goto U
V:
	u = 0
	goto W
X:
	bY = *(*int32)(unsafe.Add(a, uint32(o+d<<2)))
	if bY != 0 {
		goto aK
	}
	v = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	bo = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	ag = d + 1
	ah = bo | v&j
	goto Y
aK:
	v = 0
	goto aL
aa:
	x = 0
	goto ab
ac:
	y = 0
	goto ad
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, e, G, t, H, u, j, I, c, v, J, w, K, d, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, f, x, aj, y, k, ak, g, l, h, n int32
	var z, o, A, al, am, p, q, B, r, an, ao, s, ap, aq, C, D int32
	var ar, i int32
	m.StepsLeft = b - 1
	E = Fn8067(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		i = 1
		goto c
	}
	e = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if G == 0 {
		i = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+132))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if l2 == 0 {
		goto g
	}
	c = l2
	v = 0
h:
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	P = Fn6919(m, d, N, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		f = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, d, R, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	V = Fn6919(m, d, d, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		f = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Y = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, d, X, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		f = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	ab = Fn6919(m, d, d, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ae = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, w, ad, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn6919(m, d, d, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		f = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = base.B2i32(ai == 0)
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn6431(m, v)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = f
c:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	j = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		i = e
		goto c
	}
	c = j
	v = j
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(ak+y<<2)))
	if uint32(k) <= uint32(g) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = k - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - h
	n = 1
	z = (l - n) & 15
	if h&n == 0 {
		p = h
		q = z
		goto f
	}
	o = 1
	A = h - o
	if l&15 != o {
		p = A
		q = z - o
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	p = A
	q = 15
f:
	if k == g+n {
		goto e
	}
	B = p
	r = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto l
	}
	s = r - 1
m:
	if s != 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	C = 15
o:
	D = B - 2
	if D != 0 {
		B = D
		r = C
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x - 1
	goto d
l:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	s = 15
	goto m
n:
	C = s - 1
	goto o
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, aQ, Z, aR, aa, aS, aT, h, i, ab, ac, F, n, aU, o, ad int32
	var p, ae, af, aV, ag, aW, ah, ai, q, G, j, k, aj, ak, H, r int32
	var aX, s, al, t, am, an, aY, ao, aZ, ap, aq, u, I, J, a0, c int32
	var ar, a1, K, e, a2, f, a3, g, a4, d, a5, a6, a7, a8, a9, as int32
	var at, L, v, ba, w, au, x, av, aw, bb, ax, bc, ay, az, y, N int32
	var aA, aB, O, z, bd, A, aC, B, aD, aE, be, aF, bf, aG, aH, C int32
	var P, l, aI, bg, aJ, Q, bh, D, R, E, S, aK, T, aL, bi, bj int32
	var U, V, aM, W, bk, bl, X, bm, bn, aN, aO, bo, Y int32
	m.StepsLeft = b - 1
	aP = Fn8067(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn8067(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aP != 0 {
		goto q
	}
	aa = 1
	if Z != 0 {
		Y = aa
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aS == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aT == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto r
	}
	ab = 0
s:
	if ab == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != 0 {
		goto u
	}
	n = 1
v:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F != aU {
		q = n
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad < o {
		q = n
		goto d
	}
	if ad <= o {
		goto w
	}
x:
	if F != 0 {
		goto y
	}
	ai = -1
z:
	q = ai
d:
	G = q
i:
	if G != 0 {
		Y = aa
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k != 0 {
		goto A
	}
	aj = 0
B:
	if aj == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto D
	}
	r = 1
E:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != aX {
		u = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if al < s {
		u = r
		goto e
	}
	if al <= s {
		goto F
	}
G:
	if H != 0 {
		goto H
	}
	aq = -1
I:
	u = aq
e:
	I = u
j:
	m.StepsLeft = b
	return base.B2i32(I != 0)
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b
	return base.B2i32(Z == 0)
c:
	m.StepsLeft = b
	return Y
h:
	if l3 != 0 {
		c = l3
		ar = 0
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if J != 0 {
		c = J
		ar = J
		goto k
	}
	m.StepsLeft = b
	return -1
r:
	ab = h
	goto s
t:
	if h != 0 {
		goto J
	}
	ac = base.B2i32(i != 0)
K:
	G = ac
	goto i
J:
	ac = -1
	goto K
u:
	n = -1
	goto v
w:
	p = o<<2 - 4
	ae = o + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = ae - 1
	if af <= 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(aV+p)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(aW+p)))
	if uint32(ah) < uint32(ag) {
		q = n
		goto d
	}
	if uint32(ah) <= uint32(ag) {
		p = p - 4
		ae = af
		goto L
	}
	goto x
M:
	G = 0
	goto i
y:
	ai = 1
	goto z
A:
	aj = j
	goto B
C:
	if j != 0 {
		goto N
	}
	ak = base.B2i32(k != 0)
O:
	I = ak
	goto j
N:
	ak = -1
	goto O
D:
	r = -1
	goto E
F:
	t = s<<2 - 4
	am = s + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am - 1
	if an <= 0 {
		goto Q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(aY+t)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(aZ+t)))
	if uint32(ap) < uint32(ao) {
		u = r
		goto e
	}
	if uint32(ap) <= uint32(ao) {
		t = t - 4
		am = an
		goto P
	}
	goto G
Q:
	I = 0
	goto j
H:
	aq = 1
	goto I
k:
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	K = -1
	m.StepsLeft = b - 1
	e = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if d == 0 {
		l = K
		goto b
	}
	m.StepsLeft = b - 1
	a6 = Fn8066(m, l0, l1, e, f, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		l = K
		goto b
	}
	m.StepsLeft = b - 1
	a8 = Fn8066(m, l0, l2, g, d, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		l = K
		goto b
	}
	if g != 0 {
		goto R
	}
	as = 0
S:
	if as == 0 {
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != 0 {
		goto U
	}
	v = 1
V:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != ba {
		y = v
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au < w {
		y = v
		goto f
	}
	if au <= w {
		goto W
	}
X:
	if L != 0 {
		goto Y
	}
	az = -1
Z:
	y = az
f:
	N = y
l:
	if N != 0 {
		l = 1
		goto b
	}
	if d != 0 {
		goto aa
	}
	aA = 0
ab:
	if aA == 0 {
		goto ac
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 0 {
		goto ad
	}
	z = 1
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != bd {
		C = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC < A {
		C = z
		goto g
	}
	if aC <= A {
		goto af
	}
ag:
	if O != 0 {
		goto ah
	}
	aH = -1
ai:
	C = aH
g:
	P = C
m:
	l = base.B2i32(P != 0)
b:
	if c != 0 {
		goto aj
	}
n:
	m.StepsLeft = b - 1
	Fn6431(m, ar)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Y = l
	goto c
R:
	as = e
	goto S
T:
	if e != 0 {
		goto ak
	}
	at = base.B2i32(g != 0)
al:
	N = at
	goto l
ak:
	at = -1
	goto al
U:
	v = -1
	goto V
W:
	x = w<<2 - 4
	av = w + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = av - 1
	if aw <= 0 {
		goto an
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(bb+x)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(bc+x)))
	if uint32(ay) < uint32(ax) {
		y = v
		goto f
	}
	if uint32(ay) <= uint32(ax) {
		x = x - 4
		av = aw
		goto am
	}
	goto X
an:
	N = 0
	goto l
Y:
	az = 1
	goto Z
aa:
	aA = f
	goto ab
ac:
	if f != 0 {
		goto ao
	}
	aB = base.B2i32(d != 0)
ap:
	P = aB
	goto m
ao:
	aB = -1
	goto ap
ad:
	z = -1
	goto ae
af:
	B = A<<2 - 4
	aD = A + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aD - 1
	if aE <= 0 {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(be+B)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(bf+B)))
	if uint32(aG) < uint32(aF) {
		C = z
		goto g
	}
	if uint32(aG) <= uint32(aF) {
		B = B - 4
		aD = aE
		goto aq
	}
	goto ag
ar:
	P = 0
	goto m
ah:
	aH = 1
	goto ai
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aI != 0 {
		goto as
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = bg - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(bh+aJ<<2)))
	if uint32(Q) <= uint32(D) {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = Q - D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R - E
	S = 1
	aK = (R - S) & 15
	if E&S == 0 {
		U = E
		V = aK
		goto p
	}
	T = 1
	aL = E - T
	if R&15 != T {
		U = aL
		V = aK - T
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bj
	U = aL
	V = 15
p:
	if Q == D+S {
		goto o
	}
	aM = U
	W = V
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto au
	}
	X = W - 1
av:
	if X != 0 {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bn
	aN = 15
ax:
	aO = aM - 2
	if aO != 0 {
		aM = aO
		W = aN
		goto at
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	goto n
as:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aI - 1
	goto n
au:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	X = 15
	goto av
aw:
	aN = X - 1
	goto ax
}
func Fn7100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, f, s, g, t, h, u, v, c, w, x, d, e, y, i int32
	var j, z, k, A, l, B, n, o, p int32
	if l4 == 0 {
		goto b
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	if l2 != 0 {
		goto c
	}
d:
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		o = h
		goto e
	}
	c = int32(uint32(l1) >> 3)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(w) <= uint32(c) {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = z + c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 1
	B = int32(int64(A) | int64(l<<(uint(l1&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(B)
	n = l
h:
	o = n
e:
	p = base.B2i32(o != 0)
i:
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8561883)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 786690, f, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if t == 0 {
		p = g
		goto i
	}
	goto d
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = c + 1
	m.StepsLeft = b - 1
	e = Fn11739(m, x, d, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		n = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	j = d - i
	if j != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	goto g
j:
	base.MemoryFill(m, i+e, int32(0), j)
	goto k
}
func Fn7250(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, b, t, c, h, e, u, n, v, i, f, w, o, x, j, g int32
	var y, p, z, q, k, l, A int32
	var B, C, D, E, F, G, r, H, I int64
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		c = b + 12
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = 0
		if base.B2i32(h == e)|e == e {
			m.StepsLeft = d - 1
			u = Fn18585(m, h)
			a = m.M
			d = m.StepsLeft
			n = u
		} else {
			n = e
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8654441
		v = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
		B = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = 0
		if base.B2i32(i == f)|f == f {
			m.StepsLeft = d - 1
			w = Fn18585(m, i)
			a = m.M
			d = m.StepsLeft
			o = w
		} else {
			o = f
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8660636
		x = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
		D = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = E
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		g = 0
		if base.B2i32(j == g)|g == g {
			m.StepsLeft = d - 1
			y = Fn18585(m, j)
			a = m.M
			d = m.StepsLeft
			p = y
		} else {
			p = g
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8760601
		z = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z
		F = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = G
		q = 3
	} else {
		q = 0
	}
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(k))) = r
	l = l0 + q*20
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = I
	m.G0 = b + 32
	m.StepsLeft = d
	return
}
func Fn7290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, f, l, g, h, n, o, p, q, r, s, t, u, v int32
	var d, i, w, x, y, z, A, B, C, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+104))
	if n != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
f:
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn7006(m, d, c+4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn6496(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6496(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, d, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	j = 1
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
c:
	e = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	f = Fn7006(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	if g < f {
		goto j
	}
	h = g
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	h = f
	goto k
l:
	m.StepsLeft = b - 1
	u = Fn7292(m, l0, l1, l4, l5, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto f
d:
	o = *(*int32)(unsafe.Add(a, _consts[86]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	if o == p {
		goto l
	}
	goto e
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	j = i
	goto h
}
func Fn7323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aI, d, H, aJ, U, V, aK, aL, aM, aN, aO, aP, aQ, aR, I, e int32
	var f, W, X, Y, Z, aa, ab, ac, ad, ae, J, K, g, h, k, af int32
	var aS, ag, aT, l, aU, L, aV, ah, D, N, aW, n, ai, aX, O, aY int32
	var aZ, o, a0, a1, aj, a2, p, ak, a3, al, a4, a5, q, a6, a7, a8 int32
	var r, a9, ba, am, bb, s, bc, bd, be, t, bf, an, bg, bh, E, bi int32
	var bj, bk, bl, b, ao, ap, aq, ar, as, at, au, av, aw, P, Q, i int32
	var j, u, ax, bm, ay, bn, v, bo, R, bp, az, F, S, bq, w, aA int32
	var br, T, bs, bt, x, bu, bv, aB, bw, y, aC, bx, aD, by, bz, z int32
	var bA, bB, bC, A, bD, bE, aE, bF, B, bG, bH, bI, C, bJ, aF, bK int32
	var bL, G, bM, bN, bO, bP, bQ, bR, bS, aG, bT, aH int32
	aI = m.G0
	d = aI - 400
	m.G0 = d
	m.StepsLeft = c - 1
	H = Fn8447(m, l0, 8881865, l3)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	U = 0
	V = d + 160
	m.StepsLeft = c - 1
	aK = Fn8445(m, l2, 32, V, U, H)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn8425(m, H)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aK != 0 {
		goto c
	}
	aG = U
d:
	m.StepsLeft = c - 1
	Fn6408(m, d+160, 64)
	a = m.M
	c = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aH = aG
e:
	m.G0 = d + 400
	m.StepsLeft = c
	return aH
a:
	m.StepsLeft = c
	return 0
b:
	aH = 0
	goto e
c:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	aO = aN & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+191)))
	aQ = aP&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(d)+191)) = uint8(aQ)
	m.StepsLeft = c - 1
	Fn7309(m, d, V)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = d + 320
	m.StepsLeft = c - 1
	Fn7316(m, I, d+80)
	a = m.M
	c = m.StepsLeft
	e = d + 272
	m.StepsLeft = c - 1
	Fn7314(m, e, d, I)
	a = m.M
	c = m.StepsLeft
	f = d + 224
	m.StepsLeft = c - 1
	Fn7314(m, f, d+40, I)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(f)+32))
	X = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+36))
	K = 19
	g = 25
	h = 26
	k = ((W+(X+(Y+(Z+(aa+(ab+(ac+(ad+(ae+(J*K+16777216)>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+J)>>(uint(g)%32)*K + ae
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
	af = 16
	aS = int32(uint32(k) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(aS)
	ag = 8
	aT = int32(uint32(k) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aT)
	l = ad + k>>(uint(h)%32)
	aU = int32(uint32(l) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(aU)
	L = 6
	aV = int32(uint32(l) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aV)
	ah = 24
	D = 3
	N = 2
	aW = int32(uint32(k)>>(uint(ah)%32))&D | l<<(uint(N)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(aW)
	n = ac + l>>(uint(g)%32)
	ai = 13
	aX = int32(uint32(n) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(aX)
	O = 5
	aY = int32(uint32(n) >> (uint(O) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(aY)
	aZ = n<<(uint(D)%32) | int32(uint32(l&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(aZ)
	o = ab + n>>(uint(h)%32)
	a0 = int32(uint32(o) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(a0)
	a1 = int32(uint32(o) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(a1)
	aj = 21
	a2 = o<<(uint(O)%32) | int32(uint32(n&65011712)>>(uint(aj)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a2)
	p = aa + o>>(uint(g)%32)
	ak = 18
	a3 = int32(uint32(p) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(a3)
	al = 10
	a4 = int32(uint32(p) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(a4)
	a5 = int32(uint32(p) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(a5)
	q = Z + p>>(uint(h)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(q)
	a6 = p<<(uint(L)%32) | int32(uint32(o&33030144)>>(uint(K)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(a6)
	a7 = int32(uint32(q) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(a7)
	a8 = int32(uint32(q) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(a8)
	r = Y + q>>(uint(g)%32)
	a9 = int32(uint32(r) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(a9)
	ba = int32(uint32(r) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ba)
	am = 1
	bb = int32(uint32(q)>>(uint(ah)%32))&am | r<<(uint(am)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(bb)
	s = X + r>>(uint(h)%32)
	bc = int32(uint32(s) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(bc)
	bd = int32(uint32(s) >> (uint(O) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(bd)
	be = s<<(uint(D)%32) | int32(uint32(r&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(be)
	t = W + s>>(uint(g)%32)
	bf = int32(uint32(t) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(bf)
	an = 4
	bg = int32(uint32(t) >> (uint(an) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(bg)
	bh = t<<(uint(an)%32) | int32(uint32(s&31457280)>>(uint(aj)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(bh)
	E = J + t>>(uint(h)%32)
	bi = int32(uint32(E) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(bi)
	bj = int32(uint32(E) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(bj)
	bk = int32(uint32(E&33292288) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bk)
	bl = E<<(uint(L)%32) | int32(uint32(t&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(bl)
	b = d + 368
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Q = 19
	i = 25
	j = 26
	u = ((ao+(ap+(aq+(ar+(as+(at+(au+(av+(aw+(P*Q+16777216)>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32)+P)>>(uint(i)%32)*Q + aw
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	ax = 16
	bm = int32(uint32(u) >> (uint(ax) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bm)
	ay = 8
	bn = int32(uint32(u) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bn)
	v = av + u>>(uint(j)%32)
	bo = int32(uint32(v) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bo)
	R = 6
	bp = int32(uint32(v) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bp)
	az = 24
	F = 3
	S = 2
	bq = int32(uint32(u)>>(uint(az)%32))&F | v<<(uint(S)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bq)
	w = au + v>>(uint(i)%32)
	aA = 13
	br = int32(uint32(w) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(br)
	T = 5
	bs = int32(uint32(w) >> (uint(T) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bs)
	bt = w<<(uint(F)%32) | int32(uint32(v&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bt)
	x = at + w>>(uint(j)%32)
	bu = int32(uint32(x) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bu)
	bv = int32(uint32(x) >> (uint(F) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bv)
	aB = 21
	bw = x<<(uint(T)%32) | int32(uint32(w&65011712)>>(uint(aB)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bw)
	y = as + x>>(uint(i)%32)
	aC = 18
	bx = int32(uint32(y) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bx)
	aD = 10
	by = int32(uint32(y) >> (uint(aD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(by)
	bz = int32(uint32(y) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bz)
	z = ar + y>>(uint(j)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(z)
	bA = y<<(uint(R)%32) | int32(uint32(x&33030144)>>(uint(Q)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bA)
	bB = int32(uint32(z) >> (uint(ax) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bB)
	bC = int32(uint32(z) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bC)
	A = aq + z>>(uint(i)%32)
	bD = int32(uint32(A) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bD)
	bE = int32(uint32(A) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bE)
	aE = 1
	bF = int32(uint32(z)>>(uint(az)%32))&aE | A<<(uint(aE)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bF)
	B = ap + A>>(uint(j)%32)
	bG = int32(uint32(B) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bG)
	bH = int32(uint32(B) >> (uint(T) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bH)
	bI = B<<(uint(F)%32) | int32(uint32(A&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bI)
	C = ao + B>>(uint(i)%32)
	bJ = int32(uint32(C) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bJ)
	aF = 4
	bK = int32(uint32(C) >> (uint(aF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bK)
	bL = C<<(uint(aF)%32) | int32(uint32(B&31457280)>>(uint(aB)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bL)
	G = P + C>>(uint(j)%32)
	bM = int32(uint32(G) >> (uint(aD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bM)
	bN = int32(uint32(G) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bN)
	bO = int32(uint32(G&33292288) >> (uint(aC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bO)
	bP = G<<(uint(R)%32) | int32(uint32(C&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	bS = bQ ^ bR<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bS)
	aG = 1
	goto d
}
func Fn7393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, j, k, I, c, l, ac, n, ad, J, K, ae, L, o int32
	var p, q, N, O, d, r, af, s, ag, P, Q, ah, R, t, u, v int32
	var S, T, e, w, ai, x, aj, U, V, ak, W, y, f, g, X, Y int32
	var z, Z, aa, A, B, C, h, ab, D, E, i int32
	F = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if F != G {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k != 0 {
		goto d
	}
	I = 0
e:
	if I == 0 {
		goto f
	}
	c = j
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	n = Fn6282(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	J = Fn6282(m, ad)
	b = m.M
	a = m.StepsLeft
	if n != J {
		L = J
		goto h
	}
	K = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ae != 0 {
		c = c + K
		l = l + K
		goto g
	}
	L = n
h:
	o = n - L
i:
	if o != 0 {
		i = o
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q != 0 {
		goto j
	}
	N = 0
k:
	if N == 0 {
		goto l
	}
	d = p
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	s = Fn6282(m, af)
	b = m.M
	a = m.StepsLeft
	ag = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	P = Fn6282(m, ag)
	b = m.M
	a = m.StepsLeft
	if s != P {
		R = P
		goto n
	}
	Q = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ah != 0 {
		d = d + Q
		r = r + Q
		goto m
	}
	R = s
n:
	t = s - R
o:
	if t != 0 {
		i = t
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if v != 0 {
		goto p
	}
	S = 0
q:
	if S == 0 {
		goto r
	}
	e = u
	w = v
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	x = Fn6282(m, ai)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	m.StepsLeft = a - 1
	U = Fn6282(m, aj)
	b = m.M
	a = m.StepsLeft
	if x != U {
		W = U
		goto t
	}
	V = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ak != 0 {
		e = e + V
		w = w + V
		goto s
	}
	W = x
t:
	y = x - W
u:
	if y != 0 {
		i = y
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if g != 0 {
		goto v
	}
	X = 0
w:
	if X == 0 {
		goto x
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(z == 0)|base.B2i32(z != Z) != 0 {
		D = z
		E = Z
		goto b
	}
	aa = 1
	A = f + aa
	B = g + aa
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if h == 0 {
		D = h
		E = C
		goto b
	}
	ab = 1
	if h == C {
		A = A + ab
		B = B + ab
		goto y
	}
	D = h
	E = C
b:
	i = D - E
a:
	m.StepsLeft = a
	return i
c:
	if F < G {
		goto z
	}
	H = 1
A:
	m.StepsLeft = a
	return H
z:
	H = -1
	goto A
d:
	I = j
	goto e
f:
	if j == 0 {
		o = base.B2i32(k != 0)
		goto i
	}
	m.StepsLeft = a
	return -1
j:
	N = p
	goto k
l:
	O = 0
	if p == O {
		t = base.B2i32(q != O)
		goto o
	}
	m.StepsLeft = a
	return -1
p:
	S = u
	goto q
r:
	T = 0
	if u == T {
		y = base.B2i32(v != T)
		goto u
	}
	m.StepsLeft = a
	return -1
v:
	X = f
	goto w
x:
	if f != 0 {
		goto B
	}
	Y = base.B2i32(g != 0)
C:
	m.StepsLeft = a
	return Y
B:
	Y = -1
	goto C
}
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, d, l, n, e, o, p, q, f, g, r, s, t, u int32
	var v, w, x, y, z, A, B, C, h, D, i int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 24, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n == 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn11740(m, p, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if l3 == f {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn6295(m, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn8024(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6418(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8226(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn11740(m, y, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8410637)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524299, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	i = 1
	goto f
g:
	m.StepsLeft = a - 1
	d = Fn6587(m, 13251808)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 0 {
		goto d
	}
	goto h
i:
	m.StepsLeft = a - 1
	e = Fn6420(m, 3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, U, f, d, V, e, i, W, X, Y, c, z, A, B, C, D int32
	var E, j, k, F, l, n, o, g, G, p, q, Z, aa, H, I, J int32
	var K, L, N, r, s, O, t, u, v, h, P, w, x, ab, ac, Q int32
	var R, ad, ae, af, S, ag, ah, T, ai, aj int32
	_ = ae
	y = 0
	if l2 == y {
		goto i
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = U
j:
	m.StepsLeft = a - 1
	d = Fn6251(m, f)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8444694)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524303, T, T)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn6264(m, d, 3457)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	f = -1
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	if 0 < f {
		goto l
	}
m:
	m.StepsLeft = a
	return d
l:
	e = y
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(e < i) != 0 {
		c = i
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)))
	if W <= e {
		c = 0
		goto e
	}
	X = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(X+e<<2)))
	c = Y
e:
	z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	A = 8601073
	m.StepsLeft = a - 1
	B = Fn18585(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn18587(m, z, A, B)
	b = m.M
	a = m.StepsLeft
	if C != 0 {
		goto o
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(z+B))))
	E = base.B2i32(D != 46) & base.B2i32(D != 0)
p:
	if E != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	if base.B2i32(k == 0)|base.B2i32(k != F) != 0 {
		p = k
		q = F
		goto f
	}
	l = j + 1
	n = 8397814
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if g == 0 {
		p = g
		q = o
		goto f
	}
	G = 1
	if g == o {
		l = l + G
		n = n + G
		goto q
	}
	p = g
	q = o
f:
	if p-q != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Z = Fn7479(m, l1, d, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
g:
	S = e + 1
	if f != S {
		e = S
		goto n
	}
	goto m
c:
	H = *(*int32)(unsafe.Add(b, uint32(c)+4))
	I = 8601073
	m.StepsLeft = a - 1
	J = Fn18585(m, I)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn18587(m, H, I, J)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(H+J))))
	N = base.B2i32(L != 46) & base.B2i32(L != 0)
s:
	if N != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	if base.B2i32(s == 0)|base.B2i32(s != O) != 0 {
		w = s
		x = O
		goto h
	}
	t = r + 1
	u = 8638077
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if h == 0 {
		w = h
		x = v
		goto h
	}
	P = 1
	if h == v {
		t = t + P
		u = u + P
		goto t
	}
	w = h
	x = v
h:
	if w-x != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ab = Fn7479(m, l1, d, 1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	goto g
o:
	E = C
	goto p
d:
	Q = 0
	m.StepsLeft = a - 1
	R = Fn7480(m, Q, l1, c, Q)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	ae = Fn6261(m, d, R)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
r:
	N = K
	goto s
}
func Fn7547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, e, k, g, u, l, v, w, h, x, y, z, d, i, n int32
	var A, B, C, o, j, D, p, E, F, G, H, q, r, I, s, J int32
	var K, c int32
	f = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == f {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		goto d
	}
	s = 1
	m.StepsLeft = b - 1
	J = Fn6326(m, l0, 8896969, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 1 {
		c = s
		goto a
	}
c:
	c = -1
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
d:
	if k <= 0 {
		c = f
		goto a
	}
	g = e + 14
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	h = 2
	m.StepsLeft = b - 1
	x = Fn6326(m, l0, g, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 2 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < 2 {
		c = h
		goto a
	}
	d = 1
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 35
	A = base.I32_div_u_s(d, n)
	if d == A*n {
		goto f
	}
	o = i
g:
	j = e + 14
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(D+d))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(F)
	m.StepsLeft = b - 1
	G = Fn6326(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 2 {
		goto c
	}
	q = o + 2
	r = d + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < I {
		d = r
		i = q
		goto e
	}
	c = q
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	B = Fn6326(m, l0, 8975066, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 2 {
		goto c
	}
	o = i + 2
	goto g
}
func Fn7588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, r, s, t, f, u, v, l, w, n, x, y, z, o int32
	var A, B, C, g, d, D, E, F, G, p, H, I, J, K, L, h int32
	var i, j, N, k int32
	e = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if r&512 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn8444(m, f, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	o = l0
i:
	m.StepsLeft = a - 1
	A = Fn8439(m, o, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8430(m, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	k = 0
d:
	m.G0 = c + 80
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn8405(m, j)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = i
	goto d
c:
	g = -1
	m.StepsLeft = a - 1
	d = Fn8406(m, l4, l3, l5)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		i = g
		j = e
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn7585(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		h = g
		goto e
	}
	if l0 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = G
k:
	m.StepsLeft = a - 1
	H = Fn8421(m, d, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		h = g
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	K = Fn7586(m, d, l1, l2, c+16, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
e:
	i = h
	j = d
	goto b
f:
	m.StepsLeft = a - 1
	s = Fn8439(m, l0, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	i = e
	j = e
	goto b
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, l, 8411446)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = l
	goto d
h:
	o = f
	goto i
j:
	p = 0
	goto k
}
func Fn7659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, c, v, w, x, g, y, z, j, k, A, l, B, C, n int32
	var o, D, f, E, p, h, F, G, H, I, q, i, J, e int32
	var r, s, K, L, N, t int64
	_ = E
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v - 23 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = d
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	g = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	if base.B2i32(uint32(z-48) < 10) == 0 {
		e = d
		goto a
	}
	j = 1
	k = g + j
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = A - j
	if k < l {
		g = k
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+l))))
	if C != 90 {
		e = d
		goto a
	}
	if l1 != 0 {
		goto h
	}
	n = 8
	o = c + n
	D = m.G0
	f = D - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	s = 1000000000
	m.StepsLeft = b - 1
	E = Fn18408(m, 0, s, f+n)
	a = m.M
	b = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	L = base.I64_div_u_s(K, s)
	if o != 0 {
		goto i
	}
j:
	m.G0 = f + 16
	N = *(*int64)(unsafe.Add(a, uint32(c)+8))
	t = N
k:
	p = 0
	m.StepsLeft = b - 1
	h = Fn7091(m, p, t, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if h == 0 {
		i = d
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn7092(m, c+8, c+4, l0, h)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		i = d
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= H|I {
		goto l
	}
	q = 1
m:
	i = q
d:
	m.StepsLeft = b - 1
	Fn7088(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	e = i
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 15 {
		e = d
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 13 {
		goto b
	}
	e = d
	goto a
h:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	t = r
	goto k
i:
	*(*int64)(unsafe.Add(a, uint32(o))) = L
	goto j
c:
	m.StepsLeft = b
	return 0
l:
	q = -1
	goto m
}
func Fn7681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, c, l, n, o, p, q, r, s, t, f, u, v, w, x int32
	var g, y, h, z, A, i, B, j, C, D, d int32
	e = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8993003
	m.StepsLeft = a - 1
	l = Fn6342(m, l0, 8950776, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn6545(m, l0, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		d = e
		goto b
	}
	if l2 != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn6568(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn7563(m, f, c+24, c+28)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	g = Fn8828(m, 0, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+84))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, 8, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8993003
	m.StepsLeft = a - 1
	r = Fn6342(m, l0, 8853125, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		d = e
		goto b
	}
	goto e
c:
	m.StepsLeft = a - 1
	i = Fn6326(m, l0, 8992977, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 1
	if base.B2i32(l2 == 0)|base.B2i32(i != j) != 0 {
		d = base.B2i32(i == j)
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn7682(m, l0, l2, 8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto b
}
func Fn7695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, d, f, x, y, z int32
	_, _, _, _, _, _, _ = h, j, l, o, q, u, y
	g = m.G0
	c = g - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8993003
	m.StepsLeft = b - 1
	h = Fn6342(m, l2, 8950045, c+32)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn6342(m, l2, 8646955, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	o = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	q = Fn6342(m, l2, 8951221, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	u = Fn6545(m, l2, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	y = Fn6342(m, l2, 8503514, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	j = Fn7546(m, l2, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, c, t, u, j, v, w, g, d, x, y, z int32
	var k, A, e, h, B, C, D, i, l, E, F, G, n, H, f, I int32
	var J, K int32
	_ = F
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o == 64 {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn8485(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
e:
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	g = w
h:
	m.StepsLeft = a - 1
	d = Fn6251(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8798020)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524303, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
b:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if I == 64 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn6264(m, c, 3456)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	p = Fn7772(m, l0, l1+1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8671106)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 150, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	e = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(e < h) != 0 {
		i = h
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	if B <= e {
		i = 0
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+4))
	D = *(*int32)(unsafe.Add(b, uint32(C+e<<2)))
	i = D
c:
	m.StepsLeft = a - 1
	l = Fn7480(m, h, l0, i, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	F = Fn6261(m, d, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = e + 1
	if g != n {
		e = n
		goto l
	}
	f = d
	goto b
g:
	g = -1
	goto h
i:
	if 0 < g {
		goto k
	}
	f = d
	goto b
m:
	m.StepsLeft = a - 1
	Fn6264(m, d, 3457)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	goto b
j:
	m.StepsLeft = a - 1
	Fn7773(m, l0, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
}
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, p, A, B, i, f, q, j, d, r, C, s, D, g, k int32
	var t, l, n, e, u, E, v, F, h, o, w, G, H, I, J, x int32
	var y, K, L int32
	_, _, _, _ = A, G, I, K
	z = m.G0
	c = z - 32
	m.G0 = c
	p = 8993003
	*(*int32)(unsafe.Add(b, uint32(c+16))) = p
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3 + 2
	m.StepsLeft = a - 1
	A = Fn6342(m, l0, 8503654, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	f = 13246288
	q = 8733495
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	d = 0
	if base.B2i32(l2 == d)|base.B2i32(j < d) != 0 {
		g = d
		goto b
	}
	r = int32(uint32(j) >> 3)
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	if C <= r {
		g = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if s == 0 {
		g = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(s+r))))
	g = int32(uint32(D)>>(uint((j^-1)&7)%32)) & 1
b:
	if g == 0 {
		goto f
	}
	o = f
	w = q
g:
	if i&1 != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	I = Fn6330(m, l0, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if x != 0 {
		i = 1
		f = o + 12
		q = x
		goto e
	}
i:
	y = 8992977
j:
	m.StepsLeft = a - 1
	K = Fn6330(m, l0, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
k:
	if i&1 != 0 {
		goto i
	}
	y = 8983090
	goto j
f:
	k = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(k+16)))
	if t == 0 {
		goto k
	}
	l = k + 12
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	e = 0
	if base.B2i32(l2 == e)|base.B2i32(n < e) != 0 {
		h = e
		goto c
	}
	u = int32(uint32(n) >> 3)
	E = *(*int32)(unsafe.Add(b, uint32(l2)))
	if E <= u {
		h = e
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if v == 0 {
		h = e
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(v+u))))
	h = int32(uint32(F)>>(uint((n^-1)&7)%32)) & 1
c:
	if h == 0 {
		k = l
		goto l
	}
	o = l
	w = t
	goto g
h:
	m.StepsLeft = a - 1
	G = Fn6330(m, l0, 8951942)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, n, e, o, h, p, g, i, q, j, r, s, k, t, l int32
	var d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	f = c & 2
	if l2 != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	if c&4 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
d:
	if f == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&4 == 0 {
		m.StepsLeft = a
		return 0
	}
f:
	if c&1 != 0 {
		goto g
	}
	e = 8256
	o = base.B2i32(c&e == e)
	if c&e == e {
		goto h
	}
	h = 4
i:
	if f|o != 0 {
		d = h
		goto a
	}
	if c&8 == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if p&7 == 0 {
		goto c
	}
	m.StepsLeft = a
	return 5
g:
	m.StepsLeft = a
	return int32(uint32(c)>>4) & 1
h:
	h = 3
	goto i
c:
	m.StepsLeft = a
	return 0
b:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+140))
	if q != 64 {
		goto j
	}
	m.StepsLeft = a - 1
	j = Fn7453(m, l1, 126)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto k
	}
	if 0 <= j {
		goto l
	}
m:
	d = 1
	goto a
e:
	g = 0
	if c&4 == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if base.B2i32(i == 0)|i&-193 != 0 {
		d = g
		goto a
	}
	goto b
j:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
l:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	k = Fn7435(m, s, j)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = base.B2i32(0 < t)
o:
	if l == 0 {
		d = 0
		goto a
	}
	goto m
n:
	l = 0
	goto o
}
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, B, C, D, g, E, c, h, v, i, j, k, d, w, l, n int32
	var x, F, G, o, y, p, q, r, e, z, s, t, H, I, A, J int32
	var f int32
	m.StepsLeft = a - 1
	u = Fn8153(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if u <= 0 {
		f = u
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if C != 2 {
		f = 0
		goto b
	}
	if l0 == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	g = Fn8152(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.B2i32(l0 != 7)|base.B2i32(g <= 0) != 0 {
		f = g
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	if base.B2i32(h == 0)|base.B2i32(h != v) != 0 {
		l = h
		n = v
		goto c
	}
	i = c + 1
	j = 8446881
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if d == 0 {
		l = d
		n = k
		goto c
	}
	w = 1
	if d == k {
		i = i + w
		j = j + w
		goto h
	}
	l = d
	n = k
c:
	if l-n != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
j:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8761533)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 147, A, A)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = -2
	goto b
k:
	*(*int64)(unsafe.Add(b, uint32(l2)+20)) = 4294967294
	goto d
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	if base.B2i32(o == 0)|base.B2i32(o != y) != 0 {
		s = o
		t = y
		goto e
	}
	p = c + 1
	q = 8637860
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if e == 0 {
		s = e
		t = r
		goto e
	}
	z = 1
	if e == r {
		p = p + z
		q = q + z
		goto l
	}
	s = e
	t = r
e:
	if s-t != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 1
	goto j
f:
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = x
	m.StepsLeft = a - 1
	F = Fn8152(m, 1, l1, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return F
m:
	x = 8637859
	goto f
g:
	D = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	switch D {
	case 0:
		x = 8446880
		goto f
	case 1:
		goto m
	default:
		goto d
	}
}
func Fn8284(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, n, g, h, d, o, p, q, i, j, k, r, s, t, u int32
	var v, w, x, l, y, z, f int32
	var A, B int64
	e = 0
	m.StepsLeft = c - 1
	b = Fn11737(m, 56, 8993003, e)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 912 {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto e
	}
f:
	A = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	s = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if t != 0 {
		goto g
	}
h:
	f = 1
b:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	i = 6
	goto d
e:
	m.StepsLeft = c - 1
	k = Fn6500(m, j)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k == 0 {
		f = e
		goto b
	}
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	Fn11740(m, u, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = c - 1
	l = Fn6298(m, w, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		f = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	goto h
}
func Fn8307(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, j, c, k, l, n, o, p, q, g, r, s, h, t, i int32
	var u, v, w, f int32
	var x, y int64
	e = 0
	m.StepsLeft = d - 1
	b = Fn11737(m, 60, 8993003, e)
	a = m.M
	d = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589936640
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = d - 1
	g = Fn6541(m, q)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != 0 {
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	f = 1
b:
	m.StepsLeft = d
	return f
a:
	m.StepsLeft = d
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = d - 1
	i = Fn6298(m, h, t)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if i == 0 {
		f = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto d
}
func Fn8326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, g, o, i, p, h, q, e, f, r, j, d, s, t, u int32
	var v, w, x, k, y int32
	var z, A, B, C, l, D, E int64
	n = m.G0
	b = n - 112
	m.G0 = b
	m.StepsLeft = c - 1
	g = Fn8574(m, l6)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	i = Fn7018(m, l7, 8819099, l8)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	h = Fn7014(m, i)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	k = 0
c:
	m.StepsLeft = c - 1
	Fn6756(m, i)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 112
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
b:
	e = b + 32
	f = 0
	if base.B2i32(g == f)|f == f {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8426843
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8405256
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8551511
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	D = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = E
	m.StepsLeft = c - 1
	v = Fn7016(m, h, l0, l1, e)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7015(m, h)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = base.B2i32(0 < v)
	goto c
d:
	m.StepsLeft = c - 1
	r = Fn18585(m, g)
	a = m.M
	c = m.StepsLeft
	j = r
	goto e
}
func Fn8327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, g, q, d, f, r, h, s, t, u, i int32
	var v, e int32
	var j, w, x int64
	k = m.G0
	c = k - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8487057)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	i = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 147, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 408 {
		e = -1
		goto b
	}
c:
	if uint32(l1-2) < 4294967293 {
		e = -2
		goto b
	}
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8688068
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	w = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = x
	m.StepsLeft = b - 1
	h = Fn8415(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != -2 {
		e = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8687606)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&8 != 0 {
		goto g
	}
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn8352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, w, d, k, h, l, x, n, o, f, p, i, q, y, r, s int32
	var t, g, j, z, A, B, u, C, D, E, F, G, H, I, J, K int32
	var v, L, N, e int32
	c = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	if l0 == c {
		e = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	h = l1
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn18578(m, 8766569, l)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	n = h + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		h = n
		l = o
		goto f
	}
c:
	f = 0
h:
	if l2 != 0 {
		goto i
	}
	g = c
j:
	if f|g == 0 {
		e = c
		goto a
	}
	if g == 0 {
		goto d
	}
	j = l0 + 68
	z = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	A = Fn6724(m, g, j, z, d+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if u == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn6426(m, D, u, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	e = c
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
g:
	f = h
	goto h
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	i = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn18578(m, 8415747, q)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto l
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto k
	}
e:
	t = 0
m:
	g = t
	goto j
l:
	t = i
	goto m
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l0 + 9
	if f != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	J = Fn8351(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		e = c
		goto a
	}
o:
	v = 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	N = L | v
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(N)
	e = v
	goto a
b:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	F = Fn6724(m, f, d+4, 57, d+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		e = c
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+8))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if H == I {
		goto o
	}
	e = c
	goto a
}
func Fn8357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, p, i, c, e, q, r, s, t, u, j, v, k, d, w int32
	var x, y, l, z, n, A, o, B, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g != 0 {
		goto e
	}
	l = 116
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, n, 8699317)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, l, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = n
d:
	m.StepsLeft = a
	return f
e:
	h = 32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(b, uint32(p)))
	switch i - 1034 {
	case 0:
		c = h
		goto b
	case 1:
		goto g
	default:
	}
	if i == 1087 {
		c = h
		goto b
	}
	c = 57
b:
	m.StepsLeft = a - 1
	e = Fn6298(m, g+9, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = Fn6558(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 32
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(b, uint32(v)))
	switch k - 1034 {
	case 0:
		d = j
		goto c
	case 1:
		goto h
	default:
	}
	if k == 1087 {
		d = j
		goto c
	}
	d = 57
c:
	m.StepsLeft = a - 1
	w = Fn7412(m, l0, t, -1, 0, e, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = 1
		goto d
	}
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 524299
	goto f
g:
	c = 56
	goto b
a:
	m.StepsLeft = a
	return 0
h:
	d = 56
	goto c
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, o, i, g, j, k, p, l, q, d, e, n, b, f int32
	c = 0
	if l1 == c {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if k == 0 {
		f = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	switch d - 1034 {
	case 0:
		e = l
		goto b
	case 1:
		goto g
	default:
	}
	if d == 1087 {
		e = l
		goto b
	}
	e = 57
b:
	if uint32(p) < uint32(e) {
		f = c
		goto a
	}
	n = 32
	switch d - 1034 {
	case 0:
		b = n
		goto c
	case 1:
		goto h
	default:
	}
	if d == 1087 {
		b = n
		goto c
	}
	b = 57
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, k, b)
d:
	f = 1
a:
	return f
f:
	h = 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	switch i - 1034 {
	case 0:
		g = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		g = h
		goto e
	}
	g = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto d
g:
	e = 56
	goto b
h:
	b = 56
	goto c
}
func Fn8371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, n, i, f, j, o, k, p, c, d, l, b, g int32
	e = 0
	if l1 == e {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		g = e
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	switch c - 1034 {
	case 0:
		d = k
		goto a
	case 1:
		goto g
	default:
	}
	if c == 1087 {
		d = k
		goto a
	}
	d = 57
a:
	if uint32(o) < uint32(d) {
		g = e
		goto d
	}
	l = 32
	switch c - 1034 {
	case 0:
		b = l
		goto b
	case 1:
		goto h
	default:
	}
	if c == 1087 {
		b = l
		goto b
	}
	b = 57
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, l1, j+9, b)
c:
	g = 1
d:
	return g
f:
	h = 32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	switch i - 1034 {
	case 0:
		f = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		f = h
		goto e
	}
	f = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto c
g:
	d = 56
	goto a
h:
	b = 56
	goto b
}
func Fn8466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, o, p, e, q, r, s, f, t, g, u, v, w, h int32
	var x, y, z, i, A, B, C, j, D, k, c int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402477)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 108, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn8227(m, d, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch g + 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		k = g
		goto j
	default:
	}
k:
	k = 0
j:
	c = k
b:
	m.StepsLeft = a
	return c
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	d = Fn7408(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402418)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	goto b
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402418)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 117, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402418)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 115, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto b
i:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402418)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 116, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn8528(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, e, f, o, c, p, g, h, q, r, s, t, i, u, v int32
	var j, w, k, x, y, l, z int32
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if n != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	base.MemoryFill(m, l0, int32(0), int32(156))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	goto g
e:
	m.StepsLeft = b - 1
	Fn11740(m, l, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = y
	goto e
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g - h
	if h < g {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn11740(m, q, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn11491(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = c
	goto e
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto l
	}
b:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if j == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, j, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, j, y, k, z, p, q, A, r, s, B, g, l, C int32
	var n, D, t, u, E, v, w, o, h, F, x, d, G, H, I, J int32
	var K, L, N, O, P int32
	var e int64
	_ = L
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	f = l2
	j = 8832266
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	k = Fn6282(m, y)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	p = Fn6282(m, z)
	a = m.M
	b = m.StepsLeft
	if k != p {
		r = p
		goto e
	}
	q = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 0 {
		f = f + q
		j = j + q
		goto d
	}
	r = k
e:
	if k-r == 0 {
		goto f
	}
	g = l2
	l = 8829400
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	n = Fn6282(m, C)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	t = Fn6282(m, D)
	a = m.M
	b = m.StepsLeft
	if n != t {
		v = t
		goto h
	}
	u = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 0 {
		g = g + u
		l = l + u
		goto g
	}
	v = n
h:
	if n-v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w + 4
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	h = 0
	if base.B2i32(o == h)|h == h {
		goto i
	}
	x = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8544112
c:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	d = Fn8403(m, l0, l2, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn6888(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn8412(m, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn6889(m, d, i+-4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn8405(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.G0 = c - -64
	m.StepsLeft = b
	return P
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s + 4
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8468295
	goto c
i:
	m.StepsLeft = b - 1
	F = Fn18585(m, o)
	a = m.M
	b = m.StepsLeft
	x = F
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aI, d, o, y, z, g, aJ, A, p, B, h, i, C, q, D int32
	var E, F, G, H, I, J, K, L, N, O, P, r, Q, R, S, T int32
	var U, V, j, W, X, Y, Z, aa, ab, ac, ad, s, e, ae, t, af int32
	var k, l, ag, u, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var v, at, au, av, aw, ax, ay, n, az, aA, aB, aC, aD, aE, aF, w int32
	var aG, f, x, aH int32
	var aK, aL int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l2 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+396))
	if aI&-2 == 2 {
		aH = 0
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+368))
	o = *(*int32)(unsafe.Add(b, uint32(c)+376))
	if o != 0 {
		goto d
	}
	s = l1
	e = l2
e:
	if uint32(d) <= uint32(e) {
		goto f
	}
	f = e
g:
	if f == 0 {
		goto a
	}
	if f == 0 {
		x = f
		goto b
	}
	base.MemoryCopy(m, c+200, s+e-f, f)
	x = f
b:
	*(*int32)(unsafe.Add(b, uint32(c)+376)) = x
a:
	aH = 1
c:
	m.StepsLeft = a
	return aH
d:
	y = c + 200
	z = y + o
	g = d - o
	if uint32(l2) < uint32(g) {
		goto h
	}
	if g != 0 {
		goto i
	}
j:
	if uint32(d) <= uint32(d) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(c)+376)) = 0
	s = g + l1
	e = l2 - g
	goto e
h:
	if l2 != 0 {
		goto m
	}
n:
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+376))
	x = aJ + l2
	goto b
m:
	base.MemoryCopy(m, z, l1, l2)
	goto n
i:
	base.MemoryCopy(m, z, l1, g)
	goto j
k:
	A = int32(uint32(d) >> 3)
	p = y
	B = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A != 0 {
		goto p
	}
	ac = p
q:
	m.StepsLeft = a - 1
	Fn8587(m, c)
	b = m.M
	a = m.StepsLeft
	ad = B - d
	if uint32(d) <= uint32(ad) {
		p = ac
		B = ad
		goto o
	}
	goto l
p:
	h = p
	i = c
	C = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int64)(unsafe.Add(b, uint32(i)))
	q = 4
	D = *(*int32)(unsafe.Add(b, uint32(h+q)))
	E = -1431655766
	F = 3
	G = -858993460
	H = 5
	I = -252645136
	J = D & E * F & G * H & I
	K = 17
	L = *(*int32)(unsafe.Add(b, uint32(h)))
	N = 16
	O = 1431655765
	P = L & O
	r = 1
	Q = 858993459
	R = (int32(uint32(P)>>(uint(r)%32)) | P) & Q
	S = 2
	T = 252645135
	U = (int32(uint32(R)>>(uint(S)%32)) | R) & T
	V = int32(uint32(U)>>(uint(q)%32)) | U
	j = 8
	W = D & O
	X = (int32(uint32(W)>>(uint(r)%32)) | W) & Q
	Y = (int32(uint32(X)>>(uint(S)%32)) | X) & T
	Z = (int32(uint32(Y)>>(uint(q)%32)) | Y) & 16711935
	*(*int64)(unsafe.Add(b, uint32(i))) = aK ^ (base.I64_extend_i32_u(J*K&-16777216|int32(uint32(L&E*F&G*H&I*K&-16711936*257)>>(uint(N)%32))|J*4352&16711680)<<32 | base.I64_extend_i32_u(V&255|int32(uint32(V)>>(uint(j)%32))&65280|(int32(uint32(Z)>>(uint(j)%32))|Z)<<(uint(N)%32)))
	aa = h + j
	ab = C - r
	if ab != 0 {
		h = aa
		i = i + j
		C = ab
		goto r
	}
	ac = aa
	goto q
f:
	if uint32(d) <= uint32(e) {
		goto s
	}
	aG = e
t:
	f = aG
	goto g
s:
	ae = int32(uint32(d) >> 3)
	t = s
	af = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae != 0 {
		goto v
	}
	aF = t
w:
	m.StepsLeft = a - 1
	Fn8587(m, c)
	b = m.M
	a = m.StepsLeft
	w = af - d
	if uint32(d) <= uint32(w) {
		t = aF
		af = w
		goto u
	}
	aG = w
	goto t
v:
	k = t
	l = c
	ag = ae
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = *(*int64)(unsafe.Add(b, uint32(l)))
	u = 4
	ah = *(*int32)(unsafe.Add(b, uint32(k+u)))
	ai = -1431655766
	aj = 3
	ak = -858993460
	al = 5
	am = -252645136
	an = ah & ai * aj & ak * al & am
	ao = 17
	ap = *(*int32)(unsafe.Add(b, uint32(k)))
	aq = 16
	ar = 1431655765
	as = ap & ar
	v = 1
	at = 858993459
	au = (int32(uint32(as)>>(uint(v)%32)) | as) & at
	av = 2
	aw = 252645135
	ax = (int32(uint32(au)>>(uint(av)%32)) | au) & aw
	ay = int32(uint32(ax)>>(uint(u)%32)) | ax
	n = 8
	az = ah & ar
	aA = (int32(uint32(az)>>(uint(v)%32)) | az) & at
	aB = (int32(uint32(aA)>>(uint(av)%32)) | aA) & aw
	aC = (int32(uint32(aB)>>(uint(u)%32)) | aB) & 16711935
	*(*int64)(unsafe.Add(b, uint32(l))) = aL ^ (base.I64_extend_i32_u(an*ao&-16777216|int32(uint32(ap&ai*aj&ak*al&am*ao&-16711936*257)>>(uint(aq)%32))|an*4352&16711680)<<32 | base.I64_extend_i32_u(ay&255|int32(uint32(ay)>>(uint(n)%32))&65280|(int32(uint32(aC)>>(uint(n)%32))|aC)<<(uint(aq)%32)))
	aD = k + n
	aE = ag - v
	if aE != 0 {
		k = aD
		l = l + n
		ag = aE
		goto x
	}
	aF = aD
	goto w
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, o, d, e, f, p, k, q, g, h, l, r, s, t, u, v int32
	var w, i, x, y, z, A, n, c, B, C int32
	j = 0
	o = m.G0
	d = o - 80
	m.G0 = d
	e = -1
	m.StepsLeft = a - 1
	f = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8576(m, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k <= 0 {
		c = e
		goto b
	}
	if l1 <= 0 {
		goto c
	}
	g = j
	h = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 16711935
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = base.I32_rotr(h, int32(24))&l | base.I32_rotr(h&l, int32(8))
	m.StepsLeft = a - 1
	r = Fn8436(m, f, l4, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn8437(m, f, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn8437(m, f, d+76, 4)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = e
		goto b
	}
	i = g + k
	if i <= l1 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn8439(m, f, d, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = e
		goto b
	}
	n = l1 - g
	if n == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+g, d, n)
c:
	c = 0
b:
	m.StepsLeft = a - 1
	Fn6408(m, d, 64)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8430(m, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = d + 80
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	x = Fn8439(m, f, l0+g, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = e
		goto b
	}
	if i < l1 {
		g = i
		h = h + 1
		goto d
	}
	goto c
	goto c
}
func Fn8800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, f, r, s, t, u, i, v, j, w, d, x, k, y int32
	var g, z, A, B, l, C, D, E, n, o, F, G, p, H, h int32
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	r = Fn8801(m, c+8, c+12, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn7003(m, f, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j <= 0 {
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn11736(m, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	m.StepsLeft = a - 1
	k = Fn7003(m, f, c+4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < k {
		goto f
	}
	g = d
b:
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	n = z
	o = g
g:
	if n == 16 {
		goto h
	}
c:
	p = 0
	m.StepsLeft = a - 1
	Fn11740(m, o, 8993003, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = p
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8699300)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 524304, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = e
	goto d
f:
	m.StepsLeft = a - 1
	A = Fn6558(m, 408)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	D = Fn7412(m, l0, A, l, C, d, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = 1
		goto d
	}
	n = l
	o = d
	goto g
h:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6418(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, p, g, d, q, r, h, s, t, i, u, c int32
	var v, j, w, x, y, z, k, A int32
	if l2 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8660608)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 124, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if p == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6558(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8660608)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 167, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if e != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn6417(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	j = Fn7001(m, l2, c+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 16
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return 1
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return 1
f:
	if d == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = r
l:
	if h != 0 {
		goto j
	}
	goto g
k:
	h = 0
	goto l
h:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn6418(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8660608)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 524304, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, i, d, e, j, u, v, k, w, x, f, l, n, g int32
	var o, p, h, y, z, q, A, B, C, r, D, E, F int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+80)))
	if 0 <= i {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8930(m, l2, l1, l3, C, l0+32, int32(uint32(i)>>(uint(r)%32))&r, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = F
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
c:
	if 268435456 <= uint32(l3) {
		goto d
	}
	o = l1
	p = l2
	h = l3
e:
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	q = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8930(m, p, o, h<<3, y, l0+32, int32(uint32(z)>>(uint(q)%32))&q, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
d:
	d = l1
	e = l2
	j = l3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	k = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8930(m, e, d, -2147483648, u, l0+32, int32(uint32(v)>>(uint(k)%32))&k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 268435456
	l = e + f
	n = d + f
	g = j - f
	if 268435455 < uint32(g) {
		d = n
		e = l
		j = g
		goto f
	}
	o = n
	p = l
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn9664(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F, G int32
	var H, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11737(m, 48, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn8883(m, n, o, c+12, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	t = Fn8883(m, r, s, c+4, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 32
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
		z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn8876(m, c+32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11740(m, B, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11742(m, D, E, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn8434(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn9673(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F, G int32
	var H, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11737(m, 48, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn8883(m, n, o, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	t = Fn8883(m, r, s, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 4
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
		z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn8876(m, c+4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11740(m, B, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn11742(m, D, E, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn8434(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn9709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, g, f, o, e, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, h, C, i, D, E, j, F, k, G, H, I, J, c int32
	var l int32
	d = 0
	n = m.G0
	g = 16
	f = n - g
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l2
	o = m.G0
	e = o - g
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = d
	if d <= l1 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	r = Fn6697(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn9710(m, l0, f+12, e+4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if v&128 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	y = Fn6690(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6698(m, l0, 2, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		c = d
		goto a
	}
	if l1 < 0 {
		goto g
	}
	h = e + 12
	if h == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(h))) = C
	i = 1
i:
	if i == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn6690(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		c = d
		goto a
	}
	j = e + 8
	if j == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(j))) = F
	k = 1
k:
	if k == 0 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if G == H {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn6698(m, l0, base.I64_extend_i32_u(l1|160), 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = base.B2i32(I != 0)
a:
	l = 16
	m.G0 = e + l
	m.G0 = f + l
	m.StepsLeft = a
	return c
c:
	if 30 < uint32(l1) {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6697(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	w = Fn6698(m, l0, 0, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = d
		goto a
	}
	goto f
g:
	c = 1
	goto a
h:
	i = 0
	goto i
j:
	k = 0
	goto k
}
func Fn9760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, f, d, g, o, p, q, h, r, s, t, u, v, i int32
	var w, x, j, y, z, k, A, B, C, D, E, F, G, H, I, J int32
	var K, L, e int32
	l = l1
	c = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(b, uint32(f)+15)) = uint8(l)
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = l0 + 20
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	p = Fn8651(m, d, g, o, c)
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
	h = l0 + 84
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	s = Fn8652(m, d, h, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn8652(m, d, f+15, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = c
		goto b
	}
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(l3 == i) == i {
		goto d
	}
e:
	j = 0
	if base.B2i32(l4 == j)|base.B2i32(l5 == j) == j {
		goto f
	}
g:
	k = 0
	if base.B2i32(l6 == k)|base.B2i32(l7 == k) == k {
		goto h
	}
c:
	m.StepsLeft = a - 1
	C = Fn8653(m, d, g, 0, 64)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = c
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	F = Fn8651(m, d, g, E, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = c
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	I = Fn8652(m, d, h, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn8653(m, d, h, 0, 64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = base.B2i32(K != 0)
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	w = Fn8652(m, d, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = c
		goto b
	}
	goto e
f:
	m.StepsLeft = a - 1
	y = Fn8652(m, d, l4, l5)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		e = c
		goto b
	}
	goto g
h:
	m.StepsLeft = a - 1
	A = Fn8652(m, d, l6, l7)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = c
		goto b
	}
	goto c
	goto c
}
func Fn9902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, d, e, q, i, r, j, k, l, s, t, n, u, v, o int32
	var w, x, g, y, z, A, B, f, C, h int32
	c = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	if base.B2i32(l1&7 == c)|base.B2i32(l0 == c) != 0 {
		h = c
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn7054(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		h = c
		goto d
	}
	if l1&132 != 0 {
		goto f
	}
	if l1&3 == 0 {
		goto b
	}
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = j
	k = d + 8
	l = d + 12
	if k != 0 {
		goto h
	}
i:
	if l != 0 {
		goto j
	}
k:
	if l1&1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn7068(m, e, 0, 8415747, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn7068(m, e, 0, 8766569, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
l:
	f = c
c:
	m.StepsLeft = a - 1
	Fn7055(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = f
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	g = Fn7064(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		f = c
		goto c
	}
	m.StepsLeft = a - 1
	z = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6885(m, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = z
	goto c
f:
	m.StepsLeft = a - 1
	i = Fn7196(m, l0+8, e, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l1&3 != 0 {
		goto m
	}
	if i == 0 {
		f = c
		goto c
	}
	goto b
m:
	if i == 0 {
		f = c
		goto c
	}
	goto g
h:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(k))) = s
	goto i
j:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(l))) = t
	goto k
}
func Fn9946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, c, s, i, j, t, u, v, w, e, k, x, y, l, z int32
	var A, d, n, B, C, g, o, p, D, E, f, F, q int32
	h = 0
	if l1&135 == h {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	c = Fn6427(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	q = h
g:
	m.StepsLeft = a
	return q
e:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
f:
	if l1&4 == 0 {
		e = 1
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if j&8192 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	v = Fn8797(m, i, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = base.B2i32(v != 0)
d:
	if l1&2 == 0 {
		d = e
		goto b
	}
	if l2 == 1 {
		goto i
	}
	l = 0
	if e == l {
		d = l
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn8122(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = base.B2i32(z != 0)
b:
	if l1&1 != 0 {
		goto j
	}
	g = d
k:
	o = 3
	if l1&o != o {
		f = g
		goto c
	}
	p = 0
	if g == p {
		f = p
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn8124(m, l0, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = base.B2i32(D != 0)
c:
	m.StepsLeft = a - 1
	Fn6431(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = f
	goto g
h:
	m.StepsLeft = a - 1
	t = Fn8796(m, i, int32(uint32(j)>>14)&1, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = base.B2i32(0 < t)
	goto d
i:
	k = 0
	if e == k {
		d = k
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn8121(m, l0, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(x != 0)
	goto b
j:
	n = 0
	if d == n {
		f = n
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn8123(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = base.B2i32(B != 0)
	goto k
}
func Fn9952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, e, k, f, l, n, o, g, h, p, i, q, r, s, t int32
	var u, v, w, x, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch j - 2 {
	case 0:
		goto f
	default:
		f = c
	case 2:
		e = 13251984
		goto c
	case 4:
		goto g
	}
h:
	if f != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = o & 24576
	if g == 0 {
		h = 13251952
		goto d
	}
	if g != 16384 {
		goto k
	}
	h = 13251968
d:
	p = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = p
l:
	if i != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if s&2 != 0 {
		goto o
	}
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	w = Fn7065(m, l1, l2, 8632767, int32(uint32(v)>>12)&1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
a:
	m.StepsLeft = a
	return d
c:
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = k
	goto h
g:
	e = 13252000
	goto c
f:
	e = 13251992
	goto c
i:
	m.StepsLeft = a - 1
	l = Fn7066(m, l1, l2, 8457986, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = c
		goto a
	}
	goto j
b:
	m.StepsLeft = a
	return 0
k:
	if g != 8192 {
		i = 0
		goto l
	}
	h = 13251960
	goto d
m:
	m.StepsLeft = a - 1
	q = Fn7066(m, l1, l2, 8608077, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = c
		goto a
	}
	goto n
o:
	m.StepsLeft = a - 1
	t = Fn7065(m, l1, l2, 8762291, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		d = c
		goto a
	}
	goto e
	goto e
}
func Fn9982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, g, w, j, h, k, x, l, n, e, y, z, A, B, C int32
	var D, E, F, G, o, i, p, H, q, r, f, I, s, J, K, t int32
	var u, L, c int32
	v = m.G0
	d = v - 16
	m.G0 = d
	g = 1
	if l1 == 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		c = g
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	h = l1
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn18578(m, 8402738, k)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	l = h + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		h = l
		k = n
		goto f
	}
c:
	e = 0
h:
	if e != 0 {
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
	i = l1
	p = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn18578(m, 8498048, p)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto l
	}
	q = i + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		i = q
		p = r
		goto k
	}
d:
	f = 0
m:
	if f == 0 {
		c = g
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if I != 4 {
		c = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+8))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11740(m, J, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = t
	if s == t {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6295(m, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = u
	c = base.B2i32(u != 0)
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	c = 0
	goto a
g:
	e = h
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0 + 9
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if y != z {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn6724(m, e, d+12, 57, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn6426(m, C, D, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
		F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
		G = F | 1
		*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(G)
		goto j
	}
b:
	m.StepsLeft = a
	return 0
l:
	f = i
	goto m
}
func Fn10015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, y, d, e, j, f, k, l, n, g, o, p, h, q int32
	var i, r, s, t, u, z, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	m.StepsLeft = a - 1
	x = Fn6687(m, l1, 128, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		m.StepsLeft = a
		return 0
	}
	if x != 0 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = 4
			j = l0 + d
			f = *(*int32)(unsafe.Add(b, uint32(j)))
			k = e - f
			l = 8380422
			n = 31
			g = k & (f - l) >> (uint(n) % 32)
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
			o = -1
			p = g ^ o
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
			h = *(*int32)(unsafe.Add(b, uint32(j+e)))
			q = e - h
			i = q & (h - l) >> (uint(n) % 32)
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
			r = i ^ o
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
			s = 1
			t = *(*int32)(unsafe.Add(b, uint32(c)+8))
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = t + s
			u = 5
			z = p&k | g&(u-f) | (q&r|i&(u-h))<<(uint(e)%32)
			*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(z)
			if uint32(d) < 1016 {
				d = d + 8
				continue
			}
			break
			break
		}
		v = s
	} else {
		v = 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return v
}
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, n, g, h, o, k, c, i, e, p, d, l, q, r, s, t int32
	var u, v, w, x, y, z, A, B, f int32
	j = 0
	n = m.G0
	g = n - 128
	m.G0 = g
	h = l0 + 84
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(o)+144))
	c = *(*int32)(unsafe.Add(b, uint32(k)+12))
	i = base.B2i32(c == j)
	if i == j {
		goto c
	}
d:
	if i == 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(k)+52))
	d = 0
	base.MemoryFill(m, g, d, int32(128))
	l = l0 + 20
	m.StepsLeft = a - 1
	q = Fn8431(m, e, d, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8437(m, e, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn8437(m, e, g, p-c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn8437(m, e, l2, 22)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8437(m, e, h, c<<1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn8439(m, e, l, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = base.B2i32(A == 1)
b:
	if i == 0 {
		goto g
	}
h:
	m.G0 = g + 128
	m.StepsLeft = a
	return f
c:
	base.MemoryCopy(m, h, l3, c)
	goto d
e:
	base.MemoryCopy(m, c+h, l4, c)
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, l5, l, c)
	goto h
}
func Fn10217(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, l, i, d, n, o, p, f, q, r, g, s, j, k, t int32
	var u, v, w, x, y, e int32
	h = 0
	if l0 == h {
		e = h
		goto a
	}
	m.StepsLeft = c - 1
	b = Fn11737(m, 168, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b != 0 {
		goto d
	}
e:
	e = 0
a:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
d:
	base.MemoryCopy(m, b, l0, int32(168))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if d == i {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d == n {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto f
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if g != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto k
	}
l:
	if l1&3 == 0 {
		e = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if u != 0 {
		goto m
	}
n:
	if l1&1 == 0 {
		e = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	e = b
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = p + 1
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q == 0 {
		goto o
	}
p:
	goto h
o:
	r = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = r + 1
	goto p
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s + 1
	goto j
q:
	m.StepsLeft = c - 1
	Fn10208(m, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
k:
	m.StepsLeft = c - 1
	k = Fn6295(m, j)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	if k == 0 {
		goto q
	}
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+144))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + w<<1
	goto n
}
func Fn10225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, u, d, D, E, e, f, v, g, F, G, h, H, c, l, n int32
	var o, w, I, J, K, L, N, x, O, P, Q, R, S, T, U, p int32
	var q, r, y, z, A, s, B, t, C, V, i, j int32
	k = 0
	if l0 == k {
		j = k
		goto b
	}
	u = l1 & 3
	if u == 0 {
		goto f
	}
	d = 0
	if l1&3 == d {
		e = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if D == 0 {
		e = d
		goto c
	}
	if l1&1 != 0 {
		goto g
	}
h:
	e = 1
c:
	if e == 0 {
		j = k
		goto b
	}
	if u != 3 {
		j = 1
		goto b
	}
	f = 0
	v = m.G0
	g = v + -64
	m.G0 = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == f {
		i = f
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G == 0 {
		i = f
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn10202(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		i = f
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+144))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = v + -32
	w = *(*int32)(unsafe.Add(a, uint32(c)+148))
	I = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+20))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, o, K-1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	R = Fn10205(m, h, c, x, O, c+Q<<1, o, g, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	C = x
j:
	m.StepsLeft = b - 1
	Fn10203(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = C
d:
	m.G0 = g - -64
	j = i
b:
	m.StepsLeft = b
	return j
f:
	m.StepsLeft = b
	return 1
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if E == 0 {
		e = d
		goto c
	}
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = 0
	if n == p {
		t = p
		goto e
	}
	q = g
	r = l0 + U*3
	y = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z == A {
		goto l
	}
	t = z - A
e:
	C = base.B2i32(t == 0)
	goto j
l:
	s = 1
	B = y - s
	if B != 0 {
		q = q + s
		r = r + s
		y = B
		goto k
	}
	t = p
	goto e
}
func Fn10274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, e, q, P, r, s, f, t, Q, R, u, S, T, v, g int32
	var w, U, x, y, h, V, z, W, X, A, i, B, Y, C, D, j int32
	var E, Z, aa, F, ab, ac, G, k, H, ad, I, J, l, ae, af, ag int32
	var K, n, L, ah, N, O, o, ai, aj, ak, al, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto c
	}
	e = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn18578(m, 8688068, q)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto j
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto i
	}
c:
	f = 0
k:
	if f != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto d
	}
	g = l1
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn18578(m, 8660724, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto o
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto n
	}
d:
	h = 0
p:
	if h != 0 {
		goto q
	}
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	i = l1
	B = A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn18578(m, 8426529, B)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto t
	}
	C = i + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		i = C
		B = D
		goto s
	}
e:
	j = 0
u:
	if j != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto f
	}
	k = l1
	H = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn18578(m, 8585771, H)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto y
	}
	I = k + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		k = I
		H = J
		goto x
	}
f:
	l = 0
z:
	if l != 0 {
		goto A
	}
B:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto g
	}
	n = l1
	L = K
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn18578(m, 8591157, L)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto D
	}
	N = n + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		n = N
		L = O
		goto C
	}
g:
	o = 0
E:
	if o != 0 {
		goto F
	}
h:
	d = 1
a:
	m.StepsLeft = a
	return d
j:
	f = e
	goto k
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == -1 {
		goto G
	}
	u = t
H:
	m.StepsLeft = a - 1
	S = Fn6706(m, f, u)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = c
		goto a
	}
	goto m
G:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+36))
	u = int32(uint32(R)>>12) & 1
	goto H
b:
	m.StepsLeft = a
	return 0
o:
	h = g
	goto p
q:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	switch V {
	case 0:
		z = 8993003
	case 1:
		goto I
	default:
		d = c
		goto a
	}
J:
	m.StepsLeft = a - 1
	W = Fn6725(m, h, z)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		d = c
		goto a
	}
	goto r
I:
	z = 8819099
	goto J
t:
	j = i
	goto u
v:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if E != 0 {
		goto K
	}
	F = 8993003
L:
	m.StepsLeft = a - 1
	ab = Fn6725(m, j, F)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		d = c
		goto a
	}
	goto w
K:
	m.StepsLeft = a - 1
	Z = Fn8574(m, E)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	F = Z
	goto L
y:
	l = k
	goto z
A:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	af = Fn6712(m, l, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		d = c
		goto a
	}
	goto B
D:
	o = n
	goto E
F:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	ak = Fn6733(m, o, ai, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		d = c
		goto a
	}
	goto h
	goto h
}
func Fn11087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, f, p, g, q, r, d, i, s, j, t, k, u, v, w int32
	var x, l, y, z, n, A, B, C, D, E, h, F, e int32
	o = m.G0
	c = o - 1040
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn11088(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	i = *(*int32)(unsafe.Add(b, uint32(l5)))
	if i == d {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = s
f:
	t = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	if t == 0 {
		h = d
		goto c
	}
	k = 16
	m.StepsLeft = a - 1
	u = Fn7175(m, c+k, 1024, c+12, 0, 1, l5+k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	n = c + 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	B = Fn10797(m, -1, z, n, A, 0, f, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6408(m, n, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = B
c:
	m.StepsLeft = a - 1
	Fn7885(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 1040
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	g = 0
	switch l3 - 6 {
	case 0:
		goto h
	default:
		e = g
		goto b
	case 10:
	}
	m.StepsLeft = a - 1
	Fn6418(m, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn6548(m, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = g
	goto b
e:
	j = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8855687)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 159, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = d
	goto c
}
func Fn11508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, e, s, R, t, u, f, S, T, v, g, w, U, x, y, h int32
	var V, W, X, z, i, A, Y, B, C, j, D, Z, aa, E, ab, ac int32
	var F, ad, ae, k, af, G, c, l, n, ag, ah, ai, d, H, I, J int32
	var o, K, aj, L, N, p, ak, al, am, O, P, an, Q, q int32
	_, _, _ = S, W, ad
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto b
	}
	e = l1
	s = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn18578(m, 8574768, s)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto i
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto h
	}
b:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto c
	}
	g = l1
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn18578(m, 8672424, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto n
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto m
	}
c:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto d
	}
	i = l1
	A = z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn18578(m, 8671690, A)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto s
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto r
	}
d:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if k == 0 {
		q = 1
		goto e
	}
	if k == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(b, uint32(k)))
	G = af
x:
	if 0 < G {
		goto y
	}
z:
	q = 1
e:
	m.StepsLeft = a
	return q
i:
	f = e
	goto j
k:
	m.StepsLeft = a - 1
	S = Fn6732(m, f, 8894163)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	h = g
	goto o
p:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	W = Fn6732(m, h, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
s:
	j = i
	goto t
u:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(b, uint32(D)+32))
	F = ac
B:
	m.StepsLeft = a - 1
	ad = Fn6732(m, j, F)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
A:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8671574)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11734(m, 37, 786690, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 0
	goto B
w:
	G = -1
	goto x
y:
	c = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	n = 0
	if base.B2i32(l == n)|base.B2i32(c < n) != 0 {
		d = n
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l)))
	if ag <= c {
		d = 0
		goto f
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+c<<2)))
	d = ai
f:
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	I = 0
	if base.B2i32(l1 == I)|base.B2i32(H == I) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J == 0 {
		goto g
	}
	o = l1
	K = J
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn18578(m, H, K)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto E
	}
	L = o + 20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		o = L
		K = N
		goto D
	}
g:
	p = 0
F:
	if p == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	al = Fn6732(m, p, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		q = 0
		goto e
	}
G:
	O = c + 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if P == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(b, uint32(P)))
	Q = an
I:
	if O < Q {
		c = O
		goto C
	}
	goto z
E:
	p = o
	goto F
H:
	Q = -1
	goto I
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, z, d, p, q, h, i, j, k, r, l, c, n, e, s, A int32
	var t, o, f, u, B, C, D, v, E, F, G, w, g, x int32
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(b, uint32(d)+14)) = uint8(y)
	if l3 != 0 {
		p = 134217728
		if uint32(p) <= uint32(l3) {
			q = p
		} else {
			q = l3
		}
		i = l1
		k = l2
		l = l3
		n = q
		h = i
		j = k
		r = l
		c = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c != 0 {
				e = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					s = int32(uint32(e) >> 3)
					A = int32(*(*uint8)(unsafe.Add(b, uint32(j+s))))
					t = 7
					o = e & t
					f = 1
					u = 128
					B = (0 - int32(uint32(A)>>(uint(o^t)%32))&f) & u
					*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(B)
					C = *(*int32)(unsafe.Add(b, uint32(l0)+100))
					D = *(*int32)(unsafe.Add(b, uint32(l0)+8))
					m.StepsLeft = a - 1
					Fn11430(m, d+15, d+14, f, f, C, l0+32, D)
					b = m.M
					a = m.StepsLeft
					v = h + s
					E = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
					F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+14)))
					G = E&(int32(-129)>>(uint(o)%32)) | int32(uint32(F&u)>>(uint(o)%32))
					*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(G)
					w = e + f
					if c<<3 != w {
						e = w
						continue
					}
					break
					break
				}
			} else {
			}
			g = r - c
			if uint32(g) < uint32(c) {
				x = g
			} else {
				x = c
			}
			if g != 0 {
				i = h + c
				k = j + c
				l = g
				n = x
				h = i
				j = k
				r = l
				c = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
}
func Fn11570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, f, i, j, y, ar, as, J, k, K, L, N, at, au, d int32
	var av, O, z, A, P, l, Q, aw, ax, R, n, S, T, B, C, U int32
	var o, V, ay, W, az, p, X, Y, Z, aA, aB, q, aa, ab, ac, D int32
	var E, g, aC, aD, r, ad, ae, h, af, aE, aF, e, aG, s, F, G int32
	var ag, t, ah, aH, aI, ai, u, aj, ak, H, I, al, v, am, aJ, an int32
	var aK, w, ao, ap, x, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU int64
	aq = m.G0
	c = aq - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto c
	}
	D = l1
	E = l2
	g = l3
d:
	if g != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
c:
	f = l0 + 32
	i = l1
	j = l2
	y = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn8569(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	J = 1073741824
	k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = k + 128
	L = k + 256
	N = c + 12
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = m.G0
	d = au - 16
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	O = av & 7
	if at != 0 {
		goto h
	}
	B = j
	C = i
	U = J
	o = O
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto j
	}
k:
	V = f + o
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	az = W ^ ay
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(az)
	p = 1
	X = (o + p) & 7
	Y = U - p
	if Y != 0 {
		B = B + p
		C = C + p
		U = Y
		o = X
		goto i
	}
	Z = X
l:
	*(*int32)(unsafe.Add(a, uint32(N))) = Z
	m.G0 = d + 16
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn8570(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 1073741824
	aa = i + q
	ab = j + q
	ac = y - q
	if y < q {
		i = aa
		j = ab
		y = ac
		goto g
	}
	D = aa
	E = ab
	g = ac
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	z = j
	A = i
	P = J
	l = O
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto n
	}
o:
	Q = f + l
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = aw ^ ax
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	n = 1
	S = (l + n) & 7
	T = P - n
	if T != 0 {
		z = z + n
		A = A + n
		P = T
		l = S
		goto m
	}
	Z = S
	goto l
n:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	m.StepsLeft = b - 1
	Fn9272(m, d+8, k, K, L)
	a = m.M
	b = m.StepsLeft
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aO
	goto o
j:
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
	m.StepsLeft = b - 1
	Fn9272(m, d+8, k, K, L)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aQ
	goto k
e:
	m.StepsLeft = b - 1
	aC = Fn8569(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ad = r + 128
	ae = r + 256
	h = l0 + 32
	af = c + 8
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = m.G0
	e = aF - 16
	m.G0 = e
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	s = aG & 7
	if aE != 0 {
		goto p
	}
	if g == 0 {
		x = s
		goto b
	}
	H = E
	I = D
	al = g
	v = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
s:
	am = h + v
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	aK = an ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aK)
	w = 1
	ao = (v + w) & 7
	ap = al - w
	if ap != 0 {
		H = H + w
		I = I + w
		al = ap
		v = ao
		goto q
	}
	x = ao
b:
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	m.G0 = e + 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn8570(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
p:
	if g == 0 {
		x = s
		goto b
	}
	F = E
	G = D
	ag = g
	t = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto u
	}
v:
	ah = h + t
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	u = 1
	aj = (t + u) & 7
	ak = ag - u
	if ak != 0 {
		F = F + u
		G = G + u
		ag = ak
		t = aj
		goto t
	}
	x = aj
	goto b
u:
	aR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	m.StepsLeft = b - 1
	Fn9272(m, e+8, r, ad, ae)
	a = m.M
	b = m.StepsLeft
	aS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aS
	goto v
r:
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	m.StepsLeft = b - 1
	Fn9272(m, e+8, r, ad, ae)
	a = m.M
	b = m.StepsLeft
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aU
	goto s
}
func Fn11650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, bH, bI, D, aC, bJ, bK, P, aD, Q, aE, aq, bL, L, z, R int32
	var t, bM, T, U, u, bN, V, bO, W, bP, X, bQ, aF, bR, aG, aH int32
	var ar, bS, A, bT, Y, bU, bV, bW, bX, aI, aJ, bY, aK, aL, as, bZ int32
	var B, b0, Z, b1, b2, b3, b4, aM, aN, at, b5, aO, aP, au, b6, C int32
	var b7, aa, b8, b9, ca, cb, aQ, av, aR, aS, aT, aU, aV, aW, aw, ax int32
	var ay, cc, aX, aY, ab, aZ, a0, a1, a2, a3, a4, ac, a5, a6, a7, az int32
	var f, g, aA, h, e, i, j, k, l, n, o, cd, ad, E, c, ce int32
	var F, cf, G, cg, H, I, ch, a8, ci, ae, cj, ck, cl, cm, a9, ba int32
	var cn, af, co, cp, cq, cr, bb, bc, N, O, bd, cs, ag, ct, cu, cv int32
	var cw, be, bf, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, q, r, s int32
	var cx, ah, cy, cz, cA, cB, bp, cC, ai, cD, cE, cF, cG, bq, cH, aj int32
	var cI, cJ, cK, cL, br, bs, bt, bu, cM, ak, cN, cO, cP, cQ, bv, bw int32
	var aB, bx, by, v, bz, w, al, bA, x, y, J, K, am, an, ao, ap int32
	var S, bB, cR, cS, cT, bC, cU, cV, bD, bE, cW, cX, bF, cY, cZ, c0 int32
	var bG, c1 int32
	_ = cc
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = d
	return 1
f:
	if l1 != 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cY != 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if bG == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, c1, l2, bG)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
	goto g
h:
	m.StepsLeft = d - 1
	bH = Fn8571(m, l0)
	a = m.M
	d = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	D = bH << 3
	aC = 0
	bJ = base.I32_div_s(D+256, int32(32))
	if base.B2i32(l1 == aC)|base.B2i32(b == aC) != 0 {
		S = -1
		goto b
	}
	if base.B2i32(D == 128)|base.B2i32(D == 256) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	P = 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	Q = 24
	aE = bK<<(uint(P)%32) | aD<<(uint(Q)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	L = 8
	z = aE | (aq | bL<<(uint(L)%32))
	R = 2
	t = int32(uint32(D-128) >> (uint(R) % 32))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	T = z ^ bM
	U = 14
	u = 1020
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&u)+uint32(_consts[93])))
	V = 22
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(V)%32))&u)+uint32(_consts[94])))
	W = 6
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(W)%32))&u)+uint32(_consts[95])))
	X = 255
	bQ = *(*int32)(unsafe.Add(a, uint32(T&X<<(uint(R)%32))+uint32(_consts[96])))
	aF = bN ^ bO ^ bP ^ bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aH = bR<<(uint(P)%32) | aG<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = aH | (ar | bS<<(uint(L)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	Y = A ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&u)+uint32(_consts[93])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&u)+uint32(_consts[94])))
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(W)%32))&u)+uint32(_consts[95])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y&X<<(uint(R)%32))+uint32(_consts[96])))
	aI = bU ^ bV ^ bW ^ bX
	aJ = aF ^ aI
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aL = bY<<(uint(P)%32) | aK<<(uint(Q)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	B = aL | (as | bZ<<(uint(L)%32))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	Z = B ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(U)%32))&u)+uint32(_consts[93])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&u)+uint32(_consts[94])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&u)+uint32(_consts[95])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Z&X<<(uint(R)%32))+uint32(_consts[96])))
	aM = b1 ^ b2 ^ b3 ^ b4
	aN = aJ ^ aM
	at = 16711935
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = b5<<(uint(P)%32) | aO<<(uint(Q)%32)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	C = aP | (au | b6<<(uint(L)%32))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	aa = C ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(U)%32))&u)+uint32(_consts[93])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&u)+uint32(_consts[94])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&u)+uint32(_consts[95])))
	cb = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(R)%32))+uint32(_consts[96])))
	aQ = b8 ^ b9 ^ ca ^ cb ^ aI
	av = aQ ^ aM
	aR = base.I32_rotl(aJ^av, P)
	aS = aN<<(uint(L)%32)&-16711936 | int32(uint32(aN)>>(uint(L)%32))&at ^ aR
	aT = aS ^ av
	aU = aF ^ aQ
	aV = base.I32_rotr(aU&at, L) | base.I32_rotr(aU, Q)&at
	aW = aR ^ aV
	aw = aT ^ aW
	ax = aV ^ aS
	ay = 0
	cc = base.B2i32(uint32(D) < 129)
	if uint32(D) < 129 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&ab, aZ) | base.I32_rotr(aY, a0)&ab
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = base.I32_rotr(a2&ab, aZ) | base.I32_rotr(a2, a0)&ab
	if uint32(D) < 193 {
		az = a3
		f = ax
		g = aw
		aA = a1
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = 16711935
	a5 = 8
	a6 = 24
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = a3
	f = ax ^ (base.I32_rotr(a4&ac, a5) | base.I32_rotr(a4, a6)&ac)
	g = base.I32_rotr(a7&ac, a5) | base.I32_rotr(a7, a6)&ac ^ aw
	aA = a1
d:
	h = 31
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g<<(uint(h)%32) | int32(uint32(f)>>(uint(e)%32)) ^ A
	i = 29
	j = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g<<(uint(i)%32) | int32(uint32(f)>>(uint(j)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g<<(uint(e)%32) | int32(uint32(f)>>(uint(h)%32)) ^ z
	k = 13
	l = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g<<(uint(k)%32) | int32(uint32(f)>>(uint(l)%32)) ^ z
	n = az ^ aT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f<<(uint(h)%32) | int32(uint32(n)>>(uint(e)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f<<(uint(i)%32) | int32(uint32(n)>>(uint(j)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f<<(uint(e)%32) | int32(uint32(n)>>(uint(h)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b))) = f<<(uint(k)%32) | int32(uint32(n)>>(uint(l)%32)) ^ B
	o = aA ^ av ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o<<(uint(h)%32) | int32(uint32(g)>>(uint(e)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n<<(uint(h)%32) | int32(uint32(o)>>(uint(e)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n<<(uint(i)%32) | int32(uint32(o)>>(uint(j)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o<<(uint(i)%32) | int32(uint32(g)>>(uint(j)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o<<(uint(e)%32) | int32(uint32(g)>>(uint(h)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n<<(uint(e)%32) | int32(uint32(o)>>(uint(h)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o<<(uint(k)%32) | int32(uint32(g)>>(uint(l)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n<<(uint(k)%32) | int32(uint32(o)>>(uint(l)%32)) ^ C
	cd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	ad = cd ^ f
	E = 14
	c = 1020
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[96])))
	F = 22
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[95])))
	G = 6
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(G)%32))&c)+uint32(_consts[94])))
	H = 255
	I = 2
	ch = *(*int32)(unsafe.Add(a, uint32(ad&H<<(uint(I)%32))+uint32(_consts[93])))
	a8 = ce ^ cf ^ cg ^ ch
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	ae = ci ^ g
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[96])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[95])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(G)%32))&c)+uint32(_consts[94])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae&H<<(uint(I)%32))+uint32(_consts[93])))
	a9 = cj ^ ck ^ cl ^ cm
	ba = a8 ^ a9
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	af = cn ^ n
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[96])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[95])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[94])))
	cr = *(*int32)(unsafe.Add(a, uint32(af&H<<(uint(I)%32))+uint32(_consts[93])))
	bb = co ^ cp ^ cq ^ cr
	bc = ba ^ bb
	N = 16711935
	O = 8
	bd = 24
	cs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	ag = cs ^ o
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[96])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[95])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[94])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[93])))
	be = ct ^ cu ^ cv ^ cw ^ a9
	bf = bb ^ be
	bg = ba ^ bf
	bh = base.I32_rotr(bc&N, O) | base.I32_rotr(bc, bd)&N ^ bg
	bi = 16
	bj = base.I32_rotl(bf, bi)
	bk = bh ^ bj
	p = bk ^ B
	bl = a8 ^ be
	bm = -16711936
	bn = bl<<(uint(O)%32)&bm | int32(uint32(bl)>>(uint(O)%32))&N
	bo = bn ^ bg
	q = bo ^ (bj ^ C)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p<<(uint(i)%32) | int32(uint32(q)>>(uint(j)%32)) ^ f
	r = bh ^ z ^ bn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r<<(uint(i)%32) | int32(uint32(p)>>(uint(j)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p<<(uint(e)%32) | int32(uint32(q)>>(uint(h)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r<<(uint(e)%32) | int32(uint32(p)>>(uint(h)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p<<(uint(k)%32) | int32(uint32(q)>>(uint(l)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(k)%32) | int32(uint32(p)>>(uint(l)%32)) ^ n
	s = A ^ bk ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s<<(uint(i)%32) | int32(uint32(r)>>(uint(j)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q<<(uint(i)%32) | int32(uint32(s)>>(uint(j)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s<<(uint(e)%32) | int32(uint32(r)>>(uint(h)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q<<(uint(e)%32) | int32(uint32(s)>>(uint(h)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s<<(uint(k)%32) | int32(uint32(r)>>(uint(l)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q<<(uint(k)%32) | int32(uint32(s)>>(uint(l)%32)) ^ g
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	ah = r ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[93])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[94])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[95])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[96])))
	bp = cy ^ cz ^ cA ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	ai = s ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[93])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[94])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[95])))
	cG = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[96])))
	bq = cD ^ cE ^ cF ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	aj = q ^ cH
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[93])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[94])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[95])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[96])))
	br = bq ^ (cI ^ cJ ^ cK ^ cL)
	bs = bp ^ br
	bt = base.I32_rotr(bs&N, O) | base.I32_rotr(bs, bd)&N
	bu = bp ^ bq
	cM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	ak = p ^ cM
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[93])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[94])))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[95])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[96])))
	bv = cN ^ cO ^ cP ^ cQ
	bw = bu ^ bv
	aB = br ^ bv
	bx = base.I32_rotl(bu^aB, bi)
	by = bw<<(uint(O)%32)&bm | int32(uint32(bw)>>(uint(O)%32))&N ^ bx
	v = bt ^ f ^ by
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (as<<(uint(i)%32) | int32(uint32(C)>>(uint(j)%32)))
	bz = bx ^ bt
	w = bz ^ (o ^ aB)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (ar<<(uint(i)%32) | int32(uint32(z)>>(uint(j)%32)))
	al = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (A<<(uint(e)%32) | int32(uint32(aD)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (B<<(uint(e)%32) | int32(uint32(aO)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (A<<(uint(k)%32) | int32(uint32(aE)>>(uint(l)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (B<<(uint(k)%32) | int32(uint32(aP)>>(uint(l)%32)))
	bA = aB ^ by
	x = bA ^ (g ^ bz)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (aq<<(uint(i)%32) | int32(uint32(B)>>(uint(j)%32)))
	y = n ^ bA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y ^ (au<<(uint(i)%32) | int32(uint32(A)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (C<<(uint(e)%32) | int32(uint32(aG)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y ^ (z<<(uint(e)%32) | int32(uint32(aK)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (C<<(uint(k)%32) | int32(uint32(aH)>>(uint(l)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y ^ (z<<(uint(k)%32) | int32(uint32(aL)>>(uint(l)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y<<(uint(i)%32) | int32(uint32(w)>>(uint(j)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v<<(uint(i)%32) | int32(uint32(y)>>(uint(j)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x<<(uint(i)%32) | int32(uint32(v)>>(uint(j)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w<<(uint(i)%32) | int32(uint32(x)>>(uint(j)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x<<(uint(e)%32) | int32(uint32(v)>>(uint(h)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w<<(uint(e)%32) | int32(uint32(x)>>(uint(h)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y<<(uint(e)%32) | int32(uint32(w)>>(uint(h)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v<<(uint(e)%32) | int32(uint32(y)>>(uint(h)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x<<(uint(k)%32) | int32(uint32(v)>>(uint(l)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w<<(uint(k)%32) | int32(uint32(x)>>(uint(l)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y<<(uint(k)%32) | int32(uint32(w)>>(uint(l)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v<<(uint(k)%32) | int32(uint32(y)>>(uint(l)%32)) ^ p
	if uint32(D) < 129 {
		S = ay
		goto b
	}
	J = 31
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v<<(uint(J)%32) | int32(uint32(y)>>(uint(K)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = x<<(uint(J)%32) | int32(uint32(v)>>(uint(K)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w<<(uint(J)%32) | int32(uint32(x)>>(uint(K)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y<<(uint(J)%32) | int32(uint32(w)>>(uint(K)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r<<(uint(J)%32) | int32(uint32(p)>>(uint(K)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s<<(uint(J)%32) | int32(uint32(r)>>(uint(K)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q<<(uint(J)%32) | int32(uint32(s)>>(uint(K)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p<<(uint(J)%32) | int32(uint32(q)>>(uint(K)%32)) ^ n
	if uint32(D) < 193 {
		S = ay
		goto b
	}
	am = 19
	an = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f<<(uint(am)%32) | int32(uint32(n)>>(uint(an)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g<<(uint(am)%32) | int32(uint32(f)>>(uint(an)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = o<<(uint(am)%32) | int32(uint32(g)>>(uint(an)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = n<<(uint(am)%32) | int32(uint32(o)>>(uint(an)%32)) ^ B
	ao = 31
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (aq<<(uint(ao)%32) | int32(uint32(B)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (ar<<(uint(ao)%32) | int32(uint32(z)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (au<<(uint(ao)%32) | int32(uint32(A)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y ^ (as<<(uint(ao)%32) | int32(uint32(C)>>(uint(ap)%32)))
	S = ay
b:
	bB = b + 288
	m.StepsLeft = d - 1
	Fn9069(m, bB, b, 4441)
	a = m.M
	d = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if S < 0 {
		goto m
	}
	if l2 == 0 {
		goto n
	}
	bE = l2
o:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = d - 1
	Fn9070(m, bB, bE, cW)
	a = m.M
	d = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
e:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bF
	m.StepsLeft = d
	return bF
a:
	m.StepsLeft = d
	return 0
j:
	if D != 192 {
		S = -2
		goto b
	}
	goto k
l:
	aX = 0
	az = aX
	f = ax
	g = aw
	aA = aX
	goto d
m:
	m.StepsLeft = d - 1
	Fn11732(m)
	a = m.M
	d = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11733(m, 8993003, 0, 8402070)
	a = m.M
	d = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bC = 0
	m.StepsLeft = d - 1
	Fn11734(m, 6, 176, bC, bC)
	a = m.M
	d = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
n:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cV == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if bD == 0 {
		goto e
	}
	bE = bD
	goto o
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = d - 1
	Fn9070(m, b+288, l2, cZ)
	a = m.M
	d = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11787(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+800))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+800)) = c - d
	if d < c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6277(m, 2, l0, l0+728)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, l0+72, 512)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, l0+588, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+672))
	m.StepsLeft = a - 1
	Fn7802(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+668))
	m.StepsLeft = a - 1
	Fn8226(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+676))
	m.StepsLeft = a - 1
	Fn7679(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+736))
	m.StepsLeft = a - 1
	Fn11740(m, o, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+740))
	m.StepsLeft = a - 1
	Fn11740(m, q, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	m.StepsLeft = a - 1
	Fn11740(m, s, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+660))
	m.StepsLeft = a - 1
	Fn11740(m, u, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+772))
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	m.StepsLeft = a - 1
	Fn11740(m, y, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+776))
	m.StepsLeft = a - 1
	Fn11740(m, A, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11742(m, l0, 808, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn11817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, d, f, o, p, q, r, s, t, u, v, h, c, w, i int32
	var x, y, z, A, B, j, C, k, D, E, g, F, l int32
	e = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	m.StepsLeft = a - 1
	f = Fn8409(m, l0, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	l = e
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	p = Fn8270(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	r = Fn8271(m, f, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		goto c
	}
	if l2 == 0 {
		goto f
	}
	h = l2
g:
	m.StepsLeft = a - 1
	c = Fn5014(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	i = c + 16
	m.StepsLeft = a - 1
	x = Fn8272(m, f, i, d+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(i+k))) = uint8(D)
	g = c
b:
	m.StepsLeft = a - 1
	Fn8405(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = g
	goto e
c:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = e
	goto b
f:
	m.StepsLeft = a - 1
	t = Fn8272(m, f, 0, d+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = v
	goto g
h:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if A&64 != 0 {
		g = e
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	j = B - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = e
	goto b
}
func Fn11853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, C, q, i, r, j, s, t, u, f, g, D, v, k, w int32
	var l, x, y, z, h, c, E, A, F, n, o, B, G, H, I, p int32
	d = 0
	if l0 == d {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6295(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		p = d
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if q == 0 {
		f = e
		goto b
	}
	i = e
	r = q
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = base.I32_extend8_s(r)
	if uint32(j-65) < 26 {
		goto f
	}
	s = j
g:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(s)
	t = i + 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u != 0 {
		i = t
		r = u
		goto e
	}
	f = e
b:
	if l1 != 0 {
		goto h
	}
	h = d
i:
	m.StepsLeft = a - 1
	c = Fn11736(m, 12, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	A = Fn6253(m, 7638)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = A
	if A != 0 {
		p = c
		goto c
	}
	n = c
	o = h
d:
	B = 0
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, B)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, o, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, n, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = B
c:
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
f:
	s = j ^ 32
	goto g
h:
	m.StepsLeft = a - 1
	g = Fn6295(m, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		n = 0
		o = d
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if v != 0 {
		goto k
	}
l:
	h = g
	goto i
k:
	k = g
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.I32_extend8_s(w)
	if uint32(l-65) < 26 {
		goto n
	}
	x = l
o:
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(x)
	y = k + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if z != 0 {
		k = y
		w = z
		goto m
	}
	goto l
n:
	x = l ^ 32
	goto o
j:
	n = 0
	o = h
	goto d
}
func Fn11897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, h, f, l, d, n, o, p, i, q, g, r, j, s int32
	var t, u, v, w, x int32
	if l1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch l0 - 3 {
	case 0:
		goto e
	default:
	case 7:
		goto f
	case 8, 10:
		goto g
	case 9:
		goto c
	}
b:
	m.StepsLeft = a
	return 1
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	m.StepsLeft = a - 1
	u = Fn11948(m, c, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 < u {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	r = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	j = Fn11947(m, c, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	e = Fn11945(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		g = 0
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(b, uint32(l3+8))) = d + 8
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n&-49 | 16
	g = 1
d:
	if 0 < g {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8595184)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524334, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	goto d
h:
	m.StepsLeft = a - 1
	f = Fn6420(m, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	if f == 0 {
		goto j
	}
	d = f
	goto i
}
func Fn11954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, k, u, v, w, l, h, n, x, f, o, y, c, i, j int32
	var z, A, B, g, C, D, E, F, G, H, I, p, q, r, d, J int32
	var K, s, L int32
	e = 0
	if l1 == e {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn6568(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch k - 22 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if k != 1059 {
		goto h
	}
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if l == 0 {
		d = e
		goto b
	}
	h = l
i:
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	if n == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	f = x
k:
	m.StepsLeft = a - 1
	o = Fn6251(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	if o == 0 {
		d = e
		goto b
	}
	if f <= 0 {
		d = 1
		goto b
	}
	c = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	j = 0
	if base.B2i32(i == j)|base.B2i32(c < j) != 0 {
		g = j
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(i)))
	if z <= c {
		g = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+4))
	B = *(*int32)(unsafe.Add(b, uint32(A+c<<2)))
	g = B
c:
	C = *(*int32)(unsafe.Add(b, uint32(g)))
	if C != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	F = Fn8460(m, D, E, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn7679(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return p
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8500189)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 152, s, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = v + 12
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	f = -1
	goto k
e:
	d = q
	goto b
d:
	q = 1
	r = c + q
	if f != r {
		c = r
		goto l
	}
	goto e
	goto e
}
func Fn12022(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, q, r, s, t, u, v, w, x, g, c, y, h, z int32
	var A, i, d, B, C, D, E, j, e, F, k, G, H, l, f, I int32
	var J, K int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a - 1
	Fn727(m, l1, 8676496, 17, 8593998)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8415539, 21, 8823411)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8526978, 16, 8463341)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8415518, 20, 8801674)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8527097, 19, 8647381)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8776619, 25, 8596640)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = m.G0
	g = 16
	c = x - g
	m.G0 = c
	y = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(y)
	m.StepsLeft = a - 1
	h = Fn324(m, 8676468, 14, c+15)
	b = m.M
	a = m.StepsLeft
	z = *(*int32)(unsafe.Add(b, _consts[22]))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	m.G0 = c + g
	if h != 0 {
		goto c
	}
	i = z
d:
	if A != 0 {
		goto e
	}
	d = 0
f:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if B&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8676457, 10, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	j = 16
	e = E - j
	m.G0 = e
	F = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+15)) = uint8(F)
	m.StepsLeft = a - 1
	k = Fn324(m, 8614910, 14, e+15)
	b = m.M
	a = m.StepsLeft
	G = *(*int32)(unsafe.Add(b, _consts[22]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	m.G0 = e + j
	if k != 0 {
		goto i
	}
	l = G
j:
	if H != 0 {
		goto k
	}
	f = 0
l:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if I&64 == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8614899, 10, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn671(m)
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
	i = h
	goto d
e:
	d = i
	goto f
g:
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = C + 1
	goto h
i:
	l = k
	goto j
k:
	f = l
	goto l
m:
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = J + 1
	goto n
}
func Fn12071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, d, g, p, h, i, q, e, f, r, j, s int32
	k = m.G0
	c = k - 256
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	h = base.I32_rem_s(g+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d+h<<2)))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+68))
	p = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if g != p {
		goto f
	}
	goto e
g:
	m.StepsLeft = b - 1
	Fn11727(m, i, 8993003, c, 256)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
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
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(s)
	goto b
h:
	base.MemoryCopy(m, j, c, e)
	goto i
}
func Fn12252(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn710(m, l, 8765723, b)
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
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	if f == 0 {
		goto e
	}
	h = f
f:
	i = 0
	m.StepsLeft = c - 1
	d = Fn12233(m, i, r, q, e, i, h)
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
	g = Fn3198(m)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = g
	h = g
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn12282(m *base.Module) {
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
	j = *(*int32)(unsafe.Add(b, _consts[110]))
	switch j {
	case 0:
		goto a
	case 1:
		goto c
	default:
	}
d:
	m.StepsLeft = a - 1
	k = Fn12244(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	g = Fn12273(m, 8573370, 23, n, 112)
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
	p = Fn1325(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[111]))
	if f == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if r == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn18585(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5014(m, d&-8+24)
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
	u = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	v = Fn1328(m, c, u, 112)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4682(m, c)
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
	*(*int32)(unsafe.Add(b, _consts[110])) = 16384
	goto d
b:
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, h, f, d)
	goto f
}
func Fn12290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4501(m, j, 8905009, d)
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
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	if i == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(256-f) < uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = e + f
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
	p = Fn5014(m, e)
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
	n = Fn4964(m, e)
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
func Fn12413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, j, d, k, f, l, n, o, p, q, g, r, s, t int32
	var h, u int32
	m.StepsLeft = b - 1
	c = Fn5014(m, l2&-8+24)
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
	d = Fn5014(m, l4&-8+24)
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
	n = Fn12407(m, l0, c, d)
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
	Fn4966(m, c)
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
	Fn4966(m, d)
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
func Fn12460(m *base.Module, l0 int32) {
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
	Fn4682(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto e
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if base.B2i32(f != 11035376)&base.B2i32(f != 11035448) != 0 {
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
	Fn13476(m, l, j, v)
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
func Fn12507(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn12505(m, l0, c)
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
	Fn4505(m, n, 8902563, n)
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
	Fn4505(m, j, 8902563, j)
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
func Fn12519(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12501(m, c+8, l0, e, l1)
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
	Fn12496(m, l0, f, l2)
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
	Fn12502(m, l0, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn12636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12620(m, i, j, 13)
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
	A = Fn12633(m, l0, 8903239, 1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8145
	d = l1
	goto b
d:
	if e != 45 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8146
	m.StepsLeft = b
	return l1 + 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn12736(m, l0)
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
func Fn12828(m *base.Module, l0 int32) int32 {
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
	f = Fn12827(m, l0)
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
	d = Fn12821(m, H, l0)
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
	Fn2391(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn2391(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn12545(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	Fn12545(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn12545(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	Fn12545(m, w)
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
func Fn12857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	I = Fn18572(m, d, x, c)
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
	D = Fn18572(m, d, t, c)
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
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[114]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(t+e))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[114]))))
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
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E)+uint32(_consts[114]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(x+f))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[114]))))
	if F == H {
		f = f + 1
		goto n
	}
	goto d
	goto d
}
func Fn12916(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12927(m, x)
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
	p = Fn12884(m, l1, o, D)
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
	F = 11203872
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+f-1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[114]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[114]))))
	J = *(*int32)(unsafe.Add(a, _consts[115]))
	K = base.I32_rem_u_s(H*(q*q)+f, J)
	g = K<<4 + 11203888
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
	Fn12943(m, l0)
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
	L = Fn2614(m, r, i, f)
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
	R = Fn12881(m, P, Q)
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
func Fn12917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn12942(m, l0)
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn12942(m, l0)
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
	s = Fn12920(m, l0, c, 8318)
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
	q = Fn12916(m, l0, c)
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
	z = Fn12919(m, l0, d)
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
	x = Fn12918(m, l0, d)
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
func Fn12948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn12998(m, l0, e)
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8329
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
func Fn12961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = Fn12958(m, l0, l1, h)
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
	s = Fn12956(m, l0, d, l+1)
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
	x = Fn12956(m, l0, d, q+1)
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
	B = Fn12956(m, l0, g, r)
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
func Fn13052(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn710(m, j, 8805806, c+16)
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
	w = Fn719(m, l1, l2)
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
	Fn12491(m, h, y-16, 0, z, A, 11035400)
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
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	f = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8621740, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8621740, 0)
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
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13055(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn710(m, k, 8515944, d+-48)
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
	i = Fn13044(m, g, r, t, u, v, d+-17)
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
	y = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn4505(m, 0, 8793108, b)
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
func Fn13061(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn710(m, n, 8768765, d+-32)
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
	Fn13022(m, i, B, C)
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
	Fn4505(m, 0, 8793108, c)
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
	Fn4505(m, 0, 8793108, d+-48)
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
	l = 11210920
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, 8, z)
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
func Fn13077(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[116]))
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
	Fn673(m, n, k, l, i, j)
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
	Fn13076(m, l0, O, F)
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
	Fn672(m, u, u)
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
	E = Fn690(m, s, D)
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
	R = *(*int32)(unsafe.Add(b, _consts[116]))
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
func Fn13109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = Fn668(m, j)
	a = m.M
	b = m.StepsLeft
	o = aa
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	m.StepsLeft = b - 1
	Fn679(m, e+1, 8581967, d)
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
	Fn680(m, e+1, 8620887, d+32)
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
	Q = Fn668(m, i)
	a = m.M
	b = m.StepsLeft
	n = Q
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	m.StepsLeft = b - 1
	Fn679(m, e+1, 8581967, d+16)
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
	n = 8599186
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
	o = 8599186
	goto d
n:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = Z + 16
	goto d
}
func Fn13192(m *base.Module, l0 int32, l1 int32) {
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
	ad = Fn5061(m, ac, 0)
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
	Fn673(m, Q, S, 0, P, R)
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
	Fn672(m, v, v)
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
	z = Fn690(m, l, 1)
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
	Fn4505(m, 0, 8793108, j)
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
	K = Fn5487(m, d)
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
	ag = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	ah = Fn12416(m, H, ag)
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
	al = Fn5061(m, ak, 8482406)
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
func Fn13251(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4990(m)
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
	u = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	t = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	m.StepsLeft = b
	return n
d:
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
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
	d = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5014(m, d&-8+24)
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
func Fn13314(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8858368
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	j = Fn710(m, i, 8544747, c)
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
	e = Fn5277(m, l)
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
	Fn680(m, 2, 8629913, 0)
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
	Fn5281(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	d = Fn5437(m, p)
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
	Fn12438(m, 11, 1)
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
	s = Fn5058(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = s
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	f = Fn13516(m, l1, u, d, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 11208940
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(w)
	m.StepsLeft = b - 1
	x = Fn12428(m)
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
func Fn13393(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, am, 8388638, 3)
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
func Fn13456(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn710(m, t, 8544964, b)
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
	d = Fn6103(m, f, -1, g)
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
	r = Fn5433(m, o, z, p, q)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = c - 1
	H = Fn13516(m, l1, G, r, 0)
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
	h = Fn6103(m, k, -1, j)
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
	Fn12438(m, 14, 1)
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
	Fn12438(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = Fn18572(m, f+16, l1+16, v)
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
	Fn4682(m, c)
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
	R = Fn4471(m, l0, l1, l2, l3)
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
	B = Fn4520(m, l1)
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
	N = Fn4721(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = N
	goto h
}
func Fn13596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, i, d, j, f, k, l, n, c, t, u, v, w, x, y int32
	var z, A, e, B, C, p, D, E, F, q, r, s, G, H, I, g int32
	var J int32
	h = 0
	i = l0
	j = h
	k = h
	n = h
	o = i
	d = j
	f = k
	l = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	i = c
	j = c
	k = f + 1
	n = d
	o = i
	d = j
	f = k
	l = n
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < C {
		goto f
	}
	if l != 0 {
		goto g
	}
	q = l0
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == r {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = d
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
e:
	if f != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b
	return z
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto l
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	p = Fn5026(m, 8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	q = l
	goto h
i:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, q, r, s, i, t, j, u, d, v, k, l, e, c, f int32
	var n, g, o int32
	if l1|l2|l3 < 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	h = 0
f:
	if h == 0 {
		goto g
	}
	r = base.I32_div_u_s(int32(2147483647), l1)
	if r < l3 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1*l2, l1*l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	k = 64
k:
	if d != 0 {
		goto l
	}
	l = l4
m:
	e = k
	c = l
n:
	if base.B2i32(c == 0)|(base.B2i32(l3 <= l2)|e) != 0 {
		g = e
		goto b
	}
	f = 0
	n = (l3 - l2) * l1
	if n == f {
		g = f
		goto b
	}
	base.MemoryFill(m, c+l1*l2, int32(0), n)
	g = f
b:
	*(*int32)(unsafe.Add(b, uint32(l5))) = g
	m.StepsLeft = a
	return c
d:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 6
	m.StepsLeft = a
	return l4
c:
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l5))) = o
	m.StepsLeft = a
	return o
e:
	h = l1
	goto f
g:
	if l4 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 10
	m.StepsLeft = a
	return l4
i:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l1*l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		goto o
	}
	j = 64
p:
	e = j
	c = i
	goto n
o:
	j = 0
	goto p
j:
	k = 0
	goto k
l:
	l = d
	goto m
}
func Fn13629(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, k, l, n, t, u, d, f, o, p, v, i, w, c, x int32
	var q, r, j, g, h int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(s)+100))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l | 1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d|f < 0 {
		goto d
	}
	o = 0
	if f == o {
		goto e
	}
	if d == 0 {
		g = o
		h = 0
		goto a
	}
	v = base.I32_div_u_s(int32(2147483647), f)
	if v < d {
		goto f
	}
	i = d * f
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	q = 64
i:
	r = 0
	if base.B2i32(c == r)|base.B2i32(d <= r) != 0 {
		g = c
		h = q
		goto a
	}
	j = 0
	if i == j {
		g = c
		h = j
		goto a
	}
	base.MemoryFill(m, c, int32(0), i)
	g = c
	h = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	m.StepsLeft = b
	return h
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, e, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto k
	}
g:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	m.StepsLeft = b
	return 6
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	m.StepsLeft = b
	return p
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	m.StepsLeft = b
	return 10
h:
	q = 0
	goto i
}
func Fn13740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, q, r, s, t, u, v, i, e, d, j, w, x, y int32
	var z, k, A, l, n, f, g, B, o int32
	var C, D int64
	h = 0
	p = m.G0
	c = p - 48
	m.G0 = c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	m.StepsLeft = b - 1
	s = Fn13659(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = r
	m.G0 = c + 48
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn13724(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	C = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	i = c + 16
	e = h
	d = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	j = Fn13725(m, i, l0, c+40, c+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1 < uint32(x) {
		f = e
		g = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn13600(m, z, k, c+44)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		f = e
		g = d
		goto b
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e == 0 {
		goto f
	}
	if n == d {
		f = l
		g = d
		goto b
	}
	o = 0
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(o)
	goto d
h:
	o = 1
	goto g
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B != 0 {
		i = j
		e = f
		d = g
		goto e
	}
	goto h
f:
	f = l
	g = n
	goto b
}
func Fn13827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	d := m.M
	var G, ai, e, b, H, c, h, aj, a, s, j, ak, t, u, I, v int32
	var J, K, w, x, y, k, l, al, z, A, L, B, N, O, C, n int32
	var o, am, D, E, P, F, Q, R, f, S, an, i int32
	var T, p, U, V, W, X, ao, Y, q, Z, aa, ab, ac, ap, ad, r int64
	var ae, af, ag, ah, aq int64
	_, _, _ = ak, al, am
	G = 0
	ai = *(*int32)(unsafe.Add(d, uint32(l0)))
	if ai == G {
		goto c
	}
	e = 0
	b = 65536
	H = G
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	c = *(*int32)(unsafe.Add(d, uint32(e+l2)))
	if c == 0 {
		f = b
		goto a
	}
	h = 0
	aj = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	a = *(*int32)(unsafe.Add(d, uint32(aj+e)))
	if a == h {
		i = h
		goto b
	}
	if a == c {
		f = b
		goto a
	}
	if l1&16384 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(d, uint32(e+l3)))
	if a <= w {
		i = h
		goto b
	}
	x = *(*int32)(unsafe.Add(d, uint32(e+l4)))
	if x <= a {
		i = h
		goto b
	}
	if a < c {
		goto f
	}
	C = x - a
	n = x - c
	o = 0
	ad = base.I64_extend_i32_s(n)
	am = base.B2i32(n < o)
	if n < o {
		goto g
	}
	r = ad
h:
	if r == 0 {
		goto i
	}
	ae = base.I64_extend_i32_s(C)
	if C < 0 {
		goto j
	}
	af = ae
k:
	ag = base.I64_extend_i32_s(b)
	if b < 0 {
		goto l
	}
	ah = ag
m:
	aq = base.I64_div_u_s(af*ah+int64(uint64(r)>>1), r)
	D = base.I32_wrap_i64(aq)
n:
	E = 0
	P = b>>31 | 1
	if C < E {
		goto o
	}
	F = P
p:
	if n < o {
		goto q
	}
	Q = F
r:
	if Q < 0 {
		goto s
	}
	R = D
t:
	f = R
a:
	S = H + 1
	an = *(*int32)(unsafe.Add(d, uint32(l0)))
	if uint32(S) < uint32(an) {
		e = e + 4
		b = f
		H = S
		goto d
	}
	i = f
b:
	m.StepsLeft = g
	return i
c:
	m.StepsLeft = g
	return 65536
e:
	s = 0
	if base.B2i32(base.B2i32(a < c)&base.B2i32(s < a) == s)&(base.B2i32(a <= c)|base.B2i32(s <= a)) != 0 {
		i = h
		goto b
	}
	j = 0
	T = base.I64_extend_i32_s(c)
	ak = base.B2i32(c < j)
	if c < j {
		goto u
	}
	p = T
v:
	if p == 0 {
		goto w
	}
	U = base.I64_extend_i32_s(a)
	if a < 0 {
		goto x
	}
	V = U
y:
	W = base.I64_extend_i32_s(b)
	if b < 0 {
		goto z
	}
	X = W
A:
	ao = base.I64_div_u_s(V*X+int64(uint64(p)>>1), p)
	t = base.I32_wrap_i64(ao)
B:
	u = 0
	I = b>>31 | 1
	if a < u {
		goto C
	}
	v = I
D:
	if c < j {
		goto E
	}
	J = v
F:
	if J < 0 {
		goto G
	}
	K = t
H:
	f = K
	goto a
u:
	p = 0 - T
	goto v
w:
	t = 2147483647
	goto B
x:
	V = 0 - U
	goto y
z:
	X = 0 - W
	goto A
C:
	v = u - I
	goto D
E:
	J = u - v
	goto F
G:
	K = j - t
	goto H
f:
	y = a - w
	k = c - w
	l = 0
	Y = base.I64_extend_i32_s(k)
	al = base.B2i32(k < l)
	if k < l {
		goto I
	}
	q = Y
J:
	if q == 0 {
		goto K
	}
	Z = base.I64_extend_i32_s(y)
	if y < 0 {
		goto L
	}
	aa = Z
M:
	ab = base.I64_extend_i32_s(b)
	if b < 0 {
		goto N
	}
	ac = ab
O:
	ap = base.I64_div_u_s(aa*ac+int64(uint64(q)>>1), q)
	z = base.I32_wrap_i64(ap)
P:
	A = 0
	L = b>>31 | 1
	if y < A {
		goto Q
	}
	B = L
R:
	if k < l {
		goto S
	}
	N = B
T:
	if N < 0 {
		goto U
	}
	O = z
V:
	f = O
	goto a
I:
	q = 0 - Y
	goto J
K:
	z = 2147483647
	goto P
L:
	aa = 0 - Z
	goto M
N:
	ac = 0 - ab
	goto O
Q:
	B = A - L
	goto R
S:
	N = A - B
	goto T
U:
	O = l - z
	goto V
g:
	r = 0 - ad
	goto h
i:
	D = 2147483647
	goto n
j:
	af = 0 - ae
	goto k
l:
	ah = 0 - ag
	goto m
o:
	F = E - P
	goto p
q:
	Q = E - F
	goto r
s:
	R = o - D
	goto t
}
func Fn13894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, c, n, o, v, d, p, q, e, f, k, r, g, h, s, i int32
	var t, w, l, u int32
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+532))
	if c == j {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(c)+136))
	d = j
	p = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 65536
	if o == 0 {
		i = q
		goto a
	}
	e = 0
	f = q
	k = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(e) {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	if int32(uint32(d)>>(uint(e)%32))&1 != 0 {
		goto h
	}
	g = 65536 - r
i:
	if g <= 0 {
		goto j
	}
	if 65535 < uint32(g) {
		h = f
		goto b
	}
	h = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(g)*base.I64_extend_i32_u(f)+32768) >> 16))
b:
	s = e + 1
	if o != s {
		e = s
		f = h
		k = k + 4
		goto f
	}
	i = h
a:
	t = v + d<<2
	w = *(*int32)(unsafe.Add(b, uint32(t)))
	if i != w {
		goto k
	}
	l = p
l:
	u = d + 1
	if u != n {
		d = u
		p = l
		goto e
	}
	m.StepsLeft = a
	return base.I32_extend8_s(l - 1)
c:
	m.StepsLeft = a
	return 6
d:
	m.StepsLeft = a
	return -1
g:
	h = int32(uint32(f) >> 1)
	goto b
h:
	g = r
	goto i
j:
	i = 0
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(t))) = i
	l = 1
	goto l
}
func Fn13900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, d, l, n, o, p, e, q, f, g, y, h, z, r, A, s int32
	var B, i, t, u, j, k, v, C, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	l = d & 3
	n = *(*int32)(unsafe.Add(a, uint32(c)+136))
	o = *(*int32)(unsafe.Add(a, uint32(c)+140))
	p = 0
	if 4 <= uint32(d) {
		goto c
	}
	t = p
d:
	u = t << 2
	j = o + u
	k = u + n
	v = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	w = 4
	x = v - 1
	if x != 0 {
		j = j + w
		k = k + w
		v = x
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 6
c:
	e = 0
	q = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + n
	g = e + o
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	h = 4
	z = *(*int32)(unsafe.Add(a, uint32(g+h)))
	*(*int32)(unsafe.Add(a, uint32(f+h))) = z
	r = 8
	A = *(*int32)(unsafe.Add(a, uint32(g+r)))
	*(*int32)(unsafe.Add(a, uint32(f+r))) = A
	s = 12
	B = *(*int32)(unsafe.Add(a, uint32(g+s)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = B
	i = q + h
	if d&-4 != i {
		e = e + 16
		q = i
		goto f
	}
	if l == 0 {
		goto a
	}
	t = i
	goto d
}
func Fn13971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, c, H, i, v, w, j, x, I, J, K, y, f, z, L int32
	var A, N, O, B, P, Q, k, l, R, n, C, S, T, U, V, W int32
	var X, g, o, D, E, p, q, r, h, F, s, t, G, Y, d int32
	e = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if H == 2 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn13667(m, u, 8479194, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if B == 0 {
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if Q == 0 {
		d = e
		goto a
	}
	k = 0
	l = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+1188))
	n = int32(*(*uint16)(unsafe.Add(b, uint32(R+k))))
	if 391 <= uint32(n) {
		goto h
	}
	V = *(*int32)(unsafe.Add(b, uint32(B)+20))
	m.StepsLeft = a - 1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	g = W
i:
	if g == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(o == 0)|base.B2i32(o != D) != 0 {
		s = o
		t = D
		goto e
	}
	E = 1
	p = l1 + E
	q = g + E
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if h == 0 {
		s = h
		t = r
		goto e
	}
	F = 1
	if h == r {
		p = p + F
		q = q + F
		goto j
	}
	s = h
	t = r
e:
	if s-t == 0 {
		d = l
		goto a
	}
d:
	G = l + 1
	Y = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(G) < uint32(Y) {
		k = k + 2
		l = G
		goto g
	}
	d = 0
a:
	m.StepsLeft = a
	return d
f:
	i = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if i == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if v == 0 {
		goto l
	}
	w = i + 20
	j = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)))
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	J = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.StepsLeft = a - 1
	K = Fn18578(m, J, 8435765)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto n
	}
	y = j + 4
	if uint32(y) < uint32(w+v<<2) {
		j = y
		goto m
	}
	f = 0
c:
	m.StepsLeft = a - 1
	z = Fn13667(m, f, 8454007, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if z == 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	if A == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	N = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = a
	return N
k:
	f = 0
	goto c
l:
	f = 0
	goto c
n:
	f = x
	goto c
b:
	m.StepsLeft = a
	return 0
h:
	C = n - 391
	S = *(*int32)(unsafe.Add(b, uint32(c)+1356))
	if uint32(S) <= uint32(C) {
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+1360))
	U = *(*int32)(unsafe.Add(b, uint32(T+C<<2)))
	g = U
	goto i
}
func Fn14092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, E, v, c, i, w, j, k, x, y, d, F, z, A, G, l int32
	var f, g, h, n, B, H, o, p, C, D, q, r, s, t, u int32
	e = 0
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	v = E + 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	w = v&255 - i
	if e < w {
		goto b
	}
	j = e
c:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	x = int32(uint32(v)>>8) - k
	y = 0
	if y < x {
		goto d
	}
	d = y
e:
	F = int32(*(*uint16)(unsafe.Add(b, uint32(c)+6)))
	z = F - k
	A = z + 1
	if uint32(A) <= uint32(d) {
		s = d
		t = j
		u = e
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint32(c)+2)))
	l = 1
	f = G - i + l
	g = d
	h = j
	n = d * f << (uint(l) % 32)
	B = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(f) {
		goto g
	}
	q = B
h:
	r = 0
	if base.B2i32(g == z) == r {
		g = g + 1
		h = r
		n = n + f<<(uint(l)%32)
		B = q
		goto f
	}
	s = A
	t = r
	u = q
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t + i | (s+k)<<8
	m.StepsLeft = a
	return u
b:
	j = w
	goto c
d:
	d = x
	goto e
g:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = H + (n + h<<1)
	p = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if C != 65535 {
		s = g
		t = p
		u = C
		goto a
	}
	D = p + 1
	if f != D {
		o = o + 2
		p = D
		goto i
	}
	q = 65535
	goto h
}
func Fn14169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, d, o, p, q, h, r, s, i, e, t, u, v, w, b, f int32
	var x, j, y, z, k, g, l int32
	var A int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+760))
	o = *(*int32)(unsafe.Add(a, uint32(d)+2020))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+3084))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = c - 1
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d+3048, l2)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+2020))
	if uint32(s) <= uint32(h) {
		l = 3
		goto e
	}
	i = h << 2
	e = *(*int32)(unsafe.Add(a, uint32(d+i)+2024))
	if l1 == 0 {
		b = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t == 0 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(i+v)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w
	b = e
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = f
	x = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = x
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	z = *(*int32)(unsafe.Add(a, uint32(y)+1412))
	if z == 1 {
		g = j
		goto b
	}
	if uint32(f) < 1240 {
		g = 107
		goto b
	}
	if uint32(f) < 33900 {
		goto f
	}
	k = 32768
g:
	g = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+768)) = b
	A = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+584)) = A
	l = j
e:
	m.StepsLeft = c
	return l
c:
	b = d + 1372
	goto a
d:
	m.StepsLeft = c
	return 0
f:
	k = 1131
	goto g
}
func Fn14198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, j, u, v, e, f, w, x, y, z, A, k, B, g, i int32
	var C, l, D, n, o, E, p, F, h, q, G, r, c int32
	var s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l2))) = s
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(j)+128))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if v != 0 {
		goto c
	}
	e = 18
	if 255 < uint32(l1) {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	w = *(*int32)(unsafe.Add(a, uint32(f)+1188))
	if w == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+3084))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+1188))
	g = 0
	i = B
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if z != C {
		goto e
	}
	if g < 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = g
	o = D
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	m.StepsLeft = b - 1
	p = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if p != 0 {
		c = p
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = h
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto g
	}
	r = q
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	c = q
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
c:
	n = l1
	o = j
	goto f
b:
	m.StepsLeft = b
	return 0
e:
	l = g + 1
	if k != l {
		g = l
		i = i + 2
		goto d
	}
	c = e
	goto a
g:
	r = h + G
	goto h
}
func Fn14213(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, h, A, q, b, B, e, r, s, t, k, u, C, f, D, i int32
	var E, g, c, v, l, w, x, n, y, F, z, G, H, o, p int32
	_ = E
	j = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto b
	}
	n = j
c:
	y = 0
	if uint32(h) <= uint32(n) {
		o = y
		p = y
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = F + n<<3
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	H = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = G & 2147483647
	p = H
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = d
	return p
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 1
	b = A + q
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = int32(uint32(h) >> (uint(q) % 32))
	r = j
	s = j
	t = h
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	k = B + e<<3
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == u {
		goto e
	}
	f = u & 2147483647
	if f == b {
		goto f
	}
	i = s
g:
	E = base.B2i32(uint32(f) < uint32(b))
	if uint32(f) < uint32(b) {
		goto h
	}
	g = e
i:
	if uint32(f) < uint32(b) {
		goto j
	}
	c = r
k:
	v = int32(uint32(g-c)>>1) + c
	l = b - f + e
	if uint32(l) < uint32(c) {
		goto l
	}
	w = l
m:
	if uint32(g) <= uint32(l) {
		goto n
	}
	x = w
o:
	if uint32(c) < uint32(g) {
		e = x
		r = c
		s = i
		t = g
		goto d
	}
	if i != 0 {
		o = b
		p = i
		goto a
	}
	n = c
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	m.StepsLeft = d
	return C
f:
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = D
	goto g
h:
	g = t
	goto i
j:
	c = e + 1
	goto k
l:
	w = v
	goto m
n:
	x = v
	goto o
}
func Fn14252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, r, s, j, t, u, k, b, v, w, l int32
	var n, x, y, z, A, o, p, B, C, q, D, E, c int32
	d = 0
	if 65535 < uint32(l1) {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e + 518
	g = e + 6
	h = int32(uint32(l1) >> 8)
	if h == 0 {
		goto b
	}
	j = g + h<<1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	k = t<<8 | u&248
	if k == 0 {
		c = d
		goto a
	}
	b = f + k
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = 8
	n = l1&255 - (v | w<<(uint(l)%32))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(x|y<<(uint(l)%32)) <= uint32(n) {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	o = z | A<<8
	if o == 0 {
		c = d
		goto a
	}
	p = b + 6 + o + n<<1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	q = B<<8 | C
	if q == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c = (q + (D | E<<8)) & 65535
a:
	return c
b:
	i = g + l1<<1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r|s == 0 {
		b = f
		goto c
	}
	c = d
	goto a
}
func Fn14286(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var e, i, t, u, v, c, f, g, j, k, l, d, n, o, p, q int32
	var r, h, w, s, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e) < uint32(i) {
		goto b
	}
c:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(x)
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = t + e*12
	f = e
	g = u + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = 16711935
	l = base.I32_rotr(j&k, int32(8)) | base.I32_rotr(j, int32(24))&k
	if uint32(l) < uint32(g) {
		goto e
	}
	d = l
f:
	n = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = 16711935
	if uint32(base.I32_rotr(n&o, int32(8))|base.I32_rotr(n, int32(24))&o) < uint32(d) {
		goto a
	}
	p = 24
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	r = 16711935
	h = base.I32_rotr(q&r, int32(8)) | base.I32_rotr(q, p)&r
	if h == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(uint32(w) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
		m.StepsLeft = b
		return
	}
a:
	s = f + 1
	if i != s {
		c = c + 12
		f = s
		g = d
		goto d
	}
	goto c
e:
	d = g
	goto f
}
func Fn14324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, g, u, h, v, i, j, k, c, w, l, n, x int32
	var e, d, o, f, p, y, z, A int32
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	i = 142
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if j == 0 {
		f = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	c = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == w {
		goto g
	}
h:
	n = c + 16
	if uint32(n) < uint32(k+j<<4) {
		c = n
		goto f
	}
	f = i
b:
	m.StepsLeft = b
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	z = Fn13682(m, y, e, l3, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	m.StepsLeft = b
	return z
a:
	if l4 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o != 0 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	f = 0
	goto b
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if g < u {
		goto k
	}
	h = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(t+h<<2)))
	e = v + l2
	d = s<<4 | 12
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = l2
	d = r
	goto a
k:
	h = g
	goto l
m:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = x + l2
	d = l
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l != 0 {
		goto m
	}
	goto h
j:
	p = d
	goto c
i:
	m.StepsLeft = b
	return 0
}
func Fn14354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, d, p, w, q, h, x, f, i, j, k, y, z, r, l, n int32
	var g, s, t, o, u, v, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	if d == c {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if p == 0 {
		b = c
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x != 0 {
		b = c
		goto a
	}
	f = 0
	i = q
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	j = int32(uint32(i-f)>>1) + f
	k = h + j*6
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	r = y<<8 | z
	if uint32(r) < uint32(l1) {
		goto c
	}
	if uint32(r) <= uint32(l1) {
		goto d
	}
	l = f
	n = j
e:
	if uint32(l) < uint32(n) {
		f = l
		i = n
		goto b
	}
	b = 0
a:
	m.StepsLeft = e
	return b
d:
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(k)+6))
	t = 16711935
	o = base.I32_rotr(s&t, int32(8)) | base.I32_rotr(s, int32(24))&t
	if o == g {
		b = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if uint32(u) < uint32(o) {
		b = g
		goto a
	}
	v = o + h
	if uint32(u+p) <= uint32(v) {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(base.B2i32(l2 == 0))
	b = 1
	goto a
c:
	l = j + 1
	n = i
	goto e
}
func Fn14411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, o, d, e, f, p, q, g, c, b, h, r, s, t int32
	var u, v, y, z, i, w, j, x, A, B, C, D int32
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = k - l
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l3 & n >> (uint(o) % 32)
	if d < k {
		goto a
	}
	e = (l + l2 - 1) & n >> (uint(o) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if f < e {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	q = 0
	if q < e {
		goto c
	}
	g = q
d:
	c = int32(uint32(g) >> 3)
	b = p + c
	if d < f {
		goto e
	}
	h = f
f:
	r = 7
	s = int32(-128) >> (uint(h&r) % 32)
	t = int32(base.Ui32(int32(255)) >> (uint(g&r) % 32))
	u = h >> 3
	v = u - c
	if 0 < v {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = C | t&s
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
a:
	return
c:
	g = e
	goto d
e:
	h = d
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = y | t
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	if v == 1 {
		goto h
	}
	i = u - 1
	w = i - c
	if w == 0 {
		j = i
		goto b
	}
	base.MemoryFill(m, b+1, int32(255), w)
	j = i
b:
	x = j + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	B = A | s
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(B)
	return
h:
	j = c
	goto b
}
func Fn14479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, s, t, u, f, v, w, x, y, z, A, i, B, C, D, E int32
	var F, e, c, G, H, j, I, d, k, l, b, g, n, o, h, p int32
	var q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if l2 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if s < l2 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if l1 < t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if u < l1 {
		goto a
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if l2 < v {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if w < l2 {
		e = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if l1 < x {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if y < l1 {
		e = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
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
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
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
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	i = 2
	B = *(*int32)(unsafe.Add(a, uint32(A+l2<<(uint(i)%32))))
	C = *(*int32)(unsafe.Add(a, uint32(B+l1<<(uint(i)%32))))
	c = C
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if c == G {
		goto a
	}
	goto c
	goto c
}
func Fn14488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, at, u, au, v, w, av, aw, ax, ay, az, aA, V, aB, aC, aD int32
	var aE, aF, k, d, aG, aH, W, aI, x, X, aJ, aK, aL, aM, F, G int32
	var H, I, J, Y, aN, l, Z, aa, ab, ac, e, f, i, n, o, aO int32
	var aP, aQ, ad, aR, ae, aS, af, aT, ag, K, L, p, ah, y, z, A int32
	var N, B, O, P, Q, R, ai, aU, q, aj, ak, al, am, g, h, j int32
	var r, s, aV, aW, aX, an, aY, ao, aZ, ap, a0, aq, S, T, t, ar int32
	var C, D, E, U, as int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if b == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = base.I32_rem_s(l1, at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = base.I32_rem_s(l2, au)
	w = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if v < av {
		k = w
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if aw < v {
		k = w
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if u < ax {
		k = w
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if ay < u {
		k = w
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	if d == aG {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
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
	R = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	ai = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	V = 2
	aB = *(*int32)(unsafe.Add(a, uint32(aA+v<<(uint(V)%32))))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+u<<(uint(V)%32))))
	d = aC
	goto h
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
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
func Fn14588(m *base.Module, l0 int32, l1 int32) {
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
	Fn14656(m, c, l1)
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
	Fn14546(m, c, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+396)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(c)+392))
	m.StepsLeft = a - 1
	Fn14546(m, c, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+400))
	m.StepsLeft = a - 1
	Fn14546(m, c, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+404))
	m.StepsLeft = a - 1
	Fn14546(m, c, t)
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
	Fn14546(m, c, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+728)) = 0
	x = *(*int32)(unsafe.Add(b, uint32(c)+580))
	m.StepsLeft = a - 1
	Fn14546(m, c, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+580)) = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)+420))
	m.StepsLeft = a - 1
	Fn14546(m, c, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+420)) = 0
	m.StepsLeft = a - 1
	Fn14545(m, c)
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
	j = Fn12208(m, c+232)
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
	Fn14546(m, c, d)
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
func Fn14721(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn14854(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5022(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9546
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9547
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 9548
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
		p = 8599186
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
	G = Fn668(m, h)
	a = m.M
	b = m.StepsLeft
	f = G
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn679(m, l1, 8582294, e)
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
	J = Fn14853(m, s, t)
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
	r = Fn3195(m, k, 8765769, 8, q, q)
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
	A = Fn18585(m, k)
	a = m.M
	b = m.StepsLeft
	if z == A {
		goto n
	}
	m.StepsLeft = b - 1
	Fn679(m, l1, 8491435, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = d
	goto b
h:
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	i = Fn86(m, l0, 8596055, w, x)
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
	p = 8641412
	goto d
k:
	f = 8654103
	goto c
m:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = F + 16
	goto c
}
func Fn14951(m *base.Module, l0 int32, l1 int32) {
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
					t = int32(*(*uint8)(unsafe.Add(b, uint32(i&255)+uint32(_consts[135]))))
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
			y = int32(*(*uint8)(unsafe.Add(b, uint32(x^p&255)+uint32(_consts[135]))))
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
func Fn15025(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
				Fn15027(m, l0, i)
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
func Fn15069(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4536(m, l1, 8747262, 4)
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
	Fn18325(m, j, 8192, 8896681, j)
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
func Fn15171(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[136]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	b = Fn5026(m, (k-int32(uint32(l^-1)>>30)&1)<<4+48)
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
	e = Fn4541(m)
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
	Fn4403(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10620308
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
func Fn15227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	o = Fn15192(m, l2, b+12, b+8, h)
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
	Fn15439(m, -1, 9899, l2)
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
	u = Fn15192(m, l2, b+12, b+8, f)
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
func Fn15232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = Fn15192(m, l2, b+12, b+8, i)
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
	Fn15439(m, h, 9904, l2)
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
	t = Fn15192(m, l2, b+12, b+8, f)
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
func Fn15470(m *base.Module, l0 int32) {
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
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8428087
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = 8744291
	m.StepsLeft = a - 1
	Fn1401(m, 2, c+80)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8601180
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8668560
	m.StepsLeft = a - 1
	Fn1401(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8569499
	j = int32(*(*uint8)(unsafe.Add(b, _consts[137])))
	if j != 0 {
		goto b
	}
	d = 8743710
c:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	m.StepsLeft = a - 1
	Fn1401(m, 2, c+48)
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
	l = Fn885(m, e, 256, 8757312, c+32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8575047
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	m.StepsLeft = a - 1
	Fn1401(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8902959
	m.StepsLeft = a - 1
	Fn1399(m, 1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1454(m, l0)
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
	d = 8744291
	goto c
}
func Fn15508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = *(*int32)(unsafe.Add(b, _consts[22]))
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
	v = Fn15514(m, h, e, l1, l2, l3)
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
	if base.B2i32(l3 == 11769024)|base.B2i32(uint32(l1) < uint32(e)) != 0 {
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
	u = *(*int32)(unsafe.Add(b, uint32(t<<2)+uint32(_consts[138])))
	m.StepsLeft = a
	return u
f:
	p = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a
	return p
g:
	c = j
	goto h
i:
	m.StepsLeft = a - 1
	d = Fn5017(m, c, 1, 24)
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
	s = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a
	return s
}
func Fn15539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15632(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn15588(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	C = Fn710(m, B, 8605104, c+16)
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
	Fn15631(m, f)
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
	F = Fn15588(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn15633(m, f, F)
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
	V = *(*int32)(unsafe.Add(b, _consts[139]))
	m.StepsLeft = a - 1
	W = Fn528(m, V, 0, 8684332, c)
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
	L = *(*int32)(unsafe.Add(b, _consts[51]))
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
	Fn15602(m, d, f)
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
func Fn15634(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn15588(m, r)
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
	H = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn671(m)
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
	Fn15602(m, c, r)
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
func Fn15700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, d, q, r, s, t, h, u, v, c, w, e, x, i, y int32
	var j, z, k, l, A, B, C, D, n, E, o, f int32
	m.StepsLeft = b - 1
	Fn15701(m, l0)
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
	E = *(*int32)(unsafe.Add(a, _consts[4]))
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
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4682(m, l)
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
func Fn15901(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn710(m, o, 8605104, c)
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
	Fn15866(m, g, e)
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
	w = Fn15868(m, g, e)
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
	Fn15867(m, e)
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
	Fn4505(m, f, 8720000, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn680(m, 1, 8896230, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = 13709108
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	j = 1
	*(*int32)(unsafe.Add(a, _consts[140])) = u + j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	d = c + 16
	m.StepsLeft = b - 1
	Fn3240(m, i, l1 - -64, v, d, j, c+32, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = -1
	x = 13709108
	y = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = y - 1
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
		q = 8599186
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
	F = Fn668(m, h)
	a = m.M
	b = m.StepsLeft
	e = F
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4507(m, 8738000, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4682(m, d)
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
	q = 8641412
	goto d
i:
	e = 8654103
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = E + 16
	goto c
}
func Fn16024(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, p, q, r, j, s, t, u, v, w, x, y, z, d, g int32
	var f, k, A, l, B, h, C, i, n, D, o, E int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4420(m, e)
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
	v = Fn16021(m, j, u)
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
	Fn4601(m, c)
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
	Fn671(m)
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
func Fn16116(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn710(m, n, 8765713, c)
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
	Fn678(m, 1, 34, d)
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
	i = Fn4540(m)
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
	Fn16114(m, i, z)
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
	h = Fn16113(m, r, s)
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
func Fn16148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, l, n, o, p, q, r, s, t, u, v, f, i, w int32
	var x, y, h, g, z, d, A, B, C, D, E, F, G, c int32
	e = 0
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if j&33 != 1 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn16142(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	u = Fn16142(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	i = 1
	w = *(*int32)(unsafe.Add(b, uint32(f)+8))
	x = *(*int32)(unsafe.Add(b, uint32(f)+16))
	y = *(*int32)(unsafe.Add(b, uint32(f)+20))
	h = y
	g = x
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		c = i
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g+8))))
	if z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	A = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if A < 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if B != 10 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn4682(m, C+8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	F = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	Fn16149(m, l0, E+8, F, d+52)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	h = h - 1
	g = g + (w<<(uint(i)%32)&8 ^ 24)
	goto g
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	s = Fn16136(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = e
		goto a
	}
	goto e
f:
	c = 1
	goto a
}
func Fn16232(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, c, r, s, t, u, v, w, e, d, g, f, x, y, z int32
	var A, B, C, i, j, k, l, n, D, o, p, E, F int32
	_ = A
	h = 0
	q = m.G0
	c = q - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = h
	m.StepsLeft = a - 1
	r = Fn5023(m, 8993003)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8744291
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8427826
	m.StepsLeft = a - 1
	Fn1401(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[141]))
	w = *(*int32)(unsafe.Add(b, _consts[142]))
	e = w
	d = r
	g = v * 24
	f = h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8474219
	if f != 0 {
		goto d
	}
	n = 8993003
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	m.StepsLeft = a - 1
	Fn1401(m, 2, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if o != 0 {
		goto f
	}
	p = d
g:
	m.StepsLeft = a - 1
	Fn4966(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.G0 = c + 48
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if x != 0 {
		goto h
	}
	j = d
	k = f
i:
	l = 24
	e = e + l
	d = j
	g = g - l
	f = k
	goto b
h:
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	A = Fn4480(m, c+44, 0, 8515111, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+44))
	j = i
	k = i
	goto i
d:
	n = f + 2
	goto e
f:
	p = o
	goto g
}
func Fn16242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, g, h, f, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	_, _ = u, w
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = l2 * 20
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + c
	e = int32(*(*int8)(unsafe.Add(a, uint32(d-19))))
	if e <= -7 {
		goto f
	}
g:
	f = c - 20
	if f != 0 {
		c = f
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(l1) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(l) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(d-4)))
	m.StepsLeft = b - 1
	Fn16414(m, l0, e, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[143]))
	if q != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16238(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 13710252
	v = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = v - s
	w = 13710288
	x = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = x - 1
	goto k
}
func Fn16292(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, g, k, l, n, o, p, q, r, s, t, u int32
	var v, e, h, w int64
	var x, f float64
	_, _, _ = k, o, t
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 2 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = m.T0[g].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	h = v
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = (h - w) * 1000000
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+90)))
	if q&2 != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = 0
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	f = base.F64_mul(x, float64(8.64e+07))
	if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
		e = int64(-9223372036854775807 - 1)
		goto d
	}
	if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
		e = 9223372036854775807
		goto d
	}
	e = base.I64_trunc_sat_f64_s(f)
d:
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	h = e
	goto e
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, r, l1, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, p, e, q, i, c, j, k, r, s, t, l, u, f, g int32
	var n, v, o int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = 7
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	e = Fn16246(m, p, base.I64_extend_i32_u(l1<<5))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	i = (l1 - d) << 5
	if i != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	if d < l1 {
		goto f
	}
g:
	g = 0
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryFill(m, e+d<<5, int32(0), i)
	goto e
f:
	c = e + d<<5
	j = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto i
	}
c:
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	o = v
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = t
	m.StepsLeft = b - 1
	l = Fn16459(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	if l == 0 {
		g = h
		goto b
	}
	f = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	if l1 != f {
		c = c + 32
		j = f
		goto h
	}
	goto g
i:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 < n {
		o = n
		goto j
	}
	goto c
	goto c
}
func Fn16326(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, d, n, b, j, o, p, q, r, s, t, e, u, v, k int32
	var f, l, w, x, y, z, g int32
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == h {
		g = h
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if i == 2 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Fn16339(m, l0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
d:
	m.StepsLeft = c
	return g
f:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		f = j
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p != 2 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if r != 1 {
		goto c
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(s)
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(l)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w - l
	x = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = c - 1
	Fn16338(m, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	goto g
b:
	if l1 != 0 {
		goto e
	}
	if f != 0 {
		g = f
		goto d
	}
	goto e
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	m.StepsLeft = c - 1
	e = Fn16335(m, b, t, 1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch e&255 - 10 {
	case 0, 3:
	default:
		f = e
		goto b
	}
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e != 0 {
		goto h
	}
	k = 10724
i:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	f = e
	goto b
a:
	m.StepsLeft = c
	return 0
h:
	k = 10723
	goto i
}
func Fn16347(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y int32
	_, _ = s, u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if d != 0 {
		goto d
	}
e:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = 0
	m.StepsLeft = b
	return
d:
	c = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(g) <= uint32(c) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(c) {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(j) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if e != 0 {
		c = e
		goto f
	}
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if l != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[143]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto a
h:
	m.StepsLeft = b - 1
	Fn16238(m, l0, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
i:
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = 13710252
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = t - q
	u = 13710288
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = v - 1
	goto j
}
func Fn16349(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	_, _ = u, w
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(c) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(c) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[143]))
	if q != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16238(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 13710252
	v = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = v - s
	w = 13710288
	x = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = x - 1
	goto g
}
func Fn16390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, e, k, l, n, f, o, p, q, g, h, r, s, t int32
	var u, v, i, w, x, y, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if j != 1 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if d&512 != 0 {
		goto e
	}
	if d&24578 != 2 {
		goto a
	}
	if d&4096 != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r <= h {
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(s)
b:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	u = t | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = v
g:
	m.StepsLeft = b - 1
	w = Fn16461(m, i, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return w
d:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return 0
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn16561(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = b
	return y
e:
	i = c
	goto g
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 10715 {
		goto i
	}
	g = e
j:
	if g == 10716 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f+1) <= uint32(l) {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = q
	goto j
c:
	m.StepsLeft = b
	return 0
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(p)
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return 0
}
func Fn16412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, j, u, v, w, k, l, x, n, d, e, c, o, p, y int32
	var q, f, z, g, A, B, h, r, C, s int32
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if t < j+l1 {
		goto a
	}
	k = j
b:
	l = 20
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = x + k*l
	d = l2
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = n + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
	p = 1
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	q = c + 8
	f = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))))
	g = 0
	if base.B2i32(z&p == g)|base.B2i32(f <= g) == g {
		goto d
	}
e:
	B = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(h)
	r = e + 20
	if l1*l != r {
		d = d + 4
		e = r
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = C + l1
	s = n
f:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b - 1
	u = Fn16399(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if u != 0 {
		s = i
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = w
	goto b
g:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + f
	goto e
}
func Fn16428(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, v, h, i, j, k, w, e, c, x, y, z int32
	var A, l, B, n, C, o, p, f, D, q, d int32
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	if g != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	if t == 0 {
		goto f
	}
g:
	h = base.I32_wrap_i64(l1)
	i = 0
	if i < h {
		goto h
	}
	j = i
i:
	m.StepsLeft = b - 1
	k = Fn16246(m, l0, base.I64_extend_i32_u(j))
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k != 0 {
		d = k
		goto a
	}
c:
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if x != 0 {
		d = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if y != 0 {
		d = e
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < A {
		goto j
	}
k:
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(l)
	B = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = B + 1
	n = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if n == l {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn16295(m, n, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if p == 0 {
		d = e
		goto a
	}
	f = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	D = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = D + 1
	q = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if q != 0 {
		f = q
		goto l
	}
	d = e
a:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	r = m.T0[g].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto c
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	u = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto c
	}
	goto g
h:
	j = h
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto k
}
func Fn16454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, k, d, l, n, o, e, p, z, A, q, r, s, t, u int32
	var v, c, B, C, f, g, h, w, D, E, F, x, y, G int32
	i = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if j != 0 {
		goto b
	}
	e = i
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p != 0 {
		goto d
	}
	r = l0 + 4
	s = l0 + 8
e:
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	if t != 0 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a
	return G
b:
	k = j
	d = l1 + 1
	l = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = (l + k&223) * -1640531535
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if o != 0 {
		k = o
		d = d + 1
		l = n
		goto h
	}
	e = n
	goto c
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = base.I32_rem_u_s(e, z)
	q = p + A<<3
	r = q
	s = q + 4
	goto e
f:
	u = s
	v = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(u)))
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e != B {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = C
	g = l1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if h == w {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[152]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[152]))))
	if E != F {
		goto a
	}
l:
	x = 1
	f = f + x
	g = g + x
	goto j
a:
	y = v - 1
	if y != 0 {
		u = c
		v = y
		goto i
	}
	goto g
k:
	if h != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a
	return D
}
func Fn16468(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, f, g, d, h, q, r, s, t, i, e, j, k, l, n int32
	var u, v, w, o, x, y, z, A, B, C, D, E, F, G, H int32
	_, _ = C, E
	p = m.G0
	c = p - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if g != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	d = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[143]))
	if y != 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto d
	}
	goto c
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	j = *(*int32)(unsafe.Add(a, _consts[154]))
	if j == 0 {
		goto i
	}
	l = j
j:
	if uint32(e) <= 76 {
		goto k
	}
	n = 0
l:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[155]))))
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	w = Fn18481(m, u+12303128, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	if i != 0 {
		goto m
	}
	o = 8993003
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8653506
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 43395
	m.StepsLeft = b - 1
	Fn16233(m, 4106, 8515028, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
i:
	k = 30490640
	*(*int32)(unsafe.Add(a, _consts[154])) = k
	l = k
	goto j
k:
	n = e
	goto l
m:
	o = i
	goto n
g:
	z = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 13710252
	D = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = D - A
	E = 13710288
	F = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = F - 1
	goto h
}
func Fn16545(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, i, q, d, j, f, k, l, r, n, s, g, o, p, t int32
	var u, v, w, x, y, h, z, A, B int32
	var C, D, E int64
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e < i {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+104)) = E
	m.StepsLeft = c - 1
	Fn16547(m, h, b+232, -1, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c
	return B
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = e
	j = i
	f = q
	k = e
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f)))
	if l != 0 {
		goto e
	}
	g = j
	o = f
f:
	p = k + 1
	if p < g {
		d = d + 4
		j = g
		f = o
		k = p
		goto d
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn16546(m, b, l)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+96))
		*(*int32)(unsafe.Add(a, uint32(n+d))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(b)+24))
		g = s
		o = n
		goto f
	}
c:
	m.StepsLeft = c
	return 0
}
func Fn16598(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var k, w, l, x, d, c, n, y, o, z, A, B, f, p, g, q int32
	var C, r int32
	var h, s, D, e, E, F, G, i, t, u, H, v, j int64
	k = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x == 0 {
		goto c
	}
	h = int64(*(*uint16)(unsafe.Add(a, uint32(l)+24)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if d <= 0 {
		j = h
		goto a
	}
	if 4 <= uint32(d) {
		goto d
	}
	p = k
	t = h
e:
	g = p<<2 + l0 + 120
	q = d & 3
	u = t
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int64(*(*uint16)(unsafe.Add(a, uint32(C)+24)))
	v = (H + 1) * u
	r = q - 1
	if r != 0 {
		g = g + 4
		q = r
		u = v
		goto f
	}
	j = v
a:
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return -1
d:
	c = l0 + 132
	n = k
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	D = int64(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	e = 1
	o = 4
	z = *(*int32)(unsafe.Add(a, uint32(c-o)))
	E = int64(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	A = *(*int32)(unsafe.Add(a, uint32(c-8)))
	F = int64(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	B = *(*int32)(unsafe.Add(a, uint32(c-12)))
	G = int64(*(*uint16)(unsafe.Add(a, uint32(B)+24)))
	i = (D + e) * ((E + e) * ((F + e) * ((G + e) * s)))
	f = n + o
	if d&124 != f {
		c = c + 16
		n = f
		s = i
		goto g
	}
	if d&3 == 0 {
		j = i
		goto a
	}
	p = f
	t = i
	goto e
}
func Fn16690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, s, i, j, t, d, k, u, l, n, o, v int32
	var w, x, p, y, q, z, A, B, r, C int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if l2 < f {
		goto e
	}
	q = 2
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+(l2-f)<<(uint(q)%32)+base.B2i32(A&32 == 0)<<(uint(q)%32))+16))
	r = -1
	m.StepsLeft = b - 1
	Fn16362(m, l1, B, r, 1, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	g = 12233760
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		d = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if h == 0 {
		goto c
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if uint32(s) <= uint32(l2) {
		goto c
	}
	d = h + l2*40
b:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if k&8192 != 0 {
		goto f
	}
g:
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn16368(m, l1, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 25
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = j
	m.StepsLeft = b - 1
	Fn16303(m, i, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = g
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	u = k&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(u)
	goto g
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto j
	}
d:
	m.StepsLeft = b - 1
	w = Fn16294(m, l, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = w
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	goto i
j:
	o = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if v == o {
		p = o
		goto k
	}
	goto d
	goto d
}
func Fn16714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, j, k, l, n, o, c, e, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	_, _, _ = q, w, y
	f = m.G0
	d = f - 32
	m.G0 = d
	switch l2 + 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	n = Fn16263(m, 8804201, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	if l0 == 0 {
		goto c
	}
	if c != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn16364(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	k = Fn16263(m, 8547279, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
f:
	m.StepsLeft = a - 1
	i = Fn16263(m, 8806922, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l1
	m.StepsLeft = a - 1
	g = Fn16263(m, 8804176, d+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	e = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	q = Fn16299(m, p, c, -1, e, -1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[143]))
	if s != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(b, _consts[144]))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(b, _consts[145]))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 13710252
	x = *(*int32)(unsafe.Add(b, _consts[146]))
	*(*int32)(unsafe.Add(b, _consts[146])) = x - u
	y = 13710288
	z = *(*int32)(unsafe.Add(b, _consts[147]))
	*(*int32)(unsafe.Add(b, _consts[147])) = z - 1
	goto i
}
func Fn16759(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, r, d, s, c, g, k, h, e, i, t, f, u, v, l, w int32
	var n, x, o, y, p, z, A, q, B int32
	j = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if s == j {
		goto a
	}
	g = l1
	h = j
	i = 1
	c = g
	k = h
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t | 256
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == 0 {
		p = e
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if u != 0 {
		l = 8781626
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if v == 0 {
		g = f
		h = c
		i = e + 1
		c = g
		k = h
		e = i
		goto c
	}
	l = 8786948
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = (w + 120) & 255
	if uint32(n) <= 2 {
		goto f
	}
	o = 8807893
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8659057, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = e + 1
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if z&6 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(A)+144))
	if base.B2i32(q <= 0)|base.B2i32(p <= q) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8787631, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[156])))
	o = x
	goto g
b:
	m.StepsLeft = b
	return
}
func Fn16820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, h, i, j, n, o, p, k, q, e, l, r, s, t int32
	var u, g, v, w, x, y int32
	f = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if base.B2i32(d == f)|base.B2i32(c == f) == f {
		goto b
	}
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = q
d:
	l = e + 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(l)
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	g = c + e<<4
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	m.StepsLeft = b
	return
c:
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn16770(m, w, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h < d {
		e = h
		goto d
	}
	i = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(i+d<<4-16)))
	if j != 0 {
		goto f
	}
	k = d
g:
	*(*int32)(unsafe.Add(a, uint32(k<<4+i-16))) = l3
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn16239(m, n, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
		k = p
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	t = Fn16839(m, s, c, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = t
	m.StepsLeft = b
	return
}
func Fn16866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, N, i, j, O, P, k, Q, l, v, w, x, d, g, R int32
	var n, o, S, T, p, U, q, y, z, V, A, B, W, X, C, D int32
	var E, Y, F, e, h, Z, r, s, aa, ab, t, ac, u, G, H, ad int32
	var I, J, ae, af, K, L int32
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	c = l0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto j
	}
	i = f & -4
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = i
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 168 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L != 0 {
		c = L
		goto i
	}
	goto h
j:
	if f&1 == 0 {
		j = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if N != l1 {
		j = f
		goto d
	}
	i = f&-4 | 2
	goto k
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q <= 0 {
		goto a
	}
	l = 8
	v = k
	w = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+v)))
	if x != 0 {
		goto q
	}
r:
	D = w + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if D < Y {
		l = l + 16
		v = E
		w = D
		goto p
	}
	goto a
l:
	if l2 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j & -2097153
	goto a
q:
	d = x
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto t
	}
	n = g & -4
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	o = n
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch S - 168 {
	case 0:
		goto v
	default:
	case 4:
		goto w
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn16866(m, X, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		d = C
		goto s
	}
	goto r
t:
	if g&1 == 0 {
		o = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if R != l1 {
		o = g
		goto e
	}
	n = g&-4 | 2
	goto u
w:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U <= 0 {
		goto b
	}
	q = 8
	y = p
	z = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(q+y)))
	m.StepsLeft = b - 1
	Fn16866(m, V, l1, l2)
	a = m.M
	b = m.StepsLeft
	A = z + 1
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if A < W {
		q = q + 16
		y = B
		z = A
		goto x
	}
	goto b
v:
	if l2 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if T != l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o & -2097153
	goto b
n:
	e = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto z
	}
	r = h & -4
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	s = r
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aa - 168 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn16866(m, af, l1, l2)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != 0 {
		e = K
		goto y
	}
	goto o
z:
	if h&1 == 0 {
		s = h
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Z != l1 {
		s = h
		goto f
	}
	r = h&-4 | 2
	goto A
C:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac <= 0 {
		goto c
	}
	u = 8
	G = t
	H = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u+G)))
	m.StepsLeft = b - 1
	Fn16866(m, ad, l1, l2)
	a = m.M
	b = m.StepsLeft
	I = H + 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if I < ae {
		u = u + 16
		G = J
		H = I
		goto D
	}
	goto c
B:
	if l2 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ab != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s & -2097153
	goto c
}
func Fn17068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, g, q, h, r, f, i, s, d, j, e, t, u, v, w int32
	var x, y, k, z, A, l, B, C, n, c int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p != 0 {
		c = 1
		goto a
	}
	g = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 168 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h&(r|32) != 0 {
		c = g
		goto a
	}
	f = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = s
	j = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == l1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if t != u {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if v != w {
		goto b
	}
	if l2 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h&-8388641 | 32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + 1
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if k == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = 0
	m.StepsLeft = b - 1
	B = Fn16828(m, A, k, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return c
h:
	c = f
	goto a
b:
	n = j - 1
	if n != 0 {
		d = d + 8
		j = n
		goto c
	}
	goto h
d:
	m.StepsLeft = b - 1
	x = Fn16909(m, e)
	a = m.M
	b = m.StepsLeft
	if x < 66 {
		c = f
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b
	return 0
}
func Fn17074(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, g, e, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f int32
	_, _ = u, w
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	c = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(c) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(c) {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		c = f
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn16239(m, l0, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[143]))
	if q != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16238(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto a
k:
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = 13710252
	v = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = v - s
	w = 13710288
	x = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = x - 1
	goto l
}
func Fn17089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, f, e, g, u, h, v, w, i, j, k, l, c, n, o, x int32
	var p, q, y, z, r, s, d int32
	t = m.G0
	f = t - 16
	m.G0 = f
	e = 1
	g = f + 8
	m.StepsLeft = a - 1
	u = Fn16461(m, l0, g)
	b = m.M
	a = m.StepsLeft
	if 0 < u {
		d = e
		goto a
	}
	if l2 != 0 {
		goto b
	}
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	k = base.B2i32(j == 45)
	if uint32(k^-1+l1) <= 2 {
		goto d
	}
e:
	d = 0
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return d
b:
	h = l0 + l1
	v = 48
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(v)
	m.StepsLeft = a - 1
	w = Fn16461(m, l0, g)
	b = m.M
	a = m.StepsLeft
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(i)
	if i < w {
		d = e
		goto a
	}
	goto c
d:
	if j == 45 {
		goto f
	}
	l = 0
g:
	c = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+(l0+k)))))
	if n != 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[157]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[152]))))
	r = z
	s = 0
j:
	if r == s {
		d = e
		goto a
	}
	goto e
f:
	l = -1
	goto g
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[152]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[157]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[152]))))
	if o != p {
		r = p
		s = o
		goto j
	}
	q = c + 1
	if l1+l != q {
		c = q
		goto h
	}
	d = e
	goto a
}
func Fn17098(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, o, e, b, p, q, r, s, t, u, g, v, w, x, y, z int32
	var A, B, C, D, E, h, i, d int32
	var j, F, k, l, n int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = l0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	e = l0
	b = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if p != o {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if q != r {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if s&64 == 0 {
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = 513
	if u&g != g {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	if j&F == j {
		d = e
		goto b
	}
d:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	n = k & l
	if n != l {
		goto c
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+18)))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if w < v {
		goto c
	}
	x = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if y < x {
		goto c
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if A < z {
		goto c
	}
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c
	return d
f:
	d = h
	goto b
a:
	h = b + 56
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i != 0 {
		e = h
		b = i
		goto e
	}
	goto f
c:
	if k != n {
		goto a
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if B < C {
		goto a
	}
	D = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if E <= D {
		d = e
		goto b
	}
	goto a
	goto a
}
func Fn17102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, j, q, r, s, t, u, c, k, v, l, w, x, f int32
	var n, o, i, y, z, A, B, e, p, C int32
	_ = z
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto d
	}
	c = j
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k != 0 {
		goto f
	}
	l = 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w <= 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+76))
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = f + l2
	o = f + (l + x)
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	y = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if y <= i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = i + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = B + i*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 95
b:
	p = f + 1
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if p < C {
		f = p
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if q == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	t = Fn16397(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	c = t
	goto e
j:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	s = r | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(s)
	goto k
c:
	m.StepsLeft = b
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	l = v
	goto g
i:
	m.StepsLeft = b - 1
	z = Fn16410(m, c, 95, l1, o, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn17128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, u, d, v, e, w, h, x, i, y, z, f, j, A int32
	var B, k, C, D int32
	var E, l, n, o, p, q, r, s int64
	g = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	d = Fn16354(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	h = 100
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w*h + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if x != 0 {
		goto b
	}
	i = 16
c:
	E = *(*int64)(unsafe.Add(a, uint32(d+i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	Fn16253(m, c+24, 8416575, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 0 < z {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn16370(m, l0, c+24, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 48
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	i = 8
	goto c
d:
	f = g
	j = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	n = *(*int64)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+40))
	o = *(*int64)(unsafe.Add(a, uint32(A+f)))
	p = o + l
	if uint64(p*11) < uint64(n*10) {
		goto g
	}
	q = l
h:
	r = base.I64_div_u_s(n+o, p)
	if r == 2 {
		goto i
	}
	s = r
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn16253(m, c+24, 8416574, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = j + 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k < C {
		f = f + 8
		j = k
		goto f
	}
	goto e
g:
	q = 2
	goto h
i:
	s = q
	goto j
}
func Fn17155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, c, k, f, r int64
	var d, g, s, t, l, e, u, v, w, x, n, y, z, A, h, B int32
	var C, o, D, E int32
	var i float64
	_, _ = x, z
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if g&36 != 0 {
		goto c
	}
	if g&8 != 0 {
		goto d
	}
	if g&18 == 0 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		c = j
		goto a
	}
	t = m.G0
	l = 16
	e = t - l
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	x = Fn16391(m, u, e+8, v, w)
	a = m.M
	b = m.StepsLeft
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + l
	c = q
a:
	k = 1
	if c <= k {
		goto e
	}
	f = c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	r = int64(*(*int32)(unsafe.Add(a, uint32(y)+128)))
	if r < f {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn16244(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
	o = base.I32_wrap_i64(f)
	m.StepsLeft = b - 1
	Fn16265(m, o, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16362(m, l0, h, o, 0, 10715)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	c = p
	goto a
d:
	i = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		goto i
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) != 0 {
		goto j
	}
	c = base.I64_trunc_sat_f64_s(i)
	goto a
i:
	c = int64(-9223372036854775807 - 1)
	goto a
j:
	c = 9223372036854775807
	goto a
e:
	f = k
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	m.StepsLeft = b - 1
	z = Fn16299(m, n, 8632157, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn16364(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn17192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, n, d, t, e, j, o, u, k, p, g, v, l, h, w int32
	var i, q, x, y, z, A, c, r, B int32
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	if s&1056 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < n {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn17033(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b
	return 2
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = n
	j = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = f + 8 + j*48
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if u != t {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	if k == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+300))
	if g == 0 {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == v {
		goto h
	}
	l = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if h == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != k {
		l = h
		goto i
	}
	i = h
	q = l + 12
j:
	if d == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A
a:
	r = j + 1
	if r < c {
		e = c
		j = r
		goto g
	}
	goto e
h:
	i = g
	q = p + 300
	goto j
f:
	m.StepsLeft = b
	return 0
}
func Fn17239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, h, r, s, i, j, d, t, k, u int32
	var v, w, e, x, y, z, A, B, C, D, E, F, G, f int32
	_, _, _ = v, B, D
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+104))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = o + p*20
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 66 {
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if h&8 != 0 {
		goto d
	}
	i = 8410401
e:
	if h&4 != 0 {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	d = Fn16263(m, 8509309, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn16299(m, u, d, -1, k, -1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	if d == e {
		f = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	if x != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	f = 1
	goto b
d:
	i = 8577301
	goto e
f:
	j = 8434942
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	y = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 13710252
	C = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = C - z
	D = 13710288
	E = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = E - 1
	goto i
}
func Fn17278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, e, b, k, l, c, n, o, f, p, g, h, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, _consts[158]))
	e = j*52 + 68
	m.StepsLeft = d - 1
	b = Fn16244(m, base.I64_extend_i32_u(e))
	a = m.M
	d = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = d
	return 0
a:
	m.StepsLeft = d
	return 0
b:
	if e != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[158]))
	if l != 0 {
		goto f
	}
	c = 13710528
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if n == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.B2i32(l2 != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + l1 + 32
	m.StepsLeft = d - 1
	Fn17279(m, b)
	a = m.M
	d = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	i = b + 40
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r != 0 {
		goto l
	}
	m.StepsLeft = d - 1
	Fn17280(m, b)
	a = m.M
	d = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	base.MemoryFill(m, b, int32(0), e)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 10
	c = b + 68
	goto g
h:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(o)
	f = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	goto i
j:
	g = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + g
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - h
	i = c + 16
	goto k
l:
	m.StepsLeft = d
	return b
}
func Fn17287(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, i, j, k, l, n, d, s, e, c, t, u, v, h, o int32
	var p, w, x, q, y, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) <= uint32(f) {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(f-l1) < uint32(g) {
		goto c
	}
	j = 1
	k = int32(uint32(g) >> (uint(j) % 32))
	l = k
	n = k - j
d:
	d = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = s + d<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto g
	}
	if d != n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 - 1
	goto b
c:
	i = g - 1
	l = l1 & i
	n = f & i
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l1) <= uint32(t) {
		goto i
	}
	q = c + 16
j:
	e = q
	goto f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v - 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn17285(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto m
	}
	q = e
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = w - 1
	goto l
m:
	m.StepsLeft = b
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = 1
	d = (y - r) & (d + r)
	goto e
}
func Fn17331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, o, p, q, r, s, e, t, f, c, u, v int32
	var w, x, g, y, z, h, A, B, C, D, i int32
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	k = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, k, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn788(m, l0, n, d, 2049, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+336))
	if l4 != 0 {
		goto b
	}
	e = 1
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = 0
	m.StepsLeft = b - 1
	c = Fn250(m, p+20, s, e, base.B2i32(t != 2), f, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if x&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	if l4 != 0 {
		goto f
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	e = 2
	goto c
d:
	g = 6
	goto e
f:
	m.StepsLeft = b - 1
	y = Fn18585(m, l4)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	h = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l4, y, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if D&64 != 0 {
		goto h
	}
	i = 262
i:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	goto g
h:
	i = 6
	goto i
}
func Fn17459(m *base.Module, l0 int32, l1 int32) {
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
	ah = Fn710(m, ag, 8805808, c)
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
	at = Fn18572(m, h+16, d+16, J)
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
	f = *(*int32)(unsafe.Add(a, _consts[160]))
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
	al = *(*int32)(unsafe.Add(a, _consts[161]))
	E = 0
	m.StepsLeft = b - 1
	am = Fn528(m, al, E, 8455263, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto a
l:
	m.StepsLeft = b - 1
	ao = Fn4520(m, d)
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
	ax = Fn17353(m, N+16, aw)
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
	aH = Fn18572(m, n+16, e+16, aa)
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
	aC = Fn4520(m, e)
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
func Fn17507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn3174(m, p, q+r, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	v = Fn3165(m, u, l1, l2)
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
	Fn3093(m, l0, 0, 2, 1, 4, 8940693, d)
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
func Fn17513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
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
	y = Fn18562(m, l1+16)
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
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(c)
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
	t = Fn4731(m, l1+16, i, 8641412, i)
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
	v = Fn4731(m, l1+16, j, 8489871, j)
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
	x = Fn4731(m, l1+16, l, 8577097, l)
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
		*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(c)
		goto d
	}
	*(*uint8)(unsafe.Add(a, _consts[162])) = uint8(c)
	goto d
m:
	n = p
	goto n
o:
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(c)
	D = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if D != 1 {
		d = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if E&8 != 0 {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn4604(m, 13710932, 11237, e+15)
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
func Fn17585(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn4540(m)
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
	d = Fn4568(m, x)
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
	Fn4606(m, A, g, 303)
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
	Fn671(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto j
	}
k:
	i = 0
	m.StepsLeft = b - 1
	Fn4505(m, i, 8455441, i)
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
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	if o == p {
		goto d
	}
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto d
g:
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	w = *(*int32)(unsafe.Add(a, uint32(v+e)))
	f = w
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(z+j))) = d
	g = d
	goto c
}
func Fn17632(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn17631(m, c, f)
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
	Fn4681(m, C)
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
	Fn671(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4505(m, h, 8455441, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[168]))
	if q == r {
		goto a
	}
	goto h
f:
	v = *(*int32)(unsafe.Add(a, _consts[168]))
	i = 0
	m.StepsLeft = b - 1
	w = Fn528(m, v, i, 8642092, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17688(m *base.Module, l0 int32, l1 int32) {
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
	Fn4686(m, l1)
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto k
	}
l:
	g = 0
	m.StepsLeft = b - 1
	Fn4505(m, g, 8455441, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	if o == p {
		goto b
	}
	goto l
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4505(m, h, 8565625, h)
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
	w = Fn714(m, c, u, v)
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
func Fn17727(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn710(m, G, 8799523, c)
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
	K = *(*int32)(unsafe.Add(a, _consts[47]))
	t = *(*int32)(unsafe.Add(a, uint32(K+s)))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn712(m, e)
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
	T = Fn18572(m, h+16, d+16, y)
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
	Fn17725(m, U, V, l1)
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
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 0 {
		goto p
	}
q:
	r = 0
	m.StepsLeft = b - 1
	Fn4505(m, r, 8455441, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, _consts[168]))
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
	O = Fn4520(m, d)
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
func Fn17752(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn4540(m)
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
	y = Fn3254(m, w, x, 6)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17561(m, y, d)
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
	E = Fn4572(m, B, D, d)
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
	Fn671(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4505(m, h, 8455441, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	if o == p {
		goto b
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
}
func Fn17817(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	j = *(*int32)(unsafe.Add(a, _consts[169]))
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
	Fn17601(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	D = Fn4572(m, B, C, c)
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
	Fn671(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto h
	}
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4505(m, i, 8455441, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, _consts[168]))
	if q == r {
		goto b
	}
	goto d
	goto d
}
func Fn17897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, i, j, B, k, l, n, o, p, C, D, E, F, G int32
	var q, H, I, r, J, K, d, f, s, L, g, N, h, t, u, v int32
	var w, x, O, P, Q, R, S, y, T, e int32
	var U int64
	_ = U
	z = m.G0
	c = z - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn17895(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j < 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn18403(m, j, 0)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto c
	}
	q = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	U = Fn18404(m, H, 0, q)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 16
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	K = m.G0
	d = K - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + r
	m.StepsLeft = b - 1
	f = Fn18412(m, I, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = L
e:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if g == N {
		e = q
		goto b
	}
	h = -1
	if g == h {
		goto f
	}
	y = 0
	m.StepsLeft = b - 1
	Fn18325(m, y, 2, 8723320, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	l = *(*int32)(unsafe.Add(a, _consts[154]))
	if l == 0 {
		goto g
	}
	o = l
h:
	if uint32(k) <= 76 {
		goto i
	}
	p = 0
j:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[155]))))
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	E = Fn18481(m, C+12303128, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8912396, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = i
	goto b
g:
	n = 30490640
	*(*int32)(unsafe.Add(a, _consts[154])) = n
	o = n
	goto h
i:
	p = k
	goto j
d:
	if f == 76 {
		goto k
	}
	s = f
l:
	*(*int32)(unsafe.Add(a, _consts[36])) = s
	g = -1
	goto e
k:
	s = 8
	goto l
f:
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	u = *(*int32)(unsafe.Add(a, _consts[154]))
	if u == 0 {
		goto m
	}
	w = u
n:
	if uint32(t) <= 76 {
		goto o
	}
	x = 0
p:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[155]))))
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	Q = Fn18481(m, O+12303128, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8912222, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = h
	goto b
m:
	v = 30490640
	*(*int32)(unsafe.Add(a, _consts[154])) = v
	w = v
	goto n
o:
	x = t
	goto p
}
func Fn17908(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn710(m, k, 8799523, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	if o != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[171]))
	if e == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if r == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, _consts[173]))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13711588, t, c+12, u)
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
	Fn4505(m, d, 8638281, d)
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
	Fn4505(m, f, 8532982, f)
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
	Fn18325(m, g, 2, 8585281, g)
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
func Fn18002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, _consts[174])))
	if k&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8587671, f)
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
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	if n == 2 {
		goto e
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[175])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437429)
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
	Fn17936(m, 2, 8638456)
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
	r = Fn18585(m, l1+16)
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
	Fn18325(m, 0, 2, 8491429, d)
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
	Fn18325(m, 8567951, 8192, 8731676, 0)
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
func Fn18050(m *base.Module, l0 int32) {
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
	Fn6223(m, l0)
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
	Fn4682(m, l0+32)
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
	Fn4966(m, c)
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
	Fn18598(m, c)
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
	Fn4966(m, d)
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
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	m.StepsLeft = b - 1
	Fn4682(m, l0+48)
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
	Fn5581(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto m
}
func Fn18100(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn690(m, e, j)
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
	Fn673(m, s, v, 0, t, u)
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
	Fn18090(m, l1, l, g, 0)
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
	Fn672(m, i, 2)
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
	C = Fn697(m, f, c+12, o)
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
func Fn18193(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn710(m, l, 8605104, c)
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
	Fn4505(m, i, 8771273, i)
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
	Fn680(m, 1, 8390065, 0)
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
func Fn18245(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn5327(m, E, 8952340)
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
	q = Fn5327(m, G, l1)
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
	r = Fn5327(m, I, 8852194)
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
	s = Fn5296(m, K, 1, l0+28)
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
	n = Fn5296(m, C, l, l0+28)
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
func Fn18326(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn710(m, j, 8605104, d)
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
	e = Fn4701(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4991(m)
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
	A = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	r = int32(*(*uint16)(unsafe.Add(a, _consts[178])))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn320(m, c, e, 16)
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
	Fn4966(m, c)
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
	Fn4966(m, e)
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
func Fn18464(m *base.Module, l0 int32) int32 {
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
func Fn18663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn673(m, p, o, r, s, q)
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
	W = Fn719(m, l1, G)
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
	Fn672(m, u, u)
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
	Fn1138(m, Q)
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
	aa = Fn980(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y-8))) = aa
	goto m
}
func Fn18724(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = 11354016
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
		Fn14956(m, l1, F)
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
			Fn14956(m, l1, o+g)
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
		Fn14956(m, l1, K)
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
			Fn14956(m, l1, s+h)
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
func Fn18740(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn690(m, e, j)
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
	Fn673(m, s, v, 0, u, t)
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
	w = Fn15492(m, d, 2)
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
	Fn672(m, i, 2)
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
	o = Fn690(m, g, n)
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
	x = Fn15528(m, l2, f+16, H, w)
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
func Fn18770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	l = int32(*(*uint8)(unsafe.Add(b, _consts[174])))
	if l&1 == 0 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn4505(m, g, 8587671, g)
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
	o = *(*int32)(unsafe.Add(b, _consts[170]))
	if o == 2 {
		goto f
	}
	if l1 == 8 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[175])))
	if q&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437429)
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
	Fn17936(m, 2, 8638456)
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
	e = Fn18569(m, l0+16, c+12, 10)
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
	Fn18325(m, j, 2, l3, j)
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
	Fn18325(m, 8567951, 8192, l6, 0)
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
func Fn18794(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[4]))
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
	Fn673(m, n, p, 0, l, o)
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
	Fn3085(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	F = Fn3164(m, c, 14, q, q)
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
	J = Fn3164(m, c, 14, t, 0)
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
	Fn3088(m, c)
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
	Fn672(m, f, f)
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
	y = *(*int32)(unsafe.Add(b, _consts[26]))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[28]))
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8701848, 0)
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
	Fn3088(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn18325(m, r, 2, 8943787, r)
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
func Fn18806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3757(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = 13689280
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
	Fn4681(m, z)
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
