package p35

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p34"
	"unsafe"
)

func Fn105(m *base.Module, l0 int32) {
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
	if k&4 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3232(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5095(m, c+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3458(m, c)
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
	i = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, i, p, q, j, r, s, k, d, g, t, e, l, u, f int32
	var h, v, n, w, x, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if o&2 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if i == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(p+i)))
	j = q
b:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s & 1073741823
	k = 0
	d = k
	g = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t <= g {
		goto d
	}
	e = l0 + d
	l = e + 44
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u&4 == 0 {
		goto e
	}
	f = r + d
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f+4)))
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = n
	*(*int32)(unsafe.Add(a, uint32(e+36))) = v
	*(*int32)(unsafe.Add(a, uint32(e+32))) = h
	if n&65280 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
f:
	x = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
e:
	d = d + 16
	g = g + 1
	goto c
a:
	j = c + 28
	goto b
d:
	m.StepsLeft = b - 1
	Fn111(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return l0
	}
	m.StepsLeft = b
	return 0
}
func Fn196(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, f, B, C, o, d, c, D, E, F, G, H, h, I, i, J int32
	var j, K, k, e, p, q, r, s, l, t, u, v, n, w, x, L int32
	var g, y, N, O, P, Q, z, R, S, T, U, V int32
	_, _, _, _, _ = F, O, Q, S, U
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
	D = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	if D != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	E = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 8534731, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
h:
	Q = 0
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	if R != 1 {
		goto i
	}
	m.StepsLeft = a - 1
	S = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 8534797, 15)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	goto c
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o == 0 {
		goto h
	}
	d = o
	goto f
g:
	if c&3 == 0 {
		e = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H != 0 {
		goto j
	}
	y = c - c
k:
	N = *(*int32)(unsafe.Add(b, _consts[1]))
	m.StepsLeft = a - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, y)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	y = g - c
	goto k
a:
	p = e + -5
	q = e + -4
l:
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
		goto l
	}
	v = s
	n = l
m:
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
		goto m
	}
	g = x
	goto b
j:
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
	goto a
i:
	m.StepsLeft = a - 1
	U = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 8478573, 8)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 != 4 {
		goto d
	}
	d = 0
	if c == 78 {
		goto e
	}
	if c == 84 {
		goto b
	}
	if c == 116 {
		goto b
	}
	if c != 110 {
		b = d
		goto a
	}
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f|32 != 117 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g|32 != 108 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h|32 != 108 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	return i
a:
	return b
d:
	e = 0
	if c|32 != 102 {
		b = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 97 {
		b = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		b = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 115 {
		b = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r|32 != 101 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	b = s
	goto a
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j|32 != 114 {
		b = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k|32 != 117 {
		b = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l|32 != 101 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	return n
c:
	if c != 84 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn278(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, p, E, q, F, i, j, G, r, s, H, I, t, u, v int32
	var w, J, K, x, y, e, L, z, A, B, N, c, f, g, h, k int32
	var l, O, P, Q, R, S, T, n, o, C, U int32
	D = m.G0
	d = D - 16
	m.G0 = d
	p = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == p {
		goto e
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	t = i
	u = i
	v = p
	w = i
f:
	m.StepsLeft = b - 1
	Fn3421(m, v, t, 0, u, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	e = Fn5415(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 16
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c = B + A
	f = N
	g = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + A + g
	if f == 0 {
		goto i
	}
	k = f + -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 43 {
		goto j
	}
	O = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(O)
	n = c
	o = k
d:
	C = 1
	c = n + C
	f = o
	g = g + C
	goto h
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = K
	goto c
e:
	j = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	x = r
	goto c
a:
	m.StepsLeft = b
	return
l:
	s = 1
	m.StepsLeft = b - 1
	H = Fn3453(m, j, d+12, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	t = s
	u = 4
	v = 9
	w = j
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	goto g
i:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(U)
	goto m
j:
	if uint32(k) < 2 {
		goto b
	}
	if l != 37 {
		goto b
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	Q = Fn7085(m, P)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto b
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	S = Fn7085(m, R)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		m.StepsLeft = b - 1
		T = Fn280(m, c+1)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
		n = c + 2
		o = f + -3
		goto d
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(l)
	n = c
	o = k
	goto d
}
func Fn286(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, k, E, l, F, h, i, G, n, o, H, I, p, q, r int32
	var s, J, K, t, u, e, L, v, w, x, N, c, f, g, j, y int32
	var z, O, P, Q, R, S, A, B, C, T int32
	D = m.G0
	d = D - 16
	m.G0 = d
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == k {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	p = h
	q = h
	r = k
	s = h
e:
	m.StepsLeft = b - 1
	Fn3421(m, r, p, 0, q, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	e = Fn5415(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = 16
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = x + w
	f = N
	g = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = e + w + g
	if f == 0 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = f + -1
	if uint32(z) < 2 {
		goto b
	}
	if y&255 != 37 {
		goto b
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	P = Fn7085(m, O)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	R = Fn7085(m, Q)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	S = Fn280(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
	A = c + 2
	B = f + -3
i:
	C = 1
	c = A + C
	f = B
	g = g + C
	goto g
j:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = K
	goto c
d:
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	t = n
	goto c
a:
	m.StepsLeft = b
	return
k:
	o = 1
	m.StepsLeft = b - 1
	H = Fn3453(m, i, d+12, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	p = o
	q = 4
	r = 9
	s = i
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	goto f
h:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(T)
	goto l
b:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(y)
	A = c
	B = z
	goto i
}
func Fn307(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, s, c, t, d, h, i, u, j, k, l, v int32
	var n, w, x, y, e, z, A, B, o, C int32
	_ = A
	p = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn5094(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 775
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	if d == 0 {
		e = c
		goto c
	}
	h = 69
	m.StepsLeft = b - 1
	i = Fn7212(m, d, h)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == h {
		goto d
	}
	j = 0
e:
	if j != 0 {
		goto f
	}
	k = 101
	m.StepsLeft = b - 1
	l = Fn7212(m, d, k)
	a = m.M
	b = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == k {
		goto g
	}
	n = 0
h:
	if n == 0 {
		e = c
		goto c
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, 11257296)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	e = y
c:
	m.StepsLeft = b - 1
	Fn310(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn5226(m, 11252608, l0, 11257296)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[9]))
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	j = i
	goto e
g:
	n = l
	goto h
}
func Fn328(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, f, g, p, d, q, r, h, s, i, t, c, j int32
	var u, k, v int32
	_ = n
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch l + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
j:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn7156(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
k:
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
func Fn372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, h, o, p, q, r, f, i, j, k, g, e, s, t int32
	var u, v, w, x, d, y, z, A int32
	_, _ = o, s
	l = m.G0
	c = l - 32
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if n&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if h == 0 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	f = r
	i = h + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = i + -1
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == q {
		goto b
	}
	if k != p {
		f = f + 4
		i = j
		goto d
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g&2 == 0 {
		goto e
	}
	e = 8406510
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = 16
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(c+d))) = z + d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + d
	m.StepsLeft = b - 1
	Fn5345(m, d, 8430444, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if g&1 != 0 {
		e = 8495796
		goto a
	}
	if g&268435456 != 0 {
		e = 8461127
		goto a
	}
	e = 8416206
	goto a
f:
	m.StepsLeft = b
	return 0
}
func Fn375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, q, r, i, j, f, g, k, s, t, l, u, v int32
	var h, w, x, y, z, n, A, B, C, D, e int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if q == 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if i != 0 {
		goto e
	}
	l = 0
f:
	if l == 0 {
		e = -1
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	if u != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = 61
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = 62
h:
	h = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w&64 != 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if x == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if y != 0 {
		e = h
		goto a
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z + n
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8558155, c+n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	if B == 0 {
		e = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 16
	m.StepsLeft = b - 1
	Fn3407(m, 8488844, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
e:
	j = i + 1
	f = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = j + -1
	k = 0
	if g == k {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+284))
	t = *(*int32)(unsafe.Add(a, uint32(s+f)))
	if t != r {
		j = g
		f = f + 4
		goto j
	}
k:
	l = base.B2i32(g != k)
	goto f
c:
	m.StepsLeft = b
	return 0
}
func Fn405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, d, p, q, r, h, s, i, j, t, u, e, v, w int32
	var f, g, x, c, y, z, A, B, C, k, D, E, F, G int32
	_ = F
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)+12))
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if r&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if h == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(s+h)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		e = j
		goto d
	}
g:
	m.StepsLeft = b - 1
	t = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = w
	g = v * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if x == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if y&64 == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z != 11 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	B = Fn4814(m, c, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	F = Fn5241(m, E, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	f = f + 24
	g = g + -24
	goto h
a:
	m.StepsLeft = b
	return
c:
	e = d + 128
	goto d
}
func Fn410(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, i, j, k, l, n, e, g, d, o, p, q, r, s int32
	var t, u int64
	_, _ = l, r
	f = 0
	h = m.G0
	b = h - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i | 8192
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+192))
	t = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	m.StepsLeft = c - 1
	l = Fn3541(m, l0, k, b+48, 129, f, b+16)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if e == 0 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	switch e + -13 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		d = 12
		goto a
	}
	d = int32(1) << (uint(e) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	m.StepsLeft = c - 1
	r = Fn3541(m, l0, q, b+32, 129, o, b+8)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	m.G0 = b + 64
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
e:
	d = 1022
	goto a
d:
	d = 2097152
	goto a
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, j, ae, k, af, A, l, ag, q, d, B, C, D, E int32
	var r, F, G, H, s, I, J, ah, f, g, ai, K, aj, ak, L, al int32
	var am, n, an, o, ao, N, p, ap, t, e, O, P, Q, R, u, S int32
	var T, U, v, V, W, aq, h, i, w, X, x, ar, y, as, Y, at int32
	var Z, z, aa, ab, au, av int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l0&3 == 0 {
		d = l0
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad != 0 {
		goto f
	}
	g = l0 - l0
g:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	if g == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	base.MemoryCopy(m, K+aj+16, l0, g)
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = g
	L = 0
	m.StepsLeft = b - 1
	Fn451(m, c+8, l1, L, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	if l2&3 == 0 {
		e = l2
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am != 0 {
		goto i
	}
	i = l2 - l2
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		y = i
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = X + i
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(x) < uint32(ar) {
		Z = w
		z = x
		aa = X
		goto l
	}
	y = x
k:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, y)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = Y
	z = y
	aa = at
l:
	if i == 0 {
		goto m
	}
	base.MemoryCopy(m, Z+aa+16, l2, i)
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+z)+16)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = z
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return av
c:
	g = f - l0
	goto g
a:
	B = d + -5
	C = d + -4
n:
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
		goto n
	}
	H = E
	s = r
o:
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
		goto o
	}
	f = J
	goto c
f:
	j = l0 + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		f = j
		goto c
	}
	k = l0 + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af == 0 {
		f = k
		goto c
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
		goto c
	}
	q = l0 + 4
	if q&3 != 0 {
		f = q
		goto c
	}
	d = q
	goto a
e:
	m.StepsLeft = b
	return 0
d:
	i = h - l2
	goto j
b:
	O = e + -5
	P = e + -4
p:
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
		goto p
	}
	U = R
	v = u
q:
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
		goto q
	}
	h = W
	goto d
i:
	n = l2 + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if an == 0 {
		h = n
		goto d
	}
	o = l2 + 2
	if o&3 == 0 {
		e = o
		goto b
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
		goto b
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
	goto b
}
func Fn469(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, g, r, h, s, i, t, u, p, j, v, w, k, x int32
	var l, y, z, n, A, e, B, C, o, f, D int32
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) <= uint32(d) {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16+d))))
	if g == 92 {
		goto g
	}
	if g != 39 {
		goto h
	}
g:
	if c != 0 {
		goto i
	}
	i = 1
j:
	m.StepsLeft = b - 1
	Fn5447(m, l0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = u
	j = i
k:
	v = 92
	*(*uint8)(unsafe.Add(a, uint32(p+j+15))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) <= uint32(l) {
		e = l
		goto a
	}
	o = k
	f = l
d:
	*(*uint8)(unsafe.Add(a, uint32(o+f+15))) = uint8(g)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	d = d + 1
	goto e
a:
	m.StepsLeft = b - 1
	Fn5447(m, l0, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = C
	f = e
	goto d
c:
	e = 1
	goto a
f:
	m.StepsLeft = b
	return
h:
	if c == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(A) {
		o = c
		f = n
		goto d
	}
	e = n
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		p = c
		j = h
		goto k
	}
	i = h
	goto j
b:
	m.StepsLeft = b
	return
}
func Fn476(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, n, o, i, p, j, f, d, k, e, g, q, r, s int32
	var t, u, v int32
	_ = n
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[19]))
	if h != 0 {
		goto c
	}
	j = l0
	f = l0 + l1
d:
	d = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(d) {
		goto e
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if k != 32 {
		goto f
	}
	e = d + 1
	g = f + -1 - d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn475(m, 32)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 0 {
		goto h
	}
	d = e
	goto a
c:
	m.StepsLeft = a - 1
	n = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+12, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(c)+12))
		p = *(*int32)(unsafe.Add(b, uint32(c)+8))
		j = i
		f = i + p
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(b, _consts[19]))
	if t == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5416(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn475(m, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = d + 1
	goto a
h:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r != 32 {
		d = e
		goto a
	}
	e = e + 1
	g = g + -1
	goto g
}
func Fn484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, i, j, k, l, f, n, o, d, p, g, h int32
	_ = k
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	if uint32((e+-97)&255) < 26 {
		goto b
	}
	if e&255 == 95 {
		goto b
	}
	if 25 < uint32((e+-65)&255) {
		goto d
	}
b:
	c = c + 1
	goto c
d:
	if c != 0 {
		goto e
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[20]))
	m.StepsLeft = a - 1
	k = Fn3385(m, j, 8442716, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	f = *(*int32)(unsafe.Add(b, _consts[21]))
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, 262, 0, l1, c, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	d = Fn5415(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if c == g {
		goto g
	}
	base.MemoryCopy(m, d+16, l1, c)
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(h)
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
}
func Fn509(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, d, e, u, f, j, k, g, l, v, w int32
	var x, y, z, h, n, o, i int32
	var A, B int64
	m.StepsLeft = b - 1
	c = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	s = Fn5426(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if e <= d {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[25]))
	o = d
	i = u
c:
	*(*int32)(unsafe.Add(a, _consts[25])) = i + 4
	*(*int32)(unsafe.Add(a, _consts[23])) = o + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	f = e + 64
	j = d + 1
	if j < f {
		goto d
	}
	k = j
e:
	g = f + (k+(e^-1))&-64
	*(*int32)(unsafe.Add(a, _consts[24])) = g
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if v != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn5422(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
g:
	*(*int32)(unsafe.Add(a, _consts[26])) = h
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	o = n
	i = h + n<<2
	goto c
d:
	k = f
	goto e
f:
	m.StepsLeft = b - 1
	y = Fn5421(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto g
}
func Fn615(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var w, x, y, l, z, n, A, o, p, q, c int64
	var r, Z, B, C, D, d, E, F, e, s, G, H, I, aa, J, f int32
	var ab, K, g, L, N, h, t, O, P, Q, ac, R, i, ad, S, j int32
	var T, U, k, u, V, W, X, ae, Y, af, v int32
	w = 4294967296
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	switch Z + -43 {
	case 0:
		x = w
		goto b
	default:
		y = w
		C = r
	case 2:
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = D + d
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if F == 48 {
		goto g
	}
	e = d
	s = 0
	G = F
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = (G + -48) & 255
	if 9 < uint32(H) {
		goto i
	}
	I = D + 1 + e
	*(*int32)(unsafe.Add(b, uint32(l0))) = I
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	e = e + 1
	s = s*10 + H
	G = aa
	goto h
b:
	B = r + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = B
	y = x
	C = B
	goto e
d:
	x = -4294967296
	goto b
a:
	m.StepsLeft = a
	return c
j:
	if l == -9999999 {
		c = -9999999
		goto a
	}
	z = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ab == 58 {
		goto k
	}
	p = z
	v = f
	q = 0
c:
	if C == v {
		c = -9999999
		goto a
	}
	c = y * (q + l*4294963696 - p) >> 32
	goto a
g:
	J = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = E + J
	d = d + J
	goto f
i:
	if e != 0 {
		goto l
	}
	l = -9999999
m:
	goto j
l:
	l = base.I64_extend_i32_s(s)
	goto m
k:
	K = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = K
	g = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K + g
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if N == 48 {
		goto o
	}
	h = g
	t = 0
	O = N
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = (O + -48) & 255
	if 9 < uint32(P) {
		goto q
	}
	Q = f + 2 + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = Q
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	h = h + 1
	t = t*10 + P
	O = ac
	goto p
r:
	if n == -9999999 {
		c = -9999999
		goto a
	}
	A = n * 4294967236
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad != 58 {
		p = z
		v = i
		q = A
		goto c
	}
	S = i + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = S
	j = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = S + j
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if U == 48 {
		goto t
	}
	k = j
	u = 0
	V = U
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = (V + -48) & 255
	if 9 < uint32(W) {
		goto v
	}
	X = i + 2 + k
	*(*int32)(unsafe.Add(b, uint32(l0))) = X
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	k = k + 1
	u = u*10 + W
	V = ae
	goto u
o:
	R = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = L + R
	g = g + R
	goto n
q:
	if h != 0 {
		goto w
	}
	n = -9999999
x:
	goto r
w:
	n = base.I64_extend_i32_s(t)
	goto x
y:
	if o == -9999999 {
		c = -9999999
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = o
	v = af
	q = A
	goto c
t:
	Y = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = T + Y
	j = j + Y
	goto s
v:
	if k != 0 {
		goto z
	}
	o = -9999999
A:
	goto y
z:
	o = base.I64_extend_i32_s(u)
	goto A
}
func Fn620(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var G, H, I, j, e, c, f, aC, aD, aE, g, k, aF, J, aG, K int32
	var aH, aI, aJ, L, l, N, n, o, O, P, Q, R, S, p, T, U int32
	var V, aK, W, X, Y, q, r, aL, Z, d, h, aM, aN, aO, i, s int32
	var aP, aa, aQ, ab, aR, aS, aT, ac, t, ad, u, v, ae, af, ag, ah int32
	var ai, w, aj, ak, al, aU, am, an, ao, x, y, aV, ap, aq, aW, aX int32
	var ar, aY, as, at, au, aZ, av, a0, aw int32
	var z, a1, a2, a3, ax, ay, a4, a5, A, B, az, a6, a7, C, aA, a8 int64
	var a9, D, E, aB, ba, bb, F, bc, bd, be, bf int64
	G = l2 + 8
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = H << 3
	j = G + I
	z = l1 + -1
	a1 = base.I64_div_s(z, int64(4))
	a2 = base.I64_div_s(z, int64(-100))
	a3 = base.I64_div_s(z, int64(400))
	ax = (l1*365+a1+a2+a3)*86400 + -62167132800
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	c = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ay = 0
	if l1&3 == ay {
		goto e
	}
	f = 0
a:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aC + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		B = ay
	}
b:
	az = B
i:
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	C = ax + az + a6 - a7
	d = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aA = 0
	if l1&3 == aA {
		goto j
	}
	h = 0
c:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aM + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		E = aA
	}
d:
	aB = E
n:
	ba = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	bb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	F = ax + aB + ba - bb
	if F <= C {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	*(*int64)(unsafe.Add(a, uint32(j+8))) = F
	aq = l2 + I
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(aW)+44)))
	*(*int64)(unsafe.Add(a, uint32(aq)+56)) = bc
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(aX)+40)))
	*(*int64)(unsafe.Add(a, uint32(aq+64))) = bd
	aw = H
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw + 2
	m.StepsLeft = b
	return
o:
	ar = 8
	*(*int64)(unsafe.Add(a, uint32(j+ar))) = C
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = 3
	at = aY << (uint(as) % 32)
	*(*int64)(unsafe.Add(a, uint32(G+at))) = F
	au = l2 + 56
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	be = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+44)))
	*(*int64)(unsafe.Add(a, uint32(au+at+ar))) = be
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(a0)+40)))
	*(*int64)(unsafe.Add(a, uint32(au+av<<(uint(as)%32)))) = bf
	aw = av
	goto p
e:
	a4 = base.I64_rem_s(l1, int64(100))
	if a4 != 0 {
		f = 1
		goto a
	}
	a5 = base.I64_rem_s(l1, int64(400))
	f = base.B2i32(a5 == 0)
	goto a
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = (base.I64_extend_i32_u(f&base.B2i32(59 < Z)) + base.I64_extend_i32_s(Z+-1)) * 86400
	goto b
h:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(g < 3)))
	aF = base.I32_div_s(k, int32(400))
	J = base.I32_rem_s(k, int32(100))
	aG = base.I32_div_s(k, int32(-100))
	K = 1
	aH = base.I32_rem_s(g+9, int32(12))
	aI = base.I32_div_s(base.I32_extend16_s(aH*26+24), int32(10))
	aJ = base.I32_div_s(base.I32_extend8_s(J), int32(4))
	L = 7
	l = base.I32_rem_s(aF+J+aG<<(uint(K)%32)+base.I32_extend16_s(aI+K)+base.I32_extend8_s(aJ), L)
	if l < 0 {
		goto q
	}
	N = l
r:
	n = aE - N
	if n < 0 {
		goto s
	}
	o = n
t:
	O = f*48 + 8643808
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 1
	if Q < P {
		goto u
	}
	R = Q
v:
	S = R
	p = o * 86400
	T = o
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = S + -1
	if U == 0 {
		goto x
	}
	V = T + 7
	aK = *(*int32)(unsafe.Add(a, uint32(O+g<<2+-4)))
	if V < aK {
		S = U
		p = p + 604800
		T = V
		goto w
	}
x:
	W = g + -1
	X = 0
	if X < W {
		goto y
	}
	Y = X
z:
	q = Y
	A = base.I64_extend_i32_s(p)
	r = O
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		B = A
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	q = q + -1
	A = A + base.I64_extend_i32_s(aL*86400)
	r = r + 4
	goto A
g:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = base.I64_extend_i32_s(aD * 86400)
	goto i
q:
	N = l + L
	goto r
s:
	o = n + 7
	goto t
u:
	R = P
	goto v
y:
	Y = W
	goto z
j:
	a8 = base.I64_rem_s(l1, int64(100))
	if a8 != 0 {
		h = 1
		goto c
	}
	a9 = base.I64_rem_s(l1, int64(400))
	h = base.B2i32(a9 == 0)
	goto c
k:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = (base.I64_extend_i32_u(h&base.B2i32(59 < ap)) + base.I64_extend_i32_s(ap+-1)) * 86400
	goto d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(i < 3)))
	aP = base.I32_div_s(s, int32(400))
	aa = base.I32_rem_s(s, int32(100))
	aQ = base.I32_div_s(s, int32(-100))
	ab = 1
	aR = base.I32_rem_s(i+9, int32(12))
	aS = base.I32_div_s(base.I32_extend16_s(aR*26+24), int32(10))
	aT = base.I32_div_s(base.I32_extend8_s(aa), int32(4))
	ac = 7
	t = base.I32_rem_s(aP+aa+aQ<<(uint(ab)%32)+base.I32_extend16_s(aS+ab)+base.I32_extend8_s(aT), ac)
	if t < 0 {
		goto B
	}
	ad = t
C:
	u = aO - ad
	if u < 0 {
		goto D
	}
	v = u
E:
	ae = h*48 + 8643808
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = 1
	if ag < af {
		goto F
	}
	ah = ag
G:
	ai = ah
	w = v * 86400
	aj = v
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = ai + -1
	if ak == 0 {
		goto I
	}
	al = aj + 7
	aU = *(*int32)(unsafe.Add(a, uint32(ae+i<<2+-4)))
	if al < aU {
		ai = ak
		w = w + 604800
		aj = al
		goto H
	}
I:
	am = i + -1
	an = 0
	if an < am {
		goto J
	}
	ao = an
K:
	x = ao
	D = base.I64_extend_i32_s(w)
	y = ae
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		E = D
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	x = x + -1
	D = D + base.I64_extend_i32_s(aV*86400)
	y = y + 4
	goto L
l:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = base.I64_extend_i32_s(aN * 86400)
	goto n
B:
	ad = t + ac
	goto C
D:
	v = u + 7
	goto E
F:
	ah = af
	goto G
J:
	ao = am
	goto K
}
func Fn631(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, e, o, f, p, g, q, h, r, i, s, j, t int32
	var k, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if i == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if k == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn612(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn5416(m, l0)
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
}
func Fn634(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, h, d, I, e, g, J, K, L, N, q, f, i, k, O, r int32
	var s, P, Q, R, S, T, U, V, W, X, t, c, Y, Z, aa, ab int32
	var ac, u, l, v, w, n, x, y, o, z, A, B, ad, j, C, ae int32
	var af int32
	var D, ag, ah, E, p, ai, aj, F, G, ak int64
	_ = O
	H = m.G0
	h = H - 16
	m.G0 = h
	m.StepsLeft = b - 1
	d = Fn651(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	e = h + 8
	D = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if D == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if g != 0 {
		goto f
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if J == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = int64(-9223372036854775807 - 1)
	m.StepsLeft = b - 1
	K = Fn622(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	c = K
a:
	if c == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	l = Y + Z
	v = aa
	w = ab
	F = aj
i:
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
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + -1
	if A < 1 {
		j = n
		goto b
	}
	B = o + -16
	ak = *(*int64)(unsafe.Add(a, uint32(o+-24)))
	if l0 <= ak {
		o = B
		z = A
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0 - ad
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if l != 0 {
		goto k
	}
	C = 8521336
l:
	m.StepsLeft = b - 1
	ae = Fn5425(m, C)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
		m.G0 = h + 16
		m.StepsLeft = b
		return d
	}
d:
	m.StepsLeft = b
	return 0
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	u = 0
	l = ac
	v = u
	w = u
	F = 0
	goto i
c:
	c = t
	goto a
f:
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	if ah <= l0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = int64(-9223372036854775807 - 1)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = N
	goto a
g:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if ag != 1 {
		t = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = int64(-9223372036854775807 - 1)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = L
	goto a
m:
	q = base.I32_wrap_i64(D) + -1
	E = *(*int64)(unsafe.Add(a, uint32(g+q<<3)))
	if E <= l0 {
		goto n
	}
	f = 0
	i = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-f) < 2 {
		goto p
	}
	k = int32(uint32(i+f) >> 1)
	p = *(*int64)(unsafe.Add(a, uint32(g+k<<3)))
	O = base.B2i32(l0 < p)
	if l0 < p {
		goto q
	}
	r = i
r:
	if l0 < p {
		goto s
	}
	s = k
t:
	f = s
	i = r
	goto o
p:
	ai = *(*int64)(unsafe.Add(a, uint32(g+f<<3)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
	V = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+f))))
	t = V + X*20
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if P == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn622(m, l1, l0, e)
	a = m.M
	b = m.StepsLeft
	c = Q
	goto a
q:
	r = k
	goto r
s:
	s = f
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	R = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S+T+-1))))
	c = R + U*20
	goto a
k:
	C = l
	goto l
}
func Fn683(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, c, w, h, i, x, d, y, j, k, l, n, o, z int32
	var p, q, A, r, s, t, e, f, B, C int32
	_ = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return
f:
	if l1 != 1 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if v == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if w == 0 {
		goto d
	}
	h = c + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	if x == 0 {
		p = h
		q = i
		goto e
	}
	e = h
	f = i
a:
	m.StepsLeft = b - 1
	B = Fn2725(m, e, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[28]))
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
e:
	m.StepsLeft = b - 1
	Fn6844(m, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto k
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if y != 0 {
		goto l
	}
k:
	j = *(*int32)(unsafe.Add(a, _consts[28]))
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
l:
	n = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, _consts[28]))
	if z != 0 {
		e = n
		f = o
		goto a
	}
	p = n
	q = o
	goto e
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
func Fn796(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, g, q, d, r, A, e, B, s, f, h, i, j, t, k int32
	var l, n, C, D, u, v, w, o, E, F, x int32
	var p, G, y int64
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = z
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch g + -45 {
	case 0, 2:
		goto a
	case 1:
		goto e
	default:
	}
	if g == 9 {
		goto a
	}
	if g == 32 {
		goto a
	}
e:
	q = g
	d = 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 25 < uint32((q&223+-65)&255) {
		goto g
	}
	r = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	A = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	q = A
	d = d + 1
	goto f
a:
	x = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	c = x
	goto d
g:
	m.StepsLeft = a - 1
	e = Fn5424(m, 1, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	s = d + -1
	if s == 0 {
		goto h
	}
	base.MemoryCopy(m, e, c, s)
h:
	f = 9182528
	p = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	if h == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	i = Fn7221(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn7221(m, h)
	b = m.M
	a = m.StepsLeft
	if e != h {
		goto k
	}
	o = 0
c:
	if o != 0 {
		y = p
		goto l
	}
	E = *(*int32)(unsafe.Add(b, uint32(f+4)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	G = int64(*(*int32)(unsafe.Add(b, uint32(f+8))))
	y = G
l:
	f = f + 12
	p = y
	goto i
b:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = a
	return p
k:
	if uint32(i) < uint32(j) {
		goto m
	}
	t = j
n:
	k = e
	l = h
	n = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	u = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[29]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[29]))))
	if v == w {
		k = k + u
		l = l + u
		n = n + -1
		goto o
	}
	o = v - w
	goto c
m:
	t = i
	goto n
p:
	o = i - j
	goto c
}
func Fn834(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, i, e, o, p, q, r, s, t, j, u, v, f, w, g int32
	var d, x, k, y, z, A, B, h, l, C, D, E int32
	n = m.G0
	c = n - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	if i != 0 {
		e = i
		goto d
	}
	e = 9004296
d:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8507718
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8401080
	m.StepsLeft = b - 1
	Fn754(m, 2, c+64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8552901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8455429
	m.StepsLeft = b - 1
	Fn754(m, 2, c+48)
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
	Fn754(m, 2, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8482071
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	if t != 0 {
		goto e
	}
	j = 8466028
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn754(m, 2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	if f == v {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 0 {
		h = f
		goto c
	}
g:
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if g != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn693(m, 8485008, 14)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 6 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn625(m, k+16, e)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A + 16
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8485022
	m.StepsLeft = b - 1
	Fn754(m, 2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn682(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.G0 = c + 80
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	j = 8465958
	goto f
c:
	l = h
	goto i
b:
	h = 8533576
	goto c
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 0 {
		h = g
		goto c
	}
	goto b
	goto b
}
func Fn850(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, L, d, N, O, P, Q, R, S, T, U, V, v int32
	var w, W, X, Y, Z, x, y, z, A, n, e, B, o, p, q, f int32
	var C, g, h, D, aa, E, ab, F, r, i, G, s, t, u, j, H int32
	var k, l int32
	var ac, ad int64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I != 8 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 8 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if L == O {
		goto e
	}
c:
	m.StepsLeft = b - 1
	P = Fn3167(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+-24))))
	if R != 1 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+-24))))
	if S != 0 {
		goto g
	}
f:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Fn5351(m, U, 8414983, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = b
		return 1
	}
d:
	m.StepsLeft = b
	return 0
g:
	v = -20
	w = *(*int32)(unsafe.Add(a, uint32(c+v)))
	W = *(*int32)(unsafe.Add(a, uint32(d+v)))
	if w == W {
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn5351(m, Y, 8414924, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
h:
	switch w + -1 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	x = -16
	ac = *(*int64)(unsafe.Add(a, uint32(c+x)))
	ad = *(*int64)(unsafe.Add(a, uint32(d+x)))
	m.StepsLeft = b
	return base.B2i32(ac != ad)
j:
	D = -16
	aa = *(*int32)(unsafe.Add(a, uint32(c+D)))
	E = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+D)))
	F = *(*int32)(unsafe.Add(a, uint32(ab)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if i == 0 {
		k = r
		l = i
		goto a
	}
	if i != r&255 {
		k = r
		l = i
		goto a
	}
	G = 1
	s = E + G
	t = F + G
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if j == 0 {
		k = u
		l = j
		goto a
	}
	H = 1
	if j == u&255 {
		s = s + H
		t = t + H
		goto k
	}
	k = u
	l = j
a:
	m.StepsLeft = b
	return base.B2i32(l-k&255 != 0)
i:
	y = -8
	z = *(*int32)(unsafe.Add(a, uint32(c+y)))
	A = *(*int32)(unsafe.Add(a, uint32(d+y)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if e == 0 {
		g = n
		h = e
		goto b
	}
	if e != n&255 {
		g = n
		h = e
		goto b
	}
	B = 1
	o = z + B
	p = A + B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if f == 0 {
		g = q
		h = f
		goto b
	}
	C = 1
	if f == q&255 {
		o = o + C
		p = p + C
		goto l
	}
	g = q
	h = f
b:
	m.StepsLeft = b
	return base.B2i32(h-g&255 != 0)
}
func Fn930(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, g, s, h, t, d, e, u, i, j, v, w, k, l, n int32
	var o, x, y, f, z, p, q, A, B, C, D int32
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
	p = *(*int32)(unsafe.Add(b, _consts[30]))
	if p != 0 {
		q = p
		goto f
	}
	q = 9004296
f:
	m.StepsLeft = a - 1
	A = Fn786(m, f+16, z, c+8, q, 178)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn931(m, l1, A, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
g:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = y
	goto b
c:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 6 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	f = i
	goto b
a:
	m.StepsLeft = a
	return
h:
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
		goto g
	}
	k = j
	l = 4
	n = 9
	o = e
	goto d
}
func Fn936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, h, w, i, x, d, e, y, j, k, z, A, l, n, o int32
	var p, B, q, r, C, D, E, f, F, G, s, t, H, I, u, J int32
	var K, g, L int32
	v = m.G0
	c = v - 16
	m.G0 = c
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == h {
		goto d
	}
	i = 1
	m.StepsLeft = b - 1
	Fn3420(m, i, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	l = d
	n = h
	o = d
	p = d
e:
	m.StepsLeft = b - 1
	Fn3421(m, n, o, 0, l, p)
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
c:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	f = c + 4
	if f == D {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
f:
	*(*int32)(unsafe.Add(a, _consts[38])) = E
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	s = 16
	t = l0 + s
	m.StepsLeft = b - 1
	H = Fn935(m, t, r+s, C)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = c + 4
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, _consts[37])) = J
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, _consts[38])) = K
	if H == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
d:
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto g
	}
	q = e
	goto c
a:
	m.StepsLeft = b
	return
g:
	j = c + 12
	k = 1
	m.StepsLeft = b - 1
	z = Fn3453(m, e, j, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		q = j
		goto c
	}
	l = 4
	n = 9
	o = k
	p = e
	goto e
}
func Fn940(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, d, s, E, t, F, e, f, G, c, H, I, g, J, u, v int32
	var j, k, w, x, K, L, y, h, z, i, A, N, l, B, O, n int32
	var o, p, q, r, P, Q, C, R, S int32
	D = m.G0
	d = D - 16
	m.G0 = d
	s = 1
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E == s {
		goto e
	}
	t = 1
	m.StepsLeft = a - 1
	Fn3420(m, t, t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	n = e
	o = e
	p = s
	q = e
	r = e
d:
	m.StepsLeft = a - 1
	Fn3421(m, p, o, q, n, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	C = Fn842(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = C
	m.StepsLeft = a - 1
	Fn939(m, d, f)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
	goto f
e:
	f = l0 + 48
	G = 0
	c = *(*int32)(unsafe.Add(b, _consts[39]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H != 8 {
		l = c
		goto g
	}
	if c == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)))
	g = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if g == c {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, uint32(g)+268))
	if u != 0 {
		goto i
	}
	A = 0
j:
	if A != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, _consts[39]))
	l = N
g:
	B = 1
	if l != 0 {
		goto k
	}
	n = 18
	o = B
	p = 9
	q = G
	r = f
	goto d
a:
	m.StepsLeft = a
	return
b:
	A = i
	goto j
h:
	y = g
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(h == c)
	if h == c {
		i = z
		goto b
	}
	if h != 0 {
		y = h
		goto l
	}
	i = z
	goto b
i:
	v = u + 1
	j = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = v + -1
	w = 0
	x = base.B2i32(k != w)
	if k == w {
		i = x
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(g)+284))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		v = k
		j = j + 4
		goto m
	}
	i = x
	goto b
k:
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = 0
	o = B
	p = 3
	q = O + 16
	r = f
	goto d
}
func Fn949(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, d, s, E, t, F, e, f, G, c, H, I, g, J, u, v int32
	var j, k, w, x, K, L, y, h, z, i, A, N, l, B, O, n int32
	var o, p, q, r, P, Q, C, R, S int32
	D = m.G0
	d = D - 16
	m.G0 = d
	s = 1
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E == s {
		goto e
	}
	t = 1
	m.StepsLeft = a - 1
	Fn3420(m, t, t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	n = e
	o = e
	p = s
	q = e
	r = e
d:
	m.StepsLeft = a - 1
	Fn3421(m, p, o, q, n, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	C = Fn842(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = C
	m.StepsLeft = a - 1
	Fn948(m, d, f)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
	goto f
e:
	f = l0 + 48
	G = 0
	c = *(*int32)(unsafe.Add(b, _consts[40]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H != 8 {
		l = c
		goto g
	}
	if c == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)))
	g = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if g == c {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, uint32(g)+268))
	if u != 0 {
		goto i
	}
	A = 0
j:
	if A != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, _consts[40]))
	l = N
g:
	B = 1
	if l != 0 {
		goto k
	}
	n = 18
	o = B
	p = 9
	q = G
	r = f
	goto d
a:
	m.StepsLeft = a
	return
b:
	A = i
	goto j
h:
	y = g
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(h == c)
	if h == c {
		i = z
		goto b
	}
	if h != 0 {
		y = h
		goto l
	}
	i = z
	goto b
i:
	v = u + 1
	j = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = v + -1
	w = 0
	x = base.B2i32(k != w)
	if k == w {
		i = x
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(g)+284))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		v = k
		j = j + 4
		goto m
	}
	i = x
	goto b
k:
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = 0
	o = B
	p = 3
	q = O + 16
	r = f
	goto d
}
func Fn1032(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, c, h, i, j, v, k, e, l, w, x, y, n, o, p int32
	var q, z, A, d, B, r, s, f, t, C, D int32
	_ = C
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h) < 2 {
		goto e
	}
	i = 1
	j = 0
	m.StepsLeft = a - 1
	Fn3420(m, j, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	n = i
	o = k
	p = j
	q = k
f:
	m.StepsLeft = a - 1
	Fn3421(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto h
	}
	t = 4
i:
	m.StepsLeft = a - 1
	C = Fn2794(m, t, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
d:
	s = 0
	f = r
	goto c
b:
	if d != 0 {
		goto j
	}
	r = 0
	goto d
k:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	d = A
	goto b
e:
	if h == 0 {
		r = g
		goto d
	}
	e = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if l == 6 {
		goto k
	}
	if l == 1 {
		d = 0
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn3453(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = y
	goto b
a:
	m.StepsLeft = a
	return
l:
	n = 9
	o = e
	p = 1
	q = 5
	goto f
j:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	s = B
	f = d + 16
	goto c
h:
	t = 2
	goto i
}
func Fn1095(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, c, R, u, S, n, o, T, v, U, V, p, W, w, X, Y int32
	var x, Z, y, z, A, B, C, D, aa int32
	var ab, ac, ad, g, h, i, d, E, F, e, f, q, G, H, I, J float64
	var j, r, K, k, s, L, l float64
	var t, N, O, P int64
	_ = Z
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if R == 2 {
		goto f
	}
	u = 2
	m.StepsLeft = a - 1
	Fn3420(m, u, u)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = 0
	A = 1
	B = n
	C = n
	D = n
g:
	m.StepsLeft = a - 1
	Fn3421(m, A, C, 0, B, D)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	o = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T != 5 {
		goto i
	}
	ab = *(*float64)(unsafe.Add(b, uint32(o)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = ab
j:
	p = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if W == 5 {
		x = p
		goto k
	}
	w = 2
	m.StepsLeft = a - 1
	X = Fn3449(m, p, c, w)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		y = w
		z = p
		goto c
	}
	x = c
k:
	ac = *(*float64)(unsafe.Add(b, uint32(x)))
	ad = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	g = base.F64_abs(ad)
	h = base.F64_abs(ac)
	Z = base.B2i32(uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)))
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto l
	}
	i = h
m:
	t = base.I64_reinterpret_f64(i)
	N = int64(uint64(t) >> 52)
	if N == 2047 {
		L = i
		goto d
	}
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto n
	}
	d = g
o:
	if base.B2i32(t == 0) == 0 {
		goto p
	}
	l = d
b:
	*(*float64)(unsafe.Add(b, uint32(l1))) = l
	goto h
a:
	m.StepsLeft = a
	return
c:
	A = 9
	B = 20
	C = y
	D = z
	goto g
i:
	v = 1
	m.StepsLeft = a - 1
	U = Fn3449(m, o, c+8, v)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		y = v
		z = o
		goto c
	}
	goto j
d:
	l = L
	goto b
l:
	i = g
	goto m
n:
	d = h
	goto o
p:
	O = base.I64_reinterpret_f64(d)
	P = int64(uint64(O) >> 52)
	if P == 2047 {
		l = d
		goto b
	}
	if !(base.I32_wrap_i64(P)-base.I32_wrap_i64(N) < 65) {
		l = base.F64_add(g, h)
		goto b
	}
	if uint64(O) < 6908521828386340864 {
		goto q
	}
	E = float64(1.90109156629516e-211)
	e = base.F64_mul(i, E)
	f = base.F64_mul(d, E)
	q = float64(5.260135901548374e+210)
e:
	G = base.F64_mul(f, f)
	H = base.F64_mul(e, e)
	I = float64(1.34217729e+08)
	J = base.F64_mul(e, I)
	j = base.F64_add(J, base.F64_sub(e, J))
	r = base.F64_sub(e, j)
	K = base.F64_mul(f, I)
	k = base.F64_add(K, base.F64_sub(f, K))
	s = base.F64_sub(f, k)
	L = base.F64_mul(q, base.F64_sqrt(base.F64_add(G, base.F64_add(H, base.F64_add(base.F64_add(base.F64_mul(r, r), base.F64_add(base.F64_mul(base.F64_add(j, j), r), base.F64_sub(base.F64_mul(j, j), H))), base.F64_add(base.F64_mul(s, s), base.F64_add(base.F64_mul(base.F64_add(k, k), s), base.F64_sub(base.F64_mul(k, k), G))))))))
	goto d
q:
	if 2580562586483294207 < uint64(t) {
		e = i
		f = d
		q = float64(1)
		goto e
	}
	F = float64(5.260135901548374e+210)
	e = base.F64_mul(i, F)
	f = base.F64_mul(d, F)
	q = float64(1.90109156629516e-211)
	goto e
}
func Fn1133(m *base.Module, l0 int32, l1 int32) {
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
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	p = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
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
	if base.I64_extend_i32_u(i)<<3 != e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(j+i))) = uint8(u)
	goto b
a:
	m.StepsLeft = b
	return
e:
	w = int64(uint64(v) >> (uint(e&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	f = f + 1
	e = e + 8
	goto d
}
func Fn1136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, c, f, n, o, p, g, q, r, e, s, t, u int32
	var v, h, w, x, y, z, A, B, i, C, D, E, F, G int32
	_, _ = C, F
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c + -8
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(n) < 1073741824 {
		goto e
	}
	m.StepsLeft = b - 1
	o = Fn121(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
c:
	m.StepsLeft = b - 1
	s = Fn5221(m, e)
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
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	x = *(*int32)(unsafe.Add(a, uint32(c+-4)))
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
	if A != 0 {
		goto f
	}
	i = 0
	m.StepsLeft = b - 1
	C = Fn3385(m, i, 8507217, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != 0 {
		e = g
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn3113(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	F = Fn5231(m, E, 8422674, 8, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1139(m *base.Module, l0 int32, l1 int32) {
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
	if uint32(i) <= uint32(d) {
		F = l1 + 28
		if i == 0 {
		} else {
			base.MemoryCopy(m, F+r, p, i)
		}
		m.StepsLeft = a - 1
		Fn1141(m, l1, F)
		b = m.M
		a = m.StepsLeft
		e = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(e+63) < uint32(d) {
				m.StepsLeft = a - 1
				Fn1141(m, l1, p+e)
				b = m.M
				a = m.StepsLeft
				e = e + 64
				continue
			}
			break
			break
		}
		s = e
		G = 0
	} else {
		s = 0
		G = r
	}
	H = d - s
	if H == 0 {
	} else {
		base.MemoryCopy(m, l1+G+28, p+s, H)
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
	if uint32(k) <= uint32(j) {
		K = l1 + 28
		if k == 0 {
		} else {
			base.MemoryCopy(m, K+v, t, k)
		}
		m.StepsLeft = a - 1
		Fn1141(m, l1, K)
		b = m.M
		a = m.StepsLeft
		f = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f+63) < uint32(j) {
				m.StepsLeft = a - 1
				Fn1141(m, l1, t+f)
				b = m.M
				a = m.StepsLeft
				f = f + 64
				continue
			}
			break
			break
		}
		w = f
		L = 0
	} else {
		w = 0
		L = v
	}
	N = j - w
	if N == 0 {
	} else {
		base.MemoryCopy(m, l1+L+28, t+w, N)
	}
	g = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g == 20 {
			break
		}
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
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, c, k, s, l, n, o, t, u, d, p, q, v, w, e int32
	var f, g, h, x, y, i, z int32
	j = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(j)
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k&-2 == 2 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 0
	e = l
	f = j
	g = 1
	h = l
c:
	m.StepsLeft = a - 1
	Fn3421(m, g, f, 0, e, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1245(m, l1, l0+48, n, i&1, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	i = y
	goto b
e:
	n = l0 + 64
	o = 9
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if t == 7 {
		goto h
	}
	e = 6
	f = 2
	g = o
	h = n
	goto c
a:
	m.StepsLeft = a
	return
h:
	if k == 2 {
		i = 0
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch u + -2 {
	case 0:
		goto i
	case 1:
		d = 1
		goto d
	default:
	}
	p = 3
	q = l0 + 80
	m.StepsLeft = a - 1
	v = Fn3443(m, q, c+15, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	e = 2
	f = p
	g = o
	h = q
	goto c
d:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	i = d
	goto b
i:
	d = 0
	goto d
}
func Fn1258(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, k, s, l, t, f, n, u, v, c, o, p, q, w, e int32
	var x, y, z, A, B, C, g, h, i, j, D, E, F, G int32
	var H int64
	_ = F
	r = m.G0
	d = r - 16
	m.G0 = d
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == k {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	g = f
	h = k
	i = f
	j = f
c:
	m.StepsLeft = b - 1
	Fn3421(m, h, j, 0, g, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn1259(m, d+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	m.StepsLeft = b - 1
	F = Fn1257(m, d, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
d:
	n = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 10 {
		c = n
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v + 8
f:
	o = 1
	p = 6
	q = 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 7 {
		g = p
		h = q
		i = c
		j = o
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn5221(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = B + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 7 {
		goto b
	}
	g = p
	h = q
	i = c
	j = o
	goto c
a:
	m.StepsLeft = b
	return
}
func Fn1276(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, j, v, e, k, w, l, n, o, p, x, f, y, z, A int32
	var c, g, B, q, r, s, C, h, t, D, d, E int32
	var F int64
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == i {
		goto c
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	l = e
	n = e
	o = i
	p = e
d:
	m.StepsLeft = b - 1
	Fn3421(m, o, l, 0, n, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = z
	g = A
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if B == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if q&65280 == 0 {
		d = c
		goto b
	}
	if q&255 != 10 {
		h = c
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if C == 0 {
		d = s
		goto b
	}
	h = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	d = h
b:
	F = *(*int64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
g:
	m.StepsLeft = b
	return
c:
	k = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 7 {
		goto e
	}
	l = 1
	n = 6
	o = 9
	p = k
	goto d
a:
	m.StepsLeft = b
	return
h:
	c = c + (y<<1&8 ^ 24)
	g = g + -1
	goto f
}
func Fn1278(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, g, p, d, h, q, i, j, k, l, r, c, e, s, t int32
	var u, v, n, w, x, y int32
	f = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == f {
		goto c
	}
	g = 1
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	i = d
	j = d
	k = f
	l = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, k, j, 0, i, l)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
c:
	h = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 7 {
		goto e
	}
	i = 6
	j = 1
	k = 9
	l = h
	goto d
a:
	m.StepsLeft = b
	return
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s&4 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != e {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != e {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if n&65280 != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	x = Fn5261(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto g
}
func Fn1330(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, j, k, l, n, s, d, o, p, t, e, u, v, q, w int32
	var x, f, g, h, i, y, z, A, B, C int32
	var D int64
	_ = B
	r = m.G0
	c = r - 32
	m.G0 = c
	j = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = j
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	l = -3
	if uint32(l) < uint32(k+l) {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	Fn3420(m, n, 2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	f = d
	g = d
	h = n
	i = d
c:
	m.StepsLeft = a - 1
	Fn3421(m, h, g, 0, f, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1259(m, c+20)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = D
	A = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	B = Fn1329(m, c+8, o, A, l1, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
d:
	o = l0 + 48
	p = 9
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 7 {
		goto f
	}
	f = 6
	g = j
	h = p
	i = o
	goto c
a:
	m.StepsLeft = a
	return
f:
	if k == 1 {
		goto b
	}
	e = l0 + 64
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if u == 4 {
		v = *(*int32)(unsafe.Add(b, uint32(e)))
		*(*int32)(unsafe.Add(b, uint32(c)+28)) = v
		goto b
	}
	q = 2
	m.StepsLeft = a - 1
	w = Fn3446(m, e, c+28, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	f = 0
	g = q
	h = p
	i = e
	goto c
}
func Fn1413(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, g, v, d, e, w, x, h, y, z, f, A, i, j int32
	var B, C, D, k, E, l, F, G, n, o, p, q, r, s, H int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 2 {
		goto c
	}
	g = 2
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	p = 1
	q = d
	r = d
	s = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, p, r, 0, q, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 6 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
g:
	f = l0 + 64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 6 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = i
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 16
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	if F != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 28034768
j:
	m.StepsLeft = b - 1
	G = Fn7213(m, E+l, k+l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto e
a:
	m.StepsLeft = b
	return
b:
	p = 9
	q = 4
	r = n
	s = o
	goto d
f:
	h = 1
	m.StepsLeft = b - 1
	y = Fn3453(m, e, c+12, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = h
		o = e
		goto b
	}
	goto g
h:
	j = 2
	m.StepsLeft = b - 1
	B = Fn3453(m, f, c+8, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		n = j
		o = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = D
	goto i
}
func Fn1438(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, n, o, p, h, i, q, r, s, e, g, t int32
	var u, j, v int32
	k = m.G0
	b = k - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l1
	g = d
b:
	m.StepsLeft = c - 1
	Fn1437(m, l0, g, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != b+16 {
		goto d
	}
	j = e
e:
	m.StepsLeft = c - 1
	Fn5095(m, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+16)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = b + 16
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f&65280 == 0 {
		h = f
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = p
g:
	if h&255 == 6 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		e = b + 16
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	q = Fn3454(m, b+16, b+12, 1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = b + 16
	g = s
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn1468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, f, s, g, t, d, e, u, h, i, v, w, j, k, l int32
	var n, x, y, o, z, p, q, A, B, C int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == f {
		goto c
	}
	g = 1
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	j = d
	k = d
	l = f
	n = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, l, j, 0, k, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch z {
	case 0:
		p = 8504044
		goto f
	case 1:
		goto g
	default:
	}
	p = 8510827
f:
	q = 0
	m.StepsLeft = b - 1
	Fn6840(m, q, 8192, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto e
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = y
	goto b
c:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 6 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	o = h
	goto b
a:
	m.StepsLeft = b
	return
i:
	i = 1
	m.StepsLeft = b - 1
	v = Fn3453(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	j = i
	k = 4
	l = 9
	n = e
	goto d
}
func Fn1545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, n, h, g, o, e, p, q, b, i, j, k, c, l, r, v int32
	var w, s, x, t, u int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if f != 45 {
		goto c
	}
	h = l0 + 1
	g = -2147483648
b:
	o = h + -1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = o + 1
	p = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if p == 48 {
		o = e
		goto d
	}
	q = 0
	i = q
	k = p
	l = q
	b = i
	j = k
	c = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((j+-48)&255) {
		goto f
	}
	r = 1
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e+b+r))))
	i = b + r
	k = v
	l = c*10 + j&255 + -48
	b = i
	j = k
	c = l
	goto e
c:
	n = 2147483647
	if f != 43 {
		h = l0
		g = n
		goto b
	}
	h = l0 + 1
	g = n
	goto b
f:
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(d, uint32(l1))) = e + b
g:
	if 10 < b {
		goto a
	}
	if b != 10 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if 50 < uint32(w) {
		goto a
	}
	if uint32(g) < uint32(c) {
		goto a
	}
i:
	if f == 45 {
		goto j
	}
	u = c
k:
	m.StepsLeft = a
	return u
a:
	s = 0
	m.StepsLeft = a - 1
	Fn6840(m, s, 2, 8490860, s)
	d = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto l
	}
	if f == 45 {
		goto m
	}
	t = 2147483647
n:
	m.StepsLeft = a
	return t
h:
	if uint32(c) <= uint32(g) {
		goto i
	}
	goto a
l:
	m.StepsLeft = a
	return 0
m:
	t = -2147483648
	goto n
j:
	u = 0 - c
	goto k
}
func Fn1566(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, f, g, h, x, d, e, y, i, j, z, A, k, l, B int32
	var n, C, o, p, q, r, s, t, u, D, E, v, F int32
	w = m.G0
	c = w - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = -3
	if uint32(g) < uint32(f+g) {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	Fn3420(m, h, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	r = h
	s = d
	t = d
	u = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, r, t, 0, s, u)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1565(m, l1, l+16, B, v, 8476575)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
g:
	E = *(*int32)(unsafe.Add(b, uint32(n)))
	v = E
	goto b
d:
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 6 {
		goto h
	}
	k = e
i:
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	B = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if f != 1 {
		goto j
	}
	v = 0
	goto b
a:
	m.StepsLeft = a
	return
c:
	r = 9
	s = o
	t = p
	u = q
	goto e
h:
	i = c + 12
	j = 1
	m.StepsLeft = a - 1
	z = Fn3453(m, e, i, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		k = i
		goto i
	}
	o = 4
	p = j
	q = e
	goto c
j:
	n = l0 + 64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 7 {
		goto g
	}
	o = 6
	p = 2
	q = n
	goto c
}
func Fn1687(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f, r, P, s, Q, t, n, R, u, v, S, T, w, x, y int32
	var z, U, V, g, A, W, X, Y, c, Z, j, aa, k, ab, B, l int32
	var ac, o, d, C, D, E, F, p, G, H, I, q, J, K, ad, h int32
	var e, i, ae, L, N, af int32
	O = m.G0
	f = O - 16
	m.G0 = f
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P == r {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	t = 0
	w = t
	x = r
	y = t
g:
	z = 0
	m.StepsLeft = b - 1
	Fn3421(m, x, w, z, z, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	if 20 < uint32(g) {
		goto i
	}
	if int32(base.Ui32(int32(2091007))>>(uint(g)%32))&1 != 0 {
		goto j
	}
i:
	m.StepsLeft = b - 1
	A = Fn5264(m, 11246776, g)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto k
	}
	c = 8462229
e:
	if c&3 == 0 {
		d = c
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z != 0 {
		goto l
	}
	e = c - c
m:
	m.StepsLeft = b - 1
	i = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	N = i + 16
	if e == L {
		goto n
	}
	base.MemoryCopy(m, N, c, e)
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(N+e))) = uint8(af)
	goto h
o:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = V
	goto d
f:
	n = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 4 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	g = u
	goto d
c:
	m.StepsLeft = b
	return
p:
	v = 1
	m.StepsLeft = b - 1
	S = Fn3446(m, n, f+12, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if S != 0 {
		goto o
	}
	w = v
	x = 9
	y = n
	goto g
j:
	Y = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[42])))
	c = Y
	goto e
k:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	c = X
	goto e
b:
	e = h - c
	goto m
a:
	C = d + -5
	D = d + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	p = D + E
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = p
		goto q
	}
	I = F
	q = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 0 {
		I = K
		q = q + J
		goto r
	}
	h = K
	goto b
l:
	j = c + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aa == 0 {
		h = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 0 {
		h = k
		goto b
	}
	B = 3
	l = c + B
	if l&B == 0 {
		d = l
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac == 0 {
		h = l
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto b
	}
	d = o
	goto a
}
func Fn1697(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, h, p, c, q, r, s, t, u, v, w, x, y, z, A int32
	var e, B, C, D, E, f, i, j, d, g, F, G, H, I, J, K int32
	var k, l, L, N int32
	_, _, _, _ = r, t, H, J
	m.StepsLeft = a - 1
	n = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n&255 == 81 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn6840(m, h, 2, 8562156, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	c = Fn5424(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn1704(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn1704(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn1698(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	x = Fn1698(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	m.StepsLeft = a - 1
	z = Fn2944(m, l0, 24, 1)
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
	e = Fn1704(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e != 0 {
		f = e
		goto d
	}
	m.StepsLeft = a - 1
	C = Fn2932(m, l0)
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
d:
	if 256 < uint32(f) {
		goto b
	}
	i = 0
	j = f
	d = i
	g = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) <= uint32(g) {
		goto f
	}
	m.StepsLeft = a - 1
	F = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = F + 1
	if k < d {
		goto g
	}
	l = k
h:
	L = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = L
	d = l
	g = g + 1
	goto e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a
	return c
g:
	l = d
	goto h
}
func Fn1724(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, w, i, c, j, k, d, x, y, z, A, B, C, l int32
	var n, o, p, q, r, s, t, D, e, u, E, v, F, G, H int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f) < 2 {
		goto e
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
f:
	m.StepsLeft = a - 1
	Fn3421(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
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
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+80))
	m.StepsLeft = a - 1
	Fn4843(m, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[43]))
	if v != G {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1722(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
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
		goto d
	}
	e = c
	goto b
a:
	m.StepsLeft = a
	return
d:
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
	s = l
	t = p
	goto f
g:
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	y = *(*int32)(unsafe.Add(b, _consts[44]))
	if x == y {
		goto l
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	A = *(*int32)(unsafe.Add(b, _consts[45]))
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
	goto d
h:
	o = l
	goto i
j:
	p = 0
	goto k
}
func Fn1747(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, f, u, N, v, O, l, h, P, w, x, Q, R, S, c, y int32
	var T, d, U, i, V, j, W, k, X, n, e, z, A, B, C, o int32
	var D, E, F, p, G, H, Y, g, I, q, r, s, t, Z, J, aa int32
	var ab, K int32
	L = m.G0
	f = L - 16
	m.G0 = f
	u = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N == u {
		goto f
	}
	v = 1
	m.StepsLeft = a - 1
	Fn3420(m, v, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	l = 0
	q = l
	r = u
	s = l
	t = l
d:
	m.StepsLeft = a - 1
	Fn3421(m, r, q, 0, s, t)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	J = Fn1745(m, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = J
	ab = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if ab&64 != 0 {
		goto h
	}
	K = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = K
	goto g
f:
	h = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P != 6 {
		goto j
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = w
	c = w
k:
	if c == 0 {
		goto e
	}
	y = 16
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = c + y
	if d&3 == 0 {
		e = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if U != 0 {
		goto l
	}
	I = d - d
m:
	if T == I {
		goto e
	}
	q = 1
	r = 9
	s = y
	t = h
	goto d
c:
	m.StepsLeft = a
	return
j:
	x = 1
	m.StepsLeft = a - 1
	Q = Fn3453(m, h, f+12, x)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		q = x
		r = 9
		s = 16
		t = h
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = S
	goto k
b:
	I = g - d
	goto m
a:
	z = e + -5
	A = e + -4
n:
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
		goto n
	}
	F = C
	p = o
o:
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
		goto o
	}
	g = H
	goto b
l:
	i = c + 17
	if i&3 == 0 {
		e = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		g = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		g = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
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
h:
	K = 6
	goto i
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, v, d, w, h, H, I, J, K, l, n, L, N, ar, O int32
	var P, Q, x, e, y, i, R, S, T, U, o, p, V, W, as, X int32
	var Y, Z, z, f, A, j, aa, ab, ac, ad, q, r, ae, af, at, ag int32
	var ah, ai, B, g, C, k, aj, ak, al, am, s, t, an, ao, au, ap int32
	var u, av, aw, ax, ay, c, az, aq, aA, aB, D int32
	var E, aC int64
	F = 8447624
	if l1 != 0 {
		goto i
	}
	O = 0
j:
	if O != 0 {
		goto k
	}
	u = 9205688
a:
	if l4 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	av = Fn5420(m, 32)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = av
m:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = E
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = E
	az = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(az)
	aC = int64(*(*int32)(unsafe.Add(b, _consts[46])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aC
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	aq = Fn2922(m, u, c, l4, 8558101)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if aq != 0 {
		D = aq
		goto g
	}
	if l4 == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
h:
	D = 0
g:
	m.StepsLeft = a
	return D
k:
	P = 8447620
	if l1 != 0 {
		goto o
	}
	X = 0
p:
	if X != 0 {
		goto q
	}
	u = 9205724
	goto a
i:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if G != 0 {
		goto r
	}
	L = F
	N = 0
s:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	O = N - ar
	goto j
r:
	v = l0 + 1
	d = F
	w = l1 + -1
	h = G
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h&255 != H {
		l = d
		n = h
		goto c
	}
	if H == 0 {
		l = d
		n = h
		goto c
	}
	if w == 0 {
		l = d
		n = h
		goto c
	}
	I = 1
	J = d + I
	K = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if K != 0 {
		v = v + I
		d = J
		w = w + -1
		h = K
		goto t
	}
	l = J
	n = 0
c:
	L = l
	N = n & 255
	goto s
q:
	Y = 8394711
	if l1 != 0 {
		goto u
	}
	ag = 0
v:
	if ag != 0 {
		goto w
	}
	u = 9205760
	goto a
o:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if Q != 0 {
		goto x
	}
	V = P
	W = 0
y:
	as = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	X = W - as
	goto p
x:
	x = l0 + 1
	e = P
	y = l1 + -1
	i = Q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i&255 != R {
		o = e
		p = i
		goto d
	}
	if R == 0 {
		o = e
		p = i
		goto d
	}
	if y == 0 {
		o = e
		p = i
		goto d
	}
	S = 1
	T = e + S
	U = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if U != 0 {
		x = x + S
		e = T
		y = y + -1
		i = U
		goto z
	}
	o = T
	p = 0
d:
	V = o
	W = p & 255
	goto y
w:
	ah = 8474546
	if l1 != 0 {
		goto A
	}
	ap = 0
B:
	if ap != 0 {
		D = 0
		goto g
	}
	u = 9205796
	goto a
u:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if Z != 0 {
		goto C
	}
	ae = Y
	af = 0
D:
	at = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	ag = af - at
	goto v
C:
	z = l0 + 1
	f = Y
	A = l1 + -1
	j = Z
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if j&255 != aa {
		q = f
		r = j
		goto e
	}
	if aa == 0 {
		q = f
		r = j
		goto e
	}
	if A == 0 {
		q = f
		r = j
		goto e
	}
	ab = 1
	ac = f + ab
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ad != 0 {
		z = z + ab
		f = ac
		A = A + -1
		j = ad
		goto E
	}
	q = ac
	r = 0
e:
	ae = q
	af = r & 255
	goto D
A:
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ai != 0 {
		goto F
	}
	an = ah
	ao = 0
G:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	ap = ao - au
	goto B
F:
	B = l0 + 1
	g = ah
	C = l1 + -1
	k = ai
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if k&255 != aj {
		s = g
		t = k
		goto f
	}
	if aj == 0 {
		s = g
		t = k
		goto f
	}
	if C == 0 {
		s = g
		t = k
		goto f
	}
	ak = 1
	al = g + ak
	am = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if am != 0 {
		B = B + ak
		g = al
		C = C + -1
		k = am
		goto H
	}
	s = al
	t = 0
f:
	an = s
	ao = t & 255
	goto G
l:
	m.StepsLeft = a - 1
	ax = Fn5391(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		c = ax
		goto m
	}
b:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn1809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if c == 0 {
		goto j
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W != 0 {
		goto k
	}
	K = c - c
l:
	m.StepsLeft = a - 1
	ab = Fn279(m, c, c, K)
	b = m.M
	a = m.StepsLeft
	if l2 == 0 {
		goto g
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	m.StepsLeft = a - 1
	L = Fn720(m, c, 0, ac&1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if L == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn725(m, l0+8, L)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
g:
	if l3 == 0 {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	m.StepsLeft = a - 1
	N = Fn720(m, c, 0, ag&1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if N == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn725(m, l0+20, N)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
h:
	O = 8388841
	o = d + 28
	v = *(*int32)(unsafe.Add(b, uint32(o)))
	if v != 0 {
		goto o
	}
	p = 0
e:
	c = p
	goto i
f:
	m.StepsLeft = a - 1
	R = Fn7229(m, q, x)
	b = m.M
	a = m.StepsLeft
	f = q + R
	S = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if S == 0 {
		z = 0
		*(*int32)(unsafe.Add(b, uint32(i))) = z
		j = z
		goto d
	}
	m.StepsLeft = a - 1
	T = Fn7216(m, f, x)
	b = m.M
	a = m.StepsLeft
	r = f + T
	U = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if U != 0 {
		V = 0
		*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(V)
		*(*int32)(unsafe.Add(b, uint32(i))) = r + 1
		j = f
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	j = f
	goto d
j:
	m.G0 = d + 32
	m.StepsLeft = a
	return
c:
	K = g - c
	goto l
a:
	B = e + -5
	C = e + -4
p:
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
		goto p
	}
	H = E
	u = t
q:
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
		goto q
	}
	g = J
	goto c
k:
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		g = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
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
		goto a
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
	goto a
m:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = c
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8559888, d+16)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return
n:
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8559888, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto h
o:
	m.StepsLeft = a - 1
	ak = Fn7229(m, v, O)
	b = m.M
	a = m.StepsLeft
	h = v + ak
	al = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if al == 0 {
		P = 0
		*(*int32)(unsafe.Add(b, uint32(o))) = P
		p = P
		goto e
	}
	m.StepsLeft = a - 1
	am = Fn7216(m, h, O)
	b = m.M
	a = m.StepsLeft
	w = h + am
	an = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if an != 0 {
		ao = 0
		*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ao)
		*(*int32)(unsafe.Add(b, uint32(o))) = w + 1
		p = h
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	p = h
	goto e
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, h, i, c, o, t, u, v, w, x, O, y, P, Q, R, S int32
	var T, d, U, j, V, k, W, z, l, X, p, e, A, B, C, D int32
	var q, E, F, G, r, H, I, Y, f, s, J, n, K, L, Z, g int32
	N = m.G0
	h = N - 16
	m.G0 = h
	i = -1
	if l2 != 4097 {
		g = i
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		g = i
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if t != 0 {
		goto e
	}
	u = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if uint32(v) <= uint32(o) {
		goto g
	}
	if t == 0 {
		y = o
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if w != 0 {
		goto i
	}
	x = c + 48
j:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	y = O
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P+y<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1821(m, c, Q, R&1, h+12)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T + 1
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d&3 == 0 {
		e = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if U != 0 {
		goto k
	}
	s = d - d
l:
	J = 4095
	if uint32(s) < uint32(J) {
		goto m
	}
	n = J
n:
	if n == 0 {
		goto o
	}
	base.MemoryCopy(m, l1, d, n)
o:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[47]))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l1+n))) = uint8(K)
	g = 4097
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if L == 0 {
		g = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, L)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	g = i
	goto c
e:
	u = 76
	goto f
i:
	x = w + o<<2
	goto j
d:
	m.StepsLeft = b
	return 0
b:
	s = f - d
	goto l
a:
	A = e + -5
	B = e + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	q = B + C
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = q
		goto p
	}
	G = D
	r = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y != 0 {
		G = I
		r = r + H
		goto q
	}
	f = I
	goto b
k:
	j = d + 1
	if j&3 == 0 {
		e = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V == 0 {
		f = j
		goto b
	}
	k = d + 2
	if k&3 == 0 {
		e = k
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if W == 0 {
		f = k
		goto b
	}
	z = 3
	l = d + z
	if l&z == 0 {
		e = l
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X == 0 {
		f = l
		goto b
	}
	p = d + 4
	if p&3 != 0 {
		f = p
		goto b
	}
	e = p
	goto a
m:
	n = s
	goto n
}
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, d, u, L, v, N, l, h, O, w, x, P, Q, R, c, y int32
	var S, e, T, i, U, j, V, k, W, n, f, z, A, B, C, o int32
	var D, E, F, p, G, H, X, g, I, q, r, s, t, Y, Z, J int32
	var aa int32
	K = m.G0
	d = K - 32
	m.G0 = d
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
	m.G0 = d + 32
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	Z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if Z&64 != 0 {
		goto h
	}
	J = 262
i:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = J
	m.StepsLeft = a - 1
	Fn1828(m, l0, l1, l2, d+8)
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
		goto j
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = w
	c = w
k:
	if c == 0 {
		goto e
	}
	y = 16
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = c + y
	if e&3 == 0 {
		f = e
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if T != 0 {
		goto l
	}
	I = e - e
m:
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
j:
	x = 1
	m.StepsLeft = a - 1
	P = Fn3453(m, h, d+28, x)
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
	R = *(*int32)(unsafe.Add(b, uint32(d)+28))
	c = R
	goto k
b:
	I = g - e
	goto m
a:
	z = f + -5
	A = f + -4
n:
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
		goto n
	}
	F = C
	p = o
o:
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
		goto o
	}
	g = H
	goto b
l:
	i = c + 17
	if i&3 == 0 {
		f = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		g = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		f = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		g = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		f = k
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
	f = n
	goto a
h:
	J = 6
	goto i
}
func Fn1868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	c := m.M
	var i, f, d, g, o, j, h, k, D, p, q, r, E, F, s, G int32
	var t, u, v, H, w, x, y, z, I, A, J, B, a, C, b, l int32
	var n int32
	i = l1 - l0
	f = 0
	d = l2
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = f + 2
	if g < i {
		goto e
	}
	if i < f {
		goto f
	}
	o = i
g:
	j = o - f
	h = d
	k = l0 + f
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if j != 0 {
		D = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
		*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(D)
		p = 1
		j = j + -1
		h = h + p
		k = k + p
		goto h
	}
	*(*int32)(unsafe.Add(c, uint32(l3))) = h
	m.StepsLeft = e
	return
e:
	q = l0 + f
	r = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	if r == 37 {
		goto i
	}
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(r)
	l = f
	n = d + 1
c:
	f = l + 1
	d = n
	goto d
f:
	o = f
	goto g
i:
	E = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	F = int32(*(*int8)(unsafe.Add(c, uint32(q+1))))
	s = (F + -48) & 255
	if 54 < uint32(s) {
		t = 0
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(s)+uint32(_consts[48]))))
	t = G
j:
	u = t & 255
	v = (E + -48) & 255
	if 54 < uint32(v) {
		w = 0
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(c, uint32(v)+uint32(_consts[48]))))
	w = H
k:
	x = w & 255
	y = u<<4 + x
	z = y + -45
	if 81 < uint32(z) {
		A = 0
		goto l
	}
	I = *(*int32)(unsafe.Add(c, uint32(z<<2)+uint32(_consts[49])))
	A = I
l:
	if A != 0 {
		*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(y)
		l = g
		n = d + 1
		goto c
	}
	J = 37
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(J)
	switch u {
	case 0:
		B = 48
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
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
	case 14:
		goto A
	default:
	}
	B = 70
m:
	a = B
a:
	*(*uint8)(unsafe.Add(c, uint32(d)+1)) = uint8(a)
	switch x {
	case 0:
		C = 48
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 13:
		goto O
	case 14:
		goto P
	default:
	}
	C = 70
B:
	b = C
b:
	*(*uint8)(unsafe.Add(c, uint32(d)+2)) = uint8(b)
	l = g
	n = d + 3
	goto c
A:
	a = 69
	goto a
z:
	a = 68
	goto a
y:
	a = 67
	goto a
x:
	a = 66
	goto a
w:
	a = 65
	goto a
v:
	a = 57
	goto a
u:
	a = 56
	goto a
t:
	a = 55
	goto a
s:
	a = 54
	goto a
r:
	a = 53
	goto a
q:
	a = 52
	goto a
p:
	a = 51
	goto a
o:
	a = 50
	goto a
n:
	a = 49
	goto a
P:
	b = 69
	goto b
O:
	b = 68
	goto b
N:
	b = 67
	goto b
M:
	b = 66
	goto b
L:
	b = 65
	goto b
K:
	b = 57
	goto b
J:
	b = 56
	goto b
I:
	b = 55
	goto b
H:
	b = 54
	goto b
G:
	b = 53
	goto b
F:
	b = 52
	goto b
E:
	b = 51
	goto b
D:
	b = 50
	goto b
C:
	b = 49
	goto b
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, i, l, n, g, w, x, y, z, A, h, j, o, B, C, D int32
	var k, p, e, c, E, F, G, q, f, H, r, I, J, K, L, s int32
	var N, t, O, P, u, d int32
	v = m.G0
	i = v - 16
	m.G0 = i
	l = 2
	if l0 == 0 {
		d = l
		goto a
	}
	n = 0
	if base.B2i32(l1 == n) == base.B2i32(l2 != n) {
		d = l
		goto a
	}
	if l3 != 0 {
		goto h
	}
	j = 10433448
i:
	if l1 == 0 {
		goto e
	}
	if l0 != 0 {
		goto j
	}
	p = 0
k:
	if p != 0 {
		goto l
	}
	d = 12
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
h:
	g = 0
	if l3 == g {
		h = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w == 0 {
		h = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if x == 0 {
		h = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y == 0 {
		h = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if z == 0 {
		h = g
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = base.B2i32(A != 0)
c:
	if h == 1 {
		j = l3
		goto i
	}
	d = 10
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if H != 1 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == I {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, j, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l1 != 0 {
		goto m
	}
	d = 0
	goto a
l:
	e = 0
	if l1 == e {
		f = e
		goto b
	}
	if l2 == 0 {
		f = e
		goto b
	}
	c = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto o
	}
	f = 1
b:
	if f != 0 {
		goto e
	}
	d = 1
	goto a
j:
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 0 {
		k = o
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C != 0 {
		k = o
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = base.B2i32(D != 0)
g:
	p = k
	goto k
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch E + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		q = c
	default:
		f = e
		goto b
	case 4:
		goto p
	}
q:
	c = q + 1
	goto n
p:
	if l2-c < 3 {
		f = e
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch F + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = e
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch G + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		q = c + 2
		goto q
	default:
		f = e
		goto b
	}
d:
	m.StepsLeft = b
	return 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	s = Fn1866(m, l0, j)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if s != 0 {
		d = s
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	t = 8
	m.StepsLeft = b - 1
	O = Fn1841(m, l0+t, i+t, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if O != 0 {
		goto s
	}
	u = 3
t:
	d = u
	goto a
s:
	u = 0
	goto t
}
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, k, l, d, s, t, u, v, w, e, f, h, x, j, y int32
	var i, z, n, A, B, C, D, E, o, F, p, G, H, I, q, c int32
	r = m.G0
	g = r - 16
	m.G0 = g
	k = 2
	if l0 == 0 {
		c = k
		goto a
	}
	l = 0
	if base.B2i32(l1 == l) == base.B2i32(l2 != l) {
		c = k
		goto a
	}
	if l3 != 0 {
		goto g
	}
	f = 10433448
h:
	if l1 == 0 {
		goto e
	}
	h = 0
	if l1 == h {
		i = h
		goto c
	}
	if uint32(l2) <= uint32(l1) {
		i = h
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch x + -65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto i
	default:
		i = h
	}
c:
	if i != 0 {
		goto e
	}
	c = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
g:
	d = 0
	if l3 == d {
		e = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if v == 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = base.B2i32(w != 0)
b:
	if e == 1 {
		f = l3
		goto h
	}
	c = 10
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if z != 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == A {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, f, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	D = Fn1850(m, l0, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if D == 1 {
		goto k
	}
	o = 3
l:
	c = o
	goto a
i:
	j = l1 + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(j) < uint32(l2)) {
		i = 1
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch y + -43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
	default:
		i = h
		goto c
	}
	j = j + 1
	goto m
d:
	m.StepsLeft = b
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	p = Fn1866(m, l0, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if p != 0 {
		c = p
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	m.StepsLeft = b - 1
	H = Fn1841(m, l0, g+8, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H != 0 {
		goto o
	}
	q = 3
p:
	c = q
	goto a
k:
	o = 0
	goto l
o:
	q = 0
	goto p
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, j, k, d, t, u, v, w, x, e, g, l, y, z, A int32
	var i, n, h, B, o, C, p, D, E, F, G, q, H, I, J, r int32
	var c int32
	s = m.G0
	f = s - 16
	m.G0 = f
	j = 2
	if l0 == 0 {
		c = j
		goto a
	}
	k = 0
	if base.B2i32(l1 == k) == base.B2i32(l2 != k) {
		c = j
		goto a
	}
	if l3 != 0 {
		goto h
	}
	g = 10433448
i:
	if l1 == 0 {
		goto e
	}
	if l0 != 0 {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
	c = 13
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
h:
	d = 0
	if l3 == d {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v == 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if w == 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = base.B2i32(x != 0)
b:
	if e == 1 {
		g = l3
		goto i
	}
	c = 10
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C != 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == D {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 != 0 {
		goto m
	}
	c = 0
	goto a
l:
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	h = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(l2) {
		goto o
	}
	o = 1
p:
	if o != 0 {
		goto e
	}
	c = 1
	goto a
j:
	l = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		i = l
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z != 0 {
		i = l
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.B2i32(A != 0)
g:
	n = i
	goto k
d:
	o = 0
	goto p
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((B+-48)&255) < 10 {
		h = h + 1
		goto n
	}
	goto d
c:
	m.StepsLeft = b
	return 0
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if G != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	q = Fn1866(m, l0, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if q != 0 {
		c = q
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	m.StepsLeft = b - 1
	I = Fn1841(m, l0+40, f+8, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I != 0 {
		goto r
	}
	r = 3
s:
	c = r
	goto a
r:
	r = 0
	goto s
}
func Fn1922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, i, k, l, g, s, t, u, v, w, h, j, d, c, x, y int32
	var z, n, e, A, o, B, C, D, E, p, F, G, H, q, f int32
	r = m.G0
	i = r - 16
	m.G0 = i
	k = 2
	if l0 == 0 {
		f = k
		goto a
	}
	l = 0
	if base.B2i32(l1 == l) == base.B2i32(l2 != l) {
		f = k
		goto a
	}
	if l3 != 0 {
		goto g
	}
	j = 10433448
h:
	if l1 == 0 {
		goto e
	}
	d = 0
	if l1 == d {
		e = d
		goto b
	}
	if l2 == 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto j
	}
	e = 1
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return f
g:
	g = 0
	if l3 == g {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		h = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == 0 {
		h = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u == 0 {
		h = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if v == 0 {
		h = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = base.B2i32(w != 0)
c:
	if h == 1 {
		j = l3
		goto h
	}
	f = 10
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if A != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == B {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, j, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	if l1 != 0 {
		goto k
	}
	f = 0
	goto a
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch x + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		n = c
	default:
		e = d
		goto b
	case 4:
		goto l
	}
m:
	c = n + 1
	goto i
l:
	if l2-c < 3 {
		e = d
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch y + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch z + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		n = c + 2
		goto m
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if E != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	p = Fn1866(m, l0, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if p != 0 {
		f = p
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	m.StepsLeft = b - 1
	G = Fn1841(m, l0+56, i+8, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G != 0 {
		goto o
	}
	q = 3
p:
	f = q
	goto a
o:
	q = 0
	goto p
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, i, k, l, g, s, t, u, v, w, h, j, d, c, x, y int32
	var z, n, e, A, o, B, C, D, E, p, F, G, H, q, f int32
	r = m.G0
	i = r - 16
	m.G0 = i
	k = 2
	if l0 == 0 {
		f = k
		goto a
	}
	l = 0
	if base.B2i32(l1 == l) == base.B2i32(l2 != l) {
		f = k
		goto a
	}
	if l3 != 0 {
		goto g
	}
	j = 10433448
h:
	if l1 == 0 {
		goto e
	}
	d = 0
	if l1 == d {
		e = d
		goto b
	}
	if l2 == 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto j
	}
	e = 1
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return f
g:
	g = 0
	if l3 == g {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		h = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == 0 {
		h = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u == 0 {
		h = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if v == 0 {
		h = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = base.B2i32(w != 0)
c:
	if h == 1 {
		j = l3
		goto h
	}
	f = 10
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if A != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o == B {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, j, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	if l1 != 0 {
		goto k
	}
	f = 0
	goto a
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch x + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		n = c
	default:
		e = d
		goto b
	case 4:
		goto l
	}
m:
	c = n + 1
	goto i
l:
	if l2-c < 3 {
		e = d
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch y + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch z + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		n = c + 2
		goto m
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if E != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	p = Fn1866(m, l0, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if p != 0 {
		f = p
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	m.StepsLeft = b - 1
	G = Fn1841(m, l0+64, i+8, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G != 0 {
		goto o
	}
	q = 3
p:
	f = q
	goto a
o:
	q = 0
	goto p
}
func Fn1982(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, b, d, t, e, u, v, f, g, h, w, n int32
	var i, x, o, p, j, y, q, k, r, s int64
	if l0 == 0 {
		goto c
	}
	l = base.I32_wrap_i64(int64(uint64(l0) >> 63))
	i = l0
	b = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto e
	}
	x = base.I64_div_s(i, int64(10))
	i = x
	b = b + 1
	goto d
a:
	m.StepsLeft = a
	return n
b:
	if -1 < l0 {
		goto f
	}
	u = 45
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(u)
f:
	v = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+e))) = uint8(v)
	if uint32(l2) < uint32(b) {
		goto g
	}
	f = b
h:
	k = q
	g = l - f
	h = l1 + f + -1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		n = e
		goto a
	}
	r = 10
	s = base.I64_div_u_s(k, r)
	w = int32(*(*uint8)(unsafe.Add(c, uint32(base.I32_wrap_i64(k-s*r))+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(w)
	k = s
	g = g + 1
	h = h + -1
	goto i
j:
	t = 48
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(t)
	n = 1
	goto a
e:
	o = l0 >> 63
	p = l0 ^ o - o
	if uint32(l2) < uint32(b) {
		goto k
	}
	q = p
	e = b
	goto b
c:
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = a
	return 0
k:
	j = p
	d = l2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == d {
		q = j
		e = l2
		goto b
	}
	y = base.I64_div_u_s(j, int64(10))
	j = y
	d = d + 1
	goto l
g:
	f = l2
	goto h
}
func Fn2010(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 194727 < uint32(l0) {
		a = 65535
		goto a
	}
	if 65517 < uint32(l0) {
		goto c
	}
	if 939 <= uint32(l0+-167) {
		goto d
	}
	b = -334
	c = 10776912
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+l0<<1+b))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0) < 131210 {
		a = 65535
		goto a
	}
	if 172369 <= uint32(l0) {
		goto e
	}
	b = -262420
	c = 10847168
	goto b
d:
	if uint32(l0) < 8211 {
		a = 65535
		goto a
	}
	if !(40882 <= uint32(l0)) {
		b = -16422
		c = 10778800
		goto b
	}
	if uint32(l0) <= 64011 {
		a = 65535
		goto a
	}
	b = -128024
	c = 10844144
	goto b
e:
	if uint32(l0) < 194708 {
		a = 65535
		goto a
	}
	if l0 == 194727 {
		a = 65535
		goto a
	}
	b = -389416
	c = 10929488
	goto b
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(344))
	e = r*12 + 9248140
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9248128 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(343))
	e = r*12 + 9252284
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9252272 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(345))
	e = r*12 + 9256412
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9256400 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(407))
	e = r*12 + 9260572
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9260560 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(344))
	e = r*12 + 9265468
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9265456 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(413))
	e = r*12 + 9269612
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9269600 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(368))
	e = r*12 + 9274588
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9274576 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(343))
	e = r*12 + 9279020
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9279008 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(343))
	e = r*12 + 9283148
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9283136 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(343))
	e = r*12 + 9287276
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9287264 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(343))
	e = r*12 + 9291404
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9291392 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(344))
	e = r*12 + 9295532
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9295520 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(347))
	e = r*12 + 9299676
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9299664 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(347))
	e = r*12 + 9299676
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9299664 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(486))
	e = r*12 + 9303852
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9303840 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(380))
	e = r*12 + 9309708
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9309696 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(343))
	e = r*12 + 9314284
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9314272 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(432))
	e = r*12 + 9318508
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9318496 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(362))
	e = r*12 + 9323708
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9323696 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(373))
	e = r*12 + 9328076
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9328064 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(354))
	e = r*12 + 9332572
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9332560 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(354))
	e = r*12 + 9336844
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9336832 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(467))
	e = r*12 + 9341116
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9341104 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(343))
	e = r*12 + 9346732
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9346720 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(355))
	e = r*12 + 9351020
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9351008 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(405))
	e = r*12 + 9355292
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9355280 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(359))
	e = r*12 + 9360172
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9360160 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, d, f, p, q, r, e, s, j, g, k, h, l, t, u int32
	var v, w, i, x, y, z, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = o
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return n
f:
	n = 15
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 127 < uint32(d) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(d)
c:
	c = c + 4
	goto d
a:
	goto f
g:
	r = base.I32_rem_u_s(d, int32(373))
	e = r*12 + 9364492
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == d {
		g = e
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		e = 9364480 + j*12
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
	n = 1
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(y)
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(h+l) {
		goto a
	}
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+l, k, h)
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto c
}
func Fn2083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, e, l, f, n, o, p, q, v, r, s, t, c int32
	var d, u, g int32
	if uint32(l3) <= 128 {
		t = l3
		goto d
	}
	if 62 < uint32(l3+-65377) {
		goto e
	}
	t = l3 + 64
d:
	c = t
	d = 1
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c)
	g = d
b:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
e:
	h = 1
	if l3 == 165 {
		c = 92
		d = h
		goto a
	}
	if l3 == 8722 {
		goto f
	}
	if l3 != 8254 {
		i = l3
		goto c
	}
	c = 126
	d = h
	goto a
c:
	m.StepsLeft = b - 1
	j = Fn2012(m, i)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(j) {
		goto g
	}
	k = j
h:
	e = k & 65535
	if e != 65535 {
		goto i
	}
	g = 255
	goto b
f:
	i = 65293
	goto c
i:
	l = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f+l) <= uint32(l2) {
		goto j
	}
	g = 254
	goto b
g:
	k = -1
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	n = e & 65535
	if uint32(n) < 5828 {
		goto k
	}
	o = 193
l:
	p = 188
	q = base.I32_div_u_s(n, p)
	v = o + q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	r = e - q*p
	if uint32(r&65535) < 63 {
		goto m
	}
	s = 65
n:
	c = s + r
	d = l
	goto a
k:
	o = 129
	goto l
m:
	s = 64
	goto n
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, c, d, e, k, f, l, n, g, h, p, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = i
	f = o
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = l + -65
	if 189 < uint32(n) {
		goto b
	}
	g = k&255*190 + n + -24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		b = h
		goto a
	}
b:
	if base.I32_extend8_s(l) < 0 {
		b = 2097151
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + -1
	return 2097151
a:
	return b
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = base.I32_extend8_s(d)
	if !(e <= -1) {
		return d
	}
	if uint32((e+1)&255) < 130 {
		b = 2097151
		goto a
	}
	if c != l2 {
		k = e
		f = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	b = 3145727
	goto a
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, e, n, f, d, o, g, h, i, p, q, j, r, s int32
	var t, u, v, w int32
	var x int64
	k = m.G0
	c = k - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn2256(m, 11246968)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn2258(m, 11246968, l2, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l4 | base.B2i32(e != 0)
	if l3 != 0 {
		goto c
	}
	if f != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	d = Fn2310(m, c+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	g = 8581403
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if d != 0 {
		goto g
	}
	h = 8581403
h:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if d != 0 {
		goto i
	}
	i = 8581403
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	p = 0
	q = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	j = Fn3405(m, q, p, 8426616, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(j)+16))
	m.StepsLeft = a - 1
	Fn3556(m, s, j, 8416593, 6, c+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	if l3 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5095(m, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = v
	x = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l3))) = x
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
e:
	g = 8563933
	goto f
g:
	h = d
	goto h
i:
	i = 8563825
	goto j
k:
	m.StepsLeft = a - 1
	Fn5095(m, c+16)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2390(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, d, q, r, s, h, t int32
	var u, i, v, w, x, y, z, A, B, C, D int32
	_, _, _ = w, z, C
	j = m.G0
	c = j - 32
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
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	f = 0
	g = e + -8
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
	if d != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2386(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	t = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	w = Fn5234(m, i, 8467930, 3, c+16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	z = Fn5240(m, y, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	C = Fn5240(m, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	h = 6
	goto f
}
func Fn2404(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, f, u, v, w, P, l, h, Q, x, y, R, S, T, c, z int32
	var U, d, V, i, W, j, X, k, Y, n, e, A, B, C, D, o int32
	var E, F, G, p, H, I, Z, g, J, q, r, s, t, aa, ab, K int32
	var L, N, ac int32
	O = m.G0
	f = O - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	v = -3
	if uint32(v) < uint32(u+v) {
		goto f
	}
	w = 1
	m.StepsLeft = a - 1
	Fn3420(m, w, 2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = 0
	q = w
	r = l
	s = l
	t = l
d:
	m.StepsLeft = a - 1
	Fn3421(m, q, t, 0, s, r)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	K = 1
	L = 0
	if u == K {
		goto h
	}
	N = l0 + 64
i:
	m.StepsLeft = a - 1
	Fn2349(m, l0, l1, c, ab+-8, K, L, N)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto g
f:
	h = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Q != 6 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = x
	c = x
k:
	if c == 0 {
		goto e
	}
	z = 16
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = c + z
	if d&3 == 0 {
		e = d
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if V != 0 {
		goto l
	}
	J = d - d
m:
	if U == J {
		goto e
	}
	q = 9
	r = h
	s = z
	t = 1
	goto d
c:
	m.StepsLeft = a
	return
j:
	y = 1
	m.StepsLeft = a - 1
	R = Fn3453(m, h, f+12, y)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R == 0 {
		q = 9
		r = h
		s = 16
		t = y
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = T
	goto k
b:
	J = g - d
	goto m
a:
	A = e + -5
	B = e + -4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	o = B + C
	E = *(*int32)(unsafe.Add(b, uint32(o)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = o
		goto n
	}
	G = D
	p = o
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Z != 0 {
		G = I
		p = p + H
		goto o
	}
	g = I
	goto b
l:
	i = c + 17
	if i&3 == 0 {
		e = i
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if W == 0 {
		g = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if X == 0 {
		g = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Y == 0 {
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
h:
	N = L
	goto i
}
func Fn2405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, d, q, r, s, h, t int32
	var u, i, v, w, x, y, z, A, B, C, D int32
	_, _, _ = w, z, C
	j = m.G0
	c = j - 32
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
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	f = 0
	g = e + -8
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
	if d != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2386(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	t = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	w = Fn5234(m, i, 8467930, 3, c+16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	z = Fn5240(m, y, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	C = Fn5240(m, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	h = 6
	goto f
}
func Fn2474(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, d, e, u, h, i, v, w, j, k, l int32
	var n, x, o, y, p, z, q, A, B, C int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == f {
		goto d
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
	d = 0
	j = d
	k = f
	l = d
	n = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, k, l, 0, j, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	y = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	if y != 0 {
		goto f
	}
	p = 0
	m.StepsLeft = a - 1
	Fn6840(m, p, 2, 8507578, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
d:
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u != 6 {
		goto g
	}
	o = e
	goto c
a:
	m.StepsLeft = a
	return
g:
	h = c + 12
	i = 1
	m.StepsLeft = a - 1
	v = Fn3453(m, e, h, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		o = h
		goto c
	}
	j = 4
	k = 9
	l = i
	n = e
	goto e
f:
	q = *(*int32)(unsafe.Add(b, uint32(o)))
	A = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if uint32(A) < 4096 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 4096
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8417109, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
h:
	m.StepsLeft = a - 1
	Fn2475(m, q+16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2535(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, e, n, w, f, c, x, o, p, y, z, q, g, A, r int32
	var h, i, j, k, B, s, C, t, l, D, E, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	Fn3420(m, n, -1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	h = n
	i = f
	j = f
	k = f
b:
	m.StepsLeft = a - 1
	Fn3421(m, h, k, 0, i, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = d + 16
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
	l = Fn2536(m, s+16, C, t, g, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	E = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if E&64 != 0 {
		goto i
	}
	u = 262
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto c
e:
	c = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 6 {
		q = c
		goto d
	}
	o = d + 12
	p = 1
	m.StepsLeft = a - 1
	y = Fn3453(m, c, o, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		q = o
		goto d
	}
	h = 9
	i = 4
	j = c
	k = p
	goto b
a:
	m.StepsLeft = a
	return
d:
	g = e + -1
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
	i = 0
	j = c
	k = r
	goto b
k:
	r = e
	goto l
g:
	t = l0 + 64
	goto h
i:
	u = 6
	goto j
}
func Fn2538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, h, i, b, j, f, t, u, e, v, w, d, x, k, y, l int32
	var n, z, A, g, o, p, q, r int32
	s = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(j) <= uint32(i) {
		goto d
	}
	p = h
	q = i
	r = b
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*uint8)(unsafe.Add(a, uint32(r+p)+16)) = uint8(s)
	m.StepsLeft = c
	return
d:
	f = j << 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if t&64 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 1 {
		goto a
	}
	m.StepsLeft = c - 1
	e = Fn5417(m, b, f&-8+24)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w & -513
	g = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = o
	q = o + 1
	r = g
	goto e
a:
	m.StepsLeft = c - 1
	d = Fn5415(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = y + 1
	if l == k {
		goto f
	}
	n = 16
	base.MemoryCopy(m, d+n, b+n, l)
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		g = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + -1
	g = d
	goto c
b:
	m.StepsLeft = c
	return
}
func Fn2543(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, e, f, n, v, g, c, w, o, p, x, y, q, h, z, r int32
	var i, j, k, l, A, s, B, t, d, C, D, E, F, G int32
	u = m.G0
	e = u - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	Fn3420(m, n, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	i = n
	j = g
	k = g
	l = g
b:
	m.StepsLeft = a - 1
	Fn3421(m, i, l, 0, j, k)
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
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	B = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if h != 0 {
		goto g
	}
	t = 0
h:
	m.StepsLeft = a - 1
	d = Fn2536(m, s+16, B, t, h, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	E = Fn2725(m, d+16, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	goto c
e:
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		q = c
		goto d
	}
	o = e + 12
	p = 1
	m.StepsLeft = a - 1
	x = Fn3453(m, c, o, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		q = o
		goto d
	}
	i = 9
	j = 4
	k = c
	l = p
	goto b
a:
	m.StepsLeft = a
	return
d:
	h = f + -1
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
	j = 0
	k = c
	l = r
	goto b
i:
	r = f
	goto j
g:
	t = l0 + 64
	goto h
}
func Fn2577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, g, t, h, u, d, e, v, i, j, w, x, k, l, n int32
	var o, y, z, f, p, A, q, B, C, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == g {
		goto d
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
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = z
	goto c
d:
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v != 6 {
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
	w = Fn3453(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	k = j
	l = 4
	n = 9
	o = e
	goto e
f:
	m.StepsLeft = b - 1
	q = Fn2574(m, f+16, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if C&64 != 0 {
		goto i
	}
	r = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto b
i:
	r = 6
	goto j
}
func Fn2596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, q, r, f, c, k, s, t, e, l, n, u, g, v, h, w int32
	var x, y, d, i, z, o, A, B, p int32
	j = 0
	q = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	f = q
	c = r
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		p = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if s&4 == 0 {
		goto g
	}
	e = k
	l = c + 16
h:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto a
	}
	if n != 10 {
		g = c
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	g = u + 8
i:
	if e == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if v != 7 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if w&4 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)+20))
	y = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = y
	i = x * 24
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if z == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+20)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2976(m, l0, e+16, o+16, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto e
	}
d:
	d = d + 24
	i = i + -24
	goto j
b:
	m.StepsLeft = a
	return p
k:
	m.StepsLeft = a - 1
	Fn5355(m, 8478054, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	p = -1
	goto b
g:
	t = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = t
	l = c + 24
	goto h
c:
	goto k
a:
	f = f + -1
	c = l
	k = e
	goto f
e:
	m.StepsLeft = a
	return 0
}
func Fn2626(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, h, t, i, u, d, e, v, j, k, w, x, l, n, o int32
	var p, y, z, f, A, g, B, q, C, D, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	h = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t == h {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	l = d
	n = d
	o = h
	p = d
e:
	m.StepsLeft = a - 1
	Fn3421(m, o, l, 0, n, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	g = Fn2624(m, f+16, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	q = 0
	m.StepsLeft = a - 1
	Fn6840(m, q, 2, 8472337, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
g:
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = z
	goto c
d:
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	f = j
	goto c
a:
	m.StepsLeft = a
	return
h:
	k = 1
	m.StepsLeft = a - 1
	w = Fn3453(m, e, c+12, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	l = k
	n = 4
	o = 9
	p = e
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	D = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if D&64 != 0 {
		goto i
	}
	r = 262
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	goto b
i:
	r = 6
	goto j
}
func Fn2629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D int32
	_, _, _, _, _, _, _, _ = l, o, q, s, w, y, A, C
	c = *(*int32)(unsafe.Add(b, _consts[55]))
	if c == 0 {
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
	g = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(b, _consts[56]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5251(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	Fn7239(m, i)
	b = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a - 1
	Fn5251(m, 11248212)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, 11248348)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn2957(m, 8447549)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn2957(m, 8446967)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn2957(m, 8446972)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn1579(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	e = *(*int32)(unsafe.Add(b, _consts[57]))
	if e == u {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7238(m, e)
	b = m.M
	a = m.StepsLeft
	v = 0
	*(*int32)(unsafe.Add(b, _consts[57])) = v
d:
	m.StepsLeft = a - 1
	w = Fn2700(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn1585(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1636(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn1666(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn1702(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, l, f, e int32
	var d, g, h int64
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(c)
	i = 48
	d = 0
	*(*int64)(unsafe.Add(a, _consts[59])) = d
	base.MemoryFill(m, int32(11247404), c, int32(260))
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	*(*int64)(unsafe.Add(a, _consts[61])) = d
	*(*int64)(unsafe.Add(a, _consts[62])) = d
	base.MemoryFill(m, int32(11247672), c, i)
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	*(*int64)(unsafe.Add(a, _consts[64])) = d
	*(*int64)(unsafe.Add(a, _consts[65])) = d
	g = -1
	*(*int64)(unsafe.Add(a, _consts[66])) = g
	*(*int32)(unsafe.Add(a, _consts[67])) = -1
	*(*int64)(unsafe.Add(a, _consts[68])) = g
	m.StepsLeft = b - 1
	Fn5199(m, 11247348, 1, 847, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = k
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	l = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = l
	h = 0
	*(*int64)(unsafe.Add(a, _consts[71])) = h
	f = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = f
	*(*int64)(unsafe.Add(a, _consts[73])) = h
	*(*int32)(unsafe.Add(a, _consts[74])) = f
	e = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = e
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = e
	m.StepsLeft = b
	return e
}
func Fn2654(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, f, n, g, d, h, o, i, p, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == 0 {
		goto e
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
e:
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	if c == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	if e&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = g
	d = *(*int32)(unsafe.Add(a, _consts[81]))
	if d == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	i = o + -1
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
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
d:
	m.StepsLeft = b - 1
	Fn5095(m, 11252712)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[79])) = 0
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2661(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, c, i, j, k, t, u, v, w, e, l, d, n, x, y int32
	var z, A, B, o, p, f, q, r, C, g, D, E int32
	var F int64
	_ = v
	h = 0
	s = m.G0
	c = s - 192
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
		d = j
		n = k
		goto d
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	if u == t {
		goto e
	}
	v = 256
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	e = c + 16
	*(*int32)(unsafe.Add(a, _consts[82])) = e
	l = c + 12
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	d = w
	n = 0
d:
	if n != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	Fn5251(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	Fn5411(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	E = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = E
e:
	m.G0 = c + 192
	m.StepsLeft = b
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = int32(m.ExcTag)
	F = int64(m.ExcVals[0])
	m.ExcPending = 0
	if B == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	goto h
i:
	o = int32(F)
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	q = c + 12
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == q {
		goto k
	}
	g = 0
l:
	if g != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn6904(m, f, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i = g
	j = d
	k = p
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = r
	goto l
}
func Fn2676(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, f, g, h, r, i, s, t, j, k, u, v, l, d int32
	var n, w, x, o, y, z, p, A int32
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(e)
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = -3
	if uint32(g) < uint32(f+g) {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	Fn3420(m, h, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	d = e
	n = h
f:
	m.StepsLeft = a - 1
	Fn3421(m, n, d, 0, d, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5319(m, i, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
d:
	m.StepsLeft = a - 1
	o = Fn5316(m, i, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if z&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	goto c
i:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if x != 1 {
		goto b
	}
	goto d
e:
	i = l0 + 48
	if f == 1 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch s + -2 {
	case 0:
		goto b
	case 1:
		goto j
	default:
	}
	j = 2
	k = l0 + 64
	m.StepsLeft = a - 1
	u = Fn3443(m, k, c+15, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto i
	}
	l = k
	d = j
	n = 9
	goto f
a:
	m.StepsLeft = a
	return
j:
	t = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(t)
	goto d
g:
	p = 6
	goto h
}
func Fn2684(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, u, b, v, h, i, w, e, j, k, x, y, f, l, n, o int32
	var p, q, r, s, z, t, A, B int32
	var d int64
	g = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(c, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+64)) = d
	v = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = g
	h = 1
	if v == h {
		goto b
	}
	i = 1
	m.StepsLeft = a - 1
	Fn3420(m, i, i)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	o = e
	p = e
	q = g
	r = h
	s = e
c:
	m.StepsLeft = a - 1
	Fn3421(m, r, s, q, p, o)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = b + 96
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(c, _consts[83]))
	if t == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn133(m, t, b+64, 853)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn3458(m, b+64)
	c = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
b:
	j = l0 + 48
	k = 0
	m.StepsLeft = a - 1
	x = Fn3457(m, j, k, b+16, b+64, k, b+12)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if f != 0 {
		goto g
	}
	l = 9
h:
	if f != 0 {
		goto i
	}
	n = 12
j:
	o = j
	p = n
	q = f
	r = l
	s = 1
	goto c
a:
	m.StepsLeft = a
	return
g:
	l = 2
	goto h
i:
	n = 0
	goto j
}
func Fn2686(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, f, C, aa, D, ab, o, h, ac, E, F, ad, ae, af, c, G int32
	var ag, d, ah, i, ai, j, aj, k, ak, p, e, H, I, J, K, q int32
	var L, N, O, r, P, Q, al, g, R, s, t, u, v, am, w, S int32
	var an, ao, x, y, ap, T, z, U, l, n, aq, V, ar, as, W, A int32
	var X, B, Y int32
	_ = an
	Z = m.G0
	f = Z - 16
	m.G0 = f
	C = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa == C {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	Fn3420(m, D, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	o = 0
	s = o
	t = C
	u = o
	v = o
f:
	m.StepsLeft = b - 1
	Fn3421(m, t, s, 0, u, v)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, _consts[84]))
	if w != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
j:
	h = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac != 6 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	c = E
m:
	if c == 0 {
		goto g
	}
	G = 16
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = c + G
	if d&3 == 0 {
		e = d
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah != 0 {
		goto n
	}
	R = d - d
o:
	if ag == R {
		goto g
	}
	s = 1
	t = 9
	u = G
	v = h
	goto f
c:
	m.StepsLeft = b
	return
l:
	F = 1
	m.StepsLeft = b - 1
	ad = Fn3453(m, h, f+12, F)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == 0 {
		s = F
		t = 9
		u = 16
		v = h
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = af
	goto m
b:
	R = g - d
	goto o
a:
	H = e + -5
	I = e + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	q = I + J
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = q
		goto p
	}
	O = K
	r = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if al != 0 {
		O = Q
		r = r + P
		goto q
	}
	g = Q
	goto b
n:
	i = c + 17
	if i&3 == 0 {
		e = i
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai == 0 {
		g = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj == 0 {
		g = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ak == 0 {
		g = k
		goto b
	}
	p = c + 20
	if p&3 != 0 {
		g = p
		goto b
	}
	e = p
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != 0 {
		x = S
		goto r
	}
	m.StepsLeft = b - 1
	an = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = ao
r:
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y+(ap|x)<<2)))
	if T == -1 {
		goto h
	}
	z = y + T
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U == c {
		B = z
		goto i
	}
	l = z
	n = U
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aq != x {
		goto e
	}
	if n == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != ar {
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn7207(m, n+16, c+16, V)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		B = l
		goto i
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == -1 {
		goto h
	}
	A = y + W
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X != c {
		l = A
		n = X
		goto s
	}
	B = A
i:
	Y = B
t:
	if Y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
h:
	Y = 0
	goto t
}
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, w, x, o, e, j, k, y, g, p, h, z, l, n, q int32
	var i, d, A, r, s, B, t, c, C, D, E, F, G, H, u, I int32
	_, _ = D, F
	v = m.G0
	f = v - 16
	m.G0 = f
	if l3 != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 775
	*(*int32)(unsafe.Add(a, _consts[86])) = w
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 47 < j {
		goto f
	}
	if j != 45 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((y+-58)&255) < 246 {
		goto b
	}
f:
	g = e + 16
	p = f + 12
	h = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	l = base.B2i32(z == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(g+l))))
	if uint32(k) < 2 {
		goto g
	}
	if n == 48 {
		c = h
		goto a
	}
g:
	q = k - l
	if 10 < q {
		c = h
		goto a
	}
	if n < 51 {
		goto h
	}
	if q == 10 {
		c = h
		goto a
	}
h:
	i = l + 1
	d = n + -48
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	if k != i {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 45 {
		goto k
	}
	r = 0
	if d+-1 < r {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - d
l:
	c = 1
a:
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	D = Fn5242(m, o, C, 11247744)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return
e:
	if l1 == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if H != 0 {
		goto m
	}
	u = l4
n:
	m.StepsLeft = b - 1
	Fn2689(m, l0, l1, l2, l3, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto d
	}
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	F = Fn5226(m, o, e, 11247744)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto d
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	t = (B + -48) & 255
	if 9 < uint32(t) {
		c = h
		goto a
	}
	i = i + 1
	d = d*10 + t
	goto i
k:
	s = 0
	if d < s {
		c = s
		goto a
	}
	goto l
m:
	u = 11247744
	goto n
}
func Fn2918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, j, ah, k, ai, F, l, aj, s, f, G, H, I, J, t int32
	var K, L, N, u, O, P, ak, h, n, Q, c, v, i, d, R, e int32
	var al, am, an, ao, ap, aq, ar, as, g, at, S, w, au, T, x, av int32
	var U, y, aw, V, z, ax, W, A, ay, X, Y, az, B, Z, aA, aa int32
	var ab, o, aB, C, aC, aD, D, p, ac, aE, ad, aF, aG, aH, q, E int32
	var aI, r, aJ, aK, aL, aM, aN, aO, ae, aP int32
	_ = af
	af = 11252860
	if l0&3 == 0 {
		f = l0
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ag != 0 {
		goto k
	}
	n = l0 - l0
l:
	Q = 0
	c = 5381
	v = Q
	i = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + v
	R = n + i
	if uint32(R) < 8 {
		goto n
	}
	e = 33
	al = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+al)*e+am)*e+an)*e+ao)*e+ap)*e+aq)*e+ar)*e + as
	v = v + 8
	i = i + -8
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[45]))
	if ac == aE {
		goto p
	}
	m.StepsLeft = b
	return 1
b:
	n = h - l0
	goto l
a:
	G = f + -5
	H = f + -4
q:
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
		goto q
	}
	N = J
	u = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ak != 0 {
		N = P
		u = u + O
		goto r
	}
	h = P
	goto b
k:
	j = l0 + 1
	if j&3 == 0 {
		f = j
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah == 0 {
		h = j
		goto b
	}
	k = l0 + 2
	if k&3 == 0 {
		f = k
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai == 0 {
		h = k
		goto b
	}
	F = 3
	l = l0 + F
	if l&F == 0 {
		f = l
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aj == 0 {
		h = l
		goto b
	}
	s = l0 + 4
	if s&3 != 0 {
		h = s
		goto b
	}
	f = s
	goto a
s:
	if D != 0 {
		goto o
	}
	m.StepsLeft = b
	return 2
n:
	g = l0 - i
	switch R {
	default:
		B = c
	case 1:
		goto t
	case 2:
		W = c
		A = g
		goto d
	case 3:
		goto u
	case 4:
		U = c
		y = g
		goto e
	case 5:
		goto v
	case 6:
		S = c
		w = g
		goto f
	case 7:
		goto w
	}
x:
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	aA = *(*int32)(unsafe.Add(a, _consts[88]))
	aa = Z + (aA|B)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		goto z
	}
	D = 0
A:
	goto s
g:
	az = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	B = X*33 + az
	goto x
d:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	X = W*33 + ay
	Y = A + 1
	goto g
h:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	W = V*33 + ax
	A = z + 1
	goto d
e:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	V = U*33 + aw
	z = y + 1
	goto h
i:
	av = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	U = T*33 + av
	y = x + 1
	goto e
f:
	au = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	T = S*33 + au
	x = w + 1
	goto i
w:
	at = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	S = c*33 + at
	w = l0 - i + 1
	goto f
t:
	X = c
	Y = g
	goto g
u:
	V = c
	z = g
	goto h
v:
	T = c
	x = g
	goto i
z:
	o = Z + ab
	aB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aB != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if C == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aC != n {
		goto c
	}
	m.StepsLeft = b - 1
	aD = Fn7207(m, C+16, l0, n)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		D = o
		goto A
	}
c:
	aa = o + 12
	goto y
p:
	if l1 == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	aG = *(*int32)(unsafe.Add(a, _consts[90]))
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	q = aG
	E = aH
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto D
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if aI == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aJ != ad {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aK + 1
	ae = r
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aP)+80)) = ae
B:
	m.StepsLeft = b
	return 0
D:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aN = Fn4845(m, aM, ac)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto F
	}
	ae = aN
	goto E
j:
	q = q + (aF<<1&8 ^ 24)
	E = E + -1
	goto C
F:
	m.StepsLeft = b
	return 0
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, aw, ax, ay, c, az, P, aA, aB, aC, r, aD, s, aE, Q, t int32
	var aF, E, g, R, S, T, U, F, V, W, X, G, Y, Z, aG, k int32
	var aa, aH, aI, aJ, ab, aK, aL, aM, l, H, ac, I, ad, u, ae, J int32
	var af, v, ag, ah, K, ai, w, aj, e, d, f, n, aN, x, y, L int32
	var N, ak, al, am, an, O, o, p, q, h, i, j, z, A, ao, ap int32
	var aq, ar, as, at, B, C, aO, aP, D int32
	var au int64
	_ = aP
	if l2 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn5420(m, 128)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	c = av
j:
	az = 8
	P = 0
	base.MemoryFill(m, c+az, P, int32(120))
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(base.B2i32(l2 != P))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aA = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if aB != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 4
k:
	if l2 == 0 {
		goto h
	}
	if l2&3 == 0 {
		g = l2
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aC != 0 {
		goto l
	}
	aa = l2 - l2
m:
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	aI = Fn4866(m, l2, aa, c, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	if aI != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	ax = Fn5398(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		c = ax
		goto j
	}
e:
	m.StepsLeft = b
	return 0
h:
	if l2 != 0 {
		goto n
	}
	ab = 11157668
o:
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	aL = Fn4845(m, c, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	l = c + 58
	H = 15
	if (l3^l)&3 == 0 {
		goto p
	}
	o = l
	p = l3
	q = H
f:
	if q == 0 {
		B = o
		C = p
		goto g
	}
	h = o
	i = p
	j = q
b:
	z = h
	A = i
	ao = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ap)
	if ap == 0 {
		B = z
		C = A
		goto g
	}
	aq = 1
	ar = z + aq
	as = A + aq
	at = ao + -1
	if at != 0 {
		z = ar
		A = as
		ao = at
		goto q
	}
	B = ar
	C = as
g:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aO)
	m.StepsLeft = b - 1
	aP = Fn7221(m, C)
	a = m.M
	b = m.StepsLeft
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
	m.StepsLeft = b
	return c
c:
	aa = k - l2
	goto m
a:
	R = g + -5
	S = g + -4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	F = S + T
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = F
		goto r
	}
	X = U
	G = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aG != 0 {
		X = Z
		G = G + Y
		goto s
	}
	k = Z
	goto c
l:
	r = l2 + 1
	if r&3 == 0 {
		g = r
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD == 0 {
		k = r
		goto c
	}
	s = l2 + 2
	if s&3 == 0 {
		g = s
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		k = s
		goto c
	}
	Q = 3
	t = l2 + Q
	if t&Q == 0 {
		g = t
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aF == 0 {
		k = t
		goto c
	}
	E = l2 + 4
	if E&3 != 0 {
		k = E
		goto c
	}
	g = E
	goto a
n:
	ab = 11157672
	goto o
p:
	if l3&3 == 0 {
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	if ac != 0 {
		goto u
	}
	h = l
	i = l3
	j = H
	goto b
d:
	if n == 0 {
		B = e
		C = d
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN == 0 {
		o = e
		p = d
		q = f
		goto f
	}
	if uint32(f) < 4 {
		o = e
		p = d
		q = f
		goto f
	}
	x = e
	y = d
	L = f
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = -2139062144
	if (16843008-N|N)&ak != ak {
		h = x
		i = y
		j = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	al = 4
	am = x + al
	an = y + al
	O = L + -4
	if 3 < uint32(O) {
		x = am
		y = an
		L = O
		goto v
	}
	o = am
	p = an
	q = O
	goto f
t:
	e = l
	d = l3
	f = H
	n = 1
	goto d
u:
	I = c + 59
	ad = 14
	u = l3 + 1
	if u&3 == 0 {
		e = I
		d = u
		f = ad
		n = 1
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ae)
	if ae == 0 {
		h = I
		i = u
		j = ad
		goto b
	}
	J = c + 60
	af = 13
	v = l3 + 2
	if v&3 == 0 {
		e = J
		d = v
		f = af
		n = 1
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ag)
	if ag == 0 {
		h = J
		i = v
		j = af
		goto b
	}
	ah = 3
	K = c + 61
	ai = 12
	w = l3 + ah
	if w&ah == 0 {
		e = K
		d = w
		f = ai
		n = 1
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aj)
	if aj == 0 {
		h = K
		i = w
		j = ai
		goto b
	}
	e = c + 62
	d = l3 + 4
	f = 11
	n = 1
	goto d
}
func Fn2941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var L, aZ, ah, ai, v, a0, aj, c, n, i, ak, a1, w, al, am, x int32
	var a2, y, an, ao, z, a3, A, ap, aq, ar, B, a4, as, j, d, e int32
	var a5, N, V, a6, at, au, av, W, X, O, q, r, P, aw, a7, ax int32
	var ay, az, Y, aA, aB, aC, aD, a8, f, o, k, aE, a9, C, aF, aG int32
	var D, ba, E, aH, aI, F, bb, G, aJ, aK, aL, H, bc, aM, l, g int32
	var h, bd, Q, Z, be, aN, aO, aP, aa, ab, R, s, t, S, aQ, bf int32
	var aR, u, bg, ac, ad, ae, aS, aT, aU, aV, aW, af, bh, I, T, ag int32
	var U, bi, aX, p, J, bj, bk, bl, bm, aY, K int32
	L = 0
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	ai = aZ - ah
	if uint32(ai) < uint32(l1) {
		goto p
	}
	v = l1
q:
	if uint32(v) <= uint32(l2) {
		K = L
		goto c
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	aj = a0 + ah
	c = aj + l2
	if l4 != 1 {
		goto r
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	i = v - l2
	ak = 0
	if c&3 == ak {
		goto i
	}
	if i == 0 {
		goto i
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a1 != n&255 {
		goto s
	}
	q = c
	r = i
d:
	P = q
	aw = r
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if a7 != n&255 {
		goto u
	}
	ay = P
v:
	m.StepsLeft = a
	return ay
c:
	m.StepsLeft = a
	return K
p:
	v = ai
	goto q
r:
	az = v - l2
	if uint32(az) < uint32(l4) {
		K = L
		goto c
	}
	Y = aj + v
	if uint32(l4) < 9 {
		goto w
	}
	if 1023 < uint32(az) {
		goto x
	}
w:
	aA = l4 + -2
	aB = 1
	aC = Y - l4
	aD = l4 + -1
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l3+aD))))
	f = c
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aC) < uint32(f) {
		K = L
		goto c
	}
	o = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	k = aC + aB - f
	aE = 0
	if f&3 == aE {
		goto j
	}
	if k == 0 {
		goto j
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if a9 != o&255 {
		goto z
	}
	s = f
	t = k
e:
	S = s
	aQ = t
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bf != o&255 {
		goto B
	}
	u = S
C:
	if u == 0 {
		K = L
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(u+aD))))
	if a8&255 != bg {
		goto k
	}
	ac = 0
	if aA == ac {
		af = ac
		goto l
	}
	ad = l3 + aB
	ae = u + 1
	aS = aA
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if aT != aU {
		goto E
	}
	aV = 1
	aW = aS + -1
	if aW != 0 {
		ad = ad + aV
		ae = ae + aV
		aS = aW
		goto D
	}
	af = ac
l:
	if af != 0 {
		goto k
	}
	m.StepsLeft = a
	return u
f:
	ay = 0
	goto v
a:
	if j == 0 {
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if a5 == n&255 {
		X = d
		O = e
		goto m
	}
	if uint32(e) < 4 {
		X = d
		O = e
		goto m
	}
	N = d
	V = e
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(N)))
	at = a6 ^ n&255*16843009
	au = -2139062144
	if (16843008-at|at)&au != au {
		q = N
		r = V
		goto d
	}
	av = N + 4
	W = V + -4
	if 3 < uint32(W) {
		N = av
		V = W
		goto F
	}
	X = av
	O = W
m:
	if O == 0 {
		goto f
	}
	q = X
	r = O
	goto d
i:
	j = base.B2i32(i != ak)
	d = c
	e = i
	goto a
s:
	w = i + -1
	al = 0
	am = base.B2i32(w != al)
	x = c + 1
	if x&3 == al {
		j = am
		d = x
		e = w
		goto a
	}
	if w == 0 {
		j = am
		d = x
		e = w
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if a2 == n&255 {
		q = x
		r = w
		goto d
	}
	y = i + -2
	an = 0
	ao = base.B2i32(y != an)
	z = c + 2
	if z&3 == an {
		j = ao
		d = z
		e = y
		goto a
	}
	if y == 0 {
		j = ao
		d = z
		e = y
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if a3 == n&255 {
		q = z
		r = y
		goto d
	}
	A = i + -3
	ap = 0
	aq = base.B2i32(A != ap)
	ar = 3
	B = c + ar
	if B&ar == ap {
		j = aq
		d = B
		e = A
		goto a
	}
	if A == 0 {
		j = aq
		d = B
		e = A
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if a4 == n&255 {
		q = B
		r = A
		goto d
	}
	as = i + -4
	j = base.B2i32(as != 0)
	d = c + 4
	e = as
	goto a
u:
	ax = aw + -1
	if ax != 0 {
		P = P + 1
		aw = ax
		goto t
	}
	goto f
x:
	bh = m.G0
	I = bh - 1024
	m.G0 = I
	if uint32(Y-c) <= uint32(l4+-1) {
		goto g
	}
	T = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T != 1024 {
		goto H
	}
	ag = l3
	U = l4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U == 0 {
		goto J
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	*(*int32)(unsafe.Add(b, uint32(I+bi<<2))) = U
	ag = ag + 1
	U = U + -1
	goto I
h:
	u = 0
	goto C
b:
	if l == 0 {
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if bd == o&255 {
		ab = g
		R = h
		goto n
	}
	if uint32(h) < 4 {
		ab = g
		R = h
		goto n
	}
	Q = g
	Z = h
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = *(*int32)(unsafe.Add(b, uint32(Q)))
	aN = be ^ o&255*16843009
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		s = Q
		t = Z
		goto e
	}
	aP = Q + 4
	aa = Z + -4
	if 3 < uint32(aa) {
		Q = aP
		Z = aa
		goto K
	}
	ab = aP
	R = aa
n:
	if R == 0 {
		goto h
	}
	s = ab
	t = R
	goto e
j:
	l = base.B2i32(k != aE)
	g = f
	h = k
	goto b
z:
	C = k + -1
	aF = 0
	aG = base.B2i32(C != aF)
	D = f + 1
	if D&3 == aF {
		l = aG
		g = D
		h = C
		goto b
	}
	if C == 0 {
		l = aG
		g = D
		h = C
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ba == o&255 {
		s = D
		t = C
		goto e
	}
	E = k + -2
	aH = 0
	aI = base.B2i32(E != aH)
	F = f + 2
	if F&3 == aH {
		l = aI
		g = F
		h = E
		goto b
	}
	if E == 0 {
		l = aI
		g = F
		h = E
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bb == o&255 {
		s = F
		t = E
		goto e
	}
	G = k + -3
	aJ = 0
	aK = base.B2i32(G != aJ)
	aL = 3
	H = f + aL
	if H&aL == aJ {
		l = aK
		g = H
		h = G
		goto b
	}
	if G == 0 {
		l = aK
		g = H
		h = G
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bc == o&255 {
		s = H
		t = G
		goto e
	}
	aM = k + -4
	l = base.B2i32(aM != 0)
	g = f + 4
	h = aM
	goto b
B:
	aR = aQ + -1
	if aR != 0 {
		S = S + 1
		aQ = aR
		goto A
	}
	goto h
k:
	f = u + 1
	goto y
E:
	af = aT - aU
	goto l
L:
	K = aY
	goto c
o:
	m.G0 = I + 1024
	goto L
g:
	aY = 0
	goto o
H:
	*(*int32)(unsafe.Add(b, uint32(I+T))) = l4 + 1
	T = T + 4
	goto G
J:
	aX = Y - l4
	p = c
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aX) < uint32(p) {
		goto g
	}
	J = 0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l4 == J {
		aY = p
		goto o
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(l3+J))))
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(p+J))))
	if bj == bk {
		J = J + 1
		goto N
	}
	if p == aX {
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(p+l4))))
	bm = *(*int32)(unsafe.Add(b, uint32(I+bl<<2)))
	p = p + bm
	goto M
}
func Fn2947(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, j, y, z, A, k, B, C, l, f, n, o, p int32
	var g, D, q, r, h, i, E, F, d, e, G, H, I, s, t, u int32
	_, _ = E, H
	v = m.G0
	c = v - 8192
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if x != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	y = Fn2933(m, l0, 9, j, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	k = Fn2908(m, l0, A, 0, 2, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	l = C
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l - f
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto d
	}
	p = o
e:
	m.StepsLeft = a - 1
	g = Fn2725(m, k+f, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	if q < g {
		goto f
	}
	r = q
g:
	h = r + f
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if g < 1 {
		goto h
	}
	if uint32(h) < uint32(i) {
		l = i
		f = h
		goto c
	}
h:
	m.StepsLeft = a - 1
	E = Fn2910(m, l0, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = h
i:
	m.G0 = c + 8192
	m.StepsLeft = a
	return u
b:
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn2930(m, l0, c, 8192)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e < 1 {
		goto k
	}
	m.StepsLeft = a - 1
	H = Fn2725(m, c, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		d = e + d
		goto j
	}
a:
	m.StepsLeft = a
	return 0
d:
	p = n
	goto e
f:
	r = g
	goto g
k:
	if d != 0 {
		goto l
	}
	s = e
m:
	if e != 0 {
		goto n
	}
	t = d
o:
	u = t
	goto i
l:
	s = d
	goto m
n:
	t = s
	goto o
}
func Fn3007(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, f, l, n, g, o, p, d, q, r, h, s, t, u int32
	var e, v, w, i, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if l&64 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, f)
		a = m.M
		b = m.StepsLeft
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3009(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5251(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e == 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, e)
		a = m.M
		b = m.StepsLeft
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if x&2 == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, c)
		a = m.M
		b = m.StepsLeft
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3026(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, s, i, j, k, c, t, u, l, n, o, p, v, w, d int32
	var x, f, y, z, g, A, e, B, C, q, D, E int32
	h = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if r&8 == h {
		i = h
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = s
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if t == k {
		l = k
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+200))
	l = u
e:
	if j != 0 {
		goto f
	}
	n = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = c + 48
	v = *(*int32)(unsafe.Add(a, uint32(c)+216))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if w&4 != 0 {
		goto h
	}
	g = p
b:
	m.StepsLeft = b - 1
	Fn4818(m, g, l, v, l1, j, n, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	q = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
f:
	n = l0 + 48
	goto g
h:
	m.StepsLeft = b - 1
	d = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.MemoryCopy(m, d, p, int32(152))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if y&64 != 0 {
		g = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	g = d
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn3150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, f, g, h, i, j, q, e, k, r, d, s, t, u, v int32
	var l, w, x, n, y, z, o, A, B, C, D, E int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&65280 == 0 {
		d = l1
		goto c
	}
	if h&255 != 10 {
		e = l1
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		d = j
		goto c
	}
	e = j
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	d = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn4818(m, w, l0, x, n, l, c, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3143(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, e, l, n, o, p, q, d, f, r, s, t, u, h, g int32
	var v, w, x, i, y, z, A, B, j int32
	_ = A
	k = m.G0
	c = k - 16
	m.G0 = c
	if l1 != 0 {
		j = 0
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn5393(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0+-24)))
	m.StepsLeft = a - 1
	Fn5199(m, e, n, 80, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+-28)))
	q = *(*int32)(unsafe.Add(b, uint32(l0+-32)))
	d = q
	f = p * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		j = e
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(d+16)))
	m.StepsLeft = a - 1
	t = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	h = 3
	g = s << (uint(h) % 32)
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = v + 1
	m.StepsLeft = a - 1
	Fn3483(m, c, 8392762, h, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d+9))))
	if x == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	y = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = y + 1
e:
	m.StepsLeft = a - 1
	Fn3484(m, c, 8479432, 5, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn5241(m, e, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	d = d + 24
	f = f + -24
	goto c
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
}
func Fn3229(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, p, q, r, s, l, f, d, g, n, t int32
	var u, v, w, o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < 2 {
		goto b
	}
	i = h << 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto e
	}
	e = i + -4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if c&1 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&512 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 512
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
c:
	l = e + -4
	if l != 0 {
		e = l
		goto f
	}
b:
	m.StepsLeft = b
	return
e:
	f = i + -4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(j+f)))
	if d&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&512 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g | 512
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g&128 != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if t == 1478 {
		goto a
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
a:
	o = f + -4
	if o != 0 {
		f = o
		goto g
	}
	goto b
d:
	m.StepsLeft = b
	return
}
func Fn3235(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, i, u, e, j, v, w, x, c, f, k, l, n, o, g int32
	var p, q, r, y, z, s, h, A, B, C int32
	_ = z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = t
	i = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = i + u + 3
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if j != 0 {
		d = j
		i = e
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn5415(m, e<<4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = x
	f = e
	k = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = 4
	o = v + (f-l)<<(uint(n)%32)
	g = o + -48
	p = l + 3
	q = p << (uint(n) % 32)
	if q == 0 {
		goto d
	}
	base.MemoryCopy(m, g, c, q)
d:
	*(*int32)(unsafe.Add(a, uint32(o+-16))) = k
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if y&4 == 0 {
		goto e
	}
	z = 312
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	h = *(*int32)(unsafe.Add(a, uint32(s)+8))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[95])) = A
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, _consts[96])) = B
	*(*int32)(unsafe.Add(a, _consts[94])) = h
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	if r != 0 {
		c = r
		f = f - p
		k = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	goto f
}
func Fn3241(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, g, l, n, o, p, e, q, f, r, h, s, t, i int32
	var u, v, w, j, x, y int32
	_, _ = s, u
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if d == 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch o {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	i = p
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	u = Fn5239(m, i, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	j = w + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	y = x | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(y)
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5199(m, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	s = Fn5239(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = e
	i = e
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = l0
	j = 1
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn3299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, g, n, o, p, q, h, e, r, s, d, t, f, u int32
	var v, w, i, x, j, y, z int32
	_ = v
	k = m.G0
	c = k - 336
	m.G0 = c
	m.StepsLeft = a - 1
	Fn3298(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 8
	n = 0
	base.MemoryFill(m, c+g, n, int32(328))
	o = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 8416158, g, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	m.StepsLeft = a - 1
	e = Fn3526(m, c+8, h, 32768)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	d = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 8424487, 22, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	v = Fn222(m, e+300, d, f, base.B2i32(u != 2), f, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	j = x + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
b:
	z = 0
	*(*int32)(unsafe.Add(b, _consts[98])) = e
	m.G0 = c + 336
	m.StepsLeft = a
	return z
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3310(m *base.Module, l0 int32, l1 int32) {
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
	if j == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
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
	Fn5351(m, f, 8397725, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if p&2 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn4805(m)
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
	Fn5351(m, 0, 8391962, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto c
g:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3323(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, j, k, g, h, i, r, d, s, t, e, u int32
	var v, l, w, x, y, f, z, A int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn3462(m, o, 8447984, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto d
	}
	k = 11252760
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g != 0 {
		goto f
	}
	d = 0
c:
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503264, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&64 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
g:
	l = 0
	m.StepsLeft = b - 1
	Fn5351(m, l, 8415872, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 1 {
		d = i
		goto c
	}
	if i != 0 {
		d = i
		goto c
	}
j:
	k = g + 32
	goto e
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn3325(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, z, r, c, s, t, u, A, B, v, C, f, g, h int32
	var i, D, E, w, F, G, x, j, k, l, H, d, n, y, e, I int32
	var J int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o) < 2 {
		goto h
	}
	p = 1
	q = 0
	m.StepsLeft = b - 1
	Fn3420(m, q, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = 0
	f = r
	g = p
	h = q
	i = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, g, i, 0, h, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if y == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503205, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	if G != 0 {
		goto d
	}
	x = 11252760
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	if j != 0 {
		goto k
	}
	d = 0
g:
	if d == 0 {
		goto e
	}
	n = d
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if w != 0 {
		n = w
		goto b
	}
	goto f
h:
	if o == 0 {
		goto f
	}
	c = l0 + 48
	s = 30
	t = 9
	u = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch A + -6 {
	case 0:
		goto m
	default:
		f = c
		g = t
		h = s
		i = u
		goto c
	case 2:
		goto l
	}
a:
	m.StepsLeft = b
	return
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	v = Fn4823(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if v != 0 {
		n = v
		goto b
	}
	f = c
	g = t
	h = s
	i = u
	goto c
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 1 {
		d = l
		goto g
	}
	if l != 0 {
		d = l
		goto g
	}
n:
	x = j + 32
	goto j
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, o, H, p, q, I, r, s, t, J, K, L, N int32
	var u, d, O, P, Q, g, v, w, R, S, h, i, T, x, j, y int32
	var e, f, U, z, V, W, A, k, B, l, n, C, X, Y, Z, D int32
	var aa, ab, ac, ad int32
	_ = R
	E = m.G0
	c = E - 16
	m.G0 = c
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch F + -6 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 10 {
		r = l1
		s = p
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	s = I
m:
	t = s & 255
	switch t {
	case 0:
		u = 8464064
		goto e
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	N = Fn3416(m, t)
	a = m.M
	b = m.StepsLeft
	d = N
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	v = g + 84
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 0 {
		h = w
		goto q
	}
	m.StepsLeft = b - 1
	R = Fn5285(m, l2)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = S
q:
	i = *(*int32)(unsafe.Add(a, uint32(v)+16))
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(i+(T|h)<<2)))
	if x == -1 {
		goto g
	}
	j = i + x
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y == l2 {
		l = j
		goto h
	}
	e = j
	f = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if U != h {
		goto d
	}
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if z != V {
		goto d
	}
	m.StepsLeft = b - 1
	W = Fn7207(m, f+16, l2+16, z)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		l = e
		goto h
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto g
	}
	k = i + A
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if B != l2 {
		e = k
		f = B
		goto r
	}
	l = k
h:
	n = l
s:
	if n == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if X&4 == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if Y != g {
		goto i
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	g = Q
	goto f
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn4823(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if o != 0 {
		g = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
c:
	m.StepsLeft = b
	return
e:
	d = u
	goto b
o:
	u = 8477836
	goto e
n:
	d = 8481809
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = L + 16
	goto b
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z != 8 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, l2, 2, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
g:
	n = 0
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, n, o, p, h, i, q, r, s, e, g, t int32
	var u, j, v int32
	k = m.G0
	b = k - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l2
	g = d
b:
	m.StepsLeft = c - 1
	Fn3336(m, l0, l1, g)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != b+16 {
		goto d
	}
	j = e
e:
	m.StepsLeft = c - 1
	Fn5095(m, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+16)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = b + 16
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f&65280 == 0 {
		h = f
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = p
g:
	if h&255 == 6 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		e = b + 16
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	q = Fn3454(m, b+16, b+12, 2)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = b + 16
	g = s
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn3341(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, n, o, p, h, i, q, r, s, e, g, t int32
	var u, j, v int32
	k = m.G0
	b = k - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = l1
	g = d
b:
	m.StepsLeft = c - 1
	Fn3340(m, l0, g, 1, 8, 3)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != b+16 {
		goto d
	}
	j = e
e:
	m.StepsLeft = c - 1
	Fn5095(m, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+16)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = b + 16
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f&65280 == 0 {
		h = f
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = p
g:
	if h&255 == 6 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		e = b + 16
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	q = Fn3454(m, b+16, b+12, 1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = b + 16
	g = s
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn3351(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, e, s, f, t, g int32
	var u, v, d, w, x int32
	var y, z int64
	_, _ = l, p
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if k == 0 {
		goto d
	}
	l = 480
	n = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	y = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	p = 11252960
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	if base.B2i32(q == 0) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
a:
	m.StepsLeft = b
	return
e:
	r = 11252944
	m.StepsLeft = b - 1
	e = Fn93(m, r)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto g
	}
	f = -1
h:
	*(*int32)(unsafe.Add(a, _consts[102])) = f
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = t + -1
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	if 1 <= g {
		goto i
	}
	d = 0
j:
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[100])) = w
	*(*int64)(unsafe.Add(a, _consts[106])) = z
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = x + -1
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s
	goto h
i:
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	d = u + v*(g+-1)
	goto j
}
func Fn3362(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, G, H, I, J, K, q, L, N, c, O, j, P, k int32
	var Q, r, l, R, n, e, s, t, u, v, o, w, x, y, p, z int32
	var A, S, h, f, i, T, B, C, U, g, V, W, X, Y, D int32
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	G = Fn3462(m, F, 8446267, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G == -1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	q = Fn5264(m, 11252012, K)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto e
	}
	c = 0
f:
	if c == 0 {
		goto g
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O != 0 {
		goto h
	}
	f = c - c
i:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	C = i + 16
	if f == B {
		goto j
	}
	base.MemoryCopy(m, C, c, f)
j:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(U)
	D = i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	g = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = Y
	D = g
	goto k
e:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c = N
	goto f
b:
	f = h - c
	goto i
a:
	s = e + -5
	t = e + -4
l:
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
		goto l
	}
	y = v
	p = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S != 0 {
		y = A
		p = p + z
		goto m
	}
	h = A
	goto b
h:
	j = c + 1
	if j&3 == 0 {
		e = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
		h = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Q == 0 {
		h = k
		goto b
	}
	r = 3
	l = c + r
	if l&r == 0 {
		e = l
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R == 0 {
		h = l
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		h = n
		goto b
	}
	e = n
	goto a
}
func Fn3390(m *base.Module, l0 int32, l1 int32) {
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
	if y == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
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
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d = *(*int32)(unsafe.Add(a, _consts[109]))
	if h == d {
		j = d
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn5173(m, h, d)
	a = m.M
	b = m.StepsLeft
	if B&1 != 0 {
		goto f
	}
	i = 11250216
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+108))
	m.StepsLeft = b - 1
	G = Fn3563(m, j, D, F, 1, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if k == 1 {
		goto c
	}
	if k == 6 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e = *(*int32)(unsafe.Add(a, _consts[109]))
	if l == e {
		o = e
		goto h
	}
	m.StepsLeft = b - 1
	J = Fn5173(m, l, e)
	a = m.M
	b = m.StepsLeft
	if J&1 != 0 {
		goto i
	}
	n = 11250216
j:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(N)+108))
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn3557(m, o, L, p+16, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	if q == f {
		s = f
		goto k
	}
	m.StepsLeft = b - 1
	R = Fn5173(m, q, f)
	a = m.M
	b = m.StepsLeft
	if R&1 != 0 {
		goto l
	}
	r = 11250216
m:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+104))
	m.StepsLeft = b - 1
	W = Fn3563(m, s, T, V, 1, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	switch Y + -1 {
	case 0, 3:
		goto b
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	g = *(*int32)(unsafe.Add(a, _consts[109]))
	if t == g {
		v = g
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn5173(m, t, g)
	a = m.M
	b = m.StepsLeft
	if aa&1 != 0 {
		goto o
	}
	u = 11250216
p:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ab
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	w = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	Fn3557(m, v, ac, w+16, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	i = 11250092
	goto g
i:
	n = 11250092
	goto j
l:
	r = 11250092
	goto m
o:
	u = 11250092
	goto p
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[99]))
	if f != 0 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	u = Fn5311(m, c+28, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
	i = 8581403
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if e != 0 {
		goto g
	}
	j = 8581403
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if e != 0 {
		goto i
	}
	k = 8581403
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	m.StepsLeft = b - 1
	Fn5351(m, l0, 8430089, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	if l&128 == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		h = g
		goto l
	}
	m.StepsLeft = b - 1
	s = Fn4802(m, f)
	a = m.M
	b = m.StepsLeft
	h = s
l:
	m.StepsLeft = b - 1
	t = Fn4808(m, h, l1)
	a = m.M
	b = m.StepsLeft
	e = t
	goto d
e:
	i = 8563825
	goto f
g:
	j = 8564965
	goto h
i:
	k = e
	goto j
k:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if 5 < uint32(e) {
		goto e
	}
	if e != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn3442(m, 8472906, l2)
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
		goto g
	}
f:
	m.StepsLeft = b - 1
	Fn5114(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = 1
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	f = 0
	goto d
e:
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
	if g != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
h:
	f = base.B2i32(g == 0)
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[99]))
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
b:
	m.StepsLeft = b - 1
	ai = Fn3460(m, l0, h, c+28, 0)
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
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if e == d {
		h = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if U&1 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if v != 0 {
		goto k
	}
	B = 0
l:
	if B != 0 {
		h = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[99]))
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
	o = Fn4802(m, n)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ab + -1 {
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
	r = *(*int32)(unsafe.Add(a, _consts[99]))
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
	s = Fn4802(m, r)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch af + -1 {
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
	Fn5345(m, u, 8562855, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = g
	goto l
j:
	z = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(f == d)
	if f == d {
		g = A
		goto a
	}
	if f != 0 {
		z = f
		goto q
	}
	g = A
	goto a
k:
	w = v + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w + -1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		g = y
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+284))
	W = *(*int32)(unsafe.Add(a, uint32(V+j)))
	if W != d {
		w = k
		j = j + 4
		goto r
	}
	g = y
	goto a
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
func Fn3481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, j, Q, k, R, v, l, S, p, e, w, x, y, z int32
	var q, A, B, C, r, D, E, T, h, f, i, U, F, G, V, H int32
	var s, W, I, n, X, t, u, J, o, g, Y, K, L, Z, N, d int32
	var aa, ab, ac, ad, ae int32
	_, _ = ab, ad
	O = m.G0
	c = O - 32
	m.G0 = c
	if l3&3 == 0 {
		e = l3
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if P != 0 {
		goto g
	}
	f = l3 - l3
h:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	G = i + 16
	if f == F {
		goto i
	}
	base.MemoryCopy(m, G, l3, f)
i:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < s {
		goto d
	}
	if 47 < s {
		goto j
	}
	if s != 45 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((W+-58)&255) < 246 {
		goto d
	}
j:
	I = c + 28
	n = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	t = base.B2i32(X == 45)
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1+t))))
	if uint32(l2) < 2 {
		goto k
	}
	if u == 48 {
		d = n
		goto a
	}
k:
	J = l2 - t
	if 10 < J {
		d = n
		goto a
	}
	if u < 51 {
		goto l
	}
	if J == 10 {
		d = n
		goto a
	}
l:
	o = t + 1
	g = u + -48
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	if l2 != o {
		goto n
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y != 45 {
		goto o
	}
	K = 0
	if g+-1 < K {
		d = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0 - g
f:
	d = 1
a:
	if d == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ab = Fn5242(m, H, aa, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	f = h - l3
	goto h
b:
	w = e + -5
	x = e + -4
q:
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
		goto q
	}
	C = z
	r = q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if T != 0 {
		C = E
		r = r + D
		goto r
	}
	h = E
	goto c
g:
	j = l3 + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		h = j
		goto c
	}
	k = l3 + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R == 0 {
		h = k
		goto c
	}
	v = 3
	l = l3 + v
	if l&v == 0 {
		e = l
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if S == 0 {
		h = l
		goto c
	}
	p = l3 + 4
	if p&3 != 0 {
		h = p
		goto c
	}
	e = p
	goto b
e:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	ad = Fn5232(m, H, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	goto p
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	N = (Z + -48) & 255
	if 9 < uint32(N) {
		d = n
		goto a
	}
	o = o + 1
	g = g*10 + N
	goto m
o:
	L = 0
	if g < L {
		d = L
		goto a
	}
	goto f
	goto f
}
func Fn3601(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, e, g, s, t, h, f, u, v, i int32
	var w, d, j, x, k, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	p = Fn3602(m, n, o, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 1 {
		goto c
	}
	e = 16384
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t + f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s + f
	m.StepsLeft = b - 1
	Fn5343(m, e, 8523254, c+f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = h
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	if j&128 == 0 {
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
	e = 8192
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 16
	m.StepsLeft = b - 1
	Fn5343(m, e, 8523286, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = i
	goto f
g:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, g, k, h, l, n, c, o, p, q int32
	var r int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l3 != 2 {
		goto d
	}
	e = d & 255
	if uint32(e) < 3 {
		f = 1
		goto e
	}
	if e != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	f = base.B2i32(uint32(j) < 3)
e:
	if l2 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if g&33554431 == 0 {
		goto a
	}
	if g&128 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3628(m, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	if l2 == 0 {
		goto a
	}
	h = d & 255
	if h == 10 {
		goto a
	}
	if h != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if l&2 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3629(m, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn3630(m, c+24, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
}
func Fn3647(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, e, c, v, w, h, x, y, i, g, j, z, k, l, d, n int32
	var o, p, q, r, s, t, u, A int32
	var B int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if v&1 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + c*28
c:
	h = f << 4
	x = *(*int32)(unsafe.Add(a, uint32(e)+44))
	y = *(*int32)(unsafe.Add(a, uint32(e)+56))
	i = x + y
	if i != c {
		goto d
	}
	g = l0 + h + 41
	j = c - f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if z != 0 {
		goto a
	}
	k = j + 1
	if k != 0 {
		g = g + -16
		j = k
		goto e
	}
b:
	m.StepsLeft = b
	return
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A | 524288
	goto b
d:
	l = c - f
	d = l0 + h
	n = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + (i-c)<<4
	p = 40
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = r
	s = 32
	B = *(*int64)(unsafe.Add(a, uint32(d+s)))
	*(*int64)(unsafe.Add(a, uint32(o+s))) = B
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	t = r | n
	u = l + 1
	if u != 0 {
		l = u
		d = d + -16
		n = t
		goto f
	}
	if t&65280 == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3664(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) == base.B2i32(j < g) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3664(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) == base.B2i32(j < g) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn3664(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) == base.B2i32(j < g) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3670(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) == base.B2i32(j < g) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3670(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) == base.B2i32(j < g) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn3670(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) == base.B2i32(j < g) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, d, p, q, r, e, h, i, j, k, s, t, u, v, w int32
	var x, l int32
	var n int64
	var y, z, A, B, f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p + -4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn3675(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_mul(g, f)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q + -4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = y
	g = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.I64_extend_i32_s(h) * base.I64_extend_i32_s(i)
	j = base.I32_wrap_i64(n)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) == j>>31 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.F64_convert_i32_s(u)
	g = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	f = z
	g = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, h, u, i, c, e, j, k, v, l, n, o, w int32
	var x, y, z, p, f, g, A, B, C, q, D, E, F int32
	r = m.G0
	d = r - 16
	m.G0 = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s != 6 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = t
	c = 0
i:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 10 {
		l = l0
		n = j
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = v
j:
	o = n & 255
	switch o {
	case 0:
		p = 8464064
		goto c
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	z = Fn3416(m, o)
	a = m.M
	b = m.StepsLeft
	f = z
a:
	if uint32(e+-132) < 4 {
		g = 8431083
		goto d
	}
	switch e + -85 {
	case 0, 3:
		goto e
	case 1, 2:
		goto f
	default:
	}
	if e == 94 {
		goto e
	}
	if e != 32 {
		goto f
	}
e:
	g = 8431045
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, g, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	if c == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if E == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+F)+8)) = 1
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	h = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		i = h
		c = h
		goto i
	}
g:
	m.StepsLeft = b
	return
c:
	f = p
	goto a
l:
	p = 8477836
	goto c
k:
	f = 8481809
	goto a
m:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = y + 16
	goto a
f:
	g = 8431134
	goto d
}
func Fn3922(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q != 0 {
		f = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 11252440
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 10 {
		goto e
	}
	if n != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3627(m, l, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[110])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = d
f:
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
a:
	m.StepsLeft = b
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + 8
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t == 0 {
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn3917(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = o
	goto f
}
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, d, C, D, E, F, G, H, I, J, c, k, K, r, s int32
	var l, t, h, i, L, u, N, O, v, n, w, o, p, P, Q, e int32
	var R, S, T, x, U, y, V, z, A, j, W, X, q, Y, Z, f int32
	B = m.G0
	g = B - 16
	m.G0 = g
	d = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C + -4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 6:
		goto l
	}
	m.StepsLeft = b - 1
	G = Fn3622(m, l0, d, g+8, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	switch G + -4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	f = 0
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 == 0 {
		goto o
	}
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
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(k+(K|r)<<2)))
	if s == -1 {
		goto g
	}
	l = k + s
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == c {
		o = l
		goto h
	}
	h = l
	i = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L != r {
		goto d
	}
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != N {
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn7207(m, i+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		o = h
		goto h
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == -1 {
		goto g
	}
	n = k + v
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != c {
		h = n
		i = w
		goto p
	}
	o = n
h:
	p = o
q:
	if p != 0 {
		f = p
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn3610(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = P
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	d = F + 8
	goto i
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	c = E
	goto f
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto e
m:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = J
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = I
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	p = 0
	goto q
c:
	m.StepsLeft = b - 1
	Y = Fn3608(m, l0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = Y
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = y + (V|e)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != -1 {
		goto s
	}
	q = 0
t:
	if q != 0 {
		f = q
		goto a
	}
	goto c
s:
	j = y + A
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W != e {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if X == 0 {
		q = j
		goto t
	}
u:
	z = j + 12
	goto r
}
func Fn3960(m *base.Module, l0 int32, l1 int32) int32 {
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
	if r != 12 {
		h = c
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 12 {
		i = d
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = w
f:
	m.StepsLeft = b - 1
	Fn3961(m, h, l0+t, i, l1, l0)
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
	k = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, B)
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
	n = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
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
	p = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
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
a:
	m.StepsLeft = b
	return 0
}
func Fn4059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, p, q, D, d, h, E, r, s, i, t, f, g, F, u int32
	var G, H, v, j, w, k, x, e, I, l, J, K, y, L, N, O int32
	var z, P, n, Q, o, R, S, c, A, T int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if p != 0 {
		z = p
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[111]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h+(E|r)<<2)))
	if s == -1 {
		goto b
	}
	i = h + s
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == d {
		k = i
		goto c
	}
	f = i
	g = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if F != r {
		goto a
	}
	if g == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != G {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn7207(m, g+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		k = f
		goto c
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto b
	}
	j = h + v
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != d {
		f = j
		g = w
		goto g
	}
	k = j
c:
	x = k
h:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if l&1 == 0 {
		y = l
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(J+l)))
	y = K
i:
	if y != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3646(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = e
	z = e
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[96]))
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(n) <= uint32(Q-o) {
		goto j
	}
	m.StepsLeft = b - 1
	R = Fn3574(m, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	c = R
	A = 262144
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
b:
	x = 0
	goto h
e:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[95])) = o + n
	c = o
	A = 0
	goto k
}
func Fn4065(m *base.Module, l0 int32, l1 int32) int32 {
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
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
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
a:
	m.StepsLeft = b - 1
	v = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return v
e:
	if c == 0 {
		goto a
	}
	if e&65280 == 0 {
		f = d
		goto c
	}
	if e&255 == 10 {
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if o&4097 != 0 {
		h = d
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&-1008 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
b:
	m.StepsLeft = b
	return 0
c:
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	goto a
d:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	f = h
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if s == 0 {
		f = j
		goto c
	}
	h = j
	goto d
}
func Fn4081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, g, h, q, c, i, r, s, j, t, u, d, v, w, k int32
	var l, x, f, y, n, z, o, A, B int32
	var C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g != 12 {
		c = e
		i = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	c = h
	i = q
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&255 != 10 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u
d:
	l = r + s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
		C = *(*int64)(unsafe.Add(a, uint32(c)))
		w = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		k = d
		goto d
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn4082(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn3655(m, l0+4, n, e+12, o+p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = r
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 10 {
		goto d
	}
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
e:
	m.StepsLeft = b - 1
	d = Fn5391(m)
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
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	j = l1 + 28
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w
	goto f
}
func Fn4149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, h, i, j, e, t, u, v, f, w, c, k, l int32
	var x, y, z, A, B, n, C, D, g, E, o, F, p, G, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s + -8 {
	case 0:
		j = d
		goto c
	default:
	case 2:
		goto f
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I + 28
e:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l, k, 0)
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
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	f = Fn5118(m, e)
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
	k = f
	goto e
h:
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
c:
	e = l0 + q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = u
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if i != 8 {
		goto h
	}
	j = h + 8
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn4150(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q != 0 {
		d = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = 11252440
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch s + -8 {
	case 0:
		k = e
		goto c
	default:
	case 2:
		goto f
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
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
	o = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	f = Fn5118(m, d)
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
h:
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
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
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	l = u
	goto d
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if j != 8 {
		goto h
	}
	k = i + 8
	goto c
}
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, c, t, u, g, h, i, v, j, k, w, l, n, o, x int32
	var y, z, A, p, e, B, C, q, D, E, F, r, G, H, I, f int32
	var J int64
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 7 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + u
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	if h&65280 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	f = l1 + 28
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 10 {
		l = c
		n = j
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = w
g:
	o = n & 255
	switch o {
	case 0:
		p = 8464064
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
	A = Fn3416(m, o)
	a = m.M
	b = m.StepsLeft
	e = A
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = q
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+12)) = -1
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	if E == q {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = F
	goto a
c:
	e = p
	goto b
i:
	p = 8477836
	goto c
h:
	e = 8481809
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = z + 16
	goto b
d:
	m.StepsLeft = b
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if G != 1 {
		f = r
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn3659(m, l0, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	f = H
	goto a
}
func Fn4192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 12 {
		i = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4191(m, i, l0+s, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 12 {
		i = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4212(m, i, l0+s, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 12 {
		i = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4294(m, i, l0+s, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, c, q, r, s, t, u, v, w, x, y, z, A, B int32
	var f, i, j, C, k, g, l, D, E, F, G, h, H, I, J, K int32
	var L, d, N, O, P, n int32
	o = m.G0
	e = o - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q {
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
	if i != 10 {
		k = f
		g = i
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	g = C
l:
	l = g & 255
	if l != 0 {
		goto m
	}
	h = 8464064
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8489454, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = P
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
b:
	if d == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = O + 28
	goto n
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	K = Fn4429(m, I, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto b
f:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	if B != 0 {
		goto d
	}
	f = 11252440
	goto k
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto e
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	x = Fn4427(m, v, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = Fn4430(m, r, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		d = t
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	if l == 8 {
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		E = *(*int32)(unsafe.Add(a, uint32(D)+16))
		F = *(*int32)(unsafe.Add(a, uint32(E)+4))
		h = F + 16
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn3416(m, g&255)
	a = m.M
	b = m.StepsLeft
	h = G
	goto c
}
func Fn4436(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, G, n, e, H, i, h, f, I, J, o, K, L, p int32
	var j, q, N, r, s, g, t, u, v, w, x, y, z, A, O, P int32
	var B, k, C, D, l, Q, R, E, S int32
	var T int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) <= uint32(H) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if I&1 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J + f*28
d:
	o = i << 4
	K = *(*int32)(unsafe.Add(a, uint32(h)+44))
	L = *(*int32)(unsafe.Add(a, uint32(h)+56))
	p = K + L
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N != 0 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	E = R
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return S | 1
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if P&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
	goto a
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O | 524288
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
	T = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = T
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
func Fn4510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, i, j, k, z, A, e, h, l, B, c, n, o, p, C int32
	var q, r, s, D, E, F, G, t, f, H, I, J, u, K, v, L int32
	var N, g, O, P, w, Q, x int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k != 0 {
		e = j
		h = k
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	e = 11252440
	h = A
e:
	switch h&255 + -8 {
	case 0:
		u = e
		goto c
	default:
		c = e
		n = h
	case 2:
		goto f
	}
g:
	if n&255 == 8 {
		u = c
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		q = c
		r = o
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = C
h:
	s = r & 255
	switch s {
	case 0:
		t = 8464064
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
	G = Fn3416(m, s)
	a = m.M
	b = m.StepsLeft
	f = G
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8431018, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = J
l:
	m.G0 = d + 16
	m.StepsLeft = b
	return x
b:
	m.StepsLeft = b
	return 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + K
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	g = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		w = 6
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	w = 262
m:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = Q + 28
	goto l
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	c = l + 8
	n = B
	goto g
d:
	f = t
	goto a
j:
	t = 8477836
	goto d
i:
	f = 8481809
	goto a
k:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = F + 16
	goto a
}
func Fn4551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, g, c, q, h, d, i, r, f, s, t, j, u, v, k int32
	var w, l, x, y, z, A, n, B, o int32
	var C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g != 10 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if uint32(q) <= 1 {
		goto f
	}
	h = c + 8
	d = c
	i = c + 16
g:
	C = *(*int64)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + r
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	j = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5410(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if x != 1 {
		o = l
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = b
	return y
d:
	m.StepsLeft = b
	return o
c:
	o = l1 + 28
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	n = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5410(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto c
e:
	if uint32(g) < 2 {
		goto c
	}
	h = e
	d = 0
	i = e + 8
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, g, s, t, u, v, h, i, w, j, c, k, l, n int32
	var x, f, o, y, d, z, p, A, B int32
	var C int64
	q = m.G0
	e = q - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = r & -4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
a:
	m.StepsLeft = b - 1
	i = Fn3625(m, e+12, g, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if i != 0 {
		goto f
	}
	j = 11252440
g:
	c = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto c
	}
	if k&255 != 10 {
		f = c
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if x == 0 {
		d = n
		goto c
	}
	f = n
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	d = f
c:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(p))) = C
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return B + 28
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(v+g+4)))
	if h != 0 {
		c = h
		goto h
	}
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(u&15+-1) {
		goto a
	}
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	j = i
	goto g
}
func Fn4598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, c, v, w, g, x, y, e, z, A, B, k, l, C int32
	var n, o, p, D, E, F, G, q, f, H, I, h, i, J, j, K int32
	var r, L, s, N, O, P int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v + -8 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 10 {
		n = c
		o = k
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = C
i:
	p = o & 255
	switch p {
	case 0:
		q = 8464064
		goto b
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	G = Fn3416(m, p)
	a = m.M
	b = m.StepsLeft
	f = G
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8457621, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = 0
	i = l0 + I
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if K == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return P + 28
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		h = 6
		i = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	h = 262
	i = g
	goto d
b:
	f = q
	goto a
k:
	q = 8477836
	goto b
j:
	f = 8481809
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = F + 16
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn4610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, c, r, f, g, s, h, t, i, u, v, w, d, x, y int32
	var j, z, k, l, A, n, B, o, p, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r + -7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4608(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
g:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	if x == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
b:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	v = Fn4607(m, u, e, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto g
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s == 7 {
		i = g
		goto b
	}
	h = g
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = k
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b - 1
	C = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
d:
	m.StepsLeft = b
	return o
j:
	if d != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if d == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if A != 1 {
		o = l
		goto d
	}
	p = l
	goto c
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if B == 1 {
		p = n
		goto c
	}
	o = n
	goto d
}
func Fn4616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, c, s, f, g, t, h, u, i, v, w, x, d, y int32
	var z, j, A, k, l, B, n, C, o, p, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s + -7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4608(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
g:
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	if y == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
b:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	w = Fn4607(m, v, e, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto g
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t == 7 {
		i = g
		goto b
	}
	h = g
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = k
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b - 1
	D = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	m.StepsLeft = b
	return o
j:
	if d != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if d == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if B != 1 {
		o = l
		goto d
	}
	p = l
	goto c
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if C == 1 {
		p = n
		goto c
	}
	o = n
	goto d
}
func Fn4623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, e, f, s, g, h, i, j, t, u, v, c, w, x, k int32
	var y, l, n, z, o, A, p, q, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 10 {
		g = d
		h = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = s
d:
	i = h & 255
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i == t {
		goto e
	}
	c = 0
a:
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	if w == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x
e:
	if !(4 <= uint32(i)) {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn5164(m, g, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto a
	}
g:
	m.StepsLeft = b
	return 0
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k == 18 {
		goto h
	}
	if k == 34 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = l
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b - 1
	B = Fn3659(m, l0, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	m.StepsLeft = b
	return B
c:
	m.StepsLeft = b
	return p
i:
	if c != 0 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
h:
	if c == 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
j:
	l = 3
	goto k
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if z != 1 {
		p = n
		goto c
	}
	q = n
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if A == 1 {
		q = o
		goto b
	}
	p = o
	goto c
}
func Fn4700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 == 0 {
		goto d
	}
	if h != 2 {
		goto e
	}
	c = l0 + d
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 7 {
		j = 0
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if j == 0 {
		goto g
	}
	m.StepsLeft = b
	return l1 + 56
d:
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto h
	}
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
e:
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
h:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if C != 1 {
		o = n
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn3659(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	o = D
i:
	m.StepsLeft = b
	return o
}
func Fn4701(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 == 0 {
		goto d
	}
	if h != 2 {
		goto e
	}
	c = l0 + d
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 7 {
		j = 0
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if j != 0 {
		goto g
	}
	m.StepsLeft = b
	return l1 + 56
d:
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto h
	}
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
e:
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
h:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if C != 1 {
		o = n
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn3659(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	o = D
i:
	m.StepsLeft = b
	return o
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, a, d, k, l, n, e, f, o, g, h, p, i, q, r int32
	j = m.G0
	a = j - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 48
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l4
	if l3 != 0 {
		goto c
	}
	d = a + 80
d:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l6
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	m.StepsLeft = c - 1
	k = Fn4816(m, a+32, a+12)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[16]))
	if n != 0 {
		goto b
	}
	e = 8581403
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == 0 {
		g = e
		h = e
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = o + 16
	h = 8550478
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a))) = g
	i = 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = p + i
	m.StepsLeft = c - 1
	Fn5345(m, i, 8426689, a)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = l3
	goto d
b:
	if l3 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn5095(m, a+80)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	m.G0 = a + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if uint32(g+o<<3) <= uint32(e) {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	q = Fn4903(m, c, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	e = e + 8
	goto d
e:
	if l2 != 0 {
		goto f
	}
	d = c
b:
	m.StepsLeft = a - 1
	k = Fn4903(m, l0, d, 0)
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
	n = x + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto c
	}
	if l&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
f:
	h = 1
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn5301(m, 8563934, h, c+16, s, 8563825, h)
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
	j = u + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		d = f
		goto b
	}
	if i&128 != 0 {
		m.StepsLeft = a - 1
		Fn7239(m, c)
		b = m.M
		a = m.StepsLeft
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
	goto b
c:
	m.StepsLeft = a
	return k
g:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4916(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, e, f, k, l, g, h, i, n, o, p, q, r int32
	j = m.G0
	c = j - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[114]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&16785408 != 8192 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f+-6))))
	if k&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4917(m, 0, f+-16, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(g)
	if l0 == 0 {
		h = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	h = 4
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if e&4096 != 0 {
		goto e
	}
	i = 62
f:
	m.StepsLeft = b - 1
	n = Fn4918(m, 0, i, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	p = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = 201
		*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(r)
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	i = 111
	goto f
}
func Fn4947(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, h, i, j, k, f, l, n, o, p, q, r, s, g int32
	var t, u, v int32
	_ = l
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch e + -68 {
	case 0:
		goto e
	case 1, 2:
		goto d
	case 3:
		goto f
	default:
	}
	if e != 132 {
		goto d
	}
	c = 0
	d = l0 + 12
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(h) <= uint32(c) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn4947(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = c + 1
	d = d + 4
	goto g
a:
	m.StepsLeft = a
	return
c:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if g == 281 {
		goto a
	}
	if g == 542 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, _consts[115])))
	if t != 1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, _consts[116])))
	if u&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8388628, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn4949(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
f:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[117])) = p
	m.StepsLeft = a - 1
	Fn4948(m, 0, l0, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, _consts[117])) = r
	goto c
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[117])) = k
	f = 0
	m.StepsLeft = a - 1
	l = Fn4946(m, f, l0, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, _consts[117])) = o
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, s, j, t, u, v, w, x, y, z, A, c, B, C, D int32
	var E, g, h, k, l, n, o, p, q, F, G, H, I, J, f, K int32
	var L, N, r, O, d int32
	i = -1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if s != 64 {
		d = i
		goto c
	}
	j = e + 8
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if t != 6 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn4884(m, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
e:
	m.StepsLeft = a - 1
	B = Fn4908(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = i
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, _consts[118])))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E != 20 {
		goto b
	}
	g = c + 16
	h = 8443680
	k = 20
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
	q = 0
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
	I = Fn4965(m, c)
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
	r = N + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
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
	w = *(*int32)(unsafe.Add(b, _consts[119]))
	m.StepsLeft = a - 1
	x = Fn5123(m, j)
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
	if A == 0 {
		c = z
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	q = l - n
	goto h
j:
	G = 1
	*(*uint8)(unsafe.Add(b, _consts[118])) = uint8(G)
	goto b
i:
	m.StepsLeft = a - 1
	Fn5342(m, 8192, 8511505, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, d, D, E, F, G int32
	var H, i, I, g, h, j, k, l, n, o, p, J, q, f, e, r int32
	var K, L, s, N, O, P, Q int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4960(m, c+8, u)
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
	if x&255 == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn5046(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	F = Fn4908(m, E)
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
	if H&255 != 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I != 20 {
		goto b
	}
	g = i + 16
	h = 8443680
	j = 20
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if k != l {
		goto i
	}
	n = 1
	o = j + -1
	if o != 0 {
		g = g + n
		h = h + n
		j = o
		goto h
	}
	p = 0
j:
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8511505, 0)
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
	switch l2 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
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
	B = Fn4918(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto f
i:
	p = k - l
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
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, k, l, b, n, o, p, e, f, q, r, g, s, t, d, h int32
	var u, v, w, x, i, y, z int32
	_, _, _, _ = n, p, q, y
	j = l0
	k = l2
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 128
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	p = 132
	e = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[120])) = e
	f = e + 1
	*(*int32)(unsafe.Add(a, _consts[121])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	q = 136
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = c - 1
	g = Fn5417(m, r, f*20)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = g
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	d = g + t*20
	*(*uint8)(unsafe.Add(a, uint32(d+-4))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = o
	if l1 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h&6 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, _consts[114]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+60))
	i = w
c:
	*(*int32)(unsafe.Add(a, uint32(d+-20))) = i
	m.StepsLeft = c - 1
	y = Fn92(m, 11252060, b)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		m.StepsLeft = c
		return
	}
b:
	m.StepsLeft = c
	return
a:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	i = -1
	goto c
}
func Fn5014(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, j, k, B, l, n, o, p, e, q, d, C, r, f int32
	var g, h, D, E, s, t, u, i, v, F, G, H, I, w, J int32
	var x, y int64
	z = m.G0
	c = z - 32
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if A&64 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = j + 4
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	l = k
	n = k + B<<3
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = o + 16
	e = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(q)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != C {
		goto f
	}
	r = q + 16
	if r != p {
		goto g
	}
	i = 0
b:
	if i == 0 {
		goto h
	}
f:
	v = e + 8
	if uint32(v) < uint32(n) {
		e = v
		goto e
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	l = l0
	n = l0 + 8
	goto d
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	m.StepsLeft = b - 1
	F = Fn4900(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	m.StepsLeft = b - 1
	H = Fn4900(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + w
	*(*int32)(unsafe.Add(a, uint32(c))) = H + w
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8432063, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = r
	g = p
	h = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[123]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[123]))))
	if t == u {
		f = f + s
		g = g + s
		h = h + -1
		goto i
	}
	i = t - u
	goto b
j:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn5016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, k, l, e, f, u, v, w, n, d, x, o, g, h, i int32
	var y, z, p, q, r, j, A, B, C int32
	var D, E, s int64
	t = m.G0
	c = t - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k + 16
	e = l0 + 4
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(u+-1) <= uint32(f) {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if v&8 == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	m.StepsLeft = b - 1
	Fn5014(m, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	e = e + 8
	f = f + 1
	goto d
g:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	A = Fn4900(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8405357, c)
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
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d != x {
		goto b
	}
	o = n + 16
	if o != l {
		goto h
	}
	j = 0
c:
	if j == 0 {
		goto g
	}
	goto b
a:
	m.StepsLeft = b
	return
h:
	g = o
	h = l
	i = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[123]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[123]))))
	if q == r {
		g = g + p
		h = h + p
		i = i + -1
		goto i
	}
	j = q - r
	goto c
j:
	j = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, w, b, x, e, f, y, z, A, g, h, i, B, C, D int32
	var j, k, d, l, n, o, p, E, F, G, q, H, I, r, J, K int32
	var L, s, N, O, t int32
	var P int64
	_ = K
	u = l1
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(u)
	x = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(e)
	f = l2 + 8
	if e != 1 {
		goto b
	}
	m.StepsLeft = c - 1
	y = Fn4920(m, f)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l3 == 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(h)
	i = l3 + 8
	if h != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	B = Fn4920(m, i)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
d:
	if l0 == 0 {
		goto g
	}
	k = 4
	d = b + k
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+44))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = n + o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	if p != o {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[114]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+120))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = F + G<<4
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = P
	r = H
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
g:
	J = 11252352
	m.StepsLeft = c - 1
	K = Fn92(m, J, b+4)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1 <= s {
		goto j
	}
	t = 0
k:
	m.G0 = b + 32
	m.StepsLeft = c
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	g = A
	goto c
a:
	m.StepsLeft = c
	return 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	j = D
	goto f
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = I
	goto i
j:
	N = *(*int32)(unsafe.Add(a, _consts[125]))
	O = *(*int32)(unsafe.Add(a, _consts[126]))
	t = N + O*(s+-1)
	goto k
}
func Fn5086(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, p, e, b, q, r, s, t, u, v, w, x, y, d, z, f int32
	var g, h, A int32
	var i, j, k, l, B, C, D, n, E, F, G, H int64
	_ = A
	o = 0
	p = m.G0
	e = 16
	b = p - e
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	y = m.G0
	d = y - e
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = c - 1
	f = Fn6949(m, z, 1, d+8)
	a = m.M
	c = m.StepsLeft
	if f == o {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
		j = *(*int64)(unsafe.Add(a, uint32(d)+8))
		k = 1000000000
		l = base.I64_div_u_s(j, k)
		*(*int64)(unsafe.Add(a, uint32(b))) = l
		B = j - l*k
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(B)
		h = g
	} else {
		*(*int32)(unsafe.Add(a, _consts[136])) = f
		h = -1
	}
	m.G0 = d + 16
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	D = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	if h != 0 {
		n = 0
	} else {
		n = C*1000000000 + D
	}
	A = 0
	E = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n - E
	F = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = G
	H = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = H
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn5124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, d, e, f, i, j, k, l, n int32
	var o, p, q, r float64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	c = g<<4&240 | h
	switch c + -68 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	switch c + -84 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if c == 119 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn5125(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = b
	return k
c:
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(r, base.F64_convert_i32_s(j))
	m.StepsLeft = b
	return 0
b:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(q, base.F64_convert_i32_s(i))
	m.StepsLeft = b
	return 0
d:
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(p, o)
	m.StepsLeft = b
	return 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = e + d
	if base.B2i32(d < 0) != base.B2i32(f < e) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(e), base.F64_convert_i32_s(d))
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn5126(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return 0
	}
f:
	m.StepsLeft = b
	return 0
}
func Fn5129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, c, d, f, i, j, k, l int32
	var n, o, p, q float64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	e = g<<4&240 | h
	switch e + -68 {
	case 0:
		c = *(*int32)(unsafe.Add(a, uint32(l2)))
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = d - c
		if base.B2i32(0 < c) == base.B2i32(f < d) {
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			m.StepsLeft = b
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		m.StepsLeft = b
		return 0
	case 1:
		p = *(*float64)(unsafe.Add(a, uint32(l2)))
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(i), p)
		m.StepsLeft = b
		return 0
	default:
		switch e + -84 {
		case 0:
			q = *(*float64)(unsafe.Add(a, uint32(l1)))
			j = *(*int32)(unsafe.Add(a, uint32(l2)))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(q, base.F64_convert_i32_s(j))
			m.StepsLeft = b
			return 0
		case 1:
			n = *(*float64)(unsafe.Add(a, uint32(l2)))
			o = *(*float64)(unsafe.Add(a, uint32(l1)))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(o, n)
			m.StepsLeft = b
			return 0
		default:
			m.StepsLeft = b - 1
			k = Fn5130(m, l0, l1, l2)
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
	}
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, d, e, f, g, k, l, n, o int32
	var h int64
	var p, q, r, s float64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	c = i<<4&240 | j
	switch c + -68 {
	case 0:
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = *(*int32)(unsafe.Add(a, uint32(l2)))
		h = base.I64_extend_i32_s(d) * base.I64_extend_i32_s(e)
		f = base.I32_wrap_i64(h)
		if base.I32_wrap_i64(int64(uint64(h)>>32)) == f>>31 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			g = 4
		} else {
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(d), base.F64_convert_i32_s(e))
			g = 5
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		m.StepsLeft = b
		return 0
	case 1:
		r = *(*float64)(unsafe.Add(a, uint32(l2)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(r, base.F64_convert_i32_s(k))
		m.StepsLeft = b
		return 0
	default:
		switch c + -84 {
		case 0:
			s = *(*float64)(unsafe.Add(a, uint32(l1)))
			l = *(*int32)(unsafe.Add(a, uint32(l2)))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(s, base.F64_convert_i32_s(l))
			m.StepsLeft = b
			return 0
		case 1:
			p = *(*float64)(unsafe.Add(a, uint32(l2)))
			q = *(*float64)(unsafe.Add(a, uint32(l1)))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(q, p)
			m.StepsLeft = b
			return 0
		default:
			m.StepsLeft = b - 1
			n = Fn5132(m, l0, l1, l2)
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
	}
}
func Fn5152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e, I, k, o, p, f, q, g, J, r, s, t, u, h, K int32
	var L, v, w, x, N, O, l, n, c, d, y, z, i, A, j, P int32
	var B, C, D, E, Q, R, F, S, T, U, G, V int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I == 6 {
		goto e
	}
	v = e
	w = 0
f:
	m.StepsLeft = b - 1
	x = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = v
	n = x
	c = w
	d = x
g:
	y = 16
	z = l + y
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = n + y
	j = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if z != A {
		goto h
	}
	E = 0
i:
	if c == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	F = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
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
	G = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return E
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = h
	n = O
	c = h
	d = 0
	goto g
d:
	m.StepsLeft = b - 1
	h = Fn5123(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 6 {
		goto j
	}
	v = h
	w = h
	goto f
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == k {
		m.StepsLeft = b
		return 0
	}
	o = 16
	p = e + o
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = k + o
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p != q {
		goto k
	}
	u = 0
l:
	m.StepsLeft = b
	return u
k:
	J = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto m
	}
	r = g
n:
	m.StepsLeft = b - 1
	s = Fn7207(m, p, q, r)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		t = s
		goto o
	}
	t = base.B2i32(uint32(g) < uint32(f)) - J
o:
	u = t
	goto l
m:
	r = f
	goto n
a:
	m.StepsLeft = b
	return 0
h:
	P = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto p
	}
	B = j
q:
	m.StepsLeft = b - 1
	C = Fn7207(m, z, A, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		D = C
		goto r
	}
	D = base.B2i32(uint32(j) < uint32(i)) - P
r:
	E = D
	goto i
p:
	B = i
	goto q
}
func Fn5153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, R, k, w, x, f, y, g, S, z, l, n, o, T, U int32
	var A, B, C, p, h, V, W, D, E, F, X, Y, q, r, c, d int32
	var G, H, i, I, j, Z, J, s, t, u, aa, ab, K, L, N, v int32
	var ac, ad, O, ae, af, ag, P, ah int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Q != 6 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R == 6 {
		goto g
	}
	D = e
	E = 0
h:
	m.StepsLeft = b - 1
	F = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = D
	r = F
	c = E
	d = F
i:
	G = 16
	H = q + G
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	I = r + G
	j = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if H != I {
		goto j
	}
	v = 0
d:
	if c == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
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
	P = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return v
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = h
	r = Y
	c = h
	d = 0
	goto i
f:
	m.StepsLeft = b - 1
	h = Fn5123(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 6 {
		goto k
	}
	D = h
	E = h
	goto h
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == k {
		m.StepsLeft = b
		return 0
	}
	w = 16
	x = e + w
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = k + w
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x != y {
		goto l
	}
	p = 0
e:
	m.StepsLeft = b
	return p
l:
	S = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto m
	}
	z = g
n:
	l = x
	n = y
	o = z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	A = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[123]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[123]))))
	if B == C {
		l = l + A
		n = n + A
		o = o + -1
		goto o
	}
	p = B - C
	goto e
m:
	z = f
	goto n
p:
	p = base.B2i32(uint32(g) < uint32(f)) - S
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	Z = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto q
	}
	J = j
r:
	s = H
	t = I
	u = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	K = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[123]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[123]))))
	if L == N {
		s = s + K
		t = t + K
		u = u + -1
		goto s
	}
	v = L - N
	goto d
q:
	J = i
	goto r
t:
	v = base.B2i32(uint32(j) < uint32(i)) - Z
	goto d
}
func Fn5160(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn5102(m, g, A, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	switch B + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn5115(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if p != g {
		goto g
	}
	i = 0
h:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	u = F + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	if u != 0 {
		goto a
	}
	if t&128 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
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
		goto j
	}
	n = 1
k:
	if base.F64_eq(w, x) != 0 {
		goto l
	}
	o = n
m:
	j = o
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = base.B2i32(l < l0) - base.B2i32(l0 < l)
	goto c
b:
	m.StepsLeft = a
	return 0
j:
	n = -1
	goto k
l:
	o = 0
	goto m
g:
	E = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto n
	}
	q = f
o:
	m.StepsLeft = a - 1
	r = Fn7207(m, p, g, q)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		s = r
		goto p
	}
	s = base.B2i32(uint32(f) < uint32(e)) - E
p:
	i = s
	goto h
n:
	q = e
	goto o
i:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5161(m *base.Module, l0 float64, l1 int32) int32 {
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
	C = Fn5102(m, g, B, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	switch C + -4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn5116(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if q != g {
		goto g
	}
	i = 0
h:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	v = H + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto a
	}
	if u&128 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	w = 0
	j = base.B2i32(w < i) - base.B2i32(i < w)
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
f:
	y = *(*float64)(unsafe.Add(b, uint32(d)))
	if base.F64_lt(l0, y) != 0 {
		goto j
	}
	o = 1
k:
	if base.F64_eq(l0, y) != 0 {
		goto l
	}
	p = o
m:
	j = p
	goto c
e:
	E = *(*int32)(unsafe.Add(b, uint32(d)+12))
	x = base.F64_convert_i32_s(E)
	if base.F64_lt(l0, x) != 0 {
		goto n
	}
	l = 1
o:
	if base.F64_eq(l0, x) != 0 {
		goto p
	}
	n = l
q:
	j = n
	goto c
b:
	m.StepsLeft = a
	return 0
n:
	l = -1
	goto o
p:
	n = 0
	goto q
j:
	o = -1
	goto k
l:
	p = 0
	goto m
g:
	G = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto r
	}
	r = f
s:
	m.StepsLeft = a - 1
	s = Fn7207(m, q, g, r)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		t = s
		goto t
	}
	t = base.B2i32(uint32(f) < uint32(e)) - G
t:
	i = t
	goto h
r:
	r = e
	goto s
i:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, s, l, t, u, v, w, c, n, o int32
	var p, q, f, r, x, y, z, A, B int32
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
	if uint32(i) <= uint32(j) {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[123]))))
	if k == s {
		goto c
	}
	l = e&-8 + 24
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn5420(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	c = t
	n = 150
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	o = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	p = c + 16
	q = d + -16
	if q == o {
		goto g
	}
	base.MemoryCopy(m, p, h, q)
g:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = l0 + f
	if uint32(i) <= uint32(r) {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(y)
	f = f + 1
	goto h
b:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if A&64 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = B + 1
j:
	m.StepsLeft = a
	return l0
c:
	d = d + 1
	goto a
d:
	m.StepsLeft = a - 1
	v = Fn5415(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = v
		n = 22
		goto f
	}
e:
	m.StepsLeft = a
	return 0
i:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p+e))) = uint8(z)
	m.StepsLeft = a
	return c
}
func Fn5185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, s, l, t, u, v, w, c, n, o int32
	var p, q, f, r, x, y, z, A, B int32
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
	if uint32(i) <= uint32(j) {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[141]))))
	if k == s {
		goto c
	}
	l = e&-8 + 24
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn5420(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	c = t
	n = 150
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	o = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	p = c + 16
	q = d + -16
	if q == o {
		goto g
	}
	base.MemoryCopy(m, p, h, q)
g:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = l0 + f
	if uint32(i) <= uint32(r) {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[141]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(y)
	f = f + 1
	goto h
b:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if A&64 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = B + 1
j:
	m.StepsLeft = a
	return l0
c:
	d = d + 1
	goto a
d:
	m.StepsLeft = a - 1
	v = Fn5415(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = v
		n = 22
		goto f
	}
e:
	m.StepsLeft = a
	return 0
i:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p+e))) = uint8(z)
	m.StepsLeft = a
	return c
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var k, d, f, h, g, l, i, b, e, n, o, p, q, j int32
	k = m.G0
	d = k - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2+-1) {
		goto a
	}
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 1024 {
		goto d
	}
	h = l1
	g = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	*(*int32)(unsafe.Add(c, uint32(d+l<<2))) = g
	h = h + 1
	g = g + -1
	goto e
b:
	m.G0 = d + 1024
	m.StepsLeft = a
	return j
a:
	j = 0
	goto b
d:
	*(*int32)(unsafe.Add(c, uint32(d+f))) = l2 + 1
	f = f + 4
	goto c
f:
	i = l3 - l2
	b = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < uint32(b) {
		goto a
	}
	e = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == e {
		j = b
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l1+e))))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(b+e))))
	if n == o {
		e = e + 1
		goto h
	}
	if b == i {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(b+l2))))
	q = *(*int32)(unsafe.Add(c, uint32(d+p<<2)))
	b = b + q
	goto g
}
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var r, d, e, f, k, l, n, o, p, c, h, i, j, s, t, q int32
	var u, v, w, g int32
	r = m.G0
	d = r - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2+-1) {
		g = 0
		goto a
	}
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 1024 {
		goto d
	}
	f = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = -1
	l = f + k
	if k < l {
		goto f
	}
	n = l3
	o = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	c = n - o
	if uint32(c) < uint32(l0) {
		g = p
		goto a
	}
	h = c
	i = l2
	j = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto i
	}
	g = c
a:
	m.G0 = d + 1024
	m.StepsLeft = a
	return g
d:
	*(*int32)(unsafe.Add(b, uint32(d+e))) = l2 + 1
	e = e + 4
	goto c
f:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1+-1+f))))
	*(*int32)(unsafe.Add(b, uint32(d+w<<2))) = f
	f = l
	goto e
b:
	if c == l0 {
		g = p
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c+-1))))
	v = *(*int32)(unsafe.Add(b, uint32(d+u<<2)))
	n = c
	o = v
	goto g
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	q = 1
	if t == s {
		h = h + q
		i = i + -1
		j = j + q
		goto h
	}
	goto b
	goto b
}
func Fn5207(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, s, t, u, v, h, i, w, j, k, l, c int32
	var d, e, x, n, y, o, z, A int32
	var B int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = p << 5
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&128 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn5420(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
d:
	i = g + q<<2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w & -5
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = h + j<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - j<<1
	c = k
	d = l
	e = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(x) <= uint32(d) {
		goto f
	}
	n = 8
	y = *(*int32)(unsafe.Add(a, uint32(e+n)))
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c+o))) = d
	*(*int32)(unsafe.Add(a, uint32(c+n))) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	c = c + 24
	d = d + 1
	e = e + o
	goto e
c:
	m.StepsLeft = b - 1
	u = Fn5415(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		h = u
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn5208(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5219(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, n, c, j, k, o, p, e, f, l, q, r, s, t, d int32
	var g, u int32
	h = *(*int32)(unsafe.Add(a, _consts[142]))
	i = h + l0*12
	n = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = n
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if c == l0 {
			break
		}
		j = c * 12
		k = h + j
		o = *(*int32)(unsafe.Add(a, uint32(k)+8))
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
		p = *(*int32)(unsafe.Add(a, _consts[142]))
		e = p + j
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		if 4294967293 < uint32(f+-1) {
		} else {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
			if l == 255 {
			} else {
				q = l + -1
				*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(q)
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if r == c {
		} else {
			m.StepsLeft = b - 1
			Fn5219(m, c)
			a = m.M
			b = m.StepsLeft
		}
		s = *(*int32)(unsafe.Add(a, _consts[143]))
		if c != s+-1 {
		} else {
			t = *(*int32)(unsafe.Add(a, _consts[142]))
			d = c
			g = c*12 + t + -12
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
				d = d + -1
				g = g + -12
				continue
				break
			}
			*(*int32)(unsafe.Add(a, _consts[143])) = d
		}
		c = o
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0
	m.StepsLeft = b
	return
}
func Fn5223(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, f, h, n, o, i, j, p, c, k, q, r, s, d, g int32
	var t int32
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	e = l + l0*12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f+-1) {
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
		if h == 255 {
		} else {
			n = h + -1
			*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(n)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == l0 {
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[142]))
		j = i + l0*12
		p = *(*int32)(unsafe.Add(a, uint32(j)+8))
		c = p
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if c == l0 {
				break
			}
			k = i + c*12
			q = *(*int32)(unsafe.Add(a, uint32(k)+8))
			*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
			m.StepsLeft = b - 1
			Fn5223(m, c)
			a = m.M
			b = m.StepsLeft
			c = q
			continue
			break
		}
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	}
	r = *(*int32)(unsafe.Add(a, _consts[143]))
	if l0 != r+-1 {
	} else {
		s = *(*int32)(unsafe.Add(a, _consts[142]))
		d = l0
		g = l0*12 + s + -12
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			t = *(*int32)(unsafe.Add(a, uint32(g)))
			if t != 0 {
				break
			}
			d = d + -1
			g = g + -12
			continue
			break
		}
		*(*int32)(unsafe.Add(a, _consts[143])) = d
	}
	m.StepsLeft = b
	return
}
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, r, s, t, u, v, e, f, w, g int32
	var h, c, i, x, j, y, z int32
	var A int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.StepsLeft = b - 1
		n = Fn5286(m, l1+16, l)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&12 == 0 {
		goto a
	}
	if d&8 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if t&64 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v & -17
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e * 24
	c = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = g + (i|x)<<2
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b
	return c
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q) < uint32(r) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn5261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, j, u, v, w, d, g, e, h, k, l, x int32
	var f, i, y, z, A, n, o, p, B, C int32
	var D int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	c = Fn5201(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5205(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = j
	g = t + j<<4
	e = v
	h = w
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if k == 10 {
		goto e
	}
	if k != 0 {
		f = e
		goto a
	}
	o = d
	p = g
f:
	d = o
	g = p
	e = e + (u<<1&8 ^ 24)
	h = h + -1
	goto c
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d - B + C
	m.StepsLeft = b
	return c
a:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		n = i
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	n = A
g:
	D = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = d + 1
	p = g + 16
	goto f
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 1 {
		f = e
		goto a
	}
	f = l + 8
	goto a
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, q, r, K, s, d, t, L, N, O, P, e, Q, R, f int32
	var g, S, u, h, i, j, v, w, x, y, z, k, A, T, B, C int32
	var U, D, l, E, V, W, X, Y, n, Z, F, G, aa, H, o, I int32
	var ab, ac, ad, ae, p, af int32
	J = m.G0
	c = J - 48
	m.G0 = c
	switch l2 + -3 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F != 10 {
		H = l1
		o = F
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	o = aa
j:
	I = o & 255
	if I != 0 {
		goto k
	}
	p = 8464064
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn5353(m, 8430943, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	f = *(*int32)(unsafe.Add(a, uint32(R)+116))
	if l0 == f {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != S {
		goto d
	}
	u = 16
	h = 0
	if g == h {
		k = h
		goto e
	}
	i = l0 + u
	j = f + u
	v = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w != x {
		goto n
	}
	y = 1
	z = v + -1
	if z != 0 {
		i = i + y
		j = j + y
		v = z
		goto m
	}
	k = h
e:
	if k != 0 {
		goto d
	}
l:
	A = 0
	m.StepsLeft = b - 1
	Fn5351(m, A, 8414674, A)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q != 10 {
		s = l1
		d = q
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	d = K
o:
	t = d & 255
	if t != 0 {
		goto p
	}
	e = 8464064
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn5353(m, 8389475, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
p:
	if t == 8 {
		L = *(*int32)(unsafe.Add(a, uint32(s)))
		N = *(*int32)(unsafe.Add(a, uint32(L)+16))
		O = *(*int32)(unsafe.Add(a, uint32(N)+4))
		e = O + 16
		goto f
	}
	m.StepsLeft = b - 1
	P = Fn3416(m, d&255)
	a = m.M
	b = m.StepsLeft
	e = P
	goto f
a:
	m.StepsLeft = b
	return
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B != 10 {
		D = l1
		l = B
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = C + 8
	l = U
q:
	E = l & 255
	if E != 0 {
		goto r
	}
	n = 8464064
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	m.StepsLeft = b - 1
	Fn5353(m, 8430906, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	k = w - x
	goto e
r:
	if E == 8 {
		V = *(*int32)(unsafe.Add(a, uint32(D)))
		W = *(*int32)(unsafe.Add(a, uint32(V)+16))
		X = *(*int32)(unsafe.Add(a, uint32(W)+4))
		n = X + 16
		goto g
	}
	m.StepsLeft = b - 1
	Y = Fn3416(m, l&255)
	a = m.M
	b = m.StepsLeft
	n = Y
	goto g
k:
	if I == 8 {
		ab = *(*int32)(unsafe.Add(a, uint32(H)))
		ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
		p = ad + 16
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn3416(m, o&255)
	a = m.M
	b = m.StepsLeft
	p = ae
	goto c
}
func Fn5435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, d, c, e, f, v, w, x, k, y, l, z, n, o, g int32
	var A, B, h, C, j, i, p, q, D, E, F, G, r, H, I, J int32
	var K, L, s, N int32
	_ = J
	t = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[144]))
	if l0 != 0 {
		goto e
	}
	j = t
	i = 0
f:
	if uint32(l1) <= uint32(i) {
		goto b
	}
	p = l1 - i
	q = *(*int32)(unsafe.Add(a, uint32(c)+148))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(p) <= uint32(q-D) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if E == 0 {
		goto g
	}
b:
	if j == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	Fn5246(m, F, j)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	r = Fn5423(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	J = Fn5239(m, I, int32(uint32(r)>>3), d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = L + (l1 - i)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	m.G0 = d + 16
	m.StepsLeft = b
	return r
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+220))
	f = int32(uint32(l0) >> 3)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v&4 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(w) <= uint32(f) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = x + f<<4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if y != 0 {
		h = k
		goto d
	}
c:
	h = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	j = h
	i = C
	goto f
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = l + (z|f)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	g = l + o
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if A != f {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if B == 0 {
		h = g
		goto d
	}
k:
	n = g + 12
	goto j
g:
	m.StepsLeft = b - 1
	Fn5374(m, c, 8559299, q, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn5437(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, f, l, g, d, n, o, a, p, q, r, h, i, j, s, t int32
	var k int64
	_ = q
	e = 0
	f = 2097152
	l = m.G0
	g = 16
	d = l - g
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	m.StepsLeft = c - 1
	n = Fn7243(m, d+12, f, f)
	b = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.G0 = d + g
	if n != 0 {
		goto b
	}
	a = o
c:
	if a != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = c - 1
	q = Fn7176(m, 8572928, 22, 1, p)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(a)+416)) = 1073741825
	*(*int32)(unsafe.Add(b, uint32(a)+352)) = 1
	h = 0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = 4294967807
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+236)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+228)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(a)+204)) = 9007199256838144
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	i = a + 64
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(a)+224)) = a
	j = a + 304
	base.MemoryFill(m, j, h, int32(48))
	s = *(*int32)(unsafe.Add(b, _consts[145]))
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, j, a+80, 4)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+220)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+212)) = 2147483647
	m.StepsLeft = c
	return i
b:
	a = e
	goto c
a:
	m.StepsLeft = c
	return 0
}
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, d, c, D, h, i, j, o, p, q, r, s, E, F, G, H int32
	var e, f, t, I, J, g, u, K, L, N, O, v, w, k, l, n int32
	var x, y, z, A, B, P int32
	C = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	d = C
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(D) <= uint32(c) {
		goto a
	}
	h = l0
	i = d + 2
	j = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto e
	}
	s = 0
f:
	if s != 0 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1+2))))
	if E == 0 {
		goto h
	}
g:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	d = d + F
	c = c + 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	e = 1
	f = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	g = I<<8 | J
	if uint32(g) < 32 {
		goto k
	}
	u = t
l:
	K = *(*int32)(unsafe.Add(a, uint32(l5)+136))
	*(*int32)(unsafe.Add(a, uint32(l5)+136)) = u | K
	L = *(*int32)(unsafe.Add(a, uint32(l5)+132))
	if uint32(g) <= uint32(L) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+132)) = g
m:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(N) <= uint32(c+e) {
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	v = f + O
	w = v + 2
	k = l0
	l = w
	n = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto o
	}
	B = 0
p:
	if B != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w+l1))))
	if P == 0 {
		e = e + 1
		f = v
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	m.StepsLeft = b
	return 1
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 153
	H = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = l0 - H
	m.StepsLeft = b
	return 0
h:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(c) < uint32(G) {
		goto i
	}
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == p {
		goto q
	}
	if uint32(p) < uint32(o) {
		goto r
	}
	q = -1
s:
	s = q
	goto f
q:
	r = 1
	h = h + r
	i = i + r
	j = j + -1
	goto d
r:
	q = 1
	goto s
k:
	u = t << (uint(g) % 32)
	goto l
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto t
	}
	if uint32(y) < uint32(x) {
		goto u
	}
	z = -1
v:
	B = z
	goto p
t:
	A = 1
	k = k + A
	l = l + A
	n = n + -1
	goto n
u:
	z = 1
	goto v
}
func Fn5582(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, e, k, d, l, f, n, g, o, p, q, r, h, s, t int32
	var u, v, w, x, y, z, i, A int32
	_, _ = q, w
	m.StepsLeft = b - 1
	Fn5199(m, l0, 0, 2740, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	e = *(*int32)(unsafe.Add(a, _consts[147]))
	if e != 0 {
		f = e
		goto d
	}
	k = 0
	m.StepsLeft = b - 1
	d = Fn5463(m, 2741, 2742, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = d
	if d == 0 {
		goto b
	}
	f = d
d:
	n = *(*int32)(unsafe.Add(a, _consts[148]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	g = Fn5464(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = g
	if g == 0 {
		goto b
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[149]))
	if p != 0 {
		goto f
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	h = Fn5465(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = h
	if h == 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	if u == t {
		goto c
	}
b:
	i = 1
	m.StepsLeft = b - 1
	Fn5199(m, 11255184, i, 2743, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	y = Fn5524(m, 32, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = y
	goto b
f:
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	if v != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5615(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, e, g, l, h, f, i, n, t, u, o, v, d, p, q int32
	var w, x, y, r, j, s, z, A int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 16 {
			j = l0 + c
			s = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
			*(*uint8)(unsafe.Add(b, uint32(j+16))) = uint8(s)
			z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
			A = s ^ z
			*(*uint8)(unsafe.Add(b, uint32(j+32))) = uint8(A)
			c = c + 1
			continue
		}
		break
		break
	}
	k = 0
	g = k
	h = k
	e = g
	l = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if 17 < uint32(e&255) {
			break
		}
		f = 0
		i = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if f == 48 {
				break
			}
			n = l0 + f
			t = int32(*(*uint8)(unsafe.Add(b, uint32(i&255)+uint32(_consts[151]))))
			u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
			o = t ^ u
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(o)
			f = f + 1
			i = o
			continue
			break
		}
		g = e + 1
		h = i + e
		e = g
		l = h
		continue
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
		if d == 16 {
			break
		}
		q = l0 + 48 + d
		w = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
		x = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
		y = int32(*(*uint8)(unsafe.Add(b, uint32(x^p&255)+uint32(_consts[151]))))
		r = w ^ y
		*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(r)
		d = d + 1
		p = r
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var k, a, l, s, b, e, f, g, n, c, h, i, o, j, p, q int32
	var t, r, u int32
	_ = s
	k = l0 + l2&-8
	a = l2 & 7
	l = a << 3
	s = base.B2i32(uint32(a) < 4)
	if uint32(a) < 4 {
		b = l1 << (uint(l) % 32)
	} else {
		b = 0
	}
	e = (int32(uint32(b)>>1)^b)&572662306*3 ^ b
	f = (int32(uint32(e)>>2)^e)&202116108*5 ^ e
	g = (int32(uint32(f)>>4)^f)&15728880*17 ^ f
	n = (int32(uint32(g)>>8)^g)&65280*257 ^ g
	if uint32(a) < 4 {
		c = 0
	} else {
		c = l1 << (uint(l+-32) % 32)
	}
	h = (int32(uint32(c)>>1)^c)&572662306*3 ^ c
	i = (int32(uint32(h)>>2)^h)&202116108*5 ^ h
	o = 4
	j = (int32(uint32(i)>>(uint(o)%32))^i)&15728880*17 ^ i
	p = (int32(uint32(j)>>8)^j)&65280*257 ^ j
	q = 16
	t = *(*int32)(unsafe.Add(d, uint32(k)))
	*(*int32)(unsafe.Add(d, uint32(k))) = n&65535 | p<<(uint(q)%32) ^ t
	r = l0 + (l2|o)&-4
	u = *(*int32)(unsafe.Add(d, uint32(r)))
	*(*int32)(unsafe.Add(d, uint32(r))) = int32(uint32(n)>>(uint(q)%32)) | p&-65536 ^ u
	return
}
func Fn5640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, d, c, e, n, o, f, p, q, r, g, s, t, u, h int32
	var v, w, x, y, z, i, j, k, l, A, C, D int32
	B = m.G0
	b = B - 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l4 == 0 {
	} else {
		base.MemoryCopy(m, b+8+l3, l2, l4)
	}
	d = 3
	c = l0 + l1<<(uint(d)%32)
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = 1
	o = 572662306
	f = (int32(uint32(e)>>(uint(n)%32))^e)&o*d ^ e
	p = 2
	q = 202116108
	r = 5
	g = (int32(uint32(f)>>(uint(p)%32))^f)&q*r ^ f
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(g)>>(uint(s)%32))^g)&t*u ^ g
	v = 8
	w = 65280
	x = 257
	y = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	z = 16
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = (int32(uint32(i)>>(uint(n)%32))^i)&o*d ^ i
	k = (int32(uint32(j)>>(uint(p)%32))^j)&q*r ^ j
	l = (int32(uint32(k)>>(uint(s)%32))^k)&t*u ^ k
	A = (int32(uint32(l)>>(uint(v)%32))^l)&w*x ^ l
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y<<(uint(z)%32) | A&65535 ^ C
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y&-65536 | int32(uint32(A)>>(uint(z)%32)) ^ D
	return
}
func Fn5641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, g, e, h, q, r, s, i, t, u, v, j, w, x, k int32
	var f, y, z, A, B, l, n, o, p, C, E, D, F int32
	b = l0
	d = l1
	g = l2 + -1
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if g < 0 {
			break
		}
		e = 4
		h = *(*int32)(unsafe.Add(a, uint32(d+e)))
		q = 1
		r = 572662306
		s = 3
		i = (int32(uint32(h)>>(uint(q)%32))^h)&r*s ^ h
		t = 2
		u = 202116108
		v = 5
		j = (int32(uint32(i)>>(uint(t)%32))^i)&u*v ^ i
		w = 15728880
		x = 17
		k = (int32(uint32(j)>>(uint(e)%32))^j)&w*x ^ j
		f = 8
		y = 65280
		z = 257
		A = (int32(uint32(k)>>(uint(f)%32))^k)&y*z ^ k
		B = 16
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		n = (int32(uint32(l)>>(uint(q)%32))^l)&r*s ^ l
		o = (int32(uint32(n)>>(uint(t)%32))^n)&u*v ^ n
		p = (int32(uint32(o)>>(uint(e)%32))^o)&w*x ^ o
		C = (int32(uint32(p)>>(uint(f)%32))^p)&y*z ^ p
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = A<<(uint(B)%32) | C&65535 ^ E
		D = b + e
		F = *(*int32)(unsafe.Add(a, uint32(D)))
		*(*int32)(unsafe.Add(a, uint32(D))) = A&-65536 | int32(uint32(C)>>(uint(B)%32)) ^ F
		b = b + f
		d = d + f
		g = g + -1
		continue
		break
	}
	m.StepsLeft = c
	return
}
func Fn5643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var D, d, e, f, l, a, b, g, n, o, p, q, r, s, t, u int32
	var h, v, w, x, i, y, z, A, B, C, j, k int32
	D = m.G0
	d = 16
	e = D - d
	f = 3
	l = l0 + l1<<(uint(f)%32)
	a = *(*int32)(unsafe.Add(c, uint32(l)+4))
	b = 8
	g = *(*int32)(unsafe.Add(c, uint32(l)))
	n = int32(uint32(g) >> (uint(d) % 32))
	o = 65280
	p = (int32(uint32(a)>>(uint(b)%32)) ^ n) & o
	q = p<<(uint(b)%32) ^ (a&-65536 | n)
	r = q ^ p
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(r)>>(uint(s)%32))^q)&t*u ^ r
	v = 2
	w = 202116108
	x = 5
	i = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	y = 1
	z = 572662306
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = (int32(uint32(i)>>(uint(y)%32))^i)&z*f ^ i
	A = (g ^ a<<(uint(b)%32)) & o
	B = A<<(uint(b)%32) ^ (a<<(uint(d)%32) | g&65535)
	C = B ^ A
	j = (int32(uint32(C)>>(uint(s)%32))^B)&t*u ^ C
	k = (int32(uint32(j)>>(uint(v)%32))^j)&w*x ^ j
	*(*int32)(unsafe.Add(c, uint32(e)+8)) = (int32(uint32(k)>>(uint(y)%32))^k)&z*f ^ k
	if l4 == 0 {
	} else {
		base.MemoryCopy(m, l2, e+8+l3, l4)
	}
	return
}
func Fn5644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	g := m.M
	var c, d, h, e, f, a, i, o, p, q, r, s, t, u, v, j int32
	var w, x, y, k, z, A, B, C, D, E, l, n int32
	c = l0
	d = l1
	h = l2 + -1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h < 0 {
			break
		}
		e = 4
		f = *(*int32)(unsafe.Add(g, uint32(c+e)))
		a = 8
		i = *(*int32)(unsafe.Add(g, uint32(c)))
		o = 16
		p = int32(uint32(i) >> (uint(o) % 32))
		q = 65280
		r = (int32(uint32(f)>>(uint(a)%32)) ^ p) & q
		s = r<<(uint(a)%32) ^ (f&-65536 | p)
		t = s ^ r
		u = 15728880
		v = 17
		j = (int32(uint32(t)>>(uint(e)%32))^s)&u*v ^ t
		w = 2
		x = 202116108
		y = 5
		k = (int32(uint32(j)>>(uint(w)%32))^j)&x*y ^ j
		z = 1
		A = 572662306
		B = 3
		*(*int32)(unsafe.Add(g, uint32(d+e))) = (int32(uint32(k)>>(uint(z)%32))^k)&A*B ^ k
		C = (i ^ f<<(uint(a)%32)) & q
		D = C<<(uint(a)%32) ^ (f<<(uint(o)%32) | i&65535)
		E = D ^ C
		l = (int32(uint32(E)>>(uint(e)%32))^D)&u*v ^ E
		n = (int32(uint32(l)>>(uint(w)%32))^l)&x*y ^ l
		*(*int32)(unsafe.Add(g, uint32(d))) = (int32(uint32(n)>>(uint(z)%32))^n)&A*B ^ n
		c = c + a
		d = d + a
		h = h + -1
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, t, C, D, u, E, F, l, n, c, e, f, o, p, g int32
	var j, v, w, h, x, d, y, q, r, i, s, z, k, G int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if B != 0 {
		goto a
	}
	t = 1
	C = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	u = int32(uint32(D) >> 3)
	E = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	m.StepsLeft = a - 1
	Fn5639(m, l0, t, E)
	b = m.M
	a = m.StepsLeft
	if base.I32_extend8_s(t) < 0 {
		goto e
	}
	n = u + -1
b:
	m.StepsLeft = a - 1
	Fn5639(m, l0, 128, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(l0)+204)) = 4294967296
a:
	c = int32(uint32(A) >> 3)
	e = l1
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(f) {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	p = l2 - f
	if uint32(p) < uint32(c) {
		goto d
	}
	if o != c {
		goto d
	}
	g = e
	j = 0 - f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2+j) < uint32(c) {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5646(m, l0, 24)
	b = m.M
	a = m.StepsLeft
	v = int32(uint32(c) >> 3)
	m.StepsLeft = a - 1
	Fn5644(m, l0, g, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5643(m, l0, v, g+c&-8, 0, c&7)
	b = m.M
	a = m.StepsLeft
	g = g + c
	j = j - c
	goto g
e:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	l = u + -1
	if F != l {
		n = l
		goto b
	}
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	n = l
	goto b
f:
	m.StepsLeft = a
	return 0
d:
	if o != c {
		h = o
		goto i
	}
	m.StepsLeft = a - 1
	Fn5646(m, l0, 24)
	b = m.M
	a = m.StepsLeft
	w = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = w
	h = w
i:
	x = c - h
	if uint32(p) < uint32(x) {
		goto j
	}
	d = x
k:
	if h != 0 {
		goto l
	}
	y = int32(uint32(d) >> 3)
	m.StepsLeft = a - 1
	Fn5644(m, l0, e, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5643(m, l0, y, e+d&-8, 0, d&7)
	b = m.M
	a = m.StepsLeft
m:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = G + d
	e = e + d
	f = d + f
	goto c
h:
	e = g
	f = 0 - j
	goto c
j:
	d = p
	goto k
l:
	q = e
	r = int32(uint32(h) >> 3)
	i = d
	s = h & 7
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto m
	}
	z = 8 - s
	if uint32(z) < uint32(i) {
		goto o
	}
	k = i
p:
	m.StepsLeft = a - 1
	Fn5643(m, l0, r, q, s, k)
	b = m.M
	a = m.StepsLeft
	q = q + k
	r = r + 1
	i = i - k
	s = 0
	goto n
o:
	k = z
	goto p
}
func Fn5712(m *base.Module, l0 int32, l1 int32) {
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
	if t == 0 {
	} else {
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
			if d == 0 {
				break
			}
			l = 32
			n = *(*int32)(unsafe.Add(a, uint32(l1+73+d+l)))
			*(*int32)(unsafe.Add(a, uint32(f+d+l))) = n
			o = l1 + d + 64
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
			break
		}
		m.StepsLeft = b - 1
		Fn5711(m, l1, f)
		a = m.M
		b = m.StepsLeft
		m.G0 = f + 32
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn5711(m, l1, c)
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
	Fn5711(m, l1, c)
	a = m.M
	b = m.StepsLeft
	e = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 32 {
			break
		}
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
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn5754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, w, o, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, J, b, f, g, h, i, j, k, l, c int64
	var O, K, d, L, P, q, N int32
	r = 0
	O = m.G0
	K = 16
	d = O - K
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	L = l1 + K
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(L)+8))
	q = base.I32_wrap_i64(t) & 15
	if q == 0 {
		x = n
		y = s
	} else {
		N = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(L)))
		if uint32(q) < 9 {
			w = n
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-N)) % 64))
		} else {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-N)) % 64))
			w = (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459 ^ n
			o = u
		}
		x = w
		y = (int64(uint64(o*-8663945395140668459)>>33)|o*-8601547726154366976)*5545529020109919103 ^ s
	}
	z = base.I64_extend_i32_u(P)
	A = x ^ z
	p = y ^ z + A
	B = p + A
	e = 33
	C = -49064778989728563
	D = (int64(uint64(B)>>(uint(e)%64)) ^ B) * C
	E = -4265267296055464877
	F = (int64(uint64(D)>>(uint(e)%64)) ^ D) * E
	G = int64(uint64(F)>>(uint(e)%64)) ^ F
	H = (int64(uint64(p)>>(uint(e)%64)) ^ p) * C
	I = (int64(uint64(H)>>(uint(e)%64)) ^ H) * E
	J = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J + G
	b = *(*int64)(unsafe.Add(a, uint32(d)))
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&i<<(uint(j)%64) | b&k<<(uint(l)%64)) | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))&i | (int64(uint64(b)>>(uint(h)%64))&g | int64(uint64(b)>>(uint(f)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&i<<(uint(j)%64) | c&k<<(uint(l)%64)) | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))&i | (int64(uint64(c)>>(uint(h)%64))&g | int64(uint64(c)>>(uint(f)%64))))
	m.G0 = d + 16
	return
}
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, d, l, b, n, o, p, q, r, s, t, u, f, g, h, i int32
	var j, k, v, y, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch d + -73 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	l = 2
	switch d + -81 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	switch d + -105 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	switch d + -113 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	b = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = (b + -1) & o
	if p != 0 {
		goto e
	}
	q = n
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + o
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(b) < uint32(r) {
		goto g
	}
	s = b
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	t = e + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((u+-48)&255) <= 9 {
		goto i
	}
	w = 1
	x = t
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.StepsLeft = c
	return w
a:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 8
	goto b
c:
	b = 4
	goto b
e:
	q = b - p
	goto f
g:
	s = r
	goto h
i:
	g = n
	i = t
	k = u
	f = g
	h = i
	j = k
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 9 < uint32((j+-48)&255) {
		w = f
		x = h
		goto j
	}
	v = h + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	g = f*10 + j&255 + -48
	i = v
	k = y
	f = g
	h = i
	j = k
	goto k
}
func Fn5858(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, f, r, s, t, u, v, w, g, d, h, i, x, e int32
	var j, y, z, A, B, k, C, D, E, F, G, H, I, J, K, l int32
	var L, n, N, o int32
	_ = u
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5857(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = l0 + -12
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	u = Fn3385(m, t, 8398112, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn3222(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = -16
	d = c + g
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	i = -8
	x = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	*(*int32)(unsafe.Add(a, uint32(c+i))) = x
	e = c + -12
	m.StepsLeft = b - 1
	j = Fn5831(m, h)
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
	if F == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5416(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return c
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	m.StepsLeft = b - 1
	l = Fn5424(m, 1, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	if n == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, l, n, o)
b:
	m.StepsLeft = b
	return c
}
func Fn5861(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, h, c, o, i, e, f, g, d, p, q, r, s, j, k int32
	var t, u, v, w, x int32
	_ = l
	l = 0
	n = m.G0
	h = 2096
	c = n - h
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, _consts[153]))
	i = *(*int32)(unsafe.Add(b, _consts[154]))
	e = o * 24
	f = i
	g = i + 20
	d = c + 48
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if p == 0 {
		j = d
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = q + 16
	m.StepsLeft = a - 1
	r = Fn534(m, d, c+h-d, 8569409, c+32)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = d + r
d:
	k = 24
	e = e + -24
	f = f + k
	g = g + k
	d = j
	goto b
c:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(t)
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8507718
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8401067
	m.StepsLeft = a - 1
	Fn754(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8423224
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 48
	m.StepsLeft = a - 1
	Fn754(m, 2, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.G0 = c + 2096
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn5931(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, h, o, p, i, q, r, s, t, u, e, v, w int32
	var f, x, d, y, j, z, g, A, B int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto e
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
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n+-16)))
	if c != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	if o == p {
		goto b
	}
g:
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8408976, i)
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
b:
	m.StepsLeft = b
	return
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 2 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if e&1 == 0 {
		f = e
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+e)))
	f = w
h:
	if f != 0 {
		g = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	d = Fn5221(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if j&1 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z+j))) = d
	g = d
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5260(m, A, g, 117)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	g = d
	goto d
}
func Fn5978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, g, h, r, s, i, t, u, v, j, w, x int32
	var y, z, e, A, f, d, B, k, C, l, D, E int32
	_ = x
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto d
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
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(q+-16)))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	if r == s {
		goto a
	}
f:
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	u = Fn5977(m, c, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != -1 {
		goto g
	}
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	x = Fn3405(m, w, j, 8478282, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z != 11 {
		d = 2
		goto c
	}
	e = 3
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	if f == 2 {
		d = e
		goto c
	}
	if f == 65 {
		d = e
		goto c
	}
	if f == 517 {
		d = e
		goto c
	}
	d = 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if B == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5985(m *base.Module, l0 int32, l1 int32) {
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
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if q == r {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 1 {
		goto f
	}
	k = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(int64(uint64(k)>>32)) & -3
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	m.StepsLeft = b - 1
	g = Fn5984(m, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v&64 != 0 {
		goto g
	}
	h = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
f:
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	i = Fn5984(m, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
g:
	h = 6
	goto h
i:
	j = 6
	goto j
}
func Fn6035(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, f, n, o, g, p, q, h, r, s, t, u, v int32
	var w, d, x, i, j, y, z int32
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
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e+-16)))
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if q != 0 {
		goto f
	}
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8453499, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 11 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+32))
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn3466(m, c, t, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if i&65280 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&128 == 0 {
		goto h
	}
	if j&15 != 8 {
		goto i
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn5099(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6062(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn3462(m, E, 8523688, d)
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
	g = *(*int32)(unsafe.Add(a, uint32(H+-16)))
	if g != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	if o == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = *(*int32)(unsafe.Add(a, _consts[155]))
	if I == J {
		goto a
	}
h:
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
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
	q = g + 40
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn5184(m, L, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		h = r
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = P
i:
	i = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i+(Q|h)<<2)))
	if s == -1 {
		goto d
	}
	j = i + s
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == c {
		l = j
		goto e
	}
	e = j
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R != h {
		goto c
	}
	if f == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != S {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn7207(m, f+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		l = e
		goto e
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto d
	}
	k = i + v
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w != c {
		e = k
		f = w
		goto j
	}
	l = k
e:
	x = l
k:
	if x != 0 {
		A = 3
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
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	if B&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	x = 0
	goto k
m:
	z = 3
	goto n
o:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, e, c, p, q, r, f, g, s, t, h, i, u, j int32
	var d, v, w, k int32
	_ = n
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	n = Fn3473(m, l3, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	c = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	f = 6
	*(*int32)(unsafe.Add(a, uint32(e+-8))) = f
	*(*int32)(unsafe.Add(a, uint32(e+-16))) = c
	*(*int32)(unsafe.Add(a, uint32(e+-12))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if s&64 != 0 {
		h = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	h = 262
c:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 == 0 {
		j = l0
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = u
d:
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		k = 6
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	k = 262
e:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = k
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6075(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, e, p, C, D, q, E, F, G, H, I, r, J, s int32
	var t, K, L, f, d, u, N, O, i, j, P, v, k, w, g, h int32
	var Q, x, R, S, y, l, z, n, o, T, U, V int32
	_ = N
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(B+-16)))
	if e != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+16))
	D = *(*int32)(unsafe.Add(a, _consts[155]))
	if C == D {
		goto a
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	G = Fn3462(m, F, 8523688, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == -1 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if I&1 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(J+r)))
	if s == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		f = t
		goto e
	}
j:
	m.StepsLeft = b - 1
	K = Fn3464(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != 0 {
		i = u
		goto k
	}
	m.StepsLeft = b - 1
	N = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = O
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j+(P|i)<<2)))
	if v == -1 {
		goto f
	}
	k = j + v
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == d {
		n = k
		goto g
	}
	g = k
	h = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q != i {
		goto c
	}
	if h == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != R {
		goto c
	}
	m.StepsLeft = b - 1
	S = Fn7207(m, h+16, d+16, x)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		n = g
		goto g
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto f
	}
	l = j + y
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != d {
		g = l
		h = z
		goto l
	}
	n = l
g:
	o = n
m:
	if o != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
b:
	m.StepsLeft = b
	return
d:
	f = e + 128
	goto e
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn6073(m, T, U, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
f:
	o = 0
	goto m
}
func Fn6095(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, k, G, H, l, I, n, J, o, K, g, h, L, p, d int32
	var N, q, r, i, j, s, t, O, P, u, e, v, f, w, Q, x int32
	var y, z, A, R, B, C, D, E, S int32
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(F+-16)))
	if c != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, _consts[16]))
	if k == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(k)+16))
	H = *(*int32)(unsafe.Add(b, _consts[155]))
	if G == H {
		goto b
	}
f:
	l = 0
	m.StepsLeft = a - 1
	Fn5351(m, l, 8408976, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	n = 1
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if J == n {
		goto g
	}
	o = 1
	m.StepsLeft = a - 1
	Fn3420(m, o, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	g = 0
	B = g
	C = g
	D = n
	E = g
h:
	m.StepsLeft = a - 1
	Fn3421(m, D, B, C, 0, E)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if L != 8 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	d = *(*int32)(unsafe.Add(b, uint32(p)+16))
	if d == c {
		x = p
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if N&1 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+268))
	if q != 0 {
		goto k
	}
	w = 0
l:
	if w == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(h)))
	x = Q
i:
	y = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if -1 < y {
		goto m
	}
	z = 3
n:
	if 1073741823 < uint32(y) {
		goto o
	}
	A = 2
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = A
	m.StepsLeft = a
	return
d:
	R = *(*int32)(unsafe.Add(b, uint32(c)+4))
	B = 1
	C = R + 16
	D = 3
	E = h
	goto h
a:
	w = f
	goto l
j:
	u = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(e == c)
	if e == c {
		f = v
		goto a
	}
	if e != 0 {
		u = e
		goto q
	}
	f = v
	goto a
k:
	r = q + 1
	i = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r + -1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		f = t
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+284))
	P = *(*int32)(unsafe.Add(b, uint32(O+i)))
	if P != c {
		r = j
		i = i + 4
		goto r
	}
	f = t
	goto a
m:
	z = 2
	goto n
o:
	A = z
	goto p
}
func Fn6099(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, c, g, o, p, h, q, r, s, t, i, e int32
	var f, u, v, w, x, y, z, A, B, C, D int32
	_ = C
	j = m.G0
	d = j - 16
	m.G0 = d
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
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n+-16)))
	if c != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	if o == p {
		goto b
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn5351(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if r == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	i = 0
	e = i
	f = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(u) <= uint32(f) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+284))
	w = *(*int32)(unsafe.Add(a, uint32(v+e)))
	m.StepsLeft = b - 1
	Fn5906(m, w, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+284))
	A = *(*int32)(unsafe.Add(a, uint32(z+e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	C = Fn5226(m, y, B, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = e + 4
	f = f + 1
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
}
func Fn6138(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, i, t, u, j, v, w, k, x, g, l, y, n, o, p int32
	var q, z, A, B, d, r, C, D, s, E, h, e, F, G, H, I int32
	var J, K, L, N int32
	_ = I
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	if i == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	if t == u {
		goto c
	}
f:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == 2 {
		goto g
	}
	k = 2
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	n = 1
	o = g
	p = g
	q = g
h:
	m.StepsLeft = b - 1
	Fn3421(m, n, o, 0, p, q)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if A == r {
		h = d
		goto b
	}
	if d == 0 {
		goto j
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&4 != 0 {
		h = d
		goto b
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	s = Fn5198(m, r+84, D)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
	e = 0
l:
	if e == 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&16 == 0 {
		goto d
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	I = Fn3385(m, H, 8424327, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	l = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto i
	}
	n = 9
	o = 1
	p = 18
	q = l
	goto h
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn6139(m, e, K, c+8, f+-32, L, l0+64)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
b:
	e = h
	goto l
k:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	h = E
	goto b
}
func Fn6164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, g, h, p, q, i, r, s, t, j, u, v int32
	var d, f, w, e, x, y, z, A, B, C, D int32
	_ = C
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(o+-16)))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = *(*int32)(unsafe.Add(a, _consts[155]))
	if p == q {
		goto b
	}
f:
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	s = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	j = *(*int32)(unsafe.Add(a, _consts[158]))
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = v
	f = u * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if w == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x != 1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if y != g {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5948(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	C = Fn5226(m, A, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	d = d + 24
	f = f + -24
	goto g
}
func Fn6190(m *base.Module, l0 int32, l1 int32) {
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
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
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
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(p+-16)))
	if d != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, _consts[16]))
	if g == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+16))
	r = *(*int32)(unsafe.Add(b, _consts[155]))
	if q == r {
		goto b
	}
f:
	h = 0
	m.StepsLeft = a - 1
	Fn5351(m, h, 8408976, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	t = Fn5200(m)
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
g:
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
	x = Fn205(m, c, i, e, w)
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
	if k == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	A = Fn5228(m, j, k, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	e = e + 1
	f = f + 24
	goto g
h:
	m.StepsLeft = a - 1
	C = Fn5240(m, j, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, w, x, W, X, g, h, Y, y, i, z, e, f, Z int32
	var A, aa, ab, B, j, C, k, D, E, l, c, ac, F, n, o, p int32
	var G, H, I, J, K, q, r, ad, L, s, t, u, N, O, P, Q int32
	var R, v, ae, af, S, ag, ah, ai, aj, ak, al, T int32
	_, _ = W, ai
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = V + 84
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 0 {
		g = x
		goto i
	}
	m.StepsLeft = b - 1
	W = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = X
i:
	h = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h+(Y|g)<<2)))
	if y == -1 {
		goto d
	}
	i = h + y
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if z == l1 {
		k = i
		goto e
	}
	e = i
	f = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Z != g {
		goto a
	}
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A != aa {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn7207(m, f+16, l1+16, A)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		k = e
		goto e
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == -1 {
		goto d
	}
	j = h + B
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if C != l1 {
		e = j
		f = C
		goto j
	}
	k = j
e:
	D = k
k:
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, uint32(E)+192))
	if l1 == l {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c != ac {
		goto l
	}
	F = 16
	n = 0
	if c == n {
		q = n
		goto f
	}
	o = l1 + F
	p = l + F
	G = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != I {
		goto n
	}
	J = 1
	K = G + -1
	if K != 0 {
		o = o + J
		p = p + J
		G = K
		goto m
	}
	q = n
f:
	if q == 0 {
		goto c
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if l1 == r {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c != ad {
		goto b
	}
	L = 16
	s = 0
	if c == s {
		v = s
		goto g
	}
	t = l1 + L
	u = r + L
	N = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != P {
		goto p
	}
	Q = 1
	R = N + -1
	if R != 0 {
		t = t + Q
		u = u + Q
		N = R
		goto o
	}
	v = s
g:
	if v != 0 {
		goto b
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + S
	*(*int32)(unsafe.Add(a, uint32(d))) = af + S
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	ai = Fn3405(m, ah, ag, 8427971, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto h
	}
	T = 11252440
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return T
b:
	m.StepsLeft = b - 1
	ak = Fn3138(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto h
	}
	T = ak
	goto q
d:
	D = 0
	goto k
n:
	q = H - I
	goto f
p:
	v = O - P
	goto g
h:
	m.StepsLeft = b
	return 0
}
func Fn6276(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, c, B, C, D, l, E, F, e, G, H, I, n, J, i int32
	var K, L, N, o, O, f, d, P, p, q, j, k, r, s, Q, R int32
	var t, g, u, h, v, w, S, x, T, y int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(B) < 1073741824 {
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn121(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
c:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c+-37))))
	if G&1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	H = Fn5221(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = H
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		e = l
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn3113(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto c
f:
	n = c + -64
	J = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	i = Fn5201(m, J+1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5260(m, i, e, 117)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c+-55))))
	if N == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	O = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(o))) = O + 1
h:
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = *(*int32)(unsafe.Add(b, _consts[159]))
	if f == d {
		x = d
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if P&1 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if p != 0 {
		goto k
	}
	v = 0
l:
	if v&1 != 0 {
		goto m
	}
	w = 11255708
n:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	x = S
i:
	m.StepsLeft = a - 1
	Fn6231(m, x, 8491329, 7, i, n)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = i
	goto g
b:
	v = h
	goto l
j:
	t = f
o:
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
		goto o
	}
	h = u
	goto b
k:
	q = p + 1
	j = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q + -1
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
		goto p
	}
	h = s
	goto b
m:
	w = 11255704
	goto n
}
func Fn6280(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, q, f, d, A, B, C, D, r, E, s, F, G, H, I int32
	var t, u, J, K, v, L, g, e, k, N, w, i, l, O, P, j int32
	var n, Q, R, h, S, o, T, U, x, p, y, V, W, X, Y int32
	_, _ = S, X
	z = m.G0
	c = z - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = q + -64
	m.StepsLeft = a - 1
	d = Fn6236(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	C = Fn3462(m, B, 8466404, c+16)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if r < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6279(m, f)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = s + -1
	if s < 1 {
		goto i
	}
	m.StepsLeft = a - 1
	F = Fn6236(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn6281(m, f, F)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	V = 0
	W = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	X = Fn3405(m, W, V, 8490915, c)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
i:
	t = q + -44
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != -1 {
		v = u
		goto j
	}
	m.StepsLeft = a - 1
	Fn6250(m, d, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(t)))
	v = K
j:
	L = *(*int32)(unsafe.Add(b, _consts[142]))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	e = *(*int32)(unsafe.Add(b, uint32(L+v*12+4)))
	if uint32(e) < uint32(g) {
		goto k
	}
	k = e
l:
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	w = N & 4
	if w != 0 {
		goto m
	}
	i = e
	l = e*24 + 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == i {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+16))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O+l))))
	if P != 0 {
		h = i
		goto e
	}
	i = i + 1
	l = l + 24
	goto n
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
	S = base.B2i32(uint32(g) <= uint32(h))
	if uint32(g) <= uint32(h) {
		goto o
	}
	o = 2
p:
	if w != 0 {
		p = o
		goto g
	}
	if uint32(g) <= uint32(h) {
		p = o
		goto g
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)+16))
	U = *(*int32)(unsafe.Add(b, uint32(T+h*24)+20))
	if U != 0 {
		goto q
	}
	x = 2
r:
	p = x
g:
	y = p
	goto f
m:
	j = e
	n = e<<4 | 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == j {
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q+n))))
	if R != 0 {
		h = j
		goto e
	}
	j = j + 1
	n = n + 16
	goto s
o:
	o = 3
	goto p
q:
	x = 1
	goto r
}
func Fn6282(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn6236(m, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3419(m)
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
g:
	s = q + -44
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != -1 {
		u = t
		goto h
	}
	m.StepsLeft = b - 1
	Fn6250(m, c, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	u = G
h:
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(H+u*12+4)))
	if uint32(d) < uint32(k) {
		goto i
	}
	l = d
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = I & 4
	if v == 0 {
		goto k
	}
	g = d
	n = d<<4 | 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == g {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+n))))
	if K != 0 {
		i = g
		goto d
	}
	g = g + 1
	n = n + 16
	goto l
m:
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
b:
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
i:
	l = k
	goto j
a:
	e = 0
	goto b
d:
	if uint32(k) <= uint32(i) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v == 0 {
		goto n
	}
	e = w + i<<4
	goto b
k:
	h = d
	o = d*24 + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == h {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+o))))
	if N != 0 {
		i = h
		goto d
	}
	h = h + 1
	o = o + 24
	goto o
n:
	e = w + i*24
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y&65280 == 0 {
		j = f
		goto f
	}
	if y&255 != 10 {
		p = f
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if Q == 0 {
		j = A
		goto f
	}
	p = A
p:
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
}
func Fn6337(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn3462(m, l, 8522103, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < 6 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8405130, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	g = k + -32
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	if h&128 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g+u<<2))) = e
	goto c
e:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, d, q, r, s, t, h, u, v, c, w, e, x, i, y int32
	var j, z, k, l, A, B, C, D, n, E, o, f int32
	m.StepsLeft = b - 1
	Fn6355(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	g = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		f = g
		goto b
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
		goto b
	}
d:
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
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if i&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(j)+64))
	k = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if k == 0 {
		goto e
	}
	l = l0 + 48
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, j, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5095(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n
f:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	if E != 0 {
		goto h
	}
	o = 0
i:
	f = o
b:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	n = 4
	goto g
h:
	o = -1
	goto i
}
func Fn6424(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, h, r, s, t, u, i, v, w, c, x int32
	var e, y, j, z, A, f, k, B, C, D, E, l int32
	m.StepsLeft = b - 1
	Fn6355(m, l0)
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
	Fn5095(m, l0)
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
	Fn333(m, g)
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
	if t != 0 {
		l = -1
		goto c
	}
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
	if j&65280 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
d:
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
	Fn6353(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k
c:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
}
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, c, j, k, e, l, f, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if f == e {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	if o != 0 {
		goto b
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	if B == 0 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	Fn333(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	if D != 0 {
		goto e
	}
	g = 0
f:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	if c != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
e:
	g = -1
	goto f
}
func Fn6504(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, d, H, I, J, K, L, p, q, r, N, O, P int32
	var i, Q, j, R, s, k, S, l, e, t, u, v, w, n, x, y int32
	var z, o, A, B, T, g, f, h, U, C, D, V int32
	E = m.G0
	c = E - 4096
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
d:
	m.G0 = c + 4096
	m.StepsLeft = b
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	if H != 1 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	if I != 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
	if J == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn6479(m, d+-4168)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K == -1 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	if p != 0 {
		r = p
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	if q == 0 {
		goto f
	}
	r = q
h:
	m.StepsLeft = b - 1
	N = Fn269(m, r+16, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		goto f
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if P != 0 {
		goto i
	}
	f = c - c
j:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = h + 16
	if f == C {
		goto k
	}
	base.MemoryCopy(m, D, c, f)
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(V)
	goto d
c:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	f = g - c
	goto j
a:
	t = e + -5
	u = e + -4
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T != 0 {
		z = B
		o = o + A
		goto m
	}
	g = B
	goto b
i:
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		g = j
		goto b
	}
	s = 3
	k = c + s
	if k&s == 0 {
		e = k
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		g = k
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	e = l
	goto a
}
func Fn6563(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn3462(m, n, 8466404, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[165])))
	if q != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8499515, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if -1 < s {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
d:
	g = l0 + 16
	e = d + -4168
	m.StepsLeft = a - 1
	Fn6526(m, g, e)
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
	if j <= i {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn6528(m, g, e, 1)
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
f:
	if j < 1 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[166]))))
	if x&2 != 0 {
		goto a
	}
	k = d + -4088
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(k))) = y + 1
	m.StepsLeft = a - 1
	Fn6527(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6597(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, s, t, u, o, e, v, w, x, y, z, f, k int32
	var A, p, B, C, D, E, F, G, g, H, h, l, I, J, i, n int32
	var K, L, j, N int32
	_ = F
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	t = Fn3462(m, r, 8526769, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	o = -64
	e = d + o
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(d+-56)))
	y = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	z = *(*int32)(unsafe.Add(a, uint32(d+-44)))
	f = y
	k = z
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	C = Fn6598(m, w+o, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	F = Fn6591(m, e, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	f = f + (x<<1&8 ^ 24)
	k = k + -1
	goto e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H&4 == 0 {
		goto g
	}
	h = 0
	l = 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == h {
		j = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+l))))
	if J == 0 {
		goto i
	}
	j = h
b:
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = j
	*(*int32)(unsafe.Add(a, uint32(d+-20))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(d+-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto c
g:
	i = 0
	n = 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == i {
		j = g
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+n))))
	if L == 0 {
		goto k
	}
	j = i
	goto b
i:
	h = h + 1
	l = l + 16
	goto h
k:
	i = i + 1
	n = n + 24
	goto j
}
func Fn6707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, l, n, o, e, p, q, r, s, t, u, c, v int32
	var g, w, x, y, d, z, h, A, B, C, D int32
	var E, F int64
	_ = s
	if l1 != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8394234, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 4 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = k
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < uint32(p) {
		goto f
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	s = Fn3385(m, r, 8490948, q)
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
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	l = Fn6703(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	if o != 0 {
		goto b
	}
	e = l
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = u + e<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if v == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = E
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn6804(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, y, z, d, g, A, h, c, i, B, C, D, E, F, G int32
	var H, I, j, k, J, K, L, N, O, P, l, Q, s, n, o, p int32
	var t, u, v, w, x, q, r int32
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[168]))
	if f == e {
		r = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = z
	g = y * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		r = e
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if A == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if B&4 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if C&4 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != I {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j != k {
		goto g
	}
d:
	r = d
b:
	m.StepsLeft = b
	return r
a:
	d = d + 24
	g = g + -24
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != Q {
		goto a
	}
	s = 16
	n = 0
	if l == n {
		q = n
		goto e
	}
	o = j + s
	p = k + s
	t = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if u != v {
		goto i
	}
	w = 1
	x = t + -1
	if x != 0 {
		o = o + w
		p = p + w
		t = x
		goto h
	}
	q = n
e:
	if q == 0 {
		goto d
	}
	goto a
c:
	if i != h {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L != N {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == P {
		goto d
	}
	goto a
i:
	q = u - v
	goto e
}
func Fn6805(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, g, n, o, p, f, q, e, r, s, h, t, i, j, u int32
	var d, v, k, w, x, y, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if q&4 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	h = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 11253396 {
		goto g
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[169])) = j
	*(*int32)(unsafe.Add(a, _consts[170])) = j
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5416(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6846(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, o, e, p, c, q, f, r, s, t, g, u int32
	var v, h, w, x, y, i, z int32
	var A, B int64
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	l = Fn3462(m, k, 8466404, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn5115(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(f)
	A = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	r = int32(*(*uint16)(unsafe.Add(a, _consts[173])))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn179(m, c, e, 1, 16, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	g = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	h = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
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
	i = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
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
	g = 2
	goto e
}
func Fn6867(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, H, I, J, g, h, i, av, aw, K, L, N, j, ax, k, O int32
	var P, l, n, o, ay, az, Q, R, S, p, aA, q, T, U, r, s int32
	var t, aB, aC, V, W, X, u, aD, Y, Z, aa, v, w, x, aE, aF int32
	var ab, ac, ad, y, aG, ae, af, z, A, B, aH, aI, ag, ah, ai, C int32
	var e, f, D, aj, ak, aJ, al, am, an, ao, E, ap, aq, ar, as, aK int32
	var at, F, G, au, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if H != 2 {
		k = H
		goto j
	}
	I = l0 + 16
	J = 8456007
	if I != J {
		goto k
	}
	j = 0
c:
	if j == 0 {
		c = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = ax
j:
	if k != 3 {
		q = k
		goto l
	}
	O = l0 + 16
	P = 8421599
	if O != P {
		goto m
	}
	p = 0
d:
	if p == 0 {
		c = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	q = aA
l:
	if q != 4 {
		Y = q
		goto n
	}
	T = l0 + 16
	U = 8477836
	if T != U {
		goto o
	}
	u = 0
e:
	if u == 0 {
		c = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	Y = aD
n:
	if Y != 6 {
		goto b
	}
	Z = l0 + 16
	aa = 8435700
	if Z != aa {
		goto p
	}
	y = 0
f:
	if y != 0 {
		goto q
	}
	c = 2
a:
	m.StepsLeft = a
	return c & 255
k:
	g = I
	h = J
	i = 2
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto s
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	K = 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(aw)+uint32(_consts[123]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[123]))))
	if L == N {
		g = g + K
		h = h + K
		i = i + -1
		goto r
	}
	j = L - N
	goto c
s:
	j = 0
	goto c
m:
	l = O
	n = P
	o = 3
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto u
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	Q = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[123]))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[123]))))
	if R == S {
		l = l + Q
		n = n + Q
		o = o + -1
		goto t
	}
	p = R - S
	goto d
u:
	p = 0
	goto d
o:
	r = T
	s = U
	t = 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto w
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[123]))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[123]))))
	if W == X {
		r = r + V
		s = s + V
		t = t + -1
		goto v
	}
	u = W - X
	goto e
w:
	u = 0
	goto e
b:
	e = l0 + 16
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e + 1
	D = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	aj = D & 255
	if aj == 32 {
		e = f
		goto g
	}
	if 4294967290 < uint32(D+-14) {
		e = f
		goto g
	}
	switch aj + -43 {
	case 0:
		ak = 1
		goto h
	default:
	case 2:
		goto x
	}
	al = e + 0
	am = D
	an = 1
y:
	ao = am + -48
	if 9 < uint32(ao) {
		F = 0
		goto z
	}
	E = al + 1
	ap = ao
	aq = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 10
	as = aq*ar - ap
	aK = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	at = aK + -48
	if uint32(at) < uint32(ar) {
		E = E + 1
		ap = at
		aq = as
		goto A
	}
	F = as
z:
	if an != 0 {
		goto B
	}
	G = F
C:
	if 2 < uint32(G&255) {
		goto D
	}
	au = G
E:
	c = au
	goto a
q:
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aG != 6 {
		goto b
	}
	ae = l0 + 16
	af = 8398429
	if ae != af {
		goto F
	}
	C = 0
i:
	if C == 0 {
		c = d
		goto a
	}
	goto b
p:
	v = Z
	w = aa
	x = 6
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == 0 {
		goto H
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(aF)+uint32(_consts[123]))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[123]))))
	if ac == ad {
		v = v + ab
		w = w + ab
		x = x + -1
		goto G
	}
	y = ac - ad
	goto f
H:
	y = 0
	goto f
F:
	z = ae
	A = af
	B = 6
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto J
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	ag = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aI)+uint32(_consts[123]))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+uint32(_consts[123]))))
	if ah == ai {
		z = z + ag
		A = A + ag
		B = B + -1
		goto I
	}
	C = ah - ai
	goto i
J:
	C = 0
	goto i
h:
	aJ = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	al = f
	am = aJ
	an = ak
	goto y
x:
	ak = 0
	goto h
B:
	G = 0 - F
	goto C
D:
	au = 1
	goto E
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, f, e, k, g, b int32
	var h, i int64
	j = m.G0
	d = j - 32
	m.G0 = d
	switch l1 + -1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 28
b:
	b = -1
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	g = Fn6953(m, l0, k&4095)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		goto f
	}
	b = 0
	goto a
d:
	m.StepsLeft = c - 1
	f = Fn6952(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	goto b
c:
	b = 0
	goto a
g:
	h = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = h & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if h&16386 == 0 {
		goto h
	}
	if i == 0 {
		goto i
	}
	b = e | 335544320
	goto a
h:
	if i == 0 {
		goto j
	}
	b = e | 268435456
	goto a
i:
	b = e | 67108864
	goto a
j:
	b = e | 134217728
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[136])) = g
	goto b
}
func Fn7021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, af, ag, ah, c, A, B, ai, C, D, j, aj, E, k, h int32
	var ak, F, G, l, al, n, am, an, H, I, o, ao, ap, p, J, aq int32
	var K, ar, q, as, at, r, au, L, N, av, d, aw, ax, ay, az, e int32
	var O, P, aA, Q, R, s, aB, S, t, i, aC, T, U, u, aD, v int32
	var aE, aF, V, W, w, aG, aH, x, X, aI, Y, aJ, y, aK, aL, z int32
	var aM, Z, aa, aN, f, aO, ab, ac, ad int32
	_, _, _, _, _, _, _, _, _, _, _, _ = af, ag, aj, am, ap, av, ax, ay, aB, aE, aH, aN
	ae = m.G0
	g = ae - 16
	m.G0 = g
	af = 28034736
	ag = 28034740
	ah = m.G0
	c = ah - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch A + -46 {
	case 0:
		goto j
	case 1:
		p = l0
		goto a
	default:
	}
	if A != 0 {
		j = l0
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, _consts[174]))
	if D != 0 {
		p = D
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[136])) = 48
	d = -1
b:
	m.G0 = c + 16
	if d == -1 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, _consts[176]))
	ax = 28034728
	ay = 28034732
	az = m.G0
	e = az - 16
	m.G0 = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch O + -46 {
	case 0:
		goto l
	case 1:
		x = l1
		goto c
	default:
	}
	if O != 0 {
		s = l1
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[174]))
	if R != 0 {
		x = R
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, _consts[136])) = 48
	f = -1
d:
	m.G0 = e + 16
	if f == -1 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	ab = Fn6968(m, d, 0, aw, f, aO)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto n
	}
	ac = 0
o:
	ad = ac
p:
	m.G0 = g + 16
	m.StepsLeft = b
	return ad
g:
	*(*int32)(unsafe.Add(a, _consts[136])) = 44
	ad = -1
	goto p
q:
	aq = *(*int32)(unsafe.Add(a, _consts[175]))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ar = Fn7221(m, K)
	a = m.M
	b = m.StepsLeft
	q = ar + 1
	if uint32(aq) < uint32(q) {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, _consts[176]))
	L = K
	N = as
s:
	m.StepsLeft = b - 1
	av = Fn7215(m, N, L)
	a = m.M
	b = m.StepsLeft
	d = J
	goto b
a:
	m.StepsLeft = b - 1
	J = Fn7029(m, p, g+8, c+12)
	a = m.M
	b = m.StepsLeft
	if J != -1 {
		goto q
	}
	d = -1
	goto b
e:
	aj = 0
	E = *(*int32)(unsafe.Add(a, _consts[178]))
	k = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	h = Fn7221(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ak = Fn7221(m, j)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k+h+-1))))
	G = base.B2i32(F != 47)
	l = h + ak + G + 1
	al = *(*int32)(unsafe.Add(a, _consts[179]))
	if uint32(l) <= uint32(al) {
		H = E
		I = k
		goto t
	}
	m.StepsLeft = b - 1
	n = Fn7241(m, E, l)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto k
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = l
	*(*int32)(unsafe.Add(a, _consts[178])) = n
	an = *(*int32)(unsafe.Add(a, _consts[174]))
	H = n
	I = an
t:
	m.StepsLeft = b - 1
	o = Fn7215(m, H, I)
	a = m.M
	b = m.StepsLeft
	if F == 47 {
		goto u
	}
	ao = 47
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(ao)
u:
	m.StepsLeft = b - 1
	ap = Fn7215(m, o+h+G, j)
	a = m.M
	b = m.StepsLeft
	p = o
	goto a
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if B == 0 {
		goto f
	}
	if B == 47 {
		goto v
	}
	C = 0
w:
	j = l0 + C
	goto e
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ai == 0 {
		goto f
	}
	C = 2
	goto w
r:
	at = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	r = Fn7241(m, at, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = q
	*(*int32)(unsafe.Add(a, _consts[176])) = r
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = au
	N = r
	goto s
x:
	aI = *(*int32)(unsafe.Add(a, _consts[180]))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	aJ = Fn7221(m, Y)
	a = m.M
	b = m.StepsLeft
	y = aJ + 1
	if uint32(aI) < uint32(y) {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, _consts[177]))
	Z = Y
	aa = aK
z:
	m.StepsLeft = b - 1
	aN = Fn7215(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	f = X
	goto d
c:
	m.StepsLeft = b - 1
	X = Fn7029(m, x, g+12, e+12)
	a = m.M
	b = m.StepsLeft
	if X != -1 {
		goto x
	}
	f = -1
	goto d
h:
	aB = 0
	S = *(*int32)(unsafe.Add(a, _consts[178]))
	t = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	i = Fn7221(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn7221(m, s)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t+i+-1))))
	U = base.B2i32(T != 47)
	u = i + aC + U + 1
	aD = *(*int32)(unsafe.Add(a, _consts[179]))
	if uint32(u) <= uint32(aD) {
		V = S
		W = t
		goto A
	}
	m.StepsLeft = b - 1
	v = Fn7241(m, S, u)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto m
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = u
	*(*int32)(unsafe.Add(a, _consts[178])) = v
	aF = *(*int32)(unsafe.Add(a, _consts[174]))
	V = v
	W = aF
A:
	m.StepsLeft = b - 1
	w = Fn7215(m, V, W)
	a = m.M
	b = m.StepsLeft
	if T == 47 {
		goto B
	}
	aG = 47
	*(*uint16)(unsafe.Add(a, uint32(w+i))) = uint16(aG)
B:
	m.StepsLeft = b - 1
	aH = Fn7215(m, w+i+U, s)
	a = m.M
	b = m.StepsLeft
	x = w
	goto c
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if P == 0 {
		goto i
	}
	if P == 47 {
		goto C
	}
	Q = 0
D:
	s = l1 + Q
	goto h
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aA == 0 {
		goto i
	}
	Q = 2
	goto D
y:
	aL = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	z = Fn7241(m, aL, y)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = 48
		f = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = y
	*(*int32)(unsafe.Add(a, _consts[177])) = z
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = aM
	aa = z
	goto z
n:
	*(*int32)(unsafe.Add(a, _consts[136])) = ab
	ac = -1
	goto o
}
func Fn7022(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, af, ag, ah, c, A, B, ai, C, D, j, aj, E, k, h int32
	var ak, F, G, l, al, n, am, an, H, I, o, ao, ap, p, J, aq int32
	var K, ar, q, as, at, r, au, L, N, av, d, aw, ax, ay, az, e int32
	var O, P, aA, Q, R, s, aB, S, t, i, aC, T, U, u, aD, v int32
	var aE, aF, V, W, w, aG, aH, x, X, aI, Y, aJ, y, aK, aL, z int32
	var aM, Z, aa, aN, f, aO, ab, ac, ad int32
	_, _, _, _, _, _, _, _, _, _, _, _ = af, ag, aj, am, ap, av, ax, ay, aB, aE, aH, aN
	ae = m.G0
	g = ae - 16
	m.G0 = g
	af = 28034736
	ag = 28034740
	ah = m.G0
	c = ah - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch A + -46 {
	case 0:
		goto j
	case 1:
		p = l0
		goto a
	default:
	}
	if A != 0 {
		j = l0
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, _consts[174]))
	if D != 0 {
		p = D
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[136])) = 48
	d = -1
b:
	m.G0 = c + 16
	if d == -1 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, _consts[176]))
	ax = 28034728
	ay = 28034732
	az = m.G0
	e = az - 16
	m.G0 = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch O + -46 {
	case 0:
		goto l
	case 1:
		x = l1
		goto c
	default:
	}
	if O != 0 {
		s = l1
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[174]))
	if R != 0 {
		x = R
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, _consts[136])) = 48
	f = -1
d:
	m.G0 = e + 16
	if f == -1 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	ab = Fn6972(m, d, aw, f, aO)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto n
	}
	ac = 0
o:
	ad = ac
p:
	m.G0 = g + 16
	m.StepsLeft = b
	return ad
g:
	*(*int32)(unsafe.Add(a, _consts[136])) = 44
	ad = -1
	goto p
q:
	aq = *(*int32)(unsafe.Add(a, _consts[175]))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ar = Fn7221(m, K)
	a = m.M
	b = m.StepsLeft
	q = ar + 1
	if uint32(aq) < uint32(q) {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, _consts[176]))
	L = K
	N = as
s:
	m.StepsLeft = b - 1
	av = Fn7215(m, N, L)
	a = m.M
	b = m.StepsLeft
	d = J
	goto b
a:
	m.StepsLeft = b - 1
	J = Fn7029(m, p, g+8, c+12)
	a = m.M
	b = m.StepsLeft
	if J != -1 {
		goto q
	}
	d = -1
	goto b
e:
	aj = 0
	E = *(*int32)(unsafe.Add(a, _consts[178]))
	k = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	h = Fn7221(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ak = Fn7221(m, j)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k+h+-1))))
	G = base.B2i32(F != 47)
	l = h + ak + G + 1
	al = *(*int32)(unsafe.Add(a, _consts[179]))
	if uint32(l) <= uint32(al) {
		H = E
		I = k
		goto t
	}
	m.StepsLeft = b - 1
	n = Fn7241(m, E, l)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto k
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = l
	*(*int32)(unsafe.Add(a, _consts[178])) = n
	an = *(*int32)(unsafe.Add(a, _consts[174]))
	H = n
	I = an
t:
	m.StepsLeft = b - 1
	o = Fn7215(m, H, I)
	a = m.M
	b = m.StepsLeft
	if F == 47 {
		goto u
	}
	ao = 47
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(ao)
u:
	m.StepsLeft = b - 1
	ap = Fn7215(m, o+h+G, j)
	a = m.M
	b = m.StepsLeft
	p = o
	goto a
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if B == 0 {
		goto f
	}
	if B == 47 {
		goto v
	}
	C = 0
w:
	j = l0 + C
	goto e
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ai == 0 {
		goto f
	}
	C = 2
	goto w
r:
	at = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	r = Fn7241(m, at, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = 48
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = q
	*(*int32)(unsafe.Add(a, _consts[176])) = r
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = au
	N = r
	goto s
x:
	aI = *(*int32)(unsafe.Add(a, _consts[180]))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	aJ = Fn7221(m, Y)
	a = m.M
	b = m.StepsLeft
	y = aJ + 1
	if uint32(aI) < uint32(y) {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, _consts[177]))
	Z = Y
	aa = aK
z:
	m.StepsLeft = b - 1
	aN = Fn7215(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	f = X
	goto d
c:
	m.StepsLeft = b - 1
	X = Fn7029(m, x, g+12, e+12)
	a = m.M
	b = m.StepsLeft
	if X != -1 {
		goto x
	}
	f = -1
	goto d
h:
	aB = 0
	S = *(*int32)(unsafe.Add(a, _consts[178]))
	t = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	i = Fn7221(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn7221(m, s)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t+i+-1))))
	U = base.B2i32(T != 47)
	u = i + aC + U + 1
	aD = *(*int32)(unsafe.Add(a, _consts[179]))
	if uint32(u) <= uint32(aD) {
		V = S
		W = t
		goto A
	}
	m.StepsLeft = b - 1
	v = Fn7241(m, S, u)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto m
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = u
	*(*int32)(unsafe.Add(a, _consts[178])) = v
	aF = *(*int32)(unsafe.Add(a, _consts[174]))
	V = v
	W = aF
A:
	m.StepsLeft = b - 1
	w = Fn7215(m, V, W)
	a = m.M
	b = m.StepsLeft
	if T == 47 {
		goto B
	}
	aG = 47
	*(*uint16)(unsafe.Add(a, uint32(w+i))) = uint16(aG)
B:
	m.StepsLeft = b - 1
	aH = Fn7215(m, w+i+U, s)
	a = m.M
	b = m.StepsLeft
	x = w
	goto c
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if P == 0 {
		goto i
	}
	if P == 47 {
		goto C
	}
	Q = 0
D:
	s = l1 + Q
	goto h
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aA == 0 {
		goto i
	}
	Q = 2
	goto D
y:
	aL = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	z = Fn7241(m, aL, y)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = 48
		f = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = y
	*(*int32)(unsafe.Add(a, _consts[177])) = z
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = aM
	aa = z
	goto z
n:
	*(*int32)(unsafe.Add(a, _consts[136])) = ab
	ac = -1
	goto o
}
func Fn7027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, t, j, k, f, l, n, g, e, u, o, v, c, w, p int32
	var x, i, h, y, z, q int32
	var r int64
	_, _ = s, v
	s = 0
	d = *(*int32)(unsafe.Add(b, _consts[181]))
	t = *(*int32)(unsafe.Add(b, _consts[182]))
	if d != t {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[183]))
	k = 8
	if d != 0 {
		goto e
	}
	f = 4
f:
	r = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(f)
	l = base.I32_wrap_i64(r)
	if uint32(f|k) < 65536 {
		g = l
		goto g
	}
	if base.I32_wrap_i64(int64(uint64(r)>>32)) != 0 {
		goto h
	}
	n = l
i:
	g = n
g:
	m.StepsLeft = a - 1
	e = Fn7236(m, g)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e+-4))))
	if u&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, e, int32(0), g)
a:
	if e != 0 {
		goto j
	}
	m.StepsLeft = a
	return -1
c:
	c = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch w + -46 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	m.StepsLeft = a - 1
	x = Fn7221(m, c)
	b = m.M
	a = m.StepsLeft
	i = x + 1
	m.StepsLeft = a - 1
	h = Fn7235(m, i)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	base.MemoryCopy(m, h, c, i)
d:
	if h != 0 {
		goto n
	}
	m.StepsLeft = a
	return -1
j:
	o = d << 3
	if o == 0 {
		goto o
	}
	base.MemoryCopy(m, e, j, o)
o:
	v = 0
	*(*int32)(unsafe.Add(b, _consts[182])) = f
	*(*int32)(unsafe.Add(b, _consts[183])) = e
	m.StepsLeft = a - 1
	Fn7239(m, j)
	b = m.M
	a = m.StepsLeft
	goto c
e:
	f = d << 1
	goto f
h:
	n = -1
	goto i
k:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if p == 0 {
		c = c + 1
		goto b
	}
	if p != 47 {
		goto m
	}
	c = c + 2
	goto b
l:
	c = c + 1
	goto b
n:
	y = 0
	*(*int32)(unsafe.Add(b, _consts[181])) = d + 1
	z = *(*int32)(unsafe.Add(b, _consts[183]))
	q = z + d<<3
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(q))) = h
	m.StepsLeft = a
	return y
}
func Fn7065(m *base.Module, l0 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, at, f, g, s, C, h, D, E, au, av, aw, i, j, F int32
	var k, ax, G, ay, H, I, d, J, K, l, L, az, n, t, N, aA int32
	var o, u, O, aB, p, P, e, v, Q, R, S, w, T, q, U, aC int32
	var x, V, W, X, Y, r, aD, Z, aa, aE, ab, y int32
	var ac, ad, aF, aG, aH, aI, ae, af, ag, ah, aJ, ai, aj, ak, al, z int64
	var am, A, an, ao, B, ap, aq, aK, aL, aM, aN, aO, aP, ar int64
	as = m.G0
	b = as - 64
	m.G0 = b
	at = m.G0
	f = at - 16
	m.G0 = f
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(g) < 12 {
		ad = ac
		E = g
	} else {
		s = 12
		C = base.I32_div_s(g, s)
		h = g - C*s
		if h < 0 {
			D = h + s
		} else {
			D = h
		}
		ad = base.I64_extend_i32_s(C+h>>31) + ac
		E = D
	}
	m.StepsLeft = c - 1
	aF = Fn7062(m, ad, f+12)
	a = m.M
	c = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = c - 1
	av = Fn7063(m, E, au)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	aH = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	aI = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = f + 16
	i = b + 48
	j = b + 52
	F = b + 12
	k = b + 56
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
	}
	if F == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
	}
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 10415750
	}
	ae = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ay == H {
		af = ae
	} else {
		af = base.I64_extend_i32_s(ax - G)
	}
	if H < 0 {
		ag = ae
	} else {
		ag = af
	}
	ah = aI + (aF + base.I64_extend_i32_s(av) + base.I64_extend_i32_s(aw+-1)*86400 + aG*3600 + aH*60) - (ag + base.I64_extend_i32_s(G))
	I = b + 12
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
	}
	if I == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
	}
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 10415750
	}
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	ai = ah + aJ
	d = b + 16
	J = -1
	if uint64(ai+-67908586878892801) < 18310926899920143615 {
		y = J
	} else {
		aj = ai + -951868800
		ak = 86400
		al = base.I64_div_s(aj, ak)
		z = aj - al*ak
		am = 63
		A = z>>(uint(am)%64) + al
		an = 146097
		ao = base.I64_div_s(A, an)
		B = A - ao*an
		K = base.I32_wrap_i64(B)
		if B < 0 {
			l = K + 146097
		} else {
			l = K
		}
		L = 36524
		az = base.I32_div_u_s(l, L)
		if uint32(l+-146096) < uint32(L) {
			n = 3
		} else {
			n = az
		}
		t = n*-36524 + l
		N = 1461
		aA = base.I32_div_s(t, N)
		if uint32(t+-36525) < uint32(N) {
			o = 24
		} else {
			o = aA
		}
		u = o*-1461 + t
		O = 365
		aB = base.I32_div_s(u, O)
		if uint32(u+-1460) < uint32(O) {
			p = 3
		} else {
			p = aB
		}
		P = 31
		ap = base.I64_rem_s(A+3, int64(7))
		e = p*-365 + u
		if e < P {
			q = 0
			U = e
		} else {
			v = 0
			Q = P
			R = e
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				S = v + 1
				w = R - Q
				T = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[184]))))
				if T <= w {
					v = S
					Q = T
					R = w
					continue
				}
				break
				break
			}
			q = S
			U = w
		}
		aC = base.B2i32(9 < uint32(q))
		aq = (B>>(uint(am)%64)+ao)*400 + base.I64_extend_i32_s(o<<2+n*100+p) + base.I64_extend_i32_u(aC)
		if uint64(aq+-2147483548) < 18446744069414584320 {
			y = J
		} else {
			x = 0
			if e < 306 {
				V = e + base.B2i32(p == x)&(base.B2i32(n == x)|base.B2i32(o != x)) + 59
			} else {
				V = e + -306
			}
			*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
			W = base.I32_wrap_i64(ap)
			if ap < 0 {
				X = W + 7
			} else {
				X = W
			}
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = U + 1
			Y = base.I32_wrap_i64(z)
			if z < 0 {
				r = Y + 86400
			} else {
				r = Y
			}
			aD = base.I32_div_u_s(r, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aq) + 100
			Z = 60
			aa = base.I32_div_u_s(r, Z)
			aE = base.I32_rem_u_s(aa, Z)
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
			if 9 < uint32(q) {
				ab = -10
			} else {
				ab = 2
			}
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab + q
			*(*int32)(unsafe.Add(a, uint32(d))) = r - aa*60
			y = 0
		}
	}
	if y < 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = 61
		ar = -1
	} else {
		aK = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aP
		ar = ah
	}
	m.G0 = b + 64
	m.StepsLeft = c
	return ar
}
func Fn7090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var N, t, g, u, e, v, w, i, x, j, b, y, O, k, P, l int32
	var Q, z, n, R, p, f, A, B, C, D, q, E, F, G, r, H int32
	var I, S, h, J, K, L, s, o, T, U, V, d int32
	if l0 != 14 {
		goto g
	}
	N = *(*int32)(unsafe.Add(c, uint32(l1)))
	if N != 0 {
		goto h
	}
	t = 8529151
i:
	m.StepsLeft = a
	return t
g:
	g = l0 >> 16
	u = 65535
	e = l0 & u
	if e != u {
		goto e
	}
	if 5 < g {
		goto e
	}
	v = *(*int32)(unsafe.Add(c, uint32(l1+g<<2)))
	if v != 0 {
		goto j
	}
	w = 8533991
k:
	m.StepsLeft = a
	return w
h:
	t = 8551439
	goto i
e:
	i = 8581403
	switch g + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		d = i
	case 3:
		goto n
	case 4:
		goto o
	}
a:
	m.StepsLeft = a
	return d
j:
	w = v + 8
	goto k
f:
	T = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if T == 0 {
		d = o
		goto a
	}
	U = *(*int32)(unsafe.Add(c, uint32(l1+g<<2)))
	m.StepsLeft = a - 1
	V = Fn7094(m, o, U)
	c = m.M
	a = m.StepsLeft
	d = V
	goto a
d:
	if e == 0 {
		s = j
		goto p
	}
	b = j
	y = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b&3 == 0 {
		f = b
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if O != 0 {
		goto r
	}
	J = b - b
s:
	K = b + J + 1
	L = y + -1
	if L != 0 {
		b = K
		y = L
		goto q
	}
	s = K
p:
	if g == 1 {
		d = s
		goto a
	}
	o = s
	goto f
o:
	if 3 < uint32(e) {
		d = i
		goto a
	}
	j = 10416736
	goto d
n:
	x = 8581403
	if e == 0 {
		o = x
		goto f
	}
	d = x
	goto a
m:
	if 49 < uint32(e) {
		d = i
		goto a
	}
	j = 10416416
	goto d
l:
	if 1 < uint32(e) {
		d = i
		goto a
	}
	j = 10416400
	goto d
c:
	J = h - b
	goto s
b:
	A = f + -5
	B = f + -4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	q = B + C
	E = *(*int32)(unsafe.Add(c, uint32(q)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = q
		goto t
	}
	G = D
	r = q
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	S = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	if S != 0 {
		G = I
		r = r + H
		goto u
	}
	h = I
	goto c
r:
	k = b + 1
	if k&3 == 0 {
		f = k
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if P == 0 {
		h = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		f = l
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if Q == 0 {
		h = l
		goto c
	}
	z = 3
	n = b + z
	if n&z == 0 {
		f = n
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if R == 0 {
		h = n
		goto c
	}
	p = b + 4
	if p&3 != 0 {
		h = p
		goto c
	}
	f = p
	goto b
}
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, w, b, h, l, n, o, x, f, p, y, q, z, d, i, r int32
	var A, s, e, t, B, u, v, g, C, D, j int32
	k = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = l2 - base.B2i32(h != k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == k {
		z = m.G0
		d = z - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
		m.StepsLeft = c - 1
		i = Fn6959(m, o, d+8, 1, d+4)
		a = m.M
		c = m.StepsLeft
		if i == 0 {
			A = *(*int32)(unsafe.Add(a, uint32(d)+4))
			s = A
		} else {
			if i == 76 {
				r = 8
			} else {
				r = i
			}
			*(*int32)(unsafe.Add(a, _consts[136])) = r
			s = -1
		}
		m.G0 = d + 16
		e = s
	} else {
		x = m.G0
		f = x - 16
		m.G0 = f
		m.StepsLeft = c - 1
		p = Fn6959(m, o, b, 2, f+12)
		a = m.M
		c = m.StepsLeft
		if p == 0 {
			y = *(*int32)(unsafe.Add(a, uint32(f)+12))
			q = y
		} else {
			*(*int32)(unsafe.Add(a, _consts[136])) = p
			q = -1
		}
		m.G0 = f + 16
		e = q
	}
	t = 0
	if t < e {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(v) < uint32(e) {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + (e - v)
			C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if C == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
				D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))) = uint8(D)
			}
			j = l2
		} else {
			j = e
		}
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e != 0 {
			u = 32
		} else {
			u = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = B | u
		j = t
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return j
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, w, e, x, y, n, c, f, o, z, A, g, B int32
	var h, p, C, i, q, r, s, t, u, v, D int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto d
	}
	t = 32
	u = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D | t
	m.StepsLeft = b
	return u
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - base.B2i32(k != 0)
	if l != 0 {
		goto f
	}
	n = l2
	c = 0
	f = k
g:
	if 1 < uint32(n) {
		i = c
		goto a
	}
	if f == 0 {
		i = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	g = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, o, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if g < 1 {
		q = c
		r = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + g
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(C)
	i = c + p
a:
	m.StepsLeft = b
	return i
c:
	if r != 0 {
		goto h
	}
	s = 16
i:
	t = s
	u = q
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, w, l1, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if !(1 <= e) {
		q = 0
		r = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = l2 - e
	c = e
	f = y
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	s = 32
	goto i
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, j, v, r, w, s, e, x, y, z, k, A, d int32
	var B, t, f, C, u, D, E, g, c, h, i, F, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n != 0 {
		s = n
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = p + -1 | p
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q&8 == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q | 32
	r = -1
f:
	if r != 0 {
		l = o
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	s = w
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(l1) <= uint32(s-e) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return l
e:
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = j + v
	r = 0
	goto f
g:
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if A < k {
		g = l0
		c = l1
		h = e
		i = k
		goto b
	}
	if l1 == 0 {
		g = l0
		c = l1
		h = e
		i = k
		goto b
	}
	d = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+d+-1))))
	if B == 10 {
		goto i
	}
	t = d + -1
	if l1+t != 0 {
		d = t
		goto h
	}
	g = l0
	c = l1
	h = e
	i = 0
b:
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, h, g, c)
j:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = F + c
	l = i + c
	goto a
c:
	m.StepsLeft = b
	return 0
i:
	f = l1 + d
	C = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	u = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if uint32(u) < uint32(f) {
		l = u
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	g = f + l0
	c = 0 - d
	h = E
	i = f
	goto b
}
