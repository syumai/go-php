package p50

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p44"
	"unsafe"
)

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
func Fn216(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, q, F, f, G, c, H, I, J, r, K, d, s, t, u, k int32
	var L, N, O, g, h, P, l, Q, v, R, S, T, w, U, e, x int32
	var y, z, n, V, W, X, i, Y, o, A, B, C, Z, p, D, aa int32
	var j, ab int32
	var ac int64
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn211(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if J == 0 {
		g = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if r == 0 {
		goto h
	}
	k = r
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if L != 0 {
		g = k
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if h == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if P&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if v&65280 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
b:
	m.StepsLeft = b - 1
	Fn207(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if T == 0 {
		i = c
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if w == 0 {
		goto j
	}
	n = w
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if V != 0 {
		i = n
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = W
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Y == 0 {
		goto c
	}
	o = i + 56
	A = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if A&65280 == 0 {
		j = o
		goto f
	}
	if A&255 == 10 {
		goto l
	}
	p = o
m:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	j = p
f:
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b
	return
g:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn672(m, 1, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if s != 0 {
		d = s
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if t != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	k = d
	goto i
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = u
	goto p
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if x != 0 {
		e = x
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if y != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	n = e
	goto k
r:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = z
	goto s
l:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = B + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if Z == 0 {
		j = C
		goto f
	}
	p = C
	goto m
}
func Fn241(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, c, h, E, l, i, n, o, p, F, G, d, q, j, r int32
	var s, t, H, u, v, w, x, y, z, I, J, e, K, A, f, k int32
	var L, N, O, P, Q, R, S, B, C, T, U, V, W, X int32
	g = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(h) {
		goto f
	}
	l = 1
	if h == 0 {
		goto g
	}
	i = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n != 6 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	d = G
d:
	q = 0
	if h != 2 {
		e = q
		goto b
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto i
	}
	if r == 1 {
		e = q
		goto b
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn689(m, j, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto b
	}
	u = j
	v = s
j:
	w = 5
	x = u
	y = v
	z = 9
k:
	m.StepsLeft = b - 1
	Fn672(m, z, y, 0, w, x)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+112))
	m.StepsLeft = b - 1
	Fn784(m, L, N, P, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R != 0 {
		goto e
	}
	if f != 0 {
		goto l
	}
	C = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+340))
	m.StepsLeft = b - 1
	Fn784(m, T, U, W, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
b:
	if d == 0 {
		f = e
		k = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto n
	}
	A = 262
o:
	f = e
	k = A
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	e = J
	goto b
f:
	m.StepsLeft = b - 1
	Fn671(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		w = 0
		x = g
		y = g
		z = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	f = 0
	k = l
	goto c
h:
	o = 1
	if n == o {
		d = g
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn689(m, i, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto d
	}
	u = i
	v = o
	goto j
n:
	A = 6
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		goto p
	}
	B = 262
q:
	C = B
	goto m
p:
	B = 6
	goto q
}
func Fn250(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, g, k, w, l, x, h, n, y, o, z, d, p, A, q int32
	var B, r, e, i, C, f, s, D, t, E, F, j, G, u, H, I int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		goto d
	}
	if k&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if n&64 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	o = y - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o != 0 {
		goto e
	}
	if n&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	q = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	if p&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	r = v & 1
	e = c + 40
	i = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(C) <= uint32(i) {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	t = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto c
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if r != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4647(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	e = e + 24
	i = i + 1
	goto k
h:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
j:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	if r == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if F == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	u = G - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
g:
	goto f
	goto f
}
func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, l, n, u, v, w, x, y, z, h, f, e, o, i int32
	var p, q, j, d, A, r, g, k, B, C, D, E int32
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(t+l1<<2)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = u
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = base.B2i32(v != -1)
	w = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if w != n {
		k = 0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if x&128 != 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	h = z << 2
	f = (h + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(o-i) {
		goto e
	}
	p = f + 16
	q = o - e
	if uint32(q) < uint32(p) {
		goto f
	}
	j = q
g:
	m.StepsLeft = b - 1
	d = Fn4978(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = r + f
	g = r
h:
	if h == 0 {
		k = g
		goto b
	}
	base.MemoryFill(m, g, int32(0), h)
	k = g
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	B = Fn4536(m, l0+44, l, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y | 1024
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto h
f:
	j = p
	goto g
a:
	m.StepsLeft = b
	return
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8701407, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn469(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, B, c, p, C, f, D, E, q, r, F, g, h, G, H, s int32
	var t, I, d, u, J, v, w, x, K, y, e, i, L, N, O, P int32
	var Q, R, z, A, j, k, l, n, S int32
	o = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p&-2 != 2 {
		goto f
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = a - 1
	r = Fn689(m, f, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == 0 {
		z = f
		A = q
		goto d
	}
	g = r
h:
	h = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if G == 6 {
		goto i
	}
	s = 2
	m.StepsLeft = a - 1
	t = Fn689(m, h, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if t == 0 {
		z = h
		A = s
		goto d
	}
	d = t
j:
	u = 0
	if p == 2 {
		e = u
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch J - 2 {
	case 0:
		goto k
	case 1:
		e = u
		goto b
	default:
	}
	v = 3
	w = l0 + 80
	m.StepsLeft = a - 1
	x = Fn693(m, w, v)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x != 2 {
		goto l
	}
	j = w
	k = 2
	l = v
	n = 9
e:
	m.StepsLeft = a - 1
	Fn672(m, n, l, 0, k, j)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn671(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		j = o
		k = 0
		l = o
		n = 1
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	j = z
	k = 4
	l = A
	n = 9
	goto e
g:
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	g = E
	goto h
i:
	H = *(*int32)(unsafe.Add(b, uint32(h)))
	d = H
	goto j
b:
	m.StepsLeft = a - 1
	i = Fn3209(m, g, 0, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8572185, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
l:
	if x != 0 {
		goto n
	}
	y = 128
o:
	e = y
	goto b
k:
	e = 128
	goto b
n:
	y = 0
	goto o
m:
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	O = Fn764(m, d+16, N, i, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn685(m, 2, d, i)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
}
func Fn482(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, u, v, w, x, y, z, h, A int32
	var B, e, f, C, d, D, E, F, i, G, j, H, k, I, g, J int32
	var l, K, L, N, O, P, Q, R int32
	_ = Q
	n = m.G0
	c = n - 48
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	m.StepsLeft = b - 1
	q = Fn709(m, p, 8607212, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto e
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 1 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	u = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	m.StepsLeft = b - 1
	w = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	y = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(h)+20))
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = B
	f = A * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, K, 8512871, 8, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+140))
	m.StepsLeft = b - 1
	Q = Fn4539(m, N, P, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8679636, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch F - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	l = 24
	e = e + l
	f = f - l
	goto i
c:
	m.StepsLeft = b - 1
	Fn734(m, g, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	g = k
	goto c
l:
	j = c + 16
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		g = j
		goto c
	}
	k = j
	goto d
k:
	i = c + 32
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 == 0 {
		k = i
		goto d
	}
	g = i
	goto c
}
func Fn495(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, j, u, v, k, e, l, f, n, w, J, K int32
	var o, x, y, z, p, q, L, N, O, A, P, B, Q, r, C, R int32
	var S, D, T, U, g, d, s, V, t, W, X, Y, Z, h, aa, ab int32
	var ac, i, E int32
	F = m.G0
	c = F - 16
	m.G0 = c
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
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 8573995
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if v != 0 {
		goto f
	}
	z = u
g:
	p = z
	q = 0
d:
	m.StepsLeft = b - 1
	L = Fn10497(m, q)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	m.StepsLeft = b - 1
	O = Fn10497(m, N)
	a = m.M
	b = m.StepsLeft
	if L-O == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	B = Fn4502(m, 12622680, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if B != 0 {
		r = B
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if C != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, uint32(D)+20))
	U = *(*int32)(unsafe.Add(a, uint32(D)+16))
	g = U
	d = base.B2i32(C != 0)
	s = T * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto m
	}
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	k = j + 17
	e = u
	l = 4
	f = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	w = 0
	if base.B2i32(n == w)|base.B2i32(l == w) != 0 {
		p = e
		q = f
		goto d
	}
	if f != n {
		goto o
	}
p:
	o = 1
	x = e + o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y != 0 {
		k = k + o
		e = x
		l = l - o
		f = y
		goto n
	}
	z = x
	goto g
o:
	m.StepsLeft = b - 1
	J = Fn10497(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn10497(m, n)
	a = m.M
	b = m.StepsLeft
	if J != K {
		p = e
		q = f
		goto d
	}
	goto p
h:
	m.StepsLeft = b - 1
	A = Fn4501(m, 12622680, 8544455, 4)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	r = P
	goto e
j:
	m.StepsLeft = b - 1
	R = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto k
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if V == 0 {
		i = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 1 {
		i = d
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if X != r {
		i = d
		goto c
	}
	if d == 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aa&64 == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn734(m, l1, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = 1
c:
	E = 24
	g = g + E
	d = i
	s = s - E
	goto l
q:
	m.StepsLeft = b - 1
	Y = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	goto t
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, d, G, e, H, f, I, J, K, g, o, L, h, p int32
	var i, N, j, O, P, q, Q, r, s, t, u, R, v, S, w, c int32
	var k, x, l, T, n, U, V, y, W, z, A, B, C, X, Y int32
	var Z int64
	_, _, _ = I, O, U
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if D != 64 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 6 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch F {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto g
	}
	n = c
h:
	m.StepsLeft = b - 1
	U = Fn5011(m, l0, n, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = n
	A = y
	B = W
i:
	if c != 0 {
		goto j
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = z
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn606(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = v
	goto f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = p + 10
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(N) {
		r = i
		s = h
		t = p
		goto m
	}
	j = i
n:
	m.StepsLeft = b - 1
	O = Fn5011(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = j
	s = q
	t = Q
m:
	u = s + t
	R = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(R)
	Z = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Z
	v = r
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(H) {
		g = e
		o = d
		goto p
	}
	f = e
q:
	m.StepsLeft = b - 1
	I = Fn5011(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	o = K
p:
	L = 92
	*(*uint8)(unsafe.Add(a, uint32(g+o+15))) = uint8(L)
	v = g
	goto c
o:
	f = 1
	goto q
a:
	m.StepsLeft = b
	return
l:
	j = 10
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = x + c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(T) {
		z = l
		A = k
		B = x
		goto i
	}
	n = l
	goto h
j:
	C = 16
	base.MemoryCopy(m, A+B+C, w+C, c)
	goto k
}
func Fn627(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, B, h, C, i, D, j, E, F, G, k, x, c, H, I int32
	var l, J, n, K, o, L, p, N, q, O, P, Q, r, y, e, R int32
	var S, s, T, t, U, z, f, u, V, W, X, g, v, w, Y int32
	_, _, _ = E, O, V
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == A {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d+16))))
	if 31 < uint32(B) {
		d = d + 1
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(D) {
		k = i
		x = h
		goto h
	}
	j = i
i:
	m.StepsLeft = b - 1
	E = Fn5011(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = j
	x = G
h:
	c = 34
	*(*uint8)(unsafe.Add(a, uint32(k+x+15))) = uint8(c)
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	m.StepsLeft = b - 1
	Fn620(m, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		z = c
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) <= uint32(n) {
		f = n
		u = c
		goto b
	}
	g = n
	v = l
	w = c
d:
	*(*uint8)(unsafe.Add(a, uint32(g+v+15))) = uint8(w)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = g
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	V = Fn5011(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	v = X
	w = u
	goto d
c:
	f = 1
	u = z
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(N) {
		r = p
		y = o
		goto k
	}
	q = p
l:
	m.StepsLeft = b - 1
	O = Fn5011(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = q
	y = Q
k:
	e = 39
	*(*uint8)(unsafe.Add(a, uint32(r+y+15))) = uint8(e)
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	m.StepsLeft = b - 1
	Fn628(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		z = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(U) {
		g = t
		v = s
		w = e
		goto d
	}
	f = t
	u = e
	goto b
g:
	j = 1
	goto i
a:
	m.StepsLeft = b
	return
j:
	q = 1
	goto l
}
func Fn692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, l, C, h, D, n, E, F, G, H, i, j, o, I int32
	var e, J, k, p, K, L, q, N, f, r, s, d, O, t, u, v int32
	var w, P, x, Q, y, R, z, S, A, T, U int32
	var V int64
	B = m.G0
	c = B - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 1 {
		goto e
	}
	j = l
f:
	o = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	e = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != 1 {
		goto h
	}
	q = p
i:
	m.StepsLeft = b - 1
	N = Fn3195(m, q, l1)
	a = m.M
	b = m.StepsLeft
	f = N
j:
	r = l1 - 1
	if uint32(r) < uint32(o) {
		goto k
	}
	s = o
l:
	V = *(*int64)(unsafe.Add(a, uint32(I+s*20)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	m.StepsLeft = b - 1
	d = Fn4765(m, c+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	t = 8762000
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	if d != 0 {
		goto o
	}
	u = l0
p:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	if f != 0 {
		goto q
	}
	v = 8762000
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if f != 0 {
		goto s
	}
	w = 8762000
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584483, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	A = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	if z&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(U == 0)
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 1 {
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E&252 != 204 {
		i = h
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	i = H
d:
	j = i
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	f = 0
	goto j
h:
	m.StepsLeft = b - 1
	L = Fn3189(m, k)
	a = m.M
	b = m.StepsLeft
	q = L
	goto i
k:
	s = r
	goto l
m:
	t = 8702443
	goto n
o:
	u = d + 16
	goto p
q:
	v = f
	goto r
s:
	w = 8708048
	goto t
u:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn836(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, j, t, d, u, v, k, w, e, x, y, l, z, f int32
	var A, B, n, C, g, D, E, o, F, h, G, H, p, I, i, J int32
	var K, q, L, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if A&64 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if G&64 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if J&64 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4930(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn876(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, e, ac, H, ad, ae, n, aL, af, c, aM, ag, aN, ah, ai, aO int32
	var I, J, aP, K, L, aj, ak, f, d, al, am, aQ, o, r, an, s int32
	var N, ao, O, t, ap, aq, u, P, ar, Q, v, as, w, R, S, T int32
	var x, at, au, av, g, h, p, i, aR, y, z, U, V, aw, W, ax int32
	var ay, X, A, B, C, j, k, l, D, E, az, aA, Y, aB, aC, aD int32
	var F, G, aS, aE, aT, aU, aF, aG, aV, aW, aH, Z, aI, aa, ab, aJ int32
	var aX, aY, q int32
	_ = aT
	aK = m.G0
	e = aK - 16
	m.G0 = e
	ac = l1 >> 31
	H = l1 ^ ac - ac + 1
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn306(m, l0, l4|2, l1, l2, l3, e+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag == 9999 {
		goto h
	}
	aj = 0
	if l4 != 0 {
		goto i
	}
	ak = aj
j:
	f = ak + H
	m.StepsLeft = b - 1
	d = Fn10607(m, f+1)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto k
	}
	if f == 0 {
		goto l
	}
	o = f - 1
	if (d^c)&3 != 0 {
		goto m
	}
	r = 0
	if base.B2i32(c&3 == r)|base.B2i32(o == r) == r {
		goto n
	}
	g = c
	h = o
	p = base.B2i32(o != r)
	i = d
b:
	if p == 0 {
		F = g
		G = i
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(aR == 0)|base.B2i32(uint32(h) < 4) != 0 {
		A = g
		B = i
		C = h
		goto e
	}
	y = g
	z = i
	U = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = -2139062144
	if (16843008-V|V)&aw != aw {
		j = y
		k = z
		l = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	W = 4
	ax = z + W
	ay = y + W
	X = U - W
	if 3 < uint32(X) {
		y = ay
		z = ax
		U = X
		goto o
	}
	A = ay
	B = ax
	C = X
e:
	if C == 0 {
		F = A
		G = B
		goto d
	}
	j = A
	k = B
	l = C
a:
	D = j
	E = k
	az = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aA)
	if aA == 0 {
		F = D
		G = E
		goto d
	}
	Y = 1
	aB = E + Y
	aC = D + Y
	aD = az - Y
	if aD != 0 {
		D = aC
		E = aB
		az = aD
		goto p
	}
	F = aC
	G = aB
d:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aS)
	aE = F
q:
	m.StepsLeft = b - 1
	aT = Fn10596(m, aE)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + (aU - c)
	aF = c - 4
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(aG) % 32)
	m.StepsLeft = b - 1
	Fn295(m, aF)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	if aV == c {
		goto r
	}
s:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = aW
	Z = d
	aI = f
t:
	aa = Z + aI + (aH ^ -1)
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != 0 {
		goto v
	}
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aY)
	q = Z
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 ^ 1
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	if l1 != 0 {
		goto w
	}
	ae = 2
x:
	m.StepsLeft = b - 1
	n = Fn10607(m, ae)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		q = ad
		goto c
	}
	aL = 48
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aL)
	af = n + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	if l1 != 0 {
		aH = af
		Z = n
		aI = H
		goto t
	}
	q = n
	goto c
w:
	ae = H
	goto x
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = c - 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(ai) % 32)
	m.StepsLeft = b - 1
	Fn295(m, ah)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, _consts[15]))
	if aO == c {
		goto y
	}
z:
	if aN == 73 {
		goto A
	}
	I = 8634535
B:
	J = 0
	m.StepsLeft = b - 1
	aP = Fn10596(m, I)
	a = m.M
	b = m.StepsLeft
	K = aP + 1
	m.StepsLeft = b - 1
	L = Fn10607(m, K)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(L == J)|base.B2i32(K == J) == J {
		goto C
	}
D:
	q = L
	goto c
y:
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	goto z
A:
	I = 8640224
	goto B
C:
	base.MemoryCopy(m, L, I, K)
	goto D
i:
	ak = ag
	goto j
k:
	al = c - 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(am) % 32)
	m.StepsLeft = b - 1
	Fn295(m, al)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aQ == c {
		goto E
	}
F:
	q = aj
	goto c
E:
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	goto F
l:
	aE = c
	goto q
m:
	A = c
	B = d
	C = o
	goto e
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(an)
	if an == 0 {
		goto G
	}
	s = f - 2
	N = 0
	ao = 1
	O = d + ao
	t = c + ao
	if base.B2i32(t&3 == N)|base.B2i32(s == N) != 0 {
		g = t
		h = s
		p = base.B2i32(s != N)
		i = O
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	if ap == 0 {
		j = t
		k = O
		l = s
		goto a
	}
	aq = 3
	u = f - aq
	P = 0
	ar = 2
	Q = d + ar
	v = c + ar
	if base.B2i32(v&aq == P)|base.B2i32(u == P) != 0 {
		g = v
		h = u
		p = base.B2i32(u != P)
		i = Q
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(as)
	if as == 0 {
		j = v
		k = Q
		l = u
		goto a
	}
	w = f - 4
	R = 0
	S = 3
	T = d + S
	x = c + S
	if base.B2i32(x&S == R)|base.B2i32(w == R) != 0 {
		g = x
		h = w
		p = base.B2i32(w != R)
		i = T
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	if at == 0 {
		j = x
		k = T
		l = w
		goto a
	}
	au = 4
	av = f - 5
	g = c + au
	h = av
	p = base.B2i32(av != 0)
	i = d + au
	goto b
G:
	j = c
	k = d
	l = o
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	goto s
v:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab + aJ
	aX = 48
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aX)
	aa = aa - aJ
	goto u
}
func Fn1017(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, E, Y, F, Z, G, i, e, aa, ab, s, j, ac, H, I, t int32
	var u, J, K, ad, ae, L, k, N, l, O, af, v, f, ag, ah, w int32
	var g, c, ai, d, aj, ak, al, n, am, P, an, ao, Q, R, o, ap int32
	var aq, p, S, ar, T, as, at, au, x, av, aw, q, U, ax, ay, h int32
	var az, aA, y, V, aB, z, A, B, C, D, aC, aD, aE int32
	var aF, aG, W, X, aH, aI, aJ, aK, aL int64
	_ = aD
	r = 0
	E = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != E {
		goto g
	}
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto h
	}
	y = e
i:
	V = 1
	if y == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = V
	A = 3
	B = i
	C = aB + 16
	D = 0
e:
	m.StepsLeft = b - 1
	Fn672(m, A, z, C, D, B)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	aD = Fn1007(m, f)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	F = 1
	m.StepsLeft = b - 1
	Fn671(m, F, F)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		G = 0
		z = G
		A = E
		B = r
		C = r
		D = G
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		v = s
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j == e {
		v = s
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ac&1 != 0 {
		goto l
	}
	L = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(k == e)
	if k == e {
		l = N
		goto c
	}
	if k != 0 {
		L = k
		goto m
	}
	l = N
c:
	O = l
n:
	if O == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	v = af
f:
	m.StepsLeft = b - 1
	f = Fn1006(m, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = m.G0
	w = 16
	g = ah - w
	m.G0 = g
	c = ab - w
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	d = v - w
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ai != aj {
		goto p
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(W) < uint64(X) {
		o = -1
		goto d
	}
	if uint64(X) < uint64(W) {
		o = 1
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(Q) < uint32(R) {
		o = -1
		goto d
	}
	o = base.B2i32(uint32(R) < uint32(Q))
d:
	switch o {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = ap - aq
	aH = *(*int64)(unsafe.Add(a, uint32(d)))
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	if p < 0 {
		goto s
	}
	S = p
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	T = Fn994(m, g, base.I64_extend_i32_s(p>>31)+(aH-aI), S, ar)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		h = T
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	m.StepsLeft = b - 1
	au = Fn994(m, f, aJ, as, (at^-1)&1)
	a = m.M
	b = m.StepsLeft
	h = au
b:
	m.G0 = g + 16
	if h == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1002(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	y = aA
	goto i
l:
	H = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if H == 0 {
		goto u
	}
	I = H + 1
	t = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = I - 1
	J = 0
	K = base.B2i32(u != J)
	if u == J {
		l = K
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+t)))
	if ae != e {
		I = u
		t = t + 4
		goto v
	}
	l = K
	goto c
u:
	O = 0
	goto n
p:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ak + al
	am = base.B2i32(999999999 < uint32(n))
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	if 999999999 < uint32(n) {
		goto w
	}
	P = n
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	ao = Fn994(m, f, base.I64_extend_i32_u(am)+(aF+aG), P, an)
	a = m.M
	b = m.StepsLeft
	h = ao
	goto b
w:
	P = n - 1000000000
	goto x
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = av - aw
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	if q < 0 {
		goto y
	}
	U = q
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	ay = Fn994(m, f, base.I64_extend_i32_s(q>>31)+(aK-aL), U, ax)
	a = m.M
	b = m.StepsLeft
	h = ay
	goto b
q:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(x)
	h = x
	goto b
s:
	S = p + 1000000000
	goto t
y:
	U = q + 1000000000
	goto z
j:
	z = V
	A = 9
	B = i
	C = r
	D = 18
	goto e
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, e, s, t, u, v, w, f, g, i, j, k, h, l int32
	var n, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, d, o int64
	var p float64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if q == 0 {
		goto b
	}
	c = l0 - 16
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch r - 1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
b:
	m.StepsLeft = b - 1
	C = Fn4399(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	m.StepsLeft = b
	return C
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 2
	m.StepsLeft = b
	return l4
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(o)
	m.StepsLeft = b
	return l4
a:
	if d == -9999999 {
		goto h
	}
	o = d
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int64)(unsafe.Add(a, uint32(B)+8))
	d = N
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+48))
	p = base.F64_div(base.F64_convert_i64_s(L), float64(1e+06))
	if base.F64_eq(p, float64(-1)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l4))) = p
	m.StepsLeft = b
	return l4
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 1937334628 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(z)+72))
	d = K
	goto a
f:
	f = l1 + 16
	g = 8409665
	i = 6
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j == k {
		goto m
	}
	n = j - k
n:
	if n != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int64(*(*int32)(unsafe.Add(a, uint32(x)+68)))
	d = J
	goto a
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch e - 100 {
	case 0:
		goto o
	case 1, 3, 6, 7, 8:
		goto b
	case 2:
		goto j
	case 4:
		goto p
	case 5:
		goto q
	case 9:
		goto i
	default:
	}
	if e == 115 {
		goto r
	}
	if e != 121 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int64)(unsafe.Add(a, uint32(s)))
	d = E
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(w)+40))
	d = I
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int64)(unsafe.Add(a, uint32(v)+32))
	d = H
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int64)(unsafe.Add(a, uint32(u)+24))
	d = G
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int64)(unsafe.Add(a, uint32(t)+16))
	d = F
	goto a
m:
	h = 1
	l = i - h
	if l != 0 {
		f = f + h
		g = g + h
		i = l
		goto l
	}
	n = 0
	goto n
k:
	o = -1
	goto c
g:
	m.StepsLeft = b
	return 0
}
func Fn1212(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, T, s, U, V, t, u, v, w, W, X, e, Y, Z, aa int32
	var d, x, g, ab, ac, c, y, z, A, B, h, i, C, D, E, j int32
	var F, G, k, l, H, I, J, n, K, L, ad, N, o, p, O, P int32
	var Q, q, R, S, ae, af, ag int32
	f = 0
	r = 1
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != r {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V == 7 {
		goto e
	}
	t = 9
	u = 6
	v = 1
	w = l0 + 48
f:
	m.StepsLeft = a - 1
	Fn672(m, t, v, 0, u, w)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
g:
	m.StepsLeft = a
	return
e:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn1209(m, X-16, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(e)+20))
	aa = *(*int32)(unsafe.Add(b, uint32(e)+16))
	d = aa
	x = f
	g = Z
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if ab&4 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = ac
	y = d + 24
j:
	if c == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(z == 0)|base.B2i32(z == 10) != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch A - 1 {
	case 0:
		goto k
	case 1, 2, 4:
		goto b
	case 3:
		goto l
	case 5:
		goto m
	default:
	}
	if A != 11 {
		goto b
	}
	B = c + 16
	h = B
	i = 8525146
	C = 11
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == E {
		goto o
	}
	G = D - E
p:
	if G == 0 {
		goto a
	}
	k = B
	l = 8525078
	H = 11
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I == J {
		goto r
	}
	L = I - J
s:
	if L != 0 {
		goto b
	}
a:
	d = y
	x = c
	g = g - 1
	goto h
d:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		t = r
		u = f
		v = f
		w = 0
		goto f
	}
c:
	m.StepsLeft = a
	return
i:
	c = x
	y = d + 16
	goto j
b:
	af = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1147(m, af, c, d)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto a
l:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if ae == 1937334628 {
		goto a
	}
	goto b
m:
	o = c + 16
	p = 8409665
	O = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if P == Q {
		goto u
	}
	S = P - Q
v:
	if S != 0 {
		goto b
	}
	goto a
k:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	N = ad - 100
	if base.B2i32(21 < uint32(N))|base.B2i32(int32(1)<<(uint(N)%32)&2130485 == 0) != 0 {
		goto b
	}
	goto a
o:
	j = 1
	F = C - j
	if F != 0 {
		h = h + j
		i = i + j
		C = F
		goto n
	}
	G = 0
	goto p
r:
	n = 1
	K = H - n
	if K != 0 {
		k = k + n
		l = l + n
		H = K
		goto q
	}
	L = 0
	goto s
u:
	q = 1
	R = O - q
	if R != 0 {
		o = o + q
		p = p + q
		O = R
		goto t
	}
	S = 0
	goto v
}
func Fn1214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, i, x, j, y, g, z, A, k, l, B, n, o, p int32
	var q, C, d, D, r, s, e, E, t, F, h, u, G, H, v, I int32
	var J, K, L, N, O, P, Q, R int32
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn689(m, g, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
	n = 9
	o = g
	p = k
	q = 4
g:
	m.StepsLeft = b - 1
	Fn672(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if r != 0 {
		goto i
	}
	s = 9192484
j:
	m.StepsLeft = b - 1
	e = Fn1033(m, d+16, D, c+28, s)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < F {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if L == 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8432898, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.StepsLeft = b - 1
	Fn973(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn982(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
e:
	j = 1
	m.StepsLeft = b - 1
	Fn671(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		n = i
		o = f
		p = f
		q = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	d = A
	goto c
i:
	s = r
	goto j
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if u != 0 {
		goto m
	}
	v = 32
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(v)
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8460205, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	v = u
	goto n
l:
	m.StepsLeft = b - 1
	Fn1215(m, l1, e, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1216(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, i, x, j, y, g, z, A, k, l, B, n, o, p int32
	var q, C, d, D, r, s, e, E, t, F, h, u, G, H, v, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn689(m, g, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
	n = 9
	o = g
	p = k
	q = 4
g:
	m.StepsLeft = b - 1
	Fn672(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if r != 0 {
		goto i
	}
	s = 9192484
j:
	m.StepsLeft = b - 1
	e = Fn1033(m, d+16, D, c+28, s)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < F {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if N == 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn4470(m, O, 8432898, c+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn973(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn982(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
e:
	j = 1
	m.StepsLeft = b - 1
	Fn671(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		n = i
		o = f
		p = f
		q = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	d = A
	goto c
i:
	s = r
	goto j
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if u != 0 {
		goto m
	}
	v = 32
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(v)
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn4470(m, I, 8460205, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	v = u
	goto n
l:
	m.StepsLeft = b - 1
	Fn1215(m, l1, e, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1396(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, i, f, u, e, v, w, x, j, k, l, g, c, n, o int32
	var y, d, z, p, A, q, B, C, D, E, r, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, s int32
	_, _, _, _, _, _, _, _ = w, B, D, G, I, L, O, Q
	h = 0
	t = m.G0
	i = 16
	f = t - i
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l1
	u = m.G0
	e = u - i
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, _consts[19]))
	if v == h {
		goto e
	}
f:
	j = 0
	if j < l0 {
		goto g
	}
	k = j
h:
	l = l0 - 1
	g = l1
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, _consts[19]))
	if c == k {
		goto j
	}
	if n == 0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(b, _consts[19]))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if A != 0 {
		goto n
	}
	q = p
o:
	if q == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	D = Fn1306(m, 8724185, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(b, _consts[19]))
	if K == 0 {
		goto q
	}
	if c != l {
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn1306(m, 8761975, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	g = g + 4
	c = c + 1
	goto i
e:
	m.StepsLeft = a - 1
	w = Fn1306(m, 8648810, 4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	k = l0
	goto h
j:
	if n == 0 {
		goto r
	}
d:
	s = 16
	m.G0 = e + s
	m.G0 = f + s
	m.StepsLeft = a
	return
k:
	if c != 0 {
		goto s
	}
	o = 8570052
t:
	*(*int32)(unsafe.Add(b, uint32(e))) = o
	m.StepsLeft = a - 1
	Fn1392(m, 8664137, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
s:
	o = 8401572
	goto t
n:
	m.StepsLeft = a - 1
	r = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	G = Fn1306(m, d, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l <= c {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn1306(m, 8723153, 4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	z = *(*int32)(unsafe.Add(b, _consts[19]))
	q = z
	goto o
p:
	m.StepsLeft = a - 1
	B = Fn1306(m, 8649060, 15)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn1405(m, d, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	L = Fn1306(m, 8649403, 6)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = a - 1
	Q = Fn1306(m, 8747041, 6)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1408(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, x, g, k, l, n, y, o, p, q, r, z, s, t int32
	var u, A, v, B, C, f, d, e, D, w, E, c, F, G, H, I int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		goto b
	}
	g = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto e
	}
	l = 1
	if k == l {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn689(m, g, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n != 0 {
		t = n
		goto c
	}
	o = 9
	p = 5
	q = g
	r = l
f:
	m.StepsLeft = b - 1
	Fn672(m, o, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(I)
	m.StepsLeft = b
	return
c:
	u = t + 16
	m.StepsLeft = b - 1
	A = Fn10596(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn4500(m, 12622680, u, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	f = 0
h:
	if f == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn10596(m, f)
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
	w = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+w))) = uint8(E)
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto b
	}
	t = s
	goto c
d:
	i = 1
	j = 0
	m.StepsLeft = b - 1
	Fn671(m, j, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = i
		p = j
		q = 0
		r = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(v)+48))
	f = C
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, w, f, d)
	goto k
}
func Fn1449(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, p, i, j, q, r, f, e, g, s, c, t, u, v, w int32
	var x, y, z, A, k, B, C, D, E, F, G, H, I, J, K, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, X, h, n, Y int32
	_, _, _, _, _, _, _, _, _, _ = x, z, C, E, H, K, O, Q, T, W
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 != 0 {
		goto d
	}
	i = 0
e:
	j = *(*int32)(unsafe.Add(b, _consts[22]))
	q = *(*int32)(unsafe.Add(b, uint32(j)+20))
	r = *(*int32)(unsafe.Add(b, uint32(j)+16))
	f = r
	e = 1
	g = q * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	i = p
	goto e
g:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if s == 0 {
		h = e
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	t = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if t != i {
		h = e
		goto c
	}
	if e != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(b, _consts[19]))
	if w == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	N = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	O = Fn1306(m, l+16, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn1306(m, 8723153, 4)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1450(m, c, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn1306(m, 8723153, 4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1450(m, c, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn1306(m, 8761975, 1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	h = 0
c:
	n = 24
	f = f + n
	e = h
	g = g - n
	goto f
i:
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 8537847
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 8537860
	*(*int32)(unsafe.Add(b, uint32(d))) = 8532834
	m.StepsLeft = a - 1
	Fn1394(m, 3, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto j
	}
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	x = Fn1306(m, 8648810, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn1306(m, 8664267, 14)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	B = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	C = Fn1306(m, k+16, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn1306(m, 8664117, 19)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1450(m, c, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn1306(m, 8664117, 19)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1450(m, c, 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn1306(m, 8747036, 11)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
h:
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var a0, a1, a2, c, a3, d, J, b8, a4, K, ax, L, b9, a5, N, ay int32
	var O, ca, az, P, aA, Q, cb, a6, a7, l, n, F, a8, cc, R, aB int32
	var cd, a9, ba, bb, bc, aC, bd, aD, u, v, S, be, ce, bf, bg, h int32
	var bh, e, T, cf, bi, U, aE, V, cg, bj, W, aF, X, ch, aG, Y int32
	var aH, Z, ci, bk, bl, o, p, G, bm, cj, aa, aI, ck, bn, bo, bp int32
	var bq, aJ, br, aK, w, x, ab, bs, cl, bt, bu, bv, y, bw, bx, aL int32
	var aM, by, bz, bA, cm, cn, f, g, i, bB, bC, ac, bD, co, cp, cq int32
	var cr, ad, j, ae, cs, af, aN, ag, ct, ah, aO, ai, cu, bE, aj, aP int32
	var ak, cv, bF, q, r, H, bG, cw, al, aQ, cx, bH, bI, bJ, bK, aR int32
	var bL, aS, z, A, am, bM, cy, bN, bO, bP, B, an, k, ao, cz, ap int32
	var aT, aq, cA, ar, aU, as, cB, bQ, at, aV, au, cC, bR, s, t, I int32
	var bS, cD, av, aW, cE, bT, bU, bV, bW, aX, bX, aY, C, D, aw, bY int32
	var cF, bZ, b0, b1, E, b2, b3, b4, b5, aZ, b6, b7 int32
	a0 = 0
	if l3 == a0 {
		aZ = l0
		goto i
	}
	if uint32(l2) < uint32(l3) {
		goto o
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[23]))))
	c = base.I32_extend8_s(a2)
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[24]))))
	d = base.I32_extend8_s(a3)
	J = 0
	if base.B2i32(l0&3 == J)|base.B2i32(l2 == J) == J {
		goto p
	}
	l = l0
	n = l2
	F = base.B2i32(l2 != J)
e:
	if F == 0 {
		goto j
	}
	a8 = d & 255
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(a8 == cc)|base.B2i32(uint32(n) < 4) == 0 {
		goto q
	}
	bd = l
	aD = n
r:
	if aD == 0 {
		goto j
	}
	u = bd
	v = aD
a:
	S = u
	be = v
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if d&255 == ce {
		goto t
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		S = S + bf
		be = bg
		goto s
	}
j:
	h = 0
u:
	if a2 != a3 {
		goto v
	}
	y = a0
w:
	if uint32(h) < uint32(y) {
		goto x
	}
	bw = y
y:
	if h != 0 {
		goto z
	}
	bx = y
A:
	if y != 0 {
		goto B
	}
	aL = h
C:
	if l3 == 1 {
		b5 = aL
		goto k
	}
	aM = l0 + l2 - l3
	by = l3 - 1
	bz = l1 + by
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[24]))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[23]))))
	f = h
	g = y
	i = aL
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = 0
	if base.B2i32(i == bB)|base.B2i32(uint32(aM) < uint32(i)) != 0 {
		aZ = bB
		goto i
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(i+by))))
	if base.B2i32(bC != cm)&base.B2i32(bC != cn) == 0 {
		goto E
	}
F:
	if f == i {
		goto G
	}
	B = f
H:
	if g == i {
		goto I
	}
	E = g
J:
	if uint32(B) < uint32(E) {
		goto K
	}
	b2 = E
L:
	if B != 0 {
		goto M
	}
	b3 = E
N:
	if E != 0 {
		goto O
	}
	b4 = B
P:
	f = B
	g = E
	i = b4
	goto D
i:
	m.StepsLeft = a
	return aZ
o:
	aZ = 0
	goto i
p:
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b8 == d&255 {
		goto Q
	}
	a4 = 1
	K = l2 - a4
	ax = 0
	L = l0 + a4
	if base.B2i32(L&3 == ax)|base.B2i32(K == ax) != 0 {
		l = L
		n = K
		F = base.B2i32(K != ax)
		goto e
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if b9 == d&255 {
		u = L
		v = K
		goto a
	}
	a5 = 2
	N = l2 - a5
	ay = 0
	O = l0 + a5
	if base.B2i32(O&3 == ay)|base.B2i32(N == ay) != 0 {
		l = O
		n = N
		F = base.B2i32(N != ay)
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ca == d&255 {
		u = O
		v = N
		goto a
	}
	az = 3
	P = l2 - az
	aA = 0
	Q = l0 + az
	if base.B2i32(Q&az == aA)|base.B2i32(P == aA) != 0 {
		l = Q
		n = P
		F = base.B2i32(P != aA)
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cb == d&255 {
		u = Q
		v = P
		goto a
	}
	a6 = 4
	a7 = l2 - a6
	l = l0 + a6
	n = a7
	F = base.B2i32(a7 != 0)
	goto e
Q:
	u = l0
	v = l2
	goto a
q:
	R = l
	aB = n
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = *(*int32)(unsafe.Add(b, uint32(R)))
	a9 = cd ^ a8*16843009
	ba = -2139062144
	if (16843008-a9|a9)&ba != ba {
		u = R
		v = aB
		goto a
	}
	bb = 4
	bc = R + bb
	aC = aB - bb
	if 3 < uint32(aC) {
		R = bc
		aB = aC
		goto R
	}
	bd = bc
	aD = aC
	goto r
t:
	h = S
	goto u
v:
	if h != 0 {
		goto S
	}
	bh = l2
T:
	if l3 == 1 {
		goto U
	}
	e = l2
V:
	T = 0
	if base.B2i32(l0&3 == T)|base.B2i32(e == T) == T {
		goto W
	}
	o = l0
	p = e
	G = base.B2i32(e != T)
f:
	if G == 0 {
		goto l
	}
	bm = c & 255
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(bm == cj)|base.B2i32(uint32(p) < 4) == 0 {
		goto X
	}
	br = o
	aK = p
Y:
	if aK == 0 {
		goto l
	}
	w = br
	x = aK
b:
	ab = w
	bs = x
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if c&255 == cl {
		goto aa
	}
	bt = 1
	bu = bs - bt
	if bu != 0 {
		ab = ab + bt
		bs = bu
		goto Z
	}
l:
	bv = 0
ab:
	y = bv
	goto w
S:
	bh = h - l0
	goto T
U:
	e = bh
	goto V
W:
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cf == c&255 {
		goto ac
	}
	bi = 1
	U = e - bi
	aE = 0
	V = l0 + bi
	if base.B2i32(V&3 == aE)|base.B2i32(U == aE) != 0 {
		o = V
		p = U
		G = base.B2i32(U != aE)
		goto f
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if cg == c&255 {
		w = V
		x = U
		goto b
	}
	bj = 2
	W = e - bj
	aF = 0
	X = l0 + bj
	if base.B2i32(X&3 == aF)|base.B2i32(W == aF) != 0 {
		o = X
		p = W
		G = base.B2i32(W != aF)
		goto f
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if ch == c&255 {
		w = X
		x = W
		goto b
	}
	aG = 3
	Y = e - aG
	aH = 0
	Z = l0 + aG
	if base.B2i32(Z&aG == aH)|base.B2i32(Y == aH) != 0 {
		o = Z
		p = Y
		G = base.B2i32(Y != aH)
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ci == c&255 {
		w = Z
		x = Y
		goto b
	}
	bk = 4
	bl = e - bk
	o = l0 + bk
	p = bl
	G = base.B2i32(bl != 0)
	goto f
ac:
	w = l0
	x = e
	goto b
X:
	aa = o
	aI = p
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ck = *(*int32)(unsafe.Add(b, uint32(aa)))
	bn = ck ^ bm*16843009
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		w = aa
		x = aI
		goto b
	}
	bp = 4
	bq = aa + bp
	aJ = aI - bp
	if 3 < uint32(aJ) {
		aa = bq
		aI = aJ
		goto ad
	}
	br = bq
	aK = aJ
	goto Y
aa:
	bv = ab
	goto ab
x:
	bw = h
	goto y
z:
	bx = bw
	goto A
B:
	aL = bx
	goto C
k:
	m.StepsLeft = a
	return b5
E:
	ac = 1
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = l1 + ac
	if uint32(bz) <= uint32(bD) {
		b5 = i
		goto k
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(co)+uint32(_consts[24]))))
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(ac+i))))
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(cq)+uint32(_consts[24]))))
	if cp == cr {
		ac = ac + 1
		goto ae
	}
	goto F
G:
	ad = f + 1
	j = aM - f
	ae = 0
	if base.B2i32(ad&3 == ae)|base.B2i32(j == ae) == ae {
		goto af
	}
	q = ad
	r = j
	H = base.B2i32(j != ae)
g:
	if H == 0 {
		goto m
	}
	bG = d & 255
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(bG == cw)|base.B2i32(uint32(r) < 4) == 0 {
		goto ag
	}
	bL = q
	aS = r
ah:
	if aS == 0 {
		goto m
	}
	z = bL
	A = aS
c:
	am = z
	bM = A
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if d&255 == cy {
		goto aj
	}
	bN = 1
	bO = bM - bN
	if bO != 0 {
		am = am + bN
		bM = bO
		goto ai
	}
m:
	bP = 0
ak:
	B = bP
	goto H
af:
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cs == d&255 {
		goto al
	}
	af = j - 1
	aN = 0
	ag = f + 2
	if base.B2i32(ag&3 == aN)|base.B2i32(af == aN) != 0 {
		q = ag
		r = af
		H = base.B2i32(af != aN)
		goto g
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if ct == d&255 {
		z = ag
		A = af
		goto c
	}
	ah = j - 2
	aO = 0
	b6 = 3
	ai = f + b6
	if base.B2i32(ai&b6 == aO)|base.B2i32(ah == aO) != 0 {
		q = ai
		r = ah
		H = base.B2i32(ah != aO)
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if cu == d&255 {
		z = ai
		A = ah
		goto c
	}
	bE = 3
	aj = j - bE
	aP = 0
	ak = f + 4
	if base.B2i32(ak&bE == aP)|base.B2i32(aj == aP) != 0 {
		q = ak
		r = aj
		H = base.B2i32(aj != aP)
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cv == d&255 {
		z = ak
		A = aj
		goto c
	}
	bF = j - 4
	q = f + 5
	r = bF
	H = base.B2i32(bF != 0)
	goto g
al:
	z = ad
	A = j
	goto c
ag:
	al = q
	aQ = r
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = *(*int32)(unsafe.Add(b, uint32(al)))
	bH = cx ^ bG*16843009
	bI = -2139062144
	if (16843008-bH|bH)&bI != bI {
		z = al
		A = aQ
		goto c
	}
	bJ = 4
	bK = al + bJ
	aR = aQ - bJ
	if 3 < uint32(aR) {
		al = bK
		aQ = aR
		goto am
	}
	bL = bK
	aS = aR
	goto ah
aj:
	bP = am
	goto ak
I:
	an = g + 1
	k = aM - g
	ao = 0
	if base.B2i32(an&3 == ao)|base.B2i32(k == ao) == ao {
		goto an
	}
	s = an
	t = k
	I = base.B2i32(k != ao)
h:
	if I == 0 {
		goto n
	}
	bS = c & 255
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if base.B2i32(bS == cD)|base.B2i32(uint32(t) < 4) == 0 {
		goto ao
	}
	bX = s
	aY = t
ap:
	if aY == 0 {
		goto n
	}
	C = bX
	D = aY
d:
	aw = C
	bY = D
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if c&255 == cF {
		goto ar
	}
	bZ = 1
	b0 = bY - bZ
	if b0 != 0 {
		aw = aw + bZ
		bY = b0
		goto aq
	}
n:
	b1 = 0
as:
	E = b1
	goto J
an:
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if cz == c&255 {
		goto at
	}
	ap = k - 1
	aT = 0
	aq = g + 2
	if base.B2i32(aq&3 == aT)|base.B2i32(ap == aT) != 0 {
		s = aq
		t = ap
		I = base.B2i32(ap != aT)
		goto h
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if cA == c&255 {
		C = aq
		D = ap
		goto d
	}
	ar = k - 2
	aU = 0
	b7 = 3
	as = g + b7
	if base.B2i32(as&b7 == aU)|base.B2i32(ar == aU) != 0 {
		s = as
		t = ar
		I = base.B2i32(ar != aU)
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cB == c&255 {
		C = as
		D = ar
		goto d
	}
	bQ = 3
	at = k - bQ
	aV = 0
	au = g + 4
	if base.B2i32(au&bQ == aV)|base.B2i32(at == aV) != 0 {
		s = au
		t = at
		I = base.B2i32(at != aV)
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cC == c&255 {
		C = au
		D = at
		goto d
	}
	bR = k - 4
	s = g + 5
	t = bR
	I = base.B2i32(bR != 0)
	goto h
at:
	C = an
	D = k
	goto d
ao:
	av = s
	aW = t
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = *(*int32)(unsafe.Add(b, uint32(av)))
	bT = cE ^ bS*16843009
	bU = -2139062144
	if (16843008-bT|bT)&bU != bU {
		C = av
		D = aW
		goto d
	}
	bV = 4
	bW = av + bV
	aX = aW - bV
	if 3 < uint32(aX) {
		av = bW
		aW = aX
		goto au
	}
	bX = bW
	aY = aX
	goto ap
ar:
	b1 = aw
	goto as
K:
	b2 = B
	goto L
M:
	b3 = b2
	goto N
O:
	b4 = b3
	goto P
}
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, b, d, J, j, K, L, N, v, O, e, w, P, Q, f, g int32
	var h, R, k, S, T, U, x, V, y, W, X, l, i, n, Y, z int32
	var o, p, q, A, B, C, r, D, s, E, F, t, G, H, Z, u int32
	var aa int32
	I = m.G0
	b = I - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 6 {
		f = l1
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	if j&65280 != 0 {
		goto f
	}
	v = j
g:
	if v&255 == 6 {
		goto h
	}
	e = b + 16
	m.StepsLeft = c - 1
	w = Fn702(m, e, 1)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w != 0 {
		f = e
		g = w
		goto b
	}
	m.StepsLeft = c - 1
	Fn677(m, 1, 4, e)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = e
	H = l2
i:
	m.StepsLeft = c - 1
	Fn4647(m, G)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = H
j:
	if u == b {
		goto k
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 6 {
		l = l2
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if k&65280 != 0 {
		goto l
	}
	x = k
m:
	if x&255 == 6 {
		goto n
	}
	m.StepsLeft = c - 1
	y = Fn702(m, b, 2)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		l = b
		i = y
		goto c
	}
	m.StepsLeft = c - 1
	Fn677(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = b
o:
	if f != b+16 {
		u = t
		goto j
	}
	G = f
	H = t
	goto i
f:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	v = N
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = b + 16
	g = O
	goto b
a:
	m.StepsLeft = c
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(n) <= uint32(Y) {
		goto p
	}
	F = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	t = l
	goto o
l:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	x = U
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	l = b
	i = V
	goto c
p:
	z = 16
	o = 0
	if n == o {
		s = o
		goto e
	}
	p = g + z
	q = i + z
	A = n
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if B == C {
		goto s
	}
	s = B - C
e:
	if s != 0 {
		goto t
	}
	E = 3
u:
	F = E
	goto q
s:
	r = 1
	D = A - r
	if D != 0 {
		p = p + r
		q = q + r
		A = D
		goto r
	}
	s = o
	goto e
t:
	E = 2
	goto u
k:
	m.StepsLeft = c - 1
	Fn4647(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1643(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, l, F, n, i, G, H, o, p, I, q, r, s, t, J int32
	var j, g, c, K, u, L, N, h, e, d, f, v, w, x, y, z int32
	var A, B, O, P, C, D int32
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto e
	}
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, i, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		j = p
		goto b
	}
	q = o
	r = 9
	s = i
	t = 4
g:
	m.StepsLeft = b - 1
	Fn672(m, r, q, 0, t, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	c = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	u = c + 16
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(u+g))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = c + 16
	e = N
	d = h
	f = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h+O != d {
		goto k
	}
l:
	m.StepsLeft = b
	return
e:
	l = 1
	m.StepsLeft = b - 1
	Fn671(m, l, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	j = H
	goto b
h:
	base.MemoryCopy(m, u, j+16, g)
	goto i
d:
	e = C
	d = d + 1
	f = D
	goto c
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 92 {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
		B = 1
		C = e - B
		D = f + B
		goto d
	}
	w = 1
	x = f + w
	if e == w {
		e = 0
		f = x
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y != 48 {
		goto m
	}
	z = 0
n:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	A = 2
	C = e - A
	D = f + A
	goto d
m:
	z = y
	goto n
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - h
	goto l
}
func Fn1669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, l, B, n, g, C, D, o, p, E, q, r, s, t, F int32
	var d, h, G, e, H, u, I, f, v, w, c, x, y, i, J, j int32
	var K, z int32
	k = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != k {
		goto d
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, g, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
	q = o
	r = 9
	s = g
	t = 4
f:
	m.StepsLeft = b - 1
	Fn672(m, r, q, 0, t, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = 16
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = f + e
	w = d + f
	if uint32(w) < uint32(d+I+u) {
		goto i
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(J)
	j = e
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K&64 != 0 {
		goto k
	}
	z = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
d:
	l = 1
	m.StepsLeft = b - 1
	Fn671(m, l, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	d = D
	goto b
g:
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	j = G
	goto j
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32((c-97)&255) <= 25 {
		goto m
	}
	if 25 < uint32((c-65)&255) {
		i = c
		goto c
	}
	if uint32(c&255) < 78 {
		goto n
	}
	y = -78
o:
	i = c + y + 65
c:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(i)
	f = f + 1
	goto h
m:
	if uint32(c&255) < 110 {
		goto p
	}
	x = -110
q:
	i = c + x + 97
	goto c
p:
	x = -84
	goto q
n:
	y = -52
	goto o
k:
	z = 6
	goto l
}
func Fn1706(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, g, z, h, i, A, B, q, r, s, C, D, j, k int32
	var E, t, u, F, G, l, n, o, p, H, I, v, J, K, L, N int32
	var e, f, w, x, O int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto i
	}
	if g == 0 {
		goto j
	}
	h = l0 + 48
	i = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch A - i {
	case 0:
		q = i
		r = d
		goto c
	default:
	case 3:
		goto k
	}
	s = 1
	m.StepsLeft = b - 1
	C = Fn696(m, h, c+12, s)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		l = h
		n = i
		o = s
		p = 9
		goto d
	}
	j = 0
l:
	if g != 2 {
		goto e
	}
	k = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto m
	}
	u = 2
	m.StepsLeft = b - 1
	F = Fn696(m, k, c+8, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	l = k
	n = 0
	o = u
	p = 9
d:
	m.StepsLeft = b - 1
	Fn672(m, p, o, 0, n, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(O)
	goto o
g:
	L = 12628684
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[27])) = N
	e = 1
	f = 12628696
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 624 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 624
	m.StepsLeft = b - 1
	Fn1516(m, L)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	Fn1521(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[29])) = 1
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586610, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	if j != 0 {
		goto b
	}
	goto g
h:
	if v == 1 {
		goto r
	}
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn671(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = d
		n = d
		o = d
		p = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	j = q
	goto l
k:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 0
	r = B
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	v = t
	goto h
q:
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(f-w)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e + (int32(uint32(x)>>30)^x)*1812433253
	e = e + 1
	f = f + w
	goto p
}
func Fn1765(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, s, d, t, h, u, v, w, e, x, y, z int32
	var A, B, C, D, E, F, f, i, j, k, G, H, I, J, g, l int32
	var n int32
	var K, L, N, O int64
	_, _ = r, z
	o = m.G0
	b = o - 48
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[30])) = 2
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	m.StepsLeft = c - 1
	r = Fn3203(m, 12711528, 12711576)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d&254 != 2 {
		k = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t == 0 {
		goto c
	}
	e = d
d:
	if e != 2 {
		k = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	m.StepsLeft = c - 1
	z = Fn3203(m, 12711528, 12711576)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B == 4 {
		goto e
	}
	m.StepsLeft = c - 1
	D = Fn4660(m, b, 0)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = D
f:
	if 0 <= f {
		goto g
	}
	i = 1
h:
	if f != 0 {
		goto i
	}
	j = 0
j:
	n = j
k:
	m.G0 = b + 48
	m.StepsLeft = c
	return n
a:
	m.StepsLeft = c
	return 0
b:
	if k == 4 {
		goto l
	}
	m.StepsLeft = c - 1
	H = Fn4660(m, b, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = H
m:
	l = 0
	n = base.B2i32(l < g) - base.B2i32(g < l)
	goto k
c:
	h = 0
	m.StepsLeft = c - 1
	Fn10345(m, h, 8192, 8481627, h)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	e = w
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	f = C
	goto f
g:
	i = -1
	goto h
i:
	j = i
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	g = G
	goto m
}
func Fn1803(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, n, A, o, p, q, r, B, C, c, D, d, E, F, G int32
	var H, I, J, K, s, t, g, h, i, j, L, k, u, v, w, N int32
	var x, O, l, P, Q, R, S, y, T, z, U, V, W int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == e {
		goto d
	}
	o = l0 + 48
	p = 1
	q = 6
	r = 9
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto e
	}
	c = o
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 7 {
		g = c
		h = r
		i = p
		j = q
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(E) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn4533(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I - 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J != 7 {
		g = c
		h = r
		i = p
		j = q
		goto b
	}
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if K&8 == 0 {
		goto g
	}
	s = 1
	if f == s {
		goto h
	}
	t = f
i:
	g = c
	h = 10
	i = t
	j = 0
b:
	m.StepsLeft = b - 1
	Fn672(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	k = l0 + 73
	u = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u - 1
	if v == 0 {
		goto k
	}
	w = k - 9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		goto l
	}
m:
	l = k + 16
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Q = Fn4551(m, P, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		k = l
		u = v
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l-16))))
	if S != 0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4470(m, z, 8594365, z)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	n = 1
	m.StepsLeft = b - 1
	Fn671(m, n, -1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		g = e
		h = n
		i = e
		j = e
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	c = C + 8
	goto f
h:
	t = s
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	m.StepsLeft = b
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l-25)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T - 1
	goto o
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, O, P, Q, R, S, c, v, T, U, V, W, w, X, Y, Z int32
	var aa, x, ab, ac, k, ad, ae, af, e, ag, y, ah, d, z, ai, A int32
	var aj, f, B, ak, al, p, q, am, C, r, D, l, n, an, E, ao int32
	var ap, F, s, G, t, H, aq, ar, as, I, at, J, au, K, L, o int32
	var av, aw, u, h, ax, ay, i, az, N, aA, g int32
	_ = ak
	j = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch O - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = j
	}
a:
	m.StepsLeft = b
	return g
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto m
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aq&4 != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = J + (au|l2)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto d
	}
	o = L + J
	av = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if l2 == av {
		goto p
	}
q:
	K = o + 12
	goto o
l:
	if l1 == 0 {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if R&64 != 0 {
		c = l1
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
	c = l1
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, c, 2, l4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto s
	}
t:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	k = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, x, c, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if k == 0 {
		d = j
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ae != 10 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	e = af + 8
v:
	if e == l5 {
		d = e
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ag == 0 {
		d = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
	d = e
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&64 != 0 {
		g = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = d
		goto a
	}
	if z&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b
	return d
r:
	m.StepsLeft = b - 1
	P = Fn4665(m, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		c = P
		goto f
	}
b:
	m.StepsLeft = b
	return 0
s:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, c, 0, l4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		d = j
		goto c
	}
	goto t
u:
	e = k
	goto v
w:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	if h == 0 {
		g = j
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ax != 10 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ay + 8
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if az == 0 {
		g = i
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	g = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto z
	}
	p = B
A:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(q+(am|p)<<2)))
	if C == -1 {
		goto h
	}
	r = C + q
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == l1 {
		t = r
		goto i
	}
	l = r
	n = D
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(an != p) != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != ao {
		goto j
	}
	m.StepsLeft = b - 1
	ap = Fn10583(m, n+16, l1+16, E)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		t = l
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if F == -1 {
		goto h
	}
	s = F + q
	G = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if G != l1 {
		l = s
		n = G
		goto B
	}
	t = s
i:
	H = t
C:
	h = H
	goto g
z:
	m.StepsLeft = b - 1
	ak = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = al
	goto A
h:
	H = 0
	goto C
D:
	h = u
	goto g
e:
	goto D
d:
	u = 0
	goto e
n:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(ar) <= uint32(l2) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	I = as + l2<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if at != 0 {
		u = I
		goto e
	}
	goto d
p:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aw == 0 {
		u = o
		goto e
	}
	goto q
x:
	i = h
	goto y
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, f, x, y, h, z, i, j, k, l, A, B, n, C int32
	var o, p, D, g, q, E, F, G, H, I, r, d, s, J, K, L int32
	var t, N, u, O, P, e int32
	v = m.G0
	c = v - 80
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if w != 0 {
		goto d
	}
	f = l1 + 8
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	h = Fn4501(m, y+44, 8514852, 4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i | j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = -1
	l = i & j
	m.StepsLeft = b - 1
	A = Fn1978(m, l0, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		e = k
		goto c
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C == l0+8 {
		goto f
	}
	o = 2
g:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	g = c - -64
	q = 0
	m.StepsLeft = b - 1
	Fn3205(m, z, p, D, g, 3, c+16, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if F != 0 {
		goto h
	}
	r = k
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(s)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn786(m, J, s, d+16, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P&-129 | l
	e = r
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
d:
	e = -1
	goto c
e:
	e = 0
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	o = 1
	goto g
h:
	m.StepsLeft = b - 1
	G = Fn4685(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = G - 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var R, S, bN, l, aK, aL, cq, o, bO, bP, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, bQ, T, U, V, W, X, Y, Z, aa, aM, p, bR, ab int32
	var q, aN, d, aO, ac, aP, e, aQ, r, aR, s, aS, t, aT, aU, aV int32
	var aW, aX, cA, cB, bS, u, cC, cD, aY, bT, aZ, bU, bV, cE, a0, n int32
	var c, bW, ad, a1, bX, cF, v, bY, bZ, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, b0, ae, af, ag, ah, ai, aj, ak, al, a2, w, b1, am, x int32
	var a3, f, a4, an, a5, g, a6, y, a7, z, a8, A, a9, ba, bb, bc int32
	var bd, cP, cQ, b2, B, cR, cS, be, b3, bf, b4, b5, b6, bg, cT, C int32
	var b7, b8, cU, cV, cW, cX, cY, cZ, c0, c1, c2, b9, ao, ap, aq, ar int32
	var as, at, au, av, bh, D, ca, aw, E, bi, h, bj, ax, bk, i, bl int32
	var F, bm, G, bn, H, bo, bp, bq, br, bs, c3, c4, cb, I, c5, c6 int32
	var bt, cc, bu, cd, ce, cf, bv, cg, ay, bw, ch, bx, c7, J, ci, cj int32
	var c8, c9, da, db, dc, dd, de, df, dg, ck, az, aA, aB, aC, aD, aE int32
	var aF, aG, by, K, cl, aH, L, bz, j, bA, aI, bB, k, bC, N, bD int32
	var O, bE, P, bF, bG, bH, bI, bJ, dh, di, cm, Q, dj, dk, bK, cn int32
	var bL, co, cp, aJ, bM int32
	R = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if R != 0 {
		goto d
	}
	n = l0
	c = l1
e:
	if 64 <= uint32(c) {
		goto f
	}
	cf = n
	bv = c
g:
	if bv != 0 {
		cg = cf
		ay = bv
		goto a
	}
h:
	m.StepsLeft = b
	return
d:
	S = l2 + 44
	bN = 128 - R
	if uint32(bN) < uint32(l1) {
		goto i
	}
	l = l1
j:
	if l != 0 {
		goto k
	}
l:
	aK = l + R
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aK
	if uint32(aK) < 65 {
		goto b
	}
	aL = aK & -64
	cq = m.G0
	o = cq - 256
	m.G0 = o
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bP = bO + aL
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bP
	if uint32(bP) < uint32(bO) {
		goto m
	}
n:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = S
	T = cs
	U = ct
	V = cu
	W = cv
	X = cw
	Y = cx
	Z = cy
	aa = cz
	aM = int32(uint32(aL) >> 2)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	m.G0 = o + 256
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	a0 = cE & 63
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a0
	if a0 == 0 {
		goto b
	}
	base.MemoryCopy(m, S, S+aL, a0)
b:
	n = l0 + l
	c = l1 - l
	goto e
i:
	l = bN
	goto j
k:
	base.MemoryCopy(m, S+R, l0, l)
	goto l
m:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cr + 1
	goto n
p:
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ + p
	if p != 64 {
		bU = *(*int32)(unsafe.Add(a, uint32(bR)))
		bV = 16711935
		*(*int32)(unsafe.Add(a, uint32(p+o))) = base.I32_rotr(bU&bV, int32(8)) | base.I32_rotr(bU, int32(24))&bV
		p = p + 4
		goto q
	}
	ab = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 192 {
		u = ab + o
		cC = *(*int32)(unsafe.Add(a, uint32(u)))
		cD = *(*int32)(unsafe.Add(a, uint32(u+36)))
		aY = *(*int32)(unsafe.Add(a, uint32(u+56)))
		bT = 4
		aZ = *(*int32)(unsafe.Add(a, uint32(u+bT)))
		*(*int32)(unsafe.Add(a, uint32(u - -64))) = cC + (cD + (base.I32_rotl(aY, int32(15)) ^ base.I32_rotl(aY, int32(13)) ^ int32(uint32(aY)>>10))) + (base.I32_rotl(aZ, int32(25)) ^ base.I32_rotl(aZ, int32(14)) ^ int32(uint32(aZ)>>3))
		ab = ab + bT
		goto r
	}
	aN = 0
	aO = W
	aP = V
	aQ = aa
	aR = Z
	aS = Y
	aT = U
	aV = T
	aX = X
	q = aN
	d = aO
	ac = aP
	e = aQ
	r = aR
	s = aS
	t = aT
	aU = aV
	aW = aX
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 256 {
		bQ = bR
		T = T + aU
		U = t + U
		V = ac + V
		W = d + W
		X = X + aW
		Y = s + Y
		Z = r + Z
		aa = e + aa
		aM = aM - 16
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q+o)))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	bS = cA + (cB + ((ac^t)&d ^ t + aU + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7)))))
	aN = q + 4
	aO = bS + aW
	aP = d
	aQ = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (r&s ^ e&(r^s)) + bS
	aR = e
	aS = r
	aT = ac
	aV = t
	aX = s
	q = aN
	d = aO
	ac = aP
	e = aQ
	r = aR
	s = aS
	t = aT
	aU = aV
	aW = aX
	goto s
a:
	bw = l2 + 44
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if ay != 0 {
		goto t
	}
u:
	bx = ay + ch
	if uint32(bx) < 64 {
		bM = bx
		goto c
	}
	c7 = m.G0
	J = c7 - 256
	m.G0 = J
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cj = ci + 64
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = cj
	if uint32(cj) < uint32(ci) {
		goto v
	}
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	da = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ck = bw
	az = c9
	aA = da
	aB = db
	aC = dc
	aD = dd
	aE = de
	aF = df
	aG = dg
	by = 16
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	m.G0 = J + 256
	aJ = bx + -64
	if aJ == 0 {
		bM = aJ
		goto c
	}
	base.MemoryCopy(m, bw, l2+108, aJ)
	bM = aJ
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bM
	goto h
z:
	cg = ad
	ay = c - (c-1)&-64
	goto a
f:
	if n&3 != 0 {
		goto A
	}
	bg = c & -64
	cT = m.G0
	C = cT - 256
	m.G0 = C
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b8 = b7 + bg
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = b8
	if uint32(b8) < uint32(b7) {
		goto B
	}
C:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = n
	ao = cV
	ap = cW
	aq = cX
	ar = cY
	as = cZ
	at = c0
	au = c1
	av = c2
	bh = int32(uint32(bg) >> 2)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	m.G0 = C + 256
	cf = n + bg
	bv = c & 63
	goto g
A:
	bW = l2 + 44
	ad = n
	a1 = c
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) < 65 {
		goto z
	}
	bX = 64
	base.MemoryCopy(m, bW, ad, bX)
	cF = m.G0
	v = cF - 256
	m.G0 = v
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bZ = bY + bX
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bZ
	if uint32(bZ) < uint32(bY) {
		goto G
	}
H:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = bW
	ae = cH
	af = cI
	ag = cJ
	ah = cK
	ai = cL
	aj = cM
	ak = cN
	al = cO
	a2 = 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	m.G0 = v + 256
	b6 = -64
	ad = ad - b6
	a1 = a1 + b6
	goto F
G:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cG + 1
	goto H
J:
	w = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = b0 + w
	if w != 64 {
		b4 = *(*int32)(unsafe.Add(a, uint32(b1)))
		b5 = 16711935
		*(*int32)(unsafe.Add(a, uint32(w+v))) = base.I32_rotr(b4&b5, int32(8)) | base.I32_rotr(b4, int32(24))&b5
		w = w + 4
		goto K
	}
	am = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 192 {
		B = am + v
		cR = *(*int32)(unsafe.Add(a, uint32(B)))
		cS = *(*int32)(unsafe.Add(a, uint32(B+36)))
		be = *(*int32)(unsafe.Add(a, uint32(B+56)))
		b3 = 4
		bf = *(*int32)(unsafe.Add(a, uint32(B+b3)))
		*(*int32)(unsafe.Add(a, uint32(B - -64))) = cR + (cS + (base.I32_rotl(be, int32(15)) ^ base.I32_rotl(be, int32(13)) ^ int32(uint32(be)>>10))) + (base.I32_rotl(bf, int32(25)) ^ base.I32_rotl(bf, int32(14)) ^ int32(uint32(bf)>>3))
		am = am + b3
		goto L
	}
	a3 = 0
	a4 = ah
	a5 = ag
	a6 = al
	a7 = ak
	a8 = aj
	a9 = af
	bb = ae
	bd = ai
	x = a3
	f = a4
	an = a5
	g = a6
	y = a7
	z = a8
	A = a9
	ba = bb
	bc = bd
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 256 {
		b0 = b1
		ae = ae + ba
		af = A + af
		ag = an + ag
		ah = f + ah
		ai = ai + bc
		aj = z + aj
		ak = y + ak
		al = g + al
		a2 = a2 - 16
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x+v)))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	b2 = cP + (cQ + ((an^A)&f ^ A + ba + (base.I32_rotl(f, int32(26)) ^ base.I32_rotl(f, int32(21)) ^ base.I32_rotl(f, int32(7)))))
	a3 = x + 4
	a4 = b2 + bc
	a5 = f
	a6 = base.I32_rotl(g, int32(30)) ^ base.I32_rotl(g, int32(19)) ^ base.I32_rotl(g, int32(10)) + (y&z ^ g&(y^z)) + b2
	a7 = g
	a8 = y
	a9 = an
	bb = A
	bd = z
	x = a3
	f = a4
	an = a5
	g = a6
	y = a7
	z = a8
	A = a9
	ba = bb
	bc = bd
	goto M
B:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cU + 1
	goto C
E:
	D = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = b9 + D
	if D != 64 {
		cd = *(*int32)(unsafe.Add(a, uint32(ca)))
		ce = 16711935
		*(*int32)(unsafe.Add(a, uint32(D+C))) = base.I32_rotr(cd&ce, int32(8)) | base.I32_rotr(cd, int32(24))&ce
		D = D + 4
		goto N
	}
	aw = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != 192 {
		I = aw + C
		c5 = *(*int32)(unsafe.Add(a, uint32(I)))
		c6 = *(*int32)(unsafe.Add(a, uint32(I+36)))
		bt = *(*int32)(unsafe.Add(a, uint32(I+56)))
		cc = 4
		bu = *(*int32)(unsafe.Add(a, uint32(I+cc)))
		*(*int32)(unsafe.Add(a, uint32(I - -64))) = c5 + (c6 + (base.I32_rotl(bt, int32(15)) ^ base.I32_rotl(bt, int32(13)) ^ int32(uint32(bt)>>10))) + (base.I32_rotl(bu, int32(25)) ^ base.I32_rotl(bu, int32(14)) ^ int32(uint32(bu)>>3))
		aw = aw + cc
		goto O
	}
	bi = 0
	bj = ar
	bk = aq
	bl = av
	bm = au
	bn = at
	bo = ap
	bq = ao
	bs = as
	E = bi
	h = bj
	ax = bk
	i = bl
	F = bm
	G = bn
	H = bo
	bp = bq
	br = bs
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 256 {
		b9 = ca
		ao = ao + bp
		ap = H + ap
		aq = ax + aq
		ar = h + ar
		as = as + br
		at = G + at
		au = F + au
		av = i + av
		bh = bh - 16
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E+C)))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	cb = c3 + (c4 + ((ax^H)&h ^ H + bp + (base.I32_rotl(h, int32(26)) ^ base.I32_rotl(h, int32(21)) ^ base.I32_rotl(h, int32(7)))))
	bi = E + 4
	bj = cb + br
	bk = h
	bl = base.I32_rotl(i, int32(30)) ^ base.I32_rotl(i, int32(19)) ^ base.I32_rotl(i, int32(10)) + (F&G ^ i&(F^G)) + cb
	bm = i
	bn = F
	bo = ax
	bq = H
	bs = G
	E = bi
	h = bj
	ax = bk
	i = bl
	F = bm
	G = bn
	H = bo
	bp = bq
	br = bs
	goto P
t:
	base.MemoryCopy(m, bw+ch, cg, ay)
	goto u
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = c8 + 1
	goto w
y:
	K = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = ck + K
	if K != 64 {
		co = *(*int32)(unsafe.Add(a, uint32(cl)))
		cp = 16711935
		*(*int32)(unsafe.Add(a, uint32(K+J))) = base.I32_rotr(co&cp, int32(8)) | base.I32_rotr(co, int32(24))&cp
		K = K + 4
		goto Q
	}
	aH = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH != 192 {
		Q = aH + J
		dj = *(*int32)(unsafe.Add(a, uint32(Q)))
		dk = *(*int32)(unsafe.Add(a, uint32(Q+36)))
		bK = *(*int32)(unsafe.Add(a, uint32(Q+56)))
		cn = 4
		bL = *(*int32)(unsafe.Add(a, uint32(Q+cn)))
		*(*int32)(unsafe.Add(a, uint32(Q - -64))) = dj + (dk + (base.I32_rotl(bK, int32(15)) ^ base.I32_rotl(bK, int32(13)) ^ int32(uint32(bK)>>10))) + (base.I32_rotl(bL, int32(25)) ^ base.I32_rotl(bL, int32(14)) ^ int32(uint32(bL)>>3))
		aH = aH + cn
		goto R
	}
	bz = 0
	bA = aC
	bB = aB
	bC = aG
	bD = aF
	bE = aE
	bF = aA
	bH = az
	bJ = aD
	L = bz
	j = bA
	aI = bB
	k = bC
	N = bD
	O = bE
	P = bF
	bG = bH
	bI = bJ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 256 {
		ck = cl
		az = az + bG
		aA = P + aA
		aB = aI + aB
		aC = j + aC
		aD = aD + bI
		aE = O + aE
		aF = N + aF
		aG = k + aG
		by = by - 16
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L+J)))
	di = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	cm = dh + (di + ((aI^P)&j ^ P + bG + (base.I32_rotl(j, int32(26)) ^ base.I32_rotl(j, int32(21)) ^ base.I32_rotl(j, int32(7)))))
	bz = L + 4
	bA = cm + bI
	bB = j
	bC = base.I32_rotl(k, int32(30)) ^ base.I32_rotl(k, int32(19)) ^ base.I32_rotl(k, int32(10)) + (N&O ^ k&(N^O)) + cm
	bD = k
	bE = N
	bF = aI
	bH = P
	bJ = O
	L = bz
	j = bA
	aI = bB
	k = bC
	N = bD
	O = bE
	P = bF
	bG = bH
	bI = bJ
	goto S
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, B, d, C, f, c, j, h, i, r, s, k, t, u, v, D int32
	var w, x, l, n, o, E, p, g, F, G, H, I, y, J, K, L int32
	var z, A, e, N int32
	q = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	f = m.G0
	c = f + -64
	m.G0 = c
	j = -2
	h = d + 8
	i = d + 12
	if base.B2i32(h == q)|base.B2i32(i == q) != 0 {
		e = j
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(l2 == r)&base.B2i32(s != r) != 0 {
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != 0 {
		goto c
	}
	t = 1
d:
	if t == 0 {
		e = j
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	m.StepsLeft = b - 1
	v = Fn2092(m, f+-56, 15)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if v != 0 {
		e = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if l0|k != 0 {
		goto e
	}
	w = f + -4
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	x = 0
	l = k
	n = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto h
	}
	o = l
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		goto j
	}
	p = n
k:
	m.StepsLeft = b - 1
	g = Fn2093(m, f+-56, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if g == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = I + p
	*(*int32)(unsafe.Add(a, uint32(h))) = H - y
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(i))) = J - (K + o)
	m.StepsLeft = b - 1
	Fn2095(m, f+-56)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	switch g - 1 {
	case 0:
		e = 0
		goto a
	case 1:
		goto m
	default:
	}
	if y != 0 {
		goto n
	}
	z = -3
o:
	if g == -5 {
		goto p
	}
	A = g
q:
	e = A
a:
	m.G0 = c - -64
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	t = l0
	goto d
b:
	m.StepsLeft = b
	return 0
e:
	w = l0
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	o = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	p = 0
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = G
	l = o
	n = p
	goto g
m:
	e = -3
	goto a
n:
	z = g
	goto o
p:
	A = z
	goto q
}
func Fn2158(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, c, A, B, C, D, E, F, d, G, H, I, J, q, K int32
	var L, N, O, r, i, e, s, P, Q, j, k, R, t, l, u, g int32
	var h, S, v, T, U, w, n, x, o, y, V, W, X, Y, Z, z int32
	var aa, ab int32
	_ = P
	p = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + -12
	m.StepsLeft = b - 1
	B = Fn709(m, A, 8508388, f+-32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E&268435539 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn4986(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 9406028
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I & 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	q = Fn82(m, d, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	N = Fn3152(m, L, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[37]))
	if r != 0 {
		goto i
	}
	i = 12712460
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s == 0 {
		goto k
	}
	j = s
l:
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k+(R|j)<<2)))
	if t == -1 {
		goto c
	}
	l = t + k
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == e {
		o = l
		goto d
	}
	g = l
	h = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(S != j) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != T {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn10583(m, h+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		o = g
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == -1 {
		goto c
	}
	n = w + k
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != e {
		g = n
		h = x
		goto m
	}
	o = n
d:
	y = o
n:
	if y != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + z
	m.StepsLeft = b - 1
	Fn3057(m, d, 0, 8, 2, 1, 45, 8682224, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn78(m, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8437031, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	goto b
i:
	i = r
	goto j
k:
	m.StepsLeft = b - 1
	P = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = Q
	goto l
c:
	y = 0
	goto n
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V + 16
	m.StepsLeft = b - 1
	Fn3057(m, d, 0, 8, 2, 1, 45, 8685659, f+-48)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, e, A, B, C, D, f, E, h, F, G, H, I, J, g int32
	var K, L, N, O, P, Q, c int32
	var R int64
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	j = Fn2227(m, l1, 1, l0, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn2227(m, l1, 2, l0+8, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn2227(m, l1, 16, l0+56, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn2227(m, l1, 32, l0 - -64, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s&4 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if t != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if w == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn2227(m, l1, 4, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z&8 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	P = Fn2227(m, l1, 0, l0+40, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	u = Fn2227(m, l1, 4, l0+32, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = d
		goto b
	}
	R = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = R
	goto c
f:
	e = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		O = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = O | 8
		goto g
	}
	m.StepsLeft = a - 1
	A = Fn2227(m, l1, 0, e, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	f = D
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != e {
		goto k
	}
	g = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+48)) = 0
	m.StepsLeft = a
	return 0
i:
	C = *(*int32)(unsafe.Add(b, uint32(e)+8))
	e = C
	goto h
k:
	E = *(*int32)(unsafe.Add(b, uint32(f)+8))
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	if h == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(F) <= uint32(h) {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l2, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, l2, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = E
	goto j
m:
	K = *(*int32)(unsafe.Add(b, uint32(g)+8))
	L = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, l2, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = K
	goto l
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, o, p, q, z, A, B, i, r, C, j, s, h, e, D int32
	var E, t, d, F, G, u, f, k, g, v, H, w, l, x, n, I int32
	var J, K, L int32
	m.StepsLeft = b - 1
	c = Fn2278(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if p != 0 {
		goto e
	}
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return -1
e:
	if o == 0 {
		goto g
	}
	j = 1
	s = p
h:
	h = j
	e = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if j != 0 {
		goto k
	}
	u = d + 16
l:
	f = u
	k = c + 48
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	l = H - w
	if l != 0 {
		goto n
	}
o:
	x = g + 8
	n = f + l
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		f = n
		k = x
		goto b
	}
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(J)
	f = n + 1
	k = x
	goto b
g:
	if c == 0 {
		goto p
	}
	q = 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != 0 {
		i = q
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		i = q
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = base.B2i32(B != 0)
c:
	r = i
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = base.B2i32(r != 0)
	s = C
	goto h
p:
	r = 0
	goto q
k:
	G = 47
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(G)
	u = d + 17
	goto l
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = h + D - E + base.B2i32(t != 0)
	e = t
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	m.StepsLeft = b
	return v
n:
	base.MemoryCopy(m, f, w, l)
	goto o
f:
	K = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	m.StepsLeft = b
	return 0
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, u, k, e, l, v, n, o, w, p, f, g, x, q, h int32
	var r, y, s, z, b, c, t, i int32
	if uint32(l3) <= 127 {
		goto d
	}
	if uint32(l3) <= 2047 {
		goto e
	}
	if uint32(l3) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l3) {
		goto g
	}
	p = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+p) {
		goto a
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
	b = p
	c = l3&h | -128
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c)
	i = b
c:
	return base.I32_extend8_s(i)
a:
	i = 254
	goto c
d:
	b = 1
	c = l3
	goto b
e:
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(d+j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	u = int32(uint32(l3)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
	b = j
	c = l3&63 | -128
	goto b
f:
	k = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(e+k) {
		goto a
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
	b = k
	c = l3&o | -128
	goto b
g:
	i = 255
	goto c
}
func Fn2523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, s, n, f, b, g, o, h, d, p, i, j, q, c, k, r int32
	var t, e int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(b) < 129 {
		goto e
	}
	if uint32((b+95)&255) <= 62 {
		goto f
	}
	g = b & 255
	if base.B2i32(uint32(g) < 160)|base.B2i32(g == 252) == 0 {
		goto g
	}
h:
	if uint32(f) < uint32(l2) {
		o = b
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	return 3145727
a:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = o & 255
	if uint32(p) < 160 {
		goto i
	}
	i = 193
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	if uint32(d) < 127 {
		goto k
	}
	j = 65
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	q = base.I32_extend8_s(d)
	if base.B2i32(62 < uint32((d+-64)&255))&base.B2i32(-3 <= q) != 0 {
		goto c
	}
	c = d - j + (p-i)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	if 11103 < uint32(c) {
		goto c
	}
	if uint32(c-8836) <= 1879 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if k != 2097151 {
		e = k
		goto a
	}
c:
	r = 2097151
	if q < 0 {
		e = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t - 1
	e = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l
	h = s
	goto b
e:
	return b
f:
	return b + 65216
g:
	if g != 224 {
		e = 2097151
		goto a
	}
	goto h
i:
	i = 129
	goto j
k:
	j = 64
	goto l
m:
	return c + 48508
}
func Fn2543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, A, B, n, e, f, o, C, p, b, D, E, F, q, G int32
	var H, r, h, g, I, s, J, k, l, K, t, L, u, N, v, i int32
	var O, w, P, Q, R, x, S, y, z, T int32
	var U, V int64
	d = l1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l0) < uint32(d) {
		goto h
	}
	e = l0 + 8
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) < uint32(l2) {
		goto j
	}
	m.StepsLeft = c
	return
h:
	j = d - 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(A) <= uint32(B) {
		d = j
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	if uint32(d) < uint32(l1) {
		goto k
	}
	n = j
l:
	d = n
	goto e
k:
	n = d + 8
	goto l
b:
	e = e + 8
	goto i
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(z)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+4))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097151
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 2097151 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if o != 0 {
		goto m
	}
n:
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114110 < uint32(b) {
		h = 9572512
		goto d
	}
	if uint32(b) <= 210041 {
		goto o
	}
	if uint32(b) < 917505 {
		goto a
	}
	if uint32(b) <= 983040 {
		goto p
	}
	if uint32(b) < 1048573 {
		goto a
	}
	r = 9572736
	if uint32(b) < 1048577 {
		h = r
		goto d
	}
	if uint32(b) < 1114109 {
		goto a
	}
	if b != 1114110 {
		h = r
		goto d
	}
a:
	h = 9572512
d:
	g = h
c:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	s = 3
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(s)%32))+uint32(_consts[41]))))
	k = J << (uint(s) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	if uint32(f) < uint32(l) {
		i = p
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))))
	if uint32(l+K) <= uint32(f) {
		i = p
		goto g
	}
	t = 3
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))))
	u = (f-l)<<(uint(t)%32) + L<<(uint(t)%32)
	N = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	if N != 0 {
		goto q
	}
	v = 0
r:
	i = v
g:
	if i != 0 {
		goto s
	}
	if base.B2i32(20 < uint32(f-4449))|base.B2i32(18 < uint32(b-4352)) != 0 {
		goto t
	}
	y = (f+b*21)*28 - 2639516
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = 0
	goto f
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if uint32(C) <= uint32(o) {
		goto b
	}
	goto n
o:
	if uint32(b) <= 83526 {
		goto v
	}
	if uint32(b) < 90368 {
		goto a
	}
	if uint32(b) <= 101874 {
		goto w
	}
	if uint32(b) < 110576 {
		goto a
	}
	q = 2
	G = *(*int32)(unsafe.Add(a, uint32(b<<(uint(q)%32))+uint32(_consts[46])))
	g = G<<(uint(q)%32) + 9572512
	goto c
v:
	if uint32(b) <= 57344 {
		goto x
	}
	if uint32(b) < 63743 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[47]))))
	g = E<<2 + 9572512
	goto c
x:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[40]))))
	g = D<<2 + 9572512
	goto c
w:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[48]))))
	g = F<<2 + 9572512
	goto c
p:
	if uint32(b) <= 917999 {
		goto y
	}
	if b != 983040 {
		goto a
	}
	h = 9572736
	goto d
y:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[49]))))
	g = H<<2 + 9572512
	goto c
q:
	v = u + 10283312
	goto r
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if O != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	P = Fn2549(m, w)
	a = m.M
	c = m.StepsLeft
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[50]))))
	z = R
	goto f
t:
	x = b - 44032
	S = base.I32_rem_u_s(x&65535, int32(28))
	if base.B2i32(11171 < uint32(x))|(S|base.B2i32(26 < uint32(f-4520))) != 0 {
		goto b
	}
	y = f + b - 4519
	goto u
}
func Fn2563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, g, h, v, d, w, L, l, x, n, i, N, O, y, z int32
	var A, P, e, Q, R, j, o, c, p, S, q, B, T, C, D, U int32
	var r, s, V, E, t, F, W, G, X, k, H, I, Y, Z, J, K int32
	if l3 != 0 {
		goto h
	}
	u = l0 + l1<<2
	f = l0
	g = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(u) {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[51])))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	if uint32(w) < uint32(L+g+2) {
		goto k
	}
l:
	j = l0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(u) {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = I + 1
	Y = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(J)
	K = J
o:
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return 2
h:
	K = l3
	goto o
j:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(h) < 128 {
		d = 1
		goto a
	}
	if uint32(h) < 2048 {
		d = 2
		goto a
	}
	if uint32(h) < 65536 {
		d = 3
		goto a
	}
	if uint32(h) < 1114112 {
		goto p
	}
	v = 0
q:
	d = v
a:
	if d != 0 {
		goto r
	}
	m.StepsLeft = b
	return 12
p:
	v = 4
	goto q
r:
	f = f + 4
	g = g + d
	goto i
k:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	x = 2
	n = g + (w-l)<<(uint(x)%32) + x
	if l == l2 {
		goto s
	}
	m.StepsLeft = b - 1
	A = Fn2323(m, l, n)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	if A == 0 {
		goto e
	}
	e = A
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[51]))) = e + n
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53]))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = e + (R - Q)
	goto l
s:
	m.StepsLeft = b - 1
	i = Fn2322(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	z = O - y
	if z == 0 {
		e = i
		goto g
	}
	base.MemoryCopy(m, i, y, z)
	e = i
	goto g
f:
	m.StepsLeft = b
	return 0
n:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[51])))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(c) <= 127 {
		goto t
	}
	if uint32(c) <= 2047 {
		goto u
	}
	if uint32(c) <= 65535 {
		goto v
	}
	if 1114111 < uint32(c) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	if uint32(o) < uint32(r+4) {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = r + s
	V = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(V)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = E + s
	t = 63
	F = 128
	W = int32(uint32(c)>>12)&t | F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(W)
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = G + s
	X = int32(uint32(c)>>6)&t | F
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(X)
	k = c&t | -128
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = H + 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(k)
b:
	j = j + 4
	goto m
c:
	goto b
t:
	k = c
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	if uint32(o) < uint32(p+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = p + 1
	S = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	k = c&63 | -128
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	if uint32(o) < uint32(q+3) {
		goto c
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = q + B
	T = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = C + B
	D = 63
	U = int32(uint32(c)>>6)&D | 128
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	k = c&D | -128
	goto d
	goto b
}
func Fn2645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, E, h, p, d, i, q, r, F, j, G, H, e, s, k int32
	var t, u, I, l, J, K, L, N, O, P, v, w, x, Q, n, o int32
	var R, S, T, U, f, y, z, A, V, W, g, B, X, C int32
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if E == 4 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8762000
f:
	m.StepsLeft = a - 1
	Fn2586(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = 0
	Q = m.G0
	n = Q - 32
	m.G0 = n
	o = 1
	R = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch R {
	case 0, 5:
		f = o
		goto b
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
d:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = base.B2i32(U == 7)
b:
	if f != 0 {
		g = x
		goto c
	}
	if w != 0 {
		goto i
	}
	y = 0
j:
	if y == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	A = Fn2594(m, l0, 0, v, w, 13, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n != 12710528 {
		g = A
		goto c
	}
	m.StepsLeft = a - 1
	Fn2587(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = A
c:
	m.G0 = n + 32
	B = 0
	if g == B {
		C = B
		goto l
	}
	m.StepsLeft = a - 1
	Fn2636(m, l2, 8409511)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
m:
	C = -1
l:
	m.G0 = c + 32
	m.StepsLeft = a
	return C
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h < 0 {
		goto n
	}
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(H)
	e = h
	s = c + 31
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = s - 1
	t = 10
	u = base.I32_div_u_s(e, t)
	I = e - u*t | 48
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(I)
	if 9 < uint32(e) {
		e = u
		s = k
		goto o
	}
	l = k
p:
	J = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	K = Fn10596(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn2568(m, c+8, J, l, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5007(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
n:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(p)
	d = p - h
	i = c + 30
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 10
	r = base.I32_div_u_s(d, q)
	F = d - r*q | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(F)
	j = i - 1
	if 9 < uint32(d) {
		d = r
		i = j
		goto q
	}
	G = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(G)
	l = j
	goto p
a:
	m.StepsLeft = a
	return 0
g:
	T = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if T == 0 {
		f = o
		goto b
	}
	goto d
h:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if S != 0 {
		goto d
	}
	f = o
	goto b
i:
	y = v
	goto j
k:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+50)) = uint8(z)
	*(*uint16)(unsafe.Add(b, uint32(l0)+48)) = uint16(z)
	g = x
	goto c
}
func Fn2833(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, k, u, l, v, d, w, n, o, x, p, y, f, q int32
	var r, z, g, h, i, j, A, s, B int32
	e = 0
	t = m.G0
	c = t + -64
	m.G0 = c
	k = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != k {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		f = p
		goto c
	}
	y = *(*int32)(unsafe.Add(b, 12))
	s = y
g:
	if 256 <= uint32(s) {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[55])) = 52
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
d:
	m.G0 = c - -64
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn672(m, g, h, 0, j, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto d
e:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		g = k
		h = e
		i = e
		j = e
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	q = 16
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	z = Fn10596(m, f+q)
	b = m.M
	a = m.StepsLeft
	if r == z {
		s = r
		goto g
	}
	g = 9
	h = 1
	i = d
	j = q
	goto a
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, d, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if o != 0 {
		f = o
		goto c
	}
	g = 9
	h = n
	i = d
	j = 16
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 255
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8438792, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
}
func Fn2849(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, x, d, y, n, z, o, A, B, i, C, D, E, F, p, q int32
	var r, s, j, G, H, I, t, u, J, k, v, K, e, f, g, h int32
	var L, N, O, w, P, Q, c, R, S, T, U, V, W, X int32
	_ = U
	l = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 3 {
		goto f
	}
	o = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto i
	}
	r = 9
j:
	if q != 0 {
		goto k
	}
	s = 14
l:
	e = r
	f = o
	g = p
	h = s
b:
	m.StepsLeft = b - 1
	Fn672(m, e, g, 0, h, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
m:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	w = Fn2845(m, O, d+12)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn2839(m, k+16, N, w, Q, -1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn3130(m, G, c+16, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
f:
	n = 3
	m.StepsLeft = b - 1
	Fn671(m, n, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = 1
		f = l
		g = l
		h = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	j = l0 - -64
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto n
	}
	t = 2
	m.StepsLeft = b - 1
	u = Fn689(m, j, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 0 {
		k = u
		goto e
	}
	e = 9
	f = j
	g = t
	h = 4
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D == E {
		goto d
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	r = p
	goto j
k:
	s = 0
	goto l
e:
	v = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 7 {
		goto m
	}
	e = 9
	f = v
	g = 3
	h = 6
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	k = I
	goto e
}
func Fn2896(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, f, r, D, E, k, F, l, G, H, c, g, n, s, I int32
	var J, K, t, u, h, v, w, L, i, N, O, x, P, Q, R, o int32
	var S, j, T, U, V, W, X, d, Y, Z, e, y, p, aa, z, ab int32
	var A, B, ac int32
	q = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	r = l1 + 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	m.StepsLeft = b - 1
	k = Fn4508(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = H
	g = q
	n = G
	s = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = f + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if I&4 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = K
	u = g
	h = J
	v = c + 24
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 0 {
		goto a
	}
	if w == 10 {
		goto g
	}
	i = c
h:
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	x = Fn86(m, i, 8508221, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn903(m, x, 536870915, f+12, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(o == -1)|base.B2i32(1023 < o) != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+S<<2) <= uint32(j) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != T {
		j = j + 4
		goto i
	}
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn4537(m, k, h, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = W
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Y == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(Z != 10)|base.B2i32(y != 1) == 0 {
		goto l
	}
	A = y
	B = e
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
a:
	c = v
	g = u
	n = n - 1
	s = h
	goto c
e:
	t = g
	u = g + 1
	h = s
	v = c + 16
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L + 8
	goto h
j:
	m.StepsLeft = b - 1
	U = Fn4553(m, k, t, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = U
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if z&65280 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ab
	B = p
	goto m
}
func Fn2903(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, j, k, v, f, c, w, x, y, z, l, A, n, g, B int32
	var h, C, o, D, E, F, p, e, q, r, G, s, t, H, I, J int32
	var K, L, N, O, P, Q, i int32
	u = m.G0
	d = u - 16
	m.G0 = d
	m.StepsLeft = b - 1
	j = Fn4501(m, l1, 8492306, 12)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto c
	}
d:
	p = 0
	m.StepsLeft = b - 1
	e = Fn4501(m, l1, 8441718, 7)
	a = m.M
	b = m.StepsLeft
	if e == p {
		i = p
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 10 {
		goto e
	}
	s = e
	t = q
f:
	if t&255 == 7 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4472(m, 8469650, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	i = -1
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	m.StepsLeft = b - 1
	Fn678(m, 1, 8460611, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4930(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn769(m, j, f, f, f, c, d+12)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 12716880 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	o = Fn980(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = 1140
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1141
	goto d
j:
	m.StepsLeft = b - 1
	Fn3162(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	l = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, l, n, int32(156))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	goto q
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = G
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	I = Fn2900(m, l0, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = I
	goto b
}
func Fn2947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, v, g, w, d, x, y, h, z, A, e, B, C, i int32
	var D, E, j, k, l, n, o, p, F, q, G, r, H, s, t, I int32
	var J, K, L, N, O, P, Q int32
	f = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 2 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = b - 1
	z = Fn696(m, d, c+44, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		j = d
		k = h
		goto f
	}
g:
	e = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto h
	}
	i = 2
	m.StepsLeft = b - 1
	D = Fn696(m, e, c+40, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	j = e
	k = i
f:
	l = j
	n = k
	o = 9
i:
	p = 0
	m.StepsLeft = b - 1
	Fn672(m, o, n, p, p, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q < 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(q)
	m.StepsLeft = b - 1
	s = Fn10419(m, c+24)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto l
	}
	t = 0
m:
	if t == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	switch I - 27 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	g = 2
	m.StepsLeft = b - 1
	Fn671(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = f
		n = f
		o = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	goto c
j:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[55])) = s
	t = -1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	m.StepsLeft = b - 1
	Fn4474(m, 8533962, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	J = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8452678, 7, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8452628, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2965(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, B, l, o, p, C, e, D, q, r, E, s, f, t, F, G int32
	var u, v, H, w, x, y, I, g, h, i, j, J, d, z, K, L int32
	var N, O, A, P, c, n, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	_, _, _ = X, Z, ab
	k = 0
	B = m.G0
	l = B - 32
	m.G0 = l
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto h
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	if s != 0 {
		f = s
		goto e
	}
	u = 0
j:
	v = 1
	if o == v {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch H - 2 {
	case 0:
		goto f
	case 1:
		d = v
		goto c
	default:
	}
	w = 2
	x = l0 - -64
	m.StepsLeft = a - 1
	y = Fn693(m, x, w)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if y != 2 {
		goto k
	}
	g = 9
	h = x
	i = 2
	j = w
d:
	m.StepsLeft = a - 1
	Fn672(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = l + 32
	m.StepsLeft = a
	return
c:
	z = u + 16
	m.StepsLeft = a - 1
	K = Fn1424(m, z)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	N = Fn1317(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto g
	}
	A = 0
	m.StepsLeft = a - 1
	Fn4470(m, A, 8471693, A)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	d = base.B2i32(y != 0)
	goto c
f:
	d = 0
	goto c
h:
	p = 1
	m.StepsLeft = a - 1
	Fn671(m, p, 2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		g = p
		h = k
		i = k
		j = k
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	t = 16
	F = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	G = Fn10596(m, f+t)
	b = m.M
	a = m.StepsLeft
	if F == G {
		u = f
		goto j
	}
	g = 9
	h = e
	i = 1
	j = t
	goto d
i:
	q = 1
	m.StepsLeft = a - 1
	r = Fn689(m, e, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto e
	}
	g = 9
	h = e
	i = q
	j = 16
	goto d
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
g:
	c = l + 12
	n = 17
	m.StepsLeft = a - 1
	Q = Fn324(m, 8416223, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = Q
	m.StepsLeft = a - 1
	R = Fn324(m, 8419540, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = R
	m.StepsLeft = a - 1
	S = Fn324(m, 8509402, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = S
	m.StepsLeft = a - 1
	T = Fn324(m, 8570549, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = T
	m.StepsLeft = a - 1
	U = Fn324(m, 8525304, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	m.StepsLeft = a - 1
	V = Fn651(m, z, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto m
	}
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
m:
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	m.StepsLeft = a - 1
	X = Fn1312(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
n:
	m.StepsLeft = a - 1
	Z = Fn1316(m, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn1315(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, B, r, C, e, s, D, t, E, f, g, F, j, c, G int32
	var H, I, k, l, n, u, v, w, o, x, p, J, y, K, L, N int32
	var O, P, z, h, A, Q, i, R int32
	d = *(*int32)(unsafe.Add(b, _consts[58]))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, _consts[59]))
	if e != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if q&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	r = B - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(b, _consts[58])) = 0
	goto g
l:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return
h:
	s = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if s&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	t = D - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = t
	if t != 0 {
		goto b
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(b, _consts[59])) = 0
	goto i
m:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
j:
	if l1 != 0 {
		goto n
	}
	h = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 1024 {
		goto p
	}
	*(*int32)(unsafe.Add(b, _consts[60])) = 0
	goto k
n:
	f = l1
	g = -2128831035
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(l1+l2) {
		goto r
	}
	j = g&1023<<2 + 12624336
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(j)))
	if c != 0 {
		goto t
	}
u:
	m.StepsLeft = a
	return
r:
	F = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	f = f + 1
	g = F ^ g*16777619
	goto q
c:
	j = c + 12
	goto s
t:
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != G {
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	if l2 != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+4))
	k = 0
	if l2 == k {
		p = k
		goto e
	}
	l = l1
	n = I
	u = l2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if v == w {
		goto w
	}
	p = v - w
e:
	if p != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	y = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if K == L {
		goto x
	}
	O = *(*int32)(unsafe.Add(b, _consts[60]))
	P = int32(*(*uint16)(unsafe.Add(b, uint32(c)+26)))
	z = O - (y + P) - 34
y:
	*(*int32)(unsafe.Add(b, _consts[60])) = z
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto u
w:
	o = 1
	x = u - o
	if x != 0 {
		l = l + o
		n = n + o
		u = x
		goto v
	}
	p = k
	goto e
x:
	N = *(*int32)(unsafe.Add(b, _consts[60]))
	z = N - y - 33
	goto y
p:
	A = h << 2
	Q = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[61])))
	i = Q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[61]))) = 0
		h = h + 1
		goto o
	}
	R = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	Fn10608(m, i)
	b = m.M
	a = m.StepsLeft
	i = R
	goto z
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, s, t, u, d, v, e, w, x, y, j, z, k, l int32
	var A, B, C, n, D, o, E, g, p, F, q, G, H, I, J, K int32
	var f, L, N, O, P, r, Q int32
	var R, S, T int64
	h = m.G0
	c = h + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	m.StepsLeft = b - 1
	i = Fn4446(m, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	d = 8611321
c:
	if l2&8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn4986(m, 1, 28)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	if d != 0 {
		goto e
	}
	j = 0
f:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = l
	m.StepsLeft = b - 1
	Fn4504(m, l, 8, 1708, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	n = C
h:
	m.StepsLeft = b - 1
	D = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4501(m, n, d, D)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto i
	}
	g = h + -48
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1709
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	F = Fn10596(m, d)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if G&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b - 1
	N = Fn4544(m, q, d, F, h+-16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	r = P
l:
	m.StepsLeft = b - 1
	Fn70(m, r, h+-20)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
m:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = u
	goto c
d:
	m.StepsLeft = b - 1
	Fn3055(m, d, l1, 0, 2, 1, l3, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto m
e:
	m.StepsLeft = b - 1
	x = Fn4987(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
	goto f
g:
	n = k
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	r = E
	goto l
j:
	m.StepsLeft = b - 1
	H = Fn4928(m, 28)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto k
}
func Fn3077(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, g, w, h, i, x, y, e, z, A, B, C, j, k, l int32
	var n, o, p, q, D, c, E, r, F, s, d, t, G, H, I, J int32
	var K, L, N, O, P, Q, u, R, S int32
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != f {
		goto e
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if j != 0 {
		goto h
	}
	k = 9
i:
	if j != 0 {
		goto j
	}
	l = 14
k:
	n = l
	o = k
	p = i
	q = 1
l:
	m.StepsLeft = b - 1
	Fn672(m, o, q, 0, n, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if E&128 != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if s == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn80(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	m.StepsLeft = b - 1
	Fn3051(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn78(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	S = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b
	return
e:
	g = 1
	m.StepsLeft = b - 1
	Fn671(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = 0
		n = h
		o = f
		p = 0
		q = h
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, _consts[56]))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	k = 1
	goto i
j:
	l = 0
	goto k
m:
	r = 0
	m.StepsLeft = b - 1
	Fn10345(m, r, 2, 8588299, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn80(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = u
	m.StepsLeft = b - 1
	Fn3051(m, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3086(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, l, y, n, z, A, e, B, C, D, E, o, p, q int32
	var r, f, s, F, G, t, H, I, g, J, K, u, L, N, v, w int32
	var h, i, j, k, O, P, Q, R, S, T, U int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto e
	}
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	h = q
	i = n
	j = o
	k = r
c:
	m.StepsLeft = b - 1
	Fn672(m, h, j, 0, k, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	S = Fn3139(m, s, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b - 1
	Fn3053(m, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
e:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		h = 1
		i = d
		j = d
		k = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	f = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto m
	}
	t = 2
	m.StepsLeft = b - 1
	H = Fn696(m, f, c+12, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		v = f
		w = t
		goto n
	}
o:
	if l == 2 {
		goto b
	}
	g = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 4 {
		goto p
	}
	u = 3
	m.StepsLeft = b - 1
	L = Fn696(m, g, c+8, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	v = g
	w = u
n:
	h = 9
	i = v
	j = w
	k = 0
	goto c
f:
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[57]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto d
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	goto b
}
func Fn3096(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, k, A, l, n, B, C, e, D, E, F, G, o, p int32
	var q, r, f, d, H, s, t, I, J, g, h, i, j, K, L, u int32
	var N, O, v, P, Q, R, w, S, T, U, V, x, W int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(b, _consts[2]))
	if p != 0 {
		goto i
	}
	q = 9
j:
	if p != 0 {
		goto k
	}
	r = 14
l:
	g = o
	h = q
	i = n
	j = r
c:
	m.StepsLeft = a - 1
	Fn672(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	if u < 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	P = Fn3129(m, d, 10, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	U = Fn3143(m, d, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto o
	}
	x = 3
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = x
	m.StepsLeft = a - 1
	Fn3053(m, d)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = L
	goto d
f:
	k = 2
	m.StepsLeft = a - 1
	Fn671(m, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		l = 0
		g = l
		h = 1
		i = 0
		j = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	f = l0 - -64
	d = *(*int32)(unsafe.Add(b, uint32(e)+16))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	t = 2
	m.StepsLeft = a - 1
	I = Fn696(m, f, c+12, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	g = t
	h = 9
	i = f
	j = 0
	goto c
g:
	C = *(*int32)(unsafe.Add(b, _consts[56]))
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, _consts[57]))
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if E == F {
		goto e
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
r:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	u = s
	goto d
m:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn3053(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn10345(m, w, 2, 8718517, w)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	x = 2
	goto p
}
func Fn3100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, e, B, C, D, s, E, F, G, H, t, I, f, J, g int32
	var K, L, j, u, v, k, l, n, h, w, o, p, N, O, q, P int32
	var i, Q, R, S, r, T, U, V, W, x, d int32
	var y, z, X, Y int64
	_ = T
	A = m.G0
	c = A - 288
	m.G0 = c
	e = -1
	m.StepsLeft = a - 1
	B = Fn3157(m, l0, int32(uint32(l2)>>8)&4, c+144, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch B + 1 {
	case 0:
		goto c
	case 1:
		goto f
	default:
		d = e
	}
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	q = Fn3160(m, l0, 8608286, l2|8, 0, l3)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3160(m, l1, 8607238, 8, 0, l3)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	r = -1
h:
	m.StepsLeft = a - 1
	T = Fn3120(m, q, 3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i == 0 {
		d = r
		goto b
	}
	m.StepsLeft = a - 1
	V = Fn3120(m, i, 3)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	x = r
j:
	d = x
	goto b
f:
	D = *(*int32)(unsafe.Add(b, uint32(c)+168))
	if D&61440 == 16384 {
		goto k
	}
	m.StepsLeft = a - 1
	F = Fn3157(m, l1, 2, c, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch F + 1 {
	case 0:
		goto c
	case 1:
		goto l
	default:
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
k:
	s = 0
	m.StepsLeft = a - 1
	Fn10345(m, s, 2, 8392668, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e
	goto b
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if H&61440 == 16384 {
		goto m
	}
	y = *(*int64)(unsafe.Add(b, uint32(c)+152))
	if y == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if z == 0 {
		goto d
	}
	if y != z {
		goto c
	}
	X = *(*int64)(unsafe.Add(b, uint32(c)+144))
	Y = *(*int64)(unsafe.Add(b, uint32(c)))
	if X != Y {
		goto c
	}
	d = e
	goto b
m:
	t = 0
	m.StepsLeft = a - 1
	Fn10345(m, t, 2, 8392728, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = e
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn1421(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn1421(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(j == 0)|base.B2i32(j != u) != 0 {
		o = j
		p = u
		goto e
	}
	v = 1
	k = f + v
	l = g + v
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if h == 0 {
		o = h
		p = n
		goto e
	}
	w = 1
	if h == n {
		k = k + w
		l = l + w
		goto o
	}
	o = h
	p = n
e:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o-p == 0 {
		d = e
		goto b
	}
	goto c
n:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	R = Fn3146(m, q, i, -1, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto h
i:
	x = -1
	goto j
}
func Fn3173(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var aq, cI, cJ, cD, c7, cK, b9, cL, c8, c9, da, db, b, cM, g, i int32
	var ar, cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p, q int32
	var r, s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B, C int32
	var D, E, F, G, H, I, J, K, L, aN, cg, cN, aO, aP, ch, aQ int32
	var aR, ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d int32
	var cj, a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, cn, cF, cO, cP, cQ, cR, cS, cT, dc, cU, cV, cW, cX, cY, dd int32
	var de, df, dg, dh, c, cZ, h, N, bi, cG, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, co, O int32
	var P, cp, Q, cq, R, S, T, U, V, W, X, Y, Z, aa, bD, ab int32
	var ac, cr, ad, cs, ae, ct, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, bE, cu, c0, bF, bG, cv, bH, bI, cw, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, e, cx, bW, cy, bX, cz, bY, cA, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, cB, cH, c1, c2, c3, c4, c5 int32
	var c6, di, dj, cC, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB int32
	aq = l1 + 24
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = 63
	cD = cI & cJ
	c7 = 128
	*(*uint8)(unsafe.Add(a, uint32(aq+cD))) = uint8(c7)
	cK = cD + 1
	b9 = cD ^ cJ
	if 7 < uint32(b9) {
		cU = cK
		cV = b9
		cW = cI
	} else {
		if b9 != 0 {
			base.MemoryFill(m, cK+aq, int32(0), b9)
		} else {
		}
		cL = 64
		c8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		b = aq
		cM = cL
		g = da
		i = c9
		ar = c8
		cE = db
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			as = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = as
			at = 4
			au = *(*int32)(unsafe.Add(a, uint32(b+at)))
			*(*int32)(unsafe.Add(a, uint32(l1)+92)) = au
			av = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l1)+96)) = av
			aw = 12
			ax = *(*int32)(unsafe.Add(a, uint32(b+aw)))
			*(*int32)(unsafe.Add(a, uint32(l1)+100)) = ax
			ay = 16
			az = *(*int32)(unsafe.Add(a, uint32(b+ay)))
			*(*int32)(unsafe.Add(a, uint32(l1)+104)) = az
			aA = 20
			aB = *(*int32)(unsafe.Add(a, uint32(b+aA)))
			*(*int32)(unsafe.Add(a, uint32(l1)+108)) = aB
			aC = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aC
			aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aD
			aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
			*(*int32)(unsafe.Add(a, uint32(l1)+120)) = aE
			aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
			*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aF
			aG = *(*int32)(unsafe.Add(a, uint32(b+40)))
			*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aG
			aH = *(*int32)(unsafe.Add(a, uint32(b+44)))
			*(*int32)(unsafe.Add(a, uint32(l1)+132)) = aH
			aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
			*(*int32)(unsafe.Add(a, uint32(l1)+136)) = aI
			aJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
			*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aJ
			aK = *(*int32)(unsafe.Add(a, uint32(b+56)))
			*(*int32)(unsafe.Add(a, uint32(l1)+144)) = aK
			aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
			*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aL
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
			cN = aN ^ cg
			aO = base.I32_rotl(K+aI+(L&cN^aN)-1926607734, aA) + cg
			aP = base.I32_rotl(L+aB+(cN^aO)-378558, at) + aO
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
			cO = g + cF + base.I32_rotl(bg+aF+(cF|(bh^d)^cn)-343485551, cm)
			cP = cF + i
			cQ = cn + ar
			cR = bh + cE
			cS = -64
			cT = cM + cS
			if cT != 0 {
				b = b - cS
				cM = cT
				g = cO
				i = cP
				ar = cQ
				cE = cR
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cQ
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cP
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cO
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cR
		dc = *(*int32)(unsafe.Add(a, uint32(l1)))
		cU = 0
		cV = cL
		cW = dc
	}
	cX = cV - 8
	if cX != 0 {
		base.MemoryFill(m, cU+aq, int32(0), cX)
	} else {
	}
	cY = cW << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(l1))) = cY
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = aq
	cZ = 64
	h = dg
	N = df
	bi = de
	cG = dh
	for {
		f--
		if f < 0 {
			f = base.StepsOut(m, f)
		}
		bj = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bj
		bk = 4
		bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+96)) = bm
		bn = 12
		bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = bo
		bp = 16
		bq = *(*int32)(unsafe.Add(a, uint32(c+bp)))
		*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bq
		br = 20
		bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
		*(*int32)(unsafe.Add(a, uint32(l1)+108)) = bs
		bt = *(*int32)(unsafe.Add(a, uint32(c+24)))
		*(*int32)(unsafe.Add(a, uint32(l1)+112)) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(c+32)))
		*(*int32)(unsafe.Add(a, uint32(l1)+120)) = bv
		bw = *(*int32)(unsafe.Add(a, uint32(c+36)))
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = bw
		bx = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bx
		by = *(*int32)(unsafe.Add(a, uint32(c+44)))
		*(*int32)(unsafe.Add(a, uint32(l1)+132)) = by
		bz = *(*int32)(unsafe.Add(a, uint32(c+48)))
		*(*int32)(unsafe.Add(a, uint32(l1)+136)) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(c+52)))
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bA
		bB = *(*int32)(unsafe.Add(a, uint32(c+56)))
		*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(c+60)))
		*(*int32)(unsafe.Add(a, uint32(l1)+148)) = bC
		co = 7
		O = base.I32_rotl(bj+(cG+(h&(N^bi)^bi))-680876936, co) + h
		P = base.I32_rotl(bi+bl+(O&(h^N)^N)-389564586, bn) + O
		cp = 17
		Q = base.I32_rotl(N+bm+(P&(O^h)^h)+606105819, cp) + P
		cq = 22
		R = base.I32_rotl(h+bo+(Q&(O^P)^O)-1044525330, cq) + Q
		S = base.I32_rotl(O+bq+(R&(P^Q)^P)-176418897, co) + R
		T = base.I32_rotl(P+bs+(S&(R^Q)^Q)+1200080426, bn) + S
		U = base.I32_rotl(bt+Q+(T&(R^S)^R)-1473231341, cp) + T
		V = base.I32_rotl(R+bu+(U&(S^T)^S)-45705983, cq) + U
		W = base.I32_rotl(S+bv+(V&(T^U)^T)+1770035416, co) + V
		X = base.I32_rotl(T+bw+(W&(V^U)^U)-1958414417, bn) + W
		Y = base.I32_rotl(bx+U+(X&(V^W)^V)-42063, cp) + X
		Z = base.I32_rotl(V+by+(Y&(W^X)^W)-1990404162, cq) + Y
		aa = base.I32_rotl(W+bz+(Z&(X^Y)^X)+1804603682, co) + Z
		bD = base.I32_rotl(X+bA+(aa&(Z^Y)^Y)-40341101, bn) + aa
		ab = base.I32_rotl(bB+Y+(bD&(Z^aa)^Z)-1502002290, cp) + bD
		ac = base.I32_rotl(Z+bC+(ab&(aa^bD)^aa)+1236535329, cq) + ab
		cr = 5
		ad = base.I32_rotl(aa+bl+((ac^ab)&bD^ab)-165796510, cr) + ac
		cs = 9
		ae = base.I32_rotl(bD+bt+((ad^ac)&ab^ac)-1069501632, cs) + ad
		ct = 14
		af = base.I32_rotl(by+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
		ag = base.I32_rotl(ac+bj+((ae^af)&ad^ae)-373897302, br) + af
		ah = base.I32_rotl(ad+bs+((ag^af)&ae^af)-701558691, cr) + ag
		ai = base.I32_rotl(ae+bx+((ah^ag)&af^ag)+38016083, cs) + ah
		aj = base.I32_rotl(bC+af+((ai^ah)&ag^ah)-660478335, ct) + ai
		ak = base.I32_rotl(ag+bq+((ai^aj)&ah^ai)-405537848, br) + aj
		al = base.I32_rotl(ah+bw+((ak^aj)&ai^aj)+568446438, cr) + ak
		am = base.I32_rotl(ai+bB+((al^ak)&aj^ak)-1019803690, cs) + al
		an = base.I32_rotl(bo+aj+((am^al)&ak^al)-187363961, ct) + am
		ao = base.I32_rotl(ak+bv+((am^an)&al^am)+1163531501, br) + an
		ap = base.I32_rotl(al+bA+((ao^an)&am^an)-1444681467, cr) + ao
		bE = base.I32_rotl(am+bm+((ap^ao)&an^ao)-51403784, cs) + ap
		cu = base.I32_rotl(bu+an+((bE^ap)&ao^ap)+1735328473, ct) + bE
		c0 = bE ^ cu
		bF = base.I32_rotl(ao+bz+(ap&c0^bE)-1926607734, br) + cu
		bG = base.I32_rotl(ap+bs+(c0^bF)-378558, bk) + bF
		cv = 11
		bH = base.I32_rotl(bE+bv+(bF^cu^bG)-2022574463, cv) + bG
		bI = base.I32_rotl(by+cu+(bG^bF^bH)+1839030562, bp) + bH
		cw = 23
		bJ = base.I32_rotl(bF+bB+(bG^bH^bI)-35309556, cw) + bI
		bK = base.I32_rotl(bG+bl+(bJ^(bH^bI))-1530992060, bk) + bJ
		bL = base.I32_rotl(bH+bq+(bJ^bI^bK)+1272893353, cv) + bK
		bM = base.I32_rotl(bu+bI+(bK^bJ^bL)-155497632, bp) + bL
		bN = base.I32_rotl(bJ+bx+(bK^bL^bM)-1094730640, cw) + bM
		bO = base.I32_rotl(bK+bA+(bN^(bL^bM))+681279174, bk) + bN
		bP = base.I32_rotl(bL+bj+(bN^bM^bO)-358537222, cv) + bO
		bQ = base.I32_rotl(bo+bM+(bO^bN^bP)-722521979, bp) + bP
		bR = base.I32_rotl(bN+bt+(bO^bP^bQ)+76029189, cw) + bQ
		bS = base.I32_rotl(bO+bw+(bR^(bP^bQ))-640364487, bk) + bR
		bT = base.I32_rotl(bP+bz+(bR^bQ^bS)-421815835, cv) + bS
		bU = base.I32_rotl(bC+bQ+(bS^bR^bT)+530742520, bp) + bT
		bV = base.I32_rotl(bR+bm+(bS^bT^bU)-995338651, cw) + bU
		e = -1
		cx = 6
		bW = base.I32_rotl(bS+bj+(bV|(bT^e)^bU)-198630844, cx) + bV
		cy = 10
		bX = base.I32_rotl(bT+bu+(bW|(bU^e)^bV)+1126891415, cy) + bW
		cz = 15
		bY = base.I32_rotl(bB+bU+(bX|(bV^e)^bW)-1416354905, cz) + bX
		cA = 21
		bZ = base.I32_rotl(bV+bs+(bY|(bW^e)^bX)-57434055, cA) + bY
		b0 = base.I32_rotl(bW+bz+(bZ|(bX^e)^bY)+1700485571, cx) + bZ
		b1 = base.I32_rotl(bX+bo+(b0|(bY^e)^bZ)-1894986606, cy) + b0
		b2 = base.I32_rotl(bx+bY+(b1|(bZ^e)^b0)-1051523, cz) + b1
		b3 = base.I32_rotl(bZ+bl+(b2|(b0^e)^b1)-2054922799, cA) + b2
		b4 = base.I32_rotl(b0+bv+(b3|(b1^e)^b2)+1873313359, cx) + b3
		b5 = base.I32_rotl(b1+bC+(b4|(b2^e)^b3)-30611744, cy) + b4
		b6 = base.I32_rotl(bt+b2+(b5|(b3^e)^b4)-1560198380, cz) + b5
		b7 = base.I32_rotl(b3+bA+(b6|(b4^e)^b5)+1309151649, cA) + b6
		b8 = base.I32_rotl(b4+bq+(b7|(b5^e)^b6)-145523070, cx) + b7
		cB = base.I32_rotl(b5+by+(b8|(b6^e)^b7)-1120210379, cy) + b8
		cH = base.I32_rotl(bm+b6+(cB|(b7^e)^b8)+718787259, cz) + cB
		c1 = h + cH + base.I32_rotl(b7+bw+(cH|(b8^e)^cB)-343485551, cA)
		c2 = cH + N
		c3 = cB + bi
		c4 = b8 + cG
		c5 = -64
		c6 = cZ + c5
		if c6 != 0 {
			c = c - c5
			cZ = c6
			h = c1
			N = c2
			bi = c3
			cG = c4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c4
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = 8
	dk = int32(uint32(dj) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dk)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = int32(uint32(do) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	du = int32(uint32(dt) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(du)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dz = int32(uint32(dy) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(dz)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(dB)
	base.MemoryFill(m, l1, int32(0), int32(152))
	m.StepsLeft = f
	return
}
func Fn3391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, q, i, j, k, r, s, t, l, u, n, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	Q = Fn3390(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != I {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto o
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	p = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != B {
		goto d
	}
	goto c
p:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(E)
	p = X
	goto e
q:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	o = V
	p = W
	goto e
s:
	m.StepsLeft = b - 1
	J = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto s
	}
	goto m
o:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto n
	}
	n = i
	goto g
b:
	m.StepsLeft = b
	return 0
}
func Fn3400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, z, A, B, C, D, E, F, G, e, f, H, I int32
	var h, J, q, i, j, k, r, s, t, l, u, n, K, L, g, N int32
	var v, O, w, P, Q, R, S, T, U int32
	var V, W, X, Y, o, p float64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	R = Fn3390(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b
	return R
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != J {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto o
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = V
	p = base.F64_convert_i32_s(D)
	goto e
r:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != C {
		goto d
	}
	goto c
p:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(F)
	p = Y
	goto e
q:
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	o = W
	p = X
	goto e
s:
	m.StepsLeft = b - 1
	K = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto f
l:
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I < 58 {
		goto s
	}
	goto m
o:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto n
	}
	n = i
	goto g
b:
	m.StepsLeft = b
	return 0
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, q, i, j, k, r, s, t, l, u, n, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	Q = Fn3407(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != I {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto o
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	p = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == B {
		goto d
	}
	goto c
p:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(E)
	p = X
	goto e
q:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	o = V
	p = W
	goto e
s:
	m.StepsLeft = b - 1
	J = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto s
	}
	goto m
o:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto n
	}
	n = i
	goto g
b:
	m.StepsLeft = b
	return 0
}
func Fn3445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, h, u, v, d, w, x, i, y, z, A, B, n, C, e int32
	var j, D, o, f, E, F, p, G, H, I, g, k, J, q, K, L int32
	var l, N, r, O, s, P, Q, R int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if u == 12 {
		goto e
	}
	d = h
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		g = d
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 10 {
		goto g
	}
	e = d
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if o&65280 != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if N == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R + 28
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	d = v
	goto f
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if q&65280 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if y != 0 {
		goto l
	}
	n = i + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if C == 0 {
		g = n
		goto c
	}
	e = n
	goto h
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	Fn3274(m, d, c, 1, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, d, h, u, e, v, w, i, x, y, z, A, B, p, C int32
	var j, D, c, k, E, q, F, g, l, G, H, n, r, I, f, J int32
	var s, K, L, N, O int32
	o = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == o {
		c = e
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 10 {
		goto e
	}
	j = e
f:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	c = j
b:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if q&65280 == 0 {
		g = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	g = c
c:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + H
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if r&65280 != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return O + 28
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if x != 0 {
		goto j
	}
	p = i + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if C == 0 {
		c = p
		goto b
	}
	j = p
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	A = Fn3273(m, e, h, 1, int32(uint32(z)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = A
		goto c
	}
d:
	m.StepsLeft = b
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	goto h
i:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn3455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, t, u, c, v, d, w, x, j, y, z, A, B, p, C int32
	var e, f, D, E, g, k, F, q, G, H, r, I, J, K, h, L int32
	var N, i, l, O, s, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if t == 0 {
		goto d
	}
	c = o
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		h = d
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 10 {
		goto f
	}
	e = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 10 {
		goto h
	}
	g = c
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if q&65280 != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
d:
	m.StepsLeft = b - 1
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 12715888
		goto e
	}
b:
	m.StepsLeft = b
	return 0
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 10 {
		goto m
	}
	i = c
n:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if s&65280 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if y != 0 {
		goto o
	}
	p = j + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if C == 0 {
		h = p
		goto c
	}
	e = p
	goto g
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	Fn3274(m, d, c, 8, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	g = E + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	i = N + 8
	goto n
}
func Fn3501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, y, f, z, A, g, B, C, D, c, k, E, F, d, G int32
	var H, I, l, J, K, n, o, p, q, L, h, r, N, e, O, s int32
	var t, u, P, i, Q, v, R, w, S, T, U int32
	var V int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn4668(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g != 0 {
		c = g
		k = g
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = 0
	u = D
h:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = t
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Q == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 56
c:
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.StepsLeft = b - 1
	d = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, k, x, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	n = 0
	if base.B2i32(K == n)|base.B2i32(d == n) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o&65280 == 0 {
		e = d
		goto f
	}
	if o&255 == 10 {
		goto i
	}
	h = d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	e = h
f:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+s))) = V
	t = O
	u = s
	goto h
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	k = A
	goto c
a:
	m.StepsLeft = b
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = p + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if L == 0 {
		e = q
		goto f
	}
	h = q
	goto j
}
func Fn3553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, d, x, f, y, z, k, A, l, B, n, C, e, D, g int32
	var E, F, h, o, G, c, H, p, I, q, J, r, K, s, t, L int32
	var N, i, O, u, P, v, Q, R, S int32
	j = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y == j {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A != 12 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3552(m, n, f, d+12)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = n
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + F
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 26 {
		goto j
	}
	s = c
	t = q
k:
	if t&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	v = P - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return S + 28
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto f
g:
	l = 0
	m.StepsLeft = b - 1
	Fn4470(m, l, 8425386, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = 12715888
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if J&2 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	t = K
	goto k
}
func Fn3554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, g, w, x, e, y, h, z, A, B, C, D, f, E int32
	var i, F, G, j, l, H, c, I, n, J, o, K, p, L, q, r int32
	var N, O, k, P, s, Q, t, R, S, T int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 12 {
		goto f
	}
	e = g
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != 1 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn3551(m, h, e, d+12, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + G
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if l&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 26 {
		goto j
	}
	q = c
	r = o
k:
	if r&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Q - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return T + 28
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	goto g
c:
	m.StepsLeft = b - 1
	Fn3552(m, h, e, d+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = h
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if K&2 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	r = L
	goto k
}
func Fn3597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, l, n, w, c, o, x, y, p, q, r, z, g, A, B int32
	var e, C, h, D, d, i, E, F, j, s, G, H, I, J, K, k int32
	var L, t, N, u, O, P, Q int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l == 12 {
		goto c
	}
	c = f
	o = l
d:
	if o == 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 12 {
		goto f
	}
	e = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 10 {
		goto h
	}
	d = e
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + F
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4719(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = w
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 1
	if r < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
n:
	m.StepsLeft = b
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	goto n
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	e = B
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4352(m, h, l0+I, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != 0 {
		goto o
	}
	d = h + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn3599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, l, n, w, c, o, x, y, p, q, r, z, g, A, B int32
	var e, C, h, D, d, i, E, F, j, s, G, H, I, J, K, k int32
	var L, t, N, u, O, P, Q int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l == 12 {
		goto c
	}
	c = f
	o = l
d:
	if o == 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 12 {
		goto f
	}
	e = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 10 {
		goto h
	}
	d = e
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + F
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4721(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = w
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q - 1
	if q <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
n:
	m.StepsLeft = b
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	goto n
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	e = B
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4352(m, h, l0+I, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != 0 {
		goto o
	}
	d = h + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn3601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, v, l, f, e, w, x, y, z, A int32
	var B, C, D, E, n, F, G, d, g, H, o, I, h, J, K, L int32
	var N, O, i, P, Q, R, S, p, T, U, V, W, X, q int32
	_ = B
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	n = Fn3268(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = G
	g = n
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H&28 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	if o == 0 {
		goto j
	}
	h = o
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == J {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K&8 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = Fn4392(m, N, h)
	a = m.M
	b = m.StepsLeft
	i = O
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3236(m, d, 8395837)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = X
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return q
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = v + j
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	B = Fn4767(m, A, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8489927, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(u&15-k) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S&33554431 != 0 {
		goto o
	}
	p = 0
p:
	m.StepsLeft = b - 1
	Fn3602(m, g, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = U + 28
	goto n
j:
	m.StepsLeft = b - 1
	I = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	h = I
	goto k
l:
	i = 1
	goto h
m:
	i = 0
	goto h
o:
	p = d
	goto p
}
func Fn3603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, v, l, f, e, w, x, y, z, A int32
	var B, C, D, E, n, F, G, d, g, H, o, I, h, J, K, L int32
	var N, O, i, P, Q, R, S, p, T, U, V, W, X, q int32
	_ = B
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	n = Fn3268(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = G
	g = n
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H&28 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	if o == 0 {
		goto j
	}
	h = o
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == J {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K&8 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = Fn4392(m, N, h)
	a = m.M
	b = m.StepsLeft
	i = O
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3236(m, d, 8395837)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = X
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return q
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = v + j
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	B = Fn4767(m, A, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8489927, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(u&15-k) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S&33554431 != 0 {
		goto o
	}
	p = 0
p:
	m.StepsLeft = b - 1
	Fn3604(m, g, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = U + 28
	goto n
j:
	m.StepsLeft = b - 1
	I = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	h = I
	goto k
l:
	i = 1
	goto h
m:
	i = 0
	goto h
o:
	p = d
	goto p
}
func Fn3604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, p, c, q, d, r, s, t, i, e, u, j, k, v, w int32
	var g, x, l, y, z, A, B, n, C, D, E, F int32
	var o float64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 4 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = l3 + t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if u&1 == 0 {
		goto e
	}
	k = e - 1
	if k < e {
		n = k
		goto c
	}
	o = float64(-2.147483649e+09)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
g:
	if l1 == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn4353(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C == 4 {
		goto b
	}
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if l&65280 != 0 {
		goto i
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if z&1 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4721(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	Fn4352(m, f, l3+v, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	if h == 10 {
		goto m
	}
	c = l0
n:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = l3 + q
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4354(m, l1, c, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p != 0 {
		goto l
	}
	c = f + 8
	goto n
a:
	m.StepsLeft = b
	return
e:
	j = e + 1
	if e <= j {
		n = j
		goto c
	}
	o = float64(2.147483648e+09)
	goto f
i:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4719(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, p, q, i, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 3 {
		goto f
	}
	if uint32(d) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
p:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if H != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if I != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	J = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
e:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return l1 + 28
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
g:
	if d == 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if r == 1 {
		l = i
		goto q
	}
	f = i
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
a:
	e = l1 + 28
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	n = g
u:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
	goto u
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, i, p, q, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 3 {
		goto f
	}
	if uint32(d) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	e = l1 + 28
p:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if H != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if I != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	J = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
e:
	m.StepsLeft = b
	return f
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if p == 1 {
		l = i
		goto q
	}
	f = i
	goto e
g:
	if d == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return l1 + 28
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	n = g
u:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
	goto u
}
func Fn3816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, n, o, v, w, p, i, x, q, g, y, r, z, d int32
	var j, e, A, B, k, C, D, E, f, F, G, h, H, I, J, K int32
	var L, s, N, O, t, P, Q int32
	var R int64
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto e
	}
	p = o
	i = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = r
	j = r
h:
	e = l0 + x
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	k = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 15 {
		s = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
e:
	m.StepsLeft = b - 1
	Fn3270(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
		p = w
		i = 12715888
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	d = q
	j = y
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 2, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if e == f {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if K == 0 {
		s = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto a
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != 1 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, d, v, w, x, y, i, z, A, B, C, D, j, k, E int32
	var F, f, G, l, H, n, o, I, J, K, p, L, N, O, q, r int32
	var P, s, g, Q, R, S, T, t, e, U, V, W, h int32
	u = m.G0
	c = u - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 0 <= A {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == 0 {
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = W + 28
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	h = l1 + 28
	goto d
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l&65280 != 0 {
		goto l
	}
m:
	n = c + 16
	m.StepsLeft = b - 1
	o = Fn690(m, n, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
k:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8585742, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E == k {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = F
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	m.StepsLeft = b - 1
	Fn4647(m, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto o
	}
	s = d
	g = q
p:
	switch g {
	case 0:
		t = 8510066
		goto e
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	T = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	e = T
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4472(m, 8499234, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	g = P
	goto p
e:
	e = t
	goto b
r:
	t = 8535465
	goto e
q:
	e = 8542427
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = S + 16
	goto b
}
func Fn4024(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, L, N, O, p, q, e, P, j, h, f, Q, R, r, S int32
	var T, s, k, t, U, u, g, v, w, x, y, z, A, B, C, D int32
	var V, W, E, l, F, G, n, X, Y, H, Z, o, aa, i, ab, ac int32
	var I, ad, J, ae, K, af, ag int32
	var ah int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N != 0 {
		goto d
	}
	p = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) < uint32(e) {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if W&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + e*28
b:
	E = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(e) < uint32(E) {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto i
	}
	H = n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if aa&260 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if i == 0 {
		goto a
	}
	if i&1 != 0 {
		goto k
	}
	I = i
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad == 1 {
		goto m
	}
	J = 12620864
n:
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	K = I + ae<<2
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af == 3 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn142(m, b, K)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
a:
	m.StepsLeft = c
	return Z | 1
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + O
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if Q&1 == 0 {
		goto p
	}
q:
	r = j << 4
	S = *(*int32)(unsafe.Add(a, uint32(h)+44))
	T = *(*int32)(unsafe.Add(a, uint32(h)+60))
	s = S + T
	if f == s {
		goto r
	}
	g = b + r
	v = 0
	w = f - j
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = g + (s-f)<<4
	y = 40
	z = g + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(x+y))) = A
	B = 32
	ah = *(*int64)(unsafe.Add(a, uint32(g+B)))
	*(*int64)(unsafe.Add(a, uint32(x+B))) = ah
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	C = v | A
	D = w + 1
	if D != 0 {
		g = g - 16
		v = C
		w = D
		goto s
	}
	if C&65280 == 0 {
		goto c
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V | 524288
c:
	goto b
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R + f*28
	goto q
r:
	k = b + r + 41
	t = f - j
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U != 0 {
		goto t
	}
	u = t + 1
	if u != 0 {
		k = k - 16
		t = u
		goto u
	}
	goto c
g:
	l = e<<4 + b + 56
	F = e - E
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	G = F + 1
	if G != 0 {
		l = l + 16
		F = G
		goto v
	}
	goto h
i:
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+n)))
	H = Y
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	I = ac
	goto l
m:
	J = 12620868
	goto n
o:
	m.StepsLeft = c
	return 0
}
func Fn4053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, l, F, G, c, H, I, h, J, n, K, o, L, N, O, P int32
	var e, Q, p, q, i, j, r, s, R, S, t, f, u, g, v, d int32
	var T, k, U, w, V, x, W, X, Y, Z, y, aa, z, A, ab, B int32
	var ac, C, D, ad, ae int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F != 8 {
		d = 0
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn3216(m, 0, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c == e {
		d = 1
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto h
	}
	t = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto i
	}
	g = u
b:
	v = g
j:
	d = v
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y == 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 18 {
		goto m
	}
	if d != 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if ab != 1 {
		C = A
		goto e
	}
	D = A
o:
	m.StepsLeft = b - 1
	ad = Fn3293(m, l0, D)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		m.StepsLeft = b
		return ad
	}
a:
	m.StepsLeft = b
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4646(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto p
	}
	q = p + 1
	i = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = q - 1
	r = 0
	s = base.B2i32(j != r)
	if j == r {
		g = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+i)))
	if S != c {
		q = j
		i = i + 4
		goto q
	}
	g = s
	goto b
p:
	v = 0
	goto j
e:
	m.StepsLeft = b
	return C
r:
	if d == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if ac == 1 {
		D = B
		goto o
	}
	C = B
	goto e
m:
	if y == 34 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	z = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = z
	m.StepsLeft = b
	return l1 + 28
t:
	z = 3
	goto u
n:
	m.StepsLeft = b
	return l1 + 56
s:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, f, x, c, h, i, y, j, z, A, B, C, D int32
	var E, k, F, d, G, g, H, l, I, n, J, K, L, N, o, O int32
	var p, q, P, r, Q, s, t, R, S int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto f
	}
	c = f
	h = f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = y & 1
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, h, j, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = base.B2i32(j == B)
f:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if L != 0 {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto i
	}
	if d == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if P != 1 {
		s = q
		goto d
	}
	t = q
k:
	m.StepsLeft = b - 1
	R = Fn3293(m, l0, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return R
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = w
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
d:
	m.StepsLeft = b
	return s
l:
	if d != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if Q == 1 {
		t = r
		goto k
	}
	s = r
	goto d
i:
	if o == 34 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	p = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = p
	m.StepsLeft = b
	return l1 + 28
n:
	p = 2
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, f, q, r, A, B, C, D, g, h, E, s, t int32
	var F, G, H, I, i, j, J, u, K, k, L, N, v, O, l, P int32
	var d, n, Q, o, w, x, p int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if f == 0 {
		goto e
	}
	switch e - 2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + D
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if E&64 == 0 {
		d = h
		n = g
		goto a
	}
	o = g
b:
	w = o
	x = 6
h:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	p = l1 + 28
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if e == 2 {
		goto i
	}
	q = 8605790
j:
	if e == 1 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8549652, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	goto c
i:
	q = 8414724
	goto j
k:
	r = 8531525
	goto l
d:
	m.StepsLeft = b
	return 0
a:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	w = n
	x = 262
	goto h
g:
	u = l0 + 16
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L == 8 {
		goto m
	}
	v = u
n:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		o = k
		goto b
	}
	d = l
	n = k
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	j = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if J&64 != 0 {
		o = i
		goto b
	}
	d = j
	n = i
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 0
	m.StepsLeft = b - 1
	Fn4470(m, t, 8414602, t)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = H
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	v = N + 16
	goto n
}
func Fn4150(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, i, v, w, x, j, y, k, e, z, g, A, B, C int32
	var D, E, F, G, H, l, I, n, d, o, p, q, J, h, r, K int32
	var f, L, s, N, O int32
	var P int64
	_ = E
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = u & -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v != 1 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch w {
	case 0:
		goto f
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	l = Fn3268(m, c+12, i, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l != 0 {
		goto g
	}
	n = 12715888
h:
	d = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o&65280 == 0 {
		f = d
		goto e
	}
	if o&255 == 10 {
		goto i
	}
	h = d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	f = h
e:
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + L
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return O + 28
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = y + i
	e = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if e == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 0 {
		d = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(k+8)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if A&33554431 == 0 {
		d = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	E = Fn4767(m, D, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8489927, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 12715888
	goto c
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 1
	if uint32(j) < uint32(x&15-j) {
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	n = l
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = p + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if J == 0 {
		f = q
		goto e
	}
	h = q
	goto j
}
func Fn4155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, k, E, F, G, l, H, n, o, p, q, I, r, c int32
	var d, J, s, K, h, L, N, O, P, Q, i, t, u, R, v, w int32
	var x, S, j, y, T, e, U, z, f, V, W, A, B, X int32
	var Y int64
	C = m.G0
	g = C - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = D & -4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E != 1 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch F {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
a:
	p = g + 12
	m.StepsLeft = b - 1
	q = Fn3268(m, p, k, 5, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if q != 0 {
		r = p
		c = q
		goto e
	}
	f = 12715888
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V))) = f
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = W
	B = 12
j:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = B
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return X + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J&28 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	if s == 0 {
		goto k
	}
	h = s
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == L {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if N&8 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.StepsLeft = b - 1
	Q = Fn4392(m, P, h)
	a = m.M
	b = m.StepsLeft
	i = Q
g:
	if i != 0 {
		goto f
	}
	t = 12715888
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 0 {
		f = t
		goto b
	}
	if u != 8 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&65280 == 0 {
		e = c
		goto h
	}
	if v&255 == 10 {
		goto p
	}
	j = c
q:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	e = j
h:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = Y
	A = z
	B = U
	goto j
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = H + k
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	r = n + 8
	c = o
	goto e
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 1
	if uint32(l) < uint32(G&15-l) {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return 0
f:
	f = c
	goto b
k:
	m.StepsLeft = b - 1
	K = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	h = K
	goto l
m:
	i = 1
	goto g
n:
	i = 0
	goto g
o:
	m.StepsLeft = b - 1
	Fn3236(m, d, 8395837)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	f = t
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if S == 0 {
		e = x
		goto h
	}
	j = x
	goto q
}
func Fn4168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, k, w, d, l, n, x, y, e, z int32
	var A, o, B, i, C, p, D, q, E, F, f, G, H, r, I, J int32
	var s, K int32
	var L, N, O int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 10 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = f
a:
	m.StepsLeft = b
	return l1 + 28
c:
	if h == 12 {
		goto e
	}
	d = g
	l = h
f:
	if l&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if C == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = w
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = y
	goto h
b:
	m.StepsLeft = b
	return 0
d:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if J == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	goto a
i:
	m.StepsLeft = b - 1
	Fn4974(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, j, d, e, f, r, s, g, k, t, u, c, v, w, x, h int32
	var y, l, z, n, A, B, C, D, E, F, G, H, I, i, J, o int32
	var K, p, L, N, O, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e&6 != 0 {
		goto f
	}
	if e != 8 {
		goto g
	}
	g = l0 + d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = 12715888
a:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if v != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<2)))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, j, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if H&6 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if J == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if O == 1 {
		goto j
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
f:
	if e == 2 {
		goto k
	}
	f = l0 + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 10 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	c = s + 8
	goto a
k:
	c = l0 + d
	goto a
g:
	if e != 1 {
		c = 0
		goto a
	}
	c = d
	goto a
h:
	if k != 10 {
		c = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + 8
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if y == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4646(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
j:
	m.StepsLeft = b - 1
	Fn3279(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, g, C, n, o, D, p, E, q, F, j, G, d, e, H int32
	var I, J, r, K, s, L, t, u, h, N, O, k, f, v, w, x int32
	var P, l, y, Q, i, R, z, S, T, U, V, W, A int32
	var X int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 7 {
	case 0:
		j = g
		goto c
	default:
		p = g
	case 3:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 1 {
		goto j
	}
	q = 0
k:
	m.StepsLeft = b - 1
	Fn3760(m, p, c+q, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = W
l:
	m.StepsLeft = b
	return A + 28
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 4 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3756(m, j, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 7 {
		j = o
		goto c
	}
	p = o
	goto i
j:
	q = 16
	goto k
a:
	m.StepsLeft = b
	return 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3254(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H&4 != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = s + (L|d)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto p
	}
	h = u + s
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == N {
		goto q
	}
r:
	t = h + 12
	goto o
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v&65280 == 0 {
		i = f
		goto f
	}
	if v&255 == 10 {
		goto s
	}
	l = f
t:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	i = l
f:
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(z))) = X
	A = l1
	goto l
n:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(I) <= uint32(d) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = J + d<<4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if K != 0 {
		f = r
		goto e
	}
	goto b
u:
	if k == 0 {
		goto b
	}
	f = k
	goto e
g:
	goto u
p:
	k = 0
	goto g
q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if O == 0 {
		k = h
		goto g
	}
	goto r
s:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = w + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if P == 0 {
		i = x
		goto f
	}
	l = x
	goto t
}
func Fn4351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, c, p, q, i, g, r, s, j, t, u, v, w, x, y int32
	var z, k, A, B, C, D, E, F, G, e int32
	var f, l, h, n float64
	o = m.G0
	d = o - 16
	m.G0 = d
	c = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch p {
	case 0:
		goto f
	case 1, 2, 3:
		goto c
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 10:
		goto j
	}
	m.StepsLeft = a - 1
	Fn3262(m, c, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
j:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	c = F + 8
	goto e
c:
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8588507, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn4660(m, c, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
f:
	m.StepsLeft = a - 1
	Fn3263(m, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
h:
	k = 0
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8588507, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		e = k
		goto b
	}
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_s(f)
	goto b
i:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+11)) = uint8(i)
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	r = int32(*(*int8)(unsafe.Add(b, uint32(g)+16)))
	if 57 < r {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	j = 0
	m.StepsLeft = a - 1
	t = Fn4653(m, g+16, s, d+12, j, 1, j, d+11)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 4 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+11)))
	if base.B2i32(l1 == 5)|base.B2i32(v != 1) == 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = y
	goto b
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	e = q
	goto b
d:
	m.StepsLeft = a - 1
	Fn3262(m, c, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = i
		goto b
	}
a:
	m.StepsLeft = a
	return 0
l:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8715382, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto m
k:
	l = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), l)), f)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	n = h
o:
	e = base.I32_trunc_sat_f64_u(n)
	goto b
n:
	n = base.F64_add(base.F64_ceil(h), l)
	goto o
}
func Fn4360(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, d, E, F, G, k, H, l, I, n, o, f, J, K, g int32
	var p, e, q, L, N, h, i, O, r, P, s, Q, R, S, T, U int32
	var V, W, X, t, u, v, w, j, Y, x, Z, c, y, aa, ab, ac int32
	var z, ad, A, ae, af, B, ag, ah int32
	_, _ = D, T
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&128 != 0 {
		goto e
	}
f:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 1073741824 <= uint32(V) {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn4357(m, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = l0 + 32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+24))
	if v != 0 {
		goto i
	}
	c = t
	y = u
j:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y)+19)))
	if aa&64 == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch ab - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	m.StepsLeft = a
	return
e:
	D = 12717064
	d = int32(uint32(l0) >> 3)
	E = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if E&4 != 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(b, _consts[71]))
	I = *(*int32)(unsafe.Add(b, _consts[72]))
	n = l + (I|d)<<2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == -1 {
		goto c
	}
	f = o + l
	J = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if d == J {
		goto o
	}
p:
	n = f + 12
	goto n
q:
	if g != 0 {
		goto r
	}
s:
	goto f
d:
	goto q
c:
	g = 0
	goto d
m:
	F = *(*int32)(unsafe.Add(b, _consts[73]))
	if uint32(F) <= uint32(d) {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, _consts[71]))
	k = G + d<<4
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if H != 0 {
		g = k
		goto d
	}
	goto c
o:
	K = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if K == 0 {
		g = f
		goto d
	}
	goto p
r:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	e = p & -4
	q = p & 3
	if q == 2 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn4597(m, e, q, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
u:
	m.StepsLeft = a - 1
	T = Fn4562(m, 12717064, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto s
t:
	L = *(*int32)(unsafe.Add(b, uint32(e)+20))
	N = *(*int32)(unsafe.Add(b, uint32(e)+16))
	h = N
	i = L * 24
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn4563(m, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4975(m, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
w:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if O != 0 {
		goto x
	}
y:
	s = 24
	h = h + s
	i = i - s
	goto v
x:
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn4597(m, r&-4, r&3, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto y
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn4374(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
i:
	w = v << 4
	j = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4358(m, l0, l0+j+32)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = j + 16
	if w != x {
		j = x
		goto z
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = t + w
	y = Z
	goto j
l:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4563(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4975(m, B)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	if ac == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	ad = *(*int32)(unsafe.Add(b, uint32(z)))
	A = ad - 1
	*(*int32)(unsafe.Add(b, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4930(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn4379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, j, k, h, i, q, r, d, s, e, t, u, l, v, w int32
	var x, y, z, c, A, B, n, C, D, E, o, F, G, H, p, I int32
	var J int32
	var K, L int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if j == f {
		goto e
	}
	k = j
	h = f
	i = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k <= h {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+184))
	d = *(*int32)(unsafe.Add(a, uint32(r+i)))
	if d == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l0 + 32 + (s-32)&-16
	m.StepsLeft = b - 1
	Fn4358(m, l0, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	l = l1 + (u-32)&-16
	K = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 10 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn3271(m, x+24, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	k = z
	h = h + 1
	i = i + 4
	goto g
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 != 0 {
		goto i
	}
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J | -2147483648
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4930(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	if c != l2 {
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4565(m, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	goto b
}
func Fn4383(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, v, h, w, x, y, i, j, z, A, g, o, B, p int32
	var C, D, q, c, d, r, s, E, e, F, G, H, I, J, K, L int32
	var t, N, u, O, P, Q, R, S, k int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		k = n
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	h = Fn4508(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	x = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x == 0 {
		k = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = l
	j = l
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if i < z {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = S
a:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+184))
	g = *(*int32)(unsafe.Add(a, uint32(A+j)))
	if g != 0 {
		goto e
	}
f:
	i = i + 1
	j = j + 4
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o)+8)))
	if B == 0 {
		goto g
	}
	q = o
h:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r + 1
	s = r * 24
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = s + E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + q
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G & -17
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 == 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		L = Fn4486(m, c+16, K)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = (t | N) << 2
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(u+O)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+u))) = s
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 1
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C | 32
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	q = D
	goto h
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	goto k
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, h, r, i, d, s, t, u, v, w, x, y, j, z, k, l int32
	var A, B, n, C, D, f, E, F, G, g, H, I, J, K, L, o int32
	var N, p, O, P, Q, R, S, T, U, e, V, W, c int32
	q = m.G0
	h = q - 16
	m.G0 = h
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3, 4:
		goto d
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t != 0 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	c = d
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
c:
	c = 0
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(K) < 1073741824 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	o = Fn4575(m, 12716524, L)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if O&8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn4386(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P
k:
	if e == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&64 != 0 {
		c = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	c = e
	goto a
g:
	m.StepsLeft = b - 1
	g = Fn4386(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if I&64 != 0 {
		c = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	c = g
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+280))
	if x != 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+56))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 != 0 {
		c = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(y) < 1073741824 {
		k = l0
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn4378(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if j != 0 {
		k = j
		goto f
	}
	n = 10397548
m:
	c = n
	goto a
f:
	l = 0
	m.StepsLeft = b - 1
	A = Fn104(m, k, l, l, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = A
	goto m
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+56))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = T
	goto k
i:
	p = 0
	goto j
}
func Fn4513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, p, q, r, s, t, u, v, i, w, x, y, z, c, A, B int32
	var j, d, C, D, E, F, G, H, I, e, J, k, K, L, N, O int32
	var f, l, n, h, o int32
	if l1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&128 != 0 {
		goto g
	}
	if d == 8 {
		goto h
	}
	k = d << 5
	if l2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	N = Fn4978(m, k)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
e:
	if f == 0 {
		goto c
	}
	l = 0
	n = l - d<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	h = d << 3
	o = f + h
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = o
	if h == l {
		goto d
	}
	base.MemoryFill(m, o+n<<2, int32(255), h)
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if p&128 != 0 {
		goto j
	}
	if g == 8 {
		goto k
	}
	i = g<<4 | 8
	if l2 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	y = Fn4978(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
b:
	if c == 0 {
		goto c
	}
	A = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(A)
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = c - B<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(j-8))) = -1
	goto d
j:
	m.StepsLeft = a - 1
	q = Fn4928(m, g<<4|8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
a:
	m.StepsLeft = a
	return 0
k:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	u = Fn4963(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
m:
	m.StepsLeft = a - 1
	s = Fn4990(m, 136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
l:
	m.StepsLeft = a - 1
	w = Fn4990(m, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
g:
	m.StepsLeft = a - 1
	D = Fn4928(m, d<<5)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto e
h:
	if l2 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	H = Fn4966(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
o:
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	J = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e - -64
	base.MemoryFill(m, e, int32(255), int32(64))
	goto d
n:
	m.StepsLeft = a - 1
	F = Fn4990(m, 256)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
	goto o
i:
	m.StepsLeft = a - 1
	K = Fn4990(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto e
}
func Fn4593(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, A, B, r, h, i, j, C, D, k, E, F, G, s, H, I int32
	var J, c, l, e, t, K, L, N, u, v, f, w, O, d, P, Q int32
	var R, n, x, o, S, y, T, g, z, U, p, V, W int32
	_ = V
	q = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A&4 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = B * 24
	i = r + 20
	j = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return l0
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	s = Fn4508(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = J
	l = I
	e = q
	t = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if K&4 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = N
	v = e
	f = L
	w = c + 24
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 0 {
		goto o
	}
c:
	c = w
	l = l - 1
	e = v
	t = f
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 0 {
		goto p
	}
q:
	k = 24
	h = h - k
	i = i + k
	j = j + k
	goto g
p:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == 0 {
		goto b
	}
	goto q
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return s
m:
	u = e
	v = e + 1
	f = t
	w = c + 16
	goto n
o:
	if f != 0 {
		n = f
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn4665(m, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		n = d
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R - 1
	n = d
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		p = c
		goto e
	}
	if x&255 != 10 {
		g = c
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S != 1 {
		g = c
		goto f
	}
	y = o + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if T == 0 {
		p = y
		goto e
	}
	g = y
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	p = g
e:
	m.StepsLeft = b - 1
	V = Fn4537(m, s, n, p)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, j, A, B, C, D, E, e, k, F, G, H, I, l, J int32
	var K, c, q, n, L, N, r, s, h, O, o, p, t, u, f, i int32
	var P, Q, v, g, R, S, T, U, V, W, w, X, Y, Z, aa, x int32
	var y int32
	_, _, _, _ = N, S, U, Z
	z = m.G0
	d = z - 16
	m.G0 = d
	if l1 != 0 {
		y = 0
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	m.StepsLeft = b - 1
	Fn4504(m, j, B, 131, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	E = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	e = E
	k = D * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		y = j
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 0 {
		goto g
	}
h:
	x = 24
	e = e + x
	k = k - x
	goto f
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	H = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	l = G << 3
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*int8)(unsafe.Add(a, _consts[74])))
	if 57 < n {
		goto c
	}
	if n <= 47 {
		goto i
	}
j:
	N = 8396400
	r = 3
	s = c + 28
	h = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	o = base.B2i32(O == 45)
	p = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[74]))))
	if base.B2i32(p == 48)&1 != 0 {
		g = h
		goto b
	}
	t = r - o
	u = 10
	if base.B2i32(u < t)|base.B2i32(t == u)&base.B2i32(51 <= p) != 0 {
		g = h
		goto b
	}
	f = p - 48
	i = o + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	if r == i {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[74]))))
	v = (Q - 48) & 255
	if 9 < uint32(v) {
		g = h
		goto b
	}
	f = f*10 + v
	i = i + 1
	goto k
e:
	m.G0 = c + 32
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if W != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn728(m, d, 8537581, 5, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn4552(m, j, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
c:
	m.StepsLeft = b - 1
	U = Fn4544(m, q, 8396400, 3, c+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
i:
	if n != 45 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if uint32((L-58)&255) < 246 {
		goto c
	}
	goto j
o:
	if g == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	S = Fn4553(m, q, R, c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
b:
	goto o
l:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if P == 45 {
		goto p
	}
	if f < 0 {
		g = h
		goto b
	}
q:
	g = 1
	goto b
p:
	if f-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - f
	goto q
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	goto n
}
func Fn4678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, e, l, n, c, o, p, d, q, r, s, t, u, h, v int32
	var w, x, y, z, i, A, B, C, D, E, F, G, H, I, J, K int32
	var j, L, N, O, f int32
	var P, Q int64
	_ = N
	g = 0
	k = m.G0
	e = k - 32
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 10 {
		goto g
	}
	c = l1
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if o == 10 {
		goto i
	}
	d = l2
j:
	m.StepsLeft = b - 1
	q = Fn4679(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 8 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	h = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	v = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	f = g
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = n + 8
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = p + 8
	goto j
a:
	m.StepsLeft = b
	return 0
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C&254 == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn4674(m, c, e+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto l
	}
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&254 == 4 {
		goto n
	}
	m.StepsLeft = b - 1
	I = Fn4674(m, d, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn4675(m, 8686549, c, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = -1
	if l0 == c {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = j
	goto b
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 8 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	i = *(*int32)(unsafe.Add(a, uint32(z)+92))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	A = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		f = g
		goto b
	}
	goto c
e:
	if l0 == c {
		goto o
	}
f:
	m.StepsLeft = b - 1
	N = Fn4679(m, l0, e+16, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = g
	goto b
k:
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	goto m
n:
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	goto e
o:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, h, j, k, l, n, e, o, p, q, r, s, t, f, u int32
	var v, w, x, y, g, z, A, B, C, D, c int32
	var E, F, G, H, I, J int64
	_, _ = v, A
	i = m.G0
	d = i - 32
	m.G0 = d
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch h - 512 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4:
		goto c
	case 5:
		goto g
	default:
	}
	switch h - 256 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	C = Fn4829(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = C
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
g:
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= x {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4897(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = 0
	switch l2 {
	case 0, 3:
		c = g
		goto a
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 1 {
		c = g
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	m.StepsLeft = b - 1
	A = Fn4776(m, l0, 31, d+8, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = g
	goto a
i:
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= s {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4896(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	switch l2 {
	case 0, 3:
		c = f
		goto a
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 1 {
		c = f
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	m.StepsLeft = b - 1
	v = Fn4776(m, l0, 31, d+8, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = f
	goto a
f:
	m.StepsLeft = b - 1
	q = Fn4826(m, l0, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn4887(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l3 == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p | 1
	c = e
	goto a
d:
	m.StepsLeft = b - 1
	l = Fn4885(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
	goto a
h:
	m.StepsLeft = b - 1
	j = Fn4895(m, l0, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn4892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, W, X, Y, c, q, r, s, l, t, Z, aa, ab, h int32
	var n, u, ac, v, ad, ae, af, j, w, x, ag, y, ah, z, e, ai int32
	var A, aj, ak, B, al, am, C, D, an, ao, E, ap, aq, ar, as, at int32
	var F, au, av, G, f, H, I, J, o, K, aw, ax, ay, i, p, L int32
	var az, N, aA, aB, aC, k, O, P, aD, Q, aE, R, g, aF, S, aG int32
	var aH, T, aI, aJ, aK int32
	U = m.G0
	d = U - 32
	m.G0 = d
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if V != 64 {
		goto e
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if as == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+260))
	o = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if H == o {
		goto g
	}
	i = H
	p = I
h:
	L = *(*int32)(unsafe.Add(a, uint32(p)+264))
	az = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if az == i {
		goto i
	}
	k = i
	O = p
j:
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if aD != k {
		goto k
	}
	Q = 16
	m.StepsLeft = b - 1
	aE = Fn4695(m, f+Q, k, P+Q, k)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto l
	}
	R = 3
m:
	g = R
c:
	if g == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4877(m, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 | g
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553276, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4814(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	aq = Fn4776(m, l0, 109, 0, d+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		*(*int32)(unsafe.Add(a, uint32(aq)+4)) = l2
		goto b
	}
a:
	m.StepsLeft = b
	return
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if Y != 6 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+260))
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if q == l {
		goto q
	}
	h = q
	n = r
r:
	u = *(*int32)(unsafe.Add(a, uint32(n)+264))
	ac = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ac == h {
		goto s
	}
	j = h
	w = n
t:
	x = *(*int32)(unsafe.Add(a, uint32(w)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ag != j {
		goto u
	}
	y = 16
	m.StepsLeft = b - 1
	ah = Fn4695(m, c+y, j, x+y, j)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto v
	}
	z = 3
w:
	e = z
d:
	if e == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4877(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	C = l2 | e
	D = 8
y:
	*(*int32)(unsafe.Add(a, uint32(D+l0))) = C
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	t = 16
	m.StepsLeft = b - 1
	Z = Fn4695(m, c+t, l, s+t, l)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[1]))
		ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = ab
		n = aa
		goto r
	}
	e = 1
	goto d
s:
	v = 16
	m.StepsLeft = b - 1
	ad = Fn4695(m, c+v, h, u+v, h)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[1]))
		af = *(*int32)(unsafe.Add(a, uint32(c)+12))
		j = af
		w = ae
		goto t
	}
	e = 2
	goto d
u:
	e = 0
	goto d
v:
	z = 0
	goto w
x:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ai)
	m.StepsLeft = b - 1
	A = Fn4863(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ak&64 != 0 {
		goto z
	}
	B = 262
A:
	C = B
	D = 16
	goto y
z:
	B = 6
	goto A
f:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	m.StepsLeft = b - 1
	F = Fn4794(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	av = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if av&64 != 0 {
		goto B
	}
	G = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	goto b
B:
	G = 6
	goto C
g:
	K = 16
	m.StepsLeft = b - 1
	aw = Fn4695(m, f+K, o, J+K, o)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[1]))
		ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
		i = ay
		p = ax
		goto h
	}
	g = 1
	goto c
i:
	N = 16
	m.StepsLeft = b - 1
	aA = Fn4695(m, f+N, i, L+N, i)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[1]))
		aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
		k = aC
		O = aB
		goto j
	}
	g = 2
	goto c
k:
	g = 0
	goto c
l:
	R = 0
	goto m
n:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aF)
	m.StepsLeft = b - 1
	S = Fn4794(m, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aH&64 != 0 {
		goto D
	}
	T = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	goto b
D:
	T = 6
	goto E
}
func Fn4896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, f, g, F, c, G, H, h, i, o, p, q, j, r, s int32
	var I, J, k, l, t, u, v, n, w, x, y, d, z, K, L, N int32
	var O, P, A, B, C, Q, R, S, T, U, D, V, W, X int32
	E = m.G0
	e = E - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	m.StepsLeft = b - 1
	c = Fn4792(m, g, F, e+15)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 24 {
		goto e
	}
f:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if I == 2 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != 24 {
		goto b
	}
	k = g + 16
	l = 10399200
	t = 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto h
	}
	x = u - v
i:
	if x != 0 {
		goto b
	}
j:
	y = 12715732
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if z != 132 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto b
	}
	y = d + 8 + B<<2
	goto k
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	m.StepsLeft = b - 1
	Q = Fn4793(m, l0+8, c, C)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	Fn4900(m, l0, c, (C^-1)&base.B2i32(V != 0), l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	h = c + 16
	i = 10399200
	o = 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto o
	}
	s = p - q
p:
	if s == 0 {
		goto j
	}
	goto f
o:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto n
	}
	s = 0
	goto p
h:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto g
	}
	x = 0
	goto i
l:
	if z != 281 {
		goto b
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	A = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	goto d
m:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn4947(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, A, n, o, d, e, h, p, i, q, r, B, j, s, t, u int32
	var f, k, C, v, D, w, x, E, F, G, H, I, J, g, l, y int32
	var K, L, N, z, O, P int32
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	n = A << 1
	if uint32(l0) <= uint32(n^-1) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8492072)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 8
	d = l0 + n
	if uint32(d) <= uint32(o) {
		goto e
	}
	e = d
f:
	if uint32(d) <= 3072 {
		goto g
	}
	if uint32(d) <= 2093056 {
		goto h
	}
	m.StepsLeft = b - 1
	I = Fn4942(m, c, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
b:
	if g == 0 {
		z = 0
		goto i
	}
	l = g
j:
	y = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if base.B2i32(d == y)|base.B2i32(K != 1) == y {
		goto k
	}
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	z = l + N
i:
	m.StepsLeft = b
	return z
e:
	e = o
	goto f
g:
	h = e - 1
	if uint32(d) <= 64 {
		goto m
	}
	p = base.I32_clz(h)
	i = int32(uint32(h)>>(uint(29-p)%32)) - p<<2 + 104
n:
	q = i << 2
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = r + B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) < uint32(s) {
		goto o
	}
	t = j
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = c + q + 20
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn4940(m, c, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto b
m:
	i = int32(uint32(h) >> 3)
	goto n
o:
	t = s
	goto p
q:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	l = f
	goto j
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = f + r - 4
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	w = C ^ (D ^ v)
	x = 16711935
	if k != base.I32_rotr(w&x, int32(8))|base.I32_rotr(w, int32(24))&x {
		goto d
	}
	goto s
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	G = Fn4941(m, c, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
	goto b
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	base.MemoryFill(m, l, L, d)
	goto l
}
func Fn5005(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, d, h, t, i, u, v, j, w, g, x, k, e, y, l int32
	var n, o, f, p, z, q, A, r, B, C, D, E, F int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	if l0 == c {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	d = l0 - s
	m.StepsLeft = b - 1
	h = Fn4948(m, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+230)))
	if base.B2i32(h == i)|base.B2i32(u != 1) == i {
		goto c
	}
d:
	j = d & 2097151
	if j == 0 {
		goto e
	}
	g = d & -2097152
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != c {
		goto f
	}
	k = int32(uint32(j) >> 12)
	e = *(*int32)(unsafe.Add(a, uint32(g|k<<2)+432))
	if e < 0 {
		goto g
	}
	if uint32(e) <= 1073741823 {
		goto h
	}
	if d&4095 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = e & 1023
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A - r<<12
	m.StepsLeft = b - 1
	Fn4944(m, c, g, k, r)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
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
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+231)))
	base.MemoryFill(m, d, v, h)
	goto d
e:
	m.StepsLeft = b - 1
	Fn4943(m, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e << 2 & 124
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y - n
	o = c + l
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d == f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = d + n - 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = 16711935
	*(*int32)(unsafe.Add(a, uint32(p))) = z ^ (p ^ (base.I32_rotr(f, int32(24))&q | base.I32_rotr(f&q, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = d
	m.StepsLeft = b
	return
}
func Fn5053(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, c, l, e, t, u, g, v, n, w, h, x, f, y, z int32
	var A, B, i, o, C, j, D, E, F, G, H, p, q, r, I, J int32
	var s int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 10000001 <= k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = k + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c <= d {
		goto c
	}
	h = d
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = x + h<<4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if 0 < i {
		goto e
	}
	s = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s + 1
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	m.StepsLeft = b
	return
c:
	if 0 < c {
		goto i
	}
	e = 4
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, e<<4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	n = (e - d) << 4
	if n != 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = w
	goto d
i:
	if 134217727 < uint32(c) {
		goto h
	}
	l = 1
	e = int32(uint32(c+l)>>(uint(l)%32)) + c
	goto j
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	m.StepsLeft = b
	return
l:
	base.MemoryFill(m, g+d<<4, int32(0), n)
	goto m
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	j = m.T0[C].(func(*base.Module, int32) int32)(m, i<<2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(E+F<<4)+12)) = j
	if j == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	p = j
	q = H
o:
	r = q << 2
	if r != 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = J
	goto f
n:
	p = o
	q = i
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, p, I, r)
	goto q
}
func Fn5065(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, w, c, x, d, y, z, k, l, n, f, o, p, A, e int32
	var q, B, C, r, D, E, F, G, H, g, s, I, t, J, K, L int32
	var u, v, N, h int32
	var O, P int64
	i = 0
	if l0 == i {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != -1 {
		h = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		h = -1
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	m.StepsLeft = b - 1
	d = Fn5056(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	O = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = P
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = L
	m.StepsLeft = b - 1
	u = Fn5069(m, c)
	a = m.M
	b = m.StepsLeft
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	m.StepsLeft = b - 1
	Fn5060(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	h = u
b:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn5060(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 0 < n {
		goto h
	}
	t = l
i:
	J = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	f = 0
	o = n
	p = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = *(*int32)(unsafe.Add(a, uint32(A+f)))
	if e != 0 {
		goto k
	}
	g = o
l:
	s = p + 1
	if s < g {
		f = f + 4
		o = g
		p = s
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = I
	goto i
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if q != 0 {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if r != 0 {
		goto o
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g = H
	goto l
m:
	B = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
o:
	D = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5146(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var d, t, n, u, v, o, w, x, g, y, h, a, b, i, j, k int32
	var z, A, p, B, q, r, s, l, e int32
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch t | 32 - 99 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = d
	case 6:
		a = 8480431
		b = l0
		goto a
	case 10:
		goto g
	case 11:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
b:
	m.StepsLeft = f
	return e
a:
	i = b + 1
	if i != a {
		goto k
	}
l:
	s = 0
m:
	l = s
d:
	e = base.B2i32(l == 0)
	goto b
c:
	a = h
	b = l0
	goto a
j:
	h = 8582657
	goto c
i:
	h = 8394720
	goto c
h:
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if x&223 != 79 {
		e = d
		goto b
	}
	g = l0 + 2
	y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch y | 32 - 104 {
	case 0:
		a = 8531931
		b = g
		goto a
	default:
		e = d
		goto b
	case 10:
		goto n
	case 11:
		goto o
	case 15:
		goto p
	}
g:
	h = 8554601
	goto c
f:
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch v | 32 - 101 {
	case 0:
		goto q
	default:
		e = d
		goto b
	case 4:
		a = 8593923
		b = l0 + 1
		goto a
	}
e:
	n = l0 + 1
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch u | 32 - 104 {
	case 0:
		a = 8594350
		b = n
		goto a
	default:
		e = d
		goto b
	case 7:
	}
	a = 8427026
	b = n
	goto a
q:
	o = l0 + 2
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch w | 32 - 99 {
	case 0:
		a = 8544821
		b = o
		goto a
	default:
		e = d
		goto b
	case 3:
	}
	a = 8475321
	b = o
	goto a
p:
	a = 8480376
	b = g
	goto a
o:
	a = 8565335
	b = g
	goto a
n:
	a = 8532243
	b = g
	goto a
k:
	if i == 0 {
		goto r
	}
	if a == 0 {
		goto s
	}
	j = i
	k = a
t:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(c, uint32(z)+uint32(_consts[82]))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	B = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[82]))))
	q = A - B
	if q != 0 {
		s = q
		goto m
	}
	r = 1
	if p != 0 {
		j = j + r
		k = k + r
		goto t
	}
	goto l
r:
	l = -1
	goto d
s:
	l = 1
	goto d
}
func Fn5162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, i, j, f, d, k, l, e, n, o, p, q, t, u, g int32
	var r, v, w, x, y, z, h int32
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = s
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = 0
	if l0 == j {
		e = j
		goto a
	}
	f = 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = 255
	if base.B2i32(uint32((d-48)&k) < 10)|base.B2i32(uint32((d&223-65)&k) < 26)|(base.B2i32(d == 95)|base.B2i32(uint32(d-45) < 2))|base.B2i32(d == 126) != 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l&1 != 0 {
		goto h
	}
	if l&4 == 0 {
		goto c
	}
	if base.I32_extend8_s(d) < 33 {
		e = f
		goto a
	}
	switch d - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		e = f
		goto a
	default:
	}
c:
	e = 0
a:
	if e != 0 {
		goto b
	}
	switch i - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 14, 25, 26, 28, 30, 31, 58, 60:
		goto b
	default:
	case 4:
		goto i
	}
d:
	if l0 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if q != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = c - g
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+36)))
	if v&2 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	y = Fn5160(m, g, r)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	h = y
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = a
	return -1
b:
	if i == 37 {
		goto n
	}
	p = 1
o:
	c = c + p
	goto g
h:
	switch d - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		e = f
		goto a
	default:
		goto c
	}
i:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if uint32((n-48)&255) < 10 {
		goto p
	}
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto d
	}
p:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if uint32((o-48)&255) < 10 {
		goto b
	}
	switch o - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto b
	default:
		goto d
	}
n:
	p = 3
	goto o
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return 0
j:
	t = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto k
	}
f:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	w = Fn5021(m, g, r)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	h = w
	goto m
}
func Fn5199(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, e, s, t, u, v, c, w, f, g, x, h, i, y, d int32
	var j, z, A, B, C, D, k, E, F, G, l, n, H, o, p, I int32
	var J, K int32
	if l0 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn5376(m, l0+108, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = t & v
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if w != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if g&30 != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	d = y
f:
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn5022(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	if j != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n = l | 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	H = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if H != 0 {
		goto j
	}
	p = n
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if I == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = p | 2
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if J&2 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = K | 4
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = x
	goto f
e:
	d = (0 - g&1) & 8666661
	goto f
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if C&4 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5397(m, c, 8509412, 8634355, 8570428)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	if k != 0 {
		goto a
	}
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
j:
	o = l | 9
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = o
	p = o
	goto k
}
func Fn5221(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, h, i, j, x, y, k, z, d, e, A, B, C, D int32
	var E, f, l, F, n, o, p, G, H, I, g, q, r, s, J, t int32
	var u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if w&67108864 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if h == 0 {
		goto a
	}
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = 8
	m.StepsLeft = b - 1
	x = Fn10573(m, c+j, 10423792, 249, j, 2858)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+36))
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B + C - D
	m.StepsLeft = b - 1
	Fn6048(m, l0, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if f <= 0 {
		goto c
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = f - l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if f != l {
		goto f
	}
	n = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < g {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if u != 0 {
		i = u
		goto e
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = F + f*20 - 40
	goto g
h:
	q = 1
	r = g - q
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if g != q {
		goto j
	}
	t = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = t
	*(*int32)(unsafe.Add(a, uint32(s+r<<2))) = 0
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(s+g<<2-8)))
	t = J
	goto k
}
func Fn5375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, c, C, k, W, D, d, l, g, X, Y, E, n, r, s int32
	var F, Z, G, h, H, I, aa, f, ab, ac, ad, t, u, v, J, ae int32
	var K, i, af, ag, ah, L, ai, w, N, x, y, O, aj, P, o, z int32
	var Q, A, B, R, ak, S, p, T, al, U, q, am, an, e int32
	_, _ = X, am
	j = 0
	V = m.G0
	c = V - 96
	m.G0 = c
	if l1 == j {
		e = j
		goto a
	}
	if l1 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C == 0 {
		goto g
	}
	k = C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if W == 1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if D != 0 {
		k = D
		goto j
	}
g:
	d = 0
l:
	if d != 0 {
		goto m
	}
n:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	X = Fn5330(m, l0, g, 525, 2, g, g, g, g, 8729044, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	e = j
a:
	m.G0 = c + 96
	m.StepsLeft = b
	return e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if E == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if n == 0 {
		goto q
	}
	if n == l {
		goto r
	}
	if n == 0 {
		goto s
	}
	if l == 0 {
		goto t
	}
	r = n
	s = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F != Z {
		goto v
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto u
	}
	h = 1
c:
	if h != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	f = Fn5382(m, aa, I, c+32, 50)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if f == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	t = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if t == f {
		goto y
	}
	if t == 0 {
		goto z
	}
	if f == 0 {
		goto A
	}
	u = t
	v = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J != ae {
		goto C
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto B
	}
	i = 1
d:
	if f == c+32 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == af {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
i:
	L = 1
	if i == L {
		e = L
		goto a
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	w = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	N = 8635465
	if w == N {
		goto D
	}
	if w == 0 {
		goto E
	}
	x = w
	y = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if O != aj {
		goto G
	}
	P = 1
	if O != 0 {
		x = x + P
		y = y + P
		goto F
	}
	o = 1
e:
	if o != 0 {
		goto H
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	U = *(*int32)(unsafe.Add(a, uint32(al)+8))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	m.StepsLeft = b - 1
	am = Fn5330(m, l0, d, 531, 2, T, U, q, q, 8757828, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = q
	goto a
k:
	d = k
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto o
	}
	goto n
b:
	m.StepsLeft = b
	return 0
p:
	e = 1
	goto a
q:
	e = 1
	goto a
r:
	h = 1
	goto c
s:
	h = 0
	goto c
t:
	h = 0
	goto c
v:
	h = 0
	goto c
w:
	e = 1
	goto a
x:
	m.StepsLeft = b - 1
	Fn5327(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	e = j
	goto a
y:
	i = 1
	goto d
z:
	i = 0
	goto d
A:
	i = 0
	goto d
C:
	i = 0
	goto d
D:
	o = 1
	goto e
E:
	o = 0
	goto e
G:
	o = 0
	goto e
H:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = 8509412
	if z == Q {
		goto J
	}
	if z == 0 {
		goto K
	}
	A = z
	B = Q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if R != ak {
		goto M
	}
	S = 1
	if R != 0 {
		A = A + S
		B = B + S
		goto L
	}
	p = 1
f:
	if p != 0 {
		e = 1
		goto a
	}
	goto I
J:
	p = 1
	goto f
K:
	p = 0
	goto f
M:
	p = 0
	goto f
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, g, l, n, s, i, e, t, u, v, w, o, x, y int32
	var z, A, c, B, d, C, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, W, f int32
	_, _, _, _, _ = D, G, L, P, R
	h = 0
	if l1 == h {
		goto h
	}
	if l2 != 0 {
		i = h
		e = h
		goto e
	}
	if l0 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q == 13 {
		g = 4
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if r == 0 {
		goto f
	}
	g = 0
g:
	l = 1
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if n == 0 {
		i = g
		e = l
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(n)+4))
	i = g | base.B2i32(s == 2)
	e = l
e:
	if l1 == 0 {
		goto i
	}
	if e != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if 1 < uint32(v-3) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if w != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if o == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	z = Fn5022(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	m.StepsLeft = a
	return f
h:
	m.StepsLeft = a
	return 0
f:
	g = 2
	goto g
i:
	m.StepsLeft = a - 1
	t = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = t
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	c = Fn5123(m, 50)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
l:
	f = 0
	goto c
j:
	m.StepsLeft = a - 1
	x = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto c
k:
	d = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch C - 3 {
	case 0, 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	p = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if p != 0 {
		d = p
		goto m
	}
	m.StepsLeft = a - 1
	T = Fn5125(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5126(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = T
	goto c
p:
	m.StepsLeft = a - 1
	Fn5126(m, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
o:
	if e == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	L = Fn5136(m, c, 8707933, 1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	P = Fn5137(m, c, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5136(m, c, 8664704, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	j = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if j == 0 {
		goto b
	}
	if e == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	k = Fn5258(m, j, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	G = Fn5137(m, c, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = a - 1
	D = Fn5137(m, c, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	Fn5405(m, c, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, v, G, w, o, H, I, J, K, x, L, d, N, y, e, O int32
	var z, g, p, q, r, A, P, B, h, Q, C, j, s, t, u, D int32
	var R, E, i, S, F, f, T, U, V, W, k, X, Y, l, c int32
	n = 1
	if l2 == 0 {
		c = n
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if l0 == v {
		c = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 18 {
		c = n
		goto a
	}
	w = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(l1 == w)|base.B2i32(o == w) != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H != 120 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if I != 109 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if J != 108 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn5445(m, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	if x != 0 {
		l = x
		goto c
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return c
h:
	c = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto h
b:
	d = l0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N != 1 {
		goto j
	}
	e = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O == 1 {
		goto l
	}
m:
	f = 0
	if base.B2i32(l1 == f)|o != 0 {
		c = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T != 120 {
		c = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 109 {
		c = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if V != 108 {
		c = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if W != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5446(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	if k == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k
	l = k
	goto c
g:
	m.StepsLeft = b
	return 0
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if y != 0 {
		d = y
		goto i
	}
	goto h
l:
	z = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if z != 0 {
		goto o
	}
p:
	if l0 == e {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if j == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s == l1 {
		goto q
	}
	if s == 0 {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	t = s
	u = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D != R {
		goto u
	}
	E = 1
	if D != 0 {
		t = t + E
		u = u + E
		goto t
	}
	i = 1
d:
	if i == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if S != 0 {
		l = j
		goto c
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if F != 0 {
		e = F
		goto k
	}
	goto m
o:
	g = z
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p == l1 {
		goto w
	}
	if p == 0 {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	q = p
	r = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A != P {
		goto A
	}
	B = 1
	if A != 0 {
		q = q + B
		r = r + B
		goto z
	}
	h = 1
e:
	if h != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C != 0 {
		g = C
		goto v
	}
	goto p
w:
	h = 1
	goto e
x:
	h = 0
	goto e
y:
	h = 0
	goto e
A:
	h = 0
	goto e
B:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q != 0 {
		l = g
		goto c
	}
	goto C
q:
	i = 1
	goto d
r:
	i = 0
	goto d
s:
	i = 0
	goto d
u:
	i = 0
	goto d
n:
	m.StepsLeft = b
	return -1
}
func Fn5514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var cP, aJ, br, bs, av, cQ, d, c, G, J, gr, gs, bt, bu, gt, gu int32
	var cR, aw, gv, cS, cT, bv, gw, bw, cU, gx, gy, cV, cW, aK, aL, aM int32
	var g, aN, X, aO, aP, gz, cX, ax, gA, cY, cZ, bx, gB, by, c0, gC int32
	var ay, Y, an, bz, c1, c2, aQ, gD, c3, c4, bA, c5, bB, x, gE, gF int32
	var bC, bD, gG, gH, k, l, gI, gJ, aR, c6, aS, c7, c8, c9, t, da int32
	var db, aT, dc, dd, de, df, Z, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var bE, dp, dq, gK, gL, gM, gN, gO, gP, gQ, dr, ds, bF, ao, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, bG, dC, dD, gR, gS, gT, gU, gV, gW int32
	var gX, dE, dF, bH, K, L, bI, bJ, dG, gY, gZ, g0, g1, bK, bL, g2 int32
	var g3, dH, bM, aa, y, dI, z, e, N, g4, g5, bN, bO, g6, g7, dJ int32
	var az, g8, dK, dL, bP, g9, bQ, dM, ha, hb, dN, dO, aU, aV, aW, h int32
	var aX, ab, aY, aZ, hc, dP, aA, hd, dQ, dR, bR, he, bS, dS, hf, aB int32
	var ac, ap, bT, dT, dU, a0, hg, dV, dW, bU, dX, bV, A, hh, hi, bW int32
	var bX, hj, hk, n, o, hl, hm, a1, dY, a2, dZ, d0, d1, u, d2, d3 int32
	var a3, d4, d5, d6, d7, ad, d8, d9, ea, eb, ec, ed, ee, ef, eg, bY int32
	var eh, ei, hn, ho, hp, hq, hr, hs, ht, ej, ek, bZ, aq, el, em, en int32
	var eo, ep, eq, er, es, et, b0, eu, ev, hu, hv, hw, hx, hy, hz, hA int32
	var ew, ex, b1, O, P, b2, b3, ey, hB, hC, hD, hE, b4, b5, hF, hG int32
	var ez, b6, ae, B, H, Q, hH, hI, b7, b8, hJ, hK, eA, aC, hL, eB int32
	var eC, b9, hM, ca, eD, hN, hO, eE, eF, a4, a5, a6, i, a7, af, a8 int32
	var a9, hP, eG, aD, hQ, eH, eI, cb, hR, cc, eJ, hS, aE, ag, ar, cd int32
	var eK, eL, ba, hT, eM, eN, ce, eO, cf, C, hU, hV, cg, ch, hW, hX int32
	var p, q, hY, hZ, bb, eP, bc, eQ, eR, eS, v, eT, eU, bd, eV, eW int32
	var eX, eY, ah, eZ, e0, e1, e2, e3, e4, e5, e6, e7, ci, e8, e9, h0 int32
	var h1, h2, h3, h4, h5, h6, fa, fb, cj, as, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, ck, fl, fm, h7, h8, h9, ia, ib, ic, id, fn, fo, cl int32
	var R, S, cm, cn, fp, ie, ig, ih, ii, co, cp, ij, ik, fq, cq, ai int32
	var D, fr, cr, T, cs, f, I, U, il, im, ct, cu, in, io, fs, aF int32
	var ip, ft, fu, cv, iq, cw, fv, ir, is, fw, fx, be, bf, bg, j, bh int32
	var aj, bi, bj, it, fy, aG, iu, fz, fA, cx, iv, cy, fB, iw, aH, ak int32
	var at, cz, fC, fD, bk, ix, fE, fF, cA, fG, cB, E, iy, iz, cC, cD int32
	var iA, iB, r, s, iC, iD, bl, fH, bm, fI, fJ, fK, w, fL, fM, bn int32
	var fN, fO, fP, fQ, al, fR, fS, fT, fU, fV, fW, fX, fY, fZ, cE, f0 int32
	var f1, iE, iF, iG, iH, iI, iJ, iK, f2, f3, cF, au, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, cG, gd, ge, iL, iM, iN, iO, iP, iQ, iR, gf int32
	var gg, cH, V, W, cI, cJ, gh, iS, iT, iU, iV, cK, cL, iW, iX, gi int32
	var cM, am, F, gj, gk, gl, gm, cN, gn, bo, aI, bp, bq, iY, cO, gp int32
	var gq int32
	if uint32(l1) < uint32(l2) {
		goto ap
	}
aq:
	m.StepsLeft = b
	return
ap:
	cP = 2
	aJ = l1
	br = l1 - cP
	bs = l1<<(uint(cP)%32) + l0 - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = aJ - 1
	cQ = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0+av<<(uint(cQ)%32))))
	c = *(*int32)(unsafe.Add(a, uint32(l0+aJ<<(uint(cQ)%32))))
	G = 0
	if d == G {
		goto as
	}
	if c == 0 {
		goto at
	}
	if d == c {
		goto au
	}
	J = 1
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch gr - J {
	case 0:
		goto av
	case 1:
		goto aw
	case 2, 3, 6, 7:
		goto ax
	default:
		g = d
		aN = G
		X = G
		aO = J
	case 17:
		aa = J
		goto e
	}
G:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(aP) {
		ay = G
		goto y
	}
	if int32(1)<<(uint(aP)%32)&408 == 0 {
		goto ay
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cX != 0 {
		goto az
	}
	cZ = c
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	if bx == 0 {
		ay = c
		goto y
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if gB != 1 {
		ay = c
		goto y
	}
	by = bx
	c0 = 2
aB:
	gC = *(*int32)(unsafe.Add(a, uint32(by)+40))
	if 0 <= gC {
		ay = c
		goto y
	}
	Y = by
	an = c0
	bz = c
U:
	if Y == g {
		goto aC
	}
	if base.B2i32(an != 3)|base.B2i32(uint32(X) < 2) != 0 {
		goto V
	}
	c4 = g
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if bA == 0 {
		goto V
	}
	if bA != Y {
		c4 = bA
		goto aD
	}
q:
	y = 1
a:
	dI = 0
	if base.B2i32(y == -2)|base.B2i32(dI <= y) == dI {
		goto aE
	}
aF:
	gp = 1
	gq = aJ + gp
	if gq != l2 {
		aJ = gq
		br = br + gp
		bs = bs + 4
		goto ar
	}
	goto aq
as:
	y = -2
	goto a
at:
	y = -2
	goto a
au:
	y = 0
	goto a
f:
	y = -1
	goto a
e:
	y = aa
	goto a
g:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if gI == l {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gJ == l {
		goto f
	}
	aR = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if c6 != 0 {
		goto aG
	}
	t = aR
	da = k
aH:
	db = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if db != 0 {
		goto aI
	}
	df = l
	Z = aR
aJ:
	if df != da {
		goto aK
	}
	if Z <= t {
		bF = l
		ao = Z
		goto W
	}
	dg = (Z - t) & 7
	if dg == 0 {
		goto aL
	}
	dh = Z
	di = l
	dj = dg
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = 1
	dl = dh - dk
	dm = *(*int32)(unsafe.Add(a, uint32(di)+20))
	dn = dj - dk
	if dn != 0 {
		dh = dl
		di = dm
		dj = dn
		goto aM
	}
	do = dl
	bE = dm
aN:
	if 4294967288 < uint32(t-Z) {
		bF = bE
		ao = t
		goto W
	}
	dp = do
	dq = bE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	ds = dp - 8
	if t < ds {
		dp = ds
		dq = dr
		goto aO
	}
	bF = dr
	ao = t
W:
	if t <= ao {
		bH = k
		goto X
	}
	dt = (t - ao) & 7
	if dt == 0 {
		goto aP
	}
	du = t
	dv = k
	dw = dt
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 1
	dy = du - dx
	dz = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	dA = dw - dx
	if dA != 0 {
		du = dy
		dv = dz
		dw = dA
		goto aQ
	}
	dB = dy
	bG = dz
aR:
	if 4294967288 < uint32(ao-t) {
		bH = bG
		goto X
	}
	dC = dB
	dD = bG
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(gX)+20))
	dF = dC - 8
	if ao < dF {
		dC = dF
		dD = dE
		goto aS
	}
	bH = dE
X:
	K = bH
	L = bF
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bI == bJ {
		goto aU
	}
	if bI == 0 {
		goto aV
	}
	if bJ != 0 {
		K = bJ
		L = bI
		goto aT
	}
	y = -2
	goto a
H:
	k = c
	l = d
	goto g
C:
	g = aK
	aN = d
	X = aL
	aO = aM
	goto G
Y:
	aK = cV
	aL = cW
	aM = 0
	goto C
aw:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = gy
	cW = 1
	goto Y
ax:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cR != 0 {
		goto aW
	}
	cT = d
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if bv == 0 {
		goto aY
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if gw != 1 {
		goto aZ
	}
	bw = bv
	cU = 2
a0:
	gx = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	if gx < 0 {
		cV = bw
		cW = cU
		goto Y
	}
	aK = d
	aL = 0
	aM = J
	goto C
av:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if gs != 1 {
		g = d
		aN = G
		X = G
		aO = J
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= bt {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bu {
		goto H
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if gt != gu {
		goto H
	}
	if bu < bt {
		goto q
	}
	if !(bu <= bt) {
		goto f
	}
	g = d
	aN = 0
	X = G
	aO = J
	goto G
aW:
	aw = cR
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if gv == 1 {
		bw = aw
		cU = 3
		goto a0
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if cS != 0 {
		aw = cS
		goto a1
	}
	cT = aw
	goto aX
aY:
	aK = d
	aL = G
	aM = J
	goto C
aZ:
	aK = d
	aL = G
	aM = J
	goto C
I:
	gE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gE != 1 {
		k = x
		l = g
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gF != 1 {
		k = x
		l = g
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= bC {
		k = x
		l = g
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if 0 <= bD {
		k = x
		l = g
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	gH = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if gG != gH {
		k = x
		l = g
		goto g
	}
	if bD < bC {
		goto q
	}
	if bD <= bC {
		k = x
		l = g
		goto g
	}
	goto f
y:
	if aO != 0 {
		x = c
		goto I
	}
	Y = c
	an = 0
	bz = ay
	goto U
ay:
	if aP == 2 {
		gz = *(*int32)(unsafe.Add(a, uint32(c)+20))
		Y = gz
		an = 1
		bz = c
		goto U
	}
	if aP != 18 {
		ay = G
		goto y
	}
	goto q
az:
	ax = cX
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if gA == 1 {
		by = ax
		c0 = 3
		goto aB
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	if cY != 0 {
		ax = cY
		goto a2
	}
	cZ = ax
	goto aA
aC:
	if an == X {
		goto a3
	}
	if X < an {
		goto a4
	}
	c3 = -1
a5:
	y = c3
	goto a
a3:
	c1 = bz
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(c1)+28))
	if aQ == 0 {
		aa = c2
		goto e
	}
	if aQ == aN {
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if gD != 1 {
		c1 = aQ
		goto a6
	}
	aa = c2
	goto e
a4:
	c3 = 1
	goto a5
V:
	if base.B2i32(X != 3)|base.B2i32(an < 2) != 0 {
		x = Y
		goto I
	}
	c5 = Y
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if bB == 0 {
		x = Y
		goto I
	}
	if bB != g {
		c5 = bB
		goto a7
	}
	aa = -1
	goto e
aG:
	aS = c6
	c7 = aR
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == l {
		aa = 1
		goto e
	}
	c8 = c7 + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if c9 != 0 {
		aS = c9
		c7 = c8
		goto a8
	}
	t = c8
	da = aS
	goto aH
aI:
	aT = db
	dc = aR
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aT {
		goto f
	}
	dd = dc + 1
	de = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if de != 0 {
		aT = de
		dc = dd
		goto a9
	}
	df = aT
	Z = dd
	goto aJ
aK:
	y = -2
	goto a
aL:
	do = Z
	bE = l
	goto aN
aP:
	dB = t
	bG = k
	goto aR
aU:
	dG = 1
	gY = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if L == gY {
		aa = dG
		goto e
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if gZ == L {
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if g0 != 1 {
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if g1 != 1 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if 0 <= bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= bL {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if g2 != g3 {
		goto r
	}
	if bL < bK {
		goto q
	}
	if bL <= bK {
		goto r
	}
	goto f
aV:
	y = -2
	goto a
r:
	dH = L
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(dH)+24))
	if bM == 0 {
		goto f
	}
	if K != bM {
		dH = bM
		goto ba
	}
	aa = dG
	goto e
aE:
	z = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == z {
		goto bb
	}
	if e == 0 {
		goto bc
	}
	if c == e {
		goto bd
	}
	N = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch g4 - N {
	case 0:
		goto be
	case 1:
		goto bf
	case 2, 3, 6, 7:
		goto bg
	default:
		h = c
		aX = z
		ab = z
		aY = N
	case 17:
		ae = N
		goto h
	}
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(aZ) {
		aB = z
		goto z
	}
	if int32(1)<<(uint(aZ)%32)&408 == 0 {
		goto bh
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if dP != 0 {
		goto bi
	}
	dR = e
bj:
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	if bR == 0 {
		aB = e
		goto z
	}
	he = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if he != 1 {
		aB = e
		goto z
	}
	bS = bR
	dS = 2
bk:
	hf = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	if 0 <= hf {
		aB = e
		goto z
	}
	ac = bS
	ap = dS
	bT = e
Z:
	if ac == h {
		goto bl
	}
	if base.B2i32(ap != 3)|base.B2i32(uint32(ab) < 2) != 0 {
		goto aa
	}
	dW = h
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	if bU == 0 {
		goto aa
	}
	if bU != ac {
		dW = bU
		goto bm
	}
s:
	B = 1
b:
	if base.B2i32(B == -2)|base.B2i32(0 < B) != 0 {
		aI = z
		goto K
	}
	H = 0
	if c == H {
		goto bn
	}
	if d == 0 {
		goto bo
	}
	if c == d {
		goto bp
	}
	Q = 1
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch hH - Q {
	case 0:
		goto bq
	case 1:
		goto br
	case 2, 3, 6, 7:
		goto bs
	default:
		i = c
		a7 = H
		af = H
		a8 = Q
	case 17:
		ai = Q
		goto i
	}
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 18 < uint32(a9) {
		aE = H
		goto A
	}
	if int32(1)<<(uint(a9)%32)&408 == 0 {
		goto bt
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if eG != 0 {
		goto bu
	}
	eI = d
bv:
	cb = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if cb == 0 {
		aE = d
		goto A
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if hR != 1 {
		aE = d
		goto A
	}
	cc = cb
	eJ = 2
bw:
	hS = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	if 0 <= hS {
		aE = d
		goto A
	}
	ag = cc
	ar = eJ
	cd = d
ab:
	if ag == i {
		goto bx
	}
	if base.B2i32(ar != 3)|base.B2i32(uint32(af) < 2) != 0 {
		goto ac
	}
	eN = i
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	if ce == 0 {
		goto ac
	}
	if ce != ag {
		eN = ce
		goto by
	}
t:
	D = 1
c:
	fr = 0
	if base.B2i32(D == -2)|base.B2i32(fr <= D) == fr {
		goto bz
	}
	cr = av
	T = int32(uint32(av) >> 1)
	cs = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+T<<2)))
	I = 0
	if c == I {
		goto bB
	}
	if f == 0 {
		goto bC
	}
	if c == f {
		goto bD
	}
	U = 1
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch il - U {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2, 3, 6, 7:
		goto bG
	default:
		j = c
		bh = I
		aj = I
		bi = U
	case 17:
		am = U
		goto j
	}
M:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 18 < uint32(bj) {
		aH = I
		goto B
	}
	if int32(1)<<(uint(bj)%32)&408 == 0 {
		goto bH
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if fy != 0 {
		goto bI
	}
	fA = f
bJ:
	cx = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	if cx == 0 {
		aH = f
		goto B
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if iv != 1 {
		aH = f
		goto B
	}
	cy = cx
	fB = 2
bK:
	iw = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	if 0 <= iw {
		aH = f
		goto B
	}
	ak = cy
	at = fB
	cz = f
ad:
	if ak == j {
		goto bL
	}
	if base.B2i32(at != 3)|base.B2i32(uint32(aj) < 2) != 0 {
		goto ae
	}
	fF = j
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(fF)+20))
	if cA == 0 {
		goto ae
	}
	if cA != ak {
		fF = cA
		goto bM
	}
u:
	F = 1
d:
	gj = 0
	if base.B2i32(F != -2)&base.B2i32(F <= gj) == gj {
		goto bN
	}
	gl = cr - T
	if uint32(gl) <= 1 {
		goto bO
	}
	gm = cr
	cN = T
	gn = gl
bP:
	cr = gm
	T = int32(uint32(gn)>>1) + cN
	cs = cN
	goto bA
N:
	*(*int32)(unsafe.Add(a, uint32(l0+cO<<2))) = c
	goto aF
K:
	bp = br
	bq = bs
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq+4))) = iY
	if bp == -1 {
		cO = aI
		goto N
	}
	if uint32(aI) <= uint32(bp) {
		bp = bp - 1
		bq = bq - 4
		goto bQ
	}
	cO = aI
	goto N
bb:
	B = -2
	goto b
bc:
	B = -2
	goto b
bd:
	B = 0
	goto b
k:
	B = -1
	goto b
h:
	B = ae
	goto b
l:
	hl = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if hl == o {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if hm == o {
		goto k
	}
	a1 = 0
	dY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dY != 0 {
		goto bR
	}
	u = a1
	d2 = n
bS:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d3 != 0 {
		goto bT
	}
	d7 = o
	ad = a1
bU:
	if d7 != d2 {
		goto bV
	}
	if ad <= u {
		bZ = o
		aq = ad
		goto af
	}
	d8 = (ad - u) & 7
	if d8 == 0 {
		goto bW
	}
	d9 = ad
	ea = o
	eb = d8
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = 1
	ed = d9 - ec
	ee = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	ef = eb - ec
	if ef != 0 {
		d9 = ed
		ea = ee
		eb = ef
		goto bX
	}
	eg = ed
	bY = ee
bY:
	if 4294967288 < uint32(u-ad) {
		bZ = bY
		aq = u
		goto af
	}
	eh = eg
	ei = bY
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ei)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(ht)+20))
	ek = eh - 8
	if u < ek {
		eh = ek
		ei = ej
		goto bZ
	}
	bZ = ej
	aq = u
af:
	if u <= aq {
		b1 = n
		goto ag
	}
	el = (u - aq) & 7
	if el == 0 {
		goto b0
	}
	em = u
	en = n
	eo = el
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = 1
	eq = em - ep
	er = *(*int32)(unsafe.Add(a, uint32(en)+20))
	es = eo - ep
	if es != 0 {
		em = eq
		en = er
		eo = es
		goto b1
	}
	et = eq
	b0 = er
b2:
	if 4294967288 < uint32(aq-u) {
		b1 = b0
		goto ag
	}
	eu = et
	ev = b0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ev)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	ex = eu - 8
	if aq < ex {
		eu = ex
		ev = ew
		goto b3
	}
	b1 = ew
ag:
	O = b1
	P = bZ
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if b2 == b3 {
		goto b5
	}
	if b2 == 0 {
		goto b6
	}
	if b3 != 0 {
		O = b3
		P = b2
		goto b4
	}
	B = -2
	goto b
O:
	n = e
	o = c
	goto l
D:
	h = aU
	aX = c
	ab = aV
	aY = aW
	goto J
ah:
	aU = dN
	aV = dO
	aW = 0
	goto D
bf:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dN = hb
	dO = 1
	goto ah
bg:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dJ != 0 {
		goto b7
	}
	dL = c
b8:
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if bP == 0 {
		goto b9
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if g9 != 1 {
		goto ca
	}
	bQ = bP
	dM = 2
cb:
	ha = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	if ha < 0 {
		dN = bQ
		dO = dM
		goto ah
	}
	aU = c
	aV = 0
	aW = N
	goto D
be:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g5 != 1 {
		h = c
		aX = z
		ab = z
		aY = N
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bN {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 <= bO {
		goto O
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if g6 != g7 {
		goto O
	}
	if bO < bN {
		goto s
	}
	if !(bO <= bN) {
		goto k
	}
	h = c
	aX = 0
	ab = z
	aY = N
	goto J
b7:
	az = dJ
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if g8 == 1 {
		bQ = az
		dM = 3
		goto cb
	}
	dK = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if dK != 0 {
		az = dK
		goto cc
	}
	dL = az
	goto b8
b9:
	aU = c
	aV = z
	aW = N
	goto D
ca:
	aU = c
	aV = z
	aW = N
	goto D
P:
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hh != 1 {
		n = A
		o = h
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hi != 1 {
		n = A
		o = h
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= bW {
		n = A
		o = h
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if 0 <= bX {
		n = A
		o = h
		goto l
	}
	hj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	hk = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if hj != hk {
		n = A
		o = h
		goto l
	}
	if bX < bW {
		goto s
	}
	if bX <= bW {
		n = A
		o = h
		goto l
	}
	goto k
z:
	if aY != 0 {
		A = e
		goto P
	}
	ac = e
	ap = 0
	bT = aB
	goto Z
bh:
	if aZ == 2 {
		hc = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ac = hc
		ap = 1
		bT = e
		goto Z
	}
	if aZ != 18 {
		aB = z
		goto z
	}
	goto s
bi:
	aA = dP
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if hd == 1 {
		bS = aA
		dS = 3
		goto bk
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if dQ != 0 {
		aA = dQ
		goto cd
	}
	dR = aA
	goto bj
bl:
	if ap == ab {
		goto ce
	}
	if ab < ap {
		goto cf
	}
	dV = -1
cg:
	B = dV
	goto b
ce:
	dT = bT
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(dT)+28))
	if a0 == 0 {
		ae = dU
		goto h
	}
	if a0 == aX {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if hg != 1 {
		dT = a0
		goto ch
	}
	ae = dU
	goto h
cf:
	dV = 1
	goto cg
aa:
	if base.B2i32(ab != 3)|base.B2i32(ap < 2) != 0 {
		A = ac
		goto P
	}
	dX = ac
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+20))
	if bV == 0 {
		A = ac
		goto P
	}
	if bV != h {
		dX = bV
		goto ci
	}
	ae = -1
	goto h
bR:
	a2 = dY
	dZ = a1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == o {
		ae = 1
		goto h
	}
	d0 = dZ + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if d1 != 0 {
		a2 = d1
		dZ = d0
		goto cj
	}
	u = d0
	d2 = a2
	goto bS
bT:
	a3 = d3
	d4 = a1
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == a3 {
		goto k
	}
	d5 = d4 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if d6 != 0 {
		a3 = d6
		d4 = d5
		goto ck
	}
	d7 = a3
	ad = d5
	goto bU
bV:
	B = -2
	goto b
bW:
	eg = ad
	bY = o
	goto bY
b0:
	et = u
	b0 = n
	goto b2
b5:
	ey = 1
	hB = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if P == hB {
		ae = ey
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if hC == P {
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hD != 1 {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if hE != 1 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if 0 <= b4 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if 0 <= b5 {
		goto v
	}
	hF = *(*int32)(unsafe.Add(a, uint32(P)+32))
	hG = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if hF != hG {
		goto v
	}
	if b5 < b4 {
		goto s
	}
	if b5 <= b4 {
		goto v
	}
	goto k
b6:
	B = -2
	goto b
v:
	ez = P
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ez)+24))
	if b6 == 0 {
		goto k
	}
	if O != b6 {
		ez = b6
		goto cl
	}
	ae = ey
	goto h
bn:
	D = -2
	goto c
bo:
	D = -2
	goto c
bp:
	D = 0
	goto c
m:
	D = -1
	goto c
i:
	D = ai
	goto c
n:
	hY = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if hY == q {
		goto t
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if hZ == q {
		goto m
	}
	bb = 0
	eP = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if eP != 0 {
		goto cm
	}
	v = bb
	eT = p
cn:
	eU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eU != 0 {
		goto co
	}
	eY = q
	ah = bb
cp:
	if eY != eT {
		goto cq
	}
	if ah <= v {
		cj = q
		as = ah
		goto ai
	}
	eZ = (ah - v) & 7
	if eZ == 0 {
		goto cr
	}
	e0 = ah
	e1 = q
	e2 = eZ
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	e4 = e0 - e3
	e5 = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	e6 = e2 - e3
	if e6 != 0 {
		e0 = e4
		e1 = e5
		e2 = e6
		goto cs
	}
	e7 = e4
	ci = e5
ct:
	if 4294967288 < uint32(v-ah) {
		cj = ci
		as = v
		goto ai
	}
	e8 = e7
	e9 = ci
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e9)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(h6)+20))
	fb = e8 - 8
	if v < fb {
		e8 = fb
		e9 = fa
		goto cu
	}
	cj = fa
	as = v
ai:
	if v <= as {
		cl = p
		goto aj
	}
	fc = (v - as) & 7
	if fc == 0 {
		goto cv
	}
	fd = v
	fe = p
	ff = fc
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = 1
	fh = fd - fg
	fi = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	fj = ff - fg
	if fj != 0 {
		fd = fh
		fe = fi
		ff = fj
		goto cw
	}
	fk = fh
	ck = fi
cx:
	if 4294967288 < uint32(as-v) {
		cl = ck
		goto aj
	}
	fl = fk
	fm = ck
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(fm)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+20))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(id)+20))
	fo = fl - 8
	if as < fo {
		fl = fo
		fm = fn
		goto cy
	}
	cl = fn
aj:
	R = cl
	S = cj
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cm == cn {
		goto cA
	}
	if cm == 0 {
		goto cB
	}
	if cn != 0 {
		R = cn
		S = cm
		goto cz
	}
	D = -2
	goto c
Q:
	p = d
	q = c
	goto n
E:
	i = a4
	a7 = c
	af = a5
	a8 = a6
	goto L
ak:
	a4 = eE
	a5 = eF
	a6 = 0
	goto E
br:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eE = hO
	eF = 1
	goto ak
bs:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eA != 0 {
		goto cC
	}
	eC = c
cD:
	b9 = *(*int32)(unsafe.Add(a, uint32(eC)+20))
	if b9 == 0 {
		goto cE
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if hM != 1 {
		goto cF
	}
	ca = b9
	eD = 2
cG:
	hN = *(*int32)(unsafe.Add(a, uint32(ca)+40))
	if hN < 0 {
		eE = ca
		eF = eD
		goto ak
	}
	a4 = c
	a5 = 0
	a6 = Q
	goto E
bq:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hI != 1 {
		i = c
		a7 = H
		af = H
		a8 = Q
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= b7 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= b8 {
		goto Q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if hJ != hK {
		goto Q
	}
	if b8 < b7 {
		goto t
	}
	if !(b8 <= b7) {
		goto m
	}
	i = c
	a7 = 0
	af = H
	a8 = Q
	goto L
cC:
	aC = eA
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hL == 1 {
		ca = aC
		eD = 3
		goto cG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if eB != 0 {
		aC = eB
		goto cH
	}
	eC = aC
	goto cD
cE:
	a4 = c
	a5 = H
	a6 = Q
	goto E
cF:
	a4 = c
	a5 = H
	a6 = Q
	goto E
R:
	hU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hU != 1 {
		p = C
		q = i
		goto n
	}
	hV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if hV != 1 {
		p = C
		q = i
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= cg {
		p = C
		q = i
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if 0 <= ch {
		p = C
		q = i
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if hW != hX {
		p = C
		q = i
		goto n
	}
	if ch < cg {
		goto t
	}
	if ch <= cg {
		p = C
		q = i
		goto n
	}
	goto m
A:
	if a8 != 0 {
		C = d
		goto R
	}
	ag = d
	ar = 0
	cd = aE
	goto ab
bt:
	if a9 == 2 {
		hP = *(*int32)(unsafe.Add(a, uint32(d)+20))
		ag = hP
		ar = 1
		cd = d
		goto ab
	}
	if a9 != 18 {
		aE = H
		goto A
	}
	goto t
bu:
	aD = eG
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hQ == 1 {
		cc = aD
		eJ = 3
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if eH != 0 {
		aD = eH
		goto cI
	}
	eI = aD
	goto bv
bx:
	if ar == af {
		goto cJ
	}
	if af < ar {
		goto cK
	}
	eM = -1
cL:
	D = eM
	goto c
cJ:
	eK = cd
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = -1
	ba = *(*int32)(unsafe.Add(a, uint32(eK)+28))
	if ba == 0 {
		ai = eL
		goto i
	}
	if ba == a7 {
		goto t
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if hT != 1 {
		eK = ba
		goto cM
	}
	ai = eL
	goto i
cK:
	eM = 1
	goto cL
ac:
	if base.B2i32(af != 3)|base.B2i32(ar < 2) != 0 {
		C = ag
		goto R
	}
	eO = ag
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(eO)+20))
	if cf == 0 {
		C = ag
		goto R
	}
	if cf != i {
		eO = cf
		goto cN
	}
	ai = -1
	goto i
cm:
	bc = eP
	eQ = bb
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == q {
		ai = 1
		goto i
	}
	eR = eQ + 1
	eS = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if eS != 0 {
		bc = eS
		eQ = eR
		goto cO
	}
	v = eR
	eT = bc
	goto cn
co:
	bd = eU
	eV = bb
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == bd {
		goto m
	}
	eW = eV + 1
	eX = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if eX != 0 {
		bd = eX
		eV = eW
		goto cP
	}
	eY = bd
	ah = eW
	goto cp
cq:
	D = -2
	goto c
cr:
	e7 = ah
	ci = q
	goto ct
cv:
	fk = v
	ck = p
	goto cx
cA:
	fp = 1
	ie = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if S == ie {
		ai = fp
		goto i
	}
	ig = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if ig == S {
		goto m
	}
	ih = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ih != 1 {
		goto w
	}
	ii = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ii != 1 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if 0 <= co {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if 0 <= cp {
		goto w
	}
	ij = *(*int32)(unsafe.Add(a, uint32(S)+32))
	ik = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if ij != ik {
		goto w
	}
	if cp < co {
		goto t
	}
	if cp <= co {
		goto w
	}
	goto m
cB:
	D = -2
	goto c
w:
	fq = S
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(fq)+24))
	if cq == 0 {
		goto m
	}
	if R != cq {
		fq = cq
		goto cQ
	}
	ai = fp
	goto i
bz:
	aI = av
	goto K
al:
	if uint32(av) < uint32(bo) {
		cO = bo
		goto N
	}
	aI = bo
	goto K
bO:
	bo = T + 1
	goto al
bB:
	F = -2
	goto d
bC:
	F = -2
	goto d
bD:
	F = 0
	goto d
o:
	F = -1
	goto d
j:
	F = am
	goto d
p:
	iC = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if iC == s {
		goto u
	}
	iD = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if iD == s {
		goto o
	}
	bl = 0
	fH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if fH != 0 {
		goto cR
	}
	w = bl
	fL = r
cS:
	fM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if fM != 0 {
		goto cT
	}
	fQ = s
	al = bl
cU:
	if fQ != fL {
		goto cV
	}
	if al <= w {
		cF = s
		au = al
		goto am
	}
	fR = (al - w) & 7
	if fR == 0 {
		goto cW
	}
	fS = al
	fT = s
	fU = fR
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 1
	fW = fS - fV
	fX = *(*int32)(unsafe.Add(a, uint32(fT)+20))
	fY = fU - fV
	if fY != 0 {
		fS = fW
		fT = fX
		fU = fY
		goto cX
	}
	fZ = fW
	cE = fX
cY:
	if 4294967288 < uint32(w-al) {
		cF = cE
		au = w
		goto am
	}
	f0 = fZ
	f1 = cE
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(f1)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	f2 = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	f3 = f0 - 8
	if w < f3 {
		f0 = f3
		f1 = f2
		goto cZ
	}
	cF = f2
	au = w
am:
	if w <= au {
		cH = r
		goto an
	}
	f4 = (w - au) & 7
	if f4 == 0 {
		goto c0
	}
	f5 = w
	f6 = r
	f7 = f4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = 1
	f9 = f5 - f8
	ga = *(*int32)(unsafe.Add(a, uint32(f6)+20))
	gb = f7 - f8
	if gb != 0 {
		f5 = f9
		f6 = ga
		f7 = gb
		goto c1
	}
	gc = f9
	cG = ga
c2:
	if 4294967288 < uint32(au-w) {
		cH = cG
		goto an
	}
	gd = gc
	ge = cG
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ge)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+20))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(iR)+20))
	gg = gd - 8
	if au < gg {
		gd = gg
		ge = gf
		goto c3
	}
	cH = gf
an:
	V = cH
	W = cF
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if cI == cJ {
		goto c5
	}
	if cI == 0 {
		goto c6
	}
	if cJ != 0 {
		V = cJ
		W = cI
		goto c4
	}
	F = -2
	goto d
S:
	r = f
	s = c
	goto p
F:
	j = be
	bh = c
	aj = bf
	bi = bg
	goto M
ao:
	be = fw
	bf = fx
	bg = 0
	goto F
bF:
	is = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fw = is
	fx = 1
	goto ao
bG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fs != 0 {
		goto c7
	}
	fu = c
c8:
	cv = *(*int32)(unsafe.Add(a, uint32(fu)+20))
	if cv == 0 {
		goto c9
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if iq != 1 {
		goto da
	}
	cw = cv
	fv = 2
db:
	ir = *(*int32)(unsafe.Add(a, uint32(cw)+40))
	if ir < 0 {
		fw = cw
		fx = fv
		goto ao
	}
	be = c
	bf = 0
	bg = U
	goto F
bE:
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if im != 1 {
		j = c
		bh = I
		aj = I
		bi = U
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= ct {
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= cu {
		goto S
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+32))
	io = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if in != io {
		goto S
	}
	if cu < ct {
		goto u
	}
	if !(cu <= ct) {
		goto o
	}
	j = c
	bh = 0
	aj = I
	bi = U
	goto M
c7:
	aF = fs
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if ip == 1 {
		cw = aF
		fv = 3
		goto db
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if ft != 0 {
		aF = ft
		goto dc
	}
	fu = aF
	goto c8
c9:
	be = c
	bf = I
	bg = U
	goto F
da:
	be = c
	bf = I
	bg = U
	goto F
T:
	iy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if iy != 1 {
		r = E
		s = j
		goto p
	}
	iz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if iz != 1 {
		r = E
		s = j
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= cC {
		r = E
		s = j
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if 0 <= cD {
		r = E
		s = j
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(j)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if iA != iB {
		r = E
		s = j
		goto p
	}
	if cD < cC {
		goto u
	}
	if cD <= cC {
		r = E
		s = j
		goto p
	}
	goto o
B:
	if bi != 0 {
		E = f
		goto T
	}
	ak = f
	at = 0
	cz = aH
	goto ad
bH:
	if bj == 2 {
		it = *(*int32)(unsafe.Add(a, uint32(f)+20))
		ak = it
		at = 1
		cz = f
		goto ad
	}
	if bj != 18 {
		aH = I
		goto B
	}
	goto u
bI:
	aG = fy
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if iu == 1 {
		cy = aG
		fB = 3
		goto bK
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if fz != 0 {
		aG = fz
		goto dd
	}
	fA = aG
	goto bJ
bL:
	if at == aj {
		goto de
	}
	if aj < at {
		goto df
	}
	fE = -1
dg:
	F = fE
	goto d
de:
	fC = cz
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = -1
	bk = *(*int32)(unsafe.Add(a, uint32(fC)+28))
	if bk == 0 {
		am = fD
		goto j
	}
	if bk == bh {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if ix != 1 {
		fC = bk
		goto dh
	}
	am = fD
	goto j
df:
	fE = 1
	goto dg
ae:
	if base.B2i32(aj != 3)|base.B2i32(at < 2) != 0 {
		E = ak
		goto T
	}
	fG = ak
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(fG)+20))
	if cB == 0 {
		E = ak
		goto T
	}
	if cB != j {
		fG = cB
		goto di
	}
	am = -1
	goto j
cR:
	bm = fH
	fI = bl
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == s {
		am = 1
		goto j
	}
	fJ = fI + 1
	fK = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if fK != 0 {
		bm = fK
		fI = fJ
		goto dj
	}
	w = fJ
	fL = bm
	goto cS
cT:
	bn = fM
	fN = bl
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == bn {
		goto o
	}
	fO = fN + 1
	fP = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if fP != 0 {
		bn = fP
		fN = fO
		goto dk
	}
	fQ = bn
	al = fO
	goto cU
cV:
	F = -2
	goto d
cW:
	fZ = al
	cE = s
	goto cY
c0:
	gc = w
	cG = r
	goto c2
c5:
	gh = 1
	iS = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if W == iS {
		am = gh
		goto j
	}
	iT = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if iT == W {
		goto o
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if iU != 1 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if iV != 1 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if 0 <= cK {
		goto x
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if 0 <= cL {
		goto x
	}
	iW = *(*int32)(unsafe.Add(a, uint32(W)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if iW != iX {
		goto x
	}
	if cL < cK {
		goto u
	}
	if cL <= cK {
		goto x
	}
	goto o
c6:
	F = -2
	goto d
x:
	gi = W
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(gi)+24))
	if cM == 0 {
		goto o
	}
	if V != cM {
		gi = cM
		goto dl
	}
	am = gh
	goto j
bN:
	gk = T - cs
	if 2 <= uint32(gk) {
		gm = T
		cN = cs
		gn = gk
		goto bP
	}
	bo = T
	goto al
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, g, A, l, e, c, B, C, h, n, o, D, E, p, F int32
	var i, j, q, G, r, s, H, t, u, v, w, x, I, d, y, J int32
	var K, L, f, N, O, P int32
	k = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	if l0 == k {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A != 0 {
		goto a
	}
	l = 27
	if uint32(l) <= uint32(l1) {
		goto d
	}
	e = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if B == 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5486(m, c+136)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 2
	h = e + 1200
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 12
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto g
	}
	p = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = F - p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = j
	q = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if q == 0 {
		r = j
		s = h
		goto c
	}
	t = q
	u = j
	v = h
	w = k
	x = i + 128
i:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	K = Fn5487(m, t, w, I, d, u, 12, v, 2, d, d, y, d, d, J-y, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 <= K {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+132))
	O = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5484(m, N, 0, O, 12, f+136)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	e = l
	goto e
c:
	H = *(*int32)(unsafe.Add(a, _consts[83]))
	t = 0
	u = r
	v = s
	w = H
	x = 12717916
	goto i
f:
	r = 0
	s = e + 1200
	goto c
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	o = Fn5022(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = o
	if o == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = E
	goto h
}
func Fn5546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, d, r, s, g, t, u, v, w, x int32
	var y, z, A, B, C, D, E, h, e, F, i int32
	var f, j int64
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	d = m.T0[q].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l1 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	if l1 == 0 {
		i = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	m.StepsLeft = b - 1
	Fn5484(m, n, 0, o, 12, l1+136)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = E * 40
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
b:
	i = c
	goto c
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 42949672960
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	g = m.T0[s].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	if g != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	m.StepsLeft = b - 1
	Fn5484(m, w, 0, x, 12, l1+136)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
	goto b
}
func Fn5551(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, H, v, k, I, w, n, x, e, o, y, p, z, q, A, B int32
	var g, h, i, C, r, l, D, f, j, s, J, t, E, u, c, F int32
	var G, K int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 9 {
		goto g
	}
	if l0 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto c
	}
	k = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 1 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if w != 0 {
		k = w
		goto h
	}
c:
	n = 0
j:
	if n != 0 {
		e = n
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		c = d
		goto a
	}
	e = x
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(o) {
		c = d
		goto a
	}
	y = int32(1) << (uint(o) % 32)
	if y&408 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if q == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if A == 0 {
		c = d
		goto a
	}
	F = q
	G = A
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	m.StepsLeft = b
	return K<<8 | G
a:
	m.StepsLeft = b
	return c
g:
	e = l0
	goto d
i:
	n = k
	goto j
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		c = d
		goto a
	}
	g = B
	h = d
	i = 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 1 < uint32(C-3) {
		f = h
		j = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if r == 0 {
		f = h
		j = i
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l == 0 {
		f = h
		j = i
		goto b
	}
	if i == 1 {
		goto n
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if D != 0 {
		goto o
	}
	f = l
	j = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s == 0 {
		goto f
	}
	switch C - 5 {
	case 0, 9:
		goto f
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if J != 17 {
		g = s
		h = f
		i = j
		goto e
	}
f:
	if g == e {
		c = f
		goto a
	}
	t = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if E != 0 {
		g = E
		h = f
		i = j
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if u == 0 {
		c = f
		goto a
	}
	if u != e {
		t = u
		goto p
	}
	c = f
	goto a
k:
	if y&6 != 0 {
		goto m
	}
	if o != 18 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p == 0 {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z == 0 {
		c = d
		goto a
	}
	F = p
	G = z
	goto l
o:
	c = D<<8 | l
	goto a
n:
	m.StepsLeft = b
	return l<<8 + h
}
func Fn5573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, i, j, f, e, q, r, s, t, c, u, v int32
	var h, w, x, y, z, A int32
	var k float64
	var g int64
	l = m.G0
	d = l - 48
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o < 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if 0 <= j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8532401
	m.StepsLeft = b - 1
	Fn5521(m, l0, 13, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, d+32)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	k = base.F64_convert_i32_u(j)
	f = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r - 1
	m.StepsLeft = b - 1
	Fn5525(m, l0, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
c:
	t = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn5525(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	m.StepsLeft = b - 1
	Fn5525(m, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)+132))
	x = *(*int32)(unsafe.Add(a, uint32(h)+128))
	m.StepsLeft = b - 1
	Fn5484(m, w, 0, x, 12, h+136)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5574(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, i, j, f, e, q, r, s, t, c, u, v int32
	var h, w, x, y, z, A int32
	var k float64
	var g int64
	l = m.G0
	d = l - 48
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o < 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if 0 <= j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8486712
	m.StepsLeft = b - 1
	Fn5521(m, l0, 14, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, d+32)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	k = base.F64_convert_i32_u(j)
	f = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r - 1
	m.StepsLeft = b - 1
	Fn5525(m, l0, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
c:
	t = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn5525(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	m.StepsLeft = b - 1
	Fn5525(m, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)+132))
	x = *(*int32)(unsafe.Add(a, uint32(h)+128))
	m.StepsLeft = b - 1
	Fn5484(m, w, 0, x, 12, h+136)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5579(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, e, A, h, B, C, i, j, k int32
	var D, l, n, o, p, f, g, E, F, q, G, r, s, H, d, I int32
	var J, K, L, N int32
	t = m.G0
	c = t - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e <= 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	switch B - 1 {
	case 0, 8:
		goto h
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = Fn5572(m, l0, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	i = 1
	j = e - i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != i {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	n = k + j<<2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	f = 8762000
	g = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if g == p {
		d = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E == 0 {
		d = f
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = 1
	if uint32(r) < uint32(G-r) {
		d = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if s == 0 {
		d = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = H
c:
	m.StepsLeft = b - 1
	I = Fn5552(m, l0, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, L, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(k+e<<2-8)))
	l = D
	goto j
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, h, d, R, q, z, A, B, S, C, D, E, T, c, U, V int32
	var W, X, Y, Z, i, aa, ab, F, ac, G, H, ad, ae, I, af, j int32
	var k, r, s, J, ag, K, e, l, n, t, u, L, ah, N, f, o int32
	var p, v, w, O, ai, P, g, aj, x, Q, ak, al int32
	_ = aa
	y = 0
	if base.B2i32(l0 == y)|base.B2i32(l1 == y) != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(R-4) < 3 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if A == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	B = Fn5112(m, A, q)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		c = B
		goto i
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if S == 1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn5112(m, D, q)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		c = E
		goto i
	}
b:
	m.StepsLeft = b - 1
	T = Fn5176(m, q)
	a = m.M
	b = m.StepsLeft
	c = T
i:
	if c == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == af {
		goto m
	}
	x = I
n:
	if int32(1)<<(uint(x)%32)&118 != 0 {
		goto o
	}
	Q = 0
p:
	if Q != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5661(m, h, l0, 1602, 8732473, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = m.G0
	i = Z - 16
	m.G0 = i
	m.StepsLeft = b - 1
	aa = Fn5175(m, d, 0, U, V, W, X, Y, i+12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.G0 = i + 16
	if F == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if G == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn5022(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = H
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5664(m, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn5664(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	m.StepsLeft = b
	return
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if k == 0 {
		goto j
	}
	if j == k {
		goto r
	}
	if j == 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	r = j
	s = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J != ag {
		goto v
	}
	K = 1
	if J != 0 {
		r = r + K
		s = s + K
		goto u
	}
	e = 1
d:
	if e != 0 {
		goto a
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = aj
	goto n
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n == 0 {
		goto k
	}
	if l == n {
		goto w
	}
	if l == 0 {
		goto x
	}
	if n == 0 {
		goto y
	}
	t = l
	u = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L != ah {
		goto A
	}
	N = 1
	if L != 0 {
		t = t + N
		u = u + N
		goto z
	}
	f = 1
f:
	if f == 0 {
		goto e
	}
	goto a
r:
	e = 1
	goto d
s:
	e = 0
	goto d
t:
	e = 0
	goto d
v:
	e = 0
	goto d
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p == 0 {
		goto e
	}
	if o == p {
		goto B
	}
	if o == 0 {
		goto C
	}
	if p == 0 {
		goto D
	}
	v = o
	w = p
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != ai {
		goto F
	}
	P = 1
	if O != 0 {
		v = v + P
		w = w + P
		goto E
	}
	g = 1
g:
	if g != 0 {
		goto a
	}
	goto e
w:
	f = 1
	goto f
x:
	f = 0
	goto f
y:
	f = 0
	goto f
A:
	f = 0
	goto f
B:
	g = 1
	goto g
C:
	g = 0
	goto g
D:
	g = 0
	goto g
F:
	g = 0
	goto g
o:
	Q = base.B2i32(uint32(x) <= 6)
	goto p
}
func Fn5675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, t, e, aI, d, aJ, W, u, v, X, aK, Y, f, Z, w, x int32
	var aa, aL, ab, g, ac, y, z, ad, aM, ae, h, af, A, B, ag, aN int32
	var ah, i, ai, C, D, aj, aO, ak, j, al, E, F, am, aP, an, k int32
	var ao, G, H, ap, aQ, aq, l, ar, I, J, as, aR, at, n, au, K int32
	var L, av, aS, aw, o, ax, N, O, ay, aT, az, p, aA, P, Q, aB int32
	var aU, aC, q, aD, R, S, aE, aV, aF, r, c, aW, aX, aY, aG, aZ int32
	var a0, a1, T, a2, a3, a4, U, a5, aH, s, a6 int32
	V = 0
	t = -1
	if base.B2i32(l1 == V)|base.B2i32(l4 == V) != 0 {
		s = t
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn5988(m, l1, 8611803)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if e == 0 {
		s = t
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn5805(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if d == 0 {
		s = t
		goto c
	}
	W = 8534456
	if l2 == W {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	u = l2
	v = W
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if X != aK {
		goto t
	}
	Y = 1
	if X != 0 {
		u = u + Y
		v = v + Y
		goto s
	}
	f = 1
d:
	if f != 0 {
		c = 1000
		goto a
	}
	Z = 8534430
	if l2 == Z {
		goto u
	}
	if l2 == 0 {
		goto v
	}
	w = l2
	x = Z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aa != aL {
		goto x
	}
	ab = 1
	if aa != 0 {
		w = w + ab
		x = x + ab
		goto w
	}
	g = 1
e:
	if g != 0 {
		c = 1001
		goto a
	}
	ac = 8534443
	if l2 == ac {
		goto y
	}
	if l2 == 0 {
		goto z
	}
	y = l2
	z = ac
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ad != aM {
		goto B
	}
	ae = 1
	if ad != 0 {
		y = y + ae
		z = z + ae
		goto A
	}
	h = 1
f:
	if h != 0 {
		c = 1002
		goto a
	}
	af = 8534417
	if l2 == af {
		goto C
	}
	if l2 == 0 {
		goto D
	}
	A = l2
	B = af
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ag != aN {
		goto F
	}
	ah = 1
	if ag != 0 {
		A = A + ah
		B = B + ah
		goto E
	}
	i = 1
g:
	if i != 0 {
		c = 1003
		goto a
	}
	ai = 8434181
	if l2 == ai {
		goto G
	}
	if l2 == 0 {
		goto H
	}
	C = l2
	D = ai
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aj != aO {
		goto J
	}
	ak = 1
	if aj != 0 {
		C = C + ak
		D = D + ak
		goto I
	}
	j = 1
h:
	if j != 0 {
		c = 1004
		goto a
	}
	al = 8434166
	if l2 == al {
		goto K
	}
	if l2 == 0 {
		goto L
	}
	E = l2
	F = al
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if am != aP {
		goto N
	}
	an = 1
	if am != 0 {
		E = E + an
		F = F + an
		goto M
	}
	k = 1
i:
	if k != 0 {
		c = 1005
		goto a
	}
	ao = 8484131
	if l2 == ao {
		goto O
	}
	if l2 == 0 {
		goto P
	}
	G = l2
	H = ao
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ap != aQ {
		goto R
	}
	aq = 1
	if ap != 0 {
		G = G + aq
		H = H + aq
		goto Q
	}
	l = 1
j:
	if l != 0 {
		c = 1006
		goto a
	}
	ar = 8491209
	if l2 == ar {
		goto S
	}
	if l2 == 0 {
		goto T
	}
	I = l2
	J = ar
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if as != aR {
		goto V
	}
	at = 1
	if as != 0 {
		I = I + at
		J = J + at
		goto U
	}
	n = 1
k:
	if n != 0 {
		c = 1007
		goto a
	}
	au = 8569360
	if l2 == au {
		goto W
	}
	if l2 == 0 {
		goto X
	}
	K = l2
	L = au
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if av != aS {
		goto Z
	}
	aw = 1
	if av != 0 {
		K = K + aw
		L = L + aw
		goto Y
	}
	o = 1
l:
	if o != 0 {
		c = 1008
		goto a
	}
	ax = 8518735
	if l2 == ax {
		goto aa
	}
	if l2 == 0 {
		goto ab
	}
	N = l2
	O = ax
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ay != aT {
		goto ad
	}
	az = 1
	if ay != 0 {
		N = N + az
		O = O + az
		goto ac
	}
	p = 1
m:
	if p != 0 {
		c = 1009
		goto a
	}
	aA = 8518742
	if l2 == aA {
		goto ae
	}
	if l2 == 0 {
		goto af
	}
	P = l2
	Q = aA
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if aB != aU {
		goto ah
	}
	aC = 1
	if aB != 0 {
		P = P + aC
		Q = Q + aC
		goto ag
	}
	q = 1
n:
	if q != 0 {
		c = 1010
		goto a
	}
	aD = 8518780
	if l2 == aD {
		goto ai
	}
	if l2 == 0 {
		goto aj
	}
	R = l2
	S = aD
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aE != aV {
		goto al
	}
	aF = 1
	if aE != 0 {
		R = R + aF
		S = S + aF
		goto ak
	}
	r = 1
o:
	if r == 0 {
		goto am
	}
	c = 1011
a:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a - 1
	aW = Fn5819(m, d, e, 0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto an
	}
	if l5 != 0 {
		goto ao
	}
	if e == 0 {
		U = -1
		goto p
	}
	T = 0
	a2 = *(*int32)(unsafe.Add(b, uint32(e)+88))
	m.StepsLeft = a - 1
	a3 = Fn6008(m, d, T, a2, l4, T, T)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	U = a3
p:
	m.StepsLeft = a - 1
	Fn5807(m, d)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if U != 0 {
		goto ap
	}
	aH = 0
aq:
	s = aH
c:
	m.StepsLeft = a
	return s
am:
	m.StepsLeft = a - 1
	Fn5807(m, d)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
q:
	f = 1
	goto d
r:
	f = 0
	goto d
t:
	f = 0
	goto d
u:
	g = 1
	goto e
v:
	g = 0
	goto e
x:
	g = 0
	goto e
y:
	h = 1
	goto f
z:
	h = 0
	goto f
B:
	h = 0
	goto f
C:
	i = 1
	goto g
D:
	i = 0
	goto g
F:
	i = 0
	goto g
G:
	j = 1
	goto h
H:
	j = 0
	goto h
J:
	j = 0
	goto h
K:
	k = 1
	goto i
L:
	k = 0
	goto i
N:
	k = 0
	goto i
O:
	l = 1
	goto j
P:
	l = 0
	goto j
R:
	l = 0
	goto j
S:
	n = 1
	goto k
T:
	n = 0
	goto k
V:
	n = 0
	goto k
W:
	o = 1
	goto l
X:
	o = 0
	goto l
Z:
	o = 0
	goto l
aa:
	p = 1
	goto m
ab:
	p = 0
	goto m
ad:
	p = 0
	goto m
ae:
	q = 1
	goto n
af:
	q = 0
	goto n
ah:
	q = 0
	goto n
ai:
	r = 1
	goto o
aj:
	r = 0
	goto o
al:
	r = 0
	goto o
an:
	m.StepsLeft = a - 1
	Fn5807(m, d)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
ao:
	aG = 0
	aZ = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	a0 = Fn6008(m, d, aG, aZ, l4, l5, aG)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	U = a0
	goto p
ap:
	aH = -1
	goto aq
}
func Fn5685(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, y, z, g, A, h, B, i, d, j, C, k, c, l, n, D int32
	var E, o, F, p, G, H, I, q, J, K, r, L, N, s, O, t int32
	var e, u, P, Q, R, v, S, T, w, U, V, x, W, X, Y, Z int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if f != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if h != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if i != 0 {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if k != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if q != 0 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if s != 0 {
		goto s
	}
t:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if x == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if W == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5402(m, x)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
e:
	y = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5670(m, g)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn5102(m, h, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	d = i
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5670(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto u
	}
	goto l
m:
	c = k
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n != 0 {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o != 0 {
		goto y
	}
z:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if p != 0 {
		goto A
	}
B:
	H = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto v
	}
	goto n
w:
	D = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = a - 1
	Fn5402(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = a - 1
	Fn5668(m, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto B
o:
	J = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
q:
	L = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto r
s:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if 0 < O {
		goto C
	}
	w = s
D:
	U = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto t
C:
	t = 0
	e = t
	u = t
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	Q = *(*int32)(unsafe.Add(b, uint32(P+e)))
	m.StepsLeft = a - 1
	Fn5671(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = u + 1
	S = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if v < S {
		e = e + 4
		u = v
		goto E
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	w = T
	goto D
}
func Fn5728(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var l, e, n, x, o, p, c, q, r, g, s, y, d, f, h, i int32
	var j, t, z, u, v, w, k, A int32
	l = 0
	if l0 == l {
		goto a
	}
	e = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l0 + e
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	o = x - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto e
	}
	if e == 0 {
		goto f
	}
	d = l0
	f = n
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch h {
	case 0:
		k = d
		goto b
	default:
		u = h
		v = f
	case 9, 10, 13, 32:
		goto h
	}
i:
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(u)
	w = 1
	d = d + w
	f = v + w
	goto g
a:
	m.StepsLeft = a
	return
e:
	e = e + 1
	goto d
b:
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(A)
	goto a
f:
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch q {
	case 0:
		goto a
	default:
	case 9, 10, 13, 32:
		goto j
	}
	c = c + 1
	goto c
j:
	r = q
	g = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch r & 255 {
	case 0:
		k = c
		goto b
	default:
	case 9, 10, 13, 32:
		goto l
	}
	c = g
	goto c
l:
	s = g + 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	r = y
	g = s
	goto k
h:
	i = h
	j = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch i & 255 {
	case 0:
		k = d
		goto b
	default:
		u = i
		v = j
		goto i
	case 9, 10, 13, 32:
	}
	t = j + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	i = z
	j = t
	goto m
}
func Fn5808(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, z, A, e, l, B, C, n, c, o, p, D, q, E, f int32
	var r, F, G, g, s, H, I, J, K, h, t, L, N, O, P, u int32
	var i, v, Q, R, w, j, x, S, T, y, U, V, W int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	z = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	B = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto g
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if n != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if h != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if u != 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if w != 0 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if y != 0 {
		goto p
	}
c:
	V = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
h:
	c = n
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if p != 0 {
		goto r
	}
s:
	q = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if q != 0 {
		goto t
	}
u:
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	F = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	g = r
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	H = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto v
	}
d:
	J = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto q
	}
	goto i
r:
	m.StepsLeft = a - 1
	Fn5987(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn5075(m, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto u
j:
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t != 0 {
		goto w
	}
x:
	O = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
w:
	L = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto x
l:
	i = u
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	Q = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v != 0 {
		i = v
		goto y
	}
	goto m
n:
	j = w
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)))
	S = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		j = x
		goto z
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn5075(m, y)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, s, t, u, i, v, j, k, l, w, x, f, n, o int32
	var p, q, g, r, y, h, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch e - 43 {
	case 0, 2:
		goto c
	case 1:
		c = d
		goto a
	default:
	}
	if e != 90 {
		goto d
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	i = 1
	v = u&57344 | i
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(v)
	h = b + i
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	c = 0
a:
	return c
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((k-58)&255) < 246 {
		c = d
		goto a
	}
	l = j*10 + k
	if 551 < uint32(l) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if w != 58 {
		c = d
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	f = l*120 + 2176 | x&-8191
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(f)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32((n-58)&255) < 246 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32((o-58)&255) < 246 {
		c = d
		goto a
	}
	p = n*10 + o
	if 587 < uint32(p) {
		goto f
	}
	q = f + p<<1 - 1056
	if e == 45 {
		goto g
	}
	g = q
h:
	r = g&8190 | f&-8191
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(r)
	if 1680 < uint32(base.I32_extend16_s(g<<3)>>4+840) {
		c = 2
		goto a
	}
	y = r | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(y)
	h = b + 6
	goto b
d:
	if e != 0 {
		c = d
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	t = s & 57344
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	h = b
	goto b
e:
	return 2
f:
	return 2
g:
	g = 0 - q&8190
	goto h
}
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, p, q, r, i, j, e, f, s, g, F, t, u, v, w int32
	var x, d, y, z, A, k, l, n, B, G, C, o, D, E int32
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = h - 9
	if int32(1)<<(uint(p)%32)&8388627 != 0 {
		goto d
	}
	q = 0
e:
	if q != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if r != 0 {
		goto g
	}
	A = c
	k = h
h:
	l = 0
	if k == l {
		o = l
		goto a
	}
	n = A + 1
	B = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch B {
	case 0:
		o = l
		goto a
	default:
	case 9, 10, 13, 32:
		goto j
	}
	if l2 != 0 {
		goto k
	}
	C = -1
l:
	o = C
a:
	m.StepsLeft = a
	return o
m:
	if l2 != 0 {
		goto n
	}
	E = 1
o:
	m.StepsLeft = a
	return E
p:
	if l2 != 0 {
		goto q
	}
	D = 1
r:
	m.StepsLeft = a
	return D
d:
	q = base.B2i32(uint32(p) <= 23)
	goto e
f:
	c = c + 1
	goto c
g:
	i = l0
	j = c
	e = r
	f = h
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch f {
	case 0:
		goto p
	default:
	case 9, 10, 13, 32:
		goto t
	}
	w = e & 255
	if uint32(w) < uint32(f) {
		goto u
	}
	if w != f {
		goto m
	}
	d = j + 1
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if z != 0 {
		i = i + 1
		j = d
		e = z
		f = y
		goto s
	}
	A = d
	k = y
	goto h
t:
	if e&255 == 32 {
		goto v
	}
	if uint32(e&255) <= 31 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
	v = 1
y:
	m.StepsLeft = a
	return v
v:
	s = j
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = s + 1
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = F - 9
	if 23 < uint32(t) {
		d = g
		goto b
	}
	if int32(1)<<(uint(t)%32)&8388627 != 0 {
		s = g
		goto z
	}
	d = g
	goto b
w:
	if l2 != 0 {
		goto A
	}
	u = -1
B:
	m.StepsLeft = a
	return u
A:
	u = 1
	goto B
x:
	v = -1
	goto y
u:
	if l2 != 0 {
		goto C
	}
	x = -1
D:
	m.StepsLeft = a
	return x
C:
	x = 1
	goto D
j:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	n = n + 1
	B = G
	goto i
k:
	C = 1
	goto l
q:
	D = -1
	goto r
n:
	E = -1
	goto o
}
func Fn6093(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, k, w, x, h, y, z, f, c, d, g, A, B, C, e int32
	var l, n, o, p, q, r, i, D, s, E, F, G, H, t, j, I int32
	var J, K int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(b, uint32(u)+16))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if uint32((k&223-65)&255) <= 25 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6018(m, l0, 79, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	J = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	x = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	h = m.T0[x].(func(*base.Module, int32) int32)(m, 10)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	if w&8 != 0 {
		goto f
	}
	f = 50000
g:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(k)
	c = 10
	d = h
	g = 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6023(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(b, uint32(B)+16))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	l = 255
	n = 0
	if base.B2i32(base.B2i32(uint32((e-48)&l) < 10)|base.B2i32(uint32((e&-33-65)&l) < 26)|base.B2i32(uint32(e-45) < 2) == n)&base.B2i32(e != 95) == n {
		goto i
	}
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+g))) = uint8(G)
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	f = 10000000
	goto g
c:
	*(*uint8)(unsafe.Add(b, uint32(g+j))) = uint8(e)
	c = t
	d = j
	g = o
	goto h
j:
	m.StepsLeft = a - 1
	Fn6018(m, l0, 110, 8554175)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	o = g + 1
	if o < c {
		goto k
	}
	if 0 < c {
		goto l
	}
	i = 1
m:
	D = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	s = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if s != 0 {
		t = i
		j = s
		goto c
	}
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	t = c
	j = d
	goto c
l:
	if uint32(f) <= uint32(c) {
		goto j
	}
	p = 1
	q = int32(uint32(c+p) >> (uint(p) % 32))
	if f-q < c {
		goto n
	}
	r = q + c
o:
	i = r
	goto m
n:
	r = f
	goto o
}
func Fn6156(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, s, t, u, v, f, w, x, g, y, z, h, A, B, C int32
	var D, i, E, F, j, G, k, H, I, l, n, o, J, K, c, p int32
	var d, q, L, N int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch r - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	case 11:
		goto j
	case 13:
		goto k
	case 14, 15:
		goto c
	case 16:
		goto l
	case 17:
		goto m
	}
b:
	m.StepsLeft = a - 1
	Fn5395(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	goto g
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if n&1 == 0 {
		goto d
	}
	o = n & -2
	J = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, o, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if p == 0 {
		goto b
	}
	d = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q != 0 {
		d = q
		goto n
	}
	m.StepsLeft = a - 1
	Fn6152(m, p, c, d)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 0
	goto b
k:
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	if F == 0 {
		goto o
	}
e:
	m.StepsLeft = a - 1
	Fn5394(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
m:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	goto b
j:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto r
	}
s:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if g != 0 {
		goto t
	}
u:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if h != 0 {
		goto v
	}
w:
	C = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if t == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6154(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5174(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn5399(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
r:
	w = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto s
t:
	y = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto w
p:
	m.StepsLeft = a - 1
	Fn5390(m, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = 0
	goto q
o:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn5115(m, j, 3031, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn5115(m, k, 3031, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, f, k, t, u, v, w, x, e, y, z, l, A, B, n int32
	var c, g, C, D, E, j, F, G, i, H, o, p, q, r, I, J int32
	var K, d int32
	h = 0
	s = m.G0
	f = s - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = b - 1
	k = Fn5297(m, 3034, f+8, l2, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k == 0 {
		d = h
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn5298(m, k, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn5312(m, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w|u < 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	d = K
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	if e == 0 {
		d = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		d = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		d = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = h
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B)+16)) = uint8(n)
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == n {
		d = h
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(C) <= uint32(g) {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn4983(m, c, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G & -513
	d = j
	goto a
f:
	d = c
	goto a
c:
	m.StepsLeft = b - 1
	i = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(o) {
		goto g
	}
	p = o
h:
	q = p + 1
	if q != 0 {
		goto i
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		d = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J - 1
	d = i
	goto a
g:
	p = g
	goto h
i:
	r = 16
	base.MemoryCopy(m, i+r, c+r, q)
	goto j
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, o, p, q, r, f, s, b, t, g, u, v, w, x, h, y int32
	var i, z, j, A, B, k, C, D, e, l, E, F, G, H, n, I int32
	var J, K, L int32
	var N int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 118 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
		f = p
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		f = q | r<<8
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	s = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if s == 0 {
		m.StepsLeft = c
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(t)>>(uint(g)%32)) + g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w - x
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	i = 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y<<(uint(i)%32) | z
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A<<(uint(i)%32) | B
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C == 118 {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
		n = e
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = E<<8 | F
		G = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = G + 10
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = H - 11
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	m.StepsLeft = c - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, b, I)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c
	return K
}
func Fn6293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, c, l, e, f, n, o, p, q, r, s, t, u, g int32
	var v, w, x, y, z, A, h, B, C, D, E, i, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, p, r, t, v, x, z, B, D, F, H, J, L, O, Q, T
	_, _ = V, X
	m.StepsLeft = a - 1
	Fn315(m, 10602480, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 11
	m.StepsLeft = a - 1
	k = Fn6256(m, d, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn10607(m, k+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn6256(m, d, c)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
c:
	*(*int32)(unsafe.Add(b, _consts[85])) = e
	f = 1
	m.StepsLeft = a - 1
	n = Fn400(m, 8630750, 18, f, f, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn400(m, 8630735, 14, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn400(m, 8641874, 19, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn400(m, 8635470, 22, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 1
	m.StepsLeft = a - 1
	v = Fn400(m, 8614523, 19, g, g, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn400(m, 8641894, 24, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn400(m, 8641848, 25, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	B = Fn400(m, 8616951, 16, h, h, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn400(m, 8629301, 13, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	F = Fn400(m, 8629416, 19, i, i, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn400(m, 8629165, 26, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn400(m, 8629138, 26, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn400(m, 8629516, 19, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn400(m, 8629218, 26, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn400(m, 8629192, 25, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	T = Fn402(m, 8633844, 12, S, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn400(m, 8629581, 18, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn400(m, 8629562, 18, 44, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn401(m, 8616918, 16, 0, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	e = c
	goto c
}
func Fn6473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, c, g, s, h, t, e, u, v, i, w, x, j, k, l int32
	var n, y, z, o, p, A, B, C, D, f, E, F, G, H, I, q int32
	var J, K, L int32
	d = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != g {
		goto e
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch u - 4 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	i = 1
	m.StepsLeft = b - 1
	w = Fn703(m, e, c+24, c+20, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	j = 9
	k = e
	l = i
	n = 28
h:
	m.StepsLeft = b - 1
	Fn672(m, j, l, 0, n, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o - 8
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A != 0 {
		goto i
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	m.StepsLeft = b - 1
	G = Fn6474(m, c+16, c+28, f, E, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 <= q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 1, 8604362, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn6401(m, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	goto b
e:
	h = 1
	m.StepsLeft = b - 1
	Fn671(m, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = g
		k = d
		l = d
		n = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	goto b
i:
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	Fn3233(m, C+16, 8537581)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(o-12))) = q
	goto c
j:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, j, d, B, k, o, p, C, l, t, h, D, q, r, u int32
	var v, f, n, E, F, w, g, G, H, I, i, J, K, L, N, O int32
	var P, Q, e int32
	var c, x, s, y float64
	z = 0
	A = m.G0
	j = A - 16
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(z)
	d = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	default:
	case 7:
		goto l
	case 8:
		goto m
	}
c:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(Q)
g:
	e = 0
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
h:
	e = 1
	goto a
l:
	m.StepsLeft = b - 1
	Fn3261(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = P
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	d = L + 8
	goto f
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = K
	goto a
j:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto n
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto o
	}
	i = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	e = i
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if o <= 47 {
		goto p
	}
q:
	l = k + 16
	t = j + 12
	h = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = base.B2i32(D == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(l+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto b
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto b
	}
	f = r - 48
	n = q + 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == n {
		goto s
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	w = (F - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto b
	}
	f = f*10 + w
	n = n + 1
	goto r
p:
	if o != 45 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((C-58)&255) <= 245 {
		goto c
	}
	goto q
t:
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = G
	goto a
b:
	goto t
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E == 45 {
		goto u
	}
	if f < 0 {
		g = h
		goto b
	}
v:
	g = 1
	goto b
u:
	if f-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto v
n:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		goto e
	}
d:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	x = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), x)), c)
	if base.F64_lt(s, float64(0)) != 0 {
		goto w
	}
	y = s
x:
	i = base.I32_trunc_sat_f64_u(y)
	goto e
w:
	y = base.F64_add(base.F64_ceil(s), x)
	goto x
}
func Fn6638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, d, i, p, z, j, A, B, C, e, k, D, q, E, r int32
	var F, s, t, l, G, u, H, I, J, f, v, g, K, L, N, h int32
	var n, O, w, P, Q, R, o, x, S, T int32
	_, _ = Q, S
	y = m.G0
	c = y - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	d = 8762000
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(p) {
		goto e
	}
	s = i
f:
	m.StepsLeft = b - 1
	t = Fn4501(m, s, d, l4)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(v) < 2 {
		o = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v - 1
	m.StepsLeft = b - 1
	g = Fn4533(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = N + 8
	n = L << 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Q = Fn4544(m, P, d, l4, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = g
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l2 != 0 {
		goto j
	}
	x = 12
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	m.StepsLeft = b - 1
	S = Fn4552(m, o, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = l3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = p - 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn4533(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = C
	k = B * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = F
	goto f
a:
	m.StepsLeft = b
	return
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if D != 0 {
		goto n
	}
o:
	r = 24
	e = e + r
	k = k - r
	goto l
n:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	goto o
g:
	m.StepsLeft = b - 1
	l = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn4504(m, l, 8, u, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4546(m, I, d, l4, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = l
	goto b
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if O != 0 {
		goto p
	}
q:
	w = 16
	h = h + w
	n = n - w
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 12
	goto q
j:
	x = 13
	goto k
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, k, l, i, n, o, p, j, q, r, e, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, f int32
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l2 {
		f = l2
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = d - 9
	h = 0
	if base.B2i32(23 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&8388635 == h) == h {
		goto e
	}
	switch d - 61 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if d == 0 {
		goto h
	}
	if d != 47 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3457
	m.StepsLeft = b
	return c + 1
b:
	m.StepsLeft = b
	return f
e:
	c = c + 1
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3458
	f = c + 1
	goto b
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if z&16 == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	D = Fn6732(m, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3456
	m.StepsLeft = b
	return c
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if v != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, w, x, 16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return l2
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if k&16 == 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if n&1 != 0 {
		goto n
	}
	j = i
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	m.StepsLeft = b
	return c + 1
l:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = p
	goto o
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if t != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
i:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, d, A, B, C, D, E, f, F, G, H, h, I, J, g, K int32
	var L, i, N, O, P, Q, R, c int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if p == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	O = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = l2
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, Q, l1, 45)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3498
c:
	m.StepsLeft = b
	return l1 + 1
b:
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3498
	c = l1
	goto b
e:
	if e != 60 {
		goto h
	}
	m.StepsLeft = b - 1
	l = Fn6743(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = l2
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3497
	goto c
h:
	if e != 45 {
		goto g
	}
	m.StepsLeft = b - 1
	j = Fn6743(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3496
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, q, r, 15)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A == B {
		i = d
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if C&16 == 0 {
		goto i
	}
	f = d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if F&1 != 0 {
		goto k
	}
	h = f
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g != 0 {
		i = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if L != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
d:
	base.MemoryFill(m, i, int32(0), int32(48))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = N
	m.StepsLeft = b
	return l2
i:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = E
	goto j
k:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = H
	goto l
}
func Fn6835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var d, z, A, B, C, D, f, E, F, G, h, H, I, g, J, K int32
	var i, L, N, O, P, Q, c int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if o == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	N = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = l2
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, P, l1, 45)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3503
c:
	m.StepsLeft = b
	return l1 + 1
b:
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3503
	c = l1
	goto b
e:
	if e != 60 {
		goto h
	}
	m.StepsLeft = b - 1
	l = Fn6743(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3505
	goto c
h:
	if e != 45 {
		goto g
	}
	m.StepsLeft = b - 1
	j = Fn6743(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3506
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, p, q, 15)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z == A {
		i = d
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if B&16 == 0 {
		goto i
	}
	f = d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if E&1 != 0 {
		goto k
	}
	h = f
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g != 0 {
		i = g
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if K != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
d:
	base.MemoryFill(m, i, int32(0), int32(48))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L
	m.StepsLeft = b
	return l2
i:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = D
	goto j
k:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = G
	goto l
}
func Fn6961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, j, r, k, h, l, g, s, t, u, v, w, n, x, y int32
	var z, A, B, C, D, E, i, F, f, G, c, H, I, o, J, K int32
	var p, q, L int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3546
		q = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(e))) = q
		*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
		L = *(*int32)(unsafe.Add(a, uint32(d)+24))
		m.StepsLeft = b
		return L
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if l != 1 {
		goto e
	}
	if g != 0 {
		h = g
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3546
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(k)+48))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	n = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, s, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if y&4 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z|n != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	C = Fn6964(m, l0, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
g:
	f = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn2345(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 1 {
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3546
	m.StepsLeft = b
	return c
e:
	if g != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
		F = *(*int32)(unsafe.Add(a, uint32(i)))
		m.StepsLeft = b
		return F
	}
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if p != 0 {
		f = p
		goto h
	}
	goto c
	goto c
}
func Fn7136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, f, j, v, w, x, k, e, y, z, l, A, n int32
	var g, h, d, B, C, D, E, F, G, H, o, I, J, p, i, q int32
	var K, L, r, N, O int32
	_, _ = I, N
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	e = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn4514(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if l != 0 {
		goto f
	}
g:
	n = k + 48
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn7237(m, F, h, 5, 8443007)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	I = Fn4551(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = g
	goto h
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	p = k + 44
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn7238(m, i, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if L&64 != 0 {
		goto l
	}
	r = 262
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	m.StepsLeft = b - 1
	N = Fn4551(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = i + 24
	goto k
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if A == 2 {
		goto c
	}
	goto g
i:
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	E = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(E)
	o = d
	goto j
l:
	r = 6
	goto m
}
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, t, K, u, L, i, e, N, O, f, P, v, w, j, k int32
	var x, y, Q, R, z, g, A, h, B, l, C, D, S, T, U, E int32
	var F, V, W, X, d, n, Y, Z, G, H, aa, ab, ac, I, ad, ae int32
	var af, o, p, q, r, s, ag int32
	J = m.G0
	c = J - 32
	m.G0 = c
	t = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != t {
		goto i
	}
	e = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto j
	}
	if l2 != 0 {
		goto e
	}
	o = 1
	p = 0
	q = 9
	r = e
	s = 18
f:
	m.StepsLeft = b - 1
	Fn672(m, q, o, p, s, r)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		i = 0
		o = i
		p = i
		q = t
		r = 0
		s = i
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = 1
	p = af + 16
	q = 3
	r = e
	s = 0
	goto f
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = l - 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if F == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l-12)))
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != Z {
		goto m
	}
	if d == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = ac + 1
	if I == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
g:
	m.StepsLeft = b - 1
	Fn5434(m, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7586(m, n, l1, C)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
j:
	if l2 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if f == l2 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if P&1 != 0 {
		goto n
	}
	z = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == l2)
	if g == l2 {
		h = A
		goto d
	}
	if g != 0 {
		z = g
		goto o
	}
	h = A
d:
	B = h
p:
	if B != 0 {
		goto c
	}
	goto e
n:
	v = *(*int32)(unsafe.Add(a, uint32(f)+272))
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
		h = y
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+288))
	R = *(*int32)(unsafe.Add(a, uint32(Q+j)))
	if R != l2 {
		w = k
		j = j + 4
		goto r
	}
	h = y
	goto d
q:
	B = 0
	goto p
k:
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	if d != 0 {
		goto s
	}
h:
	H = 10786296
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 8, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 0 {
		H = G
		goto t
	}
	goto h
	goto h
}
func Fn7178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, e, A, o, B, r, c, C, D, E, F, j, s, G, H int32
	var t, I, u, J, K, p, v, L, d, f, w, g, k, l, x, N int32
	var O, P, Q, R, n, S, y, T, q, h, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	z = m.G0
	i = z - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if A&8 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = r - 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		goto h
	}
	if e != 0 {
		goto i
	}
	j = 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		goto k
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s)+24)))
	if H&255 == 2 {
		goto l
	}
	t = 12720360
m:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	u = I
n:
	m.StepsLeft = b - 1
	J = Fn7219(m, j, e, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	p = 0
	if c == p {
		d = p
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		d = p
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	d = L
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		goto b
	}
	w = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if g != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Q = Fn7221(m, d, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = S + 1
	if y == 0 {
		q = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = T
d:
	m.StepsLeft = b - 1
	h = Fn7208(m, q, f, j, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	X = Fn7209(m, V, f, h, g, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7215(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
g:
	o = 0
	m.StepsLeft = b - 1
	Fn672(m, 10, e, o, o, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	j = l0 + 48
	goto j
k:
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	u = G
	goto n
l:
	t = 12720408
	goto m
p:
	k = j
	l = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l {
		goto e
	}
	x = 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	if N == x {
		goto u
	}
v:
	k = k + 16
	l = l + 1
	goto t
w:
	if uint32(l) < uint32(e) {
		w = g
		goto o
	}
	goto q
e:
	goto w
u:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	P = Fn7579(m, O-16)
	a = m.M
	b = m.StepsLeft
	if P == g {
		goto e
	}
	goto v
r:
	q = 0
	goto d
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h != Z {
		goto x
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn7214(m, ab, h, f, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn5434(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, aO, c, aP, aQ, ae, af, ag, n, aR, ah, ai, g, aj, r int32
	var s, t, aS, d, u, v, ak, aT, al, h, aU, i, am, w, x, an int32
	var ao, ap, y, aq, ar, z, as, A, B, C, o, at, D, E, aV, F int32
	var G, au, av, aw, H, ax, ay, I, az, J, K, L, p, aA, N, O int32
	var aB, P, aC, Q, R, S, q, aD, T, U, aE, aF, aG, aW, aX, V int32
	var f, W, X, Y, aH, aY, aI, j, aZ, Z, aa, ab, ac, aJ, a0, aK int32
	var k, a1, a2, aL, a3, a4, l, aM, a5, aN int32
	e = 0
	if l0 == e {
		c = e
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		c = e
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	c = aO
i:
	if c == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aQ - 1 {
	case 0:
		g = c
		goto e
	case 1:
		goto u
	default:
		l = e
	}
a:
	m.StepsLeft = b
	return l
j:
	if c == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = 1
	if uint32(aN) < uint32(a5-aN) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
k:
	m.StepsLeft = b
	return 0
f:
	l = -1
	goto a
t:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
e:
	if g == 0 {
		l = e
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aj == 0 {
		l = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = s + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if aS != 0 {
		goto v
	}
	d = 0
w:
	if r == d {
		goto x
	}
	if r == 0 {
		goto y
	}
	if d == 0 {
		goto z
	}
	u = r
	v = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak != aT {
		goto B
	}
	al = 1
	if ak != 0 {
		u = u + al
		v = v + al
		goto A
	}
	h = 1
b:
	if h != 0 {
		l = e
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if i == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if am != 3 {
		goto l
	}
	w = t
	x = 8509289
	an = 3
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == ap {
		goto D
	}
	ar = ao - ap
E:
	if ar != 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if base.B2i32(z == 0)|base.B2i32(z != as) != 0 {
		D = z
		E = as
		goto m
	}
	A = i + 1
	B = 8568526
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if o == 0 {
		D = o
		E = C
		goto m
	}
	at = 1
	if o == C {
		A = A + at
		B = B + at
		goto F
	}
	D = o
	E = C
m:
	if D-E != 0 {
		goto h
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aV != 2 {
		goto n
	}
	if am != 5 {
		goto o
	}
	F = t
	G = 8443007
	au = 5
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if av == aw {
		goto H
	}
	ay = av - aw
I:
	if ay != 0 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if base.B2i32(I == 0)|base.B2i32(I != az) != 0 {
		N = I
		O = az
		goto p
	}
	J = i + 1
	K = 8680782
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if p == 0 {
		N = p
		O = L
		goto p
	}
	aA = 1
	if p == L {
		J = J + aA
		K = K + aA
		goto J
	}
	N = p
	O = L
p:
	if N-O != 0 {
		goto h
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if base.B2i32(P == 0)|base.B2i32(P != aC) != 0 {
		T = P
		U = aC
		goto q
	}
	Q = aB + 1
	R = 8443008
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if q == 0 {
		T = q
		U = S
		goto q
	}
	aD = 1
	if q == S {
		Q = Q + aD
		R = R + aD
		goto K
	}
	T = q
	U = S
q:
	if T-U != 0 {
		goto n
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE != 0 {
		goto L
	}
M:
	aG = 10786296
N:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 14, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	goto f
u:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae != 0 {
		g = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if af == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ag == 0 {
		goto r
	}
	n = ag
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aR == 1 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ah != 0 {
		n = ah
		goto O
	}
r:
	ai = 0
Q:
	g = ai
	goto e
P:
	ai = n
	goto Q
v:
	d = t
	goto w
x:
	h = 1
	goto b
y:
	h = 0
	goto b
z:
	h = 0
	goto b
B:
	h = 0
	goto b
n:
	V = g + 48
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	if f != 0 {
		goto R
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	m.StepsLeft = b - 1
	aL = Fn5389(m, g, a2, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto g
	}
	if aL != 0 {
		aM = aL
		goto j
	}
	m.StepsLeft = b - 1
	Fn6548(m, 14, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	goto f
D:
	y = 1
	aq = an - y
	if aq != 0 {
		w = w + y
		x = x + y
		an = aq
		goto C
	}
	ar = 0
	goto E
H:
	H = 1
	ax = au - H
	if ax != 0 {
		F = F + H
		G = G + H
		au = ax
		goto G
	}
	ay = 0
	goto I
L:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		aG = aF
		goto N
	}
	goto M
R:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == W {
		goto S
	}
	if d == 0 {
		goto T
	}
	if W == 0 {
		goto U
	}
	X = d
	Y = W
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aH != aY {
		goto W
	}
	aI = 1
	if aH != 0 {
		X = X + aI
		Y = Y + aI
		goto V
	}
	j = 1
c:
	if j == 0 {
		V = f
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z == aa {
		goto X
	}
	if Z == 0 {
		goto Y
	}
	if aa == 0 {
		goto Z
	}
	ab = Z
	ac = aa
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aJ != a0 {
		goto ab
	}
	aK = 1
	if aJ != 0 {
		ab = ab + aK
		ac = ac + aK
		goto aa
	}
	k = 1
d:
	if k == 0 {
		V = f
		goto s
	}
	aM = f
	goto j
S:
	j = 1
	goto c
T:
	j = 0
	goto c
U:
	j = 0
	goto c
W:
	j = 0
	goto c
X:
	k = 1
	goto d
Y:
	k = 0
	goto d
Z:
	k = 0
	goto d
ab:
	k = 0
	goto d
}
func Fn7312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, w, af, x, ag, y, d, z, A, B, C, D, ah, E, h int32
	var e, ai, F, G, q, r, H, I, aj, ak, J, i, K, j, L, s int32
	var k, f, al, N, O, t, u, P, Q, am, an, R, l, S, n, T int32
	var ao, g, U, ap, aq, ar, V, W, as, at, au, X, av, o, aw, Y int32
	var Z, aa, ab, ax, ac, v, ay, az, aA, aB, ad, p, aC int32
	ae = m.G0
	c = ae - 48
	m.G0 = c
	w = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != w {
		goto h
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto i
	}
	if z == 1 {
		goto j
	}
	A = 1
	B = 9
	C = d
	D = 19
k:
	m.StepsLeft = b - 1
	Fn672(m, B, A, 0, D, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	if h == e {
		g = E
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ai&1 != 0 {
		goto l
	}
	J = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(i == e)
	if i == e {
		j = K
		goto d
	}
	if i != 0 {
		J = i
		goto m
	}
	j = K
d:
	L = j
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 0 {
		g = s
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	if k == f {
		g = s
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if al&1 != 0 {
		goto o
	}
	R = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(l == f)
	if l == f {
		n = S
		goto e
	}
	if l != 0 {
		R = l
		goto p
	}
	n = S
e:
	T = n
q:
	if T == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	g = ao
c:
	U = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if U == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V-16)))
	if W == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	o = av
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(X == o)
	if aw == 0 {
		goto v
	}
w:
	if X == o {
		goto x
	}
	Z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	x = 1
	m.StepsLeft = b - 1
	Fn671(m, x, x)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		y = 0
		A = y
		B = w
		C = 0
		D = y
		goto k
	}
b:
	m.StepsLeft = b
	return
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aa == 10 {
		goto z
	}
	ac = d
	v = aa
A:
	switch v {
	case 0:
		ad = 8510066
		goto g
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	aB = Fn667(m, v)
	a = m.M
	b = m.StepsLeft
	p = aB
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn678(m, 1, 8499009, c+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if F == 0 {
		goto E
	}
	G = F + 1
	q = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = G - 1
	H = 0
	I = base.B2i32(r != H)
	if r == H {
		j = I
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+q)))
	if ak != e {
		G = r
		q = q + 4
		goto F
	}
	j = I
	goto d
E:
	L = 0
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if N == 0 {
		goto G
	}
	O = N + 1
	t = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = O - 1
	P = 0
	Q = base.B2i32(u != P)
	if u == P {
		n = Q
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+288))
	an = *(*int32)(unsafe.Add(a, uint32(am+t)))
	if an != f {
		O = u
		t = t + 4
		goto H
	}
	n = Q
	goto e
G:
	T = 0
	goto q
s:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(V)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if Y != 0 {
		o = Y
		goto u
	}
	goto w
x:
	Z = 3
	goto y
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	ac = ab + 8
	v = ax
	goto A
g:
	p = ad
	goto f
C:
	ad = 8535465
	goto g
B:
	p = 8542427
	goto f
D:
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	p = aA + 16
	goto f
}
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ad, c, ae, F, af, ag, w, G, H, ah, ai, aj, ak, al, I int32
	var am, J, K, L, an, ao, N, k, O, P, d, e, l, ap, Q, n int32
	var x, o, aq, R, p, y, q, ar, z, r, A, s, as, S, T, f int32
	var g, j, at, t, B, au, U, V, W, X, C, Y, D, h, i, u int32
	var Z, av, aa, ab, v, aw, ax, ay, ac, az, aA, aB int32
	E = 0
	ad = m.G0
	c = ad - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 44
	if l2 != 0 {
		goto g
	}
	F = 8428236
h:
	m.StepsLeft = b - 1
	af = Fn709(m, ae, F, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = w - 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = 0
	m.StepsLeft = b - 1
	am = Fn10729(m, al, I, I)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto j
	}
	N = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(l2 == N)|base.B2i32(k == N) != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(O) < 2 {
		goto d
	}
	P = O + k
	d = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P-2) < uint32(d) {
		goto d
	}
	e = P - 1 - d
	l = 0
	if base.B2i32(d&3 == l)|base.B2i32(e == l) == l {
		goto l
	}
	f = d
	g = e
	j = base.B2i32(e != l)
e:
	if j == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(63 == at)|base.B2i32(uint32(g) < 4) == 0 {
		goto m
	}
	Y = f
	D = g
n:
	if D == 0 {
		goto f
	}
	h = Y
	i = D
c:
	u = h
	Z = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 63 == av {
		goto p
	}
	aa = 1
	ab = Z - aa
	if ab != 0 {
		u = u + aa
		Z = ab
		goto o
	}
f:
	v = 0
q:
	if v == 0 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if aw != 62 {
		d = v + 1
		goto k
	}
	m.StepsLeft = b - 1
	Fn6547(m, 5, 8488464, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
g:
	F = 8437583
	goto h
a:
	m.StepsLeft = b
	return
i:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if J != 0 {
		goto r
	}
s:
	L = 10786296
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 5, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		L = K
		goto t
	}
	goto s
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ac = Fn5413(m, ak, ay, k)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ac == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn7586(m, ac, l1, G)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 63 {
		goto v
	}
	Q = 1
	n = e - Q
	x = 0
	o = d + Q
	if base.B2i32(o&3 == x)|base.B2i32(n == x) != 0 {
		f = o
		g = n
		j = base.B2i32(n != x)
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aq == 63 {
		h = o
		i = n
		goto c
	}
	R = 2
	p = e - R
	y = 0
	q = d + R
	if base.B2i32(q&3 == y)|base.B2i32(p == y) != 0 {
		f = q
		g = p
		j = base.B2i32(p != y)
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ar == 63 {
		h = q
		i = p
		goto c
	}
	z = 3
	r = e - z
	A = 0
	s = d + z
	if base.B2i32(s&z == A)|base.B2i32(r == A) != 0 {
		f = s
		g = r
		j = base.B2i32(r != A)
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if as == 63 {
		h = s
		i = r
		goto c
	}
	S = 4
	T = e - S
	f = d + S
	g = T
	j = base.B2i32(T != 0)
	goto e
v:
	h = d
	i = e
	goto c
m:
	t = f
	B = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	U = au ^ 1061109567
	V = -2139062144
	if (16843008-U|U)&V != V {
		h = t
		i = B
		goto c
	}
	W = 4
	X = t + W
	C = B - W
	if 3 < uint32(C) {
		t = X
		B = C
		goto w
	}
	Y = X
	D = C
	goto n
p:
	v = u
	goto q
u:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7373(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, F, c, r, G, s, H, d, I, t, u, J, v, e, w, K int32
	var L, i, j, k, l, N, n, f, x, y, O, P, Q, o, g, z int32
	var R, A, B, C, S, T, U, D, V, W, p, X, E, Y, Z, aa int32
	var ab, ac, q, ad, ae int32
	h = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	r = 1
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != r {
		goto f
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I != 6 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	if v != 0 {
		e = v
		goto e
	}
	n = 0
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = f - 16
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(b, uint32(y)))
	g = n + 16
	z = 0
	m.StepsLeft = a - 1
	R = Fn10729(m, g, z, z)
	b = m.M
	a = m.StepsLeft
	if R != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if U != 13 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(f-12)))
	if D == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(D)+24)))
	if V != 2 {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	p = Fn4728(m, g, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if p != 0 {
		goto k
	}
	E = g
l:
	m.StepsLeft = a - 1
	Y = Fn5411(m, o, E)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Y
m:
	if q == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn7586(m, q, l1, x)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn672(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
f:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = r
		j = h
		k = h
		l = h
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	w = 16
	K = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	L = Fn10596(m, e+w)
	b = m.M
	a = m.StepsLeft
	if K == L {
		n = e
		goto h
	}
	i = 9
	j = d
	k = 1
	l = w
	goto d
g:
	t = 1
	m.StepsLeft = a - 1
	u = Fn689(m, d, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 0 {
		e = u
		goto e
	}
	i = 9
	j = d
	k = t
	l = 16
	goto d
i:
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	P = *(*int32)(unsafe.Add(b, uint32(O)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	A = *(*int32)(unsafe.Add(b, uint32(f-12)))
	if A != 0 {
		goto o
	}
p:
	C = 10786296
q:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(C)+9)))
	m.StepsLeft = a - 1
	Fn6548(m, 5, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	if B != 0 {
		C = B
		goto q
	}
	goto p
c:
	m.StepsLeft = a - 1
	ab = Fn5411(m, o, g)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = ab
	goto m
k:
	E = p
	goto l
n:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, U, V, n, W, z, j, X, Y, Z, aa, ab, o, f, ac int32
	var A, B, ad, ae, C, af, ag, ah, ai, p, g, aj, D, E, ak, al int32
	var k, am, F, an, ao, ap, e, G, H, I, h, d, J, K, L, q int32
	var r, s, t, u, N, O, aq, P, v, w, l, x, ar, y, as, Q int32
	var R, S, T, at int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	i = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U != 1 {
		j = 10
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	n = Fn6929(m, V, l4, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = n
	z = 0
	if n == z {
		j = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4
	j = n
b:
	if j == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return base.B2i32(j == 0)
a:
	m.StepsLeft = b
	return 0
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto i
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	f = aa
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ac) <= uint32(f) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto l
	}
m:
	f = f + 1
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at + l5
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y == 0 {
		goto d
	}
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l7)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	g = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aj) <= uint32(g) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 0 {
		goto p
	}
q:
	g = g + 1
	goto o
c:
	goto n
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = A + ae*f
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, ad, C, Z-l4+af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(l7))) = g
	e = c + 20
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = G + l5 - G
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(H) < uint32(I) {
		goto s
	}
	h = I
t:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 0 {
		goto u
	}
	if uint32(h) < uint32(d) {
		goto v
	}
	v = h
w:
	w = J
	l = d
	x = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == v {
		R = w
		S = v
		T = x
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = int32(*(*int8)(unsafe.Add(a, uint32(ar+l))))
	as = base.B2i32(y&255 == 10)
	if y&255 == 10 {
		goto y
	}
	Q = x + base.B2i32(-65 < y)
z:
	w = w + as
	l = l + 1
	x = Q
	goto x
e:
	goto r
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = D + al*g
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = 1
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32))(m, ak, k, am+F, an+F, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
s:
	h = H
	goto t
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	goto d
u:
	if uint32(h) < uint32(d) {
		goto A
	}
	q = h
B:
	r = L + d<<2
	s = J
	t = q - d
	u = K
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		R = s
		S = q
		T = u
		goto f
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = base.B2i32(O == 10)
	if O == 10 {
		goto D
	}
	P = u + N
E:
	r = r + 4
	s = s + aq
	t = t - 1
	u = P
	goto C
A:
	q = d
	goto B
D:
	P = N
	goto E
v:
	v = d
	goto w
y:
	Q = 1
	goto z
}
func Fn7549(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, K, n, p, q, L, N, O, P, Q, d, r, e int32
	var s, t, f, h, u, v, k, R, w, x, S, y, T, i, o, z int32
	var A, B, j, l, C, D, U, E, V, W, X, F, G, Y, Z, aa int32
	var g, ab, ac, ad, ae, af, ag, ah, ai int32
	_ = ag
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	J = Fn709(m, I, 8513353, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P < 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if r != 0 {
		goto i
	}
	e = 8762000
j:
	s = 0
	if e == s {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		goto l
	}
	f = e
	h = t
	u = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = f + 1
	if 0 <= base.I32_extend8_s(h) {
		i = v
		goto d
	}
	k = -1
	R = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < R {
		j = k
		goto c
	}
	w = f + 2
	x = 224
	if h&x != x {
		i = w
		goto d
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if -65 < S {
		j = k
		goto c
	}
	y = 240
	if h&y == y {
		goto n
	}
	i = f + 3
d:
	o = u + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		f = i
		h = z
		u = o
		goto m
	}
	A = 0
	if A < o {
		goto o
	}
	B = A
p:
	j = B
c:
	l = j
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l < C {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn5040(m, e, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	G = Fn5041(m, e, F, l-F)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5458(m, d, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = W
	aa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn5404(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn7586(m, g, l1, p)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(n)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	e = r
	goto j
k:
	l = -1
	goto e
l:
	l = 0
	goto e
n:
	if h&248 != 240 {
		j = k
		goto c
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < T {
		j = k
		goto c
	}
	i = f + 4
	goto d
o:
	B = o
	goto p
q:
	D = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if D == 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if U != 2 {
		goto f
	}
	E = 1
	m.StepsLeft = b - 1
	Fn6548(m, E, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	m.StepsLeft = b - 1
	ag = Fn5427(m, d, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	goto t
}
func Fn7630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Q, R, w, S, T, j, x, U, y, V, e, f, c, W, X int32
	var Y, Z, aa, z, ab, A, i, B, C, k, D, E, ac, F, ad, ae int32
	var af, l, G, n, o, p, H, ag, I, g, q, ah, r, s, t, J int32
	var ai, K, h, L, aj, N, u, O, v, P, ak int32
	d = 0
	if l1 == d {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if Q == 42 {
		goto m
	}
	w = d
n:
	if l2 != 0 {
		goto o
	}
	j = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		e = j
		f = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if y == 0 {
		e = j
		f = d
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	e = j
	f = base.B2i32(V == 2)
a:
	c = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 < W {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != 1 {
		goto h
	}
	if w != 0 {
		goto i
	}
	if f != 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == l3 {
		goto q
	}
	if n == 0 {
		goto r
	}
	if l3 == 0 {
		goto s
	}
	o = n
	p = l3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != ag {
		goto u
	}
	I = 1
	if H != 0 {
		o = o + I
		p = p + I
		goto t
	}
	g = 1
b:
	if g == 0 {
		goto c
	}
i:
	if e != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ah == 0 {
		goto v
	}
	if q == 0 {
		goto c
	}
w:
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == l2 {
		goto x
	}
	if r == 0 {
		goto y
	}
	if l2 == 0 {
		goto z
	}
	s = r
	t = l2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J != ai {
		goto B
	}
	K = 1
	if J != 0 {
		s = s + K
		t = t + K
		goto A
	}
	h = 1
d:
	if h == 0 {
		goto c
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 == L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = L + 1
c:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj != 1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		c = N
		goto f
	}
h:
	u = c
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if O != 0 {
		c = O
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if v == l0 {
		goto g
	}
	if v != 0 {
		u = v
		goto D
	}
	P = 0
	m.StepsLeft = b - 1
	Fn4470(m, P, 8686027, P)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto E
	}
g:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return 0
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	w = base.B2i32(R == 0)
	goto n
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if S != 42 {
		e = d
		f = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	e = base.B2i32(T == 0)
	f = d
	goto a
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z == 13 {
		goto F
	}
G:
	i = l3
H:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if k == 0 {
		goto k
	}
	D = 0
	m.StepsLeft = b - 1
	E = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn10598(m, i, k, E)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		l = D
		goto e
	}
	F = i + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ad != 58 {
		l = D
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn5025(m, F+1, B)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(ae != 0)
I:
	if G != 0 {
		goto i
	}
	goto c
F:
	aa = *(*int32)(unsafe.Add(a, _consts[93]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if z == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ab = Fn6525(m, z, aa)
	a = m.M
	b = m.StepsLeft
	A = ab
K:
	if A != 0 {
		i = l4 + 16
		goto H
	}
	goto G
J:
	A = 0
	goto K
e:
	G = l
	goto I
k:
	m.StepsLeft = b - 1
	af = Fn5025(m, B, i)
	a = m.M
	b = m.StepsLeft
	l = base.B2i32(af != 0)
	goto e
q:
	g = 1
	goto b
r:
	g = 0
	goto b
s:
	g = 0
	goto b
u:
	g = 0
	goto b
v:
	if q != 0 {
		goto w
	}
	goto j
x:
	h = 1
	goto d
y:
	h = 0
	goto d
z:
	h = 0
	goto d
B:
	h = 0
	goto d
C:
	m.StepsLeft = b
	return c
E:
	m.StepsLeft = b
	return 0
}
func Fn7712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, q, r, s, t, u, c, v, l, w, h, n, g, e, x int32
	var y, z, A, B, i, j, C, D, E, F, G, k, f, H int32
	var o int64
	d = 0
	m.StepsLeft = a - 1
	p = Fn7704(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn7704(m, 4, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn7704(m, 4, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4990(m, 7300)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(7300))
	m.StepsLeft = a - 1
	l = Fn4990(m, l1<<2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[94]))) = l
	if l == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[95]))) = o
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[96]))) = h
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[97]))) = o
	if h < l1 {
		goto d
	}
	n = h
e:
	g = d
	e = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != n {
		goto g
	}
	k = 1
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[98]))) = k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[99]))) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[100]))) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[101]))) = 412316860512
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[102]))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[103]))) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[104]))) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[105]))) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[106]))) = l1 - k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[107]))) = l0 - k
	f = c
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	n = l1
	goto e
g:
	m.StepsLeft = a - 1
	x = Fn4991(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(b, uint32(z+e))) = x
	A = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[94])))
	B = *(*int32)(unsafe.Add(b, uint32(A+e)))
	if B != 0 {
		goto h
	}
	i = e - 4
	j = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < j {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[94])))
	m.StepsLeft = a - 1
	Fn4930(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	g = g + 1
	e = e + 4
	goto f
j:
	C = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[94])))
	D = *(*int32)(unsafe.Add(b, uint32(C+i)))
	m.StepsLeft = a - 1
	Fn4930(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = i - 4
	j = j - 1
	goto i
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var p, z, f, q, r, s, t, b, c, e, g, h, A, B, C, u int32
	var D, v, E, w, F, x, n, o, i, y, j, k, l int32
	p = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if z != p {
		m.StepsLeft = d
		return l2<<8 + l1<<16 + l3 + l4<<24
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 0
	if q < f {
		goto b
	}
	r = q
c:
	s = -1
	t = l0 + 6200
	b = t
	c = p
	e = s
	g = s
	h = 260100
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c != r {
		goto e
	}
	if e == -1 {
		goto f
	}
	o = e
g:
	i = o << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+i))) = l2
	*(*int32)(unsafe.Add(a, uint32(i+(l0+16)))) = l1
	*(*int32)(unsafe.Add(a, uint32(i+(l0+2064)))) = l3
	*(*int32)(unsafe.Add(a, uint32(i+t))) = l4
	*(*int32)(unsafe.Add(a, uint32(i+(l0+3088)))) = 0
	y = o
h:
	m.StepsLeft = d
	return y
b:
	r = f
	goto c
a:
	b = b + 4
	c = c + 1
	e = j
	g = k
	h = l
	goto d
e:
	A = *(*int32)(unsafe.Add(a, uint32(b-3112)))
	if A != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if c == B {
		j = e
		k = g
		l = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b-5160)))
	u = C - l2
	D = *(*int32)(unsafe.Add(a, uint32(b-6184)))
	v = D - l1
	E = *(*int32)(unsafe.Add(a, uint32(b-4136)))
	w = E - l3
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	x = F - l4
	n = u*u + v*v + w*w + x*x
	if h <= n {
		j = e
		k = g
		l = h
		goto a
	}
	if n != 0 {
		j = e
		k = c
		l = n
		goto a
	}
	m.StepsLeft = d
	return c
i:
	j = c
	k = g
	l = h
	goto a
f:
	if f == 256 {
		y = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	o = f
	goto g
}
func Fn7851(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, s, t, u, h, v, w, i, d, c, e, x, y, j, z int32
	var A, f, B, C, k, D, E, l, F, n, o, G, H, p, I, J int32
	var K int32
	var q int64
	_ = J
	r = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	g = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if uint32(g) < uint32(s) {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if t != 0 {
		goto d
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if E&8 != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = b - 1
	Fn7850(m, l0, l, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if n&8 != 0 {
		goto b
	}
	o = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = n | o
	G = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = G | o
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if H != 1229209940 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = q
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+228)) = q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	m.StepsLeft = b - 1
	J = Fn7840(m, l0, I, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	h = u + 1
	if h != 0 {
		goto f
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	i = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = i + 1
	c = d & 255
	if 6 < uint32(c) {
		goto i
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	j = e + x + (y ^ -1)
	z = base.I32_div_u_s(j, e)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if A&2 == 0 {
		goto j
	}
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+437)) = uint8(d)
	m.StepsLeft = b
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	base.MemoryFill(m, v, int32(0), h)
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+437)) = uint8(d)
	goto e
j:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))))
	k = f + B + (C ^ -1)
	D = base.I32_div_u_s(k, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = D
	if base.B2i32(uint32(k) < uint32(f))|base.B2i32(uint32(j) < uint32(e)) != 0 {
		i = d
		goto h
	}
	goto k
c:
	m.StepsLeft = b
	return
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, r, s, d, t, c, u, h, i, v, j, w, x, k, y int32
	var z, l, n, o, A, f, B, g, C, D, E, F, G, p, H, I int32
	var J int32
	_ = H
	q = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(q) < uint32(l2) {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	d = Fn7782(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if l2 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = d
	c = d
i:
	m.StepsLeft = a - 1
	Fn7833(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	i = 768
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if v&32 != 0 {
		goto j
	}
	j = base.B2i32(h&2048 == 0)
k:
	if j == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	x = Fn2088(m, w, c, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = x
d:
	k = 0
	m.StepsLeft = a - 1
	y = Fn7840(m, l0, k, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = 16711935
	o = base.I32_rotr(l&n, int32(8)) | base.I32_rotr(l, int32(24))&n
	if base.B2i32(o == 1229531648)|base.B2i32(o == 1296891946) == 0 {
		goto m
	}
	f = 0
	if base.B2i32(c == f)|(base.B2i32(l0 == f)|base.B2i32(l1 == f)) != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	if B&16384 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn7784(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn7890(m, l0, l1, 32768, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+168)) = g
	*(*int32)(unsafe.Add(b, uint32(l1)+164)) = l2
	F = *(*int32)(unsafe.Add(b, uint32(l1)+200))
	*(*int32)(unsafe.Add(b, uint32(l1)+200)) = F | 32768
	G = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = G | 65536
b:
	p = 3
q:
	m.StepsLeft = a
	return p
c:
	m.StepsLeft = a - 1
	H = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8393314)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(l2) <= uint32(r) {
		c = e
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn7779(m, l0, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return 0
g:
	base.MemoryFill(m, d, int32(0), l2)
	goto h
j:
	j = base.B2i32(h&i != i)
	goto k
l:
	p = 0
	goto q
m:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8575918)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8609773)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
o:
	base.MemoryCopy(m, g, c, l2)
	goto p
}
func Fn7872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, c, y, z, A, h, l, B, C, D, i, E, n, o, F int32
	var p, G, H, q, I, J, r, j, K, s, t, L, d, N, O, P int32
	var Q, R, u, v, w, k, e, S, T, U, f int32
	_ = B
	g = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if y != 3 {
		goto e
	}
	h = 8
	l = 3
f:
	if l != l2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h * 16843009
	i = c + 12
	m.StepsLeft = b - 1
	Fn7833(m, l0, i, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if F&32 != 0 {
		goto h
	}
	p = base.B2i32(n&2048 == 0)
i:
	if p == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	H = Fn2088(m, G, i, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = H
c:
	q = 0
	m.StepsLeft = b - 1
	I = Fn7840(m, l0, q, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		f = g
		goto b
	}
	if l2 == 0 {
		goto d
	}
	r = l2
	j = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((K-1)&255) < uint32(h) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8575918)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+443)))
	h = z
	l = A
	goto f
g:
	m.StepsLeft = b - 1
	B = Fn7840(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8518731)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = g
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	p = base.B2i32(n&o != o)
	goto i
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if N&2 != 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+571)) = uint8(d)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	u = R
	v = d
	w = d
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+570)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0)+569)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+568)) = uint8(d)
	k = l0 + 568
	e = 0
	if base.B2i32(k == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) == e {
		goto n
	}
o:
	f = 3
	goto b
k:
	s = 1
	t = r - s
	if t != 0 {
		r = t
		j = j + s
		goto j
	}
	goto d
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	u = O
	v = P
	w = Q
	goto m
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+112)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U | 2
	goto o
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, g, E, F, s, h, G, H, t, i, j, I, J, u int32
	var K, v, w, x, y, z, L, k, d, l, A, c, n, o, p, B int32
	var N, O, C, D, e int32
	if l3 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	q = f + l2
	r = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if q < r {
		k = f
		d = q
		goto b
	}
	g = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if E != 0 {
		e = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	s = l1 + F
	h = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s-h))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(H)
	t = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = f - r + t
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = h
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 25 < i {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn7985(m, l0, l1+i, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	if 0 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+288)) = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	z = y + l2
	L = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if L < z {
		e = g
		goto a
	}
	k = y
	d = z
b:
	if 2240 < d {
		D = -1
		goto c
	}
	l = 0
	if l < l2 {
		goto h
	}
	A = l
i:
	n = 0
	p = l
	c = n
	o = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == c {
		D = o
		goto c
	}
	B = c + k
	N = base.I32_div_s(B, int32(8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	C = 1
	n = c + C
	p = int32(int64(o) | int64(int32(uint32(O)>>(uint(B&7)%32))&C<<(uint(c)%32)))
	c = n
	o = p
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = 8589934592
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	u = J + j
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = u
	K = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	v = K + j<<3
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	x = w + l2
	if v < x {
		i = u
		goto e
	}
	k = w
	d = x
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = d
	e = D
	goto a
h:
	A = l2
	goto i
}
func Fn8029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, e, v, d, f, w, x, h, i, y, j, z, A, k int32
	var l, B, g, n, C, o, p, D, E, q, r, F, s, G int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[112])))
	if c == -1000 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113])))
	u = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[114])))
	if 0 < c {
		goto d
	}
	e = l0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = e
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = v + c
	f = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[112]))) = d
	if d < 8 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8030(m, f&255, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113])))
	h = 8
	i = int32(uint32(x) >> (uint(h) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[112])))
	d = y - h
	f = i
	goto f
a:
	m.StepsLeft = b
	return
d:
	e = int32(int64(t&u) | int64(l0<<(uint(c)%32)))
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115])))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z <= A {
		goto h
	}
	if j == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115]))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = k
	l = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(l<<(uint(k)%32)) ^ int64(l))
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118])))
	if l0 != C {
		goto a
	}
	o = d
	p = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[112]))) = -1000
	m.StepsLeft = b - 1
	Fn8031(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	if g == 12 {
		goto m
	}
	n = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(n<<(uint(g)%32)) ^ int64(n))
	goto b
h:
	if j != 0 {
		goto j
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 4096
	goto b
l:
	m.StepsLeft = b - 1
	Fn8030(m, p&255, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113])))
	q = 8
	r = int32(uint32(E) >> (uint(q) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = r
	F = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[112])))
	s = F - q
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[112]))) = s
	o = s
	p = r
	goto k
}
func Fn8106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, H, c, I, v, J, f, d, K, L, g, N, w, x, r, s int32
	var y, z, O, P, A, h, B, i, C, Q, t, D, R, u, S, T int32
	var E, U, V, j, k, l, n, o, W, X, p, Y, q, F, G, Z int32
	var aa int32
	e = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto h
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto i
	}
	t = d
j:
	D = 1
	if t == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = D
	k = f
	l = 0
	n = R + 16
	o = 3
a:
	m.StepsLeft = b - 1
	Fn672(m, o, j, n, l, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(X-40)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	if Y != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.B2i32(q < F)|base.B2i32(G <= q) == F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn679(m, 2, 8604362, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto c
h:
	v = 2
	m.StepsLeft = b - 1
	Fn671(m, v, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		j = 0
		k = e
		l = e
		n = e
		o = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	u = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto n
	}
	E = 2
	m.StepsLeft = b - 1
	U = Fn696(m, u, c+12, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto f
	}
	j = E
	k = u
	l = 0
	n = e
	o = 9
	goto a
i:
	if d == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if g == d {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if N&1 != 0 {
		goto o
	}
	A = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == d)
	if h == d {
		i = B
		goto e
	}
	if h != 0 {
		A = h
		goto p
	}
	i = B
e:
	C = i
q:
	if C != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[119]))
	t = Q
	goto j
o:
	w = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if w == 0 {
		goto r
	}
	x = w + 1
	r = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = x - 1
	y = 0
	z = base.B2i32(s != y)
	if s == y {
		i = z
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+288))
	P = *(*int32)(unsafe.Add(a, uint32(O+r)))
	if P != d {
		x = s
		r = r + 4
		goto s
	}
	i = z
	goto e
r:
	C = 0
	goto q
k:
	j = D
	k = f
	l = 18
	n = e
	o = 9
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
m:
	if 255 < uint32(q) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	if Z != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p+q<<2)+3088)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn8235(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, j, o, p, q, g, k, l, i, n, f, c, d int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = l1 + 104
	e = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	j = h + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	q = o | int32(base.Ui32(int32(128))>>(uint(p&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	g = l1 - -64
	k = e + 1
	if 32 <= e {
		goto c
	}
	if e == 31 {
		goto a
	}
	i = k
d:
	n = 32 - i
	if n == 0 {
		goto a
	}
	base.MemoryFill(m, i+h, int32(0), n)
a:
	r = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = u
	m.StepsLeft = b - 1
	Fn8234(m, l1)
	a = m.M
	b = m.StepsLeft
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 64 {
		goto f
	}
	base.MemoryFill(m, l1, int32(0), int32(168))
	m.StepsLeft = b
	return
c:
	if 62 < uint32(e) {
		goto b
	}
	l = 63 - e
	if l == 0 {
		goto b
	}
	base.MemoryFill(m, k+h, int32(0), l)
b:
	m.StepsLeft = b - 1
	Fn8234(m, l1)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto d
f:
	c = l0 + f
	d = l1 + f
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	w = int64(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(w)
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	y = int64(uint64(x) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(y)
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(z)
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	B = int64(uint64(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(B)
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	D = int64(uint64(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(D)
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	F = int64(uint64(E) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(F)
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(G)
	f = f + 8
	goto e
}
func Fn8328(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, s, t, F, G, H, d, e, o, I, u, J, K, L, N int32
	var v, w, O, x, y, P, Q, R, h, p, i, j, k, l, n, q int32
	var S, z, T, A, B, U, f, g, r, V, C, W, X, Y, Z, D int32
	E = m.G0
	c = E - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	F = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	H = G<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(H)
	d = c + 8
	e = l1 + 32
	o = t
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto c
	}
	w = 118
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(uint32(O)>>3) & 127
	if uint32(x) < uint32(w) {
		goto d
	}
	y = 246
e:
	m.StepsLeft = b - 1
	Fn8327(m, l1, 10881600, y-x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8327(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 255
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = 65280
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = 16711680
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = -16777216
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R + (h&p | (i&j | (k&l | n&q)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S + ((k&p|n&j)<<(uint(z)%32) | int32(uint32(h&l|i&q)>>(uint(z)%32)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = 8
	B = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T + ((i&p|(k&j|n&l))<<(uint(A)%32) | int32(uint32(h)>>(uint(B)%32)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + (n<<(uint(B)%32) | int32(uint32(h&j|(i&l|k&q))>>(uint(A)%32)))
	f = l0
	g = l1
	r = 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	u = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = int32(uint32(J) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(N)
	v = 4
	d = d + v
	e = e + v
	o = o - u
	goto b
d:
	y = w
	goto e
a:
	m.StepsLeft = b
	return
g:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(V)
	C = 1
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(Z)
	D = 4
	f = f + D
	g = g + D
	r = r - C
	goto f
}
func Fn8428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, e, s, f, t int32
	var u, v, w, x, y, z, A, B, C, D, E, d int32
	g = 0
	h = l0 - 9
	if int32(1)<<(uint(h)%32)&8388627 != 0 {
		goto e
	}
	i = g
f:
	if base.B2i32(l0 == 61)|i != 0 {
		d = g
		goto a
	}
	j = l0 - 65
	if uint32(j) < 26 {
		c = j
		goto b
	}
	if uint32(l0-97) <= 25 {
		goto g
	}
	if uint32(l0-48) <= 9 {
		goto h
	}
	switch l0 - 43 {
	case 0:
		c = 62
		goto b
	default:
	case 4:
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, -1, k)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = b
	return n >> 31
a:
	m.StepsLeft = b
	return d
e:
	i = base.B2i32(uint32(h) <= 23)
	goto f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch p {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	e = -1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = s | c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>16)&255, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v < 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>8)&255, x)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z < 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f&255, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D < 0 {
		d = e
		goto a
	}
d:
	d = 0
	goto a
g:
	c = l0 - 71
	goto b
h:
	c = l0 + 4
	goto b
i:
	c = 63
	goto b
c:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r | c<<6
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q | c<<12
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c << 18
	goto d
}
func Fn8442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var i, v, f, e, a, c, j, k, g, l, n, o, h, p, q, r int32
	var s, t, u int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = i + v
	e = i
	a = l2
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = e
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(f) <= uint32(c))|base.B2i32(uint32(l2+l3<<2-8) <= uint32(a)) != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = c + 1
	if base.B2i32(j != 61)|base.B2i32(uint32(f) <= uint32(k)) != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	l = 2
	n = *(*int32)(unsafe.Add(b, uint32(g<<(uint(l)%32))+uint32(_consts[120])))
	o = 0
	h = c + l
	if base.B2i32(n < o)|base.B2i32(uint32(f) <= uint32(h)) == o {
		goto e
	}
	if base.B2i32(g != 13)|base.B2i32(uint32(f) <= uint32(h)) == 0 {
		goto f
	}
	if g == 10 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = 61
	e = h
	a = a + 8
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f - c
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = d
	return (a - l2) >> 2
d:
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	e = k
	a = a + 4
	goto a
e:
	p = c + 3
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	r = *(*int32)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[120])))
	if !(0 <= r) {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = q
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
		*(*int32)(unsafe.Add(b, uint32(a))) = 61
		e = p
		a = a + 12
		goto a
	}
	s = 4
	*(*int32)(unsafe.Add(b, uint32(a))) = r | n<<(uint(s)%32)
	e = p
	a = a + s
	goto a
f:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	u = c + 3
	if t == 10 {
		c = u
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = t
	e = u
	a = a + 4
	goto a
}
func Fn8446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, f, l, n, o, p, q, r, s, t, g, h, u, v int32
	var w, x, y, z, A, B, C, D, E, i, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, c, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch j - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if l0 == 61 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto d
	}
j:
	d = 0
c:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		goto d
	}
	c = 0
	goto b
e:
	c = 0
	goto b
h:
	if l0 != 10 {
		goto k
	}
	goto e
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0&255<<2)+uint32(_consts[120])))
	if g < 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[120])))
	i = E<<4 | g
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, i, F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		c = 0
		goto b
	}
	goto d
f:
	e = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0&255<<(uint(e)%32))+uint32(_consts[120])))
	if 0 <= k {
		goto n
	}
	switch l0 - 10 {
	case 0:
		goto e
	default:
	case 3:
		c = 3
		goto b
	}
	f = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 61, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		d = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 <= s {
		c = 0
		goto b
	}
	d = f
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	c = e
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	h = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, 61, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		d = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, y, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		i = l0
		goto m
	}
	d = h
	goto c
i:
	c = 1
	goto b
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, i, s, t, g, h, f, d, j, k, u, v, w int32
	var e, l, n, x, y, o, z, A, B, C, D, E, F, G, H int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	i = l1 << 1
	m.StepsLeft = c - 1
	s = Fn8421(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	g = l0
	h = l1
	f = i + 2
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	g = g + 4
	h = h - 1
	f = f - 2
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C
	m.StepsLeft = c - 1
	Fn8668(m, d, 4522, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	m.StepsLeft = c - 1
	G = Fn8421(m, l2, b+12, b+8, f-4)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d) <= 65535 {
		goto g
	}
	if 1114111 < uint32(d) {
		goto f
	}
	m.StepsLeft = c - 1
	v = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(d)
	l = int32(uint32(d)>>10) + 16320
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(l)
	n = 8
	x = int32(uint32(d)>>(uint(n)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(x)
	y = int32(uint32(l)>>(uint(n)%32)) | 216
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	o = e + 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = 8
	u = d<<(uint(k)%32) | int32(uint32(d&65280)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(u)
	o = j + 2
	goto h
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, i, r, s, g, h, f, d, j, t, u, e, k int32
	var l, v, w, n, x, y, z, A, B, C, D, E, F int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	i = l1 << 1
	m.StepsLeft = c - 1
	r = Fn8421(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	g = l0
	h = l1
	f = i + 2
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	g = g + 4
	h = h - 1
	f = f - 2
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
	m.StepsLeft = c - 1
	Fn8668(m, d, 4523, l2)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	m.StepsLeft = c - 1
	E = Fn8421(m, l2, b+12, b+8, f-4)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d) <= 65535 {
		goto g
	}
	if 1114111 < uint32(d) {
		goto f
	}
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
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(d)
	k = int32(uint32(d)>>10) + 16320
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	l = 8
	v = int32(uint32(d)>>(uint(l)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(v)
	w = int32(uint32(k)>>(uint(l)%32)) | 216
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(w)
	n = e + 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	goto c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(d)
	n = j + 2
	goto h
}
func Fn8667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, s, b, e, h, i, j, k, f, l, t, n, o, p, u, v int32
	var w, x, y, z, A, B, d, q, r, C, D int32
	g = 0
	s = m.G0
	b = s - 560
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if base.B2i32(l3 == 10885064)|base.B2i32(l3 == 10887504) == g {
		goto c
	}
	k = 10884968
	f = l3
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	m.StepsLeft = c - 1
	l = Fn4978(m, l1+17)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = l + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + l1
	o = l1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if o != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l6))) = B
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r - d - 16
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	if f != 11556944 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C == 4 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D | 512
b:
	m.G0 = b + 560
	m.StepsLeft = c
	return d
c:
	e = 10884968
	if l2 == 10887504 {
		goto g
	}
	h = l3
h:
	if l2 == 10885064 {
		goto i
	}
	i = h
j:
	if l2 == 10885236 {
		goto k
	}
	j = i
l:
	k = l2
	f = j
	goto d
g:
	h = e
	goto h
i:
	i = e
	goto j
k:
	j = e
	goto l
a:
	m.StepsLeft = c
	return 0
f:
	p = b + 32
	u = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+556, b+552, p, 128, b+28)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+552))
	y = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = c - 1
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, p, v, b, base.B2i32(x == 0))
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+552))
	o = A
	goto e
}
func Fn8711(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, k, l, n, A, g, o, p, q, B, r, h, i, f, C int32
	var s, t, u, v, w, D, E, x, c, d, F, y, G, H, I, j int32
	var J, K int32
	z = m.G0
	e = z - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(k) {
		goto e
	}
	if k == 0 {
		goto c
	}
	g = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		goto c
	}
	h = r
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = h + 16
	m.StepsLeft = b - 1
	C = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	if i == C {
		goto h
	}
	s = 1
i:
	t = 9
	u = 17
	v = g
	w = s
j:
	m.StepsLeft = b - 1
	Fn672(m, t, w, 0, u, v)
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
h:
	if i != 4 {
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn10598(m, f, 8436074, 4)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto d
	}
	j = 11569280
k:
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = j
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	c = Fn10596(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = d + 16
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+y))) = uint8(G)
	goto b
e:
	l = 1
	n = 0
	m.StepsLeft = b - 1
	Fn671(m, n, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		t = l
		u = n
		v = 0
		w = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
f:
	p = 1
	if o == p {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn689(m, g, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto g
	}
	s = p
	goto i
m:
	base.MemoryCopy(m, y, x, c)
	goto n
d:
	m.StepsLeft = b - 1
	I = Fn8655(m, f, i)
	a = m.M
	b = m.StepsLeft
	j = I
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn679(m, 1, 8500771, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, c, e, x, p, q, r, i, j, k, l, y, z, s, t int32
	var n, A, o, B, d, C, D, g, E, u, F, v, G, H, I, J int32
	var h int32
	w = m.G0
	f = w - 16
	m.G0 = f
	if l0 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[123]))
	h = J
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
h:
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if c == 0 {
		goto c
	}
	if l0 != c {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[125]))
	h = A
	goto b
c:
	o = l0 + 16
	m.StepsLeft = b - 1
	B = Fn10596(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn8655(m, o, B)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 5 < D {
		goto e
	}
	if d == 10885064 {
		g = 8599930
		goto d
	}
	if d == 10887504 {
		g = 8599826
		goto d
	}
	if d == 10887392 {
		g = 8597504
		goto d
	}
	if d != 10885236 {
		goto e
	}
	g = 8599734
d:
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8192, g, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto f
	}
e:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	v = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	if u&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[125])) = d
	*(*int32)(unsafe.Add(a, _consts[124])) = l0
	h = d
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != x {
		goto c
	}
	p = 16
	q = l0 + p
	r = c + p
	if q == r {
		goto o
	}
	i = q
	j = r
	k = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto q
	}
	l = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[24]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))))
	if s == t {
		i = i + l
		j = j + l
		k = k - l
		goto p
	}
	n = s - t
g:
	if n != 0 {
		goto c
	}
	goto j
o:
	n = 0
	goto g
q:
	n = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	m.StepsLeft = b - 1
	Fn679(m, l1, 8500771, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		h = 0
		goto b
	}
f:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	goto n
}
func Fn8830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, d, F, Y, r, Z, aa, G, ab, i, ac, ad, ae, af, ag, c int32
	var ah, e, H, ai, aj, s, t, ak, I, u, J, k, l, al, K, am int32
	var an, L, v, N, w, n, ao, j, ap, aq, ar, as, at, O, P, au int32
	var av, Q, aw, R, f, g, x, ax, S, o, y, ay, az, p, z, aA int32
	var aB, h, A, B, T, aC, aD, C, D, U, aE, aF, E, q, V, aG int32
	var aH, W, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	_, _, _, _ = ai, aI, aM, aQ
	X = m.G0
	d = X - 32
	m.G0 = d
	if l0 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	if F == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 0
	m.StepsLeft = b - 1
	Fn3205(m, F, l1, Y, r, 1, l2, r, r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1-28))))
	if aa != 0 {
		goto n
	}
	i = l1 - 56
	m.StepsLeft = b - 1
	ac = Fn8818(m, d+20, i, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto o
	}
	m.StepsLeft = b - 1
	c = Fn8817(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e != 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aQ = Fn4562(m, c, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
n:
	G = 0
	m.StepsLeft = b - 1
	Fn4470(m, G, 8581254, G)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	Fn4471(m, af, l2, 5)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto q
	}
	s = H
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(t+(ak|s)<<2)))
	if I == -1 {
		goto f
	}
	u = I + t
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if J == e {
		w = u
		goto g
	}
	k = u
	l = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(al != s) != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K != am {
		goto h
	}
	m.StepsLeft = b - 1
	an = Fn10583(m, l+16, e+16, K)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == -1 {
		goto f
	}
	v = L + t
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N != e {
		k = v
		l = N
		goto s
	}
	w = v
g:
	n = w
t:
	if n == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ao == 12 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aM = Fn4559(m, c, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn8819(m, d+20)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	ai = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = aj
	goto r
f:
	n = 0
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ap == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at | 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	O = l1 - 36
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == -1 {
		goto v
	}
	Q = P
w:
	aw = *(*int32)(unsafe.Add(a, _consts[126]))
	R = aw + Q*12 + 4
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(g) < uint32(f) {
		goto x
	}
	x = g
y:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = ax & 4
	if S != 0 {
		goto z
	}
	p = g
	z = g*24 + 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == x {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+z))))
	if aB != 0 {
		h = p
		goto i
	}
	p = p + 1
	z = z + 24
	goto A
v:
	m.StepsLeft = b - 1
	Fn8831(m, c, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = av
	goto w
j:
	q = i
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if V&33554432 != 0 {
		goto C
	}
	if V&16777216 != 0 {
		goto D
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	W = base.B2i32(aH == 8)
E:
	if W != 0 {
		goto F
	}
k:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
x:
	x = f
	goto y
d:
	goto j
i:
	if uint32(f) <= uint32(h) {
		goto d
	}
	if S != 0 {
		goto G
	}
	C = h
	D = h*24 + 32
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == f-1 {
		goto l
	}
	U = C + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+D))))
	if aF == 0 {
		C = U
		D = D + 24
		goto H
	}
	E = U
m:
	*(*int32)(unsafe.Add(a, uint32(R))) = E
	goto j
z:
	o = g
	y = g<<4 | 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == x {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+y))))
	if az != 0 {
		h = o
		goto i
	}
	o = o + 1
	y = y + 16
	goto I
l:
	E = f
	goto m
G:
	A = h
	B = h<<4 + 24
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == f-1 {
		goto l
	}
	T = A + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+B))))
	if aD == 0 {
		A = T
		B = B + 16
		goto J
	}
	E = T
	goto m
C:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	q = aG - 56
	goto B
D:
	W = 1
	goto E
F:
	m.StepsLeft = b - 1
	aI = Fn8832(m, i, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8956(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, d, q, h, r, s, t, e, i, u, v, w, x int32
	var y, f, z, A, j, B, g, C, D, E, F, G, H, I, J, k int32
	var K, l, L, N int32
	var O int64
	_, _ = u, G
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if q == -1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-120)))
	t = *(*int32)(unsafe.Add(a, uint32(d-104)))
	e = 0
	i = b + 80
	m.StepsLeft = c - 1
	u = Fn114(m, s, t, e, 8501437, 11, i, e, e, e)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if w != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	f = *(*int32)(unsafe.Add(a, uint32(d-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&64 != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	B = *(*int32)(unsafe.Add(a, uint32(d-24)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d-40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d-36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = c - 1
	G = Fn719(m, l1, F, 5, b, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if J == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	l = K - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn4930(m, L)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn670(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
d:
	h = 0
	m.StepsLeft = c - 1
	Fn4470(m, h, 8591515, h)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn4647(m, i)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	j = 6
	goto g
}
func Fn9072(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, i, f, j, y, z, k, A, g, l, B, h, C int32
	var D, n, E, F, G, d, H, I, o, p, q, r, s, J, K, L int32
	var N, O, t, P, e, Q, u, R int32
	_ = N
	v = m.G0
	c = v - 8208
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = i - 4152
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		g = j
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn9048(m, i-4168)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		g = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn4474(m, 8390186, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	l = g + 16
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if B != 47 {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn10448(m, l, c+4112, 4095)
	a = m.M
	b = m.StepsLeft
	d = G
f:
	if d == -1 {
		goto g
	}
	t = c + 4112
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(P)
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(R)
	goto b
e:
	h = 0
	m.StepsLeft = b - 1
	C = Fn1429(m, l, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		m.StepsLeft = b - 1
		F = Fn10448(m, c+16, c+4112, 4095)
		a = m.M
		b = m.StepsLeft
		d = F
		goto f
	}
	n = 0
	m.StepsLeft = b - 1
	Fn10345(m, n, 2, 8392282, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, _consts[127]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, _consts[128]))
	if p == 0 {
		goto j
	}
	r = p
k:
	if uint32(o) <= 76 {
		goto l
	}
	s = 0
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[129]))))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	L = Fn10499(m, J+11740984, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	N = Fn527(m, H, 0, 8458226, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	q = 29503808
	*(*int32)(unsafe.Add(a, _consts[128])) = q
	r = q
	goto k
l:
	s = o
	goto m
h:
	base.MemoryCopy(m, u, t, d)
	goto i
}
func Fn9176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, r, D, E, F, e, n, G, H, I, s, J, t, K, u int32
	var v, j, L, N, f, g, o, O, P, Q, w, R, x, S, y, z int32
	var k, T, U, h, V, W, X, Y, Z, l, aa, ab, ac, ad, ae, af int32
	var ag, d, i, p, A, ah, ai, aj, ak, al, am, B, an, ao, q, ap int32
	var aq int32
	_, _, _ = Y, ac, aj
	C = m.G0
	c = C - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	E = Fn709(m, D, 8522058, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G&4 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = t + (K|n)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == -1 {
		goto c
	}
	j = v + t
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if n == L {
		goto k
	}
l:
	u = j + 12
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if aa&1 != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d = af
	i = 0
	p = ag
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn717(m, r, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
d:
	X = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	Y = Fn506(m, X, 8609686, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O&4 != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = x + (S|o)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto e
	}
	k = z + x
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if o == T {
		goto t
	}
u:
	y = k + 12
	goto s
f:
	goto q
c:
	f = 0
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(H) <= uint32(n) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = I + 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if J != 0 {
		f = s
		goto f
	}
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if N == 0 {
		f = j
		goto f
	}
	goto l
v:
	if base.B2i32(f == 0)|base.B2i32(h == 0) != 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 7 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 7 {
		goto m
	}
	goto d
g:
	goto v
e:
	h = 0
	goto g
r:
	P = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(P) <= uint32(o) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = Q + 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if R != 0 {
		h = w
		goto g
	}
	goto e
t:
	U = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if U == 0 {
		h = k
		goto g
	}
	goto u
n:
	ab = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	ac = Fn506(m, ab, 8432875, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if A == 0 {
		goto w
	}
	if i == 0 {
		q = d
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ah != 8 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 10 {
		goto y
	}
	B = d
z:
	m.StepsLeft = b - 1
	an = Fn9149(m, r+-64, al, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto b
	}
	q = 0
h:
	d = d + (ae<<1&8 ^ 24)
	i = q
	p = p - 1
	goto o
w:
	q = i
	goto h
x:
	ai = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	aj = Fn506(m, ai, 8396241, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
y:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	B = am + 8
	goto z
}
func Fn9177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, d, s, t, j, u, v, f, w, x, k, y, z int32
	var A, B, e, g, C, h, D, E, i, F, G, l, H, n, I, o int32
	var J, K, L, N, O int32
	_ = K
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	m.StepsLeft = b - 1
	j = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	f = Fn4508(m, v+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4571(m, f, j, 303)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	z = *(*int32)(unsafe.Add(a, uint32(d-56)))
	A = *(*int32)(unsafe.Add(a, uint32(d-48)))
	B = *(*int32)(unsafe.Add(a, uint32(d-44)))
	e = A
	g = B
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	Fn8813(m, N, 8561274, 7, f, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C != 0 {
		goto f
	}
g:
	e = e + (z<<1&8 ^ 24)
	g = g - 1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	D = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn728(m, c+32, 8515586, 3, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = h + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if H != 0 {
		goto h
	}
i:
	o = c + 32
	m.StepsLeft = b - 1
	Fn728(m, o, 8530702, 3, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn4551(m, k, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	goto i
}
func Fn9221(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, x, f, g, d, y, z, A, B, j, k, l, n int32
	var o, h, c, p, i, q, C, D, E, F, G, H, r, I, J, s int32
	var K, L, N, t, O, P, Q int32
	u = m.G0
	e = u - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	m.StepsLeft = b - 1
	w = Fn709(m, v, 8513353, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= f {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	Fn682(m, z, 1, 8560551, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(g-12)))
	j = B & 2
	k = 0
	if j != 0 {
		goto g
	}
	l = 4
h:
	if j != 0 {
		goto i
	}
	n = 0
j:
	o = d + n
	h = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	if base.B2i32(c == p)|base.B2i32(f <= h) == p {
		goto l
	}
	if c != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	Fn682(m, P, 1, 8422192, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(g-24)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < y {
		goto f
	}
	goto e
g:
	l = k
	goto h
i:
	n = 4
	goto j
l:
	o = c + l
	h = h + 1
	goto k
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		goto n
	}
o:
	if i != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == c {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F == c {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H - 1
	r = g - 20
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == I {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = N - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	goto q
r:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	goto u
v:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if s == 0 {
		goto x
	}
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto w
x:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9231(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, q, r, s, t, j, k, u, l, v, w, e, x, y int32
	var n, f, z, A, B, C, D, E, o, p, F, G, g, h, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_ = V
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	m.StepsLeft = b - 1
	r = Fn709(m, q, 8461380, d+-48)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto b
	}
	j = i - 24
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < u {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	m.StepsLeft = b - 1
	x = Fn1887(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	n = d + -12
	m.StepsLeft = b - 1
	f = Fn1893(m, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	B = Fn1894(m, f, d+-32, e+A, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D != 4 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i-12))) = E
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p != 58 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + 1
	g = d + -12
	m.StepsLeft = b - 1
	h = Fn1893(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	J = Fn1894(m, h, d+-32, e+I, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1892(m, g, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn9205(m, N, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	l = d + -32
	m.StepsLeft = b - 1
	Fn9208(m, k, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1888(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = S - T
	U = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	V = Fn527(m, U, 0, 8447704, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	if p != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1888(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9258(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, y, z, p, A, i, g, f, d, c, h, B, C, D int32
	var q, E, F, r, s, G, j, k, t, u, l, H, n, o, I, J int32
	var K, L, v, N, O int32
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(e))) = e + 12
	m.StepsLeft = a - 1
	y = Fn709(m, x, 8513353, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if p < 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = i - 12
	f = i - 8
	d = i - 16
	c = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == h {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	if 0 <= B {
		goto g
	}
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	N = Fn9250(m, d, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	if c == 0 {
		goto i
	}
	if h < c {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	u = 4
	l = c << (uint(u) % 32)
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	n = H + l
	o = h<<(uint(u)%32) - l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	K = Fn4979(m, J, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = K
d:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = -1
	if c != v {
		c = v
		goto f
	}
	goto c
i:
	m.StepsLeft = a - 1
	Fn9259(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
j:
	D = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	q = Fn4995(m, D, c, 16, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(f))) = -1
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = q
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	r = 4
	s = F << (uint(r) % 32)
	G = *(*int32)(unsafe.Add(b, uint32(d)+4))
	j = c<<(uint(r)%32) - s
	k = G + s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = c
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 1
	t = 16
	j = j - t
	k = k + t
	goto m
l:
	m.StepsLeft = a - 1
	Fn4647(m, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = n + 16
	o = o - 16
	goto k
}
func Fn9262(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, j, d, B, k, o, p, C, l, t, h, D, q, r, u, v int32
	var f, n, E, F, w, g, G, H, I, i, J, K, L, N, O, P int32
	var x, Q, R, S, e int32
	var c, y, s, z float64
	A = m.G0
	j = A - 16
	m.G0 = j
	d = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 2 {
	case 0:
		e = 0
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	case 7:
		goto k
	case 8:
		goto l
	}
c:
	x = 0
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	Fn4471(m, R, d, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	e = x
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
g:
	e = 1
	goto a
k:
	m.StepsLeft = b - 1
	Fn3261(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = P
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	d = L + 8
	goto f
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = K
	goto a
i:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto m
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto n
	}
	i = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	e = i
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if o <= 47 {
		goto o
	}
p:
	l = k + 16
	t = j + 12
	h = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = base.B2i32(D == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(l+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto b
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto b
	}
	f = r - 48
	n = q + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == n {
		goto r
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	w = (F - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto b
	}
	f = f*10 + w
	n = n + 1
	goto q
o:
	if o != 45 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((C-58)&255) <= 245 {
		goto c
	}
	goto p
s:
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = G
	goto a
b:
	goto s
r:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E == 45 {
		goto t
	}
	if f < 0 {
		g = h
		goto b
	}
u:
	g = 1
	goto b
t:
	if f-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto u
m:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		goto e
	}
d:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	y = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), y)), c)
	if base.F64_lt(s, float64(0)) != 0 {
		goto v
	}
	z = s
w:
	i = base.I32_trunc_sat_f64_u(z)
	goto e
v:
	z = base.F64_add(base.F64_ceil(s), y)
	goto w
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, d, t, i, u, j, v, k, w, l, e, n, x int32
	var o, y, z, A, B, C, p, D, f, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, g, S, T, h int32
	_, _, _ = B, L, S
	q = m.G0
	c = q - 16
	m.G0 = c
	m.StepsLeft = b - 1
	r = Fn9382(m, l0, l2, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		h = -1
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	w = k << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(w)
	l = k
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e
	n = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = n
	x = l | n
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(x)
	m.StepsLeft = b - 1
	o = Fn3022(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = o
	if o == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn9370(m, l0, 0, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn9363(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		goto h
	}
	f = l0
i:
	m.StepsLeft = b - 1
	E = Fn9365(m, f, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	I = Fn3146(m, E, G, H, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		h = e
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	L = Fn3120(m, K, 3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R + g
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + g
	m.StepsLeft = b - 1
	S = Fn4445(m, l2, 4096, 8713456, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	h = -1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
d:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	l = t
	goto f
e:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	m.StepsLeft = b - 1
	z = Fn4987(m, 8555487)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	goto j
h:
	f = p
	goto i
}
func Fn9483(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, X, Y, Z, x, aa, ab, f, k, ac, y, ad, ae, af, ag int32
	var ah, z, ai, aj, A, d, B, ak, al, l, n, am, C, o, D, g int32
	var h, an, E, ao, ap, F, p, G, q, r, H, I, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, J, e, K, aA, aB, s, t, aC, L, u int32
	var N, i, j, aD, O, aE, aF, P, v, Q, w, R, S, aG, T, U int32
	var aH, aI, aJ, aK, V, aL, aM, aN, aO, aP int32
	_, _, _, _, _, _, _ = ad, ai, ak, ax, aA, aJ, aM
	W = m.G0
	c = W - 48
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	Y = Fn709(m, X, 8632701, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = x - ab
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if af != 1 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if ag&128 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	z = 0
	m.StepsLeft = b - 1
	ai = Fn527(m, ah, z, 8394456, z)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	ac = *(*int32)(unsafe.Add(a, _consts[135]))
	y = 0
	m.StepsLeft = b - 1
	ad = Fn527(m, ac, y, 8424986, y)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	A = k + 36
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto k
	}
	l = B
l:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	am = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(am|l)<<2)))
	if C == -1 {
		goto d
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == d {
		q = o
		goto e
	}
	g = o
	h = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(an != l) != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != ao {
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn10583(m, h+16, d+16, E)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		q = g
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto d
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != d {
		g = p
		h = G
		goto m
	}
	q = p
e:
	r = q
n:
	if r == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+106)))
	if I&4 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+237)))
	if ar&1 != 0 {
		goto o
	}
	T = H
	U = I
p:
	aH = U&65529 | 4
	*(*uint16)(unsafe.Add(a, uint32(T)+106)) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aJ = Fn9547(m, aI, c+44)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	aL = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	aM = Fn527(m, aL, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4930(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	ak = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = al
	goto l
d:
	r = 0
	goto n
o:
	m.StepsLeft = b - 1
	as = Fn9380(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	J = az + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == 0 {
		goto r
	}
	s = K
s:
	t = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(t+(aC|s)<<2)))
	if L == -1 {
		goto g
	}
	u = L + t
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N == e {
		w = u
		goto h
	}
	i = u
	j = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aD != s) != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O != aE {
		goto i
	}
	m.StepsLeft = b - 1
	aF = Fn10583(m, j+16, e+16, O)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		w = i
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P == -1 {
		goto g
	}
	v = P + t
	Q = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Q != e {
		i = v
		j = Q
		goto t
	}
	w = v
h:
	R = w
u:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(S)+106)))
	T = S
	U = aG
	goto p
q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	ax = Fn527(m, aw, 0, 8539552, c+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	aA = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = aB
	goto s
g:
	R = 0
	goto u
}
func Fn9484(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, t, u, v, i, w, x, g, j, y, k, z, A, e, B int32
	var C, D, l, E, F, G, n, H, I, f, J, h, K, o, p, L int32
	var N, O, P, Q, R, q, S, T, U, V, W, r, X, Y, Z, aa int32
	var ab int32
	var s, ac, ad int64
	_, _, _, _, _, _, _ = z, E, J, L, Q, V, Y
	d = m.G0
	c = d + -64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d + -8
	m.StepsLeft = b - 1
	u = Fn709(m, t, 8632701, d+-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = i - x
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	C = Fn9373(m, e+16, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	n = 16
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = m.G0
	f = I - n
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	s = 1000000000
	m.StepsLeft = b - 1
	J = Fn10427(m, 0, s, f+8)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = base.I64_div_u_s(ac, s)
	m.G0 = f + 16
	m.StepsLeft = b - 1
	h = Fn9386(m, G, e+n, H, 8608572, 2, d+-4, base.I32_wrap_i64(ad))
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != S {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn9545(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	V = Fn9547(m, U, d+-4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	X = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	Y = Fn527(m, X, 0, 8461360, d+-32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4930(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	k = 0
	m.StepsLeft = b - 1
	z = Fn527(m, y, k, 8424986, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	D = *(*int32)(unsafe.Add(a, _consts[135]))
	l = 0
	m.StepsLeft = b - 1
	E = Fn527(m, D, l, 8392789, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[135]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Q = Fn527(m, o, 0, 8583090, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	L = Fn527(m, o, 0, 8459215, d+-48)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	goto g
}
func Fn9583(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, p, q, f, r, s, d, t, u, e, v, w int32
	var g, x, y, z, A, h, B, C, i, D, E, F, G, j, H int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	n = Fn709(m, l, 8513353, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f&64 != 0 {
		goto e
	}
	d = f
f:
	if d&32 != 0 {
		goto g
	}
	e = d
h:
	if e&512 != 0 {
		goto i
	}
	g = e
j:
	switch g&7 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	}
b:
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = A & 7168
	if h != 4096 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8688511, 12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i&16 != 0 {
		goto o
	}
	j = i
p:
	if j&65664 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8394710, 8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8426977, 8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = s
	goto f
g:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8513120, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = u
	goto h
l:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8581714, 9)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8540116, 7)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8606182, 6)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn736(m, l1, 8512060, 7)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = w
	goto j
n:
	if h != 2048 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn736(m, l1, 8688524, 14)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
o:
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	E = *(*int32)(unsafe.Add(b, uint32(D)+84))
	m.StepsLeft = a - 1
	Fn734(m, l1, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = G
	goto p
}
func Fn9736(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, f, d, i, v, w, j, x, y, z int32
	var A, B, e, g, C, D, E, F, G, H, k, I, l, n, J, K int32
	var o, L, h, N, O, P, Q, R, S, T int32
	_, _ = G, J
	p = m.G0
	c = p - 32
	m.G0 = c
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	s = Fn709(m, r, 8718570, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if u == 1 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if d == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = B
	g = A * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[137]))
	if d != I {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if l != 0 {
		goto i
	}
	n = c + 8
	m.StepsLeft = b - 1
	J = Fn718(m, n, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = n
j:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	h = Fn182(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Q = Fn9737(m, h, d, O, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9629(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 119
	goto e
f:
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	w = *(*int32)(unsafe.Add(a, _consts[138]))
	if v == w {
		goto b
	}
	goto l
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C != 0 {
		goto m
	}
n:
	k = 24
	e = e + k
	g = g - k
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	G = Fn9737(m, D, d, E, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
i:
	o = f - 32
	goto j
}
func Fn9758(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, f, s, t, g, u, v, w, x, y, h, z, A int32
	var e, B, C, D, E, F, G, i, H, I, j, k, J, K, l, n int32
	var L, o, N, O, p, P, Q, R, S, T, U int32
	_, _, _ = x, F, T
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn718(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	x = 12716212
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+64))
	m.StepsLeft = b - 1
	e = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = y
	if e != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	T = Fn527(m, S, 0, 8432118, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 0 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, _consts[138]))
	if s == t {
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&1 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto h
	}
	k = 0
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if J&8 != 0 {
		goto j
	}
	l = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = 0
	m.StepsLeft = b - 1
	Fn3205(m, e, n, L, o, j, k, l, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = P | 256
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	F = Fn527(m, E, 0, 8622493, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H | 256
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
h:
	k = l0 + 48
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = K
	goto k
}
func Fn9769(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, c, p, L, N, q, O, r, P, s, Q, t, i, R, u int32
	var e, S, v, w, j, k, x, y, T, U, z, f, A, g, B, V int32
	var l, W, X, C, D, E, F, Y, Z, G, aa, H, h, d, ab, ac int32
	var I, ad, n, ae, J, af int32
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if c == o {
		goto f
	}
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != r {
		goto g
	}
	i = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 8 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if c != e {
		goto h
	}
	l = u
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p != 0 {
		goto k
	}
l:
	q = 0
	m.StepsLeft = b - 1
	Fn4470(m, q, 8425164, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	N = *(*int32)(unsafe.Add(a, _consts[138]))
	if L == N {
		goto a
	}
	goto l
b:
	m.StepsLeft = b
	return
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	G = Fn4575(m, 12716524, Z)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aa
n:
	h = H + 24
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ab != 10 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if J&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	goto a
e:
	m.StepsLeft = b - 1
	Fn672(m, E, F, C, 0, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b
	return
g:
	s = 1
	m.StepsLeft = b - 1
	Fn671(m, s, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	t = 0
	C = t
	D = o
	E = r
	F = t
	goto e
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = X + 16
	D = i
	E = 3
	F = 1
	goto e
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 != 0 {
		goto p
	}
	z = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(f == c)
	if f == c {
		g = A
		goto c
	}
	if f != 0 {
		z = f
		goto q
	}
	g = A
c:
	B = g
r:
	if B == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	l = V
	goto i
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if v == 0 {
		goto s
	}
	w = v + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		g = y
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+288))
	U = *(*int32)(unsafe.Add(a, uint32(T+j)))
	if U != c {
		w = k
		j = j + 4
		goto t
	}
	g = y
	goto c
s:
	B = 0
	goto r
m:
	H = 0
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if I&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	m.StepsLeft = b
	return
}
func Fn9810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, o, p, q, r, i, s, t, u, v, w, x, y, z, A int32
	var B, j, C, D, f, E, k, l, d, n, F, g, G, H, I, J int32
	var K, h int32
	_, _, _, _ = q, v, A, J
	e = m.G0
	c = e + -64
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i&16 != 0 {
		goto f
	}
	if i&512 != 0 {
		goto g
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 2730 {
		h = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = *(*int32)(unsafe.Add(a, _consts[139]))
	if base.B2i32(E == 1)&base.B2i32(k != f) != 0 {
		g = 0
		goto d
	}
	l = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = base.B2i32(d == 0)
	if d == 0 {
		g = n
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(d == k)|base.B2i32(F != 1) != 0 {
		l = d
		goto h
	}
	g = n
d:
	if g != 0 {
		h = j
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	J = Fn527(m, I, 0, 8622321, e+-48)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	h = -1
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return h
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	q = Fn527(m, p, 0, 8621087, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	v = Fn527(m, u, 0, 8620995, e+-16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	A = Fn527(m, z, 0, 8620689, e+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9813(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, k, B, S, T, C, U, D, V, E, W, l, e, n, c int32
	var X, o, f, Y, F, G, p, q, H, I, Z, aa, J, g, K, h int32
	var L, ab, ac, r, N, ad, s, t, u, v, w, ae, x, d, af, ag int32
	var ah, ai, O, i, aj, ak, P, al, Q, am, y, j, an, ao, ap, R int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if k == z {
		goto g
	}
	D = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != D {
		goto h
	}
	e = l0 + 48
	n = A - 12
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 8 {
		goto i
	}
	r = c
j:
	N = 1
	if r == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ad + 16
	t = N
	u = 3
	v = e
	w = 0
d:
	m.StepsLeft = b - 1
	Fn672(m, u, t, s, w, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	if B != 0 {
		goto l
	}
m:
	C = 0
	m.StepsLeft = b - 1
	Fn4470(m, C, 8425164, C)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	S = *(*int32)(unsafe.Add(a, uint32(B)+16))
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	if S == T {
		goto e
	}
	goto m
a:
	m.StepsLeft = b
	return
b:
	d = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af&-1073741824 == 1073741824 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ak == P {
		y = i
		goto f
	}
	if i != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Q = Fn4503(m, P+88, aj)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = am
f:
	j = y
s:
	if j != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	E = 1
	m.StepsLeft = b - 1
	Fn671(m, E, E)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = 0
	s = l
	t = l
	u = D
	v = z
	w = l
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		x = o
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if f == c {
		x = o
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y&1 != 0 {
		goto v
	}
	J = f
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(g == c)
	if g == c {
		h = K
		goto c
	}
	if g != 0 {
		J = g
		goto w
	}
	h = K
c:
	L = h
x:
	if L != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	r = ac
	goto j
v:
	F = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if F == 0 {
		goto z
	}
	G = F + 1
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = G - 1
	H = 0
	I = base.B2i32(q != H)
	if q == H {
		h = I
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+p)))
	if aa != c {
		G = q
		p = p + 4
		goto A
	}
	h = I
	goto c
z:
	L = 0
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ab
	goto b
k:
	s = 0
	t = N
	u = 9
	v = e
	w = 18
	goto d
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if ag&64 != 0 {
		goto B
	}
	O = d
C:
	d = O
	goto n
B:
	m.StepsLeft = b - 1
	ah = Fn4372(m, d)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = ai
	goto C
D:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+ao)+12))
	if ap&4 != 0 {
		goto E
	}
	R = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto e
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if al&4 != 0 {
		y = i
		goto f
	}
	goto q
r:
	j = 0
	goto s
t:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if an&528 == 0 {
		goto D
	}
	goto u
E:
	R = 3
	goto F
}
func Fn9914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, n, e, D, o, p, E, g, F, h, G, j, H, I, q int32
	var r, J, K, d, k, s, L, l, t, u, v, w, x, N, O, P int32
	var Q, R, y, S, i, T, U, z, V, W, A, X, Y, f int32
	var B, Z int64
	_ = Z
	C = m.G0
	c = C - 160
	m.G0 = c
	n = c + 16
	base.MemoryFill(m, n, int32(0), int32(144))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn9915(m, e, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = -1
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p < 0 {
		f = o
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn10416(m, p, n)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		f = o
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+64))
	g = base.I32_wrap_i64(B)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	if B == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	j = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Z = Fn10423(m, H, 0, j)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = 16
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = m.G0
	d = K - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q + r
	m.StepsLeft = b - 1
	k = Fn10429(m, I, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = L
f:
	m.G0 = d + 16
	if g != l {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(A+X)+16)) = uint8(Y)
	f = j
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	f = 0
	goto b
e:
	if k == 76 {
		goto h
	}
	s = k
i:
	*(*int32)(unsafe.Add(a, _consts[55])) = s
	l = -1
	goto f
h:
	s = 8
	goto i
g:
	if l == -1 {
		goto j
	}
	y = 0
	m.StepsLeft = b - 1
	Fn10345(m, y, 2, 8579287, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	z = U - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	f = -1
	goto b
j:
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	u = *(*int32)(unsafe.Add(a, _consts[128]))
	if u == 0 {
		goto l
	}
	w = u
m:
	if uint32(t) <= 76 {
		goto n
	}
	x = 0
o:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[129]))))
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	P = Fn10499(m, N+11740984, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8693272, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	v = 29503808
	*(*int32)(unsafe.Add(a, _consts[128])) = v
	w = v
	goto m
n:
	x = t
	goto o
}
func Fn9950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, h, s, f, e, i, t, j, k, d, u, v, w, l, n int32
	var x, y, z, A, B, C, o, D, E, F, p, G, q, H, g, I int32
	var J, K int32
	r = m.G0
	c = r - 32
	m.G0 = c
	h = l0 + l1
	m.StepsLeft = a - 1
	Fn9945(m, c+24)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(f) {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = f + e
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != 124 {
		goto g
	}
	m.StepsLeft = a - 1
	d = Fn4978(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if e != 0 {
		goto h
	}
i:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(e+d+16))) = uint8(v)
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = w + 1
	l = c + 24
	m.StepsLeft = a - 1
	n = Fn1893(m, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn1894(m, n, c+28, h, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if F&64 != 0 {
		goto c
	}
	p = -1
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	q = G - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = q
	if q != 0 {
		g = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = p
b:
	m.StepsLeft = a - 1
	Fn9948(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn1888(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return g
	}
a:
	m.StepsLeft = a
	return 0
c:
	g = -1
	goto b
g:
	j = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i + j
	k = e + j
	if h-f != k {
		e = k
		goto f
	}
	goto c
h:
	base.MemoryCopy(m, d+16, f, e)
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	m.StepsLeft = a - 1
	Fn9938(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	o = C - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(b, uint32(c)+28))
	f = E
	goto e
}
func Fn9979(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, f, o, p, q, r, s, t, c, u, v int32
	var w, x, e, y, z, A, B, C, g, D, E, F, h, G int32
	var H, I int64
	_ = z
	i = m.G0
	d = i - 16
	m.G0 = d
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 11
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8718570, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if f != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	if o != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9956(m, 2, 8533257)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	if f != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if r&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9954(m, 8414335)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	t = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	H = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	w = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4665(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn318(m, c, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	g = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	h = F - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10073(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, j, C, D, E, d, F, G, H, k, I int32
	var l, n, e, J, o, f, K, h, p, i, q, L, N, O, P, r int32
	var Q, R, s, S, t, u, T, v, U, V, g, W, X, Y, Z, aa int32
	var w, ab int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	A = Fn709(m, z, 8719336, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn6182(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if H == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch l - 9 {
	case 0, 4:
		goto j
	default:
		h = d
		p = l
	}
k:
	if p != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 2 {
		goto m
	}
d:
	s = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = s
	u = S
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	g = Fn10034(m, u, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(v-V)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	Fn6185(m, g, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6183(m, g, h, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 72
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	C = Fn714(m, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8562264, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	k = 0
	m.StepsLeft = b - 1
	Fn10345(m, k, 2, 8416021, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	w = 0
	m.StepsLeft = b - 1
	Fn10345(m, w, 2, 8409296, w)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
j:
	if d == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto e
	}
	e = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J == 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		e = o
		goto p
	}
e:
	f = 0
r:
	if f == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = f
	p = K
	goto k
q:
	f = e
	goto r
l:
	q = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	t = 0
	u = q
	goto o
m:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+304))
	m.StepsLeft = b - 1
	P = Fn4503(m, i+44, O)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	R = *(*int32)(unsafe.Add(a, _consts[146]))
	if Q != R {
		s = r
		goto n
	}
	goto d
	goto d
}
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, v, w, i, x, y, U, V, W, X, j, Y, Z, z, A int32
	var aa, c, ab, d, k, ac, ad, ae, B, af, C, ag, D, E, f, ah int32
	var ai, l, e, n, aj, ak, al, F, am, G, an, H, I, g, ao, ap int32
	var o, J, K, h, L, aq, p, q, r, N, O, P, s, Q, t, u int32
	var R, ar, as, at, au, av int32
	_ = au
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if S != 0 {
		goto a
	}
	switch l0 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
a:
	m.StepsLeft = b
	return
l:
	u = *(*int32)(unsafe.Add(a, _consts[147]))
	R = *(*int32)(unsafe.Add(a, _consts[148]))
	if u == R {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l5)))
	as = *(*int32)(unsafe.Add(a, _consts[149]))
	at = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	au = Fn10112(m, ar, 267, u, R-u, as, at, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = 1
	A = Z<<(uint(z)%32)&8 ^ 24
	aa = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c = Y + A*(aa-z)
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch ab - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
g:
	c = c + (0 - A)
	goto m
j:
	if l1 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	if v == 3 {
		goto p
	}
	w = l1
q:
	if l1 == 291 {
		goto r
	}
	i = l1
s:
	if 1 < uint32(v) {
		goto t
	}
	x = i
u:
	if l1 == 59 {
		goto v
	}
	y = i
w:
	U = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	V = Fn10112(m, T, y, l3, l4, l2, U, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	if V != 0 {
		goto a
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+8)) = uint8(X)
	m.StepsLeft = b
	return
p:
	w = 395
	goto q
r:
	i = w
	goto s
t:
	x = 396
	goto u
v:
	y = x
	goto w
f:
	m.StepsLeft = b
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aq != l4 {
		goto g
	}
	p = 0
	if l4 == p {
		t = p
		goto i
	}
	q = L + 16
	r = l3
	N = l4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if O == P {
		goto y
	}
	t = O - P
i:
	if t|base.B2i32(h == 0) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = b
	return
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = J + 48
	h = J + 32
	goto h
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ac&4 != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (ag|k)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto b
	}
	f = E + C
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if k == ah {
		goto B
	}
C:
	D = f + 12
	goto A
D:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj&4 != 0 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = G + (an|n)<<2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	g = I + G
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if n == ao {
		goto G
	}
H:
	H = g + 12
	goto F
d:
	goto D
b:
	l = 0
	goto d
z:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ad) <= uint32(k) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ae + 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if af != 0 {
		l = B
		goto d
	}
	goto b
B:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ai == 0 {
		l = f
		goto d
	}
	goto C
I:
	K = o
	h = l
	goto h
e:
	goto I
c:
	o = 0
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ak) <= uint32(n) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = al + 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if am != 0 {
		o = F
		goto e
	}
	goto c
G:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ap == 0 {
		o = g
		goto e
	}
	goto H
y:
	s = 1
	Q = N - s
	if Q != 0 {
		q = q + s
		r = r + s
		N = Q
		goto x
	}
	t = p
	goto i
}
func Fn10316(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, r, a, s, t, u, i, j, v, w, x, y, e, k, z, l int32
	var g, A, B, C, h, D, n, E, o, p, F, f, q int32
	d = 0
	r = m.G0
	a = r - 80
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(b, _consts[151]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = u
	i = 16
	*(*int32)(unsafe.Add(b, uint32(a+i))) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 52
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a+36))) = a + 48
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 60
	if t == 8 {
		goto d
	}
	j = d
e:
	m.StepsLeft = c - 1
	v = Fn710(m, s, j, 8718369, a)
	b = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+44))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	e = *(*int32)(unsafe.Add(b, uint32(y-8)))
	if e == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+64))
	g = -1
	A = *(*int32)(unsafe.Add(b, uint32(a)+76))
	B = *(*int32)(unsafe.Add(b, uint32(a)+72))
	C = *(*int32)(unsafe.Add(b, uint32(a)+68))
	m.StepsLeft = c - 1
	h = Fn10278(m, e, A, B, C)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h == -1 {
		f = g
		goto b
	}
	if l != 0 {
		goto g
	}
	o = h
h:
	m.StepsLeft = c - 1
	p = Fn10257(m, e)
	b = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == -1 {
		f = g
		goto b
	}
	f = p + o
b:
	if f == -1 {
		goto i
	}
	q = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
c:
	m.G0 = a + 80
	m.StepsLeft = c
	return
d:
	j = l0 + i
	goto e
a:
	m.StepsLeft = c
	return
f:
	k = 0
	m.StepsLeft = c - 1
	Fn4470(m, k, 8424944, k)
	b = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = c - 1
	n = Fn10266(m, e, l)
	b = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n == -1 {
		f = g
		goto b
	}
	o = h + n
	goto h
i:
	q = 2
	goto j
}
func Fn10438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, b, h, i, f, s, j, t, g int32
	var c, u, v, w, x, k, d, l, n, o, p, q, y, z, A int64
	r = m.G0
	b = r + -64
	m.G0 = b
	h = -1
	m.StepsLeft = e - 1
	i = Fn10432(m, l0, (l3^h)&1, l1, b)
	a = m.M
	e = m.StepsLeft
	if i != 0 {
		*(*int32)(unsafe.Add(a, _consts[55])) = i
		g = h
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		x = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = x
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = f
		k = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		l = base.I64_div_u_s(k, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+48))
		o = base.I64_div_u_s(n, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		q = base.I64_div_u_s(p, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = q
		y = p - q*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(y)
		z = n - o*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(z)
		A = k - l*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(A)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		j = (s - 2) & 255
		if 5 < uint32(j) {
			g = f
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[152])))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn10582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, L, y, i, r, j, N, z, k, s, l, O, t, n, u, o int32
	var P, A, B, b, c, g, C, Q, p, v, R, D, E, F, G, w int32
	var H, x, e, f, q, I, S, J, K int32
	h = 0
	if base.B2i32(l0&3 == h)|base.B2i32(l2 == h) == h {
		goto d
	}
	b = l0
	c = l2
	g = base.B2i32(l2 != h)
b:
	if g == 0 {
		goto c
	}
	C = l1 & 255
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if base.B2i32(C == Q)|base.B2i32(uint32(c) < 4) == 0 {
		goto e
	}
	H = b
	x = c
f:
	if x == 0 {
		goto c
	}
	e = H
	f = x
a:
	q = e
	I = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(d, uint32(q))))
	if l1&255 == S {
		goto h
	}
	J = 1
	K = I - J
	if K != 0 {
		q = q + J
		I = K
		goto g
	}
c:
	m.StepsLeft = a
	return 0
d:
	L = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if L == l1&255 {
		goto i
	}
	y = 1
	i = l2 - y
	r = 0
	j = l0 + y
	if base.B2i32(j&3 == r)|base.B2i32(i == r) != 0 {
		b = j
		c = i
		g = base.B2i32(i != r)
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if N == l1&255 {
		e = j
		f = i
		goto a
	}
	z = 2
	k = l2 - z
	s = 0
	l = l0 + z
	if base.B2i32(l&3 == s)|base.B2i32(k == s) != 0 {
		b = l
		c = k
		g = base.B2i32(k != s)
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if O == l1&255 {
		e = l
		f = k
		goto a
	}
	t = 3
	n = l2 - t
	u = 0
	o = l0 + t
	if base.B2i32(o&t == u)|base.B2i32(n == u) != 0 {
		b = o
		c = n
		g = base.B2i32(n != u)
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if P == l1&255 {
		e = o
		f = n
		goto a
	}
	A = 4
	B = l2 - A
	b = l0 + A
	c = B
	g = base.B2i32(B != 0)
	goto b
i:
	e = l0
	f = l2
	goto a
e:
	p = b
	v = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(d, uint32(p)))
	D = R ^ C*16843009
	E = -2139062144
	if (16843008-D|D)&E != E {
		e = p
		f = v
		goto a
	}
	F = 4
	G = p + F
	w = v - F
	if 3 < uint32(w) {
		p = G
		v = w
		goto j
	}
	H = G
	x = w
	goto f
h:
	m.StepsLeft = a
	return q
}
func Fn10663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, w, x, S, T, y, U, V, W, z, X, Y, e, n int32
	var Z, f, i, aa, j, ab, A, B, C, o, D, p, g, h, q, ac int32
	var ad, E, F, G, k, l, ae, af, ag, d, H, ah, I, J, K, r int32
	var s, t, u, ai, aj, L, N, v, ak, c, al, am, an, ao, ap, aq int32
	var ar, O int32
	_ = an
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if w == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	V = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+16))
	e = Y
	n = X * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if Z != 0 {
		goto k
	}
l:
	O = 24
	e = e + O
	n = n - O
	goto j
c:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if x != 0 {
		goto m
	}
n:
	y = 0
	m.StepsLeft = b - 1
	Fn4470(m, y, 8425164, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	S = *(*int32)(unsafe.Add(a, uint32(x)+16))
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	if S == T {
		goto c
	}
	goto n
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aa = m.G0
	j = aa - 16
	m.G0 = j
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+324))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(w)+20))
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if D == o {
		k = C
		l = o
		goto d
	}
	p = B + 1
	g = C
	h = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == 0 {
		goto p
	}
	if h == q {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn10497(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn10497(m, q)
	a = m.M
	b = m.StepsLeft
	if ac == ad {
		goto e
	}
	k = g
	l = h
d:
	m.StepsLeft = b - 1
	ae = Fn10497(m, l)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	ag = Fn10497(m, af)
	a = m.M
	b = m.StepsLeft
	if ae-ag != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if d != ah {
		c = i
		goto f
	}
	I = 16
	J = H + I
	K = i + I
	if J == K {
		goto q
	}
	r = J
	s = K
	t = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto s
	}
	u = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[24]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[24]))))
	if L == N {
		r = r + u
		s = s + u
		t = t - u
		goto r
	}
	v = L - N
g:
	if v != 0 {
		c = i
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ak
f:
	if l2 != 0 {
		goto t
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn734(m, l1, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	goto l
w:
	k = F
	l = o
	goto d
p:
	k = g
	l = h
	goto d
e:
	E = 1
	F = g + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G != 0 {
		p = p + E
		g = F
		h = G
		goto o
	}
	goto w
q:
	v = 0
	goto g
s:
	v = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto g
t:
	m.StepsLeft = b - 1
	Fn9581(m, f, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	an = Fn4537(m, am, c, j)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
	goto v
}
func Fn10679(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, E, e, l, F, n, G, o, H, p, q, r, s, I, t, J int32
	var f, K, L, u, N, O, P, d, v, h, Q, R, c, w, x, y int32
	var S, i, j, z, A, B, k, C, D, T, U int32
	var V int64
	g = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	l = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != l {
		goto e
	}
	o = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 7 {
		goto f
	}
	p = 6
	q = 9
	r = o
	s = 1
g:
	m.StepsLeft = a - 1
	Fn672(m, q, s, 0, p, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
f:
	t = l0 + 16
	J = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = J - 8
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	K = Fn1140(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(f)+20))
	P = *(*int32)(unsafe.Add(b, uint32(f)+16))
	d = P
	v = g
	h = O
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto j
	}
	goto d
e:
	n = 1
	m.StepsLeft = a - 1
	Fn671(m, n, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		p = g
		q = l
		r = g
		s = 0
		goto g
	}
b:
	m.StepsLeft = a
	return
h:
	u = 0
	m.StepsLeft = a - 1
	Fn4470(m, u, l1, u)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto d
j:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if Q&4 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = R
	w = d + 24
l:
	if c == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(x == 0)|base.B2i32(x == 10) != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch y - 4 {
	case 0:
		goto m
	case 1, 2, 3:
		goto c
	case 4:
		goto n
	default:
	}
	if y != 13 {
		goto c
	}
	i = c + 16
	j = 8545224
	z = 13
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto p
	}
	D = A - B
q:
	if D == 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	Fn1147(m, T, c, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	d = w
	v = c
	h = h - 1
	goto i
k:
	c = v
	w = d + 16
	goto l
n:
	V = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if V != 7308901816747256180 {
		goto c
	}
	goto a
m:
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if S != 1702125924 {
		goto c
	}
	goto a
p:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto o
	}
	D = 0
	goto q
}
func Fn10689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, d, n, A, o, B, C, c, p, e, D, E, F, G, H int32
	var q, r, s, t, I, J, g, u, v, w, h, i, j, k, l, K int32
	var L, N, x, O, P, y, Q, R int32
	_ = Q
	f = 0
	z = m.G0
	d = z - 80
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	if n&-2 != 2 {
		goto e
	}
	o = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	c = o
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 7 {
		goto h
	}
	r = p
i:
	if r == 8 {
		goto b
	}
	h = 1
	i = c
	j = 6
	k = 0
	l = 9
c:
	m.StepsLeft = b - 1
	Fn672(m, l, h, k, j, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = d + 80
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn708(m, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N == 8 {
		goto k
	}
l:
	if n != 2 {
		goto m
	}
	y = 0
n:
	m.StepsLeft = b - 1
	Q = Fn1785(m, d+8, c, y, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
e:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		h = 0
		i = f
		j = f
		k = f
		l = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	c = C + 8
	goto g
b:
	s = l0 - -64
	t = d + 56
	m.StepsLeft = b - 1
	I = Fn707(m, s, d+8, t, d+4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto o
	}
	u = 12
p:
	v = 2
	if g != 0 {
		goto q
	}
	w = 9
r:
	h = v
	i = s
	j = u
	k = g
	l = w
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(D) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 7 {
		goto b
	}
	r = q
	goto i
o:
	u = 0
	goto p
q:
	w = v
	goto r
k:
	x = 0
	m.StepsLeft = b - 1
	Fn10345(m, x, 8192, l3, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if P != 0 {
		goto d
	}
	goto l
m:
	y = l0 + 80
	goto n
}
func Fn10714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, c, r, s, t, i, j, u, v, w, x, y, z, A int32
	var B, C, D, E, k, F, d, G, H, e, I, l, J, n, K, L int32
	var N, o int32
	var f, O, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		k = l2
		goto c
	}
	if uint32(h) < 4 {
		k = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
	case 0:
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
		d = l3
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if I == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = N
n:
	m.StepsLeft = b
	return o + 28
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = k
	o = l1
	goto n
a:
	d = l2
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		d = l3
		goto b
	}
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B == 0 {
		d = l3
		goto b
	}
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y == 0 {
		d = l3
		goto b
	}
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	if j == 0 {
		d = l3
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if u != 48 {
		goto a
	}
	d = l3
	goto b
h:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto o
	}
	p = f
p:
	if base.F64_eq(p, float64(0)) != 0 {
		d = l3
		goto b
	}
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto a
	}
	d = l3
	goto b
o:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		p = O
		goto p
	}
e:
	m.StepsLeft = b
	return 0
}
