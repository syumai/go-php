package p24

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p18"
	"math"
	"unsafe"
)

func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, X, c, Y, n, Z, o, aa, A, p, ab, s, g, B, C, D int32
	var E, t, F, G, H, u, I, J, ac, j, d, ad, h, K, q, L int32
	var ae, r, af, N, ag, v, w, O, e, i, P, ah, x, ai, Q, y int32
	var aj, R, ak, f, S, al, am, k, T, an, ao, U, ap, aq, V, l int32
	var W int64
	z = 0
	X = m.G0
	c = X - 4112
	m.G0 = c
	if l1&3 == z {
		g = l1
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 0 {
		goto h
	}
	n = l1 + 1
	if n&3 == 0 {
		g = n
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 0 {
		j = n
		goto b
	}
	o = l1 + 2
	if o&3 == 0 {
		g = o
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa == 0 {
		j = o
		goto b
	}
	A = 3
	p = l1 + A
	if p&A == 0 {
		g = p
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 0 {
		j = p
		goto b
	}
	s = l1 + 4
	if s&3 != 0 {
		j = s
		goto b
	}
	g = s
a:
	B = g - 5
	C = g - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto i
	}
	H = E
	u = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != 0 {
		H = J
		u = u + I
		goto j
	}
	j = J
b:
	d = j - l1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if uint32(d-4095) <= 4294963201 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ad != 47 {
		goto m
	}
	w = 1
	O = d + w
	if O == 0 {
		e = d
		i = w
		goto c
	}
	base.MemoryCopy(m, c+16, l1, O)
	e = d
	i = w
c:
	if l2 == 2 {
		x = 0
		goto e
	}
	P = 0
	if e == P {
		x = P
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+c+15))))
	x = base.B2i32(ah == 47)
e:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai != 0 {
		goto n
	}
	W = -1
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	Q = 0
	m.StepsLeft = b - 1
	y = Fn184(m, c+16, i, e, c+12, c, l2, Q, Q)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	if y == -1 {
		goto p
	}
	R = 0
	if i|base.B2i32(y != R) == R {
		goto q
	}
	f = y
r:
	if base.B2i32(f == 0)|(x^1) != 0 {
		k = f
		goto g
	}
	S = c + 16 + f
	al = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	if al == 47 {
		k = f
		goto g
	}
	if 4094 < uint32(f) {
		l = -1
		goto d
	}
	am = 47
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(am)
	k = f + 1
g:
	T = c + 16
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(T+k))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	U = Fn4611(m, ao, k+1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = aq + 1
	if V != 0 {
		goto s
	}
t:
	l = 0
d:
	m.G0 = c + 4112
	m.StepsLeft = b
	return l
h:
	d = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	l = 1
	goto d
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto u
	}
	q = 1
	L = d + h
	if uint32(L+q) <= 4094 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 37
	l = q
	goto d
u:
	K = d + 1
	if K != 0 {
		goto w
	}
x:
	e = d
	i = z
	goto c
w:
	base.MemoryCopy(m, c+16, l1, K)
	goto x
v:
	if h != 0 {
		goto y
	}
z:
	r = c + 16 + h
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if af == 47 {
		goto A
	}
	ag = 47
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ag)
	v = d + 1
	if v != 0 {
		goto B
	}
C:
	e = v + h
	i = q
	goto c
y:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c+16, ae, h)
	goto z
A:
	N = d + 1
	if N != 0 {
		goto D
	}
E:
	e = L
	i = q
	goto c
D:
	base.MemoryCopy(m, r, l1, N)
	goto E
B:
	base.MemoryCopy(m, r+1, l1, v)
	goto C
n:
	W = 0
	goto o
f:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[1])) = 44
	l = 1
	goto d
q:
	ak = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ak)
	f = 1
	goto r
s:
	base.MemoryCopy(m, U, T, V)
	goto t
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, O, P, Q, w, R, x, S, y, z, T, e, A, B, U int32
	var V, n, o, C, W, X, f, Y, Z, aa, d, ab, p, ac, D, ad int32
	var E, ae, af, F, q, G, c, H, g, h, ag, i, I, J, ah, ai int32
	var K, L, aj, ak, r, j, al, s, am, N, an, k, ao, ap, t, aq int32
	var ar int32
	var l int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if v != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn230(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		t = -1
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	w = Q
j:
	if w&255 != 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto e
	}
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(S)
	y = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if y < 0 {
		goto l
	}
	z = y
m:
	T = m.G0
	e = T - 32
	m.G0 = e
	m.StepsLeft = b - 1
	A = Fn5984(m, z, e+8)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		n = A
		goto c
	}
	B = 59
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U != 2 {
		n = B
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if V&36 != 0 {
		n = B
		goto c
	}
	o = 1
n:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 37
	C = o
o:
	if C != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = m.T0[X].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch f + 1 {
	case 0:
		t = f
		goto b
	case 1:
		goto f
	default:
	}
	m.StepsLeft = b - 1
	Z = Fn4613(m, 1, f, 32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	d = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	p = Fn235(m, l0, d+ab, f-d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < p {
		d = p + d
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= p {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4610(m, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return -1
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4610(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return t
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	t = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
i:
	w = v
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = R
	goto o
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	z = -1
	goto m
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = 0
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if r == 0 {
		goto s
	}
	N = j
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = N + an
	l = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(k))) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	goto g
f:
	E = 4096
	m.StepsLeft = b - 1
	ae = Fn4601(m, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	q = ae
	G = E
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	c = F
	H = q
	g = G
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn235(m, l0, c+H, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h <= 0 {
		goto w
	}
	i = c + h
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = g - h
	if J != 0 {
		c = i
		H = I
		g = J
		goto v
	}
	m.StepsLeft = b - 1
	ah = Fn4615(m, I, i, 2, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = i
	q = ah
	G = i
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	r = d
	j = D
	goto d
w:
	if h < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 0)|base.B2i32(31 < uint32(g)) != 0 {
		r = c
		j = K
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn4615(m, K, c, 1, 32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = ak
	j = L
	goto d
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4611(m, al, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	N = s
	goto t
}
func Fn365(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, k, i, C, l, D, E, n, F, o, G int32
	var H, I, J, K, p, q, e, r, L, s, g, N, j, O, h, P int32
	var d, Q, R, S, T, t, U, f, V, W, u, X, v, w, Y, Z int32
	var aa, ab, ac int32
	x = m.G0
	c = x - 16
	m.G0 = c
	m.StepsLeft = b - 1
	y = Fn231(m, l0, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn85(m, 11252112, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(B)
	k = -1
	if y != k {
		goto e
	}
	w = k
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8507418, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Z = Fn384(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8474103, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = l0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == -1 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if C == 1 {
		goto i
	}
	o = i
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = G
	r = o
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = e
	*(*int32)(unsafe.Add(a, _consts[3])) = e
	*(*int32)(unsafe.Add(a, _consts[7])) = e + r
	if e == 0 {
		goto l
	}
m:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if L != 0 {
		goto n
	}
	s = 8
o:
	*(*int32)(unsafe.Add(a, _consts[9])) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if O&64 != 0 {
		d = j
		goto b
	}
	h = j
q:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	d = h
b:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[10])) = d
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, _consts[11])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	if f != 0 {
		goto t
	}
u:
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(v)
	*(*int32)(unsafe.Add(a, _consts[14])) = 1
	w = v
	goto f
v:
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	J = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11164652, 11164656, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	e = p
	r = q
	goto k
i:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = l
	*(*int32)(unsafe.Add(a, _consts[16])) = i
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[15])) = D
	m.StepsLeft = b - 1
	Fn360(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	if n != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = F
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto m
n:
	s = 7
	goto o
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 == 0 {
		h = g
		goto q
	}
	d = g
	goto b
r:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
	goto s
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto u
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, d, C, g, h, D, k, E, F, G, l, H, I, n, o int32
	var p, J, K, L, c, N, O, i, q, P, Q, r, R, S, T, U int32
	var f, V, s, W, X, Y, Z, t, e, u, aa, v, w, ab, ac, j int32
	var x, ad, y, z int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A == 6 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	m.StepsLeft = b - 1
	d = Fn4361(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I&64 != 0 {
		goto f
	}
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if J != 6 {
		goto h
	}
	c = o
i:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = O + p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 1 {
		goto c
	}
	r = i&-8 + 24
	if q&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	T = Fn4611(m, c, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V & -513
	j = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ad + 1
	if y != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	h = Fn4614(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	k = h + 16
	if g != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(k+g))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, k, d+16, g)
	goto o
f:
	n = 6
	goto g
h:
	m.StepsLeft = b - 1
	Fn4354(m, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = L
	goto i
c:
	s = i&-8 + 24
	if q&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Y = Fn4609(m, s)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = 22
	e = Y
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	u = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = aa + u
	if v != 0 {
		goto r
	}
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		j = e
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac - 1
	j = e
	goto d
j:
	m.StepsLeft = b - 1
	R = Fn4617(m, c, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
	goto k
p:
	m.StepsLeft = b - 1
	W = Fn4614(m, s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 150
	e = W
	goto q
r:
	w = 16
	base.MemoryCopy(m, e+w, c+w, v)
	goto s
l:
	z = 16
	base.MemoryCopy(m, j+p+z, x+z, y)
	goto m
}
func Fn541(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aj, e, c, ak, B, C, r, s, j, al, k, am, D, E, F int32
	var an, ao, ap, aq, ar, as, at, G, f, H, I, t, J, n, K, L int32
	var au, av, g, N, O, u, P, o, Q, R, aw, ax, h, S, T, v int32
	var U, p, V, W, ay, az, d, w, X, Y, aA, x, Z, aB, aC, aD int32
	var aE, aF, y, aG, aH, z, aa, ab, aI, aJ, aK, ac, ad, A, ae, q int32
	var af, ag, aL, aM, ah, aN, l int32
	var ai int64
	i = 0
	aj = m.G0
	e = aj - 32
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ak
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l0
	if c+8 != l0 {
		l = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+112))
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if C <= r {
		l = i
		goto b
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	j = e + 24
	al = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	k = Fn532(m, c, al+r, C-r, s, s)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k != D {
		goto j
	}
k:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, j, e+16, e+12, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+112))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(as+at) <= uint32(ar) {
		goto l
	}
	G = 0
m:
	switch G {
	case 0:
		goto c
	case 1:
		goto n
	case 2:
		goto o
	default:
		l = i
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l1
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if E != 0 {
		goto p
	}
	F = j
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	goto k
p:
	F = E
	goto q
r:
	ah = 0
	m.StepsLeft = b - 1
	Fn5906(m, ah, 2, 8516595, ah)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = -1
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == 0 {
		l = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(w) <= uint32(X-Y) {
		goto t
	}
	x = w + X
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aB&1 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aE = Fn4611(m, Z, x)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = aE
v:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = y
	aG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = aH
	aa = aG
	ab = y
w:
	if z != 0 {
		goto x
	}
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aJ + aK
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac != 0 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		q = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	q = A
d:
	if q == 0 {
		goto A
	}
	ag = q
B:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aL
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn535(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto s
n:
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h == 0 {
		l = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S != 0 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == 0 {
		p = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	p = v
e:
	if p == 0 {
		goto F
	}
	W = p
G:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ay
H:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	Fn535(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto D
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f != 0 {
		goto I
	}
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if N != 0 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if P == 0 {
		o = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	o = u
f:
	if o == 0 {
		goto L
	}
	R = o
M:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	Fn535(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto J
l:
	G = ap
	goto m
I:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H != 0 {
		goto O
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J == 0 {
		n = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	n = t
g:
	if n == 0 {
		goto P
	}
	L = n
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
R:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn535(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
O:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	n = I
	goto g
P:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K == 0 {
		goto R
	}
	L = K
	goto Q
K:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	o = O
	goto f
L:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q == 0 {
		goto N
	}
	R = Q
	goto M
E:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	p = T
	goto e
F:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if V == 0 {
		goto H
	}
	W = V
	goto G
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	z = w
	aa = Y
	ab = aA
	goto w
u:
	m.StepsLeft = b - 1
	aC = Fn4617(m, Z, x)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	y = aC
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, aa+ab, aI, z)
	goto y
z:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	q = ad
	goto d
A:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af == 0 {
		goto C
	}
	ag = af
	goto B
}
func Fn879(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, Q, c, R, u, S, n, T, v, U, V, o, W, w, X, Y int32
	var x, Z, y, z, A, B, C, D, aa int32
	var ab, ac, ad, g, h, i, d, E, F, e, f, p, G, H, I, J float64
	var j, q, K, k, r, l, L float64
	var s, N, O, P int64
	_ = Z
	t = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if R != 2 {
		goto f
	}
	n = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T == 5 {
		goto g
	}
	v = 1
	m.StepsLeft = a - 1
	U = Fn2825(m, n, c+8, v)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		y = n
		z = v
		goto c
	}
h:
	o = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if W != 5 {
		goto i
	}
	x = o
j:
	ac = *(*float64)(unsafe.Add(b, uint32(x)))
	ad = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	g = base.F64_abs(ad)
	h = base.F64_abs(ac)
	Z = base.B2i32(uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)))
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto k
	}
	i = h
l:
	s = base.I64_reinterpret_f64(i)
	N = int64(uint64(s) >> 52)
	if N != 2047 {
		goto m
	}
	L = i
n:
	*(*float64)(unsafe.Add(b, uint32(l1))) = L
o:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2807(m, D, C, 0, A, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
f:
	u = 2
	m.StepsLeft = a - 1
	Fn2806(m, u, u)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		A = 0
		B = t
		C = t
		D = 1
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	A = 20
	B = y
	C = z
	D = 9
	goto d
g:
	ab = *(*float64)(unsafe.Add(b, uint32(n)))
	*(*float64)(unsafe.Add(b, uint32(c)+8)) = ab
	goto h
i:
	w = 2
	m.StepsLeft = a - 1
	X = Fn2825(m, o, c, w)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		y = o
		z = w
		goto c
	}
	x = c
	goto j
k:
	i = g
	goto l
m:
	if uint64(base.I64_reinterpret_f64(g)) < uint64(base.I64_reinterpret_f64(h)) {
		goto p
	}
	d = g
q:
	if s == 0 {
		l = d
		goto b
	}
	O = base.I64_reinterpret_f64(d)
	P = int64(uint64(O) >> 52)
	if P == 2047 {
		l = d
		goto b
	}
	if 65 <= base.I32_wrap_i64(P)-base.I32_wrap_i64(N) {
		l = base.F64_add(g, h)
		goto b
	}
	if 6908521828386340864 <= uint64(O) {
		goto r
	}
	if 2580562586483294207 < uint64(s) {
		e = i
		f = d
		p = float64(1)
		goto e
	}
	F = float64(5.260135901548374e+210)
	e = base.F64_mul(i, F)
	f = base.F64_mul(d, F)
	p = float64(1.90109156629516e-211)
e:
	G = base.F64_mul(f, f)
	H = base.F64_mul(e, e)
	I = float64(1.34217729e+08)
	J = base.F64_mul(e, I)
	j = base.F64_add(J, base.F64_sub(e, J))
	q = base.F64_sub(e, j)
	K = base.F64_mul(f, I)
	k = base.F64_add(K, base.F64_sub(f, K))
	r = base.F64_sub(f, k)
	l = base.F64_mul(p, base.F64_sqrt(base.F64_add(G, base.F64_add(H, base.F64_add(base.F64_add(base.F64_mul(q, q), base.F64_add(base.F64_mul(base.F64_add(j, j), q), base.F64_sub(base.F64_mul(j, j), H))), base.F64_add(base.F64_mul(r, r), base.F64_add(base.F64_mul(base.F64_add(k, k), r), base.F64_sub(base.F64_mul(k, k), G))))))))
b:
	L = l
	goto n
p:
	d = h
	goto q
r:
	E = float64(1.90109156629516e-211)
	e = base.F64_mul(i, E)
	f = base.F64_mul(d, E)
	p = float64(5.260135901548374e+210)
	goto e
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var s, t, u, j, a, v, w, k, h, x, y, z, I, J, K, L int32
	var N, O, d, A, l, B, e, f, n, o, p, g, C, q, i, D int32
	var E, P, F, G int32
	var r, H float64
	s = l0 + 16
	t = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	u = s + t
	j = t
	a = s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(a) {
		goto c
	}
	v = int32(*(*int8)(unsafe.Add(c, uint32(a))))
	if base.B2i32(v != 32)&base.B2i32(uint32(v-14) <= 4294967290) != 0 {
		goto c
	}
	w = 1
	j = j - w
	a = a + w
	goto f
g:
	k = j
	h = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(a) {
		goto i
	}
	x = 1
	y = h - x
	z = int32(*(*int8)(unsafe.Add(c, uint32(y))))
	if base.B2i32(z == 32)|base.B2i32(4294967290 < uint32(z-14)) != 0 {
		k = k - x
		h = y
		goto h
	}
i:
	if k < 2 {
		d = a
		goto a
	}
	if l1 != 2 {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if N != 48 {
		d = a
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if O|32 != 98 {
		d = a
		goto a
	}
	d = a + 2
a:
	A = 2147483647
	l = base.I32_div_s(A, l1)
	B = 0
	e = d
	f = B
	n = B
	o = 1
	p = 0
	r = float64(0)
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(h) {
		goto k
	}
	if 0 < n {
		goto l
	}
m:
	if p != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	F = 4
o:
	*(*int32)(unsafe.Add(c, uint32(l2)+8)) = F
	m.StepsLeft = b
	return
c:
	goto g
j:
	if l1 != 8 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if K != 48 {
		d = a
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if L|32 != 111 {
		d = a
		goto a
	}
	d = a + 2
	goto a
p:
	if l1 != 16 {
		d = a
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if I != 48 {
		d = a
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if J|32 != 120 {
		d = a
		goto a
	}
	d = a + 2
	goto a
d:
	G = 1
	e = e + G
	n = n + G
	goto b
k:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	C = g - 48
	if uint32(C&255) < 10 {
		q = C
		goto e
	}
	if uint32((g-65)&255) <= 25 {
		goto q
	}
	if 25 < uint32((g-97)&255) {
		goto d
	}
	q = g - 87
e:
	i = q & 255
	if l1 <= i {
		goto d
	}
	if o != 0 {
		goto r
	}
	H = r
s:
	E = 1
	e = e + E
	o = 0
	p = E
	r = base.F64_add(base.F64_mul(H, base.F64_convert_i32_u(l1)), base.F64_convert_i32_u(i))
	goto b
q:
	q = g - 55
	goto e
r:
	if (base.B2i32(f != l)|base.B2i32(uint32(l*l1^A) < uint32(i)))&base.B2i32(l <= f) != 0 {
		H = base.F64_convert_i32_u(f)
		goto s
	}
	D = 1
	e = e + D
	f = l1*f + i
	o = D
	p = 0
	goto b
l:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8505628, 0)
	c = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto m
	}
	m.StepsLeft = b
	return
n:
	*(*float64)(unsafe.Add(c, uint32(l2))) = r
	F = 5
	goto o
}
func Fn904(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var i, F, e, f, c, j, k, G, r, s, t, l, u, v, w, H int32
	var x, I, y, g, h, z, J, A, B, K, d, n, o, p, C, D int32
	var q, L, E, N int32
	i = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == i {
		e = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = l0 + e
			if e == 908 {
				break
			}
			w = f + 8
			H = *(*int32)(unsafe.Add(a, uint32(f+1596)))
			x = *(*int32)(unsafe.Add(a, uint32(f+12)))
			I = *(*int32)(unsafe.Add(a, uint32(w)))
			y = 1
			*(*int32)(unsafe.Add(a, uint32(w))) = H ^ int32(uint32(x&2147483646|I&-2147483648)>>(uint(y)%32)) ^ (0-x&y)&-1727483681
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
			G = *(*int32)(unsafe.Add(a, uint32(k)))
			r = G & -2147483648
			s = *(*int32)(unsafe.Add(a, uint32(c-912)))
			if j != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				l = 1
				*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(r|t&2147483646)>>(uint(l)%32)) ^ (0-t&l)&-1727483681 ^ s
				c = c + 4
				j = j + l
				continue
			}
			break
			break
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		v = 1
		*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(u&2147483646|r)>>(uint(v)%32)) ^ (0-u&v)&-1727483681 ^ s
	} else {
		g = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = l0 + g
			if g != 908 {
				z = h + 8
				J = *(*int32)(unsafe.Add(a, uint32(h+1596)))
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = 1
				K = *(*int32)(unsafe.Add(a, uint32(h+12)))
				*(*int32)(unsafe.Add(a, uint32(z))) = J ^ (0-A&B)&-1727483681 ^ int32(uint32(K&2147483646|A&-2147483648)>>(uint(B)%32))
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
			C = p & -2147483648
			D = *(*int32)(unsafe.Add(a, uint32(d-912)))
			if n != 0 {
				q = 1
				L = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&q)&-1727483681 ^ int32(uint32(L&2147483646|C)>>(uint(q)%32)) ^ D
				d = d + 4
				n = n + q
				continue
			}
			break
			break
		}
		E = 1
		N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&E)&-1727483681 ^ int32(uint32(N&2147483646|C)>>(uint(E)%32)) ^ D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
}
func Fn920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, av, c, S, T, aw, B, ax, U, ay, az, aA, d, aB, q, aC int32
	var r, aD, s, aE, t, aF, C, g, V, W, X, Y, D, Z, aa, ab int32
	var E, ac, ad, aG, j, ae, af, aH, ag, F, ah, aI, aJ, G, H, I int32
	var J, aK, ai, K, aL, u, h, aM, e, L, aj, ak, aN, N, v, al int32
	var k, O, am, an, i, aO, l, P, w, ao, ap, aq, ar, as, at, au int32
	var n, x, y, aP, aQ, aR, aS, aT, aU, aV, aW, f, aX, aY, aZ, o int32
	var a0, z, A, Q, a1, a2, R, a3, a4, a5 int32
	var a6, a7 int64
	_ = aU
	p = 0
	av = m.G0
	c = av - 1168
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+1167)) = uint8(p)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S-3) <= 4294967293 {
		goto j
	}
	B = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	ay = Fn2829(m, B, c+128, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = aA
m:
	if d == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = d + 16
	if q&3 == 0 {
		g = q
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 0 {
		goto n
	}
	r = d + 17
	if r&3 == 0 {
		g = r
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD == 0 {
		j = r
		goto c
	}
	s = d + 18
	if s&3 == 0 {
		g = s
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		j = s
		goto c
	}
	t = d + 19
	if t&3 == 0 {
		g = t
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aF == 0 {
		j = t
		goto c
	}
	C = d + 20
	if C&3 != 0 {
		j = C
		goto c
	}
	g = C
b:
	V = g - 5
	W = g - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 4
	Y = V + X
	D = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = D
		goto o
	}
	ab = Y
	E = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = ab + ac
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aG != 0 {
		ab = ad
		E = E + ac
		goto p
	}
	j = ad
c:
	ae = j - q
q:
	if aB == ae {
		goto f
	}
l:
	G = B
	H = 9
	I = 16
	J = 1
g:
	m.StepsLeft = b - 1
	Fn2807(m, H, J, 0, I, G)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	m.G0 = c + 1168
	m.StepsLeft = b
	return
e:
	ai = 0
	m.StepsLeft = b - 1
	K = Fn2415(m, d+16, 8515694, 8, ai, ai)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if K == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -1167088121787636991
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = c + 128
	m.StepsLeft = b - 1
	h = Fn2385(m, K, u, 1024)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 0 < h {
		goto t
	}
	i = c + 4
	aO = m.G0
	l = aO - 16
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, uint32(i)+20))
	w = 16711935
	ao = 8
	ap = 24
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = base.I32_rotr(P&w, ao) | base.I32_rotr(P, ap)&w
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.I32_rotr(aq&w, ao) | base.I32_rotr(aq, ap)&w
	ar = 56
	as = int32(uint32(P)>>3) & 63
	if uint32(as) < uint32(ar) {
		goto u
	}
	at = 120
v:
	m.StepsLeft = b - 1
	Fn916(m, i, 9193888, at-as)
	a = m.M
	b = m.StepsLeft
	au = 8
	m.StepsLeft = b - 1
	Fn916(m, i, l+au, au)
	a = m.M
	b = m.StepsLeft
	n = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 20 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn6129(m, i, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + 16
	m.StepsLeft = b - 1
	aU = Fn2379(m, K, 3)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1167)))
	if aW == 1 {
		goto y
	}
	m.StepsLeft = b - 1
	o = Fn4592(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	z = c + 96
	A = o + 16
	Q = 20
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto A
	}
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+56))) = uint8(a5)
	goto d
j:
	T = 1
	m.StepsLeft = b - 1
	Fn2806(m, T, 2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		G = p
		H = T
		I = p
		J = p
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	af = 1
	if S == af {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aH - 2 {
	case 0:
		goto B
	case 1:
		ag = af
		goto h
	default:
	}
	F = 2
	ah = l0 - -64
	m.StepsLeft = b - 1
	aI = Fn2819(m, ah, c+1167, F)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto e
	}
	G = ah
	H = 9
	I = F
	J = F
	goto g
k:
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = U
	d = U
	goto m
n:
	ae = 0
	goto q
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+1167)) = uint8(ag)
	goto e
B:
	ag = 0
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
t:
	e = c + 4
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = 3
	ak = L + h<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aN + base.B2i32(uint32(ak) < uint32(L)) + int32(uint32(h)>>29)
	N = int32(uint32(L)>>(uint(aj)%32)) & 63
	v = 64 - N
	if uint32(h) < uint32(v) {
		goto C
	}
	al = c + 32
	if v != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn919(m, e, al)
	a = m.M
	b = m.StepsLeft
	k = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(k+63) {
		goto G
	}
	m.StepsLeft = b - 1
	Fn919(m, e, u+k)
	a = m.M
	b = m.StepsLeft
	k = k - -64
	goto F
i:
	an = h - O
	if an != 0 {
		goto H
	}
I:
	goto s
C:
	O = 0
	am = N
	goto i
D:
	base.MemoryCopy(m, N+al, u, v)
	goto E
G:
	O = k
	am = 0
	goto i
H:
	base.MemoryCopy(m, e+am+28, u+O, an)
	goto I
u:
	at = ar
	goto v
x:
	x = c + 96 + n
	y = i + n
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	*(*uint8)(unsafe.Add(a, uint32(x+1))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	aS = int32(uint32(aR) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(x+2))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*uint8)(unsafe.Add(a, uint32(x+3))) = uint8(aT)
	n = n + 4
	goto w
y:
	m.StepsLeft = b - 1
	f = Fn4589(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aZ
	goto d
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1)>>4))+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a2)
	R = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3&15)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(A+R))) = uint8(a4)
	z = z + R
	A = A + 2
	Q = Q - R
	goto z
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, d, H, I, ak, c, J, e, K, al, am, p, q, an, L, r int32
	var N, i, j, ao, O, ap, aq, P, s, Q, t, h, R, S, T, u int32
	var U, ar, k, as, V, at, au, av, aw, ax, l, ay, v, w, az, W int32
	var x, y, z, X, Y, Z, A, aa, B, aA, C, g, aB, aC, D, aD int32
	var aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, ab, ac, ad, aN, E, aO int32
	var aP, aQ, n, F, aR, aS, aT, ae, aU, af, ag, aV, ah, G, aW, aX int32
	var aY, aZ, ai, o, a0 int32
	_, _, _ = al, aw, aJ
	aj = m.G0
	d = aj - 48
	m.G0 = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H == 10 {
		goto l
	}
	c = l2
	J = H
m:
	switch J&255 - 6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af == 10 {
		goto p
	}
	ah = c
	G = af
q:
	switch G {
	case 0:
		ai = 8464064
		goto e
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	aZ = Fn2802(m, G)
	a = m.M
	b = m.StepsLeft
	o = aZ
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8457827, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return
o:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aM != 0 {
		goto u
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	n = aP
	F = aQ
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto x
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aT == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aU & -33
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == 0 {
		goto y
	}
	p = K
z:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(q+(an|p)<<2)))
	if L == -1 {
		goto f
	}
	r = L + q
	N = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if N == e {
		t = r
		goto g
	}
	i = r
	j = N
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ao != p) != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O != ap {
		goto h
	}
	m.StepsLeft = b - 1
	aq = Fn6131(m, j+16, e+16, O)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		t = i
		goto g
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P == -1 {
		goto f
	}
	s = P + q
	Q = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if Q != e {
		i = s
		j = Q
		goto A
	}
	t = s
g:
	h = t
B:
	if h == 0 {
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if R == 12 {
		goto C
	}
	u = h
	U = R
D:
	if U == 10 {
		goto E
	}
	k = u
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if as != 0 {
		goto G
	}
H:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aw = Fn4453(m, au, av, k)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
l:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	c = I + 8
	J = ak
	goto m
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, _consts[22]))
	v = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if l != v {
		goto I
	}
J:
	aA = *(*int32)(unsafe.Add(a, _consts[23]))
	C = 0
	g = aA
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		f = C
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aB == 8 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D != 0 {
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+32))
	g = aF
	goto K
y:
	m.StepsLeft = b - 1
	al = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = am
	goto z
f:
	h = 0
	goto B
C:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if T == 0 {
		goto i
	}
	u = S
	U = T
	goto D
E:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	k = ar + 8
	goto F
G:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
	goto H
b:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8523566, d+16)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
I:
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != az {
		goto j
	}
	W = 16
	x = 0
	if w == x {
		B = x
		goto k
	}
	y = l + W
	z = v + W
	X = w
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Y == Z {
		goto P
	}
	B = Y - Z
k:
	if B != 0 {
		goto j
	}
	goto J
P:
	A = 1
	aa = X - A
	if aa != 0 {
		y = y + A
		z = z + A
		X = aa
		goto O
	}
	B = x
	goto k
Q:
	if f == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aJ = Fn4453(m, aH, aI, d+32)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
c:
	goto Q
L:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = aC
	goto c
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD != 1 {
		f = C
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aE != 0 {
		f = C
		goto c
	}
	goto N
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac | 32
		goto v
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn4551(m, ad, 8502164, ad)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto a
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aR != 0 {
		goto R
	}
S:
	n = n + (aO<<1&8 ^ 24)
	F = F - 1
	goto w
R:
	m.StepsLeft = b - 1
	Fn1018(m, l0, l1, n, l3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto S
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	G = aV
	goto q
e:
	o = ai
	goto d
s:
	ai = 8477836
	goto e
r:
	o = 8481809
	goto d
t:
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	o = aY + 16
	goto d
}
func Fn1049(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, S, c, A, T, B, U, o, V, C, D, E, F, W, X, Y int32
	var Z, aa, p, ab, ac, G, q, e, k, ad, ae, af, d, r, H, I int32
	var s, J, ag, t, K, ah, ai, u, aj, ak, al, am, an, ao, v, L int32
	var h, w, x, ap, l, N, i, aq, y, z, O, P, f, n, ar, as int32
	var Q, g, at, au, av, aw, ax, R, ay int32
	_, _, _ = al, au, aw
	j = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	A = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != A {
		goto g
	}
	o = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 7 {
		goto h
	}
	C = 1
	D = 9
	E = o
	F = 6
i:
	m.StepsLeft = b - 1
	Fn2807(m, D, C, 0, F, E)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	m.StepsLeft = b - 1
	Z = Fn4431(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = j
	q = ab
	e = ac
	k = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ad&4 != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = ae
	r = af
	H = k
	I = e + 24
m:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 0 {
		goto c
	}
	if s == 10 {
		goto n
	}
	t = e
	K = s
o:
	switch K&255 - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	R = 0
	m.StepsLeft = b - 1
	Fn5906(m, R, 2, 8506140, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	G = d
	q = q - 1
	e = I
	k = H
	goto k
g:
	B = 1
	m.StepsLeft = b - 1
	Fn2806(m, B, B)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		C = j
		D = A
		E = j
		F = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
l:
	d = G
	r = k
	H = k + 1
	I = e + 16
	goto m
q:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	v = 4
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w <= 47 {
		goto s
	}
t:
	l = h + 16
	N = c + 28
	i = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = base.B2i32(aq == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(l+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		g = i
		goto b
	}
	O = x - y
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= z) != 0 {
		g = i
		goto b
	}
	f = z - 48
	n = y + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	if x == n {
		goto v
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	Q = (as - 48) & 255
	if 9 < uint32(Q) {
		g = i
		goto b
	}
	f = f*10 + Q
	n = n + 1
	goto u
p:
	if d != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	u = 4
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	al = Fn4467(m, aj, ak, c+8)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	t = J + 8
	K = ag
	goto o
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		u = 6
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	u = 262
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 != 0 {
		v = 6
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	v = 262
	goto e
d:
	m.StepsLeft = b - 1
	aw = Fn4453(m, L, h, c+8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
s:
	if w != 45 {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ap-58)&255) < 246 {
		goto d
	}
	goto t
x:
	if g == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	au = Fn4467(m, L, at, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	goto x
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ar == 45 {
		goto y
	}
	if f < 0 {
		g = i
		goto b
	}
z:
	g = 1
	goto b
y:
	if f-1 < 0 {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - f
	goto z
}
func Fn1107(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, l, aa, a8, ab, a9, ac, ba, ad, ae, af, ag, bb, j, c, bc int32
	var bd, be, bf, n, bg, bh, bi, ah, bj, ai, bk, aj, ak, o, bl, bm int32
	var C, al, D, bn, bo, bp, am, bq, an, br, ao, ap, p, bs, bt, E int32
	var aq, F, bu, bv, bw, ar, bx, as, by, at, au, q, bz, bA, G, av int32
	var bB, bC, f, bD, bE, bF, bG, aw, bH, ax, bI, ay, az, r, bJ, bK int32
	var H, aA, bL, g, aB, bM, bN, I, J, bO, aC, K, aD, s, t, bP int32
	var aE, bQ, bR, aF, L, aG, N, aH, aI, u, bS, bT, bU, aJ, bV, aK int32
	var bW, aL, aM, v, bX, bY, O, aN, e, P, Q, bZ, w, aO, k, b0 int32
	var R, S, aP, aQ, h, x, b1, b2, aR, i, y, b3, b4, b5, aS, b6 int32
	var aT, b7, aU, aV, z, b8, b9, T, aW, ca, cb, U, V, cc, aX, W int32
	var aY, A, B, cd, aZ, ce, cf, a0, X, a1, Y, a2, a3, a4 int32
	var d, a5, Z, a6 float64
	_, _ = bM, ca
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	aa = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a8 != aa {
		goto y
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba == 7 {
		goto z
	}
	ad = 6
	ae = aa
	af = l0 - -64
	ag = 9
A:
	m.StepsLeft = b - 1
	Fn2807(m, ag, ae, 0, ad, af)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
z:
	j = l0 + 48
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bc - 1 {
	case 0:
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
	default:
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8483445, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto a
y:
	ab = 2
	m.StepsLeft = b - 1
	Fn2806(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 == 0 {
		ac = 0
		ad = ac
		ae = ac
		af = 0
		ag = 1
		goto A
	}
b:
	m.StepsLeft = b
	return
G:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < P {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P <= 47 {
		goto I
	}
J:
	w = e + 16
	aO = l + 12
	k = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	R = base.B2i32(b0 == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(w+R))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(Q)) != 0 {
		i = k
		goto c
	}
	aP = Q - R
	aQ = 10
	if base.B2i32(aQ < aP)|base.B2i32(aP == aQ)&base.B2i32(51 <= S) != 0 {
		i = k
		goto c
	}
	h = S - 48
	x = R + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = h
	if Q == x {
		goto L
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+x))))
	aR = (b2 - 48) & 255
	if 9 < uint32(aR) {
		i = k
		goto c
	}
	h = h*10 + aR
	x = x + 1
	goto K
E:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bS&4 != 0 {
		goto M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = aK + (bW|u)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == -1 {
		goto e
	}
	v = aM + aK
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == bX {
		goto O
	}
P:
	aL = v + 12
	goto N
B:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8510010, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aB == 0 {
		goto Q
	}
	I = aB
R:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(J+(bO|I)<<2)))
	if aC == -1 {
		goto q
	}
	K = aC + J
	aD = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aD == g {
		N = K
		goto r
	}
	s = K
	t = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(bP != I) != 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aE != bQ {
		goto s
	}
	m.StepsLeft = b - 1
	bR = Fn6131(m, t+16, g+16, aE)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		N = s
		goto r
	}
s:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aF == -1 {
		goto q
	}
	L = aF + J
	aG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aG != g {
		s = L
		t = aG
		goto S
	}
	N = L
r:
	aH = N
T:
	if aH != 0 {
		goto U
	}
	aI = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	goto a
F:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto W
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto X
	}
	f = base.I32_trunc_sat_f64_s(d)
t:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(f)) == 0 {
		goto Y
	}
Z:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bE&4 != 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = ax + (bI|f)<<2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == -1 {
		goto f
	}
	r = az + ax
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if f == bJ {
		goto ac
	}
ad:
	ay = r + 12
	goto ab
C:
	F = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu&4 != 0 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = as + (by|F)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == -1 {
		goto g
	}
	q = au + as
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if F == bz {
		goto ag
	}
ah:
	at = q + 12
	goto af
D:
	D = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bn&4 != 0 {
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = an + (br|D)<<2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto h
	}
	p = ap + an
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if D == bs {
		goto ak
	}
al:
	ao = p + 12
	goto aj
H:
	m.StepsLeft = b - 1
	Fn2954(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg&4 != 0 {
		goto am
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = ai + (bk|n)<<2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto i
	}
	o = ak + ai
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if n == bl {
		goto ao
	}
ap:
	aj = o + 12
	goto an
aq:
	if C != 0 {
		goto ar
	}
	al = 2
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto a
j:
	goto aq
i:
	C = 0
	goto j
am:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bh) <= uint32(n) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = bi + n<<4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bj != 0 {
		C = ah
		goto j
	}
	goto i
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bm == 0 {
		C = o
		goto j
	}
	goto ap
ar:
	al = 3
	goto as
at:
	if E != 0 {
		goto au
	}
	aq = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	goto a
k:
	goto at
h:
	E = 0
	goto k
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bo) <= uint32(D) {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = bp + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bq != 0 {
		E = am
		goto k
	}
	goto h
ak:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bt == 0 {
		E = p
		goto k
	}
	goto al
au:
	aq = 3
	goto av
aw:
	if G != 0 {
		goto ax
	}
	av = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	goto a
l:
	goto aw
g:
	G = 0
	goto l
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bv) <= uint32(F) {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = bw + 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bx != 0 {
		G = ar
		goto l
	}
	goto g
ag:
	bA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bA == 0 {
		G = q
		goto l
	}
	goto ah
ax:
	av = 3
	goto ay
W:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	f = 0
	goto t
X:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	a5 = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), a5)), d)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto az
	}
	a6 = Z
aA:
	f = base.I32_trunc_sat_f64_u(a6)
	goto t
az:
	a6 = base.F64_add(base.F64_ceil(Z), a5)
	goto aA
Y:
	m.StepsLeft = b - 1
	Fn4346(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto Z
aB:
	if H != 0 {
		goto aC
	}
	aA = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	goto a
m:
	goto aB
f:
	H = 0
	goto m
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bF) <= uint32(f) {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = bG + f<<4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bH != 0 {
		H = aw
		goto m
	}
	goto f
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bK == 0 {
		H = r
		goto m
	}
	goto ad
aC:
	aA = 3
	goto aD
Q:
	m.StepsLeft = b - 1
	bM = Fn4509(m, g)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = bN
	goto R
q:
	aH = 0
	goto T
U:
	aI = 3
	goto V
aE:
	if O != 0 {
		goto aF
	}
	aN = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	goto a
n:
	goto aE
e:
	O = 0
	goto n
M:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bT) <= uint32(u) {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = bU + u<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bV != 0 {
		O = aJ
		goto n
	}
	goto e
O:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bY == 0 {
		O = v
		goto n
	}
	goto P
aF:
	aN = 3
	goto aG
u:
	if a3 != 0 {
		goto aH
	}
	a4 = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	goto a
d:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aW == 0 {
		goto aJ
	}
	U = aW
aK:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(V+(cc|U)<<2)))
	if aX == -1 {
		goto v
	}
	W = aX + V
	aY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aY == e {
		Y = W
		goto w
	}
	A = W
	B = aY
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(cd != U) != 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aZ != ce {
		goto x
	}
	m.StepsLeft = b - 1
	cf = Fn6131(m, B+16, e+16, aZ)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		Y = A
		goto w
	}
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a0 == -1 {
		goto v
	}
	X = a0 + V
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a1 != e {
		A = X
		B = a1
		goto aL
	}
	Y = X
w:
	a2 = Y
aM:
	a3 = a2
	goto u
I:
	if P != 45 {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((bZ-58)&255) < 246 {
		goto d
	}
	goto J
aN:
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b3&4 != 0 {
		goto aO
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = aT + (b7|y)<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == -1 {
		goto o
	}
	z = aV + aT
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if y == b8 {
		goto aQ
	}
aR:
	aU = z + 12
	goto aP
c:
	goto aN
L:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b1 == 45 {
		goto aS
	}
	if h < 0 {
		i = k
		goto c
	}
aT:
	i = 1
	goto c
aS:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0 - h
	goto aT
aU:
	a3 = T
	goto u
p:
	goto aU
o:
	T = 0
	goto p
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b4) <= uint32(y) {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = b5 + y<<4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if b6 != 0 {
		T = aS
		goto p
	}
	goto o
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b9 == 0 {
		T = z
		goto p
	}
	goto aR
aJ:
	m.StepsLeft = b - 1
	ca = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = cb
	goto aK
v:
	a2 = 0
	goto aM
aH:
	a4 = 3
	goto aI
}
func Fn1211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, r, F, s, G, t, k, H, u, v, I, J, w, x, y int32
	var z, K, L, l, i, N, c, O, P, A, n, e, j, o, B, Q int32
	var g, R, S, h, T, U, f, V, C, W, X, p, Y, q, D int32
	E = m.G0
	d = E - 16
	m.G0 = d
	r = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != r {
		goto h
	}
	k = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	I = Fn2829(m, k, d+12, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	w = v
	x = k
	y = 9
	z = 4
k:
	m.StepsLeft = b - 1
	Fn2807(m, y, w, 0, z, x)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if i == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	c = Fn4613(m, 2, i, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = 16
	n = c + A
	e = n
	j = P + A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != i+l+16 {
		goto n
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	g = e - n
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4611(m, c, g&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U & -513
	p = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = L
	goto c
h:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		t = 0
		w = t
		x = 0
		y = r
		z = t
		goto k
	}
a:
	m.StepsLeft = b
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	l = u
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	N = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
f:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(o)
	D = 1
	e = q + D
	j = j + D
	goto m
g:
	Y = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Y)
	q = e + 1
	goto f
o:
	if 4 <= uint32(o-91) {
		q = e
		goto f
	}
	goto g
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = o - 36
	if base.B2i32(27 < uint32(B))|base.B2i32(int32(1)<<(uint(B)%32)&134218993 == 0) != 0 {
		goto o
	}
	goto g
d:
	m.StepsLeft = b - 1
	f = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = g + 1
	if C != 0 {
		goto p
	}
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		p = f
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X - 1
	p = f
	goto e
p:
	base.MemoryCopy(m, f+16, n, C)
	goto q
}
func Fn1218(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, U, c, e, p, V, q, f, W, X, r, Y, Z, s, aa, t int32
	var g, ab, ac, u, ad, ae, h, af, ag, v, ah, ai, i, aj, w, x int32
	var ak, al, y, z, am, j, k, A, B, C, D, an, E, ao, F, G int32
	var H, I, J, K, L, ap, aq, N, l, O, n, o, ar, as, at, P int32
	var Q, R, S, au, av, T int32
	d = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) <= 2 {
		goto h
	}
	if e != 3 {
		goto i
	}
	g = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto j
	}
	u = 1
	m.StepsLeft = b - 1
	ad = Fn2829(m, g, c+8, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		j = g
		k = u
		goto c
	}
k:
	h = l0 - -64
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if af == 6 {
		goto l
	}
	v = 2
	m.StepsLeft = b - 1
	ah = Fn2829(m, h, c+4, v)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		j = h
		k = v
		goto c
	}
m:
	i = l0 + 80
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aj == 6 {
		goto n
	}
	w = 3
	x = c + 12
	m.StepsLeft = b - 1
	ak = Fn2829(m, i, x, w)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		j = i
		k = w
		goto c
	}
	y = x
o:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = z + 16
	O = 0
	n = am
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ar == 0 {
		goto q
	}
	if l == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if uint32(Q) < uint32(n) {
		goto s
	}
	R = n
t:
	m.StepsLeft = b - 1
	S = Fn1220(m, o, P+16, l, R)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	av = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if av&64 != 0 {
		goto u
	}
	T = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
w:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	N = 0
	l = N
	O = aq
	n = N
	goto p
d:
	m.StepsLeft = b - 1
	Fn2807(m, L, K, 0, I, J)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
e:
	I = H
	J = F
	K = G
	L = 9
	goto d
f:
	E = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 7 {
		goto w
	}
	F = E
	G = 2
	H = 6
	goto e
h:
	if e != 2 {
		goto x
	}
	f = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto y
	}
	r = 1
	m.StepsLeft = b - 1
	Y = Fn2829(m, f, c+8, r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	F = f
	G = r
	H = 4
	goto e
x:
	p = 2
	m.StepsLeft = b - 1
	Fn2806(m, p, p)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		q = 0
		I = q
		J = q
		K = d
		L = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
y:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	goto f
g:
	m.StepsLeft = b - 1
	Fn2807(m, D, C, 0, A, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	s = 3
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 0
	A = t
	B = t
	C = d
	D = 1
	goto g
c:
	A = 4
	B = j
	C = k
	D = 9
	goto g
j:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	goto k
l:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	goto m
n:
	y = i
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto b
r:
	m.StepsLeft = b - 1
	Fn1219(m, l1, o, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
s:
	R = Q
	goto t
u:
	T = 6
	goto v
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, at, bb, d, V, e, t, bc, au, u, W, v, bd, av, w, X int32
	var x, be, Y, y, Z, z, bf, aw, ax, g, h, q, ay, bg, A, aa int32
	var bh, az, aA, aB, aC, ab, aD, ac, l, n, B, aE, bi, aF, aG, ad int32
	var aH, aI, bj, aJ, C, ae, bk, bl, i, aK, bm, bn, bo, aL, aM, af int32
	var bp, bq, aN, ag, br, D, aO, aP, aQ, ah, bs, E, F, r, aR, bt int32
	var ai, c, G, aS, f, H, bu, aT, I, aj, J, bv, aU, K, ak, L int32
	var bw, al, N, am, O, bx, aV, aW, j, k, s, aX, by, P, an, bz int32
	var aY, aZ, a0, a1, ao, a2, ap, o, p, Q, a3, bA, a4, a5, R, aq int32
	var a6, a7, a8, a9, ba, S, T, ar, as, bB int32
	U = 0
	if l4 != 0 {
		goto k
	}
	aI = l0 + 16
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l1&255)+uint32(_consts[25]))))
	C = aI
	ae = U
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI+bj) <= uint32(C) {
		i = ae
		aK = aJ
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+uint32(_consts[25]))))
	C = C + 1
	ae = ae + base.B2i32(bl == aJ)
	goto l
e:
	if i == 0 {
		goto m
	}
	if l5 != 0 {
		goto n
	}
o:
	if l3 != 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aN = bq - i
	m.StepsLeft = a - 1
	ag = Fn4609(m, aN&-8+24)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ag))) = 94489280513
	D = ag
	aO = aN
r:
	*(*int32)(unsafe.Add(b, uint32(D)+12)) = aO
	aP = 16
	aQ = D + aP
	ah = l0 + aP
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	E = ah + bs
	if l4 == 0 {
		goto s
	}
	c = ah
	G = aQ
	aS = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = E - c
	H = 0
	if base.B2i32(c&3 == H)|base.B2i32(f == H) == H {
		goto u
	}
	j = c
	k = f
	s = base.B2i32(f != H)
c:
	if s == 0 {
		goto f
	}
	aX = l1 & 255
	by = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aX == by)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	a2 = j
	ap = k
w:
	if ap == 0 {
		goto f
	}
	o = a2
	p = ap
a:
	Q = o
	a3 = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if l1&255 == bA {
		goto y
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		Q = Q + a4
		a3 = a5
		goto x
	}
f:
	R = 0
z:
	if R != 0 {
		goto A
	}
	S = c
	T = G
B:
	if uint32(E) <= uint32(S) {
		as = T
		goto g
	}
	ar = E - S
	if ar != 0 {
		goto C
	}
D:
	as = ar + T
g:
	bB = 0
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bB)
	m.StepsLeft = a
	return D
k:
	at = l0 + 16
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = at
	V = U
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = at + bb - d
	t = 0
	if base.B2i32(d&3 == t)|base.B2i32(e == t) == t {
		goto F
	}
	g = d
	h = e
	q = base.B2i32(e != t)
d:
	if q == 0 {
		goto h
	}
	ay = l1 & 255
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bg)|base.B2i32(uint32(h) < 4) == 0 {
		goto G
	}
	aD = g
	ac = h
H:
	if ac == 0 {
		goto h
	}
	l = aD
	n = ac
b:
	B = l
	aE = n
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if l1&255 == bi {
		goto J
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		B = B + aF
		aE = aG
		goto I
	}
h:
	ad = 0
K:
	if ad == 0 {
		i = V
		aK = U
		goto e
	}
	aH = 1
	d = ad + aH
	V = V + aH
	goto E
F:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bc == l1&255 {
		goto L
	}
	au = 1
	u = e - au
	W = 0
	v = d + au
	if base.B2i32(v&3 == W)|base.B2i32(u == W) != 0 {
		g = v
		h = u
		q = base.B2i32(u != W)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bd == l1&255 {
		l = v
		n = u
		goto b
	}
	av = 2
	w = e - av
	X = 0
	x = d + av
	if base.B2i32(x&3 == X)|base.B2i32(w == X) != 0 {
		g = x
		h = w
		q = base.B2i32(w != X)
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if be == l1&255 {
		l = x
		n = w
		goto b
	}
	Y = 3
	y = e - Y
	Z = 0
	z = d + Y
	if base.B2i32(z&Y == Z)|base.B2i32(y == Z) != 0 {
		g = z
		h = y
		q = base.B2i32(y != Z)
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bf == l1&255 {
		l = z
		n = y
		goto b
	}
	aw = 4
	ax = e - aw
	g = d + aw
	h = ax
	q = base.B2i32(ax != 0)
	goto d
L:
	l = d
	n = e
	goto b
G:
	A = g
	aa = h
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = *(*int32)(unsafe.Add(b, uint32(A)))
	az = bh ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		l = A
		n = aa
		goto b
	}
	aB = 4
	aC = A + aB
	ab = aa - aB
	if 3 < uint32(ab) {
		A = aC
		aa = ab
		goto M
	}
	aD = aC
	ac = ab
	goto H
J:
	ad = B
	goto K
i:
	m.StepsLeft = a
	return l0
m:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if bm&64 != 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bn + 1
	goto i
n:
	bo = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = bo + i
	goto o
p:
	aL = l3 - 1
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	af = Fn4613(m, i, aL, aM&-8+24)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp == 0 {
		*(*int32)(unsafe.Add(b, uint32(af)+8)) = 0
		*(*int64)(unsafe.Add(b, uint32(af))) = 94489280513
		D = af
		aO = aM + aL*i
		goto r
	}
q:
	m.StepsLeft = a
	return 0
s:
	F = ah
	r = aQ
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(E) <= uint32(F) {
		as = r
		goto g
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[25]))))
	if bt == aK {
		goto O
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(aR)
	ai = 1
j:
	F = F + 1
	r = r + ai
	goto N
O:
	if l3 == 0 {
		ai = l3
		goto j
	}
	base.MemoryCopy(m, r, l2, l3)
	ai = l3
	goto j
u:
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bu == l1&255 {
		goto P
	}
	aT = 1
	I = f - aT
	aj = 0
	J = c + aT
	if base.B2i32(J&3 == aj)|base.B2i32(I == aj) != 0 {
		j = J
		k = I
		s = base.B2i32(I != aj)
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bv == l1&255 {
		o = J
		p = I
		goto a
	}
	aU = 2
	K = f - aU
	ak = 0
	L = c + aU
	if base.B2i32(L&3 == ak)|base.B2i32(K == ak) != 0 {
		j = L
		k = K
		s = base.B2i32(K != ak)
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bw == l1&255 {
		o = L
		p = K
		goto a
	}
	al = 3
	N = f - al
	am = 0
	O = c + al
	if base.B2i32(O&al == am)|base.B2i32(N == am) != 0 {
		j = O
		k = N
		s = base.B2i32(N != am)
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bx == l1&255 {
		o = O
		p = N
		goto a
	}
	aV = 4
	aW = f - aV
	j = c + aV
	k = aW
	s = base.B2i32(aW != 0)
	goto c
P:
	o = c
	p = f
	goto a
v:
	P = j
	an = k
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(P)))
	aY = bz ^ aX*16843009
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		o = P
		p = an
		goto a
	}
	a0 = 4
	a1 = P + a0
	ao = an - a0
	if 3 < uint32(ao) {
		P = a1
		an = ao
		goto Q
	}
	a2 = a1
	ap = ao
	goto w
y:
	R = Q
	goto z
A:
	aq = R - c
	if aq != 0 {
		goto R
	}
S:
	a6 = G + aq
	if l3 != 0 {
		goto T
	}
U:
	a7 = 1
	a8 = R + a7
	a9 = l3 + a6
	ba = aS - a7
	if ba != 0 {
		c = a8
		G = a9
		aS = ba
		goto t
	}
	S = a8
	T = a9
	goto B
R:
	base.MemoryCopy(m, G, c, aq)
	goto S
T:
	base.MemoryCopy(m, a6, l2, l3)
	goto U
C:
	base.MemoryCopy(m, T, S, ar)
	goto D
}
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, f, d, t, q, u, n, k, b, i, v, w, o, p, x, y int32
	var z, A, B, C, D, E, F, e, G, g, H, I, j, J, K, h int32
	var L, r, N, O, l int32
	s = m.G0
	f = s - 272
	m.G0 = f
	m.StepsLeft = c - 1
	d = Fn4613(m, 4, l1, 24)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = c - 1
	Fn1162(m, l2, l3, f+16)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	n = d + 16
	k = l0
	b = n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(l0+l1) {
		goto f
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
	g = b - n
	if uint32(q) <= uint32(g) {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	j = Fn4611(m, d, g&-8+24)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K & -513
	l = j
c:
	m.G0 = f + 272
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c
	return 0
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+(f+16)))))
	if v != 0 {
		goto h
	}
	p = b
i:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(i)
	e = p + 1
a:
	k = k + 1
	b = e
	goto e
j:
	switch i - 7 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = c - 1
	E = Fn399(m, o, 4, 8449596, f)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = E + o
	goto a
h:
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	o = b + 1
	if uint32((i-127)&255) <= 160 {
		goto j
	}
	p = o
	goto i
p:
	D = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	e = b + 2
	goto a
l:
	C = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	e = b + 2
	goto a
o:
	B = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	e = b + 2
	goto a
k:
	A = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = b + 2
	goto a
q:
	z = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	e = b + 2
	goto a
m:
	y = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	e = b + 2
	goto a
n:
	x = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(x)
	e = b + 2
	goto a
g:
	l = d
	goto c
d:
	m.StepsLeft = c - 1
	h = Fn4609(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	r = g + 1
	if r != 0 {
		goto r
	}
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		l = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O - 1
	l = h
	goto c
r:
	base.MemoryCopy(m, h+16, n, r)
	goto s
}
func Fn1345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, A, c, B, k, C, g, D, E, l, F, G, h, H, I, n int32
	var J, K, o, p, q, r, s, t, L, N, O, P, Q, R, S, T int32
	var u, U, V, i, W, e, X, Y, Z, aa, ab, ac, ad, ae, d, v int32
	var w, af, ag, x, ah, ai, aj, ak, y, al, am, an, ao, ap, aq, f int32
	var ar, as, z, at, au int32
	_ = ap
	j = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto e
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	F = Fn2829(m, g, c+12, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		o = g
		p = l
		goto g
	}
h:
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto i
	}
	n = 2
	m.StepsLeft = b - 1
	J = Fn2829(m, h, c+8, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	o = h
	p = n
g:
	q = 4
	r = o
	s = p
	t = 9
j:
	m.StepsLeft = b - 1
	Fn2807(m, t, s, 0, q, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	if T == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	i = Fn4618(m, 1, 8)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	Z = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	ab = Fn4452(m, Z, aa, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ar&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	z = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	k = 2
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		q = 0
		r = j
		s = j
		t = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	goto c
k:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8471865, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8471865, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	u = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u
	m.StepsLeft = b - 1
	Fn4429(m, u, 8, 450, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = m.G0
	d = ae - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	if v == 0 {
		goto s
	}
	y = v
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = 9198020
	m.StepsLeft = b - 1
	al = Fn4452(m, y, ad, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.G0 = d + 16
	if al != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ap = Fn4472(m, an, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	w = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = w
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	x = 0
	m.StepsLeft = b - 1
	Fn4429(m, w, ag+1, x, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn4484(m, ai, 11164924, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
	y = ak
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, ah, l, ai, j, n, o, e, J, aj, ak, K, al, am, p, an int32
	var q, r, s, L, ao, N, t, u, v, O, ap, w, P, f, g, c int32
	var aq, ar, as, at, au, av, Q, x, y, R, S, T, z, U, A, V int32
	var B, W, aw, X, ax, ay, C, az, D, E, h, Y, aA, F, G, H int32
	var Z, aB, k, I, d, aa, ab, ac, ad, ae, af, i int32
	if uint32(l1) < 8 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	l = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, ag, 8)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if l == 0 {
		goto d
	}
	j = 4
	n = l
	o = j
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	ak = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = ak
	K = 8
	switch e {
	case 0:
		w = l1
		P = K
		goto e
	case 1:
		goto k
	default:
		f = K
		g = e
	}
l:
	if base.B2i32(uint32(l1) < uint32(g))|base.B2i32(uint32(g) < uint32(f)) != 0 {
		i = j
		goto b
	}
	c = l3 + 4
	aq = *(*int32)(unsafe.Add(b, uint32(c)))
	if aq == 1635018093 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)))
	if ar == 1836345712 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)))
	if as == 1634562153 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)))
	if at == 1701868393 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)))
	if au == 1769498992 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)))
	if av != 1717924457 {
		goto m
	}
a:
	B = f | 4
	W = 1
n:
	if uint32(g) < uint32(B) {
		i = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+16)) = g - B
	aw = *(*int32)(unsafe.Add(b, uint32(l2)))
	X = aw + 1
	*(*int32)(unsafe.Add(b, uint32(l2))) = X
	if 4095 < uint32(X) {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = 0
	if W == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)))
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	C = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, ax, 4)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if C == 0 {
		i = 2
		goto b
	}
	D = C
	E = 1
	h = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = h
	F = C + 1
	G = 3
	H = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+12)) = H
	k = base.B2i32(h == 0)
	I = base.B2i32(uint32(h) < 2)
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 1836345712 {
		goto s
	}
	aa = k | base.B2i32(d != 1635018093)
t:
	if d == 1634562153 {
		goto u
	}
	ab = aa
v:
	if d == 1701868393 {
		goto w
	}
	ac = ab
x:
	if d == 1769498992 {
		goto y
	}
	ad = ac
z:
	if d == 1717924457 {
		goto A
	}
	ae = ad
B:
	if d == 1131967841 {
		goto C
	}
	af = ae
D:
	if af&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 1886089984
g:
	i = 0
b:
	m.StepsLeft = a
	return i
h:
	m.StepsLeft = a
	return 4
d:
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a
	return 0
j:
	J = 1
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	n = n + J
	o = o - J
	e = aj | e<<8
	goto i
f:
	m.StepsLeft = a
	return 3
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = w
	f = P
	g = w
	goto l
k:
	if uint32(l1) < 16 {
		i = j
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(l0)))
	am = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	p = m.T0[am].(func(*base.Module, int32, int32) int32)(m, al, 8)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if p == 0 {
		goto d
	}
	q = p
	r = 4
	s = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto F
	}
	if s != 0 {
		goto f
	}
	N = 4
	t = p + N
	u = N
	v = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u != 0 {
		goto H
	}
	w = v
	P = 16
	goto e
F:
	L = 1
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	q = q + L
	r = r - L
	s = ao | s<<8
	goto E
H:
	O = 1
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	t = t + O
	u = u - O
	v = ap | v<<8
	goto G
m:
	Q = 4
	x = c
	y = 8533502
	R = Q
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if S == T {
		goto J
	}
	A = S - T
K:
	if A != 0 {
		goto L
	}
	V = f | Q
M:
	B = V
	W = base.B2i32(A == 0)
	goto n
J:
	z = 1
	U = R - z
	if U != 0 {
		x = x + z
		y = y + z
		R = U
		goto I
	}
	A = 0
	goto K
L:
	V = f
	goto M
p:
	Y = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	D = D + Y
	E = E - Y
	h = aA | h<<8
	goto o
r:
	Z = 1
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	F = F + Z
	G = G - Z
	H = aB | H<<8
	goto q
s:
	aa = I
	goto t
u:
	ab = I
	goto v
w:
	ac = k
	goto x
y:
	ad = k
	goto z
A:
	ae = I
	goto B
C:
	af = k
	goto D
}
func Fn1398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, i, Z, aa, r, s, ab, t, ac, ad, j, ae, af, ag, ah int32
	var u, v, w, x, k, ai, y, aj, ak, z, d, l, e, c, A, al int32
	var B, am, C, D, E, an, F, ao, ap, G, H, I, aq, J, ar, K int32
	var L, N, as, O, at, P, Q, R, au, S, T, U, V, av, W, f int32
	var X, n, o, aw, q, p, ax, ay, g int32
	h = 0
	Y = m.G0
	i = Y - 16
	m.G0 = i
	m.StepsLeft = b - 1
	Z = Fn2385(m, l0, i+12, 4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 4 {
		g = h
		goto b
	}
	if l1 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ab
h:
	m.StepsLeft = b - 1
	ac = Fn2397(m, l0, t-8, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn4585(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn2385(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 2 {
		goto i
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 != u)))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 == u)))))
	x = (v | w<<8) * 12
	m.StepsLeft = b - 1
	k = Fn4611(m, j, x+6)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = x + 4
	m.StepsLeft = b - 1
	aj = Fn2385(m, l0, k+2, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == y {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = h
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 16711935
	t = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
	goto h
i:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = h
	goto b
j:
	z = 0
	d = z
	l = h
	e = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != w*3072+v*12 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = 0
	if base.B2i32(d == q)|base.B2i32(e == q) != 0 {
		g = q
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn4618(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	g = p
	goto b
l:
	c = l + k
	if l1 != 0 {
		goto m
	}
	A = 3
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if l1 != 0 {
		goto o
	}
	B = 2
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	C = c + 4
	D = c + 5
	if l1 != 0 {
		goto q
	}
	E = D
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l1 != 0 {
		goto s
	}
	F = C
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch an<<8 | ao - 1 {
	case 0, 5:
		goto u
	default:
		n = d
		o = e
	case 2:
		goto v
	case 3:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	}
d:
	d = n
	l = l + 12
	e = o
	goto k
m:
	A = 2
	goto n
o:
	B = 3
	goto p
c:
	X = am | al<<8
	switch X - 256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch X - 40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		n = d
		o = e
		goto d
	}
y:
	T = c + 10
	if l1 != 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	W = av
A:
	f = W
	goto c
w:
	P = c + 10
	if l1 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	S = au
C:
	f = S
	goto c
x:
	K = c + 10
	L = c + 11
	if l1 != 0 {
		goto D
	}
	N = L
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if l1 != 0 {
		goto F
	}
	O = K
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	f = base.I32_extend16_s(as<<8 | at)
	goto c
v:
	G = c + 10
	H = c + 11
	if l1 != 0 {
		goto H
	}
	I = H
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l1 != 0 {
		goto J
	}
	J = G
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f = aq<<8 | ar
	goto c
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	f = ap
	goto c
q:
	E = C
	goto r
s:
	F = D
	goto t
H:
	I = G
	goto I
J:
	J = H
	goto K
D:
	N = K
	goto E
F:
	O = L
	goto G
B:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	goto C
z:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 16711935
	W = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
	goto A
f:
	n = d
	o = f
	goto d
e:
	n = f
	o = e
	goto d
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, k, T, U, V, o, E, p, q, u, F, W, X, v, d int32
	var g, w, Y, Z, G, x, y, H, I, c, f, e, z, J, A, B int32
	var K, L, r, N, O, C, D, P, Q, R, aa, ab, h, i, j, l int32
	var n, ac, ad, s int32
	t = 0
	S = m.G0
	k = S + -8192
	m.G0 = k
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if T != 123 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if U != 125 {
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if V == 0 {
		goto e
	}
d:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if 123 == E {
		p = o
		goto i
	}
	if E != 0 {
		o = o + 2
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto e
	}
	q = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = q + k
	F = l0 + q
	if p != F {
		goto k
	}
	X = 0
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(X)
	v = p + 2
	d = v
	g = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch w - 123 {
	case 0:
		goto m
	case 1:
		l = d
		n = g
		goto b
	case 2:
		goto n
	default:
	}
	if w != 91 {
		goto o
	}
	G = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = G + 2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if y != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		G = x
		goto p
	}
	if y != 0 {
		goto s
	}
	I = d
t:
	l = I
	n = g
b:
	d = l + 2
	g = n
	goto l
c:
	m.G0 = k - -8192
	m.StepsLeft = a
	return s
e:
	m.StepsLeft = a - 1
	ac = Fn1407(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	s = ac
	goto c
k:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(W)
	q = q + 2
	goto j
n:
	if g == 0 {
		goto u
	}
	l = d
	n = g - 1
	goto b
m:
	l = d
	n = g + 1
	goto b
o:
	if w != 0 {
		l = d
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	Y = Fn1407(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		s = Y
		goto c
	}
f:
	m.StepsLeft = a
	return 0
q:
	H = base.B2i32(y != 93)
	goto r
s:
	I = x
	goto t
u:
	c = v
	f = v
	e = t
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(c) {
		goto w
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch z - 123 {
	case 0:
		goto x
	case 1:
		h = c
		i = f
		j = e
		goto a
	case 2:
		goto y
	default:
	}
	if z == 44 {
		goto z
	}
	if z != 91 {
		h = c
		i = f
		j = e
		goto a
	}
	J = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = J + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if B != 0 {
		goto B
	}
	K = 0
C:
	if K != 0 {
		J = A
		goto A
	}
	if B != 0 {
		goto D
	}
	L = c
E:
	h = L
	i = f
	j = e
a:
	c = h + 2
	f = i
	e = j
	goto v
w:
	s = 0
	goto c
g:
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = r + u
	O = r + f
	if uint32(c) <= uint32(O) {
		goto G
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	*(*uint16)(unsafe.Add(b, uint32(N))) = uint16(ab)
	r = r + 2
	goto F
z:
	if e != 0 {
		h = c
		i = f
		j = e
		goto a
	}
	goto g
y:
	if e == 0 {
		goto g
	}
	h = c
	i = f
	j = e - 1
	goto a
x:
	h = c
	i = f
	j = e + 1
	goto a
B:
	K = base.B2i32(B != 93)
	goto C
D:
	L = A
	goto E
H:
	h = c
	i = c + 2
	j = e
	goto a
G:
	C = N
	D = d + 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	Q = 2
	if P != 0 {
		C = C + Q
		D = D + Q
		goto I
	}
	m.StepsLeft = a - 1
	R = Fn1406(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	switch R + 3 {
	case 0, 3:
	default:
		s = R
		goto c
	}
J:
	goto H
	goto J
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, e, t, u, H, ac, n, ad, I, J, ae, af, ag, c, K int32
	var ah, o, ai, p, aj, q, ak, r, al, v, f, L, N, O, P, w int32
	var Q, R, S, x, T, U, am, i, V, W, X, d, y, an, ao, ap int32
	var z, aq, ar, Y, as, g, h, at, au, av, aw, ax, Z, ay, az, s int32
	var aA, j, aB, aC, aD, k, aE, aF, aG, aa, aH, aI, A, B, l, aJ int32
	var aK, aL, C, D, E, F, aM int32
	G = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	if l2 != 0 {
		goto i
	}
	t = 3
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) <= uint32(u-1) {
		goto k
	}
	n = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto l
	}
	J = 1
	m.StepsLeft = b - 1
	ae = Fn2829(m, n, e+12, J)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = ag
n:
	if c == 0 {
		goto f
	}
	K = 16
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c + K
	if o&3 == 0 {
		f = o
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		goto o
	}
	p = c + 17
	if p&3 == 0 {
		f = p
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aj == 0 {
		i = p
		goto d
	}
	q = c + 18
	if q&3 == 0 {
		f = q
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ak == 0 {
		i = q
		goto d
	}
	r = c + 19
	if r&3 == 0 {
		f = r
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if al == 0 {
		i = r
		goto d
	}
	v = c + 20
	if v&3 != 0 {
		i = v
		goto d
	}
	f = v
c:
	L = f - 5
	N = f - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	w = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = w
		goto p
	}
	S = P
	x = w
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if am != 0 {
		S = U
		x = x + T
		goto q
	}
	i = U
d:
	V = i - o
r:
	if ah == V {
		goto f
	}
	C = 9
	D = n
	E = 1
	F = K
g:
	m.StepsLeft = b - 1
	Fn2807(m, C, E, 0, F, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
i:
	t = 2
	goto j
k:
	H = 1
	m.StepsLeft = b - 1
	Fn2806(m, H, t)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		C = H
		D = 0
		E = G
		F = G
		goto g
	}
a:
	m.StepsLeft = b
	return
l:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	c = I
	goto n
m:
	C = 9
	D = n
	E = J
	F = 16
	goto g
f:
	if l2 != 0 {
		goto s
	}
	if u == 1 {
		goto t
	}
	W = 3
	X = 64
	d = l0 - -64
u:
	if uint32(W) <= uint32(u) {
		goto v
	}
	y = 0
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an == 0 {
		goto h
	}
	if d != 0 {
		goto x
	}
	aa = y
y:
	m.StepsLeft = b - 1
	aH = Fn1431(m, l2, c+16, 0, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	A = aa
	B = aH
z:
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aJ != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4338(m, l+8)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	goto b
o:
	V = 0
	goto r
x:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aq == 7 {
		goto B
	}
	m.StepsLeft = b - 1
	Z = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if az == 10 {
		goto C
	}
	j = d
D:
	m.StepsLeft = b - 1
	Fn4338(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	k = j
e:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	aF = Fn1431(m, 2, aE+16, k, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = y
	B = aF
	goto z
h:
	m.StepsLeft = b - 1
	Fn2813(m, 1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao != 0 {
		aa = 0
		goto y
	}
	goto h
s:
	W = 2
	X = 48
	d = 0
	goto u
v:
	y = l0 + X + 16
	goto w
B:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ar == 10 {
		goto E
	}
	g = z
	h = d
F:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(at) < 2 {
		k = h
		goto e
	}
	m.StepsLeft = b - 1
	au = Fn4449(m, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aw&64 != 0 {
		k = h
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax - 1
	k = h
	goto e
E:
	Y = z + 8
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = as
	h = Y
	goto F
G:
	m.StepsLeft = b - 1
	aC = Fn2903(m, s, Z)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == -1 {
		goto b
	}
	k = s + 8
	goto e
C:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aA != 0 {
		goto G
	}
	j = s + 8
	goto D
A:
	m.StepsLeft = b - 1
	Fn2897(m, l, B)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, Q, b, y, z, R, g, S, T, d, n, U, h, V, A, W int32
	var e, B, o, C, X, p, Y, q, Z, f, aa, ab, ac, D, E, i int32
	var ad, r, ae, af, F, s int32
	var G, ag, ah, ai, aj, H, ak, al, t, am, an, j, u, I, J, ao int64
	var ap, K, L, N, v, O, aq, P, k, w, x int64
	_, _, _, _ = R, U, aa, ad
	l = 0
	G = 0
	Q = m.G0
	b = Q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	m.StepsLeft = c - 1
	y = Fn5969(m, l0, 3, b+32)
	a = m.M
	c = m.StepsLeft
	z = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y | z
	m.StepsLeft = c - 1
	R = Fn5969(m, l0, z, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 52
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if l4 != 0 {
		goto g
	}
h:
	if g != 26 {
		goto i
	}
	if l1 != 0 {
		s = l
		goto c
	}
	if l2 != 0 {
		goto j
	}
	j = G
	u = G
	h = 0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = 12291
	A = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	B = -1
	if h == A {
		o = B
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	if 2147482 < uint64(I) {
		o = B
		goto d
	}
	J = 1000
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ap = base.I64_div_s(ao, J)
	o = base.I32_wrap_i64(I*J + ap)
d:
	m.StepsLeft = c - 1
	C = Fn5970(m, e+8, 1, o)
	a = m.M
	c = m.StepsLeft
	X = int32(*(*int16)(unsafe.Add(a, uint32(e)+14)))
	m.G0 = e + 16
	if 0 < C {
		goto k
	}
	p = C
l:
	if p < 0 {
		goto m
	}
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	ac = m.G0
	D = 32
	E = ac - D
	m.G0 = E
	*(*int32)(unsafe.Add(a, _consts[1])) = 50
	m.G0 = E + D
	i = -1
b:
	if l1 == 0 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l4 != 0 {
		goto q
	}
r:
	if r == 0 {
		s = i
		goto c
	}
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ae = Fn1483(m, r)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto s
	}
	F = ae
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
e:
	s = -1
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	goto h
i:
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	S = Fn1483(m, g)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		F = S
		goto t
	}
s:
	m.StepsLeft = c
	return 0
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	d = b + 56
	n = b + 72
	m.StepsLeft = c - 1
	U = Fn5974(m, d)
	a = m.M
	c = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	aj = *(*int64)(unsafe.Add(a, uint32(n)))
	H = ai + aj
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = *(*int64)(unsafe.Add(a, uint32(n)+8))
	t = ak + al
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	if 1000000 <= t {
		goto u
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(b)+64))
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	j = an
	u = am
	h = n
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = H + 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t - 1000000
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	i = 0
	goto b
k:
	p = X
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if Y != 27 {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	q = b + 40
	Z = m.G0
	f = Z - 16
	m.G0 = f
	if q != 0 {
		goto x
	}
y:
	m.G0 = f + 16
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if j == v {
		goto z
	}
	if j <= v {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	P = aq
A:
	k = u - P
	if k < 0 {
		goto B
	}
	w = k
C:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = j + k>>63 - v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	if 0 <= x {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w - 1000000
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x + 1
	goto a
w:
	i = -1
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = c - 1
	aa = Fn5983(m, 0, 1000, f+8)
	a = m.M
	c = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	L = 1000000000
	N = base.I64_div_u_s(K, L)
	*(*int64)(unsafe.Add(a, uint32(q))) = N
	ab = base.I32_div_u_s(base.I32_wrap_i64(K-N*L), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(ab)
	goto y
z:
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if O < u {
		P = O
		goto A
	}
	goto f
B:
	w = k + 1000000
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	i = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	m.StepsLeft = c - 1
	ad = Fn5969(m, l0, 4, b)
	a = m.M
	c = m.StepsLeft
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto r
}
func Fn1585(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, y, z, A, B, C, e, D, E, p, F, G, H, q, I int32
	var J, K, L, N, O, i, P, Q, R, S, T, U, g, V, r, W int32
	var s, X, Y, t, Z, aa, u, j, f, h, ab, ac, c, ad, ae, k int32
	var af, ag, ah, l, v, ai, aj, w, ak, al, am, n, an, ao, ap int32
	var aq, ar, as, x int64
	o = 0
	if base.B2i32(l0 == o)|base.B2i32(l1 == o) != 0 {
		goto b
	}
	d = 0
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	if y == d {
		e = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	if z == 0 {
		e = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if A == 0 {
		e = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if B == 0 {
		e = d
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	e = base.B2i32(C != 0)
c:
	if e != 1 {
		goto b
	}
	if l0 != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	D = Fn1514(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	p = 8
	m.StepsLeft = b - 1
	F = Fn1514(m, l0+p, l1+p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	q = 16
	m.StepsLeft = b - 1
	I = Fn1514(m, l0+q, l1+q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if L == 0 {
		goto l
	}
	N = 9206484
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	i = m.T0[O].(func(*base.Module, int32, int32) int32)(m, N, 4)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	if i == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if S == 0 {
		goto n
	}
	T = 9206484
	U = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	g = m.T0[U].(func(*base.Module, int32, int32) int32)(m, T, 16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if W != 0 {
		goto p
	}
	s = 32
	m.StepsLeft = b - 1
	X = Fn1514(m, l0+s, l1+s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
d:
	m.StepsLeft = b - 1
	Fn1578(m, l0, 7)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
h:
	base.MemoryFill(m, l0, int32(0), int32(84))
	goto i
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn1578(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn1578(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto o
f:
	t = 40
	m.StepsLeft = b - 1
	Z = Fn1514(m, l0+t, l1+t)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if u == 0 {
		goto q
	}
	j = 0
	f = 71
	h = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		l = f
		goto g
	}
	ab = 9206484
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, ab, 16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		n = f
		goto e
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ae == 0 {
		goto s
	}
	k = f
t:
	m.StepsLeft = b - 1
	af = Fn1514(m, c, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		n = k
		goto e
	}
	if j != 0 {
		goto u
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	j = c
	f = k
	h = ah
	goto r
p:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	goto f
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ao
	goto b
e:
	m.StepsLeft = b - 1
	Fn1578(m, l0, n)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	v = 56
	m.StepsLeft = b - 1
	ai = Fn1514(m, l0+v, l1+v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		n = l
		goto e
	}
	w = -64
	m.StepsLeft = b - 1
	ak = Fn1514(m, l0-w, l1-w)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1578(m, l0, l|16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	l = 71
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	k = f | 8
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	goto v
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, v, w, x, y, c, k, e, f, z, A, l, B, C, D int32
	var E, F, G, H, I, J, g, n, o, d, p, K, L, N, h, q int32
	var O, P, Q, R, S, T, i, r, s, U, V, t, W, X int32
	var Y, Z, aa, ab, ac, ad int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u - 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ad
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1617(m, S, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = l1
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	m.StepsLeft = b
	return k
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1617(m, x, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return w
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return k
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto m
	}
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aa
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1617(m, I, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = l1
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	m.StepsLeft = b
	return k
m:
	if f != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1617(m, C, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
r:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l1 == z {
		goto s
	}
	l = f
t:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = A
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1617(m, F, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = H
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	goto q
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1617(m, W, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	goto c
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = h
	if h == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = V
	goto e
h:
	d = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		d = p
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h != 0 {
		t = l1
		goto e
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1617(m, P, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = R
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	goto l
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ac, n, b, o, ad, ae, y, af, p, z, ag, ah, ai, A, e, q int32
	var r, aj, g, s, B, ak, C, D, E, al, F, am, G, t, an, ao int32
	var ap, H, h, f, i, aq, d, j, k, ar, I, J, K, l, L, u int32
	var v, as, w, N, O, P, at, Q, x, au, R, S, T, U, V, av int32
	var W, aw, X, Y, Z, ax, aa, ay, az, aA, ab int32
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = ac
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(n) {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(b) <= 127 {
		goto i
	}
	if b == 58853 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 65510 < uint32(b) {
		g = 65535
		goto a
	}
	if uint32(b) <= 40891 {
		goto k
	}
	if uint32(b) < 57344 {
		g = 65535
		goto a
	}
	if b == 65510 {
		g = 65535
		goto a
	}
	q = 11083792
	r = -114688
e:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(r+(q+b<<1)))))
	g = aj
a:
	s = g & 65535
	if s != 65535 {
		goto l
	}
	if uint32(A) < uint32(e+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 0
	if b != 59335 {
		goto m
	}
	w = 7457
n:
	N = 12600
	O = base.I32_div_u_s(w, N)
	P = 127
	at = O - P
	*(*uint8)(unsafe.Add(a, uint32(ap+e))) = uint8(at)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q + x
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = w - O*N
	S = 65535
	T = 1260
	U = base.I32_div_u_s(R&S, T)
	V = 48
	av = U | V
	*(*uint8)(unsafe.Add(a, uint32(Q+au))) = uint8(av)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + x
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = R - U*T
	Y = 10
	Z = base.I32_div_u_s(X&S, Y)
	ax = Z - P
	*(*uint8)(unsafe.Add(a, uint32(W+aw))) = uint8(ax)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = X - Z*Y | V
	*(*uint8)(unsafe.Add(a, uint32(aa+ay))) = uint8(az)
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aA + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	n = ab
	goto g
o:
	m.StepsLeft = c
	return 15
h:
	m.StepsLeft = c
	return 0
b:
	goto o
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == ad {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ae+o))) = uint8(b)
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(af) < uint32(p+z) {
		goto b
	}
	if p != 0 {
		goto q
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + ai
	goto c
p:
	m.StepsLeft = c
	return 1
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+z, y, p)
	goto r
k:
	if uint32(b-164) < 942 {
		goto s
	}
	if uint32(b) <= 7742 {
		g = 65535
		goto a
	}
	q = 11017488
	r = -15486
	goto e
s:
	q = 11015600
	r = -328
	goto e
l:
	if uint32(A) < uint32(e+2) {
		goto b
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 65535
	D = 190
	E = base.I32_div_u_s(s&C, D)
	al = E - 127
	*(*uint8)(unsafe.Add(a, uint32(ak+e))) = uint8(al)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + B
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = F + am
	t = s - E*D
	if !(uint32(t&C) <= 62) {
		ao = t + 65
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
		goto c
	}
	an = t | 64
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(an)
	goto c
m:
	h = 207
	f = H
	i = H
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) <= uint32(i) {
		goto t
	}
	d = int32(uint32(h-i)>>1) + i
	j = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[34])))
	if uint32(j) < uint32(b) {
		goto u
	}
	if uint32(b) < uint32(j) {
		goto v
	}
	I = d
	J = j
w:
	u = J
	v = I
f:
	as = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[35])))
	w = as + b - u
	goto n
v:
	K = 0
	l = d - 1
	if l == K {
		h = K
		f = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[34])))
	if uint32(b) < uint32(L) {
		h = l
		f = d
		goto d
	}
	u = L
	v = l
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[34])))
	I = f
	J = aq
	goto w
u:
	k = d + 1
	if uint32(h) <= uint32(k) {
		f = d
		i = k
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[34])))
	if uint32(ar) <= uint32(b) {
		f = d
		i = k
		goto d
	}
	u = j
	v = d
	goto f
}
func Fn1866(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aQ, d, X, aR, aS, aT, F, t, Y, Z, aU, aV, u, aa, aW int32
	var aX, aY, aZ, a0, f, a1, n, a2, v, a3, w, a4, ab, x, a5, G int32
	var i, ac, ad, ae, af, H, ag, ah, ai, I, aj, ak, a6, o, j, p int32
	var a7, al, am, a8, a9, an, ba, c, y, bb, ao, bc, ap, aq, bd, be int32
	var z, bf, A, bg, B, bh, ar, C, bi, J, k, as, at, au, av, K int32
	var aw, ax, ay, L, az, aA, bj, q, D, aB, e, N, r, g, aC, bk int32
	var bl, bm, bn, bo, bp, bq, br, h, aD, l, bs, aE, O, bt, aF, P int32
	var bu, aG, Q, bv, aH, R, bw, aI, S, bx, aJ, aK, by, T, aL, bz int32
	var aM, aN, E, bA, U, bB, bC, V, bD, s, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aO, aP int32
	_, _, _ = aX, bG, bT
	W = 0
	aQ = m.G0
	d = aQ - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	if X != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	aP = W
r:
	m.G0 = d + 48
	m.StepsLeft = b
	return aP
s:
	m.StepsLeft = b - 1
	aS = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	F = W
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Y != 0 {
		goto u
	}
	u = 0
v:
	if u == 0 {
		aP = F
		goto r
	}
	aa = d + 32
	aW = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	aX = Fn2846(m, aa, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[37]))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = m.G0
	n = a1 - 16
	m.G0 = n
	if f&3 == 0 {
		i = f
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a2 == 0 {
		goto w
	}
	v = f + 1
	if v&3 == 0 {
		i = v
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a3 == 0 {
		o = v
		goto c
	}
	w = f + 2
	if w&3 == 0 {
		i = w
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a4 == 0 {
		o = w
		goto c
	}
	ab = 3
	x = f + ab
	if x&ab == 0 {
		i = x
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a5 == 0 {
		o = x
		goto c
	}
	G = f + 4
	if G&3 != 0 {
		o = G
		goto c
	}
	i = G
b:
	ac = i - 5
	ad = i - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	H = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = H
		goto x
	}
	ai = af
	I = H
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a6 != 0 {
		ai = ak
		I = I + aj
		goto y
	}
	o = ak
c:
	j = o - f
z:
	m.StepsLeft = b - 1
	p = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 22
	al = p + 16
	if j != 0 {
		goto A
	}
B:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(j+al))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	m.StepsLeft = b - 1
	Fn2908(m, aZ, a0, 8398061, 7, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.G0 = n + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	an = a9 << 2
	ba = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ba
	c = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39])))
	y = *(*int32)(unsafe.Add(a, _consts[40]))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	if bb&1 == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if ao == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, _consts[41]))
	ap = *(*int32)(unsafe.Add(a, uint32(bc+ao)))
	if ap != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bd = Fn2839(m, y)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	z = bd
h:
	if c&3 == 0 {
		k = c
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bf == 0 {
		goto E
	}
	A = c + 1
	if A&3 == 0 {
		k = A
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bg == 0 {
		q = A
		goto e
	}
	B = c + 2
	if B&3 == 0 {
		k = B
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bh == 0 {
		q = B
		goto e
	}
	ar = 3
	C = c + ar
	if C&ar == 0 {
		k = C
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bi == 0 {
		q = C
		goto e
	}
	J = c + 4
	if J&3 != 0 {
		q = J
		goto e
	}
	k = J
d:
	as = k - 5
	at = k - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	K = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = K
		goto F
	}
	ay = av
	L = K
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bj != 0 {
		ay = aA
		L = L + az
		goto G
	}
	q = aA
e:
	D = q - c
H:
	aB = 0
	e = 5381
	N = aB
	r = aB
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + N
	aC = D + r
	if 8 <= uint32(aC) {
		goto J
	}
	l = c - r
	switch aC - 1 {
	case 0:
		goto K
	case 1:
		aI = e
		S = l
		goto i
	case 2:
		goto L
	case 3:
		aG = e
		Q = l
		goto j
	case 4:
		goto M
	case 5:
		aE = e
		O = l
		goto k
	case 6:
		goto N
	default:
		T = e
	}
O:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aM = aL + (bz|T)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == -1 {
		goto Q
	}
	E = aN + aL
	bA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bA != T|-2147483648 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if U == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bB != D {
		goto f
	}
	m.StepsLeft = b - 1
	bC = Fn6131(m, U+16, c, D)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		V = E
		goto l
	}
f:
	aM = E + 12
	goto P
p:
	aR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aR != 0 {
		goto s
	}
	goto q
a:
	m.StepsLeft = b
	return 0
u:
	Z = Y - 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = aU + aV*Z
	goto v
w:
	j = 0
	goto z
A:
	base.MemoryCopy(m, al, f, j)
	goto B
g:
	z = y + 128
	goto h
C:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq != 0 {
		z = aq
		goto h
	}
	goto D
E:
	D = 0
	goto H
R:
	if V != 0 {
		goto S
	}
	s = 0
T:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bE == 11 {
		goto U
	}
V:
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[37]))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	m.StepsLeft = b - 1
	Fn2907(m, bJ, bK, bM, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[37]))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn2908(m, bO, bP, 8482488, 7, d+16)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bT = Fn4465(m, bS, aa)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bR == 3 {
		goto W
	}
	aO = F
X:
	F = aO
	goto t
J:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	h = 33
	aD = 8
	e = bk + (bl+(bm+(bn+(bo+(bp+(bq+(br+e*h)*h)*h)*h)*h)*h)*h)*h
	N = N + aD
	r = r - aD
	goto I
m:
	by = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	T = by + aJ*33
	goto O
i:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aJ = bx + aI*33
	aK = S + 1
	goto m
n:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aI = bw + aH*33
	S = R + 1
	goto i
j:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aH = bv + aG*33
	R = Q + 1
	goto n
o:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aG = bu + aF*33
	Q = P + 1
	goto j
k:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aF = bt + aE*33
	P = O + 1
	goto o
N:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aE = bs + e*33
	O = c - r + 1
	goto k
K:
	aJ = e
	aK = l
	goto m
L:
	aH = e
	R = l
	goto n
M:
	aF = e
	P = l
	goto o
l:
	goto R
Q:
	V = 0
	goto l
S:
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	s = bD
	goto T
U:
	bF = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	bG = Fn4107(m, s, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto V
W:
	aO = c
	goto X
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, y, c, d, z, A, B, j, C, D, p, E, q, F, G, r int32
	var H, e, I, J, K, h, f, L, N, O, s, t, u, P, l, Q int32
	var R, S, T, U, V, W, X, Y, Z, i, v, aa, ab, w, ac, ad int32
	var ae, n, af, ag, ah, k, ai, x, aj, o int32
	_, _, _ = A, Y, ad
	g = 0
	y = m.G0
	c = y - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+584)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+576)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+572)) = g
	*(*uint8)(unsafe.Add(b, uint32(c)+48)) = uint8(g)
	m.StepsLeft = a - 1
	d = Fn1973(m, l0, l1, l3, l5, c+588, c+584, c+580, c+576)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		i = g
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn2389(m, d, 8581268, 8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn1974(m, d, c+48)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if uint32(j-300) < 4294967196 {
		i = j
		goto b
	}
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+48)) = uint8(D)
	m.StepsLeft = a - 1
	p = Fn1975(m, d, c+32, c+572)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p == 0 {
		i = j
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+572))
	if q == 0 {
		goto g
	}
	r = q
h:
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e))) = r
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = p
	m.StepsLeft = a - 1
	I = Fn4526(m, e+12, 8512707, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(e)+12))
	h = 0
	m.StepsLeft = a - 1
	f = Fn528(m, K, I, 8, 2, h, h, h, h, h)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn4610(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = e + 16
	if f == 0 {
		i = j
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+584))
	t = *(*int32)(unsafe.Add(b, uint32(s)+20))
	if t != 0 {
		goto i
	}
	u = 8556314
j:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581003, c+16)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1974(m, d, c+48)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.B2i32(l != 150)&base.B2i32(l != 125) == 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Y = Fn2379(m, f, 3)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = l
b:
	v = *(*int32)(unsafe.Add(b, uint32(c)+584))
	if v != 0 {
		goto m
	}
n:
	if d != 0 {
		goto o
	}
c:
	n = 0
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	if af == n {
		o = n
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 48
	m.StepsLeft = a - 1
	Fn2375(m, l0, l3, 8429251, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = n
d:
	m.G0 = c + 592
	m.StepsLeft = a
	return o
e:
	m.StepsLeft = a - 1
	Fn1902(m, s)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn4586(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(k))) = f
	m.StepsLeft = a - 1
	x = Fn2377(m, 10114288, k, 0, l2)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		*(*int32)(unsafe.Add(b, uint32(k)+8)) = x
		o = x
		goto d
	}
a:
	m.StepsLeft = a
	return 0
g:
	F = *(*int32)(unsafe.Add(b, uint32(c)+584))
	G = *(*int32)(unsafe.Add(b, uint32(F)+12))
	r = G + 16
	goto h
i:
	u = t + 16
	goto j
k:
	m.StepsLeft = a - 1
	Fn2416(m, f, l5)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+576))
	if S == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	T = Fn529(m, f, 57, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn2375(m, l0, l3, 8491947, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
p:
	m.StepsLeft = a - 1
	V = Fn530(m, f, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto e
	}
	goto q
m:
	m.StepsLeft = a - 1
	Fn1902(m, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	if l5 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l5)))
	if ab == 0 {
		goto f
	}
	w = 0
	m.StepsLeft = a - 1
	Fn2384(m, l5, 9, 2, c+48, i, w, w)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	ad = Fn2379(m, d, 3)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aW, d, B, ac, aX, k, ad, ae, af, aY, ag, q, C, D, ah int32
	var aZ, E, a0, ai, aj, ak, a1, F, al, a2, a3, r, a4, s, a5, am int32
	var t, a6, G, i, an, ao, ap, aq, H, ar, as, at, I, au, av, a7 int32
	var l, aw, f, a8, a9, u, ba, v, bb, ax, w, bc, J, j, ay, az int32
	var aA, aB, K, aC, aD, aE, L, aF, aG, bd, n, aH, g, be, x, y int32
	var N, bf, aI, O, P, Q, aJ, aK, aL, R, aM, S, z, A, T, bg int32
	var aN, U, V, W, aO, aP, aQ, X, aR, Y, Z, aa, aS, bh, bi, o int32
	var h, bj, bk, aT, bl, bm, bn, aU, bo, bp, bq, br, bs, aV, bt, bu int32
	var bv, bw, bx, by, bz, e, bA, bB, ab, bC, bD, p int32
	_, _ = by, bC
	c = 0
	aW = m.G0
	d = aW - 608
	m.G0 = d
	if l4 == c {
		k = c
		goto i
	}
	m.StepsLeft = a - 1
	B = Fn2419(m, l4, 8446972, 8415514)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		k = c
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(B)+8)))
	if ac == 1 {
		k = c
		goto i
	}
	if ac != 6 {
		q = c
		goto p
	}
	aX = *(*int32)(unsafe.Add(b, uint32(B)))
	k = aX
i:
	if k == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	ae = Fn4428(m, 11247028, k)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto j
	}
	af = ae
r:
	aY = *(*int32)(unsafe.Add(b, uint32(af)))
	ag = aY
s:
	q = ag
p:
	if q == 0 {
		goto t
	}
	if l1&3 == 0 {
		i = l1
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if a3 == 0 {
		goto u
	}
	r = l1 + 1
	if r&3 == 0 {
		i = r
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a4 == 0 {
		l = r
		goto d
	}
	s = l1 + 2
	if s&3 == 0 {
		i = s
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a5 == 0 {
		l = s
		goto d
	}
	am = 3
	t = l1 + am
	if t&am == 0 {
		i = t
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if a6 == 0 {
		l = t
		goto d
	}
	G = l1 + 4
	if G&3 != 0 {
		l = G
		goto d
	}
	i = G
c:
	an = i - 5
	ao = i - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = 4
	aq = an + ap
	H = ao + ap
	ar = *(*int32)(unsafe.Add(b, uint32(H)))
	as = -2139062144
	if (16843008-ar|ar)&as == as {
		an = aq
		ao = H
		goto v
	}
	at = aq
	I = H
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = 1
	av = at + au
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if a7 != 0 {
		at = av
		I = I + au
		goto w
	}
	l = av
d:
	aw = l - l1
x:
	m.StepsLeft = a - 1
	f = Fn1901(m, q, l1, aw)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if f == 0 {
		p = c
		goto e
	}
	if l2&3 == 0 {
		j = l2
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if a9 == 0 {
		goto y
	}
	u = l2 + 1
	if u&3 == 0 {
		j = u
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ba == 0 {
		n = u
		goto g
	}
	v = l2 + 2
	if v&3 == 0 {
		j = v
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bb == 0 {
		n = v
		goto g
	}
	ax = 3
	w = l2 + ax
	if w&ax == 0 {
		j = w
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bc == 0 {
		n = w
		goto g
	}
	J = l2 + 4
	if J&3 != 0 {
		n = J
		goto g
	}
	j = J
f:
	ay = j - 5
	az = j - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 4
	aB = ay + aA
	K = az + aA
	aC = *(*int32)(unsafe.Add(b, uint32(K)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = K
		goto z
	}
	aE = aB
	L = K
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = 1
	aG = aE + aF
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bd != 0 {
		aE = aG
		L = L + aF
		goto A
	}
	n = aG
g:
	aH = n - l2
B:
	m.StepsLeft = a - 1
	g = Fn1901(m, q, l2, aH)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == 0 {
		e = c
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y == 0 {
		e = c
		goto b
	}
	if x != y {
		goto C
	}
D:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if z == 0 {
		e = c
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if A == 0 {
		e = c
		goto b
	}
	if z != A {
		goto E
	}
F:
	Z = *(*int32)(unsafe.Add(b, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(b, uint32(g)+16))
	aS = 0
	if base.B2i32(base.B2i32(Z == aa)|base.B2i32(Z*aa == aS) == aS)&base.B2i32(Z+aa != 21) != 0 {
		e = c
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if bh == 0 {
		e = c
		goto b
	}
	bi = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if bi == 0 {
		e = c
		goto b
	}
	o = 0
	m.StepsLeft = a - 1
	h = Fn1973(m, l0, l1, o, l4, o, o, o, o)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if h == 0 {
		goto G
	}
	bm = *(*int32)(unsafe.Add(b, uint32(f)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = bm + 16
	m.StepsLeft = a - 1
	Fn2396(m, h, 8581023, d+80)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aU = d + 96
	m.StepsLeft = a - 1
	bo = Fn1974(m, h, aU)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if uint32(bo-400) <= 4294967195 {
		goto H
	}
	br = *(*int32)(unsafe.Add(b, uint32(g)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = br + 16
	m.StepsLeft = a - 1
	Fn2396(m, h, 8581043, d - -64)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aV = d + 96
	m.StepsLeft = a - 1
	bt = Fn1974(m, h, aV)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if uint32(bt-300) <= 4294967195 {
		goto I
	}
	m.StepsLeft = a - 1
	Fn1902(m, f)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1902(m, g)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	by = Fn2379(m, h, 3)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	p = 1
e:
	m.G0 = d + 608
	m.StepsLeft = a
	return p
j:
	ag = 0
	goto s
q:
	m.StepsLeft = a - 1
	ad = Fn4426(m, 11247028, 8463123, 9)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		af = ad
		goto r
	}
	goto j
t:
	C = 0
	D = *(*int32)(unsafe.Add(b, _consts[23]))
	if D == C {
		F = C
		goto k
	}
	ah = *(*int32)(unsafe.Add(b, uint32(D)+12))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if aZ == 1 {
		ak = ah
		goto l
	}
	m.StepsLeft = a - 1
	E = Fn4095(m, D)
	b = m.M
	a = m.StepsLeft
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	switch a0 - 1 {
	case 0:
		ak = E
		goto l
	case 1:
		goto J
	default:
		F = C
	}
k:
	al = F
K:
	*(*int32)(unsafe.Add(b, uint32(d))) = al
	m.StepsLeft = a - 1
	Fn4555(m, 8451344, d)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	p = c
	goto e
l:
	a1 = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	F = a1 + 16
	goto k
J:
	ai = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if ai != 0 {
		goto L
	}
	aj = 8456567
M:
	al = aj
	goto K
L:
	aj = ai + 16
	goto M
a:
	m.StepsLeft = a
	return 0
u:
	aw = 0
	goto x
b:
	m.StepsLeft = a - 1
	Fn1902(m, f)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if g != 0 {
		goto N
	}
m:
	ab = 0
	if e == ab {
		p = ab
		goto e
	}
	m.StepsLeft = a - 1
	bC = Fn2379(m, e, 3)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = ab
	goto e
y:
	aH = 0
	goto B
C:
	N = *(*int32)(unsafe.Add(b, uint32(x)+12))
	bf = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if N != bf {
		e = c
		goto b
	}
	aI = 16
	O = 0
	if N == O {
		S = O
		goto n
	}
	P = x + aI
	Q = y + aI
	aJ = N
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if aK == aL {
		goto P
	}
	S = aK - aL
n:
	if S != 0 {
		e = c
		goto b
	}
	goto D
P:
	R = 1
	aM = aJ - R
	if aM != 0 {
		P = P + R
		Q = Q + R
		aJ = aM
		goto O
	}
	S = O
	goto n
E:
	T = *(*int32)(unsafe.Add(b, uint32(z)+12))
	bg = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if T != bg {
		e = c
		goto b
	}
	aN = 16
	U = 0
	if T == U {
		Y = U
		goto o
	}
	V = z + aN
	W = A + aN
	aO = T
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aP == aQ {
		goto R
	}
	Y = aP - aQ
o:
	if Y != 0 {
		e = c
		goto b
	}
	goto F
R:
	X = 1
	aR = aO - X
	if aR != 0 {
		V = V + X
		W = W + X
		aO = aR
		goto Q
	}
	Y = U
	goto o
G:
	if l3&8 == 0 {
		e = c
		goto b
	}
	bk = *(*int32)(unsafe.Add(b, uint32(f)+12))
	aT = 16
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = bk + aT
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8430553, d+aT)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = c
	goto b
h:
	e = h
	goto b
H:
	if l3&8 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = aU
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8434347, d+32)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto h
I:
	if l3&8 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = aV
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8434347, d+48)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto h
N:
	m.StepsLeft = a - 1
	Fn1902(m, g)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, A, c, d, B, l, n, s, C, t, D, o, E, F, u, G int32
	var H, I, J, e, K, L, N, O, h, P, Q, v, R, S, T, U int32
	var w, V, x, W, p, X, f, i, Y, Z, aa, ab, y, j, ac, ad int32
	var q, k, ae, z, af, ag, ah, r int32
	_, _ = E, ag
	g = 0
	A = m.G0
	c = A - 624
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+620)) = g
	m.StepsLeft = a - 1
	d = Fn1973(m, l0, l1, g, l4, g, c+620, g, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+620))
	n = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if n != 0 {
		goto g
	}
	if l3&8 == 0 {
		goto d
	}
	s = 8431282
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, s, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)+620))
	if t != 0 {
		goto i
	}
j:
	o = 0
	if d == o {
		r = o
		goto e
	}
	m.StepsLeft = a - 1
	E = Fn2379(m, d, 3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = o
e:
	m.G0 = c + 624
	m.StepsLeft = a
	return r
g:
	u = n + 16
	if l3&1 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	e = Fn4620(m, u, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l)+20))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn6144(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn6132(m, e, 47, O+1)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto m
	}
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if Q != 0 {
		goto n
	}
	v = 8556314
o:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = v
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581083, c+80)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn1974(m, d, c+96)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 99 < uint32(S-200) {
		goto l
	}
	U = 47
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(U)
	w = h
p:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if V != 0 {
		goto q
	}
	x = 8556314
r:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = x
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581101, c - -64)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn1974(m, d, c+96)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 99 < uint32(p-200) {
		k = p
		goto b
	}
	f = w
	i = p
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == e+N {
		k = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if Y != 0 {
		q = i
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	if Z == 0 {
		q = i
		goto c
	}
	aa = 47
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(aa)
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = e
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581101, c+48)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = c + 96
	m.StepsLeft = a - 1
	j = Fn1974(m, d, y)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 4294967195 < uint32(j-300) {
		q = j
		goto c
	}
	if l3&8 == 0 {
		k = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = y
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8435481, c+32)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = j
b:
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = k
t:
	m.StepsLeft = a - 1
	Fn1902(m, l)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn2379(m, d, 3)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		r = base.B2i32(uint32(z-200) < 100)
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	if l3&8 == 0 {
		goto d
	}
	s = 8430553
	goto h
i:
	m.StepsLeft = a - 1
	Fn1902(m, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	m.StepsLeft = a - 1
	Fn2396(m, d, 8581101, c+16)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn1974(m, d, c+96)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	z = H
	goto t
m:
	w = e
	goto p
n:
	v = e
	goto o
q:
	x = e
	goto r
c:
	f = f + 1
	i = q
	goto s
}
func Fn2030(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, G, s, H, j, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, t, c, Y, f, Z, k, aa, l, ab, n, ac int32
	var o, d, u, v, w, x, p, y, z, A, q, B, C, ad, g, e int32
	var h, ae, D, af, ag, ah, ai, aj, E, ak, al, r, am, an, ao, ap int32
	var aq, ar int32
	F = m.G0
	i = F - 16
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 1 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch J - 1 {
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
	}
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	j = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	E = Fn4488(m, 11252012, aj)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	r = al
o:
	if r != 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+188))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = *(*int32)(unsafe.Add(a, uint32(X)+16))
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if Y&4 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
k:
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+180))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto a
j:
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+116))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	goto a
i:
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	goto a
h:
	P = *(*int32)(unsafe.Add(a, _consts[22]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	goto a
g:
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+208))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto a
f:
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+244))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto a
q:
	f = c + 16
	if f&3 == 0 {
		d = f
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Z == 0 {
		goto s
	}
	k = c + 17
	if k&3 == 0 {
		d = k
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aa == 0 {
		g = k
		goto c
	}
	l = c + 18
	if l&3 == 0 {
		d = l
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 0 {
		g = l
		goto c
	}
	n = c + 19
	if n&3 == 0 {
		d = n
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ac == 0 {
		g = n
		goto c
	}
	o = c + 20
	if o&3 != 0 {
		g = o
		goto c
	}
	d = o
b:
	u = d - 5
	v = d - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	p = v + w
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = p
		goto t
	}
	A = x
	q = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 0 {
		A = C
		q = q + B
		goto u
	}
	g = C
c:
	e = g - f
v:
	m.StepsLeft = b - 1
	h = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = h + 16
	if e != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(af)
	goto a
s:
	e = 0
	goto v
w:
	base.MemoryCopy(m, D, f, e)
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
n:
	r = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	m.StepsLeft = b - 1
	am = Fn4528(m, 0, 8560078, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto a
}
func Fn2032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, I, d, q, r, s, J, k, K, t, u, L, N, v, w, x int32
	var y, O, P, e, l, z, Q, R, S, A, h, f, c, n, o, i int32
	var B, C, T, D, j, E, F, U, g, V, W, G, H, X, Y, Z int32
	var aa, ab int32
	p = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	q = 10
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto e
	}
	if r == 1 {
		e = q
		goto c
	}
	k = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto f
	}
	u = 2
	m.StepsLeft = b - 1
	L = Fn2822(m, k, d+12, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	v = 9
	w = k
	x = u
h:
	y = 0
	m.StepsLeft = b - 1
	Fn2807(m, v, x, y, y, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if base.B2i32(z == 6)&base.B2i32(e != 10) == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if e&-3 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	n = -2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	B = 0
	if base.B2i32(base.B2i32(i == 32)|base.B2i32(uint32(base.I32_extend8_s(i)-9) < 5) == B)|base.B2i32(c == f) == B {
		goto k
	}
	if uint32(f-c) < 3 {
		goto b
	}
	switch i - 43 {
	case 0, 2:
		goto l
	default:
		D = i
		j = p
		E = 1
	}
m:
	if D&255 != 48 {
		goto b
	}
	F = h + j + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(F+17))))
	if U|32 != 98 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn4609(m, c^-1+f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if E == 0 {
		goto n
	}
o:
	G = f - j - c - 2
	if G != 0 {
		goto p
	}
q:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+n))) = uint8(H)
	m.StepsLeft = b - 1
	X = Fn6128(m, g, H, 2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P
	goto c
e:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		v = s
		w = 0
		x = p
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto c
i:
	if z == 4 {
		goto r
	}
	m.StepsLeft = b - 1
	R = Fn4350(m, l, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = R
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto d
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	A = Q
	goto s
b:
	m.StepsLeft = b - 1
	aa = Fn6128(m, h+16, 0, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	goto d
k:
	C = 1
	c = c + C
	n = n - C
	goto j
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o+17))))
	D = T
	j = 1
	E = 0
	goto m
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	goto o
p:
	base.MemoryCopy(m, g+j, F+18, G)
	goto q
}
func Fn2057(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, D, ai, E, aj, F, v, ak, G, al, am, an, c, ao, H int32
	var o, ap, p, aq, q, ar, r, as, w, f, I, J, K, L, x, N int32
	var O, P, y, Q, R, at, j, S, T, U, V, W, au, d, g, av int32
	var k, aw, X, ax, ay, s, az, t, aA, u, aB, z, h, Y, Z, aa int32
	var ab, A, ac, ad, ae, B, af, ag, aC, l, i, n, aD, ah, aE int32
	C = m.G0
	e = C + -64
	m.G0 = e
	D = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != D {
		goto h
	}
	v = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn2829(m, v, C+-32, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = an
k:
	if c == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c + 16
	if o&3 == 0 {
		f = o
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ap == 0 {
		goto m
	}
	p = c + 17
	if p&3 == 0 {
		f = p
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aq == 0 {
		j = p
		goto c
	}
	q = c + 18
	if q&3 == 0 {
		f = q
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ar == 0 {
		j = q
		goto c
	}
	r = c + 19
	if r&3 == 0 {
		f = r
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if as == 0 {
		j = r
		goto c
	}
	w = c + 20
	if w&3 != 0 {
		j = w
		goto c
	}
	f = w
b:
	I = f - 5
	J = f - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	x = J + K
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = x
		goto n
	}
	P = L
	y = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if at != 0 {
		P = R
		y = y + Q
		goto o
	}
	j = R
c:
	S = j - o
p:
	if H == S {
		d = H
		goto f
	}
j:
	T = 16
	U = v
	V = 9
	W = 1
q:
	m.StepsLeft = b - 1
	Fn2807(m, V, W, 0, T, U)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	m.G0 = e - -64
	m.StepsLeft = b
	return
f:
	g = c + 16
	if 256 <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 52
	if g&3 == 0 {
		h = g
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ay == 0 {
		goto s
	}
	s = c + 17
	if s&3 == 0 {
		h = s
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if az == 0 {
		l = s
		goto e
	}
	t = c + 18
	if t&3 == 0 {
		h = t
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA == 0 {
		l = t
		goto e
	}
	u = c + 19
	if u&3 == 0 {
		h = u
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB == 0 {
		l = u
		goto e
	}
	z = c + 20
	if z&3 != 0 {
		l = z
		goto e
	}
	h = z
d:
	Y = h - 5
	Z = h - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	A = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = A
		goto t
	}
	ae = ab
	B = A
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aC != 0 {
		ae = ag
		B = B + af
		goto u
	}
	l = ag
e:
	i = l - g
v:
	m.StepsLeft = b - 1
	n = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ah = n + 16
	if i != 0 {
		goto w
	}
x:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ah))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto g
h:
	E = 1
	m.StepsLeft = b - 1
	Fn2806(m, E, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		F = 0
		T = F
		U = 0
		V = D
		W = F
		goto q
	}
a:
	m.StepsLeft = b
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	c = G
	goto k
l:
	ao = *(*int32)(unsafe.Add(a, 12))
	d = ao
	goto f
m:
	S = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = 255
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8417003, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	X = k + 16
	if d != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(ax)
	goto g
y:
	base.MemoryCopy(m, X, g, d)
	goto z
s:
	i = 0
	goto v
w:
	base.MemoryCopy(m, ah, g, i)
	goto x
}
func Fn2090(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aY, c, X, aZ, Y, a0, C, a1, Z, aa, a2, a3, ab, ac, ad int32
	var ae, a4, af, D, ag, i, n, ah, a5, a6, ai, o, s, aj, g, a7 int32
	var a8, a9, ak, al, ba, bb, bc, am, an, E, ao, bd, F, ap, be, bf int32
	var bg, aq, bh, G, d, bi, t, bj, u, bk, v, bl, H, j, ar, as int32
	var at, au, I, av, aw, ax, J, ay, az, bm, p, w, aA, e, K, q int32
	var f, aB, bn, bo, bp, bq, br, bs, bt, bu, h, aC, k, bv, aD, L int32
	var bw, aE, N, bx, aF, O, by, aG, P, bz, aH, Q, bA, aI, aJ, bB int32
	var R, aK, bC, aL, aM, x, bD, S, bE, bF, T, bG, bH, bI, bJ, y int32
	var bK, z, bL, A, bM, U, l, aN, aO, aP, aQ, V, aR, aS, aT, W int32
	var aU, aV, bN, r, aW, bO, bP, aX, bQ int32
	_ = be
	B = 0
	aY = m.G0
	c = aY - 48
	m.G0 = c
	X = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != X {
		goto r
	}
	C = l0 + 48
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a1 == 6 {
		goto s
	}
	Z = 1
	aa = c + 32
	m.StepsLeft = b - 1
	a2 = Fn2829(m, C, aa, Z)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		af = aa
		goto h
	}
	ab = 9
	ac = C
	ad = Z
	ae = 4
t:
	m.StepsLeft = b - 1
	Fn2807(m, ab, ad, 0, ae, ac)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
i:
	m.G0 = c + 48
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = D + 16
	i = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == i {
		goto v
	}
	ah = n + D
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if a5 == 28 {
		goto w
	}
x:
	n = n + 1
	goto u
r:
	Y = 1
	m.StepsLeft = b - 1
	Fn2806(m, Y, Y)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 == 0 {
		ab = X
		ac = B
		ad = B
		ae = 0
		goto t
	}
a:
	m.StepsLeft = b
	return
s:
	af = C
	goto h
y:
	o = ai
	s = B
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(o) {
		goto b
	}
	aj = o + 5
	if uint32(i) <= uint32(aj) {
		goto b
	}
	g = o + ag
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a7 != 28 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	if ak < 0 {
		goto A
	}
	an = ak << 8
	E = aj
	ao = 4
B:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ao+g))))
	F = bd | an
	if uint32(i) < uint32(F) {
		goto b
	}
	ap = F + E
	if uint32(i) < uint32(ap) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	m.StepsLeft = b - 1
	be = Fn399(m, c+32, 16, 8512444, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if s != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aq = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	G = aq
D:
	d = c + 32
	if d&3 == 0 {
		j = d
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto E
	}
	t = c + 33
	if t&3 == 0 {
		j = t
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bj == 0 {
		p = t
		goto d
	}
	u = c + 34
	if u&3 == 0 {
		j = u
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bk == 0 {
		p = u
		goto d
	}
	v = c + 35
	if v&3 == 0 {
		j = v
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bl == 0 {
		p = v
		goto d
	}
	H = c + 36
	if H&3 != 0 {
		p = H
		goto d
	}
	j = H
c:
	ar = j - 5
	as = j - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar + at
	I = as + at
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	aw = -2139062144
	if (16843008-av|av)&aw == aw {
		ar = au
		as = I
		goto F
	}
	ax = au
	J = I
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	az = ax + ay
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bm != 0 {
		ax = az
		J = J + ay
		goto G
	}
	p = az
d:
	w = p - d
H:
	aA = 0
	e = 5381
	K = aA
	q = aA
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + K
	aB = w + q
	if 8 <= uint32(aB) {
		goto J
	}
	k = d - q
	switch aB - 1 {
	case 0:
		goto K
	case 1:
		aH = e
		Q = k
		goto j
	case 2:
		goto L
	case 3:
		aF = e
		O = k
		goto k
	case 4:
		goto M
	case 5:
		aD = e
		L = k
		goto l
	case 6:
		goto N
	default:
		R = e
	}
O:
	aK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aL = aK + (bC|R)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == -1 {
		goto Q
	}
	x = aM + aK
	bD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bD != R|-2147483648 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bE != w {
		goto g
	}
	m.StepsLeft = b - 1
	bF = Fn6131(m, S+16, d, w)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		T = x
		goto m
	}
g:
	aL = x + 12
	goto P
n:
	goto y
v:
	ai = i
	goto n
w:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+17))))
	if uint32((a6-1)&255) < 2 {
		ai = n
		goto n
	}
	goto x
R:
	if s != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
b:
	goto R
A:
	al = o + 9
	if uint32(i) <= uint32(al) {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	am = 8
	an = ba<<16 | bb<<24 | bc<<(uint(am)%32)
	E = al
	ao = am
	goto B
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = bg
	goto D
E:
	w = 0
	goto H
S:
	if T != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bG = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d&3 == 0 {
		l = d
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bJ == 0 {
		goto U
	}
	y = c + 33
	if y&3 == 0 {
		l = y
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bK == 0 {
		r = y
		goto f
	}
	z = c + 34
	if z&3 == 0 {
		l = z
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bL == 0 {
		r = z
		goto f
	}
	A = c + 35
	if A&3 == 0 {
		l = A
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bM == 0 {
		r = A
		goto f
	}
	U = c + 36
	if U&3 != 0 {
		r = U
		goto f
	}
	l = U
e:
	aN = l - 5
	aO = l - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	V = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = V
		goto V
	}
	aT = aQ
	W = V
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bN != 0 {
		aT = aV
		W = W + aU
		goto W
	}
	r = aV
f:
	aW = r - d
X:
	m.StepsLeft = b - 1
	bO = Fn4459(m, bI, d, aW, c+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aX = bO
Y:
	m.StepsLeft = b - 1
	Fn2863(m, aX, E+ag, F)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	o = ap
	s = s - 1
	goto z
J:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = 33
	aC = 8
	e = bn + (bo+(bp+(bq+(br+(bs+(bt+(bu+e*h)*h)*h)*h)*h)*h)*h)*h
	K = K + aC
	q = q - aC
	goto I
o:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	R = bB + aI*33
	goto O
j:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aI = bA + aH*33
	aJ = Q + 1
	goto o
p:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aH = bz + aG*33
	Q = P + 1
	goto j
k:
	by = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aG = by + aF*33
	P = O + 1
	goto p
q:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aF = bx + aE*33
	O = N + 1
	goto k
l:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aE = bw + aD*33
	N = L + 1
	goto q
N:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aD = bv + e*33
	L = d - q + 1
	goto l
K:
	aI = e
	aJ = k
	goto o
L:
	aG = e
	P = k
	goto p
M:
	aE = e
	N = k
	goto q
m:
	goto S
Q:
	T = 0
	goto m
T:
	aX = T
	goto Y
U:
	aW = 0
	goto X
}
func Fn2091(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, c, l, V, W, X, n, o, g, p, q, h, r, E, d int32
	var Y, F, Z, aa, ab, ac, G, s, t, u, v, H, e, w, f, x int32
	var I, y, i, z, ad, J, K, j, L, k, N, O, P, Q, R, ae int32
	var af, S, T, A, B, ag, ah, ai, C int32
	D = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	m.StepsLeft = b - 1
	W = Fn2837(m, V, 8464123, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto c
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	E = base.B2i32(g == r) & base.B2i32(h == r) & base.B2i32(uint32(q) < uint32(o))
	if E != 0 {
		goto g
	}
	d = n
h:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	F = Fn4613(m, Y+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	ab = Fn4613(m, aa+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = -1
	t = D
	u = F
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == G {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	s = s + 1
	t = t + g
	u = u + 4
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto d
e:
	C = o * g
	goto b
f:
	C = q * h
	goto b
g:
	d = p
	goto h
k:
	C = ag
	goto b
j:
	if E != 0 {
		goto l
	}
	v = p
m:
	H = 16
	w = F
	x = ab
	y = G
	z = D
	e = w
	f = x
	I = y
	i = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(i) < uint32(ad) {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+I<<2)))
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto k
l:
	v = n
	goto m
o:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = J + h
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	j = 0
	L = K
	k = 4
	N = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if !(uint32(j) < uint32(O)) {
		w = f
		x = e
		y = O
		z = i + 1
		e = w
		f = x
		I = y
		i = z
		goto n
	}
	P = L + g
	Q = *(*int32)(unsafe.Add(a, uint32(e+k)))
	R = Q + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+(v+H)))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+(d+H)))))
	if ae != af {
		goto q
	}
	S = 0
r:
	T = S + N
	if R < T {
		goto s
	}
	A = T
t:
	if P < A {
		goto u
	}
	B = A
v:
	*(*int32)(unsafe.Add(a, uint32(k+f))) = B
	j = j + 1
	L = B
	k = k + 4
	N = Q
	goto p
q:
	S = r
	goto r
s:
	A = R
	goto t
u:
	B = P
	goto v
}
func Fn2102(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, u, L, v, N, w, l, O, x, y, P, Q, z, A, B int32
	var C, R, S, j, n, T, g, U, o, D, E, k, c, d, F, p int32
	var G, e, f, H, q, I, r, V, W, h, J, s, X, Y, t int32
	K = m.G0
	i = K - 16
	m.G0 = i
	u = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != u {
		goto l
	}
	l = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto m
	}
	y = 1
	m.StepsLeft = b - 1
	P = Fn2829(m, l, i+12, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P != 0 {
		goto n
	}
	z = y
	A = 9
	B = l
	C = 4
o:
	m.StepsLeft = b - 1
	Fn2807(m, A, z, 0, C, B)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	g = Fn4609(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = 16
	E = j + D
	k = g + D
	c = o
	d = o
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = c + E
	p = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if p != 61 {
		goto q
	}
	G = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(E+G))))
	if e == 0 {
		goto b
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(F+2))))
	if f == 0 {
		goto b
	}
	if base.B2i32(uint32(e-48) < 10)|base.B2i32(uint32(e|32-97) < 6) == 0 {
		goto b
	}
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 6) == 0 {
		goto b
	}
	H = e - 48
	if uint32(H) <= 9 {
		q = H
		goto f
	}
	if uint32(e-65) <= 5 {
		goto r
	}
	q = e - 87
f:
	I = f - 48
	if uint32(I) <= 9 {
		r = I
		goto g
	}
	if uint32(f-65) <= 5 {
		goto s
	}
	r = f - 87
g:
	V = base.I32_extend8_s(q)<<4 | base.I32_extend8_s(r)
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(V)
	t = c + 3
h:
	c = t
	d = d + 1
	goto a
n:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = S
	goto e
l:
	v = 1
	m.StepsLeft = b - 1
	Fn2806(m, v, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		w = 0
		z = w
		A = u
		B = 0
		C = w
		goto o
	}
c:
	m.StepsLeft = b
	return
m:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	j = x
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto d
b:
	h = c + 17
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = h + j
	s = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch s - 9 {
	case 0:
		goto i
	case 1:
		goto j
	case 2, 3:
		goto k
	case 4:
		goto u
	default:
	}
	if s == 32 {
		goto i
	}
	if s != 0 {
		goto k
	}
	c = h - 16
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(W)
	goto d
q:
	if p == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(p)
	t = c + 1
	goto h
r:
	q = e - 55
	goto f
s:
	r = f - 55
	goto g
k:
	Y = 61
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(Y)
	t = G
	goto h
j:
	c = h - 15
	goto a
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	if X != 10 {
		goto j
	}
	c = h - 14
	goto a
i:
	h = h + 1
	goto t
}
func Fn2163(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ax, e, A, ay, B, S, az, aA, aB, aC, l, aD, T, f, aE int32
	var C, U, aF, aG, D, E, F, G, aH, V, aI, aJ, aK, aL, aM, c int32
	var aN, aO, s, aP, t, aQ, W, u, aR, H, g, X, Y, Z, aa, I int32
	var ab, ac, ad, J, ae, af, aS, n, h, o, aT, ag, aU, aV, v, ah int32
	var K, aW, L, ai, N, O, aX, aj, aY, ak, p, d, aZ, w, a0, x int32
	var a1, al, y, a2, P, i, am, an, ao, ap, Q, aq, ar, as, R, at int32
	var au, a3, q, j, r, a4, av, a5, z, a6, aw int32
	k = 0
	ax = m.G0
	e = ax - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(k)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(A) {
		goto n
	}
	if A == 0 {
		goto i
	}
	B = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 6 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	l = aC
j:
	if l != 0 {
		goto p
	}
	T = k
	f = 0
q:
	if A != 2 {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aE - 2 {
	case 0:
		goto r
	case 1:
		V = 1
		goto k
	default:
	}
	C = 2
	U = l0 - -64
	m.StepsLeft = b - 1
	aF = Fn2819(m, U, e+11, C)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto h
	}
	D = C
	E = 9
	F = U
	G = C
l:
	m.StepsLeft = b - 1
	Fn2807(m, E, D, 0, G, F)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if aM != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	c = Fn2282(m, f, T)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	if c&3 == 0 {
		g = c
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aO == 0 {
		goto t
	}
	s = c + 1
	if s&3 == 0 {
		g = s
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP == 0 {
		n = s
		goto d
	}
	t = c + 2
	if t&3 == 0 {
		g = t
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aQ == 0 {
		n = t
		goto d
	}
	W = 3
	u = c + W
	if u&W == 0 {
		g = u
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aR == 0 {
		n = u
		goto d
	}
	H = c + 4
	if H&3 != 0 {
		n = H
		goto d
	}
	g = H
c:
	X = g - 5
	Y = g - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	I = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = I
		goto u
	}
	ad = aa
	J = I
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aS != 0 {
		ad = af
		J = J + ae
		goto v
	}
	n = af
d:
	h = n - c
w:
	m.StepsLeft = b - 1
	o = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ag = o + 16
	if h != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ag))) = uint8(aU)
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	aI = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	aK = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
h:
	if f != 0 {
		goto s
	}
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(V)
	goto h
r:
	V = 0
	goto k
n:
	m.StepsLeft = b - 1
	Fn2806(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		D = k
		E = 1
		F = k
		G = k
		goto l
	}
a:
	m.StepsLeft = b
	return
o:
	if S == 1 {
		l = 0
		goto j
	}
	m.StepsLeft = b - 1
	az = Fn2829(m, B, e+12, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		D = 1
		E = 9
		F = B
		G = 5
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = aB
	goto j
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = aD
	f = l + 16
	goto q
m:
	v = 0
	m.StepsLeft = b - 1
	Fn5996(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn6136(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == ah {
		goto z
	}
	K = ah - f
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+K))))
	if aW != 0 {
		p = v
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	if L == 0 {
		p = v
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if ai == 0 {
		p = v
		goto e
	}
	N = ai
	O = L + 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aX = Fn6146(m, f, N, K)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if ak != 0 {
		N = ak
		O = O + 4
		goto A
	}
	p = v
e:
	d = p
D:
	if d != 0 {
		goto E
	}
	z = 0
F:
	if z != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	h = 0
	goto w
x:
	base.MemoryCopy(m, ag, c, h)
	goto y
z:
	d = 0
	goto D
H:
	p = aj + 1
	goto e
B:
	aj = N + K
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aY == 61 {
		goto H
	}
	goto C
E:
	if d&3 == 0 {
		i = d
		goto f
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aZ == 0 {
		goto I
	}
	w = d + 1
	if w&3 == 0 {
		i = w
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a0 == 0 {
		q = w
		goto g
	}
	x = d + 2
	if x&3 == 0 {
		i = x
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1 == 0 {
		q = x
		goto g
	}
	al = 3
	y = d + al
	if y&al == 0 {
		i = y
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a2 == 0 {
		q = y
		goto g
	}
	P = d + 4
	if P&3 != 0 {
		q = P
		goto g
	}
	i = P
f:
	am = i - 5
	an = i - 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 4
	ap = am + ao
	Q = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = Q
		goto J
	}
	as = ap
	R = Q
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	au = as + at
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a3 != 0 {
		as = au
		R = R + at
		goto K
	}
	q = au
g:
	j = q - d
L:
	m.StepsLeft = b - 1
	r = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	av = r + 16
	if j != 0 {
		goto M
	}
N:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av))) = uint8(a5)
	z = r
	goto F
I:
	j = 0
	goto L
M:
	base.MemoryCopy(m, av, d, j)
	goto N
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a6&64 != 0 {
		goto O
	}
	aw = 262
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	goto b
O:
	aw = 6
	goto P
}
func Fn2164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aF, e, Q, aG, R, aH, v, aI, S, aJ, aK, T, U, V, W int32
	var aL, X, Y, w, g, aM, aN, c, aO, Z, aa, aP, n, f, d, aQ int32
	var o, aR, aS, aT, aU, p, x, h, y, ab, ac, z, q, A, B, ad int32
	var ae, C, af, ag, ah, ai, aj, ak, aV, al, aW, D, am, E, aX, r int32
	var an, i, F, s, aY, aZ, t, G, ao, H, ap, aq, a0, a1, j, ar int32
	var as, I, at, a2, au, av, aw, k, J, ax, K, ay, L, N, u, az int32
	var aA, O, aB, aC, a3, a4, a5, a6, a7, a8, l, aD, a9, aE, ba int32
	_ = aS
	P = 0
	aF = m.G0
	e = aF - 16
	m.G0 = e
	Q = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aG != Q {
		goto k
	}
	v = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto l
	}
	S = 1
	m.StepsLeft = b - 1
	aJ = Fn2829(m, v, e, S)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		X = e
		goto f
	}
	T = 9
	U = S
	V = v
	W = 4
m:
	m.StepsLeft = b - 1
	Fn2807(m, T, U, 0, W, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if w != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8394995, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
k:
	R = 1
	m.StepsLeft = b - 1
	Fn2806(m, R, R)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		T = Q
		U = P
		V = P
		W = 0
		goto m
	}
a:
	m.StepsLeft = b
	return
l:
	X = v
	goto f
p:
	m.StepsLeft = b - 1
	c = Fn4621(m, g, w)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Z = 61
	m.StepsLeft = b - 1
	aa = Fn6136(m, g, Z)
	a = m.M
	b = m.StepsLeft
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aP == Z {
		goto q
	}
	n = 0
r:
	if n != 0 {
		goto s
	}
	f = w
t:
	m.StepsLeft = b - 1
	d = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if f != 0 {
		goto u
	}
v:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(aR)
	m.StepsLeft = b - 1
	aS = Fn4472(m, 11247348, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[43]))
	p = aU
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 0
	if p == x {
		D = x
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if h == 0 {
		D = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		goto x
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ab == 0 {
		goto y
	}
	ac = 1
	z = h + ac
	q = o
	A = y - ac
	B = ab
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(A == ad)|(base.B2i32(B != ae)|base.B2i32(ae == ad)) != 0 {
		ah = q
		ai = B
		goto A
	}
	C = 1
	af = q + C
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ag != 0 {
		z = z + C
		q = af
		A = A - C
		B = ag
		goto z
	}
	ah = af
	ai = 0
A:
	aj = ah
	ak = ai
B:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	al = ak - aV
C:
	if al == 0 {
		goto D
	}
E:
	p = p + 4
	goto w
n:
	g = Y + 16
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aM != 61 {
		goto p
	}
	goto o
q:
	n = aa
	goto r
s:
	f = n - g
	goto t
u:
	base.MemoryCopy(m, o, g, f)
	goto v
F:
	if n == 0 {
		goto G
	}
	H = 0
	m.StepsLeft = b - 1
	ap = Fn6136(m, c, 61)
	a = m.M
	b = m.StepsLeft
	if c != ap {
		goto H
	}
I:
	m.StepsLeft = b - 1
	a1 = Fn6017(m, c)
	a = m.M
	b = m.StepsLeft
	aB = a1
J:
	if aB != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	aC = Fn4452(m, 11247348, d, e)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aC != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	goto F
x:
	al = 0
	goto C
y:
	aj = o
	ak = 0
	goto B
D:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y+h))))
	if aW == 61 {
		D = h
		goto c
	}
	goto E
K:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD&64 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto d
	}
	if aD&128 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	m.StepsLeft = b - 1
	am = Fn6136(m, c, 61)
	a = m.M
	b = m.StepsLeft
	if c != am {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
R:
	goto L
S:
	m.StepsLeft = b - 1
	Fn5996(m)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	if r == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if an == 0 {
		goto e
	}
	i = r
	F = r
	s = an
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aY = Fn6146(m, c, s, E)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+E))))
	if aZ != 61 {
		goto g
	}
	t = i
U:
	G = F + 4
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if ao != 0 {
		i = t
		F = G
		s = ao
		goto T
	}
	if t == G {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
e:
	goto R
P:
	E = am - c
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	if aX == 0 {
		goto S
	}
	goto Q
g:
	if i != F {
		goto V
	}
W:
	t = i + 4
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	goto W
X:
	m.StepsLeft = b - 1
	Fn5996(m)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	if j == 0 {
		k = H
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar == 0 {
		k = H
		goto h
	}
	as = ar
	I = j
	at = H
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a2 = Fn6146(m, c, as, aq+1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto Z
	}
	au = at + 1
	av = I + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		as = aw
		I = av
		at = au
		goto Y
	}
	k = au
h:
	J = k << 2
	ax = J + 8
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	if K == j {
		goto aa
	}
	m.StepsLeft = b - 1
	L = Fn6155(m, ax)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto i
	}
	N = 0
	if base.B2i32(k == N)|base.B2i32(J == N) == N {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn6156(m, K)
	a = m.M
	b = m.StepsLeft
	u = L
ad:
	*(*int32)(unsafe.Add(a, _consts[44])) = u
	*(*int32)(unsafe.Add(a, _consts[43])) = u
	az = u + k<<2
	*(*int32)(unsafe.Add(a, uint32(az))) = c
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(az+4))) = aA
	O = aA
j:
	aB = O
	goto J
H:
	aq = ap - c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aq))))
	if a0 != 0 {
		goto X
	}
	goto I
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	O = 0
	goto j
i:
	m.StepsLeft = b - 1
	Fn6156(m, 0)
	a = m.M
	b = m.StepsLeft
	O = -1
	goto j
aa:
	m.StepsLeft = b - 1
	ay = Fn6158(m, K, ax)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		u = ay
		goto ad
	}
	goto i
ab:
	base.MemoryCopy(m, L, j, J)
	goto ac
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if a4&128 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	a7 = Fn4586(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	l = a7
af:
	*(*int32)(unsafe.Add(a, uint32(aC))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	goto N
ae:
	m.StepsLeft = b - 1
	a5 = Fn4614(m, 12)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	l = a5
	goto af
O:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn2182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, B, c, C, D, E, F, r, G, s, i, H, j, I, t, u int32
	var J, K, f, k, L, N, l, v, n, w, O, P, o, x, Q, g int32
	var R, e, y, z, S, A, T, U, h, V, W, X, Y, Z, d, aa int32
	var ab, ac, ad, ae int32
	var p, af, ag, ah int64
	q = 0
	B = m.G0
	c = B - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	m.StepsLeft = b - 1
	D = Fn2837(m, C, 8558127, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto d
	}
e:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F == 11253396 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if j != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto b
	}
	u = 0
	m.StepsLeft = b - 1
	J = Fn4613(m, t, 16, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	f = 8
	k = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(L) <= uint32(k) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = N + f
	v = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-v)))
	w = 4
	O = *(*int32)(unsafe.Add(a, uint32(l-w)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = P + f
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o-w))) = O
	*(*int32)(unsafe.Add(a, uint32(o-v))) = n
	if x&65280 != 0 {
		goto m
	}
n:
	f = f + 16
	k = k + 1
	goto l
f:
	m.StepsLeft = b - 1
	r = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, r, s, int32(152))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	goto k
b:
	g = c + 32
	R = m.G0
	e = R - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	if y == 0 {
		goto o
	}
	h = y
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if V&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
r:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	af = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	ab = Fn4465(m, h, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ad&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	goto e
m:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	goto n
o:
	m.StepsLeft = b - 1
	z = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = z
	A = 0
	m.StepsLeft = b - 1
	Fn4429(m, z, A, 849, A)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[46]))
	h = U
	goto p
q:
	m.StepsLeft = b - 1
	W = Fn4614(m, 28)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto r
s:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ar, e, L, N, as, x, at, O, au, av, aw, d, ax, q, ay int32
	var r, az, s, aA, t, aB, y, h, P, Q, R, S, z, T, U, V int32
	var A, W, X, aC, l, Y, Z, aD, B, aa, aE, aF, C, D, E, F int32
	var aG, ab, f, aH, aI, aJ, aK, i, G, aL, aM, aN, aO, aP, ac, aQ int32
	var g, aR, u, aS, v, aT, w, aU, H, j, ad, ae, af, ag, I, ah int32
	var ai, aj, J, ak, al, aV, n, k, o, aW, am, aX, an, c, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, ao, bp, ap, K, bq, br, aq int32
	var bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE int64
	_, _, _, _ = a9, bs, bu, bw
	p = 0
	ar = m.G0
	e = ar - 32
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(p)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-3) <= 4294967293 {
		goto l
	}
	x = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	au = Fn2829(m, x, e+12, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = aw
o:
	if d == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = d + 16
	if q&3 == 0 {
		h = q
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		goto p
	}
	r = d + 17
	if r&3 == 0 {
		h = r
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		l = r
		goto d
	}
	s = d + 18
	if s&3 == 0 {
		h = s
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 0 {
		l = s
		goto d
	}
	t = d + 19
	if t&3 == 0 {
		h = t
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aB == 0 {
		l = t
		goto d
	}
	y = d + 20
	if y&3 != 0 {
		l = y
		goto d
	}
	h = y
c:
	P = h - 5
	Q = h - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 4
	S = P + R
	z = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = z
		goto q
	}
	V = S
	A = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	X = V + W
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		V = X
		A = A + W
		goto r
	}
	l = X
d:
	Y = l - q
s:
	if ax == Y {
		goto h
	}
n:
	C = 9
	D = x
	E = 16
	F = 1
i:
	m.StepsLeft = b - 1
	Fn2807(m, C, F, 0, E, D)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
g:
	f = d + 16
	m.StepsLeft = b - 1
	aH = Fn2287(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto t
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if aJ == 1 {
		goto u
	}
v:
	i = e + 12
	G = 17
	m.StepsLeft = b - 1
	aL = Fn126(m, 8404242, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aL
	m.StepsLeft = b - 1
	aM = Fn126(m, 8405736, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aM
	m.StepsLeft = b - 1
	aN = Fn126(m, 8463579, 14)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	m.StepsLeft = b - 1
	aO = Fn126(m, 8496088, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aO
	m.StepsLeft = b - 1
	aP = Fn126(m, 8471801, 16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aP
	ac = 0
	aQ = m.G0
	g = aQ - 176
	m.G0 = g
	base.MemoryFill(m, g, ac, int32(40))
	if f != 0 {
		goto w
	}
	an = ac
x:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = an
	c = g + 40
	aY = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a3
	a4 = 11164580
	by = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bz
	m.StepsLeft = b - 1
	Fn59(m, a4, 4)
	a = m.M
	b = m.StepsLeft
	bA = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bA
	a5 = 11164616
	bB = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bB
	m.StepsLeft = b - 1
	Fn59(m, a5, 8)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a6
	bC = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bD
	m.StepsLeft = b - 1
	Fn225(m)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a8
	a9 = 11252080
	bE = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(bE, int64(32))
	ba = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bb
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bc
	bd = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bd
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = be
	bf = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bf
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bi
	bj = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bj
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	bk = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bk
	m.StepsLeft = b - 1
	bl = Fn365(m, g)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == -1 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn355(m, i)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	if ao == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4610(m, ao)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ap
	K = ap
j:
	m.StepsLeft = b - 1
	Fn236(m, g)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn358(m, g+40)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.G0 = g + 176
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if K == -1 {
		goto A
	}
	if aq&1 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ab)
	goto g
C:
	ab = 0
	goto k
l:
	N = 1
	m.StepsLeft = b - 1
	Fn2806(m, N, 2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		C = N
		D = p
		E = p
		F = p
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	Z = 1
	if L == Z {
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aD - 2 {
	case 0:
		goto C
	case 1:
		ab = Z
		goto k
	default:
	}
	B = 2
	aa = l0 - -64
	m.StepsLeft = b - 1
	aE = Fn2819(m, aa, e+11, B)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto g
	}
	C = 9
	D = aa
	E = B
	F = B
	goto i
m:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	d = O
	goto o
p:
	Y = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	m.StepsLeft = b - 1
	Fn2239(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto v
w:
	if f&3 == 0 {
		j = f
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aR == 0 {
		goto D
	}
	u = d + 17
	if u&3 == 0 {
		j = u
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aS == 0 {
		n = u
		goto f
	}
	v = d + 18
	if v&3 == 0 {
		j = v
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aT == 0 {
		n = v
		goto f
	}
	w = d + 19
	if w&3 == 0 {
		j = w
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aU == 0 {
		n = w
		goto f
	}
	H = d + 20
	if H&3 != 0 {
		n = H
		goto f
	}
	j = H
e:
	ad = j - 5
	ae = j - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	ag = ad + af
	I = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = I
		goto E
	}
	aj = ag
	J = I
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aV != 0 {
		aj = al
		J = J + ak
		goto F
	}
	n = al
f:
	k = n - f
G:
	m.StepsLeft = b - 1
	o = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	am = o + 16
	if k != 0 {
		goto H
	}
I:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(k+am))) = uint8(aX)
	an = o
	goto x
D:
	k = 0
	goto G
H:
	base.MemoryCopy(m, am, f, k)
	goto I
y:
	m.StepsLeft = b - 1
	Fn4538(m, 3, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	K = -1
	goto j
z:
	K = 0
	goto j
A:
	if aq&1 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	m.StepsLeft = b - 1
	bs = Fn2235(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto K
B:
	m.StepsLeft = b - 1
	bu = Fn2238(m, l1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bw = Fn2237(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2206(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aK, c, aL, P, aM, k, aN, Q, R, aO, aP, aQ, d, S, aR int32
	var l, aS, n, aT, o, aU, p, aV, C, g, T, U, V, W, D, X int32
	var Y, Z, E, aa, ab, aW, i, ac, q, aX, ad, ae, aY, aZ, a0, e int32
	var af, a1, r, a2, s, a3, t, a4, u, a5, F, h, ag, ah, ai, aj int32
	var G, ak, al, am, H, an, ao, a6, j, ap, I, f, aq, a7, a8, J int32
	var K, a9, ar, L, as, v, w, ba, at, bb, bc, au, N, av, O, aw int32
	var bd, be, bf, bg, ax, bh, bi, ay, az, aA, aB, aC, bj, bk, bl, bm int32
	var bn, aD, bo, bp, bq, br, aE, bs, bt, bu, bv, bw, bx, aF, aG, by int32
	var aH, aI, aJ, x, y, z, A, bz int32
	_, _, _ = a7, bs, bv
	B = 0
	aK = m.G0
	c = aK - 32
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aL != 2 {
		goto n
	}
	k = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 6 {
		goto o
	}
	R = 1
	m.StepsLeft = b - 1
	aO = Fn2829(m, k, c+28, R)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		aI = R
		aJ = k
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = aQ
p:
	if d == 0 {
		goto i
	}
	S = 16
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = d + S
	if l&3 == 0 {
		g = l
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aS == 0 {
		goto q
	}
	n = d + 17
	if n&3 == 0 {
		g = n
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aT == 0 {
		i = n
		goto c
	}
	o = d + 18
	if o&3 == 0 {
		g = o
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aU == 0 {
		i = o
		goto c
	}
	p = d + 19
	if p&3 == 0 {
		g = p
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aV == 0 {
		i = p
		goto c
	}
	C = d + 20
	if C&3 != 0 {
		i = C
		goto c
	}
	g = C
b:
	T = g - 5
	U = g - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	D = U + V
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = D
		goto r
	}
	Z = W
	E = D
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aW != 0 {
		Z = ab
		E = E + aa
		goto s
	}
	i = ab
c:
	ac = i - l
t:
	if aR == ac {
		goto i
	}
	x = 1
	y = k
	z = S
	A = 9
g:
	m.StepsLeft = b - 1
	Fn2807(m, A, x, 0, z, y)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
n:
	P = 2
	m.StepsLeft = b - 1
	Fn2806(m, P, P)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		x = B
		y = B
		z = B
		A = 1
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	x = aI
	y = aJ
	z = 16
	A = 9
	goto g
o:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	d = Q
	goto p
i:
	q = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aX == 6 {
		goto u
	}
	ae = 2
	m.StepsLeft = b - 1
	aY = Fn2829(m, q, c+24, ae)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		aI = ae
		aJ = q
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = a0
v:
	if e == 0 {
		goto j
	}
	af = 16
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = e + af
	if r&3 == 0 {
		h = r
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a2 == 0 {
		goto w
	}
	s = e + 17
	if s&3 == 0 {
		h = s
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a3 == 0 {
		j = s
		goto f
	}
	t = e + 18
	if t&3 == 0 {
		h = t
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a4 == 0 {
		j = t
		goto f
	}
	u = e + 19
	if u&3 == 0 {
		h = u
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a5 == 0 {
		j = u
		goto f
	}
	F = e + 20
	if F&3 != 0 {
		j = F
		goto f
	}
	h = F
e:
	ag = h - 5
	ah = h - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 4
	aj = ag + ai
	G = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = G
		goto x
	}
	am = aj
	H = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = am + an
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a6 != 0 {
		am = ao
		H = H + an
		goto y
	}
	j = ao
f:
	ap = j - r
z:
	if a1 == ap {
		goto j
	}
	x = 2
	y = q
	z = af
	A = 9
	goto g
q:
	ac = 0
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	e = ad
	goto v
j:
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	if I == 0 {
		goto A
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aq == 0 {
		goto B
	}
	J = aq
C:
	K = *(*int32)(unsafe.Add(a, uint32(I)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K+(a9|J)<<2)))
	if ar == -1 {
		goto k
	}
	L = ar + K
	as = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if as == f {
		O = L
		goto l
	}
	v = L
	w = as
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(ba != J) != 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if at != bb {
		goto m
	}
	m.StepsLeft = b - 1
	bc = Fn6131(m, w+16, f+16, at)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		O = v
		goto l
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if au == -1 {
		goto k
	}
	N = au + K
	av = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if av != f {
		v = N
		w = av
		goto D
	}
	O = N
l:
	aw = O
E:
	if aw == 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	be = Fn2287(m, bd+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = 16
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bi = Fn6009(m, bg+ax, bh+ax)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = 16
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bp = Fn2358(m, bn+aD, bo+aD, 1024, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = br + 16
	if bp != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bs = Fn6006(m, aE)
	a = m.M
	b = m.StepsLeft
J:
	bt = *(*int32)(unsafe.Add(a, _consts[61]))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bv = Fn4472(m, bt, bu)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aH = 3
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH
	goto d
w:
	ap = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
B:
	m.StepsLeft = b - 1
	a7 = Fn4509(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = a8
	goto C
k:
	aw = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx + aF
	aG = 2
	m.StepsLeft = b - 1
	Fn5906(m, 0, aG, 8565525, c+aF)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aH = aG
	goto K
H:
	*(*int32)(unsafe.Add(a, _consts[1])) = 52
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, _consts[62]))
	if az == 0 {
		goto L
	}
	aB = az
M:
	if uint32(ay) <= 76 {
		goto N
	}
	aC = 0
O:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[63]))))
	bk = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.StepsLeft = b - 1
	bl = Fn6051(m, bj+10414028, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto J
L:
	aA = 28034768
	*(*int32)(unsafe.Add(a, _consts[62])) = aA
	aB = aA
	goto M
N:
	aC = ay
	goto O
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, E, af, F, i, u, v, ag, o, j, ah, w, x, G int32
	var H, f, p, ai, aj, I, g, ak, al, am, an, ao, h, J, ap, K int32
	var L, k, aq, ar, N, O, l, as, n, at, au, av, P, aw, Q, ax int32
	var R, S, q, ay, az, r, aA, aB, aC, aD, aE, e, T, U, aF, aG int32
	var y, z, aH, V, A, W, s, t, aI, X, aJ, aK, Y, B, Z, C int32
	var D, aL, aM, aN, aO, aP, aQ, d, aR, aS, aa, aT, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, ac, a2, a3, a4, a5, a6, a7, a8 int32
	_, _, _, _, _ = al, an, aF, a4, a7
	ad = m.G0
	c = ad - 16
	m.G0 = c
	switch l3 - 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
o:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(J) <= 1 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if K == 48 {
		e = h
		goto f
	}
	L = K
q:
	if 57 < base.I32_extend8_s(L) {
		e = h
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	aq = Fn4343(m, h+16, J, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 4 {
		e = N
		goto f
	}
	O = 0
	m.StepsLeft = b - 1
	l = Fn6127(m, N+16, O, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if at&4 != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = Q + (ax|l)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto g
	}
	q = S + Q
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if l == ay {
		goto t
	}
u:
	R = q + 12
	goto s
n:
	if l1 == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae != 0 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u <= 47 {
		goto x
	}
y:
	o = i + 16
	j = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(ah == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		g = j
		goto c
	}
	G = v - w
	H = 10
	if base.B2i32(H < G)|base.B2i32(G == H)&base.B2i32(51 <= x) != 0 {
		g = j
		goto c
	}
	f = x - 48
	p = w + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if v == p {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	I = (aj - 48) & 255
	if 9 < uint32(I) {
		g = j
		goto c
	}
	f = f*10 + I
	p = p + 1
	goto z
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	goto w
d:
	m.StepsLeft = b - 1
	an = Fn4453(m, F, i, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
x:
	if u != 45 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ag-58)&255) < 246 {
		goto d
	}
	goto y
B:
	if g == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	al = Fn4467(m, F, ak, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
c:
	goto B
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 45 {
		goto C
	}
	if f < 0 {
		g = j
		goto c
	}
D:
	g = 1
	goto c
C:
	if f-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto D
a:
	m.StepsLeft = b
	return
e:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aR != 7 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a1 != 0 {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a4 = Fn4465(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
f:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto K
	}
	y = U
L:
	z = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if V == -1 {
		goto i
	}
	A = V + z
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == e {
		C = A
		goto j
	}
	s = A
	t = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aI != y) != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aJ {
		goto k
	}
	m.StepsLeft = b - 1
	aK = Fn6131(m, t+16, e+16, X)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		C = s
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Y == -1 {
		goto i
	}
	B = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != e {
		s = B
		t = Z
		goto M
	}
	C = B
j:
	D = C
N:
	if D != 0 {
		d = D
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn4455(m, aN, aO, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto e
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	L = ap
	goto q
O:
	if r != 0 {
		d = r
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	aD = Fn4464(m, aC, l, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto e
h:
	goto O
g:
	r = 0
	goto h
r:
	au = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(au) <= uint32(l) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = av + l<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aw != 0 {
		r = P
		goto h
	}
	goto g
t:
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if az == 0 {
		r = q
		goto h
	}
	goto u
K:
	m.StepsLeft = b - 1
	aF = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aG
	goto L
i:
	D = 0
	goto N
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aS == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aT - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	aW = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	goto F
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a7 = Fn2865(m, a6, l2, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
G:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY != 6 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if a0 != 0 {
		goto m
	}
	goto H
I:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
	goto J
}
func Fn2345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ab, c, l, A, ac, t, ad, B, ae, af, ag, d, ah, n, ai int32
	var o, aj, p, ak, q, al, u, e, C, D, E, F, v, G, H, I int32
	var w, J, K, am, f, L, x, an, ao, N, ap, aq, ar, O, P, Q int32
	var as, at, R, S, T, U, g, h, i, j, au, av, aw, ax, V, W int32
	var ay, y, az, aA, k, X, z, aB, Y, Z, aC, aD, r, aa int32
	s = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 511
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(s)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-5) <= 4294967291 {
		goto l
	}
	t = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	ae = Fn2829(m, t, c+12, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ag
o:
	if d == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = d + 16
	if n&3 == 0 {
		e = n
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai == 0 {
		goto p
	}
	o = d + 17
	if o&3 == 0 {
		e = o
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 0 {
		f = o
		goto c
	}
	p = d + 18
	if p&3 == 0 {
		e = p
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ak == 0 {
		f = p
		goto c
	}
	q = d + 19
	if q&3 == 0 {
		e = q
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if al == 0 {
		f = q
		goto c
	}
	u = d + 20
	if u&3 != 0 {
		f = u
		goto c
	}
	e = u
b:
	C = e - 5
	D = e - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	v = D + E
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = v
		goto q
	}
	I = F
	w = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if am != 0 {
		I = K
		w = w + J
		goto r
	}
	f = K
c:
	L = f - n
s:
	if ah == L {
		goto h
	}
n:
	g = t
	h = 9
	i = 1
	j = 16
d:
	m.StepsLeft = b - 1
	Fn2807(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
t:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	k = 0
	X = d + 16
	m.StepsLeft = b - 1
	z = Fn2409(m, X, k, k)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if z == 0 {
		r = k
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y == 0 {
		r = k
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if Z == 0 {
		r = k
		goto g
	}
	m.StepsLeft = b - 1
	aC = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, X, az, aA|8, y)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = aC
g:
	if r != 0 {
		goto u
	}
	aa = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	goto t
e:
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	if V != 0 {
		y = V
		goto f
	}
	m.StepsLeft = b - 1
	W = Fn2418(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = W
	y = W
	goto f
w:
	av = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	aw = Fn4136(m, S, 8398149, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	y = aw
	goto f
l:
	A = 1
	m.StepsLeft = b - 1
	Fn2806(m, A, 4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		g = s
		h = A
		i = s
		j = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	if l == 1 {
		goto e
	}
	x = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 4 {
		goto x
	}
	N = 2
	m.StepsLeft = b - 1
	ap = Fn2822(m, x, c+8, N)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto i
	}
	g = x
	h = 9
	i = N
	j = 0
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	d = B
	goto o
p:
	L = 0
	goto s
i:
	if uint32(l) < 3 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ar - 2 {
	case 0:
		goto y
	case 1:
		O = 1
		goto j
	default:
	}
	P = 3
	Q = l0 + 80
	m.StepsLeft = b - 1
	as = Fn2819(m, Q, c+7, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto k
	}
	g = Q
	h = 9
	i = P
	j = 2
	goto d
x:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	goto i
k:
	R = 4
	if l != R {
		goto e
	}
	S = l0 + 96
	T = 9
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if U == T {
		goto w
	}
	if U == 1 {
		goto e
	}
	g = S
	h = T
	i = R
	j = 15
	goto d
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(O)
	goto k
y:
	O = 0
	goto j
u:
	aa = 3
	goto v
}
func Fn2350(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, av, c, J, aw, y, ax, K, ay, az, aA, d, aB, k, aC, l int32
	var aD, n, aE, o, aF, z, f, L, N, O, P, A, Q, R, S, B int32
	var T, U, aG, h, V, C, aH, W, aI, aJ, aK, e, aL, p, aM, q int32
	var aN, r, aO, s, aP, D, g, X, Y, Z, aa, E, ab, ac, ad, F int32
	var ae, af, aQ, i, ag, ah, ai, aj, t, u, v, w, aR, x, ak, al int32
	var j, aS, G, am, aT, aU, an, ao, aV, ap, aq, aW, aX, ar, aY, aZ int32
	var a0, a1, as, at, a2, H, a3, a4, a5, a6, au int32
	I = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J&-2 != 2 {
		goto l
	}
	y = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	ay = Fn2829(m, y, c+12, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aA
o:
	if d == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = d + 16
	if k&3 == 0 {
		f = k
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aC == 0 {
		goto p
	}
	l = d + 17
	if l&3 == 0 {
		f = l
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aD == 0 {
		h = l
		goto c
	}
	n = d + 18
	if n&3 == 0 {
		f = n
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aE == 0 {
		h = n
		goto c
	}
	o = d + 19
	if o&3 == 0 {
		f = o
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aF == 0 {
		h = o
		goto c
	}
	z = d + 20
	if z&3 != 0 {
		h = z
		goto c
	}
	f = z
b:
	L = f - 5
	N = f - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	A = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = A
		goto q
	}
	S = P
	B = A
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aG != 0 {
		S = U
		B = B + T
		goto r
	}
	h = U
c:
	V = h - k
s:
	if aB == V {
		goto i
	}
n:
	t = y
	u = 1
	v = 9
	w = 16
g:
	m.StepsLeft = b - 1
	Fn2807(m, v, u, 0, w, t)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	ak = d + 16
	al = 0
	m.StepsLeft = b - 1
	j = Fn2409(m, ak, al, al)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if j != 0 {
		goto t
	}
u:
	am = 0
	m.StepsLeft = b - 1
	Fn5906(m, am, 2, 8442100, am)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
v:
	x = 0
	goto h
l:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		t = I
		u = I
		v = 1
		w = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
i:
	C = l0 - -64
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	aI = Fn2829(m, C, c+8, 2)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aK
y:
	if e == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + 16
	if p&3 == 0 {
		g = p
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM == 0 {
		goto z
	}
	q = e + 17
	if q&3 == 0 {
		g = q
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN == 0 {
		i = q
		goto f
	}
	r = e + 18
	if r&3 == 0 {
		g = r
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		i = r
		goto f
	}
	s = e + 19
	if s&3 == 0 {
		g = s
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP == 0 {
		i = s
		goto f
	}
	D = e + 20
	if D&3 != 0 {
		i = D
		goto f
	}
	g = D
e:
	X = g - 5
	Y = g - 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	E = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = E
		goto A
	}
	ad = aa
	F = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aQ != 0 {
		ad = af
		F = F + ae
		goto B
	}
	i = af
f:
	ag = i - p
C:
	if aL == ag {
		goto j
	}
x:
	t = C
	u = 2
	v = 9
	w = 16
	goto g
m:
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	d = K
	goto o
p:
	V = 0
	goto s
j:
	if J == 2 {
		x = 0
		goto h
	}
	ah = l0 + 80
	ai = 9
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aj == ai {
		x = ah
		goto h
	}
	if aj == 1 {
		goto v
	}
	t = ah
	u = 3
	v = ai
	w = 15
	goto g
w:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	e = W
	goto y
z:
	ag = 0
	goto C
D:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if aU == 0 {
		goto E
	}
	ap = e + 16
	aq = 0
	m.StepsLeft = b - 1
	aW = Fn2409(m, ap, aq, aq)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != j {
		goto F
	}
	if x != 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, _consts[64]))
	if as != 0 {
		H = as
		goto k
	}
	m.StepsLeft = b - 1
	at = Fn2418(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = at
	H = at
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, ak, ap, 0, H)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto H
	}
	au = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G != 0 {
		goto D
	}
	goto u
E:
	an = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if an != 0 {
		goto J
	}
	ao = 8493422
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8473368, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
J:
	ao = an
	goto K
F:
	ar = 0
	m.StepsLeft = b - 1
	Fn5906(m, ar, 2, 8423147, ar)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
G:
	aZ = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	a0 = Fn4136(m, x, 8398149, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	H = a0
	goto k
H:
	au = 3
	goto I
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, f, A, B, C, D, E, l, g, n, F, o, G, H, h int32
	var I, p, J, K, L, N, O, P, q, r, s, t, i, j, Q, R int32
	var k, S, T, u, U, V, c, v, w, x, W, X, Y, y, Z, d int32
	_, _ = C, O
	z = m.G0
	e = z - 1024
	m.G0 = e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	if f&352 == 64 {
		goto h
	}
	g = f
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n&2 != 0 {
		goto a
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	if n&1 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if L == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N != 0 {
		goto l
	}
m:
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		i = l1
		j = l2
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	k = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, j, l0+96)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if k != 0 {
		goto p
	}
	u = 0
q:
	if u != 0 {
		goto g
	}
	if k == 0 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 0
	d = k
c:
	m.G0 = e + 1024
	m.StepsLeft = b
	return d
h:
	A = f | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	C = Fn6096(m, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
		l = E & -257
		*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(l)
		g = l
		goto i
	}
b:
	m.StepsLeft = b
	return 0
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if l1 <= h {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if I+h-p < l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1
	J = g & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l1 - h + p
	d = 0
	goto c
k:
	if l1 <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if F-o < l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l1 + o
	G = g & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = H + l1
	d = 0
	goto c
d:
	d = -1
	goto c
g:
	y = 0
	m.StepsLeft = b - 1
	Fn5906(m, y, 2, 8473494, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto d
e:
	if base.B2i32(l2 != 1)|base.B2i32(l1 < 0) != 0 {
		goto g
	}
	c = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < c {
		goto u
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	Y = X & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(Y)
	d = 0
	goto c
l:
	m.StepsLeft = b - 1
	O = Fn2380(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto m
o:
	r = 2147483647
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if s^r < l1 {
		goto v
	}
	t = s + l1
w:
	i = t
	j = 0
	goto f
n:
	q = 0
	if q <= l1 {
		i = l1
		j = q
		goto f
	}
	goto d
v:
	t = r
	goto w
p:
	u = T & 1
	goto q
r:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	V = U & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(V)
	goto s
u:
	v = 1024
	if uint32(v) <= uint32(c) {
		goto x
	}
	w = c
y:
	m.StepsLeft = b - 1
	x = Fn2385(m, l0, e, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if 0 < x {
		c = c - x
		goto t
	}
	goto d
x:
	w = v
	goto y
}
func Fn2430(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ax, d, S, T, ay, B, az, U, aA, aB, aC, f, aD, s, aE int32
	var t, aF, u, aG, v, aH, C, h, V, W, X, Y, D, Z, aa, ab int32
	var E, ac, ad, aI, k, ae, af, aJ, ag, F, ah, aK, aL, G, H, I int32
	var J, aM, ai, w, aN, l, g, aO, i, K, aj, aP, L, ak, al, n int32
	var aQ, N, o, aR, am, O, aS, aT, aU, aV, e, c, p, an, ao, P int32
	var aW, ap, x, aq, aX, aY, ar, as, at, au, av, aZ, a0, a1, a2, y int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, j, bm, bn, q, bo, aw, z, A, Q, bp, bq, R, br int32
	var bs, bt int32
	var bu, bv int64
	_, _, _, _ = aQ, aU, aX, a0
	r = 0
	ax = m.G0
	d = ax - 1216
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+1215)) = uint8(r)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S-3) <= 4294967293 {
		goto j
	}
	B = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	aA = Fn2829(m, B, d+176, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+176))
	f = aC
m:
	if f == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = f + 16
	if s&3 == 0 {
		h = s
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		goto n
	}
	t = f + 17
	if t&3 == 0 {
		h = t
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aF == 0 {
		k = t
		goto c
	}
	u = f + 18
	if u&3 == 0 {
		h = u
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aG == 0 {
		k = u
		goto c
	}
	v = f + 19
	if v&3 == 0 {
		h = v
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aH == 0 {
		k = v
		goto c
	}
	C = f + 20
	if C&3 != 0 {
		k = C
		goto c
	}
	h = C
b:
	V = h - 5
	W = h - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 4
	Y = V + X
	D = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = D
		goto o
	}
	ab = Y
	E = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = ab + ac
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aI != 0 {
		ab = ad
		E = E + ac
		goto p
	}
	k = ad
c:
	ae = k - s
q:
	if aD == ae {
		goto g
	}
l:
	G = B
	H = 9
	I = 16
	J = 1
h:
	m.StepsLeft = b - 1
	Fn2807(m, H, J, 0, I, G)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	m.G0 = d + 1216
	m.StepsLeft = b
	return
e:
	ai = 0
	m.StepsLeft = b - 1
	w = Fn2415(m, f+16, 8515694, 8, ai, ai)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if w == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = d + 176
	m.StepsLeft = b - 1
	g = Fn2385(m, w, l, 1024)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 < g {
		goto t
	}
	m.StepsLeft = b - 1
	aS = Fn2387(m, w)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn2379(m, w, 3)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = d + 160
	c = d + 8
	p = d + 32
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = 63
	P = an & ao
	aW = 128
	*(*uint8)(unsafe.Add(a, uint32(p+P))) = uint8(aW)
	ap = P + 1
	x = P ^ ao
	if 7 < uint32(x) {
		goto u
	}
	if x != 0 {
		goto v
	}
w:
	aq = 64
	m.StepsLeft = b - 1
	aX = Fn2429(m, c, p, aq)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 0
	as = aq
	at = aY
x:
	au = as - 8
	if au != 0 {
		goto y
	}
z:
	av = at << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aZ
	m.StepsLeft = b - 1
	a0 = Fn2429(m, c, p, 64)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = 8
	a3 = int32(uint32(a2) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a3)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = int32(uint32(a7) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = int32(uint32(bc) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = int32(uint32(bh) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(bi)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bk)
	m.StepsLeft = b - 1
	Fn6129(m, c, 152)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto A
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1215)))
	if bl == 1 {
		goto B
	}
	m.StepsLeft = b - 1
	q = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aw = 16
	z = d + 160
	A = q + aw
	Q = aw
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto D
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(q+48))) = uint8(bt)
	goto d
j:
	T = 1
	m.StepsLeft = b - 1
	Fn2806(m, T, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		G = r
		H = T
		I = r
		J = r
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	af = 1
	if S == af {
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aJ - 2 {
	case 0:
		goto E
	case 1:
		ag = af
		goto i
	default:
	}
	F = 2
	ah = l0 - -64
	m.StepsLeft = b - 1
	aK = Fn2819(m, ah, d+1215, F)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto e
	}
	G = ah
	H = 9
	I = F
	J = F
	goto h
k:
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = U
	f = U
	goto m
n:
	ae = 0
	goto q
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+1215)) = uint8(ag)
	goto e
E:
	ag = 0
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
t:
	i = d + 8
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = (K + g) & 536870911
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aP + base.B2i32(uint32(aj) < uint32(K)) + int32(uint32(g)>>29)
	L = K & 63
	if L != 0 {
		goto F
	}
	N = l
	o = g
G:
	if uint32(o) < 64 {
		goto H
	}
	m.StepsLeft = b - 1
	aR = Fn2429(m, i, N, o&-64)
	a = m.M
	b = m.StepsLeft
	am = aR
	O = o & 63
I:
	if O == 0 {
		goto f
	}
	base.MemoryCopy(m, d+32, am, O)
f:
	goto s
F:
	ak = d + 32
	al = ak + L
	n = 64 - L
	if uint32(g) < uint32(n) {
		goto J
	}
	if n != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	aQ = Fn2429(m, i, ak, 64)
	a = m.M
	b = m.StepsLeft
	N = l + n
	o = g - n
	goto G
J:
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, al, l, g)
	goto f
K:
	base.MemoryCopy(m, al, l, n)
	goto L
H:
	am = N
	O = o
	goto I
u:
	ar = ap
	as = x
	at = an
	goto x
v:
	base.MemoryFill(m, ap+p, int32(0), x)
	goto w
y:
	base.MemoryFill(m, ar+p, int32(0), au)
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
B:
	m.StepsLeft = b - 1
	j = Fn4589(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bu = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bv
	goto d
D:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bp)>>4))+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bq)
	R = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br&15)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(A+R))) = uint8(bs)
	z = z + R
	A = A + 2
	Q = Q - R
	goto C
}
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ap, c, l, aq, G, H, ar, I, J, n, K, L, as, at, au int32
	var k, N, av, o, O, P, Q, R, aw, S, T, U, h, p, ax, ay int32
	var az, V, aA, aB, aC, e, W, X, aD, Y, Z, aa, ab, ac, q, r int32
	var f, s, aE, ad, aF, ae, aG, t, aH, u, aI, af, aJ, ag, aK, ah int32
	var aL, d, g, aM, ai, v, w, x, y, aN, aO, aj, ak, z, aP, aQ int32
	var i, A, aR, al, aS, aT, aU, aV, B, am, j, C, an, ao, aW, D int32
	var aX, aY, aZ, a0, E int64
	F = 0
	ap = m.G0
	c = ap - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if l&256 != 0 {
		goto i
	}
	P = F
j:
	if l&4194304 != 0 {
		goto k
	}
	S = l3
	T = l3 + 8
l:
	U = int32(uint32(l)>>18) & 2
	h = S
	p = P
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if ax&8 != 0 {
		goto n
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a0
	V = c + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V)+7)))
	if aA&1 != 0 {
		goto o
	}
	e = 0
p:
	if e == 0 {
		C = p
		goto q
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	if base.I32_wrap_i64(int64(uint64(E)>>32))&4194304 != 0 {
		goto r
	}
	Y = c + 40
	Z = c + 48
s:
	aa = e + 16
	ab = 0
	ac = ab
	q = Y
	r = ab
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	ad = *(*int32)(unsafe.Add(a, uint32(aE)+260))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if s != aF {
		goto b
	}
	ae = 16
	m.StepsLeft = b - 1
	aG = Fn4385(m, f+ae, s, ad+ae, s)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if aH&2 != 0 {
		ah = t
		goto d
	}
	d = t
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == aM {
		goto u
	}
v:
	if r == 0 {
		goto w
	}
	i = r
x:
	m.StepsLeft = b - 1
	A = Fn2480(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	al = 0
	if base.B2i32(A == al)|base.B2i32(i == al) != 0 {
		B = 1
		goto e
	}
	m.StepsLeft = b - 1
	aS = Fn2481(m, A, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		B = ac
		goto e
	}
	m.StepsLeft = b - 1
	Fn2486(m, A, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2486(m, i, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
y:
	j = 2
f:
	if U^j == 2 {
		D = j
		goto g
	}
	C = base.B2i32(j == -1) | p
q:
	an = h + 8
	if uint32(an) < uint32(T) {
		h = an
		p = C
		goto m
	}
	if C&1 != 0 {
		goto z
	}
	ao = U
A:
	D = ao
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
B:
	m.StepsLeft = b - 1
	Fn2486(m, N, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	D = 2
	goto g
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aq&64 != 0 {
		goto C
	}
	I = l1
	J = l1 + 8
D:
	n = I
	K = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aX
	L = c + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L)+7)))
	if as&1 != 0 {
		goto F
	}
	k = 0
G:
	if k != 0 {
		goto H
	}
	o = K
I:
	O = n + 8
	if uint32(O) < uint32(J) {
		n = O
		K = o
		goto E
	}
	P = o
	goto j
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = G + 4
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	I = H
	J = H + ar<<3
	goto D
F:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	au = Fn2479(m, l0, at)
	a = m.M
	b = m.StepsLeft
	k = au
	goto G
H:
	m.StepsLeft = b - 1
	N = Fn2480(m, l0, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N != 0 {
		goto B
	}
	o = 1
	goto I
a:
	m.StepsLeft = b
	return 0
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = Q + 4
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R
	T = R + aw<<3
	goto l
n:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	m.StepsLeft = b - 1
	ay = Fn2482(m, l0, c+24, l2, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = ay
	goto f
o:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	aC = Fn2479(m, l2, aB)
	a = m.M
	b = m.StepsLeft
	e = aC
	goto p
r:
	W = base.I32_wrap_i64(E)
	X = W + 4
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = X
	Z = X + aD<<3
	goto s
J:
	j = 0 - B&1
	goto f
e:
	am = q + 8
	if uint32(am) < uint32(Z) {
		ac = B
		q = am
		r = i
		goto t
	}
	goto J
d:
	aL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aL
	goto c
b:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, _consts[22]))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+256))
	aJ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if u != aJ {
		d = f
		goto c
	}
	ag = 16
	m.StepsLeft = b - 1
	aK = Fn4385(m, f+ag, u, af+ag, u)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		d = f
		goto c
	}
	ah = l0
	goto d
u:
	ai = d + 16
	if ai == aa {
		goto K
	}
	v = ai
	w = aa
	x = g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto M
	}
	y = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[25]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[25]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto L
	}
	z = aj - ak
h:
	if z == 0 {
		goto y
	}
	goto v
K:
	z = 0
	goto h
M:
	z = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto h
w:
	m.StepsLeft = b - 1
	aP = Fn2480(m, l2, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = aP
	goto x
z:
	ao = -1
	goto A
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, w, n, x, N, y, o, z, g, h, O, A, P, Q, B int32
	var p, C, q, i, e, r, d, s, R, D, S, T, U, V, W, X int32
	var f, Y, Z, aa, ab, ac, t, E, ad, u, j, ae, af, ag, ah, ai int32
	var k, F, aj, ak, v, l, al, am, an, G, H, I, J, K, ao int32
	_ = Z
	L = m.G0
	c = L - 96
	m.G0 = c
	w = l0 + 128
	n = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(n+(x|N)<<2)))
	if y == -1 {
		goto e
	}
	o = y + n
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z == l2 {
		q = o
		goto f
	}
	g = o
	h = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(O != x) != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A != P {
		goto g
	}
	m.StepsLeft = b - 1
	Q = Fn6131(m, h+16, l2+16, A)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		q = g
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B == -1 {
		goto e
	}
	p = B + n
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C != l2 {
		g = p
		h = C
		goto h
	}
	q = p
f:
	i = q
i:
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != s {
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = 7
	if uint32(e&D) < uint32(R&D) {
		goto l
	}
	if e&4 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	T = Fn2507(m, l1, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	switch T + 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return base.B2i32(i == 0)
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if v&2 != 0 {
		goto o
	}
	if v&1 != 0 {
		goto p
	}
	if v&268435456 != 0 {
		goto q
	}
	l = 8415985
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an&1 != 0 {
		goto r
	}
	G = 8442684
s:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = G
	H = 16
	*(*int32)(unsafe.Add(a, uint32(c+H))) = am + H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if e&4 != 0 {
		goto t
	}
	I = 8502116
u:
	if e&1 != 0 {
		goto v
	}
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + K
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + K
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8427619, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u&2 != 0 {
		goto y
	}
	if u&1 != 0 {
		goto z
	}
	if u&268435456 != 0 {
		goto A
	}
	j = 8416206
d:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	k = 16
	F = l2 + k
	*(*int32)(unsafe.Add(a, uint32(c+52))) = F
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ai + k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag + k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = af + k
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8411824, c+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = 16
	E = l2 + t
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ac + t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab + t
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8427155, c - -64)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 0
	goto i
j:
	if e&32 != 0 {
		goto B
	}
	if l0 != s {
		goto x
	}
	goto k
m:
	m.StepsLeft = b - 1
	W = Fn2503(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4600(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b - 1
	Z = Fn4465(m, W, c+80)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn2508(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
y:
	j = 8406510
	goto d
z:
	j = 8495796
	goto d
A:
	j = 8461127
	goto d
o:
	l = 8406502
	goto c
p:
	l = 8495726
	goto c
q:
	l = 8461071
	goto c
r:
	G = 8581403
	goto s
t:
	I = 8480924
	goto u
v:
	J = 8514846
	goto w
}
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, d, K, L, u, v, w, x, y, o, p, z, N, A, k int32
	var O, l, B, f, e, i, n, P, C, Q, g, R, S, j, D, T int32
	var E, U, q, F, V, W, r, s, X, Y, Z, aa, G, ab, ac, H int32
	var I, ad, ae, af, t, c int32
	var ag, ah, ai, aj int64
	h = 0
	J = m.G0
	d = J - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(K) < uint32(L) {
		c = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 4096
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if w&v != 0 {
		goto h
	}
	x = 1
i:
	if x == 0 {
		c = h
		goto a
	}
	y = 16384
	o = u & y
	p = w & y
	if p != 0 {
		goto j
	}
	z = 1
k:
	if z == 0 {
		c = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	A = 14
	k = N + int32(uint32(p)>>(uint(A)%32))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = O + int32(uint32(o)>>(uint(A)%32))
	if uint32(l) < uint32(k) {
		goto l
	}
	B = l
m:
	f = h
	e = 2
	i = h
	n = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != B {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if X&32 == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if Y&32 == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = 12
	ai = *(*int64)(unsafe.Add(a, uint32(ac-H)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(ab-H)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	m.StepsLeft = b - 1
	I = Fn2478(m, l1, d+8, l3, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	switch I {
	case 0:
		goto q
	default:
		c = I
	case 2:
		goto c
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
h:
	x = u & v
	goto i
j:
	z = o
	goto k
l:
	B = k
	goto m
b:
	c = t
	goto a
o:
	if uint32(i) < uint32(k) {
		goto r
	}
	C = 0
	if p == C {
		g = C
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	g = Q + k<<4 - 16
e:
	if uint32(i) < uint32(l) {
		goto s
	}
	if o == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = S + l<<4 - 16
u:
	if g == 0 {
		r = f
		s = e
		goto f
	}
	if j == 0 {
		c = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(D&33554431 == 0)|base.B2i32(D&262143 == 1022) != 0 {
		q = e
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if T&33554431 == 0 {
		c = f
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	m.StepsLeft = b - 1
	E = Fn2478(m, l3, d+24, l1, d+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	switch E {
	case 0:
		c = E
		goto a
	default:
	case 2:
		q = e
		goto g
	}
	q = -1
g:
	F = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if (V^W)&100663296 != 0 {
		c = F
		goto a
	}
	r = F
	s = q
f:
	f = r
	e = s
	i = i + 1
	n = n + 16
	goto n
r:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	g = P + n
	goto e
t:
	if g == 0 {
		r = f
		s = e
		goto f
	}
	t = f
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = R + n
	goto u
d:
	m.StepsLeft = b
	return 0
c:
	t = e
	goto b
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z-5))))
	if aa&32 == 0 {
		t = f
		goto b
	}
	if e == 2 {
		goto v
	}
	G = e
w:
	c = G
	goto a
v:
	G = 1
	goto w
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	af = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	c = int32(uint32(af)>>29) & 1
	goto a
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, k, z, A, B, C, D, E, l, F, c, e, G, H, I int32
	var n, J, K, L, f, N, o, p, O, P, Q, g, R, q, r, S int32
	var T, U, h, V, W, s, X, Y, Z, i, aa, ab, t, ac, ad, d int32
	var ae, u, af, ag, ah, j, ai, aj, v, ak, al, w, am, an, ao int32
	var ap, aq int64
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if y != 86 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(D) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	m.StepsLeft = b
	return 0
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+56))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = b
		return B
	}
a:
	m.StepsLeft = b
	return 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = Fn4488(m, 11253036, E)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	c = F
g:
	e = 11253624
	G = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[67])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= H {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q != 0 {
		goto k
	}
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if W != 0 {
		goto m
	}
n:
	t = l0 + 32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	d = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t+ad<<4) <= uint32(d) {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ae != 0 {
		goto p
	}
q:
	d = d + 16
	goto o
f:
	c = 0
	goto g
b:
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ak - v) >> 4
	m.StepsLeft = b
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	if n == J {
		goto r
	}
	f = n
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	N = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = N + 16
	goto b
r:
	m.StepsLeft = b - 1
	Fn4333(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[67]))
	f = L
	goto s
i:
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	if p == O {
		goto t
	}
	g = p
u:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = R + 16
	goto j
t:
	m.StepsLeft = b - 1
	Fn4333(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[67]))
	g = Q
	goto u
k:
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	S = *(*int32)(unsafe.Add(a, _consts[68]))
	if r == S {
		goto v
	}
	h = r
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	V = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = V + 16
	goto l
v:
	m.StepsLeft = b - 1
	Fn4333(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[67]))
	h = U
	goto w
m:
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	if s == X {
		goto x
	}
	i = s
y:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(i))) = ap
	ab = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ab + 16
	goto n
x:
	m.StepsLeft = b - 1
	Fn4333(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[67]))
	i = Z
	goto y
p:
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	if u == af {
		goto z
	}
	j = u
A:
	aq = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(j))) = aq
	aj = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = aj + 16
	goto q
z:
	m.StepsLeft = b - 1
	Fn4333(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	j = ah
	goto A
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b
	return am
}
func Fn2538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, h, l, w, x, e, y, n, z, A, B, C, g, D, E int32
	var F, G, o, i, H, p, f, q, I, J, j, k, r, K, L, N int32
	var s, t, O, P, Q, R, u, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, d int32
	var ae int64
	v = m.G0
	c = v - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(h)+224))
	if l == 0 {
		goto d
	}
	i = 0
	m.StepsLeft = b - 1
	Fn4111(m, l, l0, h, c+16, i, i, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if p == 10 {
		goto e
	}
	s = p
f:
	t = s & 255
	if t != 1 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509495, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	X = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(w) < 1073741824 {
		goto h
	}
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y&-1073741824 == 1073741824 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b - 1
	F = Fn2536(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
j:
	m.G0 = e + 16
	d = o
	goto b
i:
	m.StepsLeft = b - 1
	n = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if A&64 != 0 {
		goto k
	}
	g = l0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	m.StepsLeft = b - 1
	Fn4458(m, n, 8494703, 8, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		o = n
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	B = Fn69(m, l0)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8394065, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if r&65280 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	s = N
	goto f
n:
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	m.StepsLeft = b - 1
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	if t != 7 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if O == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(S) <= 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = U
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Q = Fn4449(m, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = u
	goto b
}
func Fn2701(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, s, t, u, h, e, d, v, w, x, y, z, A, B, C int32
	var D, f, E, i, j, k, l, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var n, o, p, q, ac, ad, ae, r, af, ag, ah, ai, aj, ak, al, am int64
	g = m.G0
	c = g + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto b
	}
	u = m.G0
	h = 16
	e = u - h
	m.G0 = e
	d = g + -56
	v = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	B = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	D = m.G0
	f = D - h
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	i = Fn5983(m, E, 1, f+8)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	o = *(*int64)(unsafe.Add(a, uint32(f)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	ac = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(ac)
	k = j
d:
	m.G0 = f + 16
	ad = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ae = *(*int64)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto e
	}
	r = ad + ae*1000000000
f:
	af = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r - af
	ag = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ai
	l = 16
	m.G0 = e + l
	m.StepsLeft = b - 1
	F = Fn4431(m, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	m.StepsLeft = b - 1
	Fn2851(m, l1, 8473350, 7, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	m.StepsLeft = b - 1
	Fn2851(m, l1, 8502116, 9, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	Fn2851(m, l1, 8464069, 4, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8418775, 4, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8502433, 9, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8498634, 9, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8476420, 11, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8413209, 5, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn2852(m, l1, 8485982, 16, base.F64_div(base.F64_convert_i64_u(aj), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn2852(m, l1, 8485948, 14, base.F64_div(base.F64_convert_i64_u(ak), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn2852(m, l1, 8485932, 15, base.F64_div(base.F64_convert_i64_u(al), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn2852(m, l1, 8485999, 9, base.F64_div(base.F64_convert_i64_u(am), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	k = -1
	goto d
e:
	r = 0
	goto f
}
func Fn2711(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, c, L, aj, y, ak, al, N, am, an, ao, O, P, Q, ap int32
	var aq, z, A, B, C, ar, R, S, T, U, d, e, l, as, V, n int32
	var D, o, at, W, p, E, q, au, F, r, G, s, av, X, Y, f int32
	var g, j, aw, t, H, ax, Z, aa, ab, ac, I, ad, J, h, i, u int32
	var ae, ay, af, ag, v, az, aA, aB, aC, aD, aE, ah, aF, aG, aH, aI int32
	var ai, aJ, K, aK, aL, w, aM, aN, aO, aP int32
	x = 0
	k = m.G0
	c = k + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(x)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L&-2 != 2 {
		goto l
	}
	y = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto m
	}
	N = 1
	m.StepsLeft = b - 1
	am = Fn2829(m, y, k+-4, N)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto g
	}
	z = 9
	A = y
	B = N
	C = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, z, B, 0, C, A)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(S) < 2 {
		goto f
	}
	T = R + 16
	U = T + S
	d = T
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U-2) < uint32(d) {
		goto f
	}
	e = U - 1 - d
	l = 0
	if base.B2i32(d&3 == l)|base.B2i32(e == l) == l {
		goto o
	}
	f = d
	g = e
	j = base.B2i32(e != l)
d:
	if j == 0 {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(58 == aw)|base.B2i32(uint32(g) < 4) == 0 {
		goto p
	}
	ad = f
	J = g
q:
	if J == 0 {
		goto i
	}
	h = ad
	i = J
b:
	u = h
	ae = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 58 == ay {
		goto s
	}
	af = 1
	ag = ae - af
	if ag != 0 {
		u = u + af
		ae = ag
		goto r
	}
i:
	v = 0
t:
	if v == 0 {
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if az != 58 {
		d = v + 1
		goto n
	}
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8405103, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		z = 1
		A = x
		B = x
		C = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	if L == 2 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ao - 2 {
	case 0:
		goto u
	case 1:
		O = 1
		goto j
	default:
	}
	P = 3
	Q = l0 + 80
	m.StepsLeft = b - 1
	ap = Fn2819(m, Q, k+-25, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto e
	}
	z = 9
	A = Q
	B = P
	C = 2
	goto h
m:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = al
	goto g
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(O)
	goto e
u:
	O = 0
	goto j
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if aB == 1 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aD != 7 {
		goto k
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if aE == 0 {
		goto k
	}
	ah = l0 - -64
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	aG = Fn2712(m, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2713(m, c, ah)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2147483392
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aM&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	aO = Fn171(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if as == 58 {
		goto B
	}
	V = 1
	n = e - V
	D = 0
	o = d + V
	if base.B2i32(o&3 == D)|base.B2i32(n == D) != 0 {
		f = o
		g = n
		j = base.B2i32(n != D)
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 58 {
		h = o
		i = n
		goto b
	}
	W = 2
	p = e - W
	E = 0
	q = d + W
	if base.B2i32(q&3 == E)|base.B2i32(p == E) != 0 {
		f = q
		g = p
		j = base.B2i32(p != E)
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 58 {
		h = q
		i = p
		goto b
	}
	F = 3
	r = e - F
	G = 0
	s = d + F
	if base.B2i32(s&F == G)|base.B2i32(r == G) != 0 {
		f = s
		g = r
		j = base.B2i32(r != G)
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if av == 58 {
		h = s
		i = r
		goto b
	}
	X = 4
	Y = e - X
	f = d + X
	g = Y
	j = base.B2i32(Y != 0)
	goto d
B:
	h = d
	i = e
	goto b
p:
	t = f
	H = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = ax ^ 976894522
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		h = t
		i = H
		goto b
	}
	ab = 4
	ac = t + ab
	I = H - ab
	if 3 < uint32(I) {
		t = ac
		H = I
		goto C
	}
	ad = ac
	J = I
	goto q
s:
	v = u
	goto t
v:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8501558, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto w
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if ai&65280 != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn4337(m, k+-24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto x
D:
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
	goto E
y:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, f, E, q, F, r, s, t, h, i, j, k, G, H int32
	var u, v, l, I, J, K, L, N, O, P, Q, g, w, n, x, y int32
	var o, e, R, d, S, T, U, V, W, X, Y, Z, aa, ab, z, ac int32
	var ad, A, ae, af, ag, p, B, ah int32
	var ai, aj int64
	_ = L
	C = m.G0
	c = C - 48
	m.G0 = c
	if l3&1 == 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, _consts[22]))
	q = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if f == F {
		goto h
	}
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 6 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if K&64 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn4157(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O == 1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 40 <= uint32(w-n) {
		goto k
	}
	x = 56
	y = w - g
	if uint32(y) <= uint32(x) {
		goto l
	}
	o = y
m:
	m.StepsLeft = b - 1
	e = Fn4609(m, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[82])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + o
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 56
	d = e + 16
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aj
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T != 11 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U&-16781313 | 16777216
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V != 1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if W != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	X = Fn4557(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = X
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	Z = Fn4452(m, l0+128, l1, c+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		m.G0 = c + 48
		m.StepsLeft = b
		return d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag + p
	if af == 1 {
		goto n
	}
	B = 64
o:
	m.StepsLeft = b - 1
	Fn4547(m, B, 8427084, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == 1 {
		goto q
	}
	A = 64
r:
	m.StepsLeft = b - 1
	Fn4547(m, A, 8473828, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + z
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + z
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8514739, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&1 != 0 {
		goto s
	}
	goto g
h:
	r = 16
	s = l1 + r
	t = q + r
	if s == t {
		goto t
	}
	h = s
	i = t
	j = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto v
	}
	k = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[25]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[25]))))
	if u == v {
		h = h + k
		i = i + k
		j = j - k
		goto u
	}
	l = u - v
e:
	if l == 0 {
		goto p
	}
	goto i
t:
	l = 0
	goto e
v:
	l = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	P = Fn4614(m, 40)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 40
	d = n
	goto d
l:
	o = x
	goto m
q:
	A = 16
	goto r
n:
	B = p
	goto o
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, f, t, g, u, v, h, w, x, y, z, i, A int32
	var B, C, D, E, F, d, G, H, I, j, J, k, K, L, N, O int32
	var P, l, Q, R, S, T, U int32
	var c, n, e, o float64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch p {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
	case 5:
		goto k
	case 9:
		goto l
	}
	m.StepsLeft = b - 1
	Fn3443(m, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	Fn4478(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 4
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 4
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K&64 == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn2954(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 == 0 {
		goto o
	}
d:
	Q = *(*int32)(unsafe.Add(a, _consts[83]))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	m.StepsLeft = b
	return 4
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if C&64 == 0 {
		goto p
	}
q:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto r
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto s
	}
	d = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(d)) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 == 0 {
		goto v
	}
w:
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	if J != 0 {
		goto x
	}
	k = 4
y:
	m.StepsLeft = b
	return k
f:
	if h&64 == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&64 == 0 {
		goto B
	}
C:
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	m.StepsLeft = b
	return 6
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = v
	goto f
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&64 == 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn2956(m, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&64 == 0 {
		goto F
	}
G:
	u = *(*int32)(unsafe.Add(a, _consts[83]))
	if u == 0 {
		h = f
		goto f
	}
	goto b
D:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	goto E
a:
	m.StepsLeft = b
	return 0
F:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		goto c
	}
	goto G
z:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	goto A
B:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto c
	}
	goto C
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
	goto q
r:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	goto e
s:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto H
	}
	o = e
I:
	d = base.I32_trunc_sat_f64_u(o)
	goto e
H:
	o = base.F64_add(base.F64_ceil(e), n)
	goto I
t:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto u
v:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto c
	}
	goto w
x:
	k = 1
	goto y
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn2979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, J, K, l, L, s, t, n, c, N, u, O, v, P, Q int32
	var e, w, R, x, S, T, U, d, V, o, p, y, W, X, Y, Z int32
	var z, h, q, aa, ab, A, ac, B, ad, ae, af, f, C, ag, i, ah int32
	var ai, D, aj, E, r, F, j, ak, al, G, am, H, an, I int32
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if J <= g {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+92))
	l = K + g*12
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(l1) < uint32(L) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(s) <= uint32(l1))|base.B2i32(l2 != 0)&base.B2i32(uint32(l2) < uint32(s)) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	n = t & -8
	c = l0 + n
	switch t & 7 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	}
a:
	g = g + 1
	goto h
n:
	m.StepsLeft = b
	return
d:
	goto n
k:
	an = *(*int32)(unsafe.Add(a, _consts[84]))
	if an&-4438 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = I
	goto a
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)+64))
	f = af + l1*28
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if C&254 == 54 {
		goto p
	}
q:
	f = f - 28
	goto o
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U == 7 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == -1 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	o = V + d*12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 4294967293 < uint32(p-1) {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
	if y == 255 {
		goto e
	}
	W = y - 1
	*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(W)
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if d != X {
		goto r
	}
s:
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	if Y-1 == d {
		goto t
	}
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ab == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w | 256
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	x = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		goto u
	}
	if w&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	v = O - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
r:
	m.StepsLeft = b - 1
	Fn4447(m, d)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, _consts[85]))
	z = 12
	h = d
	q = Z + d*z - z
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa != 0 {
		goto f
	}
	h = h - 1
	q = q - 12
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[86])) = h
	goto c
f:
	goto w
x:
	if C == 54 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+16)))
	r = l0 + (n + E<<2)
	F = E + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ak&64 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	G = al - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
g:
	H = F - 1
	if H != 0 {
		r = r - 4
		F = H
		goto z
	}
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ag == n {
		goto x
	}
	goto q
y:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ah&64 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, i, j, p, q, r, c, k, e, z, A, B, C, s, D, E int32
	var F, G, t, H, I, J, K, L, f, N, O, P, Q, R, u, S int32
	var T, d, g, U, v, V, W, X, Y, l, Z, h, aa, ab, ac, w int32
	var ad, ae, n, af, ag, o, x, ah, ai, aj, ak int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + y
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 7 {
		goto g
	}
	if j == 10 {
		goto h
	}
	c = i
	k = j
i:
	switch k - 6 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if uint32(k) <= 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 1
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ak + 56
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(U) < 2 {
		goto m
	}
	m.StepsLeft = b - 1
	v = Fn4449(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		l = v
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X - 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Y
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn4465(m, l, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ac != 0 {
		goto o
	}
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ag
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if x&65280 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	goto b
g:
	d = i
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r == 7 {
		d = q
		goto c
	}
	c = q
	k = r
	goto i
j:
	m.StepsLeft = b - 1
	Fn3176(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F&6 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, e, 0, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	s = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	if j != 10 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if H == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn2960(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if O != 2 {
		d = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
m:
	l = g
	goto f
n:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
o:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
	goto p
}
func Fn3209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, K, L, d, o, p, N, O, f, P, q, Q, r, s, R int32
	var i, S, T, j, U, V, W, X, Y, Z, t, c, aa, ab, u, ac int32
	var ad, v, ae, af, ag, w, ah, ai, x, e, y, z, A, aj, k, B int32
	var ak, g, al, C, D, E, am, l, an, F, ao, G, ap, aq, ar, n int32
	var as, H, at, I, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 12 {
		goto i
	}
	d = h
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N == 0 {
		goto k
	}
	f = p
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P - 8 {
	case 0:
		r = d
		goto d
	default:
	case 2:
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, d, l0+X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	e = 11252440
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&65280 == 0 {
		g = e
		goto e
	}
	if y&255 == 10 {
		goto p
	}
	k = e
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	g = k
e:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = ax
	D = al
	E = C
r:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = D
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = L
	goto j
k:
	m.StepsLeft = b - 1
	Fn2963(m, o, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 11252440
		goto l
	}
a:
	m.StepsLeft = b
	return 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 10 {
		goto s
	}
	u = f
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(ai == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	e = v
	goto o
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn4358(m, i)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		t = j
		c = j
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	E = W
	goto r
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if Q != 8 {
		goto n
	}
	r = q + 8
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	t = T
	c = 0
	goto h
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ab + 8
	goto t
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = z + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aj == 0 {
		g = A
		goto e
	}
	k = A
	goto q
}
func Fn3210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, g, l, n, P, e, o, p, Q, q, r, s, t, u, R int32
	var S, h, v, T, w, x, U, V, y, W, X, i, Y, Z, aa, c int32
	var z, ab, ac, A, ad, ae, af, B, ag, ah, C, d, D, E, F, ai int32
	var j, G, aj, f, ak, H, I, J, al, k, am, K, an, L, ao, ap int32
	var aq int32
	var ar int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 12 {
		goto h
	}
	e = g
	o = l
i:
	switch o&255 - 8 {
	case 0:
		q = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2963(m, w, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 11252440
m:
	m.StepsLeft = b - 1
	Fn3201(m, e, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto b
	}
	d = 11252440
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&65280 == 0 {
		f = d
		goto e
	}
	if D&255 == 10 {
		goto o
	}
	j = d
p:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
	f = j
e:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+H))) = ar
	I = ak
	J = H
q:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = I
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if am == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 56
g:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	A = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, N, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	C = 0
	if base.B2i32(ah == C)|base.B2i32(A == C) != 0 {
		goto b
	}
	d = A
	goto n
r:
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		c = i
		z = i
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = 0
	J = aa
	goto q
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u == 0 {
		goto s
	}
	h = t
	v = u
t:
	if v&255 != 6 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	z = T
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if Q != 8 {
		goto k
	}
	q = p + 8
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	e = n
	o = P
	goto i
s:
	m.StepsLeft = b - 1
	Fn2963(m, s, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
		h = 11252440
		v = S
		goto t
	}
a:
	m.StepsLeft = b
	return 0
l:
	y = x
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if ai == 0 {
		f = F
		goto e
	}
	j = F
	goto p
}
func Fn3213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, h, P, Q, d, n, o, R, S, f, T, p, U, q, r, s int32
	var t, u, V, W, i, v, X, w, x, Y, Z, y, aa, ab, j, ac int32
	var ad, ae, z, c, af, ag, A, ah, ai, B, aj, ak, al, C, am, an int32
	var D, e, E, F, G, ao, k, H, ap, g, aq, I, J, K, ar, l int32
	var as, L, at, N, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P == 12 {
		goto h
	}
	d = h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + n
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if R == 0 {
		goto j
	}
	f = o
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch T - 8 {
	case 0:
		q = d
		goto d
	default:
	case 2:
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2963(m, w, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 11252440
o:
	m.StepsLeft = b - 1
	Fn3201(m, d, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	e = 11252440
p:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E&65280 == 0 {
		g = e
		goto e
	}
	if E&255 == 10 {
		goto q
	}
	k = e
r:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	g = k
e:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+I))) = ax
	J = I
	K = aq
s:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = K
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if as == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
h:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Q
	goto i
j:
	m.StepsLeft = b - 1
	Fn2963(m, n, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		f = 11252440
		goto k
	}
a:
	m.StepsLeft = b
	return 0
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if af == 10 {
		goto t
	}
	A = f
u:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	m.StepsLeft = b - 1
	B = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, A, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	D = 0
	if base.B2i32(an == D)|base.B2i32(B == D) != 0 {
		goto b
	}
	e = B
	goto p
v:
	m.StepsLeft = b - 1
	j = Fn4358(m, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j != 0 {
		z = j
		c = j
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad&6 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = ae
	K = 0
	goto s
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn2963(m, s, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	i = 11252440
	v = W
x:
	if v&255 != 6 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	z = X
	c = 0
	goto g
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if U != 8 {
		goto m
	}
	q = p + 8
	goto d
w:
	i = t
	v = u
	goto x
n:
	y = x
	goto o
t:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	A = ag + 8
	goto u
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ao == 0 {
		g = G
		goto e
	}
	k = G
	goto r
}
func Fn3231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, e, H, n, I, o, p, J, g, K, L, h, N, O, i int32
	var P, q, Q, r, R, S, T, U, V, W, X, s, c, Y, Z, t int32
	var aa, ab, ac, u, ad, ae, v, d, w, x, y, af, j, z, ag, f int32
	var ah, A, ai, aj, k, ak, B, al, C, am, an, ao, l, ap, D, aq int32
	var E, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H - 8 {
	case 0:
		o = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, e, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto e
	}
	d = 11252440
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&65280 == 0 {
		f = d
		goto f
	}
	if w&255 == 10 {
		goto m
	}
	j = d
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(A))) = au
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ak == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ap == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aq - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
h:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	m.StepsLeft = b - 1
	t = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, s, l0+F, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ac - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	v = 0
	if base.B2i32(ae == v)|base.B2i32(t == v) != 0 {
		goto e
	}
	d = t
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if K == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	h = Fn4358(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h != 0 {
		s = h
		c = h
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if P == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if I != 8 {
		goto k
	}
	o = n + 8
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	s = L
	c = 0
	goto h
a:
	m.StepsLeft = b
	return 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if af == 0 {
		f = y
		goto f
	}
	j = y
	goto n
}
func Fn3232(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, e, J, o, K, p, q, L, g, N, O, h, P, Q, i int32
	var R, r, S, s, T, U, V, W, X, Y, Z, t, c, j, aa, ab int32
	var u, ac, ad, v, ae, af, ag, w, ah, ai, x, d, y, z, A, aj int32
	var k, B, ak, f, al, C, am, an, l, ao, D, ap, E, aq, ar, as int32
	var n, at, F, au, G, av, aw, ax int32
	var ay int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch J - 8 {
	case 0:
		p = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, e, l0+X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto e
	}
	d = 11252440
l:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&65280 == 0 {
		f = d
		goto f
	}
	if y&255 == 10 {
		goto m
	}
	k = d
n:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	f = k
f:
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + al
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(C))) = ay
e:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ao == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ap - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if at == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	G = au - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ax + 56
h:
	j = l0 + H
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aa == 10 {
		goto o
	}
	u = j
p:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(ai == x)|base.B2i32(v == x) != 0 {
		goto e
	}
	d = v
	goto l
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if N == 6 {
		goto q
	}
	m.StepsLeft = b - 1
	h = Fn4358(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h != 0 {
		t = h
		c = h
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K != 8 {
		goto k
	}
	p = o + 8
	goto d
q:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	t = O
	c = 0
	goto h
a:
	m.StepsLeft = b
	return 0
o:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	u = ab + 8
	goto p
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aj == 0 {
		f = A
		goto f
	}
	k = A
	goto n
}
func Fn3235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, e, L, l, N, n, o, p, q, r, O, P, g, s, Q int32
	var t, u, R, S, v, T, U, h, V, W, i, X, w, Y, x, Z int32
	var aa, ab, ac, y, c, ad, ae, z, af, ag, ah, A, ai, aj, B, d int32
	var C, D, E, ak, j, F, al, f, am, G, an, ao, k, ap, H, aq int32
	var I, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch L - 8 {
	case 0:
		n = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2963(m, t, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 11252440
l:
	m.StepsLeft = b - 1
	Fn3201(m, e, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto e
	}
	d = 11252440
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto f
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + am
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(G))) = au
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	z = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+J, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(aj == B)|base.B2i32(z == B) != 0 {
		goto e
	}
	d = z
	goto m
p:
	m.StepsLeft = b - 1
	h = Fn4358(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		y = h
		c = h
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn2963(m, p, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	g = 11252440
	s = P
r:
	if s&255 != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Q
	c = 0
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if N != 8 {
		goto j
	}
	n = l + 8
	goto d
q:
	g = q
	s = r
	goto r
a:
	m.StepsLeft = b
	return 0
k:
	v = u
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ak == 0 {
		f = E
		goto f
	}
	j = E
	goto o
}
func Fn3236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, e, O, n, P, o, p, q, r, s, Q, R, g, t, S int32
	var u, v, T, U, w, V, W, h, X, Y, i, Z, x, aa, y, ab int32
	var ac, ad, ae, z, c, j, af, ag, A, ah, ai, B, aj, ak, al, C int32
	var am, an, D, d, E, F, G, ao, k, H, ap, f, aq, I, ar, as int32
	var l, at, J, au, K, av, aw, ax int32
	var ay int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch O - 8 {
	case 0:
		o = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if T != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2963(m, u, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 11252440
l:
	m.StepsLeft = b - 1
	Fn3201(m, e, w, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto e
	}
	d = 11252440
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E&65280 == 0 {
		f = d
		goto f
	}
	if E&255 == 10 {
		goto n
	}
	k = d
o:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	f = k
f:
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(I))) = ay
e:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if at == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	K = au - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ax + 56
g:
	j = l0 + L
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if af == 10 {
		goto p
	}
	A = j
q:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	m.StepsLeft = b - 1
	B = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, z, A, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	D = 0
	if base.B2i32(an == D)|base.B2i32(B == D) != 0 {
		goto e
	}
	d = B
	goto m
r:
	m.StepsLeft = b - 1
	h = Fn4358(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if h != 0 {
		z = h
		c = h
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Z == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad&6 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ae)+8)) = 0
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn2963(m, q, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	g = 11252440
	t = R
t:
	if t&255 != 6 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	z = S
	c = 0
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if P != 8 {
		goto j
	}
	o = n + 8
	goto d
s:
	g = r
	t = s
	goto t
a:
	m.StepsLeft = b
	return 0
k:
	w = v
	goto l
p:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	A = ag + 8
	goto q
n:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = F + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ao == 0 {
		f = G
		goto f
	}
	k = G
	goto o
}
func Fn3238(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, o, C, D, E, p, F, q, r, s, t, G, H, I, J int32
	var d, u, h, v, K, L, N, O, P, i, Q, R, S, T, U, w int32
	var V, j, W, e, k, X, x, Y, f, Z, l, aa, ab, n, y, ac int32
	var g, ad, z, ae, af, ag, ah, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
c:
	s = c + 12
	m.StepsLeft = b - 1
	t = Fn2961(m, s, o, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t != 0 {
		d = t
		u = s
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = J
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return A
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	K = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if K&33554431 != 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if O == 0 {
		e = d
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 10 {
		goto n
	}
	j = d
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	e = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if x&65280 == 0 {
		f = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	f = e
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ab
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if y&65280 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ah + 56
	goto l
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = F + o
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 0 {
		goto c
	}
	d = r
	u = q + 8
	goto f
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 1
	if uint32(p) < uint32(E&15-p) {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 0
	goto k
m:
	m.StepsLeft = b - 1
	L = Fn3202(m, v, d, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if Q != 0 {
		goto q
	}
	w = i + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if V == 0 {
		e = w
		goto g
	}
	j = w
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	T = Fn2966(m, d, h, 1, int32(uint32(S)>>31), c+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
	goto d
p:
	m.StepsLeft = b - 1
	Fn4336(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, q, i, r, D, E, c, s, t, F, u, j, v, G int32
	var H, k, I, J, h, K, w, l, x, L, N, O, P, Q, R, d int32
	var y, S, T, U, V, W, e, X, n, Y, Z, o, z, aa, ab, ac int32
	var ad, p, ae, A, af, B, ag, ah, ai int32
	_ = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if i&6 != 0 {
		goto i
	}
	if i != 8 {
		goto j
	}
	r = l0 + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 0 {
		c = r
		goto c
	}
	m.StepsLeft = b - 1
	Fn2963(m, g, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 11252440
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch s - 8 {
	case 0:
		u = f
		goto g
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if s != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3201(m, f, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ac&6 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ae == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 56
i:
	c = l0 + g
	goto c
j:
	if i != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn3263(m, j, v, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + Z
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if z&65280 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if y != 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[88])))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = d
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = G + H
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, v, 2, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if w == 15 {
		goto n
	}
	if w != 10 {
		d = h
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	x = l + 8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		d = x
		goto h
	}
	m.StepsLeft = b - 1
	Fn3243(m, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = x
	goto f
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if F != 8 {
		goto d
	}
	u = t + 8
	goto g
m:
	m.StepsLeft = b - 1
	Fn3262(m, y, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, q, C, D, e, E, F, r, G, H, c, I, h, J, K, L int32
	var N, k, O, d, g, P, s, t, l, Q, R, u, S, T, n, i int32
	var U, v, V, W, w, x, y, o, X, p, Y, Z, f, z, A, aa int32
	var j, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	q = Fn4122(m, 0, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + D
	if q == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	E = Fn2846(m, e, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if J != 60 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 56
a:
	m.StepsLeft = b
	return 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 2 {
		n = t
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto i
	}
	u = l
j:
	if u != 0 {
		n = 2
		goto e
	}
	m.StepsLeft = b - 1
	Fn2975(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = T
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = i + U + 3
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 1 {
		goto k
	}
	y = v
l:
	o = y << 4
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(X-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = p + o
	f = p
	z = 2097928
n:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
	j = f
	goto b
o:
	k = h<<4 + 48
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(O-d) < uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10154368
	j = d
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto c
d:
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	if L == 0 {
		goto o
	}
	goto c
p:
	m.StepsLeft = b - 1
	g = Fn2920(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10154368
	j = g
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	u = R
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) < uint32(i) {
		goto q
	}
	x = i
r:
	y = W + v - x
	goto l
q:
	x = w
	goto r
m:
	m.StepsLeft = b - 1
	Y = Fn2920(m, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	z = 2360072
	goto n
}
func Fn3488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, d, ak, I, al, n, am, J, K, an, L, ao, N, e, h, ap int32
	var aq, f, u, v, ar, o, O, l, as, w, x, P, Q, i, p, at int32
	var au, R, j, av, aw, ax, ay, az, c, S, aA, aB, y, z, aC, T int32
	var A, U, q, r, aD, V, aE, aF, W, B, X, C, D, aG, k, aH int32
	var aI, aJ, Y, aK, Z, aL, aa, ab, s, aM, aN, E, aO, F, aP, g int32
	var ac, ad, ae, aQ, G, af, aR, t, aS, ag, aT, aU, H, aV, ah, aW int32
	var ai, aX, aY, aZ int32
	var a0 int64
	_ = aA
	aj = m.G0
	d = aj - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch am - 7 {
	case 0:
		N = n
		goto g
	default:
		L = n
	case 3:
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn3486(m, L, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aV == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aW - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4336(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aZ + 28
g:
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	h = I
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ap - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	aw = Fn2958(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	switch aw - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
i:
	g = 11252440
d:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac&65280 == 0 {
		t = g
		goto j
	}
	if ac&255 == 10 {
		goto x
	}
	G = g
y:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	t = G
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(ag))) = a0
	goto q
o:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = J + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if an == 7 {
		N = K
		goto g
	}
	L = K
	goto p
b:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH&4 != 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = Z + (aL|k)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == -1 {
		goto B
	}
	s = ab + Z
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if k == aM {
		goto C
	}
D:
	aa = s + 12
	goto A
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto E
	}
	y = S
F:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z+(aC|y)<<2)))
	if T == -1 {
		goto k
	}
	A = T + z
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U == c {
		C = A
		goto l
	}
	q = A
	r = U
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aD != y) != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != aE {
		goto m
	}
	m.StepsLeft = b - 1
	aF = Fn6131(m, r+16, c+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		C = q
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W == -1 {
		goto k
	}
	B = W + z
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X != c {
		q = B
		r = X
		goto G
	}
	C = B
l:
	D = C
H:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn2949(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto i
u:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	h = av + 8
	goto r
t:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto I
	}
J:
	o = f + 16
	O = d + 12
	l = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(as == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto a
	}
	P = v - w
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= x) != 0 {
		j = l
		goto a
	}
	i = x - 48
	p = w + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if v == p {
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	R = (au - 48) & 255
	if 9 < uint32(R) {
		j = l
		goto a
	}
	i = i*10 + R
	p = p + 1
	goto K
s:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	goto e
I:
	if u != 45 {
		c = f
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		c = f
		goto c
	}
	goto J
M:
	if j != 0 {
		goto e
	}
	c = f
	goto c
a:
	goto M
L:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 45 {
		goto N
	}
	if i < 0 {
		j = l
		goto a
	}
O:
	j = 1
	goto a
N:
	if i-1 < 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto O
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	goto e
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ay
	goto c
E:
	m.StepsLeft = b - 1
	aA = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aB
	goto F
k:
	D = 0
	goto H
f:
	m.StepsLeft = b - 1
	Fn2947(m, F)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto i
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aI) <= uint32(k) {
		F = k
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = aJ + k<<4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aK == 0 {
		F = k
		goto f
	}
	g = Y
	goto d
P:
	if E != 0 {
		g = E
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aO
	goto f
n:
	goto P
B:
	E = 0
	goto n
C:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aN == 0 {
		E = s
		goto n
	}
	goto D
x:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = ad + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+17)))
	if aQ == 0 {
		t = ae
		goto j
	}
	G = ae
	goto y
}
func Fn3490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, d, ak, I, al, n, am, J, K, an, L, ao, N, e, h, ap int32
	var aq, f, u, v, ar, o, O, l, as, w, x, P, Q, i, p, at int32
	var au, R, j, av, aw, ax, ay, az, c, S, aA, aB, y, z, aC, T int32
	var A, U, q, r, aD, V, aE, aF, W, B, X, C, D, aG, k, aH int32
	var aI, aJ, Y, aK, Z, aL, aa, ab, s, aM, aN, E, aO, F, aP, g int32
	var ac, ad, ae, aQ, G, af, aR, t, aS, ag, aT, aU, H, aV, ah, aW int32
	var ai, aX, aY, aZ int32
	var a0 int64
	_ = aA
	aj = m.G0
	d = aj - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch am - 7 {
	case 0:
		N = n
		goto g
	default:
		L = n
	case 3:
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn3486(m, L, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aV == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aW - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4336(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aZ + 28
g:
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	h = I
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ap - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	aw = Fn2958(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	switch aw - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
i:
	g = 11252440
d:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac&65280 == 0 {
		t = g
		goto j
	}
	if ac&255 == 10 {
		goto x
	}
	G = g
y:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	t = G
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(ag))) = a0
	goto q
o:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = J + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if an == 7 {
		N = K
		goto g
	}
	L = K
	goto p
b:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH&4 != 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = Z + (aL|k)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == -1 {
		goto B
	}
	s = ab + Z
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if k == aM {
		goto C
	}
D:
	aa = s + 12
	goto A
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto E
	}
	y = S
F:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z+(aC|y)<<2)))
	if T == -1 {
		goto k
	}
	A = T + z
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U == c {
		C = A
		goto l
	}
	q = A
	r = U
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aD != y) != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != aE {
		goto m
	}
	m.StepsLeft = b - 1
	aF = Fn6131(m, r+16, c+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		C = q
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W == -1 {
		goto k
	}
	B = W + z
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X != c {
		q = B
		r = X
		goto G
	}
	C = B
l:
	D = C
H:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn2949(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto i
u:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	h = av + 8
	goto r
t:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto I
	}
J:
	o = f + 16
	O = d + 12
	l = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(as == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto a
	}
	P = v - w
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= x) != 0 {
		j = l
		goto a
	}
	i = x - 48
	p = w + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if v == p {
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	R = (au - 48) & 255
	if 9 < uint32(R) {
		j = l
		goto a
	}
	i = i*10 + R
	p = p + 1
	goto K
s:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	goto e
I:
	if u != 45 {
		c = f
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		c = f
		goto c
	}
	goto J
M:
	if j != 0 {
		goto e
	}
	c = f
	goto c
a:
	goto M
L:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 45 {
		goto N
	}
	if i < 0 {
		j = l
		goto a
	}
O:
	j = 1
	goto a
N:
	if i-1 < 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto O
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	goto e
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ay
	goto c
E:
	m.StepsLeft = b - 1
	aA = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aB
	goto F
k:
	D = 0
	goto H
f:
	m.StepsLeft = b - 1
	Fn2947(m, F)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto i
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aI) <= uint32(k) {
		F = k
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = aJ + k<<4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aK == 0 {
		F = k
		goto f
	}
	g = Y
	goto d
P:
	if E != 0 {
		g = E
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aO
	goto f
n:
	goto P
B:
	E = 0
	goto n
C:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aN == 0 {
		E = s
		goto n
	}
	goto D
x:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = ad + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+17)))
	if aQ == 0 {
		t = ae
		goto j
	}
	G = ae
	goto y
}
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, o, p, q, r, s, t, u, K, L, N, O, v, w, P int32
	var h, Q, R, i, S, T, x, d, y, U, V, W, c, X, Y, Z int32
	var z, aa, ab, A, B, C, ac, j, D, ad, g, ae, E, af, ag, e int32
	var F, ah, ai, k, l, aj, G, ak, al, n, am, H, an, I, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch o - 8 {
	case 0:
		v = f
		goto d
	default:
		t = f
		u = o
	case 2:
		goto h
	}
i:
	if u == 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn2800(m, t, l0+L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if i != 0 {
		x = i
		d = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 8
	r = p + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if s == q {
		v = r
		goto d
	}
	t = r
	u = s
	goto i
j:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return 0
f:
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(w)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	c = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, x, y, y, l0+U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ab != c {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if G&65280 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	x = R
	d = 0
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		g = c
		goto g
	}
	if A&255 == 10 {
		goto o
	}
	j = c
p:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
	g = j
g:
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(E))) = ar
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if ac == 0 {
		g = C
		goto g
	}
	j = C
	goto p
n:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, o, E, p, q, F, h, G, H, i, I, J, K, r int32
	var d, L, N, O, c, P, Q, R, s, S, T, t, u, v, U, j int32
	var w, V, f, W, x, X, Y, e, y, Z, aa, k, l, ab, z, ac int32
	var ad, n, ae, A, af, B, ag, ah, ai int32
	var aj, ak int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch D - 8 {
	case 0:
		p = g
		goto d
	default:
	case 2:
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 1
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ae == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 28
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	c = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, r, 3, 0, l0+L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+T != c {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if z&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if i != 0 {
		r = i
		d = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if E != 8 {
		goto i
	}
	p = o + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	r = H
	d = 0
	goto f
b:
	m.StepsLeft = b
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto g
	}
	if t&255 == 10 {
		goto m
	}
	j = c
n:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	f = j
g:
	aj = *(*int64)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(x))) = aj
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if U == 0 {
		f = v
		goto g
	}
	j = v
	goto n
k:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, n, F, o, p, q, r, s, G, H, h, t, I, J int32
	var K, L, N, i, O, P, u, d, Q, R, S, c, T, U, V, v int32
	var W, X, w, x, y, Y, j, z, Z, f, aa, A, ab, ac, e, B int32
	var ad, ae, k, l, af, C, ag, ah int32
	var ai, aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch E - 8 {
	case 0:
		o = g
		goto d
	default:
	case 2:
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if K == 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != c {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if C&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto a
m:
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if i != 0 {
		u = i
		d = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2963(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	h = 11252440
	t = H
o:
	if t&255 != 6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	u = I
	d = 0
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto h
	}
	o = n + 8
	goto d
n:
	h = r
	t = s
	goto o
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		f = c
		goto f
	}
	if w&255 == 10 {
		goto p
	}
	j = c
q:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	f = j
f:
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(A))) = ai
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Y == 0 {
		f = y
		goto f
	}
	j = y
	goto q
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, l, E, F, h, s, t, G, H, i, I, c, J, u int32
	var K, v, j, L, N, w, O, e, n, P, Q, o, R, S, T, f int32
	var U, V, k, W, X, Y, Z, aa, x, ab, ac, y, ad, ae, z, af int32
	var p, ag, A, ah, g, ai, q, r, aj, B, ak, al, am int32
	var an int64
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E == 12 {
		goto h
	}
	h = l
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if G == 0 {
		goto j
	}
	i = t
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch J - 8 {
	case 0:
		v = h
		goto d
	default:
	case 2:
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if af == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	if A != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 12 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if B&65280 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
f:
	m.StepsLeft = b - 1
	Fn4336(m, p)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return am + 28
h:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	h = F
	goto i
j:
	m.StepsLeft = b - 1
	Fn2963(m, s, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 11252440
		goto k
	}
a:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	w = Fn4361(m, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = w
	n = w
o:
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	o = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 5, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aa != 15 {
		x = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if K != 8 {
		goto m
	}
	v = u + 8
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	n = N
	goto o
p:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	f = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 5, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == f {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	if Z == 0 {
		x = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W != 1 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	m.StepsLeft = b - 1
	Fn4605(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, O, t, u, P, Q, R, v, w, S, T, x, U, V, W int32
	var X, n, d, i, Y, y, z, o, p, A, B, Z, aa, C, j, D int32
	var k, E, ab, c, F, ac, ad, e, ae, af, q, ag, ah, ai, r, aj int32
	var G, H, ak, I, al, l, h, am, J, an, ao, ap, s, aq, K, ar int32
	var as, at, au, L, av, aw, f int32
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2769(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	if t == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(Q+R&-2)))
	if v == 0 {
		goto j
	}
	n = t
	d = v
k:
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if d != i {
		goto l
	}
	c = n
m:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = F
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ae == 0 {
		s = e
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af != 10 {
		l = e
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ag == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn2967(m, e, g, 2, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = au + 28
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	av = Fn2986(m, l0, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = av
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if P != 1 {
		f = u
		goto c
	}
	L = u
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn4125(m, S, T, 384)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(V+W&-2))) = x
	X = *(*int32)(unsafe.Add(a, _consts[83]))
	n = X
	d = x
	goto k
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	J = am - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ao&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	I = q + 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if al == 0 {
		s = I
		goto e
	}
	l = I
	goto f
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ai&1 != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ak == 1 {
		L = H
		goto g
	}
	f = H
	goto c
l:
	if d == 0 {
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Y&1 != 0 {
		goto s
	}
	C = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == d)
	if j == d {
		k = D
		goto d
	}
	if j != 0 {
		C = j
		goto t
	}
	k = D
d:
	E = k
u:
	if E == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[83]))
	c = ab
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if y == 0 {
		goto v
	}
	z = y + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z - 1
	A = 0
	B = base.B2i32(p != A)
	if p == A {
		k = B
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+284))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+o)))
	if aa != d {
		z = p
		o = o + 4
		goto w
	}
	k = B
	goto d
v:
	E = 0
	goto u
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if aj == 149 {
		f = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = r
	G = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	f = G
	goto c
q:
	m.StepsLeft = b - 1
	Fn4336(m, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3654(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, U, f, V, s, t, u, W, g, X, v, w, Y, x, k int32
	var Z, aa, ab, ac, y, h, ad, ae, l, af, z, ag, A, ah, ai, B int32
	var n, C, aj, D, ak, E, al, am, o, an, F, ao, G, ap, aq, ar int32
	var d, H, I, as, i, J, at, p, j, e, K, au, L, av, aw, ax int32
	var ay, q, az, N, aA, O, aB, aC, aD, aE, aF, aG, P, aH, r, aI int32
	var Q, aJ, R, aK, aL, aM, aN, S int32
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch V - 8 {
	case 0:
		B = f
		goto e
	default:
		g = f
	case 2:
		goto j
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if v == 10 {
		goto l
	}
	x = g
	k = v
m:
	switch k {
	case 0:
		y = 8464064
		goto f
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	ac = Fn2802(m, k)
	a = m.M
	b = m.StepsLeft
	h = ac
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4553(m, 8457689, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if af == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aN
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return S
e:
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if D == 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)+192))
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&1 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if I == i {
		goto c
	}
	if H&4 == 0 {
		goto s
	}
t:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn2575(m, d, aw, i)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if az == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 8
	u = s + t
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if W == t {
		B = u
		goto e
	}
	g = u
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	k = Y
	goto m
f:
	h = y
	goto d
o:
	y = 8477836
	goto f
n:
	h = 8481809
	goto d
p:
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	h = ab + 16
	goto d
a:
	m.StepsLeft = b
	return 0
r:
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + E
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8429930, c+E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if an == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = 0
	goto b
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	aF = m.T0[D].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aI == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aM + 28
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J != 0 {
		goto u
	}
	p = I
v:
	j = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto x
	}
	if i != j {
		goto y
	}
	L = 1
z:
	if L != 0 {
		goto c
	}
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = at
	goto v
y:
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j = av
	goto w
x:
	e = i
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if base.B2i32(e == K)|base.B2i32(p == e) != 0 {
		L = base.B2i32(e != K)
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e = au
	goto A
}
func Fn3660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, x, y, e, z, n, A, o, B, C, D, E, g, F, G int32
	var p, i, H, I, d, J, K, h, L, N, O, j, P, q, Q, r int32
	var R, S, T, s, U, V, f, W, X, t, Y, u, k, Z, v, aa int32
	var w, ab, ac, ad, ae int32
	var af, ag, ah, ai int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l == 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + p
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if H == 12 {
		goto e
	}
	d = i
f:
	if l != 1 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8494224, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if P == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	ad = Fn3383(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b
	return ad
d:
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8494224, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	if c == 0 {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 10 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
		ag = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ag
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		goto a
	}
b:
	m.StepsLeft = b
	return 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
i:
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	goto a
e:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = I
	goto f
c:
	if c != 0 {
		goto j
	}
	u = p
k:
	k = u + l0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	h = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
	ah = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T == 10 {
		goto l
	}
	m.StepsLeft = b - 1
	f = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149698
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	t = f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = Y
	goto k
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	t = V
	goto m
}
func Fn3672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, e, L, h, q, r, s, t, u, v, w, N, O, x, P, Q int32
	var y, g, i, R, S, z, T, U, k, V, W, X, c, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, A, ah, l, ai, aj, B, ak, d, al, C int32
	var am, an, D, n, j, ao, E, ap, aq, F, G, H, o, ar, p, as int32
	var at, f, I, au, av, J int32
	K = m.G0
	e = K - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch q - 8 {
	case 0:
		y = h
		goto d
	default:
		v = h
		w = q
	case 2:
		goto f
	}
g:
	if w == 0 {
		goto h
	}
	x = v
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3663(m, x, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = av
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return J
d:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = R + S
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if i == T {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+60))
	m.StepsLeft = b - 1
	c = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, e+12, V, k+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ad&12 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != g {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = af + ag
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = i
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		d = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto m
	}
	B = l
n:
	if B != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn2975(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = c
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&16 != 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = an
	n = 2097928
p:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = j + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap != 1 {
		goto q
	}
	H = E
r:
	o = H << 4
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(ar-p) < uint32(o) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = p + o
	f = p
	I = n
t:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	J = l1 + 28
	goto j
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 8
	t = r + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if u == s {
		y = t
		goto d
	}
	v = t
	w = u
	goto g
h:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	if O != 0 {
		goto b
	}
	x = 11252440
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(z+4)))
	d = U
	goto c
l:
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn2950(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+l)))
	B = aj
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	D = i
	n = 0
	goto p
q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(F) < uint32(j) {
		goto u
	}
	G = j
v:
	H = aq + E - G
	goto r
u:
	G = F
	goto v
s:
	m.StepsLeft = b - 1
	as = Fn2920(m, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	I = n | 262144
	goto t
}
func Fn3675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, U, V, x, W, X, Y, y, c, z, A, l, B int32
	var C, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, D, al int32
	var n, am, an, E, ao, e, ap, aq, F, G, g, ar, H, I, o, p int32
	var J, K, as, at, L, h, N, i, O, au, q, j, k, av, P, aw int32
	var ax, Q, R, S, r, ay, s, az, aA, aB, aC, f, T, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn4125(m, U, V, 512)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = X
	c = x
	z = Y
i:
	A = *(*int32)(unsafe.Add(a, uint32(z+y+4)))
	if A != 0 {
		e = A
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if C != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ab = Fn2578(m, c, B, l+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
k:
	if d == 0 {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ag&12 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if ai&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aj + ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = c
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 2 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto m
	}
	E = n
n:
	if E != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn2975(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = d
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&16 != 0 {
		q = c
		j = 0
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aq != 8 {
		goto g
	}
	F = 776
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c == g {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar&1 != 0 {
		goto p
	}
	L = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(h == c)
	if h == c {
		i = N
		goto d
	}
	if h != 0 {
		L = h
		goto q
	}
	i = N
d:
	O = i
r:
	if O == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = au
	j = F
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+44))
	P = k + av + 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 1 {
		goto s
	}
	S = P
t:
	r = S << 4
	ay = *(*int32)(unsafe.Add(a, _consts[89]))
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(r) <= uint32(ay-s) {
		goto u
	}
	m.StepsLeft = b - 1
	az = Fn2920(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = az
	T = j | 262144
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
u:
	*(*int32)(unsafe.Add(a, _consts[90])) = s + r
	f = s
	T = j
	goto v
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
h:
	y = t
	c = v
	z = u
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Z = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn2950(m, c, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	am = *(*int32)(unsafe.Add(a, _consts[41]))
	an = *(*int32)(unsafe.Add(a, uint32(am+n)))
	E = an
	goto n
g:
	m.StepsLeft = b - 1
	Fn2951(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
o:
	q = G
	j = F
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if H == 0 {
		goto w
	}
	I = H + 1
	o = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = I - 1
	J = 0
	K = base.B2i32(p != J)
	if p == J {
		i = K
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+284))
	at = *(*int32)(unsafe.Add(a, uint32(as+o)))
	if at != c {
		I = p
		o = o + 4
		goto x
	}
	i = K
	goto d
w:
	O = 0
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Q) < uint32(k) {
		goto y
	}
	R = k
z:
	S = ax + P - R
	goto t
y:
	R = Q
	goto z
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, u, v, T, U, k, V, W, X, d, Y, l, w, x, Z int32
	var n, y, z, aa, ab, ac, ad, c, ae, af, ag, ah, o, ai, aj, A int32
	var ak, al, am, B, C, f, an, D, E, p, q, F, G, ao, ap, H int32
	var g, I, h, J, aq, r, i, j, ar, K, as, at, L, N, O, s int32
	var au, t, av, aw, e, P, ax, ay, az, aA, Q, aB, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(R+S)))
	if u == 0 {
		goto j
	}
	d = u
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Y
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch w - 6 {
	case 0:
		n = l
		goto e
	case 1, 2, 3:
		goto c
	case 4:
		goto l
	default:
	}
	if w == 0 {
		goto m
	}
c:
	Q = 0
	m.StepsLeft = b - 1
	Fn4551(m, Q, 8472805, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	k = Fn4125(m, T, U, 512)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = k
	d = k
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[83]))
	if aA != 0 {
		goto b
	}
	goto c
f:
	if c == 0 {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto o
	}
	A = o
p:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2975(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&16 != 0 {
		r = d
		i = 0
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto i
	}
	B = 776
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if d == f {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 != 0 {
		goto r
	}
	H = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(g == d)
	if g == d {
		h = I
		goto d
	}
	if g != 0 {
		H = g
		goto s
	}
	h = I
d:
	J = h
t:
	if J == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = aq
	i = B
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = j + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 1 {
		goto u
	}
	O = K
v:
	s = O << 4
	au = *(*int32)(unsafe.Add(a, _consts[89]))
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(au-t) < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = t + s
	e = t
	P = i
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
y:
	m.StepsLeft = b - 1
	ac = Fn2578(m, d, y, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if z == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if Z != 6 {
		goto c
	}
	n = x + 8
	goto e
n:
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn2950(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
	goto p
i:
	m.StepsLeft = b - 1
	Fn2951(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
q:
	r = C
	i = B
	goto h
r:
	D = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if D == 0 {
		goto z
	}
	E = D + 1
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = E - 1
	F = 0
	G = base.B2i32(q != F)
	if q == F {
		h = G
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+284))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+p)))
	if ap != d {
		E = q
		p = p + 4
		goto A
	}
	h = G
	goto d
z:
	J = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(j) {
		goto B
	}
	N = j
C:
	O = at + K - N
	goto v
B:
	N = L
	goto C
w:
	m.StepsLeft = b - 1
	av = Fn2920(m, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	P = i | 262144
	goto x
}
func Fn3683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, u, U, V, n, v, w, W, X, Y, Z, d int32
	var aa, ab, ac, ad, ae, af, ag, ah, x, ai, o, aj, ak, y, al, e int32
	var am, an, z, A, i, ao, B, C, p, q, D, E, ap, aq, F, j int32
	var G, k, H, ar, as, r, at, I, J, au, av, h, g, l, aw, K int32
	var ax, ay, L, N, O, s, az, t, aA, aB, f, P, aC, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn4122(m, 0, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = S + T
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == U {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if w != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn2578(m, c, v, n+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
i:
	if d == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ad&12 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if af&2 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ag + ah
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai != 2 {
		e = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto k
	}
	y = o
l:
	if y != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn2975(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = d
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&16 == 0 {
		goto m
	}
	r = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(at&15-I) {
		h = c
		g = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if au != 8 {
		h = J
		g = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+16))
	h = av
	g = r
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = l + aw + 3
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax != 1 {
		goto n
	}
	O = K
o:
	s = O << 4
	az = *(*int32)(unsafe.Add(a, _consts[89]))
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(az-t) < uint32(s) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = s + t
	f = t
	P = g
q:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aD
a:
	m.StepsLeft = b
	return 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e = V
	goto d
h:
	m.StepsLeft = b - 1
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn2950(m, c, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, _consts[41]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	y = ak
	goto l
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if an != 8 {
		goto r
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if c == i {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ao&1 != 0 {
		goto t
	}
	F = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto u
	}
	k = G
e:
	H = k
v:
	if H != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = ar
		g = z
		goto c
	}
r:
	m.StepsLeft = b - 1
	Fn2951(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
s:
	h = A
	g = z
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if B == 0 {
		goto w
	}
	C = B + 1
	p = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		k = E
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+284))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	if aq != c {
		C = q
		p = p + 4
		goto x
	}
	k = E
	goto e
w:
	H = 0
	goto v
n:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+56))
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(L) < uint32(l) {
		goto y
	}
	N = l
z:
	O = ay + K - N
	goto o
y:
	N = L
	goto z
p:
	m.StepsLeft = b - 1
	aA = Fn2920(m, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	P = g | 262144
	goto q
}
func Fn3686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, S, T, l, u, v, U, n, w, x, V, W, X, Y, c int32
	var Z, aa, ab, ac, o, ad, ae, y, af, ag, ah, z, A, h, ai, B int32
	var C, p, q, D, E, aj, ak, F, i, G, j, H, al, am, r, an int32
	var I, J, ao, ap, g, f, k, aq, K, ar, as, L, N, O, s, at int32
	var t, au, av, e, P, aw, ax, ay, Q, az, aA int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn4122(m, 0, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch u - 6 {
	case 0:
		n = l
		goto f
	case 1, 2, 3:
		goto d
	case 4:
		goto i
	default:
	}
	if u == 0 {
		goto j
	}
d:
	Q = 0
	m.StepsLeft = b - 1
	Fn4551(m, Q, 8472805, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[83]))
	if ay != 0 {
		goto b
	}
	goto d
g:
	if c == 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	y = o
m:
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2975(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&16 == 0 {
		goto n
	}
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(an&15-I) {
		g = d
		f = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ao != 8 {
		g = J
		f = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ap
	f = r
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = k + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 1 {
		goto o
	}
	O = K
p:
	s = O << 4
	at = *(*int32)(unsafe.Add(a, _consts[89]))
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(at-t) < uint32(s) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = t + s
	e = t
	P = f
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
s:
	m.StepsLeft = b - 1
	X = Fn2578(m, d, w, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if x == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto d
	}
	n = v + 8
	goto f
k:
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn2950(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, _consts[41]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	y = ae
	goto m
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 8 {
		goto t
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if d == h {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto v
	}
	F = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == d)
	if i == d {
		j = G
		goto e
	}
	if i != 0 {
		F = i
		goto w
	}
	j = G
e:
	H = j
x:
	if H != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = al
		f = z
		goto c
	}
t:
	m.StepsLeft = b - 1
	Fn2951(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	g = A
	f = z
	goto c
v:
	B = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if B == 0 {
		goto y
	}
	C = B + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+284))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	if ak != d {
		C = q
		p = p + 4
		goto z
	}
	j = E
	goto e
y:
	H = 0
	goto x
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto A
	}
	N = k
B:
	O = as + K - N
	goto p
A:
	N = L
	goto B
q:
	m.StepsLeft = b - 1
	au = Fn2920(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	P = f | 262144
	goto r
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, K, L, N, O, P, k, l, s, Q, t, n, u, h, i int32
	var R, v, S, T, w, o, x, p, f, U, V, W, j, X, y, Y int32
	var Z, z, c, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, A, B int32
	var q, al, am, an, d, g, ao, ap, C, aq, D, E, ar, F, as, G int32
	var H, at, au int32
	var r, av, I float64
	_ = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if K&10 != 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if L&16 == 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = P
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l+(s|Q)<<2)))
	if t == -1 {
		goto d
	}
	n = t + l
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if u == e {
		p = n
		goto e
	}
	h = n
	i = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(R != s) != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != S {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn6131(m, i+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		p = h
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w == -1 {
		goto d
	}
	o = w + l
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x != e {
		h = o
		i = x
		goto m
	}
	p = o
e:
	f = p
n:
	if f == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 12 {
		goto p
	}
	j = f
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X&1 == 0 {
		goto r
	}
	c = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aa - 3 {
	case 0:
		goto b
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	}
A:
	d = 0
a:
	g = d ^ 1
g:
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
	if ao != 0 {
		goto B
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C != 18 {
		goto C
	}
	if g&1 != 0 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ar != 1 {
		G = E
		goto h
	}
	H = E
E:
	m.StepsLeft = b - 1
	at = Fn2986(m, l0, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	m.StepsLeft = b
	return at
i:
	k = 11252608
	goto l
j:
	m.StepsLeft = b - 1
	N = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto k
	}
c:
	m.StepsLeft = b
	return 0
d:
	f = 0
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = U
	goto g
p:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	j = W
	goto q
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 10 {
		goto F
	}
	z = y
G:
	g = base.B2i32(1 < uint32(z&255))
	goto g
F:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	z = Z
	goto G
t:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(an != 0)
	goto a
b:
	d = 1
	goto a
u:
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(r, r) != 0 {
		goto H
	}
	I = r
I:
	if base.F64_ne(I, float64(0)) != 0 {
		goto b
	}
	goto A
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 1 < uint32(B) {
		goto b
	}
	q = 0
	if B == q {
		d = q
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if al == 48 {
		d = q
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	d = base.B2i32(ak != 0)
	goto a
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if ag == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	d = ah
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = base.B2i32(ad != 0)
	goto a
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ab + 8
	goto s
H:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	I = av
	goto I
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap
h:
	m.StepsLeft = b
	return G
J:
	if g&1 == 0 {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if as == 1 {
		H = F
		goto E
	}
	G = F
	goto h
C:
	if C == 34 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto L
	}
	D = 2
M:
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = D
	m.StepsLeft = b
	return l1 + 28
L:
	D = 3
	goto M
D:
	m.StepsLeft = b
	return l1 + 56
K:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, q, r, H, I, s, h, J, K, L, t, d, u, v, N int32
	var i, w, x, j, O, P, f, k, y, l, Q, R, z, S, T, n int32
	var g, U, A, V, B, C, D, o, W, p, X, Y, e, E, Z, aa int32
	var ab, ac, ad, ae, af, ag, F int32
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if H != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, q, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 11252440
e:
	h = 0
	m.StepsLeft = b - 1
	J = Fn2891(m, s, h, h, h, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 16
	m.StepsLeft = b - 1
	Fn4553(m, 8435159, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4610(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ag
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return F
d:
	s = r
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	if L != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&4194304 != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = 35652360
	k = P
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 2 {
		n = y
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto k
	}
	z = l
l:
	if z != 0 {
		n = 2
		goto c
	}
	m.StepsLeft = b - 1
	Fn2975(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = T
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+44))
	A = g + U + 3
	if n != 1 {
		goto m
	}
	D = A
n:
	o = D << 4
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(W-p) < uint32(o) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = p + o
	e = p
	E = f
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	F = l1 + 28
	goto h
i:
	v = d - 48
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto q
	}
	w = 37748736
r:
	if i != 0 {
		goto s
	}
	x = t
t:
	f = u&8388608 | w
	k = x
	goto b
q:
	w = 37749512
	goto r
s:
	x = i
	goto t
j:
	f = 33554432
	k = t
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	z = R
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)+56))
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(B) < uint32(g) {
		goto u
	}
	C = g
v:
	D = V + A - C
	goto n
u:
	C = B
	goto v
o:
	m.StepsLeft = b - 1
	X = Fn2920(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	E = f | 262144
	goto p
}
func Fn3722(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, e, H, I, J, K, l, L, n, N, o, O, P, p int32
	var q, Q, R, S, T, r, U, h, V, s, W, t, X, Y, d, Z int32
	var aa, ab, ac, ad, u, v, ae, af, i, ag, w, ah, x, ai, aj, ak int32
	var al, am, y, an, ao, ap, z, A, aq, B, j, ar, as, at, au, C int32
	var f, av, aw, ax, k, ay, D, az, E, aA, aB, aC, g int32
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H - 6 {
	case 0:
		goto i
	default:
		d = e
	case 4:
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if 0 <= aa {
		goto l
	}
m:
	ap = *(*int32)(unsafe.Add(a, _consts[83]))
	if ap == 0 {
		goto n
	}
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ay == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	E = az - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aC + 28
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = p + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if Q != 6 {
		d = q
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if V == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = W - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	g = l1 + 28
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if L == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	o = N - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4610(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	g = l1 + 28
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ab == 1 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if w&65280 != 0 {
		goto q
	}
r:
	x = c + 8
	m.StepsLeft = b - 1
	ai = Fn2828(m, x, c+28, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
p:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8504084, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	if ae == v {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = af
	goto b
q:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
	goto r
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + am
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	m.StepsLeft = b - 1
	Fn4337(m, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto t
	}
	B = d
	j = z
u:
	switch j {
	case 0:
		C = 8464064
		goto h
	default:
	case 2:
		goto v
	case 3:
		goto w
	case 8:
		goto x
	}
	m.StepsLeft = b - 1
	au = Fn2802(m, j)
	a = m.M
	b = m.StepsLeft
	f = au
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4553(m, 8458756, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto o
t:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	j = aq
	goto u
h:
	f = C
	goto c
w:
	C = 8477836
	goto h
v:
	f = 8481809
	goto c
x:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	f = at + 16
	goto c
}
func Fn3812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, A, n, f, e, c, B, C, o, p, i, D, E, F, G int32
	var H, I, J, K, L, N, O, P, d, Q, R, j, S, q, T, r int32
	var U, V, W, X, Y, g, Z, aa, s, ab, ac, t, ad, u, ae, af int32
	var ag, ah, k, ai, v, aj, w, ak, al, x int32
	var l, am, y float64
	var an int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if A == 10 {
		goto g
	}
	f = h
	e = 0
h:
	c = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 3 {
	case 0:
		goto b
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	}
q:
	d = 0
a:
	Q = *(*int32)(unsafe.Add(a, _consts[83]))
	if Q != 0 {
		goto r
	}
	if d != 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ai == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aj - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
e:
	x = l1 + 28
t:
	m.StepsLeft = b
	return x
g:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	f = n + 8
	e = n
	goto h
b:
	d = 1
	goto a
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(P != 0)
	goto a
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	c = O + 8
	goto i
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = base.B2i32(N != 0)
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	if I == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	d = J
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	d = base.B2i32(F != 0)
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 1 < uint32(p) {
		goto b
	}
	i = 0
	if p == i {
		d = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if D == 48 {
		d = i
		goto a
	}
	goto b
k:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(l, l) != 0 {
		goto u
	}
	y = l
v:
	if base.F64_ne(y, float64(0)) != 0 {
		goto b
	}
	goto q
u:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		am = *(*float64)(unsafe.Add(a, uint32(c)))
		y = am
		goto v
	}
c:
	m.StepsLeft = b
	return 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if S == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	r = T - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X
s:
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(g))) = an
	if e == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	s = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s == 0 {
		goto w
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ac == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ae != 1 {
		x = u
		goto t
	}
	m.StepsLeft = b - 1
	af = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	m.StepsLeft = b
	return af
w:
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn3844(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, n, d, g, B, C, e, D, E, F, G int32
	var f, o, h, i, H, p, I, J, K, q, L, r, N, O, s, j int32
	var k, P, l, Q, R, t, u, S, T, U, v int32
	var V, W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	o = g
h:
	if o&255 == 10 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 != 0 {
		goto j
	}
	t = l
k:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= S {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	x = Fn3828(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return x
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	s = O
	goto d
f:
	if g == 10 {
		goto n
	}
	if g == 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	e = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	s = e
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto p
g:
	m.StepsLeft = c - 1
	Fn2963(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	f = 11252440
	o = G
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = R
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto m
}
func Fn3861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ab, c, ac, r, ad, ae, G, af, ag, j, k, ah, ai, s, aj int32
	var H, t, u, v, I, J, K, w, L, x, ak, y, N, al, O, z int32
	var P, l, n, am, Q, an, ao, R, A, S, B, o, C, ap, aq, ar int32
	var as, at, au, av, aw, h, T, p, U, q, D, E, ax, i, g, ay int32
	var az, F, aA, e, aB, f, aC, V, aD, aE, aF, W, aG, X, aH, Y int32
	var Z, aI, aa, aJ int32
	var aK int64
	_ = ak
	d = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = d + 16
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	G = ae - 1
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(af*24) <= uint32(G) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[94]))
	j = ag + G
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k == c {
		h = j
		goto e
	}
	if k == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != ai {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != aj {
		goto a
	}
	H = 16
	t = 0
	if s == t {
		x = t
		goto f
	}
	u = k + H
	v = c + H
	I = s
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J == K {
		goto l
	}
	x = J - K
f:
	if x == 0 {
		h = j
		goto e
	}
a:
	ak = 11252608
	y = *(*int32)(unsafe.Add(a, _consts[94]))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, _consts[95]))
	O = *(*int32)(unsafe.Add(a, uint32(y+(N|al)<<2)))
	if O == -1 {
		goto g
	}
	z = O + y
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if P == c {
		B = z
		goto h
	}
	l = z
	n = P
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(am != N) != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != an {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn6131(m, n+16, c+16, Q)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		B = l
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if R == -1 {
		goto g
	}
	A = R + y
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S != c {
		l = A
		n = S
		goto m
	}
	B = A
h:
	o = B
n:
	if o == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(au+av))) = o - aw + 1
	h = o
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 12 {
		q = h
		D = T
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if U != 0 {
		q = p
		D = U
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	i = p
p:
	m.StepsLeft = b - 1
	g = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149698
	aK = *(*int64)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	F = g
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aB != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = F
b:
	aa = d + 28
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+52))))
	if aJ == 168 {
		d = aa
		goto j
	}
	m.StepsLeft = b
	return aa
c:
	if D&255 != 10 {
		i = q
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ax + 1
	F = E
	goto q
l:
	w = 1
	L = I - w
	if L != 0 {
		u = u + w
		v = v + w
		I = L
		goto k
	}
	x = t
	goto f
g:
	o = 0
	goto n
o:
	m.StepsLeft = b - 1
	C = Fn4455(m, 11252608, c, 11252440)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		ar = *(*int32)(unsafe.Add(a, uint32(r)))
		as = *(*int32)(unsafe.Add(a, _consts[94]))
		*(*int32)(unsafe.Add(a, uint32(aq+ar))) = C - as + 1
		at = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
		q = C
		D = at
		goto c
	}
d:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	V = aC - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W == 26 {
		goto t
	}
	Y = f
	Z = W
u:
	if Z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, Y)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, _consts[83]))
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if aG&2 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	Z = aH
	goto u
}
func Fn3877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, T, h, c, U, V, w, W, X, l, x, n, i, j, y int32
	var o, z, A, Y, p, e, B, Z, aa, C, ab, ac, D, E, ad, F int32
	var ae, G, H, I, q, J, K, r, k, f, s, t, L, N, af, u int32
	var g, O, ag, ah, P, ai, aj, Q, R, ak, S int32
	v = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(S))) = 10170688
c:
	m.StepsLeft = b
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	c = Fn4431(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + V
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	m.StepsLeft = b - 1
	Fn4434(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = X + l<<4
	if uint32(d) <= uint32(h) {
		goto d
	}
	n = h
	i = v
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = x + i
	if n != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+56))
	F = 4
	ae = *(*int32)(unsafe.Add(a, uint32(E)+44))
	G = h
	H = h + l
	I = j
	q = l0 + ad<<(uint(F)%32) + ae<<(uint(F)%32) + 48
g:
	J = d - G
	if uint32(J) <= uint32(d) {
		goto h
	}
	K = 0
i:
	r = K
	k = H
	f = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	G = 0
	H = l
	I = x
	q = l0 + 48
	goto g
f:
	y = l0 + i
	o = *(*int32)(unsafe.Add(a, uint32(y+56)))
	if o == 0 {
		goto l
	}
	z = y + 48
	if o&255 == 10 {
		goto m
	}
	p = o
	e = z
n:
	if p&65280 != 0 {
		goto o
	}
	C = p
p:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ab
	D = C
q:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = D
	n = n - 1
	i = i + 16
	goto e
l:
	D = 1
	goto q
m:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	p = Y
	e = A + 8
	goto n
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = aa
	goto p
h:
	K = J
	goto i
k:
	s = f + I
	t = *(*int32)(unsafe.Add(a, uint32(q+f+8)))
	if t == 0 {
		goto r
	}
	L = q + f
	if t&255 == 10 {
		goto s
	}
	u = t
	g = L
t:
	if u&65280 != 0 {
		goto u
	}
	P = u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	*(*int32)(unsafe.Add(a, uint32(s+4))) = ai
	Q = P
w:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = Q
	R = 1
	r = r - R
	k = k + R
	f = f + 16
	goto j
r:
	Q = 1
	goto w
s:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	af = *(*int32)(unsafe.Add(a, uint32(N)+16))
	u = af
	g = N + 8
	goto t
u:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = ah
	goto v
}
func Fn3885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, l, n, A, B, C, o, D, p, E, F, G, f, q, r int32
	var i, s, H, I, c, J, K, L, t, u, j, N, O, P, Q, R int32
	var S, T, U, V, W, X, d, e, Y, Z, v, aa, w, x, ab, ac int32
	var ad, g int32
	var k, ae, y float64
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = l & -2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto h
	case 1:
		goto g
	default:
	}
f:
	m.StepsLeft = b - 1
	E = Fn2961(m, h+12, n, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = E
	q = G
i:
	r = 1
	if q&r == 0 {
		goto j
	}
	if f == 0 {
		e = r
		goto b
	}
	c = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch J - 3 {
	case 0:
		goto c
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	default:
	}
s:
	d = 0
a:
	e = d ^ 1
b:
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	if Y != 0 {
		goto t
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto u
	}
	if e != 0 {
		g = l1 + 56
		goto d
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ab != 1 {
		g = x
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn2986(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	g = ac
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(D+n+4)))
	if p != 0 {
		f = p
		q = l
		goto i
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(C&15-o) {
		goto f
	}
	goto g
e:
	m.StepsLeft = b
	return 0
j:
	i = 0
	if f == i {
		e = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(s) < 2 {
		e = i
		goto b
	}
	if s != 10 {
		e = 1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	e = base.B2i32(I != 1)
	goto b
w:
	d = 1
	goto a
c:
	goto w
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	c = X + 8
	goto k
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = base.B2i32(W != 0)
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if S == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	d = T
	goto a
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	d = base.B2i32(P != 0)
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto c
	}
	j = 0
	if u == j {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if N == 48 {
		d = j
		goto a
	}
	goto c
m:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(k, k) != 0 {
		goto x
	}
	y = k
y:
	if base.F64_ne(y, float64(0)) != 0 {
		goto c
	}
	goto s
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(K != 0)
	goto a
x:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	y = ae
	goto y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Z
	goto d
z:
	if e == 0 {
		g = l1 + 56
		goto d
	}
	goto v
u:
	if v == 34 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto A
	}
	w = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = w
	g = l1 + 28
	goto d
A:
	w = 3
	goto B
}
func Fn3919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, e, u, f, v, w, ab, o, G, k, ac, x, y, H, I int32
	var h, p, ad, ae, J, i, af, ag, ah, ai, aj, ak, al, l, am, an int32
	var ao, K, ap, L, aq, ar, as, at, au, av, aw, d, N, ax, ay, z int32
	var A, az, O, B, P, q, r, aA, Q, aB, aC, R, C, S, D, T int32
	var aD, n, j, aE, aF, aG, U, aH, V, aI, W, X, s, aJ, aK, E int32
	var t int32
	var c, Y, F, Z float64
	_ = ax
	aa = m.G0
	g = aa - 16
	m.G0 = g
	e = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch u - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
	case 7:
		goto v
	case 8:
		goto w
	}
	if 1 < uint32(u) {
		goto x
	}
	if u == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8510010, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
z:
	aw = *(*int32)(unsafe.Add(a, _consts[24]))
	d = aw
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto A
	}
	z = N
B:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A+(az|z)<<2)))
	if O == -1 {
		goto i
	}
	B = O + A
	P = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if P == d {
		D = B
		goto j
	}
	q = B
	r = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aA != z) != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != aB {
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn6131(m, r+16, d+16, Q)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		D = q
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if R == -1 {
		goto i
	}
	C = R + A
	S = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if S != d {
		q = C
		r = S
		goto C
	}
	D = C
j:
	T = D
D:
	t = base.B2i32(T != 0)
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE&4 != 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aI|j)<<2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto g
	}
	s = X + V
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j == aJ {
		goto G
	}
l:
	W = s + 12
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	j = n
	goto f
m:
	t = 0
	goto e
x:
	m.StepsLeft = b - 1
	Fn3443(m, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
v:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	n = at
	goto d
r:
	n = 1
	goto d
q:
	n = 0
	goto d
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ai&64 == 0 {
		goto H
	}
I:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto J
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto K
	}
	l = base.I32_trunc_sat_f64_s(c)
n:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(l)) == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&64 != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	if K != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4478(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto m
w:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ah + 8
	goto p
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	n = ag
	goto d
u:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		d = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= 47 {
		goto N
	}
O:
	o = f + 16
	G = g + 12
	k = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = base.B2i32(ac == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(o+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		i = k
		goto b
	}
	H = w - x
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= y) != 0 {
		i = k
		goto b
	}
	h = y - 48
	p = x + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	if w == p {
		goto Q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	J = (ae - 48) & 255
	if 9 < uint32(J) {
		i = k
		goto b
	}
	h = h*10 + J
	p = p + 1
	goto P
N:
	if v != 45 {
		d = f
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ab-58)&255) < 246 {
		d = f
		goto c
	}
	goto O
R:
	if i == 0 {
		d = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = af
	goto f
b:
	goto R
Q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad == 45 {
		goto S
	}
	if h < 0 {
		i = k
		goto b
	}
T:
	i = 1
	goto b
S:
	if h-1 < 0 {
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0 - h
	goto T
H:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj + 1
	goto I
J:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		l = 0
		goto n
	}
a:
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Y)), c)
	if base.F64_lt(F, float64(0)) != 0 {
		goto U
	}
	Z = F
V:
	l = base.I32_trunc_sat_f64_u(Z)
	goto n
U:
	Z = base.F64_add(base.F64_ceil(F), Y)
	goto V
L:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto M
o:
	L = 0
	aq = *(*int32)(unsafe.Add(a, _consts[83]))
	if aq == L {
		j = l
		goto f
	}
	t = L
	goto e
y:
	m.StepsLeft = b - 1
	Fn2957(m, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	ax = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = ay
	goto B
i:
	T = 0
	goto D
W:
	t = base.B2i32(E != 0)
	goto e
h:
	goto W
g:
	E = 0
	goto h
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aF) <= uint32(j) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aG + j<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aH != 0 {
		E = U
		goto h
	}
	goto g
G:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aK == 0 {
		E = s
		goto h
	}
	goto l
	goto l
}
func Fn4067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, g, P, s, t, Q, u, R, v, S, T, k, U, w, V int32
	var x, l, W, d, e, X, Y, Z, y, aa, ab, ac, n, ad, z, ae int32
	var A, B, af, C, D, h, ag, ah, o, f, E, F, G, ai, p, H int32
	var aj, i, ak, I, al, am, q, an, J, ao, K, ap, aq, ar, r, as int32
	var L, at, N, j, au, av, aw int32
	var ax int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch P - 7 {
	case 0:
		l = g
		goto e
	default:
		u = g
	case 3:
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 1 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = b - 1
	Fn3486(m, u, c+v, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	j = k
c:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == 4 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3482(m, l, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ad == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		j = n
		goto c
	}
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if Q == 7 {
		l = t
		goto e
	}
	u = t
	goto j
k:
	v = 16
	goto l
b:
	m.StepsLeft = b
	return 0
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2947(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if as == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto a
	}
	j = r
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E&65280 == 0 {
		i = f
		goto g
	}
	if E&255 == 10 {
		goto n
	}
	p = f
o:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	i = p
g:
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(I))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if an == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K == 0 {
		j = q
		goto c
	}
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = B + (af|d)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto r
	}
	h = D + B
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == ag {
		goto s
	}
t:
	C = h + 12
	goto q
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if X&4 == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Y) <= uint32(d) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = Z + d<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aa != 0 {
		f = y
		goto f
	}
	goto d
u:
	if o == 0 {
		goto d
	}
	f = o
	goto f
h:
	goto u
r:
	o = 0
	goto h
s:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ah == 0 {
		o = h
		goto h
	}
	goto t
n:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = F + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ai == 0 {
		i = G
		goto g
	}
	p = G
	goto o
}
func Fn4076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, p, d, q, w, r, x, H, h, i, I, y, J, K, j, k int32
	var L, z, N, O, c, A, P, e, Q, R, s, S, T, U, V, B int32
	var W, f, g, X, Y, l, t, Z, C, aa, ab, D, ac, ad, ae, n int32
	var af, ag, o, u, ah, E, ai, aj, v, F, ak, al int32
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = l0 + G
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	w = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(w) < uint32(d) {
		goto f
	}
	r = w
g:
	x = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if H&4 != 0 {
		goto h
	}
	j = x + d*24
	k = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == r {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if O == 0 {
		goto k
	}
	c = j
	A = k + 1
l:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Q == 0 {
		n = e
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 10 {
		goto m
	}
	f = e
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 10 {
		goto o
	}
	l = c
p:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if C&65280 != 0 {
		goto q
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = aj + 28
d:
	m.StepsLeft = b
	return v
f:
	r = d
	goto g
e:
	m.StepsLeft = b - 1
	ak = Fn2986(m, l0, F)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	m.StepsLeft = b
	return ak
t:
	c = h
	A = i + 1
	goto l
h:
	h = x + d<<4
	i = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if K != 0 {
		goto t
	}
	h = h + 16
	i = i + 1
	goto u
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = l1 + I
	J = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if J != 1 {
		v = y
		goto d
	}
	F = y
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = l1 + L
	N = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if N == 1 {
		F = z
		goto e
	}
	v = z
	goto d
k:
	j = j + 24
	k = k + 1
	goto i
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af == 10 {
		goto w
	}
	o = c
x:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	if E&65280 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if S != 0 {
		goto y
	}
	B = s + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if W == 0 {
		n = B
		goto c
	}
	f = B
	goto n
y:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = b - 1
	Fn2967(m, e, c, 8, int32(uint32(U)>>31))
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Y + 8
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
	goto r
s:
	m.StepsLeft = b - 1
	Fn4336(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
w:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	o = ag + 8
	goto x
}
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, h, g, n, z, o, i, A, B, d, C, D, E, j int32
	var p, k, F, G, e, H, I, q, r, J, K, L, N, O, P, l int32
	var Q, R, S, T, U, V, W, X, s, Y, Z, aa, ab, t, ac, ad int32
	var ae, af, c int32
	var ag, ah, u, ai, aj, v, ak, al, w float64
	f = 0
	if base.B2i32(l0 != 53)&base.B2i32(l0 != 8) == f {
		goto g
	}
	if base.B2i32(int32(1)<<(uint(l0)%32)&7934 == 0)|base.B2i32(12 < uint32(l0)) != 0 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 7 {
		goto h
	}
	if l0 != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto c
	}
	c = f
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 7 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b
	return base.B2i32(y == 7)
e:
	if j == 6 {
		goto i
	}
j:
	q = l0 & 14
	if base.B2i32(q != 6)&base.B2i32(2 < uint32(n)) == 0 {
		goto k
	}
l:
	switch l0 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 != 12 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	aj = Fn4360(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	v = aj
q:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae == 5 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4360(m, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = al
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto c
	}
d:
	c = 0
	goto a
f:
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	m.StepsLeft = b - 1
	C = Fn4343(m, i+16, B, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = o
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j = E
	goto e
t:
	if h != 6 {
		j = g
		goto e
	}
	goto f
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 7 {
		goto c
	}
	n = l0 - 9
	if 2 < uint32(n) {
		goto t
	}
	if h != 6 {
		j = g
		goto e
	}
	if g != 6 {
		goto f
	}
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	p = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < F {
		c = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = 0
	m.StepsLeft = b - 1
	H = Fn4343(m, k+16, G, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = p
		goto a
	}
	goto j
k:
	r = 1
	m.StepsLeft = b - 1
	J = Fn4188(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = r
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4188(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = r
		goto a
	}
	goto l
n:
	l = 1
	m.StepsLeft = b - 1
	Q = Fn4188(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = l
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn4188(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4350(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	s = W
v:
	if s != 0 {
		goto d
	}
	c = l
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 5 {
		goto w
	}
	m.StepsLeft = b - 1
	ah = Fn4360(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = ah
x:
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	goto d
w:
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = ag
	goto x
u:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = V
	goto v
o:
	if q != 6 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn4350(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = aa
z:
	if t < 0 {
		goto c
	}
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Z
	goto z
p:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = ai
	goto q
r:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = ak
	goto s
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, j, V, W, aR, X, aS, aT, aU, g, t, Y, aV, Z, aW, aX int32
	var aY, k, aa, ab, aZ, ac, a0, h, u, f, ad, a1, ae, af, ag, v int32
	var w, x, y, a2, a3, ah, ai, z, a4, A, B, a5, aj, a6, a7, C int32
	var ak, al, am, an, a8, a9, D, E, ba, ao, F, ap, l, n, bb, aq int32
	var bc, bd, ar, G, as, H, I, at, be, bf, au, bg, av, aw, bh, bi int32
	var J, K, bj, ax, L, ay, o, p, bk, az, bl, bm, aA, N, aB, O int32
	var P, aC, bn, d, e, bo, Q, R, bp, aD, i, S, bq, br, aE, bs int32
	var aF, T, bt, aG, aH, aI, aJ, q, bu, aK, r, bv, bw, aL, aM, aN int32
	var aO, aP, bx, c, U, by, aQ int32
	_, _ = a8, bh
	s = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+256))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if j == aR {
		goto s
	}
	g = j
	t = V
t:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+260))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aV == g {
		goto u
	}
	k = g
	aa = t
v:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if k != aZ {
		goto d
	}
	ac = 16
	m.StepsLeft = b - 1
	a0 = Fn4385(m, l1+ac, k, ab+ac, k)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto d
	}
	h = 3
b:
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	if u != 0 {
		goto w
	}
	if h != 0 {
		c = s
		goto a
	}
e:
	at = 0
	be = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if be&64 != 0 {
		c = at
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	au = Fn4427(m, bf, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	if au == 0 {
		c = at
		goto a
	}
	av = au + 128
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto x
	}
	J = aw
y:
	K = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(K+(bj|J)<<2)))
	if ax == -1 {
		goto f
	}
	L = ax + K
	ay = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ay == l2 {
		O = L
		goto g
	}
	o = L
	p = ay
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(bk != J) != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if az != bl {
		goto h
	}
	m.StepsLeft = b - 1
	bm = Fn6131(m, p+16, l2+16, az)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		O = o
		goto g
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aA == -1 {
		goto f
	}
	N = aA + K
	aB = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aB != l2 {
		o = N
		p = aB
		goto z
	}
	O = N
g:
	P = O
A:
	if P == 0 {
		goto i
	}
	aC = P
B:
	bn = *(*int32)(unsafe.Add(a, uint32(aC)))
	d = bn
C:
	e = 0
	if d == e {
		c = e
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[97]))
	if bo&256 != 0 {
		c = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q&2048 != 0 {
		c = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bp&2 != 0 {
		c = e
		goto a
	}
	if Q&1 != 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, _consts[96]))
	if Q&4 == 0 {
		goto D
	}
	if R != aD {
		c = e
		goto a
	}
j:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aF) <= 6 {
		goto E
	}
	if aF != 7 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = m.G0
	aK = 16
	r = bu - aK
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 50
	m.StepsLeft = b - 1
	bv = Fn4267(m, q, r+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + aK
	if bv == 0 {
		c = e
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aM = 1
	if aL&65280 == 0 {
		c = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aN&15 != 8 {
		goto F
	}
	aO = 0
G:
	if aO != 0 {
		aP = aM
		goto k
	}
	U = q
H:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = by + aQ
	m.StepsLeft = b
	return aQ
s:
	X = 16
	m.StepsLeft = b - 1
	aS = Fn4385(m, l1+X, j, W+X, j)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		aT = *(*int32)(unsafe.Add(a, _consts[22]))
		aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = aU
		t = aT
		goto t
	}
	h = 1
	goto b
u:
	Z = 16
	m.StepsLeft = b - 1
	aW = Fn4385(m, l1+Z, g, Y+Z, g)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		aX = *(*int32)(unsafe.Add(a, _consts[22]))
		aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		k = aY
		aa = aX
		goto v
	}
	h = 2
	goto b
d:
	h = 0
	goto b
a:
	m.StepsLeft = b
	return c
i:
	d = 0
	goto C
w:
	switch h {
	case 0:
		goto I
	case 1:
		goto J
	default:
		c = s
		goto a
	}
l:
	am = al + 128
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto K
	}
	D = an
L:
	E = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(E+(ba|D)<<2)))
	if ao == -1 {
		goto m
	}
	F = ao + E
	ap = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ap == l2 {
		H = F
		goto n
	}
	l = F
	n = ap
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(bb != D) != 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aq != bc {
		goto o
	}
	m.StepsLeft = b - 1
	bd = Fn6131(m, n+16, l2+16, aq)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		H = l
		goto n
	}
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ar == -1 {
		goto m
	}
	G = ar + E
	as = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if as != l2 {
		l = G
		n = as
		goto M
	}
	H = G
n:
	I = H
N:
	if I != 0 {
		aC = I
		goto B
	}
	goto i
J:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	if B == A {
		C = A
		goto p
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if a5&64 != 0 {
		C = A
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, _consts[96]))
	if aj == 0 {
		goto O
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	C = base.B2i32(a7&2 == 0)
p:
	ak = C
P:
	if ak == 0 {
		c = s
		goto a
	}
	al = u
	goto l
I:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if f != a1 {
		goto e
	}
	ae = 16
	af = l1 + ae
	ag = ad + ae
	if af == ag {
		goto Q
	}
	v = af
	w = ag
	x = f
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto S
	}
	y = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[25]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[25]))))
	if ah == ai {
		v = v + y
		w = w + y
		x = x - y
		goto R
	}
	z = ah - ai
q:
	if z != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[96]))
	al = a4
	goto l
Q:
	z = 0
	goto q
S:
	z = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto q
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ak = base.B2i32(a6 != 0)
	goto P
K:
	m.StepsLeft = b - 1
	a8 = Fn4509(m, l2)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = a9
	goto L
m:
	I = 0
	goto N
c:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	bh = Fn4509(m, l2)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = bi
	goto y
f:
	P = 0
	goto A
D:
	i = R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aD {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if S == 0 {
		c = e
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if bq&2 != 0 {
		i = S
		goto r
	}
	br = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aE = Fn4427(m, br, S)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if aE != 0 {
		i = aE
		goto r
	}
	c = e
	goto a
k:
	m.StepsLeft = b - 1
	Fn4341(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	c = aP
	goto a
E:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	aH = 1
	if aG&65280 == 0 {
		c = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aI&15 != 8 {
		goto T
	}
	aJ = 0
U:
	if aJ != 0 {
		aP = aH
		goto k
	}
	U = T
	goto H
T:
	aJ = aI & 128
	goto U
F:
	aO = aN & 128
	goto G
}
func Fn4351(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, d, v, w, x, h, y, z, A, B int32
	var i, C, D, E, F, G, H, I, J, K, L, j, N, e, k, O int32
	var P, f, g, Q, l, R int32
	var S, n, T, o float64
	var U int64
	p = m.G0
	c = p - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch q - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto a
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if l&65280 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, i, c+16, 5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	j = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	T = *(*float64)(unsafe.Add(a, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if N == j {
		goto n
	}
	o = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	if A != 0 {
		goto p
	}
	n = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	S = Fn92(m, d+16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(u)
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(s)
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
b:
	m.StepsLeft = b
	return
p:
	n = float64(1)
	goto q
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto m
n:
	o = T
	goto o
k:
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4354(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, t, u, v, w, g, x, y, h, z, A int32
	var B, C, D, E, F, i, G, H, I, J, K, L, N, O, P, Q int32
	var j, R, S, T, k, d, l, U, V, e, f, W, n, X, Y int32
	var Z float64
	var aa, ab int64
	o = m.G0
	c = o - 48
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch p - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if n&65280 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+72))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, i, c+32, 6)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	if N == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	k = 6
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto b
g:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8455113, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[22]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	goto b
f:
	Z = *(*float64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn4356(m, Z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn4355(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y&64 != 0 {
		goto p
	}
	h = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	t = Fn4528(m, 0, 8512805, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto b
a:
	m.StepsLeft = b
	return
p:
	h = 6
	goto q
l:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = L
	goto o
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q + j
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8472027, c+j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
k:
	ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.StepsLeft = b - 1
	Fn4605(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4359(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, k, x, y, z, A, B, e, C, l, D, E int32
	var F, g, c, G, n, H, I, J, K, h, L, N, O, P, Q, o int32
	var R, S, f, p, T, U, i, j, V, q, W, X, Y, r, Z, aa int32
	var ab, ac, ad int32
	var ae int64
	var s float64
	_ = aa
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch t - 1 {
	case 0:
		goto e
	default:
	case 6:
		goto d
	case 7:
		goto i
	case 9:
		goto j
	}
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if X != 5 {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(s, s) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4353(m, 7)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	r = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn4464(m, r, 0, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	ac = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	m.StepsLeft = b
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p - 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if q&65280 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	if u == v {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if y != 86 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z&-1073741824 == 1073741824 {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn2534(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4321(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.StepsLeft = b
	return
c:
	g = 1
	m.StepsLeft = b - 1
	c = Fn2589(m, l0, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I != 0 {
		h = g
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J != 10147600 {
		h = g
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = int32(uint32(K&32) >> 5)
h:
	m.StepsLeft = b - 1
	L = Fn4508(m, c, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.StepsLeft = b - 1
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, C, D, c, E, F, G, e, H, I, J, K, L, N int32
	var O, g, P, Q, n, R, S, T, U, o, p, q, f, V, r, W int32
	var X, Y, s, t, Z, u, v, w, x, h, i, y, z, A, aa, d int32
	var ab, ac, ad, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 != 0 {
		goto h
	}
	if j&8 != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S) < uint32(T) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = o * 24
	f = p + q
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = (V | l1) << 2
	W = *(*int32)(unsafe.Add(a, uint32(p+r)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(X+r))) = q
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y <= l1 {
		goto j
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	B = d
m:
	m.StepsLeft = b
	return B
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = l1 << 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(w) {
		goto e
	}
	x = w << 4
	h = v - x
	i = u + x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	y = 16
	h = h - y
	i = i + y
	goto n
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(k) {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(E) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4433(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
o:
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+l1<<4)+8)))
	if D == l {
		goto d
	}
	B = l
	goto m
f:
	if uint32(k) < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&128 != 0 {
		goto q
	}
	if e == 8 {
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn4609(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
g:
	P = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = g - Q<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
q:
	m.StepsLeft = b - 1
	I = Fn4614(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto g
r:
	m.StepsLeft = b - 1
	K = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto g
j:
	s = l1 + 1
	if s < l1 {
		goto s
	}
	t = s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	goto k
s:
	t = 2147483647
	goto t
e:
	z = 1
	A = l1 + z
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa + z
	d = u + v
	goto l
}
func Fn4472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, f, v, U, w, h, x, V, y, i, z, j, c, d, W int32
	var k, X, l, n, o, A, B, C, p, D, q, E, Y, F, Z, G int32
	var aa, ab, ac, ad, H, I, J, ae, e, r, af, ag, K, L, ah, ai int32
	var aj, s, g, ak, N, O, P, Q, al, am, R, an, ao, S, t int32
	var ap int64
	u = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == u {
		goto g
	}
	h = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = x + (V|h)<<2
	i = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = -1
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == z {
		t = z
		goto b
	}
	c = x + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l1 != d {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	if E&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+(ab|ac)<<2))) = G
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad - H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = I - H
	ae = base.I32_div_u_s(j, int32(24))
	if J != ae {
		goto d
	}
	e = J
	r = I*24 - 40
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if ag == 0 {
		e = e - 1
		r = r - 24
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(K) < uint32(e) {
		goto q
	}
	L = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ah == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[86]))
	aj = *(*int32)(unsafe.Add(a, _consts[85]))
	s = ai * 12
	g = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == ak {
		goto t
	}
u:
	Q = 12
	s = s - Q
	g = g + Q
	goto s
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn4510(m, l1+16, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	h = w
	goto h
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return t
v:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	t = S
	goto b
a:
	y = c + 12
	i = c
	goto i
j:
	if d == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != X {
		goto a
	}
	l = 0
	if k == l {
		q = l
		goto f
	}
	n = d + 16
	o = l1 + 16
	A = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto x
	}
	q = B - C
f:
	if q != 0 {
		goto a
	}
	goto k
x:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto w
	}
	q = l
	goto f
l:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	goto n
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if al == 0 {
		goto v
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	t = R
	goto b
q:
	L = K
	goto r
t:
	N = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) < uint32(e) {
		goto y
	}
	P = e
z:
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	goto u
y:
	P = O
	goto z
}
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, d, ae, af, K, v, w, x, ag, k, y, z, ah, o, L, l int32
	var ai, A, B, N, O, e, p, aj, ak, P, f, C, al, am, an, ao int32
	var ap, D, aq, ar, as, c, E, Q, R, at, g, S, T, h, U, F int32
	var au, V, av, q, W, aw, r, G, H, ax, s, X, n, ay, I, J int32
	var Y, Z, i, t, az, aA, aa, j, aB, ab, aC, aD, aE, aF, ac, u int32
	_, _ = aC, aE
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae&4 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = af * 24
	w = K
	x = K + 20
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ag == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if k == 0 {
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y <= 47 {
		goto l
	}
m:
	o = k + 16
	L = d + 12
	l = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = base.B2i32(ai == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(o+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		f = l
		goto b
	}
	N = z - A
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= B) != 0 {
		f = l
		goto b
	}
	e = B - 48
	p = A + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	if z == p {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	P = (ak - 48) & 255
	if 9 < uint32(P) {
		f = l
		goto b
	}
	e = e*10 + P
	p = p + 1
	goto n
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	D = Fn4431(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = as
	E = ar * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if Q == 12 {
		goto s
	}
	g = c
	S = Q
t:
	if S&255 == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	h = *(*int32)(unsafe.Add(a, uint32(c+20)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U&65280 == 0 {
		r = g
		goto i
	}
	if U&255 != 10 {
		q = g
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if au != 1 {
		q = g
		goto j
	}
	V = F + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if av == 0 {
		r = V
		goto i
	}
	q = V
j:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	r = q
i:
	if h != 0 {
		goto u
	}
	ab = T
v:
	m.StepsLeft = b - 1
	aC = Fn4467(m, D, ab, r)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
h:
	ac = 24
	c = c + ac
	E = E - ac
	goto q
g:
	if l1 != 0 {
		goto w
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&64 != 0 {
		u = l0
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
	u = l0
	goto d
a:
	C = 24
	v = v - C
	w = w + C
	x = x + C
	goto k
l:
	if y != 45 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((ah-58)&255) < 246 {
		goto a
	}
	goto m
x:
	if f != 0 {
		goto p
	}
	goto a
b:
	goto x
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 45 {
		goto y
	}
	if e < 0 {
		f = l
		goto b
	}
z:
	f = 1
	goto b
y:
	if e-1 < 0 {
		f = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - e
	goto z
w:
	m.StepsLeft = b - 1
	al = Fn4449(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		u = al
		goto d
	}
f:
	m.StepsLeft = b
	return 0
r:
	u = D
	goto d
s:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	g = R
	S = at
	goto t
e:
	m.StepsLeft = b - 1
	aE = Fn4453(m, D, h, r)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	goto h
u:
	G = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G <= 47 {
		goto A
	}
B:
	s = h + 16
	X = d + 12
	n = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	I = base.B2i32(ay == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(s+I))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(H)) != 0 {
		j = n
		goto c
	}
	Y = H - I
	Z = 10
	if base.B2i32(Z < Y)|base.B2i32(Y == Z)&base.B2i32(51 <= J) != 0 {
		j = n
		goto c
	}
	i = J - 48
	t = I + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	if H == t {
		goto D
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	aa = (aA - 48) & 255
	if 9 < uint32(aa) {
		j = n
		goto c
	}
	i = i*10 + aa
	t = t + 1
	goto C
A:
	if G != 45 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ax-58)&255) < 246 {
		goto e
	}
	goto B
E:
	if j == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = aB
	goto v
c:
	goto E
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if az == 45 {
		goto F
	}
	if i < 0 {
		j = n
		goto c
	}
G:
	j = 1
	goto c
F:
	if i-1 < 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0 - i
	goto G
}
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, T, h, j, c, i, d, z, U, V, W, X, Y, Z, aa, ab int32
	var e, A, g, ac, k, B, ad, C, l, ae, n, D, af, E, o, ag int32
	var p, F, ah, G, H, ai, q, I, J, aj, K, L, r, ak, s, al int32
	var t, u, v, N, O, P, w, Q, x, f, am, R, an, ao, ap, S int32
	_ = ao
	y = 0
	T = m.G0
	h = T - 16
	m.G0 = h
	j = y
	c = 5381
	i = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + j
	z = l1 + i
	if 8 <= uint32(z) {
		goto k
	}
	g = l0 - i
	switch z - 1 {
	case 0:
		goto l
	case 1:
		p = g
		F = c
		goto a
	case 2:
		goto m
	case 3:
		n = g
		D = c
		goto b
	case 4:
		goto n
	case 5:
		k = g
		B = c
		goto c
	case 6:
		goto o
	default:
		q = c
	}
p:
	I = q | -2147483648
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	aj = *(*int32)(unsafe.Add(a, _consts[104]))
	K = J + (q|aj)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != -1 {
		goto r
	}
	m.StepsLeft = b - 1
	f = Fn4614(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	R = f + 16
	if l1 != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+R))) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(f))) = 2018634629121
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b - 1
	ao = Fn4455(m, 11253844, f, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	S = f
u:
	m.G0 = h + 16
	m.StepsLeft = b
	return S
k:
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	A = 8
	j = j + A
	c = U + (V+(W+(X+(Y+(Z+(aa+(ab+c*e)*e)*e)*e)*e)*e)*e)*e
	i = i - A
	goto j
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	q = ai + G*33
	goto p
a:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	G = ah + F*33
	H = p + 1
	goto e
f:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	F = ag + E*33
	goto a
b:
	af = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	E = af + D*33
	o = n + 1
	goto f
g:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	D = ae + C*33
	goto b
c:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	C = ad + B*33
	l = k + 1
	goto g
o:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = l0 - i + 1
	B = ac + c*33
	goto c
l:
	G = c
	H = g
	goto e
m:
	E = c
	o = g
	goto f
n:
	C = c
	l = g
	goto g
r:
	r = L + J
	ak = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ak != I {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if al != l1 {
		goto h
	}
	t = 0
	if l1 == t {
		x = t
		goto i
	}
	u = s + 16
	v = l0
	N = l1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == P {
		goto w
	}
	x = O - P
i:
	if x == 0 {
		S = s
		goto u
	}
h:
	K = r + 12
	goto q
w:
	w = 1
	Q = N - w
	if Q != 0 {
		u = u + w
		v = v + w
		N = Q
		goto v
	}
	x = t
	goto i
d:
	m.StepsLeft = b
	return 0
s:
	base.MemoryCopy(m, R, l0, l1)
	goto t
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, c, g, d, y, S, T, U, V, W, X, Y, Z, e, z int32
	var f, aa, j, A, ab, B, k, ac, l, C, ad, D, n, ae, o, E int32
	var af, F, G, ag, p, H, I, ah, J, K, q, ai, r, aj, s, t int32
	var u, L, N, O, v, P, w, h, ak, Q, al, R int32
	x = 0
	i = x
	c = 5381
	g = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	y = l1 + g
	if 8 <= uint32(y) {
		goto j
	}
	f = l0 - g
	switch y - 1 {
	case 0:
		goto k
	case 1:
		o = f
		E = c
		goto a
	case 2:
		goto l
	case 3:
		l = f
		C = c
		goto b
	case 4:
		goto m
	case 5:
		j = f
		A = c
		goto c
	case 6:
		goto n
	default:
		p = c
	}
o:
	H = p | -2147483648
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	ah = *(*int32)(unsafe.Add(a, _consts[104]))
	J = I + (p|ah)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		goto q
	}
	m.StepsLeft = b - 1
	h = Fn4614(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	Q = h + 16
	if l1 != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+Q))) = uint8(al)
	R = h
u:
	m.StepsLeft = b
	return R
j:
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	z = 8
	i = i + z
	c = S + (T+(U+(V+(W+(X+(Y+(Z+c*e)*e)*e)*e)*e)*e)*e)*e
	g = g - z
	goto i
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	p = ag + F*33
	goto o
a:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	F = af + E*33
	G = o + 1
	goto d
e:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	E = ae + D*33
	goto a
b:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = ad + C*33
	n = l + 1
	goto e
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	C = ac + B*33
	goto b
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = ab + A*33
	k = j + 1
	goto f
n:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = l0 - g + 1
	A = aa + c*33
	goto c
k:
	F = c
	G = f
	goto d
l:
	D = c
	n = f
	goto e
m:
	B = c
	k = f
	goto f
q:
	q = K + I
	ai = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != l1 {
		goto g
	}
	s = 0
	if l1 == s {
		w = s
		goto h
	}
	t = r + 16
	u = l0
	L = l1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto w
	}
	w = N - O
h:
	if w == 0 {
		R = r
		goto u
	}
g:
	J = q + 12
	goto p
w:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto v
	}
	w = s
	goto h
r:
	m.StepsLeft = b
	return 0
s:
	base.MemoryCopy(m, Q, l0, l1)
	goto t
}
func Fn4583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = l0 + 156
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(c, uint32(d)))
	if b != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4566(m, 8501855)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(c, uint32(b)+4))
	m.StepsLeft = a
	return g
b:
	e = *(*int32)(unsafe.Add(c, uint32(b)))
	if e == l1 {
		goto d
	}
	d = b + 8
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn4667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var I, g, h, b, s, J, t, u, K, L, N, v, O, P, n, Q int32
	var R, S, i, w, T, x, U, y, V, z, W, A, c, e, X, Y int32
	var Z, f, B, o, C, p, j, q, aa, r, k, l, ab, ac, ad, D int32
	var E, ae, af, F, ag, ah, ai, G, H, aj, ak int32
	I = m.G0
	g = I - 16
	m.G0 = g
	h = l0 + 20
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = h + int32(uint32(b)>>3)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = 1
	u = b & 7
	K = int32(int64(J) | int64(t<<(uint(u)%32)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
	if base.B2i32(l3 == 0)|base.B2i32(uint32(b) < 192) != 0 {
		c = b
		e = l1 + t
		goto a
	}
	if b&32 == 0 {
		goto c
	}
	if b&16 == 0 {
		goto d
	}
	if b&8 == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = 63
	w = S & i
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	x = T & i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	y = U & i
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	z = V & i
	if b&4 == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	A = 6
	c = W&63 | (b<<30&1073741824 | z<<24 | y<<18 | x<<12 | w<<(uint(A)%32))
	e = l1 + A
a:
	if l2 == 0 {
		goto b
	}
	if l3|l4 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ai+c)+256)))
	H = h + int32(uint32(G)>>3)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ak = int32(int64(aj) | int64(int32(1)<<(uint(G&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
b:
	m.G0 = g + 16
	m.StepsLeft = d
	return e
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b<<6&1984 | L&63
	e = l1 + 2
	goto a
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	v = 63
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = N&v | (b<<12&61440 | O&v<<6)
	e = l1 + 3
	goto a
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	n = 63
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	c = P&n | (Q&n<<12 | u<<18 | R&n<<6)
	e = l1 + 4
	goto a
f:
	c = b<<24&50331648 | z<<18 | y<<12 | x<<6 | w
	e = l1 + 5
	goto a
g:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[105]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8+10226128+c&127<<1))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y*12)+uint32(_consts[106])))
	f = Z + c
	if l3 != 0 {
		goto h
	}
	if 255 < uint32(f) {
		goto b
	}
	F = h + int32(uint32(f)>>3)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = int32(int64(ag) | int64(int32(1)<<(uint(f&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ah)
	goto b
h:
	B = g + 10
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[107]))
	if o < C {
		goto i
	}
	p = o
j:
	j = o
	q = 10181840
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if j != p {
		goto l
	}
	r = p
m:
	k = f
	l = r
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 0 < l {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[108])))
	ad = ac | k
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	E = h + int32(uint32(D)>>3)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(int64(ae) | int64(int32(1)<<(uint(D&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(af)
	goto b
i:
	p = C
	goto j
p:
	j = j + 1
	q = q + 4
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa < f {
		goto p
	}
	r = j
	goto m
o:
	ab = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(B+l))) = uint8(ab)
	k = int32(uint32(k) >> 6)
	l = l - 1
	goto n
}
func Fn4777(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var C, Q, c, D, E, F, G, H, I, J, K, f, g, n, h, p int32
	var o, q, i, r, d, s, j, t, u, v, w, x, k, y, e, z int32
	var R, S, L, l, T, U, A, N, B, V, O, P int32
	C = 0
	Q = m.G0
	c = Q - 320
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = C
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 64 {
			break
		}
		O = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		P = 16711935
		*(*int32)(unsafe.Add(a, uint32(c+256+f))) = base.I32_rotr(O&P, int32(8)) | base.I32_rotr(O, int32(24))&P
		f = f + 4
		continue
		break
	}
	g = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g == 64 {
			break
		}
		V = *(*int32)(unsafe.Add(a, uint32(c+256+g)))
		*(*int32)(unsafe.Add(a, uint32(g+c))) = V
		g = g + 4
		continue
		break
	}
	n = C
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n == 192 {
			break
		}
		l = c + n
		T = *(*int32)(unsafe.Add(a, uint32(l)))
		U = *(*int32)(unsafe.Add(a, uint32(l+36)))
		A = *(*int32)(unsafe.Add(a, uint32(l+56)))
		N = 4
		B = *(*int32)(unsafe.Add(a, uint32(l+N)))
		*(*int32)(unsafe.Add(a, uint32(l - -64))) = T + (U + (base.I32_rotl(A, int32(15)) ^ base.I32_rotl(A, int32(13)) ^ int32(uint32(A)>>10))) + (base.I32_rotl(B, int32(25)) ^ base.I32_rotl(B, int32(14)) ^ int32(uint32(B)>>3))
		n = n + N
		continue
		break
	}
	p = 0
	q = F
	r = J
	s = K
	t = E
	v = H
	x = D
	y = I
	z = G
	h = p
	o = q
	i = r
	d = s
	j = t
	u = v
	w = x
	k = y
	e = z
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 256 {
			R = *(*int32)(unsafe.Add(a, uint32(h+c)))
			S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
			L = R + (S + (w + (base.I32_rotl(e, int32(26)) ^ base.I32_rotl(e, int32(21)) ^ base.I32_rotl(e, int32(7))) + ((o^j)&e ^ j)))
			p = h + 4
			q = e
			r = d
			s = base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (i&k ^ d&(i^k)) + L
			t = o
			v = k
			x = j
			y = i
			z = L + u
			h = p
			o = q
			i = r
			d = s
			j = t
			u = v
			w = x
			k = y
			e = z
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w + D
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j + E
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + F
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + H
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + J
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + K
	base.MemoryFill(m, c+256, int32(0), int32(64))
	m.G0 = c + 320
	m.StepsLeft = b
	return
}
func Fn4883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, o, w, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, b, f, g, h, i, j, k, l, c int64
	var N, J, d, O, K, q, L int32
	r = 0
	N = m.G0
	J = 16
	d = N - J
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = l1 + J
	t = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q = base.I32_wrap_i64(t) & 15
	if q != 0 {
		L = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(K)))
		if 9 <= uint32(q) {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-L)) % 64))
			o = u
			w = n ^ (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459
		} else {
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-L)) % 64))
			w = n
		}
		x = w
		y = (o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103 ^ s
	} else {
		x = n
		y = s
	}
	z = base.I64_extend_i32_u(O)
	A = z ^ x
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
	b = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b + G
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
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var D, r, E, s, c, F, o, t, G, H, I, e, f, g, J, K int32
	var L, N, O, P, h, u, Q, R, S, T, b, v, w, x, y, U int32
	var i, j, k, z, V, A, W, B, X, C, p, l, n, q int32
	if l1 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = D + l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E | base.B2i32(uint32(s) < uint32(l2|r))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(c+l2) <= uint32(s) {
		goto c
	}
	o = l1 + l2
	if c != 0 {
		goto d
	}
	h = l1
e:
	u = o - 16
	if uint32(h) <= uint32(u) {
		goto f
	}
	l = h
g:
	if uint32(o) <= uint32(l) {
		goto a
	}
	n = o - l
	if n == 0 {
		q = n
		goto b
	}
	base.MemoryCopy(m, l0+24, l, n)
	q = n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
a:
	m.StepsLeft = d
	return
c:
	if l2 != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = F + l2
	goto b
h:
	base.MemoryCopy(m, l0+c+24, l1, l2)
	goto i
d:
	t = 16 - c
	if t != 0 {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = -2048144777
	f = 13
	g = -1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotl(H+I*e, f) * g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotl(J+K*e, f) * g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.I32_rotl(L+N*e, f) * g
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_rotl(O+P*e, f) * g
	h = l1 - G + 16
	goto e
j:
	base.MemoryCopy(m, l0+24+c, l1, t)
	goto k
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = h
	v = Q
	w = R
	x = S
	y = T
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	i = -2048144777
	j = 13
	k = -1640531535
	z = base.I32_rotl(U*i+y, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = base.I32_rotl(V*i+x, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = base.I32_rotl(W*i+w, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	X = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = base.I32_rotl(X*i+v, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	p = b + 16
	if uint32(p) <= uint32(u) {
		b = p
		v = C
		w = B
		x = A
		y = z
		goto l
	}
	l = p
	goto g
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aB, d, z, A, S, g, e, o, T, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, i, U, l, aK, V, B, aL, W, C, aM, X, D, aN, Y int32
	var E, aO, Z, F, aP, aa, ab, aQ, G, ac, aR, ad, ae, u, aS, H int32
	var aT, aU, p, aV, aW, k, I, J, af, h, f, q, ag, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, j, ah, n, a5, ai, K, a6, aj, L, a7, ak int32
	var N, a8, al, O, a9, am, P, ba, an, ao, bb, Q, ap, bc, aq, ar int32
	var v, bd, R, be, bf, r, bg, as, bh, bi, bj, bk, bl, s, bm, bn int32
	var at, bo, bp, t, bq, br, au, bs, c, w, av, bt, aw, bu, bv, ax int32
	var bw, x, ay, az, bx, aA, by, bz, bA, bB int32
	var bC int64
	_, _, _ = bj, bz, bB
	y = 0
	aB = m.G0
	d = aB - 48
	m.G0 = d
	base.MemoryFill(m, l0, y, int32(576))
	if l1 == y {
		goto c
	}
	z = 8508175
	A = 4
	S = 0
	g = 5381
	e = S
	o = S
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = A + o
	if 8 <= uint32(T) {
		goto y
	}
	l = z - o
	switch T - 1 {
	case 0:
		goto z
	case 1:
		Z = g
		F = l
		goto i
	case 2:
		goto A
	case 3:
		X = g
		D = l
		goto j
	case 4:
		goto B
	case 5:
		V = g
		B = l
		goto k
	case 6:
		goto C
	default:
		G = g
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = ac + (aR|G)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == -1 {
		goto F
	}
	u = ae + ac
	aS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aS != G|-2147483648 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aT != A {
		goto d
	}
	m.StepsLeft = b - 1
	aU = Fn6131(m, H+16, z, A)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		p = u
		goto l
	}
d:
	ad = u + 12
	goto E
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	bB = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto b
e:
	I = 8407517
	J = 6
	af = 0
	h = 5381
	f = af
	q = af
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = J + q
	if 8 <= uint32(ag) {
		goto H
	}
	n = I - q
	switch ag - 1 {
	case 0:
		goto I
	case 1:
		am = h
		P = n
		goto m
	case 2:
		goto J
	case 3:
		ak = h
		N = n
		goto n
	case 4:
		goto K
	case 5:
		ai = h
		K = n
		goto o
	case 6:
		goto L
	default:
		Q = h
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = ap + (bc|Q)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == -1 {
		goto O
	}
	v = ar + ap
	bd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bd != Q|-2147483648 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if R == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if be != J {
		goto f
	}
	m.StepsLeft = b - 1
	bf = Fn6131(m, R+16, I, J)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		r = v
		goto p
	}
f:
	aq = v + 12
	goto N
P:
	if p == 0 {
		k = y
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aV != 10 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	k = aW + 8
	goto e
y:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))))
	i = 33
	U = 8
	g = aC + (aD+(aE+(aF+(aG+(aH+(aI+(aJ+g*i)*i)*i)*i)*i)*i)*i)*i
	e = e + U
	o = o - U
	goto x
q:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	G = aQ + aa*33
	goto D
i:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	aa = aP + Z*33
	ab = F + 1
	goto q
r:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	Z = aO + Y*33
	F = E + 1
	goto i
j:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	Y = aN + X*33
	E = D + 1
	goto r
s:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	X = aM + W*33
	D = C + 1
	goto j
k:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	W = aL + V*33
	C = B + 1
	goto s
C:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))))
	V = aK + g*33
	B = z - o + 1
	goto k
z:
	aa = g
	ab = l
	goto q
A:
	Y = g
	E = l
	goto r
B:
	W = g
	C = l
	goto s
l:
	goto P
F:
	p = 0
	goto l
Q:
	k = p
	goto e
R:
	if r == 0 {
		goto S
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bk == 10 {
		goto T
	}
	s = r
U:
	if k != 0 {
		goto V
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bn != 6 {
		goto W
	}
X:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bq&64 != 0 {
		c = t
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = br + 1
	c = t
t:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= 135 {
		goto Y
	}
	if 257 <= uint32(w) {
		goto Z
	}
	x = w
aa:
	ay = l0 + 576
	if x != 0 {
		goto ab
	}
ac:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az&64 != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bx - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto g
	}
	if az&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	bz = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l0, ay, x)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
H:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[120]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))))
	j = 33
	ah = 8
	h = aX + (aY+(aZ+(a0+(a1+(a2+(a3+(a4+h*j)*j)*j)*j)*j)*j)*j)*j
	f = f + ah
	q = q - ah
	goto G
u:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	Q = bb + an*33
	goto M
m:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	an = ba + am*33
	ao = P + 1
	goto u
v:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	am = a9 + al*33
	P = O + 1
	goto m
n:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	al = a8 + ak*33
	O = N + 1
	goto v
w:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ak = a7 + aj*33
	N = L + 1
	goto n
o:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aj = a6 + ai*33
	L = K + 1
	goto w
L:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))))
	ai = a5 + h*33
	K = I - q + 1
	goto o
I:
	an = h
	ao = n
	goto u
J:
	al = h
	O = n
	goto v
K:
	aj = h
	L = n
	goto w
p:
	goto R
O:
	r = 0
	goto p
S:
	if k == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bg != 4 {
		goto ae
	}
af:
	bC = int64(*(*int32)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	bj = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, bC)
	a = m.M
	b = m.StepsLeft
	goto b
ae:
	as = 0
	m.StepsLeft = b - 1
	Fn5906(m, as, 8192, 8505482, as)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bi != 4 {
		goto c
	}
	goto af
a:
	m.StepsLeft = b
	return
T:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	s = bl + 8
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8453173, d+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	au = Fn4358(m, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	c = au
	goto t
W:
	at = 0
	m.StepsLeft = b - 1
	Fn5906(m, at, 8192, 8420840, at)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bp != 6 {
		goto ag
	}
	goto X
Y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av&64 != 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = bt - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto h
	}
	if av&128 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8504550, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
ah:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
Z:
	ax = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8508190, d+16)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	x = ax
	goto aa
ab:
	base.MemoryCopy(m, ay, c+16, x)
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, c, o, Y, Z, B, p, q, C, D, E, r, i, F, e int32
	var G, H, I, J, K, L, N, O, s, t, u, v, w, x, P, aa int32
	var d, Q, f, j, R, ab, ac, g, ad, S, ae, af, ag, ah, y, k int32
	var l, ai, T, aj, ak, al, am, an, ao, ap, U, V, W, n, aq, z int32
	var ar, as, at, au, h, av int64
	_, _, _ = ag, aj, am
	A = 0
	X = m.G0
	c = X - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == A {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	B = l2
	p = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if q != 0 {
		goto l
	}
m:
	z = 0
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return z
f:
	z = -1
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = aq
	p = n
	goto k
l:
	if q != 46 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = (U - 1) & p
	if V != 0 {
		goto o
	}
	W = 0
p:
	if ap != W+p {
		z = -1
		goto g
	}
	goto m
n:
	C = c + 44
	D = c + 40
	E = c + 36
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch i - 73 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	F = 2
	switch i - 81 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	switch i - 105 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	switch i - 113 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	e = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(D)))
	I = H & (e - 1)
	if I != 0 {
		goto q
	}
	J = G
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = J + H
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(e) < uint32(K) {
		goto s
	}
	L = e
t:
	*(*int32)(unsafe.Add(a, uint32(E))) = L
	N = r + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32((O-48)&255) {
		goto u
	}
	t = G
	v = N
	x = O
	s = t
	u = v
	w = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((w-48)&255) {
		d = s
		Q = u
		goto j
	}
	P = u + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	t = s*10 + w - 48
	v = P
	x = aa
	s = t
	u = v
	w = x
	goto v
w:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = d*f + j
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if uint32(ac) < uint32(R) {
		goto f
	}
	if uint32((q-65)&255) < 26 {
		n = R
		goto d
	}
	if base.B2i32(f != 1)|base.B2i32(uint32(d) < 2) == 0 {
		goto x
	}
	y = d
	k = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto z
	}
	l = k + o
	switch f - 2 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	h = au
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(h)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = c + 16
	m.StepsLeft = b - 1
	aj = Fn4465(m, ai, T)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f == 8 {
		goto D
	}
E:
	y = y - 1
	k = f + k
	goto y
b:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 8
	goto c
h:
	e = 4
	goto c
q:
	J = e - I
	goto r
s:
	L = K
	goto t
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	goto w
u:
	d = 1
	Q = N
	goto j
x:
	m.StepsLeft = b - 1
	g = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	S = g + 16
	if d != 0 {
		goto F
	}
G:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn4465(m, af, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = d + j
	goto d
F:
	base.MemoryCopy(m, S, j+o, d)
	goto G
z:
	n = k
	goto d
C:
	at = *(*int64)(unsafe.Add(a, uint32(l)))
	h = at
	goto e
B:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	h = as
	goto e
A:
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(l))))
	h = ar
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	av = int64(uint64(h) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(av)
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	am = Fn4465(m, al, T)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto E
o:
	W = U - V
	goto p
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var z, av, c, aw, A, O, B, e, C, P, Q, R, D, t, S, d int32
	var T, U, V, W, X, Y, Z, aa, E, F, G, H, I, J, ab, ax int32
	var f, ac, j, k, ad, ay, az, l, aA, aB, aC, ae, aD, af, aE, ag int32
	var ah, u, aF, aG, n, aH, ai, aI, K, h, g, o, aJ, aK, aL, aj int32
	var aM, ak, aN, al, am, v, aO, aP, p, aQ, q, w, r, aR, aS, aT int32
	var an, aU, ao, aV, ap, aq, x, aW, aX, s, aY, L, ar, aZ, a0, as int32
	var at, au, y, N, a1, i int32
	var a2 int64
	z = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aw != 7 {
		i = -1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = l2
	B = z
	e = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if C != 0 {
		goto r
	}
s:
	i = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
t:
	i = -999
	goto a
l:
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = a1
	B = y
	e = N
	goto q
r:
	if C != 46 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = (as - 1) & B
	if at != 0 {
		goto v
	}
	au = 0
w:
	if a0 != au+B {
		goto l
	}
	goto s
u:
	P = c + 12
	Q = c + 8
	R = c + 4
	D = *(*int32)(unsafe.Add(a, uint32(P)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch t - 73 {
	case 0, 3:
		goto m
	case 1, 2:
		goto b
	default:
	}
	S = 2
	switch t - 81 {
	case 0:
		goto n
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	switch t - 105 {
	case 0, 3:
		goto m
	case 1, 2:
		goto b
	default:
	}
	switch t - 113 {
	case 0:
		goto n
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	d = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = U & (d - 1)
	if V != 0 {
		goto x
	}
	W = T
y:
	*(*int32)(unsafe.Add(a, uint32(Q))) = W + U
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(d) < uint32(X) {
		goto z
	}
	Y = d
A:
	*(*int32)(unsafe.Add(a, uint32(R))) = Y
	Z = D + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if 9 < uint32((aa-48)&255) {
		goto B
	}
	F = T
	H = Z
	J = aa
	E = F
	G = H
	I = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((I-48)&255) {
		f = E
		ac = G
		goto o
	}
	ab = G + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	F = E*10 + I - 48
	H = ab
	J = ax
	E = F
	G = H
	I = J
	goto C
D:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = f*j + k
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if uint32(az) < uint32(ad) {
		goto l
	}
	if uint32((C-65)&255) < 26 {
		goto E
	}
	if base.B2i32(j != 1)|base.B2i32(uint32(f) < 2) == 0 {
		goto F
	}
	K = f
	h = k
	g = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		y = h
		N = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aJ&4 != 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	al = ak + (aN|g)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == -1 {
		goto e
	}
	v = am + ak
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if g == aO {
		goto J
	}
K:
	al = v + 12
	goto I
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = 8
	goto c
m:
	d = 4
	goto c
x:
	W = d - V
	goto y
z:
	Y = X
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = ac
	goto D
B:
	f = 1
	ac = Z
	goto o
E:
	y = ad
	N = e
	goto d
F:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA&4 != 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = af + (aE|e)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto f
	}
	u = ah + af
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if e == aF {
		goto N
	}
O:
	ag = u + 12
	goto M
P:
	if f != 0 {
		goto Q
	}
R:
	y = f + k
	N = e + 1
	goto d
g:
	i = -1000 - k
	goto a
S:
	if n == 0 {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aH != 6 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aI == f {
		goto P
	}
	goto g
h:
	goto S
f:
	n = 0
	goto h
L:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aB) <= uint32(e) {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = aC + e<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aD != 0 {
		n = ae
		goto h
	}
	goto f
N:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aG == 0 {
		n = u
		goto h
	}
	goto O
Q:
	base.MemoryCopy(m, k+A, ai+16, f)
	goto R
T:
	q = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if j == 8 {
		goto U
	}
	L = h + A
	switch j - 2 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(w)
p:
	ar = q
X:
	K = K - 1
	h = h + j
	g = ar
	goto G
Y:
	if p != 0 {
		goto Z
	}
aa:
	i = -1000 - h
	goto a
i:
	goto Y
e:
	p = 0
	goto i
H:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(aK) <= uint32(g) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = aL + g<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if aM != 0 {
		p = aj
		goto i
	}
	goto e
J:
	aP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aP == 0 {
		p = v
		goto i
	}
	goto K
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aQ == 4 {
		goto T
	}
	goto aa
U:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aR&4 != 0 {
		goto ab
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = ao + (aV|q)<<2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto j
	}
	x = aq + ao
	aW = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if q == aW {
		goto ad
	}
ae:
	ap = x + 12
	goto ac
af:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(h+A))) = base.I64_extend_i32_u(w) | a2<<32
	ar = g + 2
	goto X
ag:
	if s != 0 {
		goto ah
	}
ai:
	i = -1000 - h
	goto a
k:
	goto ag
j:
	s = 0
	goto k
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(aS) <= uint32(q) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	an = aT + q<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aU != 0 {
		s = an
		goto k
	}
	goto j
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aX == 0 {
		s = x
		goto k
	}
	goto ae
ah:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aY == 4 {
		goto af
	}
	goto ai
W:
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	goto p
V:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(w)
	goto p
v:
	au = as - at
	goto w
}
func Fn4963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, T, c, z, U, k, d, V, s, l, W, A, B, t, u, C int32
	var D, X, Y, E, n, F, o, G, Z, p, H, aa, ab, v, ac, ad int32
	var ae, af, I, J, K, ag, w, L, ah, ai, x, aj, ak, N, al, am int32
	var O, f, g, h, i, j, an, P, ao, ap, aq, q, y, Q, R, r int32
	var ar, as, at, au, av, aw, S int32
	e = 0
	T = m.G0
	c = T - 1040
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto i
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[126]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto j
	}
	w = d
k:
	L = 1
	if w == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = L
	g = 0
	h = 3
	i = k
	j = ah + 16
b:
	m.StepsLeft = b - 1
	Fn2807(m, h, f, j, g, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	m.G0 = c + 1040
	m.StepsLeft = b
	return
c:
	P = p - 12
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	q = aq
	y = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto f
	}
	Q = 1024
	if uint32(Q) <= uint32(q) {
		goto o
	}
	R = q
p:
	m.StepsLeft = b - 1
	r = Fn2385(m, ai, c, R)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if r <= 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	at = *(*int32)(unsafe.Add(a, uint32(p-16)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32))(m, as, c, r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	S = aw - r
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = S
	q = S
	y = r + y
	goto n
i:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		f = 0
		g = e
		h = 1
		i = e
		j = e
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if z == 2 {
		goto c
	}
	x = l0 + 80
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aj == 4 {
		goto q
	}
	N = 3
	m.StepsLeft = b - 1
	al = Fn2822(m, x, c+1036, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	O = 0
	f = N
	g = O
	h = 9
	i = x
	j = O
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		p = s
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == d {
		p = s
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if W&1 != 0 {
		goto r
	}
	E = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == d)
	if n == d {
		o = F
		goto d
	}
	if n != 0 {
		E = n
		goto s
	}
	o = F
d:
	G = o
t:
	if G == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	p = Z
h:
	H = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 9 {
		goto v
	}
w:
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	if I != 0 {
		goto x
	}
	J = 9
y:
	if I != 0 {
		goto z
	}
	K = 14
A:
	f = 2
	g = K
	h = J
	i = H
	j = e
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, _consts[126]))
	w = ag
	goto k
r:
	A = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if A == 0 {
		goto B
	}
	B = A + 1
	t = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = B - 1
	C = 0
	D = base.B2i32(u != C)
	if u == C {
		o = D
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+284))
	Y = *(*int32)(unsafe.Add(a, uint32(X+t)))
	if Y != d {
		B = u
		t = t + 4
		goto C
	}
	o = D
	goto d
B:
	G = 0
	goto t
v:
	ab = *(*int32)(unsafe.Add(a, _consts[127]))
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ab == ac {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[128]))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad == ae {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2809(m, 2, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
x:
	J = 1
	goto y
z:
	K = 0
	goto A
l:
	f = L
	g = 18
	h = 9
	i = k
	j = e
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = ak
	goto c
m:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto e
f:
	goto D
o:
	R = Q
	goto p
}
func Fn4965(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, c, A, B, C, D, E, k, d, F, G, e, H, f, g int32
	var I, r, h, J, K, L, N, O, i, P, Q, l, R, s, S, T int32
	var U, V, W, X, Y, Z, t, aa, ab, ac, ad, u, ae, af, ag, ah int32
	var ai, aj, ak, al, am, v, an, ao, ap, aq, ar, as, j, at, w, x int32
	var n, o, p, au, av, q, aw, ax, ay, az int32
	y = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(y)
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	C = Fn2837(m, A, 8515537, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	d = k - 12
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 0 {
		goto c
	}
	e = k - 16
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(H)+32))
	m.StepsLeft = b - 1
	g = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	h = g + 16
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, h, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k-8))))
	if O&1 != 0 {
		goto d
	}
e:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4610(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if as == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn4613(m, f, 2, 24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = f << 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	x = j + 16
	n = x
	o = h
	p = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto h
	}
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(w+x))) = uint8(ay)
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	i = k - 4
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	l = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != Q {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, U, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+32))
	af = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, ad, h, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, h, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if v != 0 {
		goto k
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4610(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto e
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	s = R + l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = S ^ 106
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(T)
	l = l + 1
	goto i
k:
	base.MemoryFill(m, al, int32(0), v)
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>4))+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(av)
	q = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(ax)
	n = n + 2
	o = o + q
	p = p - q
	goto g
}
func Fn5049(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, Q, R, t, e, z, S, T, A, U, V, W, B, X, Y int32
	var Z, h, i, o, aa, ab, ac, ad, ae, af, j, k, ag, ah, u, ai int32
	var v, aj, ak, c, al, p, am, q, an, C, r, ao, w, f, D, E int32
	var F, G, x, H, I, J, y, K, L, ap, l, g, n, aq, N, ar int32
	var s, as, at, O, au, av, aw int32
	_, _ = ae, av
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if e == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = V + int32(uint32(W)>>14)&1
	if B == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	Y = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	h = 0
	i = X
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == B {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn5050(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t-24))))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ad = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	ae = Fn2846(m, d, ad)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	k = Fn4586(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(base.B2i32(uint32(h) < uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(j-16))) = k
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(j-12))) = ah
	if ab != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj != 1 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	if ak&4 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c&3 == 0 {
		f = c
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al == 0 {
		goto l
	}
	p = c + 1
	if p&3 == 0 {
		f = p
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if am == 0 {
		l = p
		goto d
	}
	q = c + 2
	if q&3 == 0 {
		f = q
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if an == 0 {
		l = q
		goto d
	}
	C = 3
	r = c + C
	if r&C == 0 {
		f = r
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao == 0 {
		l = r
		goto d
	}
	w = c + 4
	if w&3 != 0 {
		l = w
		goto d
	}
	f = w
c:
	D = f - 5
	E = f - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	x = E + F
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = x
		goto m
	}
	J = G
	y = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ap != 0 {
		J = L
		y = y + K
		goto n
	}
	l = L
d:
	g = l - c
o:
	m.StepsLeft = b - 1
	n = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	N = n + 16
	if g != 0 {
		goto p
	}
q:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(g+N))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = n
r:
	O = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = O
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	av = Fn4466(m, au, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = h + 1
	i = i + 16
	goto i
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	if z != 0 {
		goto t
	}
u:
	A = 0
	m.StepsLeft = b - 1
	Fn4551(m, A, 8408976, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
t:
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	T = *(*int32)(unsafe.Add(a, _consts[131]))
	if S == T {
		goto b
	}
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(t-32)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(j-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(j-32))) = u
	goto k
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if as&64 != 0 {
		O = 6
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	goto r
l:
	g = 0
	goto o
p:
	base.MemoryCopy(m, N, c, g)
	goto q
}
func Fn5152(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, q, r, s, K, j, L, t, u, v, w, N, x, y, O int32
	var k, P, z, A, Q, R, B, C, D, E, S, e, f, d, T, g int32
	var U, V, F, W, X, Y, G, Z, aa, ab, l, h, n, o, ac, ad int32
	var ae, af, ag, ah, H, i, ai, aj, I, p int32
	_ = ag
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != 0 {
		goto f
	}
	x = 1
	if q != x {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch P - 6 {
	case 0:
		goto h
	default:
	case 2:
		goto e
	}
	z = 1
	A = l0 + 48
	m.StepsLeft = b - 1
	Q = Fn2829(m, A, c+12, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto i
	}
	B = z
	C = A
	D = 9
	E = 32
j:
	m.StepsLeft = b - 1
	Fn2807(m, D, B, 0, E, C)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	o = Fn4116(m, l)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ai&64 != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	I = 262
m:
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	p = h
	goto c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ab
	h = aa - 32
	n = l0 + 16
	goto d
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = G
	h = Z - 32
	n = l0 + 16
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if U&64 != 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	F = 262
p:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e-16))) = W
	if l1 == 0 {
		p = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn4337(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(e-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	p = f
	goto c
f:
	r = 1
	if q != r {
		goto q
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto e
	}
	t = l0 + 48
	u = 1
	v = 9
	w = 18
r:
	m.StepsLeft = b - 1
	Fn2807(m, v, u, 0, w, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
q:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		j = 0
		t = j
		u = j
		v = r
		w = j
		goto r
	}
a:
	m.StepsLeft = b
	return
g:
	y = 1
	m.StepsLeft = b - 1
	Fn2806(m, y, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	B = k
	C = k
	D = x
	E = k
	goto j
n:
	l = 0
	h = f
	n = l0 + 16
	goto d
o:
	F = 6
	goto p
k:
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 16
	af = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	ag = Fn2795(m, af, -1, 8399538, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
l:
	I = 6
	goto m
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, u, d, L, N, v, w, x, O, y, P, Q, R, S, z int32
	var f, A, T, U, p, q, V, B, r, C, j, k, W, D, X, Y int32
	var E, s, F, t, h, Z, i, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, l, am, an, ao, G, ap, H, aq, I, J, n, ar, as int32
	var o, at, au, av, aw, ax, ay, az, g, aA, e int32
	_ = T
	K = m.G0
	c = K - 128
	m.G0 = c
	u = 11252440
	m.StepsLeft = b - 1
	d = Fn5335(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l2 == 0 {
		e = u
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	v = 0
	if base.B2i32(N == v)|base.B2i32(d == v) != 0 {
		e = u
		goto b
	}
	w = 1
	x = l3 - w
	if uint32(w) < uint32(x) {
		goto h
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if O == 0 {
		goto h
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4551(m, y, 8502040, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 11252456
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Q = Fn5336(m, c+116, l0, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if f != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+120))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if am&4 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = H + (aq|l)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto e
	}
	n = J + H
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l == ar {
		goto r
	}
s:
	I = n + 12
	goto q
n:
	m.StepsLeft = b - 1
	Fn4552(m, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(x) < 2 {
		goto t
	}
	z = 11252440
u:
	e = z
	goto b
t:
	z = 11252456
	goto u
c:
	m.StepsLeft = b - 1
	Fn5337(m, c+116)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = g
	goto b
d:
	g = 11252440
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto v
	}
	p = A
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(q+(V|p)<<2)))
	if B == -1 {
		goto i
	}
	r = B + q
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C == f {
		t = r
		goto j
	}
	j = r
	k = C
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(W != p) != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != X {
		goto k
	}
	m.StepsLeft = b - 1
	Y = Fn6131(m, k+16, f+16, D)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		t = j
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == -1 {
		goto i
	}
	s = E + q
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if F != f {
		j = s
		k = F
		goto x
	}
	t = s
j:
	h = t
y:
	if h != 0 {
		goto z
	}
	switch l3 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	case 3, 5:
		goto d
	default:
		g = 0
		goto c
	}
v:
	m.StepsLeft = b - 1
	T = Fn4509(m, f)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = U
	goto w
i:
	h = 0
	goto y
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Z != 12 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa != 0 {
		g = i
		goto c
	}
	switch l3 {
	case 0:
		goto C
	case 1:
	case 2:
		goto D
	case 3, 5:
		goto d
	default:
		g = i
		goto c
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	g = i
	goto c
D:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8565318, c+80)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto E
C:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8565318, c - -64)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	ak = Fn4453(m, d, aj, c+96)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = ak
	goto c
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8565318, c+48)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8565318, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
F:
	if o != 0 {
		e = o
		goto b
	}
	switch l3 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	case 3, 5:
		goto f
	default:
		e = 0
		goto b
	}
g:
	goto F
e:
	o = 0
	goto g
p:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(an) <= uint32(l) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = ao + l<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ap != 0 {
		o = G
		goto g
	}
	goto e
r:
	as = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if as == 0 {
		o = n
		goto g
	}
	goto s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	ay = Fn4467(m, d, ax, c+96)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto b
H:
	av = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8512821, c+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
f:
	e = 11252440
	goto b
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8512821, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5698(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aF, d, ac, ad, aG, ae, k, e, aH, H, l, aI, af, ag, I int32
	var J, ah, ai, aJ, aK, aj, n, ak, o, al, aL, p, K, aM, aN, L int32
	var am, aO, an, ao, aP, aQ, q, r, s, t, u, aR, aS, v, N, ap int32
	var aT, aq, aU, ar, as, at, aV, c, au, av, aw, w, ax, x, aW, O int32
	var y, aX, aY, P, z, aZ, a0, A, Q, f, R, a1, ay, B, S, a2 int32
	var a3, C, T, a4, a5, D, az, E, aA, aB, a6, a7, a8, a9, ba, g int32
	var h, U, bb, aC, F, V, bc, bd, G, W, be, bf, i, X, Y, aD int32
	var bg, bh, Z, aa, aE, bi, bj, ab, bk, bl, bm, bn, bo int32
	_, _ = bk, bn
	j = 0
	aF = m.G0
	d = aF - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ac-3) <= 4294967293 {
		goto u
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aH == 8 {
		goto v
	}
	L = e
w:
	am = 1
	if L == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = 3
	r = k
	s = am
	t = aO + 16
	u = 0
c:
	m.StepsLeft = b - 1
	Fn2807(m, q, s, t, u, r)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bn = Fn5666(m, bm+-64, p, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	w = au - 16
	ax = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&4 != 0 {
		goto y
	}
	P = 8
	z = ax
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == x {
		A = x
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+P))))
	if a0 != 0 {
		goto A
	}
	P = P + 24
	z = z + 1
	goto z
k:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = at
	au = as
	av = aV
	aw = 4
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = ar
	at = ar + -64
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = N + -64
	if v == 0 {
		as = N
		at = ap
		goto k
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aT&64 != 0 {
		goto C
	}
	aq = 262
D:
	c = ap
	au = N
	av = v
	aw = aq
	goto j
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = aS
	goto l
u:
	ad = 1
	m.StepsLeft = b - 1
	Fn2806(m, ad, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		ae = 0
		q = ad
		r = j
		s = ae
		t = j
		u = ae
		goto c
	}
a:
	m.StepsLeft = b
	return
F:
	ao = 2
	m.StepsLeft = b - 1
	aP = Fn2831(m, K, d+12, d+8, ao)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto E
	}
	q = 9
	r = K
	s = ao
	t = j
	u = 29
	goto c
G:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	v = an
	goto l
v:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		p = H
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if l == e {
		p = H
		goto m
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aI&1 != 0 {
		goto H
	}
	aj = l
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(n == e)
	if n == e {
		o = ak
		goto e
	}
	if n != 0 {
		aj = n
		goto I
	}
	o = ak
e:
	al = o
J:
	if al == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	p = aL
m:
	if ac == 1 {
		goto i
	}
	K = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aM - 1 {
	case 0:
		goto i
	default:
		goto F
	case 3:
		goto B
	case 5:
		goto G
	}
K:
	aN = *(*int32)(unsafe.Add(a, _consts[132]))
	L = aN
	goto w
H:
	af = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if af == 0 {
		goto L
	}
	ag = af + 1
	I = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = ag - 1
	ah = 0
	ai = base.B2i32(J != ah)
	if J == ah {
		o = ai
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+284))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+I)))
	if aK != e {
		ag = J
		I = I + 4
		goto M
	}
	o = ai
	goto e
L:
	al = 0
	goto J
x:
	q = 9
	r = k
	s = am
	t = j
	u = 18
	goto c
C:
	aq = 6
	goto D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(f) < uint32(Q) {
		goto N
	}
	R = f
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = a1 & 4
	if ay != 0 {
		goto P
	}
	C = f
	T = f*24 + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == R {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+T))))
	if a5 != 0 {
		D = C
		goto o
	}
	C = C + 1
	T = T + 24
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(w))) = A
	goto n
y:
	O = 8
	y = ax
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == x {
		A = x
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+O))))
	if aY == 0 {
		O = O + 16
		y = y + 1
		goto R
	}
	A = y
	goto b
A:
	A = z
	goto b
S:
	m.StepsLeft = b - 1
	bk = Fn5666(m, c, p, d+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
g:
	if E != 0 {
		goto T
	}
	goto S
N:
	R = Q
	goto O
f:
	E = 0
	goto g
o:
	if uint32(Q) <= uint32(D) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ay != 0 {
		goto U
	}
	E = az + D*24
	goto g
P:
	B = f
	S = f<<4 | 8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == R {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+S))))
	if a3 != 0 {
		D = B
		goto o
	}
	B = B + 1
	S = S + 16
	goto V
U:
	E = az + D<<4
	goto g
T:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if aA != a6 {
		goto p
	}
	if 4 <= uint32(aA) {
		goto W
	}
X:
	a9 = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	Fn2776(m, a9, 8439123, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(h) < uint32(g) {
		goto Y
	}
	U = h
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = bb & 4
	if aC != 0 {
		goto aa
	}
	G = h
	W = h*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == U {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+W))))
	if bf != 0 {
		i = G
		goto q
	}
	G = G + 1
	W = W + 24
	goto ab
W:
	m.StepsLeft = b - 1
	a7 = Fn4398(m, d+16, aB+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto p
	}
	goto X
r:
	goto n
Y:
	U = g
	goto Z
h:
	goto r
q:
	if uint32(g) <= uint32(i) {
		goto h
	}
	if aC != 0 {
		goto ac
	}
	Z = i
	aa = i*24 + 32
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == g-1 {
		goto s
	}
	aE = Z + 1
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+aa))))
	if bj == 0 {
		Z = aE
		aa = aa + 24
		goto ad
	}
	ab = aE
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	goto r
aa:
	F = h
	V = h<<4 | 8
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == U {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+V))))
	if bd != 0 {
		i = F
		goto q
	}
	F = F + 1
	V = V + 16
	goto ae
s:
	ab = g
	goto t
ac:
	X = i
	Y = i<<4 + 24
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == g-1 {
		goto s
	}
	aD = X + 1
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+Y))))
	if bh == 0 {
		X = aD
		Y = Y + 16
		goto af
	}
	ab = aD
	goto t
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, e, D, E, F, G, q, H, r, I, J, c, f, k, l int32
	var s, t, g, K, u, L, N, O, v, P, Q, h, w, x, R, S int32
	var T, y, n, i, j, U, z, V, A, W, B, d, o int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		o = -1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C | 2
	if l1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = H - q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = I + J*r
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(int32(uint32(p-1)>>(uint(q)%32))) <= uint32(f) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	t = f << (uint(s) % 32)
	g = t | s
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != K {
		goto g
	}
	h = g
	w = k
	x = l
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, x+h*w, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if 0 <= S {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = y + n*h
	j = y + f*n
	if n == 32 {
		goto i
	}
j:
	af = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ag
	f = h
	goto f
a:
	m.StepsLeft = b
	return o
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 32 {
		ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = ac
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	goto c
b:
	m.StepsLeft = b
	return 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = U & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	if V != 0 {
		goto l
	}
m:
	A = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = W + B*f
	if d == c {
		o = A
		goto a
	}
	if B == 32 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	o = A
	goto a
d:
	goto k
g:
	u = t + 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l+k*u, l+g*k, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 < N {
		goto o
	}
	v = g
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = v
	w = Q
	x = P
	goto h
o:
	v = u
	goto p
i:
	ad = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ae
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z | 1
	goto m
n:
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	m.StepsLeft = b
	return 0
}
func Fn5922(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a5, c, y, a6, g, ad, a7, a8, r, ae, z, L, a9, A, af, ag int32
	var ba, ah, ai, aj, bb, bc, B, bd, h, ak, be, bf, s, al, C, N int32
	var bg, D, am, an, bh, ao, ap, aq, bi, bj, E, bk, i, ar, bl, bm int32
	var t, as, F, O, bn, G, at, au, bo, av, bp, bq, br, u, bs, aw int32
	var ax, bt, n, j, bu, d, bv, P, bw, ay, az, k, v, aA, aB, o int32
	var H, Q, aC, bx, aD, aE, aF, R, I, by, bz, bA, e, S, bB, T int32
	var bC, aG, aH, l, w, aI, aJ, p, J, U, aK, bD, aL, aM, aN, V int32
	var K, bE, bF, bG, f, W, bH, bI, bJ, bK, X, bL, Y, bM, Z, bN int32
	var aa, q, aO, aP, aQ, aR, ab, aS, aT, aU, ac, aV, aW, bO, x, aX int32
	var bP, aY, aZ, bQ, bR, a0, a1, bS, bT, bU, bV int32
	var a2, bW, bX, a3, bY, bZ, b0, a4 int64
	_, _, _ = bs, bQ, bS
	a5 = m.G0
	c = a5 - 4288
	m.G0 = c
	switch l0 - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	case 5:
		goto y
	}
d:
	m.G0 = c + 4288
	m.StepsLeft = a
	return
y:
	br = m.G0
	u = br - 16
	m.G0 = u
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 0
	a2 = 1000000000
	m.StepsLeft = a - 1
	bs = Fn5983(m, 0, a2, u+8)
	b = m.M
	a = m.StepsLeft
	bW = *(*int64)(unsafe.Add(b, uint32(u)+8))
	bX = base.I64_div_u_s(bW, a2)
	if c+4232 != 0 {
		goto z
	}
A:
	m.G0 = u + 16
	aw = c + 4240
	a3 = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[134])))
	if 18310926899920143615 <= uint64(a3-67908586878892801) {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, _consts[1])) = 61
	n = 0
D:
	j = c + 4176
	bu = m.G0
	d = bu - 32
	m.G0 = d
	bv = *(*int32)(unsafe.Add(b, uint32(n)+24))
	P = bv + 131072
	if P == 14 {
		goto E
	}
	az = 65535
	k = P & az
	v = P >> 16
	if base.B2i32(k != az)|base.B2i32(5 < v) == 0 {
		goto F
	}
	o = 8581403
	switch v - 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		e = o
	case 3:
		goto I
	case 4:
		goto J
	}
b:
	S = e
o:
	bB = *(*int32)(unsafe.Add(b, uint32(n)+16))
	T = bB + 131086
	if T == 14 {
		goto K
	}
	aH = 65535
	l = T & aH
	w = T >> 16
	if base.B2i32(l != aH)|base.B2i32(5 < w) == 0 {
		goto L
	}
	p = 8581403
	switch w - 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		f = p
	case 3:
		goto O
	case 4:
		goto P
	}
c:
	W = f
p:
	bZ = *(*int64)(unsafe.Add(b, uint32(n)+8))
	b0 = *(*int64)(unsafe.Add(b, uint32(n)))
	bH = *(*int32)(unsafe.Add(b, uint32(n)+20))
	*(*int32)(unsafe.Add(b, uint32(d+24))) = bH + 1900
	a4 = 32
	*(*int64)(unsafe.Add(b, uint32(d+16))) = base.I64_rotl(b0, a4)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(b, uint32(d))) = S
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = base.I64_rotl(bZ, a4)
	m.StepsLeft = a - 1
	bI = Fn6113(m, j, 26, 8573170, d)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 26 <= bI {
		goto Q
	}
	m.G0 = d + 32
	if j != 0 {
		goto R
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[135]))
	if a0 != 0 {
		goto S
	}
	a1 = 8558088
T:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = a1
	m.StepsLeft = a - 1
	bS = Fn399(m, c+80, 4096, 8580753, c+48)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
U:
	bU = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	Fn6105(m, c+80, bU)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
x:
	m.StepsLeft = a - 1
	E = Fn4619(m, l1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if E == 0 {
		goto V
	}
	i = E
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ar != 58 {
		goto X
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bl != 47 {
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(i)+2)))
	if bm != 47 {
		goto g
	}
	t = i + 3
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if as == 0 {
		goto h
	}
	if as == 64 {
		goto Z
	}
	t = t + 1
	goto Y
w:
	m.StepsLeft = a - 1
	B = Fn4619(m, l1)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if B == 0 {
		goto aa
	}
	h = B
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ak != 58 {
		goto ac
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if be != 47 {
		goto i
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(h)+2)))
	if bf != 47 {
		goto i
	}
	s = h + 3
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if al == 0 {
		goto j
	}
	if al == 64 {
		goto ae
	}
	s = s + 1
	goto ad
v:
	m.StepsLeft = a - 1
	y = Fn4619(m, l1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if y == 0 {
		goto af
	}
	g = y
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ad != 58 {
		goto ah
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if a7 != 47 {
		goto k
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if a8 != 47 {
		goto k
	}
	r = g + 3
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ae == 0 {
		goto l
	}
	if ae == 64 {
		goto aj
	}
	r = r + 1
	goto ai
a:
	m.StepsLeft = a
	return
q:
	*(*int32)(unsafe.Add(b, uint32(c))) = ah
	ai = *(*int32)(unsafe.Add(b, _consts[137]))
	if ai != 0 {
		goto ak
	}
	aj = 8581403
al:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aj
	m.StepsLeft = a - 1
	Fn5906(m, 8491620, 2, 8563724, c)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, y)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
af:
	ah = 8581403
	goto q
k:
	g = g + 1
	goto ag
l:
	ah = y
	goto q
ah:
	if ad == 0 {
		goto l
	}
	goto k
aj:
	z = 3
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = g + z
	if base.B2i32(uint32(L) < uint32(r))&base.B2i32(uint32(z-3) <= 2) != 0 {
		goto an
	}
	A = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = A + L
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(A+r))))
	if ag != 0 {
		goto ap
	}
	ba = 0
	*(*uint8)(unsafe.Add(b, uint32(af))) = uint8(ba)
	goto l
an:
	a9 = 46
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a9)
	z = z + 1
	goto am
ap:
	*(*uint8)(unsafe.Add(b, uint32(af))) = uint8(ag)
	A = A + 1
	goto ao
ak:
	aj = ai
	goto al
r:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = ao
	ap = *(*int32)(unsafe.Add(b, _consts[137]))
	if ap != 0 {
		goto aq
	}
	aq = 8581403
ar:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = aq
	m.StepsLeft = a - 1
	Fn4551(m, 0, 8563778, c+16)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, B)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
aa:
	ao = 8581403
	goto r
i:
	h = h + 1
	goto ab
j:
	ao = B
	goto r
ac:
	if ak == 0 {
		goto j
	}
	goto i
ae:
	C = 3
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = h + C
	if base.B2i32(uint32(N) < uint32(s))&base.B2i32(uint32(C-3) <= 2) != 0 {
		goto at
	}
	D = 0
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = D + N
	an = int32(*(*uint8)(unsafe.Add(b, uint32(D+s))))
	if an != 0 {
		goto av
	}
	bh = 0
	*(*uint8)(unsafe.Add(b, uint32(am))) = uint8(bh)
	goto j
at:
	bg = 46
	*(*uint8)(unsafe.Add(b, uint32(N))) = uint8(bg)
	C = C + 1
	goto as
av:
	*(*uint8)(unsafe.Add(b, uint32(am))) = uint8(an)
	D = D + 1
	goto au
aq:
	aq = ap
	goto ar
s:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = av
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8471255, c+32)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, E)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
V:
	av = 8581403
	goto s
g:
	i = i + 1
	goto W
h:
	av = E
	goto s
X:
	if ar == 0 {
		goto h
	}
	goto g
Z:
	F = 3
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = i + F
	if base.B2i32(uint32(O) < uint32(t))&base.B2i32(uint32(F-3) <= 2) != 0 {
		goto ax
	}
	G = 0
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = G + O
	au = int32(*(*uint8)(unsafe.Add(b, uint32(G+t))))
	if au != 0 {
		goto az
	}
	bo = 0
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(bo)
	goto h
ax:
	bn = 46
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(bn)
	F = F + 1
	goto aw
az:
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(au)
	G = G + 1
	goto ay
z:
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[134]))) = bX
	goto A
B:
	ax = 0
	m.StepsLeft = a - 1
	Fn6028(m, c+4272, c+4276, ax, c+4280)
	b = m.M
	a = m.StepsLeft
	bY = int64(*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[138]))))
	m.StepsLeft = a - 1
	bt = Fn6027(m, a3+bY, aw)
	b = m.M
	a = m.StepsLeft
	if ax <= bt {
		n = aw
		goto D
	}
	goto C
E:
	bw = *(*int32)(unsafe.Add(b, _consts[139]))
	if bw != 0 {
		goto aA
	}
	ay = 8529151
aB:
	S = ay
	goto o
aA:
	ay = 8551439
	goto aB
F:
	aA = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[139])))
	if aA != 0 {
		goto aC
	}
	aB = 8533991
aD:
	S = aB
	goto o
aC:
	aB = aA + 8
	goto aD
t:
	by = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if by == 0 {
		e = I
		goto b
	}
	bz = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[139])))
	m.StepsLeft = a - 1
	bA = Fn6051(m, I, bz)
	b = m.M
	a = m.StepsLeft
	e = bA
	goto b
m:
	if k != 0 {
		goto aE
	}
	R = H
aF:
	if v == 1 {
		e = R
		goto b
	}
	I = R
	goto t
J:
	if 3 < uint32(k) {
		e = o
		goto b
	}
	H = 10416736
	goto m
I:
	if k == 0 {
		I = o
		goto t
	}
	e = o
	goto b
H:
	if 49 < uint32(k) {
		e = o
		goto b
	}
	H = 10416416
	goto m
G:
	if 1 < uint32(k) {
		e = o
		goto b
	}
	H = 10416400
	goto m
aE:
	Q = H
	aC = k
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bx = Fn6144(m, Q)
	b = m.M
	a = m.StepsLeft
	aD = 1
	aE = bx + Q + aD
	aF = aC - aD
	if aF != 0 {
		Q = aE
		aC = aF
		goto aG
	}
	R = aE
	goto aF
K:
	bC = *(*int32)(unsafe.Add(b, _consts[139]))
	if bC != 0 {
		goto aH
	}
	aG = 8529151
aI:
	W = aG
	goto p
aH:
	aG = 8551439
	goto aI
L:
	aI = *(*int32)(unsafe.Add(b, uint32(w<<2)+uint32(_consts[139])))
	if aI != 0 {
		goto aJ
	}
	aJ = 8533991
aK:
	W = aJ
	goto p
aJ:
	aJ = aI + 8
	goto aK
u:
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bE == 0 {
		f = K
		goto c
	}
	bF = *(*int32)(unsafe.Add(b, uint32(w<<2)+uint32(_consts[139])))
	m.StepsLeft = a - 1
	bG = Fn6051(m, K, bF)
	b = m.M
	a = m.StepsLeft
	f = bG
	goto c
n:
	if l != 0 {
		goto aL
	}
	V = J
aM:
	if w == 1 {
		f = V
		goto c
	}
	K = V
	goto u
P:
	if 3 < uint32(l) {
		f = p
		goto c
	}
	J = 10416736
	goto n
O:
	if l == 0 {
		K = p
		goto u
	}
	f = p
	goto c
N:
	if 49 < uint32(l) {
		f = p
		goto c
	}
	J = 10416416
	goto n
M:
	if 1 < uint32(l) {
		f = p
		goto c
	}
	J = 10416400
	goto n
aL:
	U = J
	aK = l
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bD = Fn6144(m, U)
	b = m.M
	a = m.StepsLeft
	aL = 1
	aM = bD + U + aL
	aN = aK - aL
	if aN != 0 {
		U = aM
		aK = aN
		goto aN
	}
	V = aM
	goto aM
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if j&3 == 0 {
		q = j
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[140]))))
	if bK == 0 {
		goto aO
	}
	X = c + 4177
	if X&3 == 0 {
		q = X
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[141]))))
	if bL == 0 {
		x = X
		goto f
	}
	Y = c + 4178
	if Y&3 == 0 {
		q = Y
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[142]))))
	if bM == 0 {
		x = Y
		goto f
	}
	Z = c + 4179
	if Z&3 == 0 {
		q = Z
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[143]))))
	if bN == 0 {
		x = Z
		goto f
	}
	aa = c + 4180
	if aa&3 != 0 {
		x = aa
		goto f
	}
	q = aa
e:
	aO = q - 5
	aP = q - 4
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = 4
	aR = aO + aQ
	ab = aP + aQ
	aS = *(*int32)(unsafe.Add(b, uint32(ab)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = ab
		goto aP
	}
	aU = aR
	ac = ab
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 1
	aW = aU + aV
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bO != 0 {
		aU = aW
		ac = ac + aV
		goto aQ
	}
	x = aW
f:
	aX = x - j
aR:
	bP = 0
	*(*uint8)(unsafe.Add(b, uint32(aX+j-1))) = uint8(bP)
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = j
	aY = *(*int32)(unsafe.Add(b, _consts[135]))
	if aY != 0 {
		goto aS
	}
	aZ = 8558088
aT:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = aZ
	m.StepsLeft = a - 1
	bQ = Fn399(m, c+80, 4096, 8580732, c - -64)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto U
aO:
	aX = 0
	goto aR
aS:
	aZ = aY
	goto aT
S:
	a1 = a0
	goto T
}
func Fn6005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, bf, bg, l, X, r, Y, Z, G, aa, ab, ac, s, ad, ae int64
	var af, ag, ah, ai, bh, aj, ak, al, bi, bj, H, am, I, J, an, ao int64
	var ap, aq, n, o, ar, t, as, at, K, au, av, aw, u, ax, ay, az int64
	var aA, aB, aC, bk, aD, aE, aF, bl, bm, L, aG, N, O, aH, aI, aJ int64
	var aK, v, w int64
	var bn, f, aL, aM, d, j, aN, x, c, P, y, aO, aP, aQ, bo, g int32
	var Q, aR, bp, z, bq, aS, aT, aU, br, p, R, A, aV, aW, bs, h int32
	var S, aX, bt, B, bu, aY, aZ, a0, bv, C, bw, D, bx, E, by, a1 int32
	var F, bz, T, k, a2, a3, a4, a5, U, a6, a7, a8, V, a9, ba, bA int32
	var q, bb, bB, bc, e, bd, be int32
	i = 0
	bn = m.G0
	f = bn - 48
	m.G0 = f
	m.StepsLeft = b - 1
	aL = Fn5994(m, l0, f+44, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	aM = -1
	if aL == aM {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, _consts[144]))
	if l1 != 0 {
		goto k
	}
	j = 0
l:
	aN = 0
	x = m.G0
	c = x + -64
	m.G0 = c
	if j == aN {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	switch P + 2 {
	case 0:
		p = aN
		n = i
		goto e
	case 1:
		goto n
	default:
	}
	y = 28
	if 999999999 < uint32(P) {
		e = y
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(j)))
	if l < 0 {
		e = y
		goto a
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aO
	aP = x + -32
	aQ = x + -4
	bo = m.G0
	g = bo - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aO
	if l|int64(-9223372036854775807-1) == 0 {
		goto f
	}
	if uint64(l) < 2 {
		goto g
	}
	Q = 16
	aR = g + Q
	bp = m.G0
	z = bp - Q
	m.G0 = z
	bq = m.G0
	aS = bq - Q
	m.G0 = aS
	X = 3087900671
	r = 3671234140
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(r) {
		goto p
	}
	G = r
q:
	aa = -4 - G*-1266874889709551616
	ab = 4000000000
	ac = base.I64_div_u_s(aa, ab)
	s = ac
	ad = aa - ac*ab
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(s) {
		goto s
	}
	ag = s
t:
	ah = ag + G<<32
	*(*int64)(unsafe.Add(a, uint32(z))) = ah
	ai = 9223372036
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ai
	aT = 16
	m.G0 = aS + aT
	*(*int64)(unsafe.Add(a, uint32(aR))) = ah
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = ai
	m.G0 = z + aT
	bh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ak = 0
	if aj == ak {
		goto u
	}
	aU = base.B2i32(uint64(aj) < uint64(ak))
v:
	if aU != 0 {
		goto f
	}
g:
	al = 0
	m.StepsLeft = b - 1
	Fn6173(m, g, 1000000000, al, l, al)
	a = m.M
	b = m.StepsLeft
	bi = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = bj
	m.G0 = g + 48
	br = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = 0
	am = *(*int64)(unsafe.Add(a, uint32(c)+40))
	I = H - am&1
	if br|base.B2i32(I^am != H)|base.B2i32(I < H) != 0 {
		e = y
		goto a
	}
	J = 0
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ao = an + base.I64_extend_i32_u(P)
	ap = I + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(an)))
	aq = J - ap&1
	if base.B2i32(aq^ap != J)|base.B2i32(aq < J) != 0 {
		e = y
		goto a
	}
	p = 1
	n = ao
e:
	R = *(*int32)(unsafe.Add(a, uint32(j)+24))
	switch R + 2 {
	case 0:
		C = p
		v = n
		w = i
		goto d
	case 1:
		goto w
	default:
	}
	A = 28
	if 999999999 < uint32(R) {
		e = A
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if o < 0 {
		e = A
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	aW = x + -36
	bs = m.G0
	h = bs - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	if o|int64(-9223372036854775807-1) == 0 {
		goto h
	}
	if uint64(o) < 2 {
		goto i
	}
	S = 16
	aX = h + S
	bt = m.G0
	B = bt - S
	m.G0 = B
	bu = m.G0
	aY = bu - S
	m.G0 = aY
	ar = 3087900671
	t = 3671234140
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(t) {
		goto y
	}
	K = t
z:
	au = -4 - K*-1266874889709551616
	av = 4000000000
	aw = base.I64_div_u_s(au, av)
	u = aw
	ax = au - aw*av
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(u) {
		goto B
	}
	aA = u
C:
	aB = aA + K<<32
	*(*int64)(unsafe.Add(a, uint32(B))) = aB
	aC = 9223372036
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aC
	aZ = 16
	m.G0 = aY + aZ
	*(*int64)(unsafe.Add(a, uint32(aX))) = aB
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = aC
	m.G0 = B + aZ
	bk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aE = 0
	if aD == aE {
		goto D
	}
	a0 = base.B2i32(uint64(aD) < uint64(aE))
E:
	if a0 != 0 {
		goto h
	}
i:
	aF = 0
	m.StepsLeft = b - 1
	Fn6173(m, h, 1000000000, aF, o, aF)
	a = m.M
	b = m.StepsLeft
	bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	m.G0 = h + 48
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = 0
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	N = L - aG&1
	if bv|base.B2i32(N^aG != L)|base.B2i32(N < L) != 0 {
		e = A
		goto a
	}
	O = 0
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	aI = aH + base.I64_extend_i32_u(R)
	aJ = N + base.I64_extend_i32_u(base.B2i32(uint64(aI) < uint64(aH)))
	aK = O - aJ&1
	if base.B2i32(aK^aJ != O)|base.B2i32(aK < O) != 0 {
		e = A
		goto a
	}
	C = p | 4
	v = n
	w = aI
d:
	if d&3 == 0 {
		k = d
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bw == 0 {
		goto F
	}
	D = d + 1
	if D&3 == 0 {
		k = D
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bx == 0 {
		q = D
		goto c
	}
	E = d + 2
	if E&3 == 0 {
		k = E
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if by == 0 {
		q = E
		goto c
	}
	a1 = 3
	F = d + a1
	if F&a1 == 0 {
		k = F
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz == 0 {
		q = F
		goto c
	}
	T = d + 4
	if T&3 != 0 {
		q = T
		goto c
	}
	k = T
b:
	a2 = k - 5
	a3 = k - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 4
	a5 = a2 + a4
	U = a3 + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = -2139062144
	if (16843008-a6|a6)&a7 == a7 {
		a2 = a5
		a3 = U
		goto G
	}
	a8 = a5
	V = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	ba = a8 + a9
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bA != 0 {
		a8 = ba
		V = V + a9
		goto H
	}
	q = ba
c:
	bb = q - d
I:
	m.StepsLeft = b - 1
	bB = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, aL, int32(1), d, bb, v, w, C)
	a = m.M
	b = m.StepsLeft
	bc = bB & 65535
	if bc != 0 {
		e = bc
		goto a
	}
	bd = 0
J:
	m.G0 = c - -64
	be = bd
K:
	m.G0 = f + 48
	m.StepsLeft = b
	return be
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = 44
	be = aM
	goto K
k:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = W
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bg
	j = f + 8
	goto l
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	bd = -1
	goto J
m:
	C = 10
	v = i
	w = i
	goto d
n:
	p = 2
	n = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 1
	goto g
p:
	Y = r - 1
	Z = X + 4000000000
	if uint64(Z) < 4294967296 {
		X = Z
		r = Y
		goto o
	}
	G = Y
	goto q
s:
	ae = s - 1
	af = ad + 4000000000
	if uint64(af) < 4294967296 {
		s = ae
		ad = af
		goto r
	}
	ag = ae
	goto t
u:
	aU = base.B2i32(uint64(bh) < uint64(l))
	goto v
w:
	C = p | 8
	v = n
	w = i
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	goto i
y:
	as = t - 1
	at = ar + 4000000000
	if uint64(at) < 4294967296 {
		ar = at
		t = as
		goto x
	}
	K = as
	goto z
B:
	ay = u - 1
	az = ax + 4000000000
	if uint64(az) < 4294967296 {
		u = ay
		ax = az
		goto A
	}
	aA = ay
	goto C
D:
	a0 = base.B2i32(uint64(bk) < uint64(o))
	goto E
F:
	bb = 0
	goto I
}
func Fn6074(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var v, w, h int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606619468846596096) <= 854320534781951 {
		goto a
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(v-32752) <= 4294934559 {
		goto b
	}
	i = d
c:
	j = i - 4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	H = *(*float64)(unsafe.Add(a, _consts[156]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[161]))
	O = *(*float64)(unsafe.Add(a, _consts[162]))
	P = *(*float64)(unsafe.Add(a, _consts[163]))
	Q = *(*float64)(unsafe.Add(a, _consts[164]))
	R = *(*float64)(unsafe.Add(a, _consts[165]))
	S = *(*float64)(unsafe.Add(a, _consts[166]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[145]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[146]))
	y = *(*float64)(unsafe.Add(a, _consts[147]))
	z = *(*float64)(unsafe.Add(a, _consts[148]))
	A = *(*float64)(unsafe.Add(a, _consts[149]))
	B = *(*float64)(unsafe.Add(a, _consts[150]))
	C = *(*float64)(unsafe.Add(a, _consts[151]))
	D = *(*float64)(unsafe.Add(a, _consts[152]))
	E = *(*float64)(unsafe.Add(a, _consts[153]))
	F = *(*float64)(unsafe.Add(a, _consts[154]))
	G = *(*float64)(unsafe.Add(a, _consts[155]))
	return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		u = l0
		goto d
	}
	w = 32752
	if base.B2i32(v&w != w)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn6196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ao, c, ap, C, aq, q, ar, D, as, at, au, d, av, j, aw int32
	var k, ax, l, ay, n, az, r, e, E, F, G, H, s, I, J, K int32
	var t, L, N, aA, f, O, o, aB, aC, P, aD, aE, Q, R, S, T int32
	var U, V, W, aF, aG, g, X, p, aH, Y, u, h, v, i, w, Z int32
	var aI, aJ, x, aa, ab, ac, y, z, aK, aL, aM, ad, ae, aN, aO, af int32
	var A, ag, ah, aP, aQ, ai, aR, aS, aT, aj, ak, al, am, an, aU, aV int32
	var aW, aX int32
	B = 0
	ao = m.G0
	c = ao - 32
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != 2 {
		goto i
	}
	q = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	as = Fn2829(m, q, c+28, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = au
l:
	if d == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = d + 16
	if j&3 == 0 {
		e = j
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw == 0 {
		goto m
	}
	k = d + 17
	if k&3 == 0 {
		e = k
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ax == 0 {
		f = k
		goto d
	}
	l = d + 18
	if l&3 == 0 {
		e = l
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ay == 0 {
		f = l
		goto d
	}
	n = d + 19
	if n&3 == 0 {
		e = n
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az == 0 {
		f = n
		goto d
	}
	r = d + 20
	if r&3 != 0 {
		f = r
		goto d
	}
	e = r
c:
	E = e - 5
	F = e - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	s = F + G
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = s
		goto n
	}
	K = H
	t = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA != 0 {
		K = N
		t = t + L
		goto o
	}
	f = N
d:
	O = f - j
p:
	if av == O {
		goto f
	}
k:
	Q = 1
	R = q
	S = 16
q:
	T = Q
	U = R
	V = S
	W = 9
r:
	m.StepsLeft = b - 1
	Fn2807(m, W, T, 0, V, U)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	g = d + 16
	X = 0
	m.StepsLeft = b - 1
	p = Fn2409(m, g, X, X)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if p == 11157616 {
		goto s
	}
	if p == 0 {
		goto g
	}
t:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(aO)+40))
	if af == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A != 0 {
		goto u
	}
	ag = l3
v:
	if A != 0 {
		goto w
	}
	ah = c + 24
x:
	m.StepsLeft = b - 1
	aP = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, g, ag, ah, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	goto e
i:
	C = 2
	m.StepsLeft = b - 1
	Fn2806(m, C, C)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		T = 0
		U = B
		V = B
		W = 1
		goto r
	}
a:
	m.StepsLeft = b
	return
f:
	o = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aB - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto z
	}
	P = 2
	m.StepsLeft = b - 1
	aD = Fn2831(m, o, c+28, c+24, P)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto e
	}
	Q = P
	R = o
	S = 28
	goto q
j:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	d = D
	goto l
m:
	O = 0
	goto p
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	goto e
B:
	m.StepsLeft = b - 1
	aS = Fn2287(m, g)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 52
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	if ak == 0 {
		goto D
	}
	am = ak
E:
	if uint32(aj) <= 76 {
		goto F
	}
	an = 0
G:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[63]))))
	aV = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	aW = Fn6051(m, aU+10414028, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	ai = 0
	m.StepsLeft = b - 1
	Fn5906(m, ai, 2, l2, ai)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if Y != 0 {
		goto H
	}
	ac = g
I:
	y = ac
	z = 0
h:
	m.StepsLeft = b - 1
	aK = Fn6049(m, z)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	m.StepsLeft = b - 1
	aM = Fn6049(m, aL)
	a = m.M
	b = m.StepsLeft
	if aK-aM == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad == 0 {
		goto B
	}
	ae = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + ae
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, l5, c+ae)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	u = 8556297
	h = g
	v = 6
	i = Y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Z = 0
	if base.B2i32(w == Z)|base.B2i32(v == Z) != 0 {
		y = h
		z = i
		goto h
	}
	if i != w {
		goto K
	}
L:
	x = 1
	aa = h + x
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ab != 0 {
		u = u + x
		h = aa
		v = v - x
		i = ab
		goto J
	}
	ac = aa
	goto I
K:
	m.StepsLeft = b - 1
	aI = Fn6049(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn6049(m, w)
	a = m.M
	b = m.StepsLeft
	if aI != aJ {
		y = h
		z = i
		goto h
	}
	goto L
u:
	ag = l4
	goto v
w:
	ah = A + 16
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	al = 28034768
	*(*int32)(unsafe.Add(a, _consts[62])) = al
	am = al
	goto E
F:
	an = aj
	goto G
}
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, z, d, Q, R, S, f, T, o, g, U, e, A, B, V int32
	var p, W, X, Y, Z, aa, q, ab, r, ac, C, ad, ae, af, ag, h int32
	var D, ah, ai, E, F, aj, s, j, t, G, ak, H, u, I, k, l int32
	var al, J, am, an, K, v, L, w, x, N, ao, ap, y, aq, ar, as int32
	var i, at, au, n, av, aw, ax, ay, az, O, aA int32
	var aB int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + P
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = R + S
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == T {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	m.StepsLeft = b - 1
	y = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, l2, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if y == 0 {
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if az != 15 {
		O = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= o {
		goto k
	}
	if 0 < o {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(D) {
		goto l
	}
	s = h
m:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(G|ak)<<2)))
	if H == -1 {
		goto e
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto f
	}
	k = u
	l = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(al != G) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != am {
		goto g
	}
	m.StepsLeft = b - 1
	an = Fn6131(m, l+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto e
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		k = v
		l = L
		goto n
	}
	w = v
f:
	x = w
o:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto a
k:
	g = o + d
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&7296 == 0 {
		goto a
	}
	if A&128 == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 8 {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
p:
	B = *(*int32)(unsafe.Add(a, _consts[168]))
	if B == 0 {
		goto u
	}
	p = B
v:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p == W {
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if X&8 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aa = Fn2542(m, Z, p)
	a = m.M
	b = m.StepsLeft
	q = aa
h:
	if q != 0 {
		goto a
	}
	goto q
u:
	m.StepsLeft = b - 1
	V = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	p = V
	goto v
w:
	q = 1
	goto h
x:
	q = 0
	goto h
r:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if C&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	goto a
s:
	m.StepsLeft = b - 1
	Fn2929(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto t
	}
b:
	m.StepsLeft = b
	return 0
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D - 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = ai
z:
	m.StepsLeft = b - 1
	F = Fn4449(m, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	s = F
	goto m
y:
	E = h
	goto z
e:
	x = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, l2, f, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if c == i {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, _consts[83]))
	if ay == 0 {
		O = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b - 1
	Fn4605(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
	goto a
}
